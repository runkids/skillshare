package install

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"skillshare/internal/audit"
	"skillshare/internal/sourcefs"
	"skillshare/internal/utils"
)

// buildDiscoverySkillSource constructs metadata Source string for a skill
// selected from a discovery result. The string is shared through the project
// config, so ParseSource must split it back into the same repository and
// subdirectory (#859).
func buildDiscoverySkillSource(source *Source, skillPath string) string {
	if source.Type.IsPackage() {
		member := source.Subdir
		if skillPath != "." {
			member = path.Join(member, skillPath)
		}
		return archiveSkillSource(source, member)
	}
	if skillPath == "." {
		return source.Raw
	}
	if source.HasSubdir() {
		return source.Raw + "/" + skillPath
	}
	repo := strings.TrimRight(source.Raw, "/")
	switch {
	// Whole-repo SSH and file:// sources encode subdir using //path.
	case source.Type == SourceTypeGitSSH, strings.HasPrefix(source.CloneURL, "file://"):
		return repo + "//" + skillPath
	// GitLab and Bitbucket paths have no fixed depth: without ".git" or a web
	// URL marker the parser takes every segment as the repository.
	case source.webHost != "" && !strings.HasSuffix(repo, ".git") && !hasWebURLMarker(source.webHost, repo):
		return repo + ".git/" + skillPath
	}
	return repo + "/" + skillPath
}

// hasWebURLMarker reports whether raw is a GitLab (/-/tree/ref) or Bitbucket
// (/src/ref) web URL, which parseGitHTTPS splits at the marker in the path.
func hasWebURLMarker(webHost, raw string) bool {
	m := gitHTTPSPattern.FindStringSubmatch(raw)
	if m == nil {
		return false
	}
	return strings.Contains(m[3], "/-/") || webHost == "bitbucket" && strings.Contains(m[3], "/src/")
}

// isDiscoverySkillSource reports whether entry records skillPath of source.
// Installs from before #859 recorded a single-slash source, which GitLab,
// Bitbucket and file:// hosts also use for a repository of its own, so that
// form counts only when the recorded repository and path agree.
func isDiscoverySkillSource(entry *MetadataEntry, source *Source, skillPath, projectRoot string) bool {
	fullSource := buildDiscoverySkillSource(source, skillPath)
	if source.Type == SourceTypeLocalPath && isLocalPath(entry.Source) {
		if recorded, ok := RecordedLocalPath(entry.Source, projectRoot); ok {
			return recorded == filepath.Join(source.Path, skillPath)
		}
	}
	if entry.Source == fullSource {
		return true
	}
	return entry.Source == source.Raw+"/"+skillPath &&
		repoURLsMatch(entry.RepoURL, source.CloneURL) && entry.Subdir == filepath.ToSlash(skillPath)
}

// RecordedSource parses the source a skill's entry was installed from.
// Installs from before #859 recorded a skill picked out of a repository as
// "<repo>/<path>", which GitLab, Bitbucket and file:// sources parse as a
// repository of its own. The entry's recorded repository and path then say
// what was installed, and the source is rebuilt in the form that parses back.
func RecordedSource(entry *MetadataEntry, opts ParseOptions) (*Source, error) {
	source, _, err := recordedSource(entry, opts)
	return source, err
}

// RecordedSourceString is the source string that installs what entry
// records: entry.Source, or the rebuilt one when RecordedSource repairs it.
func RecordedSourceString(entry *MetadataEntry, opts ParseOptions) string {
	if source, repaired, err := recordedSource(entry, opts); err == nil && repaired {
		return source.Raw
	}
	return entry.Source
}

func recordedSource(entry *MetadataEntry, opts ParseOptions) (source *Source, repaired bool, err error) {
	source, err = ParseSourceWithOptions(entry.Source, opts)
	if err != nil || entry.Subdir == "" || source.Subdir != "" || repoURLsMatch(source.CloneURL, entry.RepoURL) {
		return source, false, err
	}
	repoRaw, ok := strings.CutSuffix(entry.Source, "/"+entry.Subdir)
	if !ok {
		return source, false, nil
	}
	repo, err := ParseSourceWithOptions(repoRaw, opts)
	if err != nil || repo.HasSubdir() || !repoURLsMatch(repo.CloneURL, entry.RepoURL) {
		return source, false, nil
	}
	rebuilt, err := WithSubdir(repo, entry.Subdir, opts)
	if err != nil {
		return source, false, nil
	}
	return rebuilt, true, nil
}

// WithSubdir returns repoSource pointing at subdir of the same repository, in
// the string form that parses back to that repository and path. A source that
// already names a subdirectory, or an empty subdir, is returned as is.
func WithSubdir(repoSource *Source, subdir string, opts ParseOptions) (*Source, error) {
	subdir = strings.ReplaceAll(subdir, "\\", "/")
	if subdir == "" || repoSource.HasSubdir() {
		return repoSource, nil
	}
	rebuilt, err := ParseSourceWithOptions(buildDiscoverySkillSource(repoSource, subdir), opts)
	if err != nil {
		return nil, err
	}
	if rebuilt.Subdir != subdir {
		return nil, fmt.Errorf("cannot address %q inside %s", subdir, repoSource.Raw)
	}
	return rebuilt, nil
}

func discoverySourceRoot(discovery *DiscoveryResult) string {
	if discovery.Source != nil && discovery.Source.Type == SourceTypeLocalPath {
		return discovery.RepoPath
	}
	return filepath.Join(discovery.RepoPath, "repo")
}

// fetchedRoot is the checkout a git source was fetched into, which bounds where
// its symlinks may lead. It is empty for a local path the user named.
func fetchedRoot(discovery *DiscoveryResult) string {
	if discovery.Source == nil || !discovery.Source.IsGit() {
		return ""
	}
	return discoverySourceRoot(discovery)
}

// descendantSkillPaths returns the set of slash-normalized paths (relative to
// the source root of `skill`) of every other discovered skill that lives
// strictly inside `skill`. The returned map is suitable as the excludes
// argument to copyDirExcluding.
//
// For the root skill (Path="."), every other discovered skill counts as a
// descendant. For a non-root skill, only nested sub-skills count. Returns nil
// when there is nothing to exclude so callers hit the fast path in
// copyDirExcluding.
func descendantSkillPaths(discovery *DiscoveryResult, skill SkillInfo) map[string]bool {
	if discovery == nil || len(discovery.Skills) <= 1 {
		return nil
	}
	current := filepath.ToSlash(skill.Path)
	var prefix string
	if current != "." {
		prefix = current + "/"
	}
	excludes := make(map[string]bool)
	for _, other := range discovery.Skills {
		otherPath := filepath.ToSlash(other.Path)
		if otherPath == current {
			continue
		}
		if current == "." {
			// Root skill: every other skill path is a strict descendant.
			if otherPath != "." {
				excludes[otherPath] = true
			}
			continue
		}
		// Non-root: only paths strictly under current count.
		if rel, ok := strings.CutPrefix(otherPath, prefix); ok {
			// rel is the path relative to `skill` (which is how
			// copyDirExcluding walks `srcPath`).
			excludes[rel] = true
		}
	}
	if len(excludes) == 0 {
		return nil
	}
	return excludes
}

func installAgentRelativePath(agent AgentInfo) string {
	return strings.TrimPrefix(filepath.ToSlash(agent.Path), "agents/")
}

func resolveDiscoveredAgentSourcePath(discovery *DiscoveryResult, agent AgentInfo) string {
	sourceRoot := discoverySourceRoot(discovery)
	if discovery.Source.HasSubdir() {
		return filepath.Join(sourceRoot, discovery.Source.Subdir, agent.Path)
	}
	return filepath.Join(sourceRoot, agent.Path)
}

// discoveredAgentSource is the source recorded for agent. A source that named
// the agent file already ends in it.
func discoveredAgentSource(source *Source, agent AgentInfo) string {
	if source.AgentFile != "" {
		return source.Raw
	}
	return buildDiscoverySkillSource(source, agent.Path)
}

func buildDiscoveredAgentSource(discovery *DiscoveryResult, agent AgentInfo) *Source {
	return &Source{
		Type:     discovery.Source.Type,
		Raw:      discoveredAgentSource(discovery.Source, agent),
		CloneURL: discovery.Source.CloneURL,
		Subdir:   agent.Path,
		Name:     agent.Name,
		Branch:   discovery.Source.Branch,
		Commit:   discovery.Source.Commit,
		Locked:   discovery.Source.Locked,
	}
}

// ErrAgentSourceLost reports agent metadata whose source an update before the
// #777 fix wrote back without its repository: nothing is left to fetch from.
var ErrAgentSourceLost = errors.New("source was lost by an earlier update; reinstall this agent")

// AgentSourceLost reports whether the entry is in the state ErrAgentSourceLost
// describes. Only that bug wrote an untyped ("unknown") source with no repo URL.
func (e *MetadataEntry) AgentSourceLost() bool {
	return e.RepoURL == "" && strings.HasPrefix(e.Type, SourceTypeUnknown.String())
}

// AgentRepoSource rebuilds the repository-level source an agent was
// discovered from. entry.Source is the agent's own source, which
// buildDiscoverySkillSource formed by appending entry.Subdir (the agent's
// path) to it, so the path is cut off before parsing. Dashboard updates
// before the #777 fix appended the path a second time; every copy is cut.
func AgentRepoSource(entry *MetadataEntry, opts ParseOptions) (*Source, error) {
	if entry.AgentSourceLost() {
		return nil, ErrAgentSourceLost
	}
	raw := entry.Source
	for entry.Subdir != "" {
		root, ok := strings.CutSuffix(raw, "/"+entry.Subdir)
		if !ok {
			break
		}
		// Whole-repo SSH and file:// sources join the path with "//".
		raw = strings.TrimSuffix(root, "/")
	}
	if entry.IsLocalSource() {
		raw += "/" // ".." alone does not parse as a path
	}
	source, err := ParseSourceWithOptions(raw, opts)
	if err != nil {
		return nil, err
	}
	source.ApplyRecordedBranch(entry.Branch)
	return source, nil
}

// DiscoverAgentSource discovers the repository or folder the agent of entry was
// installed from. A relative folder resolves against projectRoot. The caller
// cleans the result up with CleanupDiscovery.
func DiscoverAgentSource(entry *MetadataEntry, projectRoot string, opts ParseOptions) (*DiscoveryResult, error) {
	return discoverAgentSourceAt(entry, projectRoot, "", opts)
}

// discoverAgentSourceAt is DiscoverAgentSource at a commit, "" for the newest.
func discoverAgentSourceAt(entry *MetadataEntry, projectRoot, commit string, opts ParseOptions) (*DiscoveryResult, error) {
	source, err := AgentRepoSource(entry, opts)
	if err != nil {
		return nil, fmt.Errorf("invalid source: %w", err)
	}
	source.Commit = commit
	switch {
	case source.Type == SourceTypeLocalPath:
		dir, ok := RecordedLocalPath(source.Raw, projectRoot)
		if !ok {
			return nil, fmt.Errorf("relative source %s has no project to resolve against", source.Raw)
		}
		source.Path = dir
		return DiscoverLocal(source)
	case source.HasSubdir():
		return DiscoverFromGitSubdir(source)
	}
	return DiscoverFromGit(source)
}

// AgentBlobPath is the repository path of the agent file source names: where
// check looks up the blob hash recorded for it. "" when source does not parse.
func AgentBlobPath(source string, opts ParseOptions) string {
	parsed, err := ParseSourceWithOptions(source, opts)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(parsed.Subdir, "/")
}

// discoveredAgentFile is the repository path of agent's file in discovery.
func discoveredAgentFile(discovery *DiscoveryResult, agent AgentInfo) string {
	return strings.TrimPrefix(path.Join(filepath.ToSlash(discovery.Source.Subdir), filepath.ToSlash(agent.Path)), "/")
}

// DiscoveredAgentBlobHash is the git blob hash of agent's file in discovery's
// clone; "" for a local path, a symlink, or a file git cannot read.
func DiscoveredAgentBlobHash(discovery *DiscoveryResult, agent AgentInfo) string {
	if discovery.Source.Type == SourceTypeLocalPath {
		return ""
	}
	return discovery.fileBlobHash(discoveredAgentFile(discovery, agent))
}

// checkFindsAgentFile reports whether parsing source, the agent's recorded
// source, names agent's file, so check looks up its blob hash there. It uses
// only the hosts the source carries, so the answer does not depend on which
// command installs the agent; a source needing other hosts records no hash.
func checkFindsAgentFile(discovery *DiscoveryResult, agent AgentInfo, source string) bool {
	hosts := ParseOptions{CNBHosts: discovery.Source.CNBHosts, GiteaHosts: discovery.Source.GiteaHosts}
	return AgentBlobPath(source, hosts) == discoveredAgentFile(discovery, agent)
}

// writeDiscoveredAgentMetadata records the agent at destFile, with the hash of
// hashFile: the upstream version it was installed or updated from.
func writeDiscoveredAgentMetadata(discovery *DiscoveryResult, agent AgentInfo, destFile, hashFile string, opts InstallOptions) error {
	source := buildDiscoveredAgentSource(discovery, agent)
	meta := NewMetaFromSource(source)
	meta.Kind = "agent"
	if discovery.CommitHash != "" {
		meta.Version = discovery.CommitHash
	}
	if hash, hashErr := computeSingleFileHash(hashFile); hashErr == nil {
		meta.FileHashes = map[string]string{filepath.Base(destFile): hash}
	}
	// The file's blob hash lets check see the agent as current at a later
	// commit, so a reinstall of the same file keeps its record (#1041). It is
	// recorded only where check will look it up.
	if checkFindsAgentFile(discovery, agent, meta.Source) {
		meta.TreeHash = DiscoveredAgentBlobHash(discovery, agent)
	}
	return opts.writeMeta(destFile, meta)
}

func installAgentFromDiscoveryInternal(discovery *DiscoveryResult, agent AgentInfo, destFile string, opts InstallOptions, update bool) (*InstallResult, error) {
	if discovery.listing {
		return nil, errNotFetched
	}
	if err := checkRecordable(opts.SourceDir, opts); err != nil {
		return nil, err
	}
	result := &InstallResult{
		SkillName: agent.Name,
		Source:    discoveredAgentSource(discovery.Source, agent),
		SkillPath: destFile,
	}

	if opts.DryRun {
		result.Action = "would install"
		if update {
			result.Action = "would reinstall from source"
		}
		return result, nil
	}

	src, err := sourcefs.Create(opts.SourceDir, opts.SourceFollow)
	if err != nil {
		return nil, fmt.Errorf("failed to open agents directory: %w", err)
	}
	defer src.Close()
	rel, err := src.Rel(destFile)
	if err != nil {
		return nil, err
	}
	if err := src.CheckNoLink(rel); err != nil {
		return nil, fmt.Errorf("unsafe agent destination: %w", err)
	}
	exists := func() (*InstallResult, error) {
		result.Action = "skipped"
		result.Warnings = append(result.Warnings, "agent already exists (use --force to overwrite)")
		return result, nil
	}
	unrecorded := false // the same agent without a record only gets its record
	if _, err := src.Lstat(rel); err == nil {
		if !update && !opts.Force {
			if opts.readMetadata(opts.SourceDir, destFile).GetExact(strings.TrimSuffix(rel, ".md")) != nil {
				return exists()
			}
			unrecorded = true
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to check agent destination: %w", err)
	}

	agentPath := resolveDiscoveredAgentSourcePath(discovery, agent)
	if root := fetchedRoot(discovery); root != "" {
		if err := resolveWithin(root, agentPath); err != nil {
			return nil, fmt.Errorf("failed to read agent %s: %w", agent.FileName, err)
		}
	}
	agentFile, err := checkoutLinkTexts(filepath.Dir(agentPath)).resolve(agentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read agent %s: %w", agent.FileName, err)
	}
	data, err := os.ReadFile(agentFile)
	if unrecorded {
		if have, haveErr := os.ReadFile(destFile); err != nil || haveErr != nil || sameDir(agentFile, destFile) || !spelledOnDisk(opts.SourceDir, destFile) || !bytes.Equal(have, data) {
			return exists()
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read agent %s: %w", agent.FileName, err)
	}

	// Audit an isolated file before publishing, including forced installs.
	// A rejected audit can only clean up this temporary tree, never the
	// existing agent or a file reached through a destination link.
	tempDir, err := os.MkdirTemp("", "skillshare-agent-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)
	stage, err := sourcefs.Open(tempDir)
	if err != nil {
		return nil, fmt.Errorf("failed to open staged agent directory: %w", err)
	}
	defer stage.Close()
	tempName := filepath.Base(destFile)
	if err := stage.WriteFile(tempName, data, 0o644); err != nil {
		return nil, fmt.Errorf("failed to stage agent %s: %w", agent.FileName, err)
	}
	auditOpts := opts
	auditOpts.AuditAcceptRoot, auditOpts.AuditAcceptPath = opts.auditAcceptTarget(destFile)
	auditOpts.SourceDir = tempDir
	auditOpts.SourceFollow = nil
	if err := auditInstalledAgent(filepath.Join(tempDir, tempName), result, auditOpts); err != nil {
		return nil, err
	}

	written, upstreamChanged := data, true
	if update && opts.MergeBase != nil {
		if written, upstreamChanged, err = mergeAgentEdits(opts.MergeBase, discovery, agent, destFile, data); err != nil {
			return nil, err
		}
	}

	if err := src.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create agents directory: %w", err)
	}
	if err := opts.metadataBatch.beginCopy(); err != nil {
		return nil, err
	}
	if !unrecorded {
		if err := src.WriteFileAtomic(rel, written, 0o644); err != nil {
			return nil, fmt.Errorf("failed to write agent %s: %w", agent.FileName, err)
		}
	}
	// Hash the staged upstream file: after a merge the agent must still read
	// as modified, or the next update would overwrite the local edits.
	if err := writeDiscoveredAgentMetadata(discovery, agent, destFile, filepath.Join(tempDir, tempName), opts); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
	}

	result.Action = "installed"
	if update {
		result.Action = "updated"
		if opts.MergeBase != nil {
			result.Action = "merged"
			if !upstreamChanged {
				result.Action = "up-to-date"
			}
		}
	}
	return result, nil
}

// skillsRootFor returns opts.SourceDir, or derives it when the caller left it
// empty: destPath = sourceDir[/into]/skillName, so strip Into + skillName.
func skillsRootFor(destPath string, opts InstallOptions) string {
	if opts.SourceDir != "" {
		return opts.SourceDir
	}
	dir := filepath.Dir(destPath)
	if opts.Into != "" {
		dir = filepath.Dir(dir)
		for i := strings.Count(opts.Into, "/"); i > 0; i-- {
			dir = filepath.Dir(dir)
		}
	}
	return dir
}

// NestedSkillError reports an independent install that replacing a directory would delete.
type NestedSkillError struct {
	Parent, Child, Bundle string
	Tracked               bool // Child is a tracked repo, which move refuses
}

func (e *NestedSkillError) Error() string {
	reason := fmt.Sprintf("cannot replace %q: contains installed skill %q", e.Parent, e.Child)
	if e.Bundle != "" {
		return fmt.Sprintf("%s; run your plugin unpack command for %q again with a different --into, then use skillshare move if an edited copy remains", reason, e.Bundle)
	}
	if e.Tracked {
		return fmt.Sprintf("%s, a tracked repo; push or copy your changes in it, uninstall it, and install it again outside %q", reason, e.Parent)
	}
	return fmt.Sprintf("%s; use skillshare move to move it outside %q", reason, e.Parent)
}

func (opts InstallOptions) checkReplacement(destPath string) error {
	store, err := loadMetadataFile(opts.SourceDir)
	if err != nil {
		return err
	}
	src, err := sourcefs.Open(opts.SourceDir, opts.SourceFollow)
	if err != nil {
		return err
	}
	defer src.Close()
	rel, err := src.Rel(destPath)
	if err != nil {
		return err
	}
	if err := src.CheckNoLink(rel); err != nil {
		return err
	}
	parent, err := src.Lstat(rel)
	if err != nil {
		return err
	}
	for _, key := range store.List() {
		entry := store.Get(key)
		child := KeyToRelPath(key, entry)
		nested, err := installedBelow(src, parent, filepath.FromSlash(child))
		if err != nil {
			// A record elsewhere, such as one below a link to an unmounted drive, is not in the way.
			if !strings.HasPrefix(strings.ToLower(child), strings.ToLower(filepath.ToSlash(rel))+"/") {
				continue
			}
			return err
		}
		if nested {
			return &NestedSkillError{Parent: filepath.ToSlash(rel), Child: filepath.ToSlash(child), Bundle: entry.Bundle, Tracked: entry.Tracked}
		}
	}
	if opts.Update && !opts.Force && !opts.Reinstall && opts.MergeBase == nil {
		entry := store.GetExact(rel)
		if entry == nil || entry.IsPackage() || entry.Tracked || (entry.RepoURL == "" && !entry.IsLocalSource()) {
			return nil
		}
		// Legacy full clones may record only the root skill. Check the
		// checkout itself before replacing it with a plain copy.
		if !entry.IsLocalSource() && IsGitRepo(destPath) {
			// Swapping out the directory also removes ignored files.
			status, err := gitOutput(destPath, "status", "--porcelain", "--untracked-files=normal", "--ignored")
			if err != nil {
				return fmt.Errorf("cannot check local changes in %s: %w", rel, err)
			}
			if status != "" {
				return fmt.Errorf("%s: uncommitted changes or ignored files; use --force to replace them", rel)
			}
			// A tag checkout can be detached with no remote branch reflog.
			installed := installedCommit(entry)
			if installed != "" {
				if head, err := getGitFullHash(destPath); err == nil && strings.HasPrefix(head, installed) {
					return nil
				}
			}
			if !HasOwnCommits(destPath, installed, []string{"GIT_ALLOW_PROTOCOL=none"}) {
				return nil
			}
		} else if !entry.LocallyModified(destPath, opts.SourceFollow) {
			return nil
		}

		return fmt.Errorf("%s: local changes since install; use --force to replace them", rel)
	}
	return nil
}

func installedBelow(src *sourcefs.Root, parent os.FileInfo, child string) (bool, error) {
	for dir := filepath.Dir(child); dir != "."; dir = filepath.Dir(dir) {
		info, err := src.Lstat(dir)
		if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if info.IsDir() && os.SameFile(parent, info) {
			childInfo, err := src.Lstat(child)
			if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
				return false, nil
			}
			return err == nil && childInfo.IsDir(), err
		}
	}
	return false, nil
}

func installImpl(source *Source, destPath string, opts InstallOptions) (*InstallResult, error) {
	opts.ParseOptions.CNBHosts, opts.ParseOptions.GiteaHosts = source.CNBHosts, source.GiteaHosts
	opts.SourceDir = skillsRootFor(destPath, opts)
	if source.Type.IsPackage() {
		return installPackage(source, destPath, opts)
	}

	result := &InstallResult{
		SkillName: source.Name,
		Source:    source.Raw,
	}

	// Check if destination exists
	destInfo, destErr := os.Stat(destPath)
	destExists := destErr == nil

	if destExists {
		if opts.Update {
			return handleUpdate(source, destPath, result, opts)
		}
		if !opts.Force && !opts.DryRun {
			var recorded *MetadataEntry
			if rel, err := filepath.Rel(opts.SourceDir, destPath); err == nil {
				recorded = LoadMetadataOrNew(opts.SourceDir).GetExact(rel)
			}
			if err := checkExistingConflict(destPath, recorded, source.CloneURL, source.Subdir); err != nil {
				if opts.unrecorded = opts.unrecordedConflict(destPath, source.Path, err); opts.unrecorded == nil {
					return nil, err
				}
				installed, installErr := installBySourceType(source, destPath, result, opts)
				if installErr != nil && !errors.Is(installErr, audit.ErrBlocked) && !errors.Is(installErr, ErrNotAttempted) {
					return nil, err // it may be another skill
				}
				return installed, installErr
			}
			// nil means empty/invalid dir — safe to overwrite, fall through.
		}
		if opts.Force || !opts.DryRun {
			if err := opts.checkReplacement(destPath); err != nil {
				return nil, err
			}
		}
		// Force mode (or empty dir): set the existing skill aside, and put it
		// back if the new version fails to install.
		if !opts.DryRun {
			restore, discard, err := setAsideInSource(opts.SourceDir, destPath, opts.SourceFollow)
			if err != nil {
				return nil, fmt.Errorf("failed to set the existing skill aside: %w", err)
			}
			installed, err := installBySourceType(source, destPath, result, opts)
			if err != nil {
				if restoreErr := restore(); restoreErr != nil {
					return nil, fmt.Errorf("%w; restoring the previous version failed: %v", err, restoreErr)
				}
				return nil, err
			}
			if err := discard(); err != nil {
				installed.Warnings = append(installed.Warnings, fmt.Sprintf("failed to remove the previous version: %v", err))
			}
			return installed, nil
		}
	} else if destInfo != nil && !destInfo.IsDir() {
		return nil, fmt.Errorf("destination exists but is not a directory")
	}

	return installBySourceType(source, destPath, result, opts)
}

func installBySourceType(source *Source, destPath string, result *InstallResult, opts InstallOptions) (*InstallResult, error) {
	result.SkillPath = destPath
	switch source.Type {
	case SourceTypeLocalPath:
		return installFromLocal(source, destPath, result, opts)
	case SourceTypeGitHub, SourceTypeGitHTTPS, SourceTypeGitSSH:
		return installFromGit(source, destPath, result, opts)
	default:
		return nil, fmt.Errorf("unsupported source type: %s", source.Type)
	}
}

// checkLocalSource reports why nothing can be installed from the local path.
func checkLocalSource(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("source path does not exist: %s", path)
		}
		return fmt.Errorf("cannot access source path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("source path is not a directory: %s", path)
	}
	if !installsSkill(path) {
		return fmt.Errorf("no skill found in %s, so nothing was installed: a skill is a folder with a SKILL.md file; check the path, or name what to take from the folder with -s or -a", path)
	}
	return nil
}

func installFromLocal(source *Source, destPath string, result *InstallResult, opts InstallOptions) (*InstallResult, error) {
	if err := checkLocalSource(source.Path); err != nil {
		return nil, err
	}

	if opts.DryRun {
		result.Action = "would copy"
		return result, nil
	}

	place, err := newPlacement(destPath, opts)
	if err != nil {
		return nil, err
	}
	defer place.discard()
	if err := opts.metadataBatch.beginCopy(); err != nil {
		return nil, err
	}
	if opts.skillFileOnly {
		if err := os.MkdirAll(place.work, 0755); err != nil {
			return nil, fmt.Errorf("failed to create destination: %w", err)
		}
		if err := copyFileWithin(filepath.Join(source.Path, "SKILL.md"), filepath.Join(place.work, "SKILL.md"), ""); err != nil {
			return nil, fmt.Errorf("failed to copy SKILL.md: %w", err)
		}
	} else if err := copyDirWithin(source.Path, place.work, "", nil, destPath); err != nil {
		return nil, fmt.Errorf("failed to copy skill: %w", err)
	}

	// Security audit
	if err := place.audit(source, result); err != nil {
		return nil, err
	}
	if err := place.publish(); err != nil {
		return nil, err
	}

	// Write metadata with file hashes
	meta := NewMetaFromSource(source)
	meta.Layout = LayoutDirectory
	if opts.skillFileOnly {
		meta.Layout = LayoutSkillFile
	}
	if hashes, hashErr := ComputeFileHashes(destPath, opts.SourceFollow); hashErr == nil {
		meta.FileHashes = hashes
	}
	if err := opts.recordMeta(destPath, meta); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
	}

	// Check for SKILL.md
	checkSkillFile(destPath, result)

	result.Action = "copied"
	return result, nil
}

func installFromGit(source *Source, destPath string, result *InstallResult, opts InstallOptions) (*InstallResult, error) {
	// Check if git is available
	if !isGitInstalled() {
		return nil, fmt.Errorf("git is not installed or not in PATH")
	}
	if err := resolveWebRef(source); err != nil {
		return nil, err
	}

	// If subdir is specified, install directly
	if source.HasSubdir() {
		return installFromGitSubdir(source, destPath, result, opts)
	}

	// No subdir specified - this should be handled by DiscoverFromGit first
	// If we get here, treat it as "install entire repo as one skill"
	if opts.DryRun {
		result.Action = "would clone"
		return result, nil
	}

	place, err := newPlacement(destPath, opts)
	if err != nil {
		return nil, err
	}
	defer place.discard()
	// Clone the repository
	if err := cloneRepoForSource(source, place.work, source.Branch, true, opts.OnProgress); err != nil {
		return nil, downloadError(source, err)
	}
	if err := checkoutLinksWithin(place.work); err != nil {
		if removeErr := removeAll(place.work); removeErr != nil {
			return nil, fmt.Errorf("%w; the clone is left at %s: %v", err, place.work, removeErr)
		}
		return nil, err
	}

	if opts.unlessAt != nil {
		if hash, err := getGitCommit(place.work); err == nil && opts.unlessAt.isAt(hash, place.work) {
			result.Action = "up-to-date"
			return result, nil
		}
	}

	if err := opts.metadataBatch.beginCopy(); err != nil {
		return nil, err
	}

	// Check for SKILL.md
	checkSkillFile(place.work, result)
	result.Warnings = append(result.Warnings, SubmoduleWarnings(place.work, source.authEnv())...)

	meta := NewMetaFromSource(source)
	meta.Layout = LayoutDirectory
	if hash, err := getGitCommit(place.work); err == nil {
		meta.Version = hash
	}
	// A skill is a plain copy, as a discovery install leaves it: commit and push
	// stop at a repository inside the skills source. Only --track keeps one.
	if err := removeAll(filepath.Join(place.work, ".git")); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to remove the clone's .git folder: %v", err))
	}

	// Security audit
	if err := place.audit(source, result); err != nil {
		return nil, err
	}
	if err := place.publish(); err != nil {
		return nil, err
	}
	// Written once the clone is kept, so a failed --force reinstall does not
	// leave it on the restored skill.
	if hashes, hashErr := ComputeFileHashes(destPath, opts.SourceFollow); hashErr == nil {
		meta.FileHashes = hashes
	}
	if err := opts.recordMeta(destPath, meta); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
	}

	result.Action = "cloned"
	return result, nil
}

// DiscoverFromGit clones a repo and discovers available skills

func installFromDiscoveryImpl(discovery *DiscoveryResult, skill SkillInfo, destPath string, opts InstallOptions) (*InstallResult, error) {
	return installFromDiscoveryInternal(discovery, skill, destPath, opts, true)
}

func discoveredSkillSourceParts(discovery *DiscoveryResult, skill SkillInfo) (string, string) {
	// For subdir discovery, skill.Path is relative to the subdir.
	// For whole-repo discovery, skill.Path is relative to repo root.
	if skill.Path == "." {
		// Root skill of a subdir discovery.
		subdir := discovery.Source.Subdir
		if discovery.Source.Type.IsPackage() && subdir == "" {
			subdir = "."
		}
		return buildDiscoverySkillSource(discovery.Source, skill.Path), subdir
	}
	if discovery.Source.HasSubdir() {
		// Nested skill within subdir discovery.
		return buildDiscoverySkillSource(discovery.Source, skill.Path), discovery.Source.Subdir + "/" + skill.Path
	}
	// Whole-repo discovery.
	return buildDiscoverySkillSource(discovery.Source, skill.Path), skill.Path
}

func installFromDiscoveryInternal(discovery *DiscoveryResult, skill SkillInfo, destPath string, opts InstallOptions, writeMeta bool) (*InstallResult, error) {
	if discovery.listing {
		return nil, errNotFetched
	}
	// Same derivation as Install: without it the metadata of an --into install
	// lands in the group folder and the skill never reaches the config.
	opts.SourceDir = skillsRootFor(destPath, opts)
	fullSource, fullSubdir := discoveredSkillSourceParts(discovery, skill)

	result := &InstallResult{
		SkillName: skill.Name,
		Source:    fullSource,
	}

	// Validate archive-only options at the shared application boundary too.
	if discovery.Source.Type.IsPackage() {
		if opts.Track || opts.Branch != "" || discovery.Source.Branch != "" || opts.IsAgentMode() || opts.HasAgentFilter() {
			return nil, fmt.Errorf("archive and command sources support skills only, without Git tracking or refs")
		}
		if writeMeta && !ArchiveURLRecordable(fullSource) {
			shown, _ := RedactRepoURL(archiveURL(fullSource))
			result.Warnings = append(result.Warnings, fmt.Sprintf("source not recorded: %s has a query, which can hold a token, so check and update skip this skill; install the URL again with --force and the same --name and --into to update it", shown))
		}
		if archiveUnchanged(opts, destPath, fullSource, discovery) {
			result.SkillPath, result.Action = destPath, "up-to-date"
			return result, nil
		}
		if opts.MergeBase != nil {
			return nil, fmt.Errorf("skills from an archive or a command cannot merge local changes; use --force to replace them")
		}
	}
	keepCopy := false
	// Check if destination exists
	if _, err := os.Stat(destPath); err == nil && (opts.Force || opts.Update || !opts.DryRun) {
		checkConflict := !opts.Force && !opts.DryRun
		if checkConflict || opts.Update && discovery.Source.Type == SourceTypeLocalPath {
			store := opts.readMetadata(opts.SourceDir, destPath)
			key := filepath.Join(opts.Into, filepath.Base(destPath))
			meta := store.GetByPath(key)
			knownUpdate := opts.Update && meta != nil && isDiscoverySkillSource(meta, discovery.Source, skill.Path, opts.AuditProjectRoot) && meta.Group == opts.Into && !meta.Tracked && meta.EffectiveKind() == "skill"
			// Keep each selected skill's portable source without changing the
			// shared discovery root used by the next skill in the batch.
			if knownUpdate && discovery.Source.Type == SourceTypeLocalPath && !filepath.IsAbs(meta.Source) {
				fullSource, result.Source = meta.Source, meta.Source
			}
			if checkConflict {
				if knownUpdate && discovery.Source.Type.IsPackage() && !opts.Reinstall && meta.LocallyModified(destPath, opts.SourceFollow) {
					return nil, fmt.Errorf("local changes in skill %q; use --force to replace them", skill.Name)
				}
				if key := filepath.ToSlash(key); !knownUpdate && opts.KeepCopy != nil && repointsCommandSkill(discovery.Source, store.GetExact(key), destPath) {
					if meta.LocallyModified(destPath, opts.SourceFollow) {
						return nil, fmt.Errorf("local changes in skill %q; use --force to replace them", skill.Name)
					}
					keepCopy = true
				} else if !knownUpdate {
					if err := checkExistingConflict(destPath, store.GetExact(key), discovery.Source.CloneURL, fullSubdir); err != nil {
						from := filepath.Join(discoverySourceRoot(discovery), filepath.FromSlash(skill.Path))
						if opts.unrecorded = opts.unrecordedConflict(destPath, from, err); opts.unrecorded == nil {
							return nil, err
						}
					}
				}
				// nil means empty/invalid dir — safe to overwrite, fall through.
			}
		}
		if err := opts.checkReplacement(destPath); err != nil {
			return nil, err
		}
		// Replacing a folder that holds the source would delete the rest of it.
		// The same folder is fine: it is copied before it is replaced.
		if src := filepath.Join(discoverySourceRoot(discovery), filepath.FromSlash(skill.Path)); discovery.Source.Type == SourceTypeLocalPath && pathWithin(destPath, src) && !pathWithin(src, destPath) {
			return nil, fmt.Errorf("source %s is inside the install destination %s; nothing to install", src, destPath)
		}
	}

	result.SkillPath = destPath

	if opts.DryRun {
		result.Action = "would install"
		return result, nil
	}

	// A failed or blocked install keeps the previously installed version.
	place, err := newPlacement(destPath, opts)
	if err != nil {
		return nil, err
	}
	defer place.discard()
	if err := opts.metadataBatch.beginCopy(); err != nil {
		return nil, err
	}
	if err := copyDiscoveredSkill(discovery, skill, place.work, destPath); err != nil {
		return nil, err
	}
	if err := place.audit(discovery.Source, result); err != nil {
		return nil, err
	}
	if keepCopy {
		if err := opts.KeepCopy(destPath, filepath.ToSlash(filepath.Join(opts.Into, filepath.Base(destPath)))); err != nil {
			return nil, fmt.Errorf("cannot keep a copy of the installed skill: %w", err)
		}
	}
	if err := place.publish(); err != nil {
		return nil, err
	}

	if writeMeta {
		if err := writeDiscoveredSkillMetadata(discovery, skill, destPath, fullSource, fullSubdir, opts); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
		}
		if !opts.noBaseline && !opts.NoMetadata && opts.SourceDir != "" {
			if paths, ok := discovery.upstreamPaths(); ok {
				_, _ = RecordUpstream(opts.SourceDir, discovery.Source.CloneURL, discovery.Source.Branch, paths)
			}
		}
	}

	result.Action = "installed"
	return result, nil
}

// copyDiscoveredSkill copies the files of skill that install keeps into dest,
// which goes to finalDest afterwards.
func copyDiscoveredSkill(discovery *DiscoveryResult, skill SkillInfo, dest, finalDest string) error {
	// Determine source path in temp repo
	sourceRoot := discoverySourceRoot(discovery)
	srcPath := discovery.SkillDir(skill)

	// In a repo-root orchestrator (root SKILL.md + children), the root skill
	// has no directory boundary — the entire repo root is its "directory",
	// which includes project infrastructure (src/, assets/, CI, etc.) that
	// is not skill content. Copy only the SKILL.md file itself.
	//
	// Do not apply this to scoped subdir discovery: there the selected subdir
	// is the boundary, so sibling files in that subdir are legitimate skill
	// content and must still be copied.
	excludes := descendantSkillPaths(discovery, skill)
	rootIsRepoRoot := skill.Path == "." && discovery.Source != nil && (!discovery.Source.HasSubdir() || discovery.Source.Type.IsPackage() && discovery.Source.Subdir == ".")

	boundary := ""
	if discovery.Source != nil && discovery.Source.IsGit() {
		boundary = sourceRoot
	}

	if rootIsRepoRoot && excludes != nil {
		// Repo-root orchestrator: copy only SKILL.md (no directory boundary).
		if boundary != "" {
			// Checked before creating the destination, so a refusal writes nothing.
			if err := resolveWithin(boundary, filepath.Join(srcPath, "SKILL.md")); err != nil {
				return fmt.Errorf("failed to copy SKILL.md: %w", err)
			}
		}
		if err := os.MkdirAll(dest, 0755); err != nil {
			return fmt.Errorf("failed to create destination: %w", err)
		}
		if err := copyFileWithin(filepath.Join(srcPath, "SKILL.md"), filepath.Join(dest, "SKILL.md"), boundary); err != nil {
			return fmt.Errorf("failed to copy SKILL.md: %w", err)
		}
	} else if err := copyDirWithin(srcPath, dest, boundary, excludes, finalDest); err != nil {
		return fmt.Errorf("failed to copy skill: %w", err)
	}
	return nil
}

// Use the recorded source rather than a destination name supplied by an update.
func (meta *SkillMeta) setSkillFilter(dir string, skills []SkillInfo, opts ParseOptions) {
	if len(skills) < 2 {
		return
	}
	rootName := filepath.Base(meta.Subdir)
	if meta.Subdir == "" {
		source, err := ParseSourceWithOptions(meta.Source, opts)
		if err != nil {
			return
		}
		rootName = source.Name
	}
	applySkillInstallNames(skills, dir, rootName)
	root := slices.IndexFunc(skills, func(s SkillInfo) bool { return s.Path == "." })
	if root < 0 {
		return
	}
	meta.SkillFilter = skills[root].Name
	// --skill refuses a name that several skills have; "." is the root's path.
	if slices.ContainsFunc(skills, func(s SkillInfo) bool { return s.Path != "." && s.Name == meta.SkillFilter }) {
		meta.SkillFilter = "."
	}
}

func writeDiscoveredSkillMetadata(discovery *DiscoveryResult, skill SkillInfo, destPath, fullSource, fullSubdir string, opts InstallOptions) error {
	source := &Source{
		Type:     discovery.Source.Type,
		Raw:      fullSource,
		CloneURL: discovery.Source.CloneURL,
		Subdir:   fullSubdir,
		Name:     skill.Name,
		Branch:   discovery.Source.Branch,
		Commit:   discovery.Source.Commit,
		Locked:   discovery.Source.Locked,
	}
	meta := NewMetaFromSource(source)
	meta.Layout = discoveredLayout(discovery, skill)
	sourceRoot := discoverySourceRoot(discovery)
	// The recorded URL can narrow discovery to a subtree. Resolve the root
	// name among only its descendants, before --name changes the destination.
	if discovery.Source.IsGit() {
		if children := descendantSkillPaths(discovery, skill); len(children) > 0 {
			scoped := []SkillInfo{{Path: "."}}
			for rel := range children {
				scoped = append(scoped, SkillInfo{Path: rel})
			}
			meta.setSkillFilter(filepath.Join(sourceRoot, fullSubdir), scoped, opts.ParseOptions)
		}
	}
	if hash := discovery.commitHash(); hash != "" {
		meta.Version = hash
	}
	if fullSubdir != "" && !discovery.Source.Type.IsPackage() {
		meta.TreeHash = discovery.subdirTreeHash(fullSubdir)
	}
	if discovery.Source.Type.IsPackage() && !ArchiveURLRecordable(fullSource) {
		// A record without a source is not live, so reconcile drops it and any
		// declaration for this path: the copy is left unmanaged.
		meta.Source, meta.Type, meta.Subdir = "", "local", ""
	}
	if hashes, hashErr := ComputeFileHashes(destPath, opts.SourceFollow); hashErr == nil {
		meta.FileHashes = hashes
	}
	if meta.Type != "local" && discovery.Source.Type.IsPackage() {
		meta.ContentHash, _ = memberContentHash(fullSource, sourceRoot)
	}
	return opts.writeMeta(destPath, meta)
}

func installFromGitSubdir(source *Source, destPath string, result *InstallResult, opts InstallOptions) (*InstallResult, error) {
	if opts.DryRun {
		result.Action = "would clone and extract"
		return result, nil
	}

	// Clone to temp directory
	tempDir, err := os.MkdirTemp("", "skillshare-install-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer cleanupTempRepo(tempDir)

	tempRepoPath := filepath.Join(tempDir, "repo")
	var subdirPath string
	var resolved string
	var commitHash string

	// The Contents API paths below download the default branch and ignore any
	// branch, tag or commit, so they only run when none was asked for.
	hasRef := source.ref() != ""

	// Fast path 1: sparse checkout (preferred for speed if git is modern)
	// Works for GitHub and non-GitHub hosts.
	if gitSupportsSparseCheckout() {
		resolved = source.Subdir
		err := sparseCloneSubdir(source.CloneURL, resolved, tempRepoPath, source.ref(), source.authEnv(), opts.OnProgress)
		if err == nil {
			err = sparseLinksFetched(tempRepoPath, resolved, source.authEnv())
		}
		if err == nil {
			if err := submoduleError(tempRepoPath, resolved, source.authEnv()); err != nil {
				return nil, err
			}
			subdirPath = filepath.Join(tempRepoPath, resolved)
			if info, statErr := os.Stat(subdirPath); statErr != nil || !info.IsDir() {
				subdirPath = ""
				result.Warnings = append(result.Warnings, "sparse checkout install fallback: subdirectory missing after checkout")
				cleanupTempRepo(tempRepoPath)
			} else {
				source.recordCommit(tempRepoPath)
				if hash, hashErr := getGitCommit(tempRepoPath); hashErr == nil {
					commitHash = hash
				}
			}
		} else {
			result.Warnings = append(result.Warnings, fmt.Sprintf("sparse checkout install fallback: %v", err))
			cleanupTempRepo(tempRepoPath)
			subdirPath = ""
		}
	}

	// Fast path 2: GitHub/GHE Contents API
	// Fallback for when sparse checkout is unavailable or fails.
	if subdirPath == "" && !hasRef && isGitHubAPISource(source) {
		owner, repo := source.GitHubOwner(), source.GitHubRepo()
		resolved = source.Subdir
		subdirPath = filepath.Join(tempRepoPath, resolved)
		hash, dlErr := downloadGitHubDir(owner, repo, source.Subdir, subdirPath, source, opts.OnProgress)
		if dlErr == nil {
			commitHash = hash
		} else {
			result.Warnings = append(result.Warnings, fmt.Sprintf("GitHub API install fallback: %v", dlErr))
			subdirPath = ""
			cleanupTempRepo(tempRepoPath)
		}
	}

	// Fast path 2b: CNB Contents API
	if subdirPath == "" && !hasRef && isCNBAPISource(source) {
		repo := cnbRepoPath(source.CloneURL)
		resolved = source.Subdir
		subdirPath = filepath.Join(tempRepoPath, resolved)
		hash, dlErr := downloadCNBDir(repo, source.Subdir, subdirPath, source, opts.OnProgress)
		if dlErr == nil {
			commitHash = hash
		} else {
			result.Warnings = append(result.Warnings, fmt.Sprintf("CNB API install fallback: %v", dlErr))
			subdirPath = ""
			_ = os.RemoveAll(tempRepoPath)
		}
	}

	// Fast path 2b: Gitea Contents API
	if subdirPath == "" && !hasRef && isGiteaAPISource(source) {
		owner, repo := giteaOwnerRepo(source.CloneURL)
		resolved = source.Subdir
		subdirPath = filepath.Join(tempRepoPath, resolved)
		hash, dlErr := downloadGiteaDir(owner, repo, source.Subdir, subdirPath, source, opts.OnProgress)
		if dlErr == nil {
			commitHash = hash
		} else {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Gitea API install fallback: %v", dlErr))
			subdirPath = ""
			_ = os.RemoveAll(tempRepoPath)
		}
	}

	// Fallback: full clone + fuzzy subdir resolution
	if subdirPath == "" {
		cleanupTempRepo(tempRepoPath)
		if opts.OnProgress != nil {
			opts.OnProgress("Cloning repository...")
		}
		if err := cloneRepoForSource(source, tempRepoPath, source.Branch, true, opts.OnProgress); err != nil {
			return nil, downloadError(source, err)
		}
		if err := submoduleError(tempRepoPath, source.Subdir, source.authEnv()); err != nil {
			return nil, err
		}

		var err error
		resolved, err = resolveUpdateSubdir(tempRepoPath, source.Subdir, opts.recordedSubdir)
		if err != nil {
			result.upstream = listUpstream(source, tempRepoPath) // it may be renamed there
			return result, err
		}
		if resolved != source.Subdir {
			source.Subdir = resolved
			source.Name = filepath.Base(resolved)
			result.SkillName = source.Name
		}
		subdirPath = filepath.Join(tempRepoPath, resolved)
		if hash, hashErr := getGitCommit(tempRepoPath); hashErr == nil {
			commitHash = hash
		}
	}

	if opts.unlessAt != nil && resolved == opts.unlessAt.Subdir && opts.unlessAt.isAt(commitHash, tempRepoPath) {
		result.upstream = listUpstream(source, tempRepoPath)
		result.Action = "up-to-date"
		return result, nil
	}

	// Copy subdirectory to destination
	place, err := newPlacement(destPath, opts)
	if err != nil {
		return nil, err
	}
	defer place.discard()
	if err := opts.metadataBatch.beginCopy(); err != nil {
		return nil, err
	}
	if err := copyDirWithin(subdirPath, place.work, tempRepoPath, nil); err != nil {
		return nil, fmt.Errorf("failed to copy skill: %w", err)
	}

	// Security audit
	if err := place.audit(source, result); err != nil {
		return nil, err
	}
	if err := place.publish(); err != nil {
		return nil, err
	}

	// Write metadata with file hashes
	meta := NewMetaFromSource(source)
	meta.Layout = LayoutDirectory
	if commitHash != "" {
		meta.Version = commitHash
	}
	if resolved != "" {
		meta.TreeHash = getSubdirTreeHash(tempRepoPath, resolved)
	}
	if hashes, hashErr := ComputeFileHashes(destPath, opts.SourceFollow); hashErr == nil {
		meta.FileHashes = hashes
	}
	if err := opts.recordMeta(destPath, meta); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
	}
	result.upstream = listUpstream(source, tempRepoPath)

	// Check for SKILL.md
	checkSkillFile(destPath, result)

	result.Action = "cloned and extracted"
	return result, nil
}

func checkSkillFile(skillPath string, result *InstallResult) {
	skillFile := filepath.Join(skillPath, "SKILL.md")
	if _, err := os.Stat(skillFile); os.IsNotExist(err) && !holdsSkill(skillPath) {
		result.Warnings = append(result.Warnings, "no SKILL.md found in skill directory")
	}
}

// InstallAgentFromDiscovery installs a single agent (.md file) from a discovery result.
// Unlike skill install (directory copy), agent install copies a single file.
func InstallAgentFromDiscovery(discovery *DiscoveryResult, agent AgentInfo, destDir string, opts InstallOptions) (*InstallResult, error) {
	// Derive the source root from destDir + Into, not the agent's nested
	// relative path, so callers without SourceDir retain stable metadata keys.
	opts.SourceDir = skillsRootFor(filepath.Join(destDir, filepath.Base(agent.Path)), opts)
	destFile := filepath.Join(destDir, filepath.FromSlash(installAgentRelativePath(agent)))
	return installAgentFromDiscoveryInternal(discovery, agent, destFile, opts, false)
}

// UpdateInstalledAgent updates the agent installed as key (its path below
// agentsDir, without .md) from discovery. The new version replaces that file,
// wherever the repository keeps it. store is the metadata of agentsDir.
func UpdateInstalledAgent(discovery *DiscoveryResult, store *MetadataStore, agentsDir, key string, opts InstallOptions) (*InstallResult, error) {
	agent := discovery.InstalledAgent(store, key, opts.ParseOptions)
	if agent == nil {
		return nil, ErrAgentNotInRepository
	}
	opts.SourceDir = agentsDir
	destFile := filepath.Join(agentsDir, filepath.FromSlash(key)+path.Ext(agent.Path))
	return installAgentFromDiscoveryInternal(discovery, *agent, destFile, opts, true)
}

// ErrAgentNotInRepository reports an installed agent its repository no longer has.
var ErrAgentNotInRepository = errors.New("not found in repository")

// InstalledAgent returns the agent that key was installed from: the one at the
// recorded path or, when the repository moved the file, the only one with that
// name that can be it. Folders can hold different agents with the same name,
// so it returns nil when the name leaves a doubt.
func (d *DiscoveryResult) InstalledAgent(store *MetadataStore, key string, opts ParseOptions) *AgentInfo {
	entry := store.GetByPath(key)
	files := make(map[string]bool, len(d.Agents))
	for i := range d.Agents {
		if entry != nil && d.Agents[i].Path == entry.Subdir {
			return &d.Agents[i]
		}
		files[discoveredAgentFile(d, d.Agents[i])] = true
	}

	// A local install names a specific file. A namesake is not evidence of a move.
	if entry.IsLocalSource() {
		return nil
	}
	name := path.Base(key)
	taken := map[string]bool{}
	for otherKey, file := range d.otherInstalledFiles(store, entry, opts) {
		if files[file] {
			taken[file] = true
		} else if path.Base(otherKey) == name {
			return nil // it lost its file too, and either may have moved
		}
	}
	var found *AgentInfo
	for i := range d.Agents {
		agent := &d.Agents[i]
		if agent.Name != name || taken[discoveredAgentFile(d, *agent)] {
			continue
		}
		if found != nil {
			return nil
		}
		found = agent
	}
	return found
}

// otherInstalledFiles maps the agents installed from other files that discovery
// covers to the repository path of their file.
func (d *DiscoveryResult) otherInstalledFiles(store *MetadataStore, entry *MetadataEntry, opts ParseOptions) map[string]string {
	others := map[string]string{}
	if store == nil || entry == nil {
		return others
	}
	own := AgentBlobPath(entry.Source, opts)
	scope := discoveredAgentFile(d, AgentInfo{})
	for key, other := range store.Entries {
		if !repoURLsMatch(other.RepoURL, entry.RepoURL) || other.Branch != entry.Branch {
			continue
		}
		file := AgentBlobPath(other.Source, opts)
		if file != own && (scope == "" || strings.HasPrefix(file, scope+"/")) {
			others[key] = file
		}
	}
	return others
}

// computeSingleFileHash computes the sha256 hash for a single file.
func computeSingleFileHash(filePath string) (string, error) {
	return utils.FileHashFormatted(filePath)
}

// auditInstalledSkill scans the installed skill for security threats.
// It blocks installation when findings are at or above configured threshold
// unless force is enabled.
