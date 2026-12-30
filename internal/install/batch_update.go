package install

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// BatchUpdateProgressPrefix marks per-skill grouped update progress messages
// emitted through InstallOptions.OnProgress.
const BatchUpdateProgressPrefix = "skillshare:batch-update:"

// BatchUpdateResult holds results for a batch of skills from the same repository
type BatchUpdateResult struct {
	RepoURL    string
	CommitHash string
	Results    map[string]*InstallResult // map[skillRelPath]result
	Errors     map[string]error          // map[skillRelPath]error
	// Current lists subdirs skipped because the installed copy already matches
	// the fetched repo state.
	Current map[string]bool
	// NewUpstream lists the skills added to the repository since the last
	// install or update from it that are not installed. The update moved the
	// repository's baseline, so they are not reported again.
	NewUpstream []NewUpstreamSkill
}

// UpdateSkillsFromRepo updates multiple skills that belong to the same git repository.
// It fetches the repository once to a temporary directory and then installs/updates
// each requested skill from that local copy. It lists the repository's folders
// first and downloads only those of the skills that changed; a skill that needs
// more than its own folder makes it clone the whole repository.
//
// skillTargets maps repo-internal subdir (meta.Subdir) → local absolute destination path.
// This avoids assuming the local path mirrors the repo structure.
// branch is the branch the skills were installed from (empty = remote default).
func UpdateSkillsFromRepo(repoURL, branch string, skillTargets map[string]string, opts InstallOptions) (*BatchUpdateResult, error) {
	if repoURL == "" {
		return nil, fmt.Errorf("repoURL is required")
	}

	if opts.SourceDir != "" {
		if err := checkRecordable(opts.SourceDir, opts); err != nil {
			return nil, err
		}
	}

	source, err := ParseSourceWithOptions(repoURL, opts.ParseOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to parse repo URL %q: %w", repoURL, err)
	}
	source.Branch = branch

	// Read-only snapshot: each skill's own entry is read before its install
	// rewrites the store, so later writes cannot invalidate it.
	var store *MetadataStore
	if opts.SourceDir != "" {
		store, _ = loadMetadataFile(opts.SourceDir)
	}
	// Fast path for update --all on huge inventories:
	// if installed metadata already points at this exact repo commit/tree,
	// skip reinstall/copy entirely.
	// Metadata outlives a deleted install, so require the skill on disk.
	// A tree-hash match on a moved HEAD keeps the recorded version: the
	// files did not change, and a source under version control stays clean.
	isCurrent := func(repoSubdir string, d *DiscoveryResult) bool {
		destPath := skillTargets[repoSubdir]
		if !opts.Update || opts.DryRun || opts.Reinstall || !skillFileExists(destPath) {
			return false
		}
		return isSkillCurrentAtRepoState(installedSkillMeta(store, opts.SourceDir, destPath), repoSubdir, d.commitHash(), d)
	}

	// 1. Discover skills from the repo (fetches once)
	discovery, ok := discoverFolders(source, slices.Collect(maps.Keys(skillTargets)), isCurrent, opts.OnProgress)
	if !ok {
		discovery, err = DiscoverFromGitWithProgress(source, opts.OnProgress)
		if err != nil {
			return nil, err
		}
	}
	defer CleanupDiscovery(discovery)

	result := &BatchUpdateResult{
		RepoURL:    repoURL,
		CommitHash: discovery.commitHash(),
		Results:    make(map[string]*InstallResult),
		Errors:     make(map[string]error),
		Current:    make(map[string]bool),
	}
	repoPath := filepath.Join(discovery.RepoPath, "repo")

	// Before any install, so what is new is told from what is installed now.
	if !opts.DryRun && !opts.NoMetadata && opts.SourceDir != "" {
		if paths, ok := discovery.upstreamPaths(); ok {
			result.NewUpstream, _ = RecordUpstream(opts.SourceDir, source.CloneURL, source.Branch, paths)
		}
	}

	// Create a map for quick lookup in discovery
	discoveryMap := make(map[string]SkillInfo)
	for _, s := range discovery.Skills {
		discoveryMap[s.Path] = s
	}
	var pending []string
	batch := NewMetadataBatch(opts.SourceDir, MetadataBatchOptions{
		CatchSignals: opts.CatchBatchSignals,
		Stop:         opts.StopBatch,
		OnFlush:      func() { pending = pending[:0] },
	})
	defer func() { _ = batch.Close() }()
	totalSkills := len(skillTargets)
	processedSkills := 0
	// 2. Install/Update each requested skill from the discovered repo
	for repoSubdir, destPath := range skillTargets {
		if batch.Halted() {
			break
		}
		// Checked before the lookup: an unchanged skill's folder was not fetched.
		if isCurrent(repoSubdir, discovery) {
			result.Current[repoSubdir] = true
			processedSkills++
			emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
			continue
		}
		lookupKey := repoSubdir
		if lookupKey == "" {
			lookupKey = "."
		}
		skillInfo, ok := discoveryMap[lookupKey]
		if !ok {
			// Discovery skips target dot-dirs (.claude, .codex, ...), so a skill
			// installed from such a subdir never appears in the map even though it
			// still exists upstream. Resolve the subdir directly before declaring
			// the path deleted, otherwise the skill is misreported as stale.
			skillInfo, ok = lookupSkillSubdir(repoPath, lookupKey)
		}
		if !ok {
			result.Errors[repoSubdir] = fmt.Errorf("skill path %q not found in repository", repoSubdir)
			processedSkills++
			emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
			continue
		}
		// Use a local copy of options to avoid side effects
		skillOpts := batch.InstallOptions(opts)
		skillOpts.OnProgress = nil  // Progress handled by clone stage
		skillOpts.noBaseline = true // recorded once above

		installResult, err := InstallFromDiscovery(discovery, skillInfo, destPath, skillOpts)
		if err != nil {
			result.Errors[repoSubdir] = err
			processedSkills++
			emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
			continue
		}
		result.Results[repoSubdir] = installResult
		pending = append(pending, repoSubdir)
		if err := batch.FlushIfFull(); err != nil {
			break
		}
		processedSkills++
		emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
	}

	if err := batch.Close(); err != nil {
		// A failed flush invalidates only the unsaved chunk. An interrupt
		// after a successful flush keeps all completed results.
		for _, subdir := range pending {
			delete(result.Results, subdir)
			result.Errors[subdir] = err
		}
		for subdir := range skillTargets {
			if !result.Current[subdir] && result.Results[subdir] == nil && result.Errors[subdir] == nil {
				result.Errors[subdir] = NotAttempted(err)
			}
		}
		return result, err
	}
	return result, nil
}

// discoverFolders lists the repository's folders without their content, then
// fetches only those of subdirs that isCurrent, when given, does not settle. A
// large repository then costs what its skills weigh, and a file elsewhere in it
// cannot stop them. A folder that is gone is left out for the caller to report.
//
// It reports false when a skill needs more than its folder, or the server or
// git cannot fetch in parts; the caller then clones the whole repository.
func discoverFolders(source *Source, subdirs []string, isCurrent func(string, *DiscoveryResult) bool, onProgress ProgressCallback) (*DiscoveryResult, bool) {
	if source.HasSubdir() || source.HasAmbiguousWebRef() || !gitSupportsSparseCheckout() {
		return nil, false
	}
	tempDir, err := os.MkdirTemp("", "skillshare-discover-*")
	if err != nil {
		return nil, false
	}
	discovery, err := fetchFolders(*source, subdirs, isCurrent, tempDir, onProgress)
	if err != nil {
		cleanupTempRepo(tempDir)
		return nil, false
	}
	return discovery, true
}

func fetchFolders(source Source, subdirs []string, isCurrent func(string, *DiscoveryResult) bool, tempDir string, onProgress ProgressCallback) (*DiscoveryResult, error) {
	repoPath := filepath.Join(tempDir, "repo")
	env := source.authEnv()
	if err := cloneTrees(source.CloneURL, repoPath, source.ref(), env, onProgress); err != nil {
		return nil, err
	}
	commitHash, err := getGitCommit(repoPath)
	if err != nil {
		return nil, err
	}
	listing, err := gitBytesOutput(repoPath, env, "ls-tree", "-r", "-t", "-z", "HEAD")
	if err != nil {
		return nil, err
	}
	entries := parseLsTreeEntries(listing)
	discovery := &DiscoveryResult{
		RepoPath:      tempDir,
		Source:        &source,
		CommitHash:    commitHash,
		treeIndex:     indexRepoTree(repoPath, env, listing, entries),
		treeIndexDone: true,
	}

	var folders []string
	for _, subdir := range subdirs {
		folder := path.Clean(strings.ReplaceAll(subdir, "\\", "/"))
		if folder != "." {
			exists, err := plainFolder(entries, folder)
			if err != nil {
				return nil, err
			}
			if !exists {
				continue
			}
		}
		if isCurrent != nil && isCurrent(subdir, discovery) {
			continue
		}
		if folder == "." {
			return nil, fmt.Errorf("the skill is the whole repository")
		}
		folders = append(folders, folder)
	}
	if len(folders) > 0 {
		if err := checkoutFolders(repoPath, folders, env); err != nil {
			return nil, err
		}
	}
	for _, folder := range folders {
		if info, err := os.Stat(filepath.Join(repoPath, filepath.FromSlash(folder))); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("%s is missing after the sparse checkout", folder)
		}
		if discovery.treeIndex.hasSymlink[folder] {
			if err := sparseLinksFetched(repoPath, folder, env); err != nil {
				return nil, err
			}
		}
	}

	source.recordCommit(repoPath)
	skills := discoverSkillsIn(repoPath, repoPath, true)
	applySkillInstallNames(skills, repoPath, source.Name)
	discovery.Skills = skills
	discovery.Warnings = SubmoduleWarnings(repoPath, env)
	return discovery, nil
}

// plainFolder reports whether folder is in the listed tree. It fails for one
// that only a whole checkout can settle: a path through a link or a submodule,
// and one spelled in another case, which a case-insensitive disk still finds.
func plainFolder(entries []gitTreeEntry, folder string) (bool, error) {
	for _, e := range entries {
		switch {
		case e.path == folder && e.kind == "tree":
			return true, nil
		case strings.EqualFold(e.path, folder):
			return false, fmt.Errorf("%s is %s in the repository, a %s", folder, e.path, e.kind)
		case e.kind != "tree" && len(folder) > len(e.path) && folder[len(e.path)] == '/' && strings.EqualFold(folder[:len(e.path)], e.path):
			return false, fmt.Errorf("%s is inside %s, a link or a submodule", folder, e.path)
		}
	}
	return false, nil
}

// lookupSkillSubdir resolves a skill subdir that discovery filtered out by
// checking the cloned repo directly for its SKILL.md. Mirrors the direct-stat
// fast path used by single-skill updates (resolveSubdir).
func lookupSkillSubdir(repoPath, subdir string) (SkillInfo, bool) {
	if repoPath == "" || subdir == "" || subdir == "." {
		return SkillInfo{}, false
	}
	cleaned := path.Clean(strings.ReplaceAll(subdir, "\\", "/"))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || path.IsAbs(cleaned) {
		return SkillInfo{}, false
	}
	skillFile := filepath.Join(repoPath, filepath.FromSlash(cleaned), "SKILL.md")
	info, err := os.Stat(skillFile)
	if err != nil || info.IsDir() {
		return SkillInfo{}, false
	}
	fm := utils.ParseFrontmatterFields(skillFile, []string{"description", "license"})
	return SkillInfo{
		Name:        DefaultSkillName(filepath.Dir(skillFile), path.Base(cleaned)),
		Path:        cleaned,
		License:     fm["license"],
		Description: fm["description"],
	}, true
}

// skillFileExists reports whether dir holds an installed SKILL.md.
func skillFileExists(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "SKILL.md"))
	return err == nil && !info.IsDir()
}

// holdsRenamedSkillFile reports whether dir has a SKILL.md spelled in another
// case. Upstream still has that skill, so it must not count as deleted.
func holdsRenamedSkillFile(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err != nil || slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		return strings.EqualFold(e.Name(), "SKILL.md")
	})
}

// holdsSkill reports whether dir or a folder in it is a skill.
func holdsSkill(dir string, follow ...*sourcewalk.Follow) bool {
	files, err := ComputeFileHashes(dir, follow...)
	return len(skillsIn(files)) > 0 || err != nil // a folder that cannot be read may hold one
}

// installedMeta is the recorded state of an installed skill, read from the
// centralized store or, for installs that predate it, the legacy sidecar.
type installedMeta struct {
	Version  string
	TreeHash string
}

// installedSkillMeta looks up destPath's metadata. store may be nil.
func installedSkillMeta(store *MetadataStore, sourceDir, destPath string) *installedMeta {
	if store != nil && sourceDir != "" {
		if rel, err := filepath.Rel(sourceDir, destPath); err == nil {
			rel = filepath.ToSlash(rel)
			if entry := store.GetByPath(rel); entry != nil {
				return &installedMeta{Version: entry.Version, TreeHash: entry.TreeHash}
			}
		}
	}
	meta, err := ReadMeta(destPath)
	if err != nil || meta == nil {
		return nil
	}
	return &installedMeta{Version: meta.Version, TreeHash: meta.TreeHash}
}

// isSkillCurrentAtRepoState returns true when installed metadata already
// matches the latest fetched repo state for this skill path.
func isSkillCurrentAtRepoState(meta *installedMeta, repoSubdir, commitHash string, discovery *DiscoveryResult) bool {
	if discovery == nil {
		return false
	}
	return isSkillCurrentAtTree(meta, repoSubdir, commitHash, discovery.subdirTreeHash)
}

func isSkillCurrentAtTree(meta *installedMeta, repoSubdir, commitHash string, treeHashAt func(string) string) bool {
	if commitHash == "" || meta == nil {
		return false
	}

	subdir := strings.TrimSpace(repoSubdir)
	metaVersion := strings.TrimSpace(meta.Version)
	commitHash = strings.TrimSpace(commitHash)

	// Fast path: exact repo commit match means installed content is already current.
	// This avoids per-skill git subtree lookups on very large batches.
	if metaVersion != "" && metaVersion == commitHash {
		return true
	}

	if subdir == "" || subdir == "." {
		// Root installs don't have a stable tree hash field; require commit match.
		return false
	}
	if strings.TrimSpace(meta.TreeHash) == "" {
		return false
	}

	treeHash := treeHashAt(subdir)
	return treeHash != "" && meta.TreeHash == treeHash
}

// isAt reports whether e was installed from the state repoPath is at: the same
// commit, or one that left its folder alone.
func (e *MetadataEntry) isAt(commitHash, repoPath string) bool {
	if repoPath == "" {
		return false
	}
	return isSkillCurrentAtTree(&installedMeta{Version: e.Version, TreeHash: e.TreeHash}, e.Subdir, commitHash, func(subdir string) string {
		return getSubdirTreeHash(repoPath, subdir)
	})
}

func emitBatchSkillProgress(onProgress ProgressCallback, done, total int, repoSubdir string) {
	if onProgress == nil || total <= 0 {
		return
	}
	label := strings.TrimSpace(repoSubdir)
	if label == "" {
		label = "."
	}
	onProgress(fmt.Sprintf("%s%d/%d %s", BatchUpdateProgressPrefix, done, total, label))
}
