package install

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/sourcewalk"
)

// InstallOptions configures the install behavior
type InstallOptions struct {
	// Commands runs the install command of a command source; nil refuses it.
	Commands *CommandRunner
	// KeepCopy saves the skill at path before a command source replaces one that
	// the same CLI provides; nil refuses, as for any other existing skill.
	KeepCopy         func(path, name string) error
	restoreGit       bool
	Name             string // Override skill name
	Kind             string // "skill", "agent", or "" (auto-detect)
	Force            bool   // Overwrite existing
	DryRun           bool   // Preview only
	Update           bool   // Update existing installation
	Track            bool   // Install as tracked repository (preserves .git)
	OnProgress       ProgressCallback
	Skills           []string          // Select specific skills from multi-skill repo (comma-separated)
	AgentNames       []string          // Select specific agents from repo (comma-separated)
	Exclude          []string          // Skills to exclude from installation (comma-separated)
	All              bool              // Install all discovered skills without prompting
	Yes              bool              // Auto-accept all prompts (equivalent to --all for multi-skill repos)
	Into             string            // Install into subdirectory (e.g. "frontend" or "frontend/react")
	SkipAudit        bool              // Skip security audit entirely
	AuditVerbose     bool              // Print full audit findings in CLI output (default is compact summary)
	AuditThreshold   string            // Block threshold: CRITICAL/HIGH/MEDIUM/LOW/INFO
	AuditProjectRoot string            // Project root for project-mode audit rule resolution
	Quiet            bool              // Suppress per-skill output in InstallFromConfig
	Branch           string            // Git branch to clone from (empty = remote default)
	SourceDir        string            // Skills root dir for centralized metadata (set by caller)
	Lock             *Lock             // Pinned commits for InstallFromConfig (project mode); nil = follow the branch
	Moved            map[string]string // What FollowTeamMoves moved before InstallFromConfig: new path -> old path

	// Committed reports the skills whose files came with the project from Git,
	// for InstallFromConfig; nil = none.
	Committed func(name string) bool

	ParseOptions ParseOptions // Explicit credential host policy for existing checkouts

	// AuditOverride lets an install proceed despite audit findings at/above the
	// block threshold. Deliberately separate from Force, which only means
	// "overwrite what is already there" and is set unconditionally by updates
	// — routing the audit gate through Force would disable it there.
	AuditOverride bool
	// AuditConfirm is asked once per resource when its findings reach the
	// block threshold and AuditOverride is unset. Yes lets the install through
	// and records the accepted findings, as --force does; nil, no or an error
	// blocks. Only the CLI sets it, and only on a terminal.
	AuditConfirm func(*AuditGateResult) (bool, error)
	// Reinstall makes a batch update copy every skill again even when its
	// recorded commit or tree hash already matches upstream (update --force).
	// A git-installed skill is reset to upstream instead of pulled, discarding
	// local edits.
	Reinstall bool
	// MergeBase makes an update 3-way merge the local edits onto the new
	// version instead of replacing them (update --merge). It is the record
	// of the installed version, which the merge uses as its base. The record
	// written afterwards is the upstream one, so the skill stays modified.
	MergeBase *MetadataEntry
	// AuditAcceptRoot/AuditAcceptPath override where accepted audit findings
	// are looked up and recorded. Staged installs audit a temp directory, so
	// they point these at the final destination to keep metadata keys stable.
	AuditAcceptRoot string
	AuditAcceptPath string
	// skillFileOnly makes a local install copy only SKILL.md. Updates set it
	// to keep the shape of a collection root installed that way.
	skillFileOnly bool
	// recordedSubdir is the repository folder an update's install came from. When
	// the source's own path is gone, only this folder may stand in for it: another
	// skill of the same name is not the installed one.
	recordedSubdir string
	// UpdateAll marks an update of everything, which nobody aimed at one item. A
	// folder of skills is then left alone when its source has not changed, and
	// refused with a FolderKeptError when the update would delete one of its
	// skills or bring one back.
	UpdateAll       bool
	UpdateScopeFlag string // Explicit CLI scope for folder replacement advice
	// UpdateName spells a source-relative path for the update command in that advice; nil leaves it as it is
	UpdateName func(rel string) string
	// RecordGone makes an update whose skill is gone upstream record what the
	// repository holds now, as a batch update does. The caller must report
	// NewUpstream, since check then no longer lists those skills.
	RecordGone bool
	// CatchBatchSignals lets CLI updates finish saving a batch on interrupt.
	// A server must leave process signals alone.
	CatchBatchSignals bool
	// StopBatch is MetadataBatchOptions.Stop for UpdateSkillsFromRepo and
	// InstallFromConfig, which leaves process signals alone when it is set.
	StopBatch func() bool
	// KeepUnrecorded makes InstallFromConfig leave every folder without a record
	// alone, also one that holds the declared skill (install --frozen).
	KeepUnrecorded bool
	// unlessAt stops an install whose fetch is what this entry records, before
	// anything is copied or audited; its action is then "up-to-date".
	unlessAt *MetadataEntry
	// unrecorded refuses a destination folder that has no record. An install of
	// the same files, such as one an earlier run could not record, adds its
	// record instead.
	unrecorded error
	// noBaseline leaves the source's upstream baseline alone: the install is a
	// step of a larger one, or of an update that records it once itself.
	noBaseline          bool
	metadataQueue       *[]metadataWrite
	metadataBatch       *MetadataBatch
	beforeMetadataBatch func()

	// SourceFollow is the operation's follow policy for SourceDir, so writes
	// pass through followed first-level links; nil follows none.
	SourceFollow *sourcewalk.Follow

	// NoMetadata leaves .metadata.json alone: the skill stays local to this
	// machine, outside the record a Git-shared source publishes (#1041).
	NoMetadata bool
}

// recordMeta writes meta for the skill at destPath to the metadata store,
// unless the install keeps the skill out of it.
func (o InstallOptions) recordMeta(destPath string, meta *SkillMeta) error {
	if o.NoMetadata {
		return nil
	}
	return o.writeMeta(destPath, meta)
}

func (o InstallOptions) writeMeta(destPath string, meta *SkillMeta) error {
	if o.metadataQueue != nil {
		if o.metadataBatch != nil && o.SourceDir != "" && filepath.Clean(o.SourceDir) != o.metadataBatch.sourceDir {
			return WriteMetaToStore(o.SourceDir, destPath, meta)
		}
		if len(*o.metadataQueue) == 0 && o.beforeMetadataBatch != nil {
			o.beforeMetadataBatch()
		}
		if o.metadataBatch != nil {
			o.metadataBatch.queue(destPath, meta)
		} else {
			*o.metadataQueue = append(*o.metadataQueue, metadataWrite{destPath, meta})
		}
		return nil
	}
	return WriteMetaToStore(o.SourceDir, destPath, meta)
}

func (o InstallOptions) readMetadata(sourceDir, destPath string) *MetadataStore {
	if o.metadataBatch != nil {
		return o.metadataBatch.readMetadata(sourceDir, destPath)
	}
	return LoadMetadataOrNew(sourceDir)
}

// auditAcceptTarget returns the (sourceDir, path) pair used to key accepted
// audit findings for an install landing at path.
func (o InstallOptions) auditAcceptTarget(path string) (string, string) {
	if o.AuditAcceptPath != "" {
		return o.AuditAcceptRoot, o.AuditAcceptPath
	}
	return o.SourceDir, path
}

// auditConfirmFor returns AuditConfirm for the resource that lands at path,
// naming it in the result it passes on; nil when no confirmation is set.
func (o InstallOptions) auditConfirmFor(path string) func(*AuditGateResult) (bool, error) {
	if o.AuditConfirm == nil {
		return nil
	}
	root, accept := o.auditAcceptTarget(path)
	name := filepath.Base(accept)
	if _, rel, ok := acceptedKeyPath(root, accept); ok {
		name = rel
	}
	return func(g *AuditGateResult) (bool, error) {
		g.Name = name
		return o.AuditConfirm(g)
	}
}

// IsAgentMode returns true if explicitly installing agents.
func (o InstallOptions) IsAgentMode() bool { return o.Kind == "agent" }

// HasAgentFilter returns true if specific agents were requested via -a flag.
func (o InstallOptions) HasAgentFilter() bool { return len(o.AgentNames) > 0 }

// ShouldInstallAll returns true if all discovered skills should be installed without prompting.
func (o InstallOptions) ShouldInstallAll() bool { return o.All || o.Yes }

// HasSkillFilter returns true if specific skills were requested via --skill flag.
func (o InstallOptions) HasSkillFilter() bool { return len(o.Skills) > 0 }

// InstallResult reports the outcome of an installation
type InstallResult struct {
	SkillName      string
	SkillPath      string
	Source         string
	Action         string // "cloned", "copied", "updated", "skipped"
	Warnings       []string
	AuditThreshold string
	AuditRiskScore int
	AuditRiskLabel string
	AuditSkipped   bool
	// NewUpstream lists the skills added to the source repository since the
	// last install or update from it, which this update did not install. It
	// is set by an update of a git skill whose repository was listed, and
	// with RecordGone also beside the error for a skill gone from there.
	NewUpstream []NewUpstreamSkill

	// upstream is what the clone behind this install said the repository
	// holds; Install records it once the install is done.
	upstream *upstreamListing
}

// upstreamListing is the skill list of a source repository at one moment.
type upstreamListing struct {
	source *Source
	paths  []string
}

// SkillInfo represents a discovered skill in a repository
type SkillInfo struct {
	Name        string // Install name (directory name, or frontmatter for generic containers)
	Path        string // Relative path from repo root
	License     string // License from SKILL.md frontmatter (if any)
	Description string // Description from SKILL.md frontmatter (if any)
}

// AgentInfo represents a discovered agent (.md file) in a repository
type AgentInfo struct {
	Name     string // Agent name (filename without .md)
	Path     string // Relative path from repo root (e.g. "agents/tutor.md")
	FileName string // Filename (e.g. "tutor.md")
}

// DiscoveryResult contains discovered skills and agents from a repository
type DiscoveryResult struct {
	RepoPath   string      // Temp directory where repo was cloned
	Skills     []SkillInfo // Discovered skills
	Agents     []AgentInfo // Discovered agents
	Source     *Source     // Original source
	CommitHash string      // Source commit hash when available
	Warnings   []string    // Non-fatal warnings during discovery

	// upstream caches the repository's skill list for the baseline, which a
	// batch of installs from one discovery would otherwise list again for each.
	upstream     []string
	upstreamDone bool

	// commitDone avoids re-running `git rev-parse HEAD` per skill when
	// CommitHash is empty (e.g. non-git folders or API fallbacks).
	commitDone     bool
	fallbackCommit string

	// treeIndex caches HEAD's tree, blob, and symlink entries from a single
	// `git ls-tree -r -t -z --full-tree HEAD` call, shared across subdir
	// tree-hash lookups, agent blob-hash lookups, and upstream path listing.
	treeIndex     *repoTreeIndex
	treeIndexDone bool

	// listing marks a clone that holds only what discovery reads. FetchSelected
	// downloads the rest; installing without it would copy half a skill.
	listing bool
}

// HasAgents reports whether the discovery found any agents.
func (d *DiscoveryResult) HasAgents() bool {
	return len(d.Agents) > 0
}

// HasSkills reports whether the discovery found any skills.
func (d *DiscoveryResult) HasSkills() bool {
	return len(d.Skills) > 0
}

// IsMixed reports whether the discovery found both skills and agents.
func (d *DiscoveryResult) IsMixed() bool {
	return d.HasSkills() && d.HasAgents()
}

// SkillDir is the directory in the fetched tree that skill was discovered in.
// It is the fetched root itself for a root skill (skill.Path "."), and below
// the selected subdirectory for a subdir discovery, where SkillInfo.Path is
// relative to that subdirectory.
func (d *DiscoveryResult) SkillDir(skill SkillInfo) string {
	dir := discoverySourceRoot(d)
	if d.Source != nil && d.Source.HasSubdir() {
		dir = filepath.Join(dir, filepath.FromSlash(d.Source.Subdir))
	}
	return filepath.Join(dir, filepath.FromSlash(skill.Path))
}

// TrackedRepoResult reports the outcome of a tracked repo installation
type TrackedRepoResult struct {
	RepoName       string   // Name of the tracked repo (e.g., "_team-skills")
	RepoPath       string   // Full path to the repo
	SkillCount     int      // Number of skills discovered
	Skills         []string // Names of discovered skills
	AgentCount     int      // Number of agents discovered
	Agents         []string // Names of discovered agents
	Action         string   // "cloned", "updated", "skipped"
	Warnings       []string
	AuditThreshold string
	AuditRiskScore int
	AuditRiskLabel string
	AuditSkipped   bool
}

// ErrSkipSameRepo is returned when the destination skill already exists and
// was installed from the same repository. Callers should treat this as a
// friendly skip, not a hard failure.
var ErrSkipSameRepo = errors.New("already installed from same repo")

const (
	forceRetry = `To overwrite, run the same install again with --force ("Force overwrite" in the dashboard).`
	forceHint  = forceRetry + ` --force replaces everything the install selects and accepts its audit findings; to replace only one, select it with -s <name> instead of --all or --yes.`
	// --track takes no selection.
	trackedForceHint = forceRetry + ` --force replaces the whole repo and accepts its audit findings.`
)

// checkExistingConflict compares the repo_url and subdir recorded for an
// existing skill with the incoming source. recorded is the skill's entry in
// the source's .metadata.json, or nil; skills installed before that store
// existed keep a sidecar meta file instead. Returns:
//   - nil when the directory is empty/invalid (caller should overwrite)
//   - ErrSkipSameRepo when it is the same skill of the same repo (caller should skip gracefully)
//   - a descriptive error otherwise, or when no record is found (real conflict)
func checkExistingConflict(destPath string, recorded *MetadataEntry, incomingCloneURL, incomingSubdir string) error {
	repoURL, subdir := "", ""
	if recorded != nil {
		repoURL, subdir = recorded.RepoURL, recorded.Subdir
	}
	if repoURL == "" {
		if meta, err := ReadMeta(destPath); err == nil && meta != nil {
			repoURL, subdir = meta.RepoURL, meta.Subdir
		}
	}
	if repoURL == "" {
		// No record — check if directory is truly empty.
		if dirIsEmpty(destPath) {
			return nil
		}
		if err := groupFolderConflict(destPath); err != nil {
			return err
		}
		// Non-empty directory without a record — unknown origin.
		err := fmt.Errorf("already exists. %s", forceHint)
		if recorded == nil {
			return unrecordedError{err}
		}
		return err // recorded from a local folder
	}

	// Updating a skill installed from ".../skills/" records "skills//name".
	if repoURLsMatch(repoURL, incomingCloneURL) && path.Clean(subdir) == path.Clean(incomingSubdir) {
		return fmt.Errorf("%w: use 'skillshare update' or --force to overwrite", ErrSkipSameRepo)
	}

	// Another repo, or another skill of it — real conflict with provenance info.
	return fmt.Errorf("already exists (installed from %s). %s", repoURL, forceHint)
}

// groupFolderConflict refuses a folder that is no skill but holds other skills, because
// --force would delete them all. The dashboard offers Force overwrite for errors that
// start with "already exists", so this one does not.
func groupFolderConflict(destPath string) error {
	if _, err := os.Stat(filepath.Join(destPath, "SKILL.md")); err != nil && hasDescendantSkillFile(destPath) {
		return errors.New("a folder with this name holds other skills. Install under another name (--name) or into another folder (--into); --force would delete those skills")
	}
	return nil
}

// dirIsEmpty returns true if the directory has no entries (or only OS junk
// like .DS_Store). Returns false for non-directories or read errors.
func dirIsEmpty(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name() == ".DS_Store" {
			continue
		}
		return false
	}
	return true
}

// repoURLsMatch compares two clone URLs, normalizing trailing ".git" and
// protocol differences (https vs git@). Returns false when either URL is empty.
func repoURLsMatch(a, b string) bool {
	na, nb := normalizeCloneURL(a), normalizeCloneURL(b)
	return na != "" && nb != "" && na == nb
}

// CloneURLKey returns the form every clone URL of one repository shares
// (no scheme, user or ".git", lower case), or "" for an empty URL.
func CloneURLKey(u string) string {
	u = strings.TrimSpace(u)
	scheme, _, _ := strings.Cut(u, "://")
	switch strings.ToLower(scheme) {
	case "http", "https", "ssh":
		remote, err := url.Parse(u)
		if err != nil || remote.Hostname() == "" {
			return ""
		}
		host := remote.Host
		if remote.Scheme == "ssh" && remote.Port() == "22" {
			host = strings.TrimSuffix(host, ":22")
		}
		repo := strings.TrimSuffix(strings.TrimSuffix(remote.EscapedPath(), "/"), ".git")
		return strings.ToLower(host + repo)
	}
	return normalizeCloneURL(u)
}

// sameCloneURL is repoURLsMatch without regard to a login: a clone's origin has
// the one it was cloned with, and a declared source has none.
func sameCloneURL(a, b string) bool {
	key := CloneURLKey(a)
	return key != "" && key == CloneURLKey(b)
}

func normalizeCloneURL(u string) string {
	u = strings.TrimSpace(u)
	u = strings.TrimSuffix(u, ".git")
	u = strings.TrimSuffix(u, "/")
	// user@github.com:owner/repo → github.com/owner/repo
	if at := strings.Index(u, "@"); at > 0 && !strings.Contains(u, "://") {
		u = u[at+1:]
		u = strings.Replace(u, ":", "/", 1)
	}
	// https://github.com/owner/repo → github.com/owner/repo
	u = strings.TrimPrefix(u, "https://")
	u = strings.TrimPrefix(u, "http://")
	return strings.ToLower(u)
}

// removeAll is a test hook used by audit/install paths.
var removeAll = os.RemoveAll

var removeTempRepoPath = os.RemoveAll

func cleanupTempRepo(path string) {
	if path == "" {
		return
	}
	if err := removeTempRepoPath(path); err != nil {
		slog.Warn("failed to clean up temp repo", "path", path, "error", err)
	}
}

// Install executes the installation from source to destination.
// This file is intentionally a thin facade; implementation lives in split files.
func Install(source *Source, destPath string, opts InstallOptions) (*InstallResult, error) {
	if err := checkRecordable(skillsRootFor(destPath, opts), opts); err != nil {
		return nil, err
	}
	result, err := installImpl(source, destPath, opts)
	if (err == nil || opts.Update && opts.RecordGone) && result != nil && result.upstream != nil && !opts.DryRun && !opts.NoMetadata && !opts.noBaseline {
		result.NewUpstream = recordUpstreamListing(skillsRootFor(destPath, opts), result.upstream)
	}
	return result, err
}

// DiscoverFromGit clones a repository and discovers skills inside it.
func DiscoverFromGit(source *Source) (*DiscoveryResult, error) {
	return discoverFromGitImpl(source)
}

// DiscoverFromGitWithProgress clones a repository and discovers skills inside it
// while optionally streaming git progress output.
func DiscoverFromGitWithProgress(source *Source, onProgress ProgressCallback) (*DiscoveryResult, error) {
	return discoverFromGitWithProgressImpl(source, onProgress)
}

// DiscoverFromGitSubdir clones a repository and discovers skills in the source subdir.
func DiscoverFromGitSubdir(source *Source) (*DiscoveryResult, error) {
	return discoverFromGitSubdirImpl(source)
}

// DiscoverFromGitSubdirWithProgress clones a repository and discovers skills in
// the source subdir while optionally streaming git progress output.
func DiscoverFromGitSubdirWithProgress(source *Source, onProgress ProgressCallback) (*DiscoveryResult, error) {
	return discoverFromGitSubdirWithProgressImpl(source, onProgress)
}

// TrackKindAmbiguousError is returned by InferTrackedKind when a tracked
// install targets a repository that contains both skills and agents and the
// caller did not pass an explicit kind. It carries the discovered counts so
// the UI can present a kind picker without re-cloning.
type TrackKindAmbiguousError struct {
	Skills int
	Agents int
}

func (e *TrackKindAmbiguousError) Error() string {
	return "tracked install is ambiguous for mixed repositories; pass --kind skill or --kind agent"
}

// InferTrackedKind determines which resource kind a tracked install should use.
// Pure-agent repositories resolve to "agent". Mixed repositories must specify
// the kind explicitly to avoid ambiguous install roots; in that case the
// returned error is a *TrackKindAmbiguousError carrying the discovered counts.
func InferTrackedKind(source *Source, explicitKind string) (string, error) {
	if source.Type.IsPackage() {
		return "", fmt.Errorf("archive and command sources cannot be tracked")
	}
	if err := normalizeTrackSource(source); err != nil {
		return "", err
	}
	if scopeToAgentFile(source); source.AgentFile != "" {
		return "", fmt.Errorf("--track needs a repository or directory, not the agent file '%s'", path.Join(source.Subdir, source.AgentFile))
	}

	if explicitKind == "skill" || explicitKind == "agent" {
		return explicitKind, nil
	}

	var (
		discovery *DiscoveryResult
		err       error
	)
	if source.HasSubdir() {
		discovery, err = DiscoverFromGitSubdir(source)
	} else {
		discovery, err = DiscoverFromGit(source)
	}
	if err != nil {
		return "", err
	}
	defer CleanupDiscovery(discovery)

	switch {
	case discovery.HasSkills() && discovery.HasAgents():
		return "", &TrackKindAmbiguousError{
			Skills: len(discovery.Skills),
			Agents: len(discovery.Agents),
		}
	case discovery.HasAgents() && !discovery.HasSkills():
		return "agent", nil
	default:
		return "skill", nil
	}
}

// DiscoverLocal inspects a local directory and discovers skills and agents.
func DiscoverLocal(source *Source) (*DiscoveryResult, error) {
	return discoverLocalImpl(source)
}

// CleanupDiscovery removes temporary resources created by discovery.
func CleanupDiscovery(result *DiscoveryResult) {
	cleanupDiscoveryImpl(result)
}

// InstallFromDiscovery installs one selected skill from a discovery result.
func InstallFromDiscovery(discovery *DiscoveryResult, skill SkillInfo, destPath string, opts InstallOptions) (*InstallResult, error) {
	if err := checkRecordable(skillsRootFor(destPath, opts), opts); err != nil {
		return nil, err
	}
	return installFromDiscoveryImpl(discovery, skill, destPath, opts)
}

// checkRecordable refuses an install whose record could not be saved beside
// those already in dir. A batch is checked at its start; its save checks again.
func checkRecordable(dir string, opts InstallOptions) error {
	if opts.NoMetadata || opts.metadataQueue != nil && len(*opts.metadataQueue) > 0 {
		return nil
	}
	if opts.metadataBatch != nil && opts.metadataBatch.isChecked(dir) {
		return nil
	}
	if err := CheckMetadata(dir); err != nil {
		return err
	}
	if opts.metadataBatch != nil {
		opts.metadataBatch.markChecked(dir)
	}
	return nil
}

// InstallTrackedRepo clones a git repository as a tracked repo.
func InstallTrackedRepo(source *Source, sourceDir string, opts InstallOptions) (*TrackedRepoResult, error) {
	if err := checkRecordable(sourceDir, opts); err != nil {
		return nil, err
	}
	opts.SourceDir = sourceDir // callers may name the skills folder for an agent repository
	return installTrackedRepoImpl(source, sourceDir, opts)
}

// GetUpdatableSkills returns skill names that have metadata with a remote source.
func GetUpdatableSkills(sourceDir string) ([]string, error) {
	return getUpdatableSkillsImpl(sourceDir)
}

// GetTrackedRepos returns tracked repositories in the source directory as
// slash paths relative to it (org/_team), on every OS. An optional walk policy
// follows first-level source links; omitted, none are.
func GetTrackedRepos(sourceDir string, walk ...sourcewalk.Options) ([]string, error) {
	var opts sourcewalk.Options
	if len(walk) > 0 {
		opts = walk[0]
	}
	return getTrackedReposImpl(sourceDir, opts, false)
}

// GetTrackedAgentRepos is GetTrackedRepos for an agents source.
func GetTrackedAgentRepos(agentsDir string) ([]string, error) {
	repos, err := GetTrackedRepos(agentsDir)
	return slices.DeleteFunc(repos, func(repo string) bool {
		return !IsAgentCheckout(filepath.Join(agentsDir, filepath.FromSlash(repo)))
	}), err
}

// AllTrackedRepos is GetTrackedRepos for a caller that must not miss one: it
// fails when part of dir cannot be read.
func AllTrackedRepos(dir string) ([]string, error) {
	return getTrackedReposImpl(dir, sourcewalk.Options{}, true)
}

// GetMissingTrackedRepos returns tracked metadata entries whose repo clone is absent.
// An optional walk policy recognizes existing followed source checkouts.
func GetMissingTrackedRepos(sourceDir string, walks ...sourcewalk.Options) ([]TrackedRepoMeta, error) {
	return getMissingTrackedReposImpl(sourceDir, walks...)
}
