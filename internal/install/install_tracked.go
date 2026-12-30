package install

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/resource"
	"skillshare/internal/sourcefs"
	"skillshare/internal/utils"
)

// localFileURL builds the file:// URL for a local path. A Windows drive path
// (C:/repo) needs the empty authority (file:///C:/repo), and characters such as
// spaces, '#' and '%' must be escaped because git decodes the URL.
func localFileURL(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

// localCloneSource returns the filesystem path a local source clones from: the
// plain path, or the path a file:// URL names, or "" for a remote source.
func localCloneSource(source *Source) string {
	if source.Path != "" {
		return source.Path
	}
	u, err := url.Parse(source.CloneURL)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	switch {
	case u.Host != "" && !strings.EqualFold(u.Host, "localhost"):
		p = "//" + u.Host + p // UNC: file://server/share/repo
	case len(p) > 2 && p[0] == '/' && p[2] == ':':
		p = p[1:] // file:///C:/repo
	}
	return filepath.FromSlash(p)
}

// pathWithin reports whether path is dir itself or lies below it, after
// resolving links.
func pathWithin(dir, path string) bool {
	resolve := func(p string) string {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if r, err := filepath.EvalSymlinks(p); err == nil {
			p = r
		}
		return p
	}
	rel, err := filepath.Rel(resolve(dir), resolve(path))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// normalizeTrackSource turns a local path that is a git repository into the
// file:// form that parseFileURL builds, and rejects other non-git sources.
func normalizeTrackSource(source *Source) error {
	if source.Type == SourceTypeLocalPath && IsLocalGitRepo(source.Path) {
		source.Type = SourceTypeGitHTTPS
		source.CloneURL = localFileURL(source.Path)
		return validateCloneURL(source.CloneURL)
	}
	if source.IsGit() {
		return nil
	}
	if source.Type == SourceTypeLocalPath {
		return fmt.Errorf("--track requires a git repository source; %s is not a git repository root (use file:///path for a repository URL)", source.Path)
	}
	return fmt.Errorf("--track requires a git repository source")
}

func installTrackedRepoImpl(source *Source, sourceDir string, opts InstallOptions) (*TrackedRepoResult, error) {
	if err := normalizeTrackSource(source); err != nil {
		return nil, err
	}
	if err := resolveWebRef(source); err != nil {
		return nil, err
	}
	opts.ParseOptions.CNBHosts, opts.ParseOptions.GiteaHosts = source.CNBHosts, source.GiteaHosts

	// Determine repo name: opts.Name (--name or the name recorded in config) >
	// TrackName (owner-repo, so two repos both called "skills" don't collide) >
	// source.Name. ParseSource always fills source.Name with the URL basename,
	// so it must not win over TrackName.
	repoName := opts.Name
	if repoName == "" {
		repoName = source.TrackName()
		// Before owner-repo naming the clone was _<basename>; keep using that
		// checkout when it is the same repo, so a repeat install does not clone twice.
		legacy := filepath.Join(sourceDir, opts.Into, "_"+strings.TrimPrefix(source.Name, "_"))
		if source.Name != "" && repoURLsMatch(getRemoteURL(legacy), source.CloneURL) {
			repoName = source.Name
		}
	}
	if repoName == "" {
		repoName = source.Name
	}

	// Prefix with _ to indicate tracked repo (avoid double prefix if user already added _)
	trackedName := repoName
	if !strings.HasPrefix(repoName, "_") {
		trackedName = "_" + repoName
	}
	if err := validateTrackedRepoDirName(trackedName); err != nil {
		return nil, fmt.Errorf("invalid tracked repo name %q: %w", trackedName, err)
	}
	destRel := filepath.Join(opts.Into, trackedName)
	destPath := filepath.Join(sourceDir, destRel)
	result := &TrackedRepoResult{
		RepoName: trackedName,
		RepoPath: destPath,
	}

	openSource := sourcefs.Create
	if opts.DryRun {
		openSource = sourcefs.Open
	}
	src, err := openSource(sourceDir, opts.SourceFollow)
	if opts.DryRun && os.IsNotExist(err) {
		result.Action = "would clone"
		return result, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open source directory: %w", err)
	}
	defer src.Close()
	if opts.DryRun {
		if err := src.CheckParent(destRel); err != nil {
			return nil, err
		}
		if info, err := os.Stat(filepath.Dir(destPath)); err != nil && !os.IsNotExist(err) {
			return nil, err
		} else if err == nil && !info.IsDir() {
			return nil, fmt.Errorf("--into path %q is not a directory", opts.Into)
		}
	} else if opts.Into != "" {
		if err := src.MkdirAll(filepath.FromSlash(opts.Into), 0755); err != nil {
			return nil, fmt.Errorf("failed to create --into directory: %w", err)
		}
	}

	// Check if already exists
	replacing := false
	if _, err := os.Stat(destPath); err == nil && !opts.restoreGit {
		// Tracked repos store a git remote; read it for comparison.
		existingURL := getRemoteURL(destPath)
		// A sparse checkout of the same repo holds only the subdirectories
		// installed with it, so the same URL does not mean the requested part is
		// here (#1262). An update only pulls, so it cannot add the part either.
		sameRepo := existingURL != "" && repoURLsMatch(existingURL, source.CloneURL)
		var held []string
		if sameRepo {
			held = sparseCheckoutPaths(destPath)
		}
		missing := len(held) > 0 && !sparseHolds(held, source.Subdir)
		if missing && (opts.Update || !opts.Force) {
			return nil, otherSubdirError(source, trackedName, held)
		}
		if missing {
			if dropped := droppedSparsePaths(held, source.Subdir); len(dropped) > 0 {
				result.Warnings = append(result.Warnings, fmt.Sprintf("replacing tracked repo '%s' removes %s from it", trackedName, strings.Join(dropped, ", ")))
			}
		}
		if opts.Update {
			return updateTrackedRepo(sourceDir, destPath, result, opts)
		}
		if !opts.Force {
			if sameRepo {
				return result, fmt.Errorf("%w: tracked repo '%s'. Use 'skillshare update' or --force to overwrite", ErrSkipSameRepo, trackedName)
			}
			if existingURL != "" {
				return nil, fmt.Errorf("tracked repo '%s' already exists (installed from %s). %s", trackedName, existingURL, trackedForceHint)
			}
			return nil, fmt.Errorf("tracked repo '%s' already exists. %s", trackedName, trackedForceHint)
		}
		// A local source that is, or lies inside, the destination would be
		// replaced under itself; a clone cannot carry its uncommitted work.
		if p := localCloneSource(source); p != "" && pathWithin(destPath, p) {
			return nil, fmt.Errorf("source %s is inside the install destination %s; nothing to install", p, destPath)
		}
		// Force mode - remove existing. A link is refused, even in a dry
		// run: removing it would disconnect the repo it points to.
		if err := src.CheckNoLink(destRel); err != nil {
			return nil, err
		}
		replacing = true
	}

	if opts.DryRun {
		result.Action = "would clone"
		return result, nil
	}

	// Clone tracked repos with a download-optimized strategy first, then
	// fallback to the legacy full clone for compatibility.
	// Prefer CLI --branch over source.Branch (from config); both beat empty.
	cloneBranch := opts.Branch
	if cloneBranch == "" {
		cloneBranch = source.Branch
	}
	// Clone beside the destination and move it in only after every check
	// passed, so a failure never costs the existing repo, and cleanup never
	// removes a destination another installer created meanwhile.
	stamp := strconv.FormatInt(time.Now().UnixNano(), 36)
	cloneRel := filepath.Join(filepath.Dir(destRel), ".skillshare-clone-"+stamp)
	clonePath := filepath.Join(sourceDir, cloneRel)
	installed := false
	defer func() {
		if !installed {
			_ = src.RemoveAll(cloneRel)
		}
	}()
	// A tag or commit SHA has no branch for `git pull` to follow. A SHA fails
	// at clone (--branch rejects it); a tag clones but leaves HEAD detached.
	if err := cloneTrackedRepoForSource(source, clonePath, cloneBranch, opts.OnProgress); err != nil {
		if IsCommitSHA(cloneBranch) {
			return nil, errTrackedNeedsBranch(cloneBranch)
		}
		return nil, downloadError(source, err)
	}
	if isDetachedHead(clonePath) {
		return nil, errTrackedNeedsBranch(cloneBranch)
	}
	if source.Commit != "" {
		if err := resetTrackedToCommit(clonePath, source.Commit, source.authEnv()); err != nil {
			return nil, err
		}
	}

	if source.HasSubdir() {
		if err := submoduleError(clonePath, source.Subdir, source.authEnv()); err != nil {
			return nil, err
		}
	}

	if opts.restoreGit {
		// Discard cached checkout sizes so Git compares synced LF files by
		// content even when core.autocrlf wrote CRLF in the staging clone.
		if _, err := gitOutput(clonePath, "read-tree", "HEAD"); err != nil {
			return nil, fmt.Errorf("cannot compare the files with upstream, so nothing was changed: %q", err.Error())
		}
		paths, err := readStatusPaths(clonePath, destPath)
		if err != nil {
			return nil, fmt.Errorf("cannot compare the files with upstream, so nothing was changed: %q", err.Error())
		}
		if len(paths) > 0 {
			names := make([]string, 0, len(paths))
			for p := range paths {
				names = append(names, strconv.Quote(p))
			}
			slices.Sort(names)
			if len(names) > 20 {
				names = append(names[:20], fmt.Sprintf("and %d more", len(names)-20))
			}
			return nil, fmt.Errorf("files differ from upstream: %s; nothing was changed", strings.Join(names, ", "))
		}
	}
	if err := checkoutLinksWithin(clonePath); err != nil {
		return nil, err
	}

	// Discover skills in the cloned repo. Include root SKILL.md so the count
	// matches what `skillshare sync` will see: every SKILL.md inside a tracked
	// repo (root and nested alike) becomes an independent skill on sync.
	skills := discoverSkillsByDirectory(clonePath, true)
	result.SkillCount = len(skills)
	for _, skill := range skills {
		if skill.Path == "." {
			skill.Name = trackedName // the root skill is named after its directory, not the staging one
		}
		result.Skills = append(result.Skills, skill.Name)
	}
	result.Warnings = append(result.Warnings, SubmoduleWarnings(clonePath, source.authEnv())...)

	// Also discover agents in the tracked repo
	agents := discoverAgents(clonePath, len(skills) > 0)
	if opts.Kind == "agent" && len(agents) == 0 {
		agents = looseTrackedAgents(clonePath, skills)
	}
	result.AgentCount = len(agents)
	if len(agents) > 0 {
		for _, agent := range agents {
			result.Agents = append(result.Agents, agent.Name)
		}
		result.Warnings = append(result.Warnings, agentsFoundNote(len(agents)))
	}

	// Tracking a kind the repository lacks would report success with nothing to
	// sync. An empty repository may still be tracked to follow what it adds.
	if opts.Kind == "agent" && len(agents) == 0 || opts.Kind == "skill" && len(skills) == 0 && len(agents) > 0 {
		return nil, &TrackedKindMissingError{
			Kind:   opts.Kind,
			Skills: len(skills),
			Agents: len(agents),
			Local:  localCloneSource(source) != "",
		}
	}

	if len(skills) == 0 && len(agents) == 0 {
		result.Warnings = append(result.Warnings, "no SKILL.md files or agents found in repository")
	} else if len(skills) == 0 {
		// Only agents found — not a warning, just informational
	}

	// Security audit on the entire tracked repo. Accepted findings are keyed by
	// the final path, not the staging one.
	opts.AuditAcceptRoot, opts.AuditAcceptPath = opts.auditAcceptTarget(destPath)
	if err := auditTrackedRepo(clonePath, result, opts); err != nil {
		return nil, err
	}

	if opts.restoreGit {
		if err := src.Rename(filepath.Join(cloneRel, ".git"), filepath.Join(destRel, ".git")); err != nil {
			return nil, fmt.Errorf("cannot add Git data (.git): %w", err)
		}
	} else if replacing {
		// Keep the old repo until the new one is in place, as SwapStagedIntoSource does.
		backup := filepath.Join(filepath.Dir(destRel), ".skillshare-"+filepath.Base(destRel)+".old."+stamp)
		if err := src.Rename(destRel, backup); err != nil {
			return nil, fmt.Errorf("failed to move the existing repo aside: %w", err)
		}
		if err := src.Rename(cloneRel, destRel); err != nil {
			if restoreErr := src.Rename(backup, destRel); restoreErr != nil {
				return nil, fmt.Errorf("failed to move the new clone into place: %w; the previous repo is left at %s: %v", err, backup, restoreErr)
			}
			return nil, fmt.Errorf("failed to move the new clone into place: %w", err)
		}
		if err := src.RemoveAll(backup); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to remove the previous repo %s: %v", backup, err))
		}
	} else if err := src.Rename(cloneRel, destRel); err != nil {
		return nil, fmt.Errorf("failed to move the new clone into place: %w", err)
	}
	installed = !opts.restoreGit           // a restore leaves the clone's files to clean up
	if replacing && opts.Kind != "agent" { // RecordTrackedAgentRepo records those
		if err := recordTrackedSource(sourceDir, destRel); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to record the new source: %v", err))
		}
	}

	// Auto-add to .gitignore to prevent committing tracked repo contents
	gitignoreEntry := trackedName
	if opts.Into != "" {
		gitignoreEntry = filepath.Join(opts.Into, trackedName)
	}
	if err := UpdateGitIgnore(sourceDir, gitignoreEntry); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to update .gitignore: %v", err))
	}

	result.Action = "cloned"
	return result, nil
}

func agentsFoundNote(n int) string { return fmt.Sprintf("%d agent(s) found in tracked repo", n) }

// sparseCheckoutPaths lists the paths a sparse checkout holds, or nil when the
// checkout is complete.
func sparseCheckoutPaths(repoPath string) []string {
	// Unquoted, so a non-ASCII path compares equal to the subdir.
	out, err := gitBytesOutput(repoPath, nil, "-c", "core.quotePath=false", "sparse-checkout", "list")
	if err != nil {
		return nil // "this worktree is not sparse"
	}
	var paths []string
	for _, line := range strings.Split(string(out), "\n") {
		if p := sparseRel(strings.TrimSpace(line)); p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

// sparseHolds reports whether a sparse checkout of the held paths has subdir.
// It reads the paths, not the disk: a checkout of skills/a also creates
// skills, and an update can remove a held folder upstream dropped.
func sparseHolds(held []string, subdir string) bool {
	subdir = sparseRel(subdir)
	if subdir == "" {
		return false // never the whole repository
	}
	for _, p := range held {
		if sparseCovers(p, subdir) {
			return true
		}
	}
	return false
}

// sparseCovers reports whether a checkout of dir holds p.
func sparseCovers(dir, p string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// sparseRel puts a subdirectory in one form for comparing, the form git
// lists sparse paths in; empty for the whole repository.
func sparseRel(subdir string) string {
	s := strings.Trim(strings.ReplaceAll(subdir, "\\", "/"), "/")
	if s == "" {
		return ""
	}
	return path.Clean(s)
}

// recordTrackedSource updates the record of the skills repo at rel, which was
// replaced. Reconcile only fills in what is missing.
func recordTrackedSource(sourceDir, rel string) error {
	store, err := LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		return err
	}
	entry := store.GetByPath(filepath.ToSlash(rel))
	if entry == nil {
		return nil
	}
	repoPath := filepath.Join(sourceDir, rel)
	branch, err := currentBranch(repoPath)
	if err != nil {
		return err
	}
	entry.Source, entry.Branch = OriginToRecord(repoPath), branch
	return store.Save(sourceDir)
}

// droppedSparsePaths lists the held paths a checkout of subdir would not hold;
// a checkout of the whole repository holds them all.
func droppedSparsePaths(held []string, subdir string) []string {
	subdir = sparseRel(subdir)
	if subdir == "" {
		return nil
	}
	var dropped []string
	for _, p := range held {
		if !sparseCovers(subdir, p) {
			dropped = append(dropped, p)
		}
	}
	return dropped
}

// TrackedPartMissingError refuses to track a part of a repository that the
// existing sparse checkout of it does not hold (#1262). Skipping it as already
// installed would install nothing, and the --force that message suggested
// drops what the checkout held.
type TrackedPartMissingError struct {
	Repo    string   // the tracked repo folder, such as _owner-repo
	Held    []string // the subdirectories the checkout holds
	Want    string   // the requested subdirectory; empty for the whole repository
	Dropped []string // the held subdirectories replacing the checkout removes
}

func (e *TrackedPartMissingError) Error() string {
	want := e.Want
	if want == "" {
		want = "the whole repository"
	}
	msg := fmt.Sprintf("tracked repo '%s' holds only %s from this repository, not %s. To install %s as a separate copy, run the same install without --track and --name. To replace the tracked repo and any local changes in it, run it with --force and without --update.",
		e.Repo, strings.Join(e.Held, ", "), want, want)
	if len(e.Dropped) > 0 {
		msg += fmt.Sprintf(" Replacing it removes %s.", strings.Join(e.Dropped, ", "))
	}
	return msg
}

// looseTrackedAgents finds the agents of a repository that holds skills and
// keeps its agents outside an agents/ folder. Sync delivers every .md file of a
// tracked repo without that folder; those of a skill in a folder of its own are
// the skill's, not agents.
func looseTrackedAgents(repoPath string, skills []SkillInfo) []AgentInfo {
	if info, err := os.Stat(filepath.Join(repoPath, "agents")); err == nil && info.IsDir() {
		return nil
	}
	var agents []AgentInfo
	for _, agent := range scanAgentDir(repoPath, repoPath) {
		parts := strings.Split(agent.Path, "/")
		inSkill := slices.ContainsFunc(skills, func(s SkillInfo) bool {
			return strings.HasPrefix(agent.Path, s.Path+"/")
		})
		if !inSkill && !slices.ContainsFunc(parts, utils.IsHidden) && !resource.ConventionalExcludes[agent.FileName] {
			agents = append(agents, agent)
		}
	}
	return agents
}

// HoldsOnlySkills reports whether the repository at repoPath has skills and no
// agents.
func HoldsOnlySkills(repoPath string) bool {
	skills := discoverSkillsByDirectory(repoPath, true)
	return len(skills) > 0 && len(discoverAgents(repoPath, true)) == 0 && len(looseTrackedAgents(repoPath, skills)) == 0
}

// TrackedKindMissingError refuses to track a repository for a kind of resource
// it does not hold.
type TrackedKindMissingError struct {
	Kind   string // the requested kind, "skill" or "agent"
	Skills int    // the skills the repository holds
	Agents int    // the agents it holds
	Local  bool   // the repository is on this machine
}

func (e *TrackedKindMissingError) Error() string {
	holds := "no skills or agents"
	if e.Skills > 0 {
		holds = fmt.Sprintf("%d skill(s) and no agents", e.Skills)
	} else if e.Agents > 0 {
		holds = fmt.Sprintf("%d agent(s) and no skills", e.Agents)
	}
	msg := fmt.Sprintf("no %ss to track: this repository holds %s", e.Kind, holds)
	if e.Local {
		msg += " (only committed files count)"
	}
	return msg
}

func otherSubdirError(source *Source, trackedName string, held []string) error {
	return &TrackedPartMissingError{
		Repo:    trackedName,
		Held:    held,
		Want:    sparseRel(source.Subdir),
		Dropped: droppedSparsePaths(held, source.Subdir),
	}
}

func errTrackedNeedsBranch(ref string) error {
	return fmt.Errorf("tracked repos must follow a branch; %q is a tag or commit — install without --track to pin it", ref)
}

// updateTrackedRepo performs git pull on an existing tracked repo
func updateTrackedRepo(sourceDir, repoPath string, result *TrackedRepoResult, opts InstallOptions) (*TrackedRepoResult, error) {
	if !IsGitRepo(repoPath) {
		return nil, fmt.Errorf("'%s' is not a git repository", repoPath)
	}
	// A pull would merge upstream into the checked-out branch (#1172).
	if branch, tracked, off := OffTrackedBranch(sourceDir, repoPath); off {
		return nil, fmt.Errorf("'%s' is not on its tracked branch (%s); switch back to update it", result.RepoName, OffBranchReason(branch, tracked))
	}

	if opts.DryRun {
		result.Action = "would update (git pull)"
		return result, nil
	}

	unlock, err := LockCheckout(repoPath)
	if err != nil {
		return nil, err
	}
	defer unlock()

	if err := checkFollowedCheckoutClean(repoPath, opts); err != nil {
		return nil, err
	}

	candidate, err := StageGitUpdate(repoPath, false, opts.ParseOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to stage update: %w", err)
	}
	defer candidate.Close()
	if err := gitPull(candidate.Path, AuthEnvForURL(getRemoteURL(repoPath), opts.ParseOptions), opts.OnProgress); err != nil {
		return nil, fmt.Errorf("failed to update: %w", NameRefusedOriginLogin(repoPath, err))
	}

	if err := auditTrackedRepoUpdate(candidate, result, opts); err != nil {
		return nil, err
	}

	// Re-discover skills (include root so count matches `sync` view).
	skills := discoverSkillsByDirectory(repoPath, true)
	result.SkillCount = len(skills)
	for _, skill := range skills {
		result.Skills = append(result.Skills, skill.Name)
	}
	result.Warnings = append(result.Warnings, SubmoduleWarnings(repoPath, nil)...)

	// Also discover agents in the tracked repo
	agents := discoverAgents(repoPath, len(skills) > 0)
	result.AgentCount = len(agents)
	if len(agents) > 0 {
		for _, agent := range agents {
			result.Agents = append(result.Agents, agent.Name)
		}
		result.Warnings = append(result.Warnings, agentsFoundNote(len(agents)))
	}

	result.Action = "updated"
	return result, nil
}

// cloneRepoFull performs a full git clone (quiet mode for cleaner output)
func cloneRepoFull(url, destPath, branch string, onProgress ProgressCallback) error {
	args := []string{"clone"}
	if onProgress != nil {
		args = append(args, "--progress")
	} else {
		args = append(args, "--quiet")
	}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	args = append(args, "--", url, destPath)
	return runGitCommandWithProgress(args, "", authEnv(url), onProgress)
}

func cloneTrackedRepoForSource(source *Source, destPath, branch string, onProgress ProgressCallback) error {
	err := cloneTrackedRepoForParsedSource(source, destPath, branch, onProgress)
	if err == nil {
		return nil
	}
	if !shouldRetryNestedGitLabURL(err) {
		return err
	}

	var lastErr error
	for _, fallback := range cloneFallbackSourcesForNestedGitLabURL(source) {
		if cleanupErr := removeAll(destPath); cleanupErr != nil && !os.IsNotExist(cleanupErr) {
			return fmt.Errorf("clone failed (%v), and cleanup before fallback failed: %w", err, cleanupErr)
		}
		if onProgress != nil {
			onProgress("Clone failed; retrying as a nested GitLab repository...")
		}
		fallbackErr := cloneTrackedRepoForParsedSource(&fallback, destPath, branch, onProgress)
		if fallbackErr == nil {
			*source = fallback
			return nil
		}
		lastErr = fallbackErr
	}

	if lastErr != nil {
		return fmt.Errorf("%w (nested GitLab fallback also failed: %v)", err, lastErr)
	}
	return err
}

// cloneTrackedRepo clones a tracked repository with an optimized payload first
// and falls back to full clone when the remote does not support partial/shallow
// capabilities.
//
// When subdir is provided, sparse checkout is attempted first to reduce payload
// while preserving .git for future tracked updates.
func cloneTrackedRepo(url, subdir, destPath, branch string, onProgress ProgressCallback) error {
	return cloneTrackedRepoWithEnv(url, subdir, destPath, branch, authEnv(url), onProgress)
}

func cloneTrackedRepoForParsedSource(source *Source, destPath, branch string, onProgress ProgressCallback) error {
	if source == nil {
		return fmt.Errorf("nil source")
	}
	return cloneTrackedRepoWithEnv(source.CloneURL, source.Subdir, destPath, branch, source.authEnv(), onProgress)
}

func cloneTrackedRepoWithEnv(url, subdir, destPath, branch string, extraEnv []string, onProgress ProgressCallback) error {
	subdir = strings.TrimSpace(subdir)
	if subdir != "" && gitSupportsSparseCheckout() {
		if onProgress != nil {
			onProgress("Preparing sparse checkout...")
		}
		if err := sparseCloneSubdir(url, subdir, destPath, branch, extraEnv, onProgress); err == nil {
			checkedSubdir := strings.TrimLeft(subdir, "/")
			if checkedSubdir == "" {
				return nil
			}
			if info, statErr := os.Stat(filepath.Join(destPath, checkedSubdir)); statErr == nil && info.IsDir() {
				return nil
			}
			if cleanupErr := removeAll(destPath); cleanupErr != nil {
				return fmt.Errorf("sparse checkout produced no subdirectory %q, and cleanup failed: %w", subdir, cleanupErr)
			}
			if onProgress != nil {
				onProgress("Sparse checkout path missing; retrying standard clone...")
			}
		} else if shouldFallbackSparseTrackedClone(err) {
			// sparseCloneSubdir may have already created destPath. Clean it before
			// falling back to a standard clone strategy.
			if cleanupErr := removeAll(destPath); cleanupErr != nil {
				return fmt.Errorf("sparse checkout failed (%v), and cleanup failed: %w", err, cleanupErr)
			}
			if onProgress != nil {
				onProgress("Sparse checkout unavailable; retrying standard clone...")
			}
		} else {
			return err
		}
	}

	args := []string{
		"clone",
		"--filter=blob:none",
		"--depth", "1",
		"--single-branch",
	}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	if onProgress != nil {
		args = append(args, "--progress")
	} else {
		args = append(args, "--quiet")
	}
	args = append(args, "--", url, destPath)

	err := runGitCommandWithProgress(args, "", extraEnv, onProgress)
	if err == nil {
		return nil
	}
	if !shouldFallbackTrackedClone(err) {
		return err
	}
	if onProgress != nil {
		onProgress("Remote lacks partial clone support; retrying standard clone...")
	}
	return cloneRepoWithEnv(url, destPath, branch, false, extraEnv, onProgress)
}

// isAuthOrAccessError returns true for auth failures and access denials that
// should NOT trigger a fallback clone strategy (retrying won't help).
func isAuthOrAccessError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	if IsAuthError(s) {
		return true
	}
	low := strings.ToLower(s)
	return strings.Contains(low, "permission denied") ||
		strings.Contains(low, "repository not found")
}

func shouldFallbackSparseTrackedClone(err error) bool {
	if err == nil {
		return false
	}
	if isAuthOrAccessError(err) {
		return false
	}

	// For compatibility, fallback to the legacy tracked clone flow for
	// capability, sparse-path, and server-specific sparse checkout errors.
	return true
}

func shouldFallbackTrackedClone(err error) bool {
	if err == nil {
		return false
	}
	if isAuthOrAccessError(err) {
		return false
	}

	low := strings.ToLower(err.Error())
	capabilityHints := []string{
		"does not support",
		"not support",
		"filter",
		"shallow",
		"depth",
		"single-branch",
		"partial clone",
		"dumb http",
	}
	for _, hint := range capabilityHints {
		if strings.Contains(low, hint) {
			return true
		}
	}
	return false
}

// GetUpdatableSkills returns skill names that have metadata with a remote source.
// It walks subdirectories recursively so nested skills are found.
