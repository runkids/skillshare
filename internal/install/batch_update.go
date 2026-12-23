package install

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"skillshare/internal/utils"
)

// BatchUpdateProgressPrefix marks per-skill grouped update progress messages
// emitted through InstallOptions.OnProgress.
const BatchUpdateProgressPrefix = "skillshare:batch-update:"

// BatchUpdateResult holds results for a batch of skills from the same repository
type BatchUpdateResult struct {
	RepoURL    string
	CommitHash string
	Results    map[string]*InstallResult // map[destPath]result
	Errors     map[string]error          // map[destPath]error
	// Current lists destinations skipped because the installed copy already matches
	// the fetched repo state.
	Current map[string]bool
	// NewUpstream lists the skills added to the repository since the last
	// install or update from it that are not installed. The update moved the
	// repository's baseline, so they are not reported again.
	NewUpstream []NewUpstreamSkill
}

// UpdateSkillsFromRepo updates multiple skills that belong to the same git repository.
// It clones the repository once to a temporary directory and then installs/updates
// each requested skill from that local copy.
//
// skillTargets maps local absolute destination path → repo-internal subdir (meta.Subdir).
// This avoids assuming the local path mirrors the repo structure.
// branch is the branch the skills were installed from (empty = remote default).
func UpdateSkillsFromRepo(repoURL, branch string, skillTargets map[string]string, opts InstallOptions) (*BatchUpdateResult, error) {
	if repoURL == "" {
		return nil, fmt.Errorf("repoURL is required")
	}

	source, err := ParseSourceWithOptions(repoURL, opts.ParseOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to parse repo URL %q: %w", repoURL, err)
	}
	source.Branch = branch

	// 1. Discover skills from the repo (clones once)
	discovery, err := DiscoverFromGitWithProgress(source, opts.OnProgress)
	if err != nil {
		return nil, err
	}
	defer CleanupDiscovery(discovery)

	result := &BatchUpdateResult{
		RepoURL:    repoURL,
		CommitHash: discovery.CommitHash,
		Results:    make(map[string]*InstallResult),
		Errors:     make(map[string]error),
		Current:    make(map[string]bool),
	}
	repoPath := filepath.Join(discovery.RepoPath, "repo")
	if result.CommitHash == "" {
		if hash, hashErr := getGitCommit(repoPath); hashErr == nil {
			result.CommitHash = hash
		}
	}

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
	treeHashCache := make(map[string]string)
	// Read-only snapshot: each skill's own entry is read before its install
	// rewrites the store, so later writes cannot invalidate it.
	var store *MetadataStore
	if opts.SourceDir != "" {
		store, _ = loadMetadataFile(opts.SourceDir)
	}
	totalSkills := len(skillTargets)
	processedSkills := 0
	// 2. Install/Update each requested skill from the discovered repo
	for destPath, repoSubdir := range skillTargets {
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
			result.Errors[destPath] = fmt.Errorf("skill path %q not found in repository", repoSubdir)
			processedSkills++
			emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
			continue
		}
		// Fast path for update --all on huge inventories:
		// if installed metadata already points at this exact repo commit/tree,
		// skip reinstall/copy entirely.
		// Metadata outlives a deleted install, so require the skill on disk.
		// A tree-hash match on a moved HEAD keeps the recorded version: the
		// files did not change, and a source under version control stays clean.
		if opts.Update && !opts.DryRun && !opts.Reinstall && skillFileExists(destPath) {
			installed := installedSkillMeta(store, opts.SourceDir, destPath)
			if isSkillCurrentAtRepoState(installed, repoSubdir, result.CommitHash, repoPath, treeHashCache) {
				result.Current[destPath] = true
				processedSkills++
				emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
				continue
			}
		}

		// Use a local copy of options to avoid side effects
		skillOpts := opts
		skillOpts.OnProgress = nil  // Progress handled by clone stage
		skillOpts.noBaseline = true // recorded once above

		installResult, err := InstallFromDiscovery(discovery, skillInfo, destPath, skillOpts)
		if err != nil {
			result.Errors[destPath] = err
			processedSkills++
			emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
			continue
		}
		result.Results[destPath] = installResult
		processedSkills++
		emitBatchSkillProgress(opts.OnProgress, processedSkills, totalSkills, repoSubdir)
	}
	restoreRecordedSources(store, result.Results, opts)
	return result, nil
}

// Declarations match the installed spelling, which can differ from the
// canonical source written by a shared repository fetch.
func restoreRecordedSources(before *MetadataStore, updated map[string]*InstallResult, opts InstallOptions) {
	if before == nil || opts.DryRun || opts.NoMetadata || len(updated) == 0 {
		return
	}
	after, err := loadMetadataFile(opts.SourceDir)
	if err != nil {
		log.Printf("warning: failed to reload recorded sources: %v", err)
		return
	}
	changed := false
	for dest := range updated {
		rel, err := filepath.Rel(opts.SourceDir, dest)
		if err != nil {
			continue
		}
		name := filepath.ToSlash(rel)
		old, entry := before.GetByPath(name), after.GetByPath(name)
		if old == nil || entry == nil {
			continue
		}
		if source := RecordedSourceString(old, opts.ParseOptions); entry.Source != source {
			entry.Source = source
			changed = true
		}
	}
	if changed {
		if err := after.Save(opts.SourceDir); err != nil {
			log.Printf("warning: failed to keep recorded sources: %v", err)
		}
	}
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
func isSkillCurrentAtRepoState(meta *installedMeta, repoSubdir, commitHash, repoPath string, treeHashCache map[string]string) bool {
	if commitHash == "" || repoPath == "" || meta == nil {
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

	treeHash, ok := treeHashCache[subdir]
	if !ok {
		treeHash = getSubdirTreeHash(repoPath, subdir)
		treeHashCache[subdir] = treeHash
	}
	return treeHash != "" && meta.TreeHash == treeHash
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
