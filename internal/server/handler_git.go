package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/memory"
)

type gitStatusResponse struct {
	GitInstalled   bool     `json:"gitInstalled"`
	IsRepo         bool     `json:"isRepo"`
	HasRemote      bool     `json:"hasRemote"`
	Branch         string   `json:"branch"`
	IsDirty        bool     `json:"isDirty"`
	Files          []string `json:"files"`
	SourceDir      string   `json:"sourceDir"`
	Scope          string   `json:"scope"`
	ScopeMismatch  bool     `json:"scopeMismatch"`
	MismatchScope  string   `json:"mismatchScope,omitempty"`
	MismatchDir    string   `json:"mismatchDir,omitempty"`
	RemoteURL      string   `json:"remoteURL,omitempty"`
	HeadHash       string   `json:"headHash,omitempty"`
	HeadMessage    string   `json:"headMessage,omitempty"`
	TrackingBranch string   `json:"trackingBranch,omitempty"`
	// Ahead counts commits no remote-tracking branch has yet, i.e. what a push uploads.
	Ahead int `json:"ahead"`
	// Behind counts upstream commits HEAD lacks as of the last fetch, i.e. what a pull brings in.
	Behind int `json:"behind"`
	// NestedRepos are subdirectories with their own .git that commit as empty
	// submodules. ConfigTracked means config.yaml leaked into version control;
	// it is set only when scope == "root".
	NestedRepos   []string `json:"nestedRepos"`
	ConfigTracked bool     `json:"configTracked"`
}

// handleGitStatus returns the git status of the source directory
func (s *Server) handleGitStatus(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	src, ok := s.gitSource(w)
	if !ok {
		s.mu.RUnlock()
		return
	}
	scope := s.cfg.GitRoot
	mScope, mDir, mismatch := s.cfg.GitRootMismatch()
	skills := s.cfg.EffectiveSkillsSource()
	s.mu.RUnlock()
	if scope == "" {
		scope = "skills"
	}
	resp := gitStatusResponse{
		GitInstalled:  git.IsInstalled(),
		SourceDir:     src,
		Scope:         scope,
		ScopeMismatch: mismatch,
		MismatchScope: mScope,
		MismatchDir:   mDir,
		Files:         make([]string, 0),
		NestedRepos:   make([]string, 0),
	}

	// Without git on PATH every other probe is a raw exec failure; report it
	// plainly and stop so the UI can show a clear "git not installed" notice.
	if !resp.GitInstalled {
		writeJSON(w, resp)
		return
	}

	resp.IsRepo = git.IsRepo(src)
	if !resp.IsRepo {
		writeJSON(w, resp)
		return
	}

	resp.HasRemote = git.HasRemote(src)

	if branch, err := git.GetCurrentBranch(src); err == nil {
		resp.Branch = branch
	}

	// What a commit would include, so that disabling a repo by hand counts too.
	if status, err := git.PreviewStatus(src, git.SourcePathspec(src, skills)...); err == nil && status != "" {
		resp.IsDirty = true
		resp.Files = strings.Split(status, "\n")
		for i, line := range resp.Files {
			if len(line) > 3 {
				resp.Files[i] = line[:3] + memory.Loggable(line[3:])
			}
		}
	}

	if url, err := git.GetRemoteURL(src); err == nil {
		resp.RemoteURL = url
	}

	if hash, err := git.GetCurrentHash(src); err == nil {
		resp.HeadHash = hash
	}

	if msg, err := git.GetHeadMessage(src); err == nil {
		resp.HeadMessage = msg
	}

	if tb, err := git.GetTrackingBranch(src); err == nil {
		resp.TrackingBranch = tb
	}

	if resp.HasRemote {
		resp.Ahead = git.AheadCount(src)
		resp.Behind = git.BehindCount(src)
	}

	if nested, err := git.NestedRepos(src, skills); err == nil {
		resp.NestedRepos = nested
	}
	if scope == "root" {
		resp.ConfigTracked = git.IsConfigTracked(src)
	}

	writeJSON(w, resp)
}

type setGitRootRequest struct {
	Scope     string `json:"scope"`
	RemoteURL string `json:"remoteURL,omitempty"`
}

// handleSetGitRoot changes the git_root scope: it initializes a git repo at the
// new scope directory if absent (with a scope-aware .gitignore), optionally
// wires the "origin" remote on that repo, persists the scope to config, and
// returns the updated git status. It does NOT relocate an existing repo —
// switching scope creates/uses a repo at the target directory, mirroring the
// CLI's `skillshare init --git-root <scope> [--remote <url>]` behavior.
func (s *Server) handleSetGitRoot(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, "git_root is only available in global mode")
		return
	}
	if !git.IsInstalled() {
		writeError(w, http.StatusBadRequest, "git is not installed or not in PATH")
		return
	}

	var body setGitRootRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if !config.ValidGitRoot(body.Scope) || body.Scope == "" {
		writeError(w, http.StatusBadRequest, "invalid scope (want: skills, agents, extras, or root)")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	dir := config.ScopeDir(s.cfg, body.Scope)
	remote := strings.TrimSpace(body.RemoteURL)
	if _, err := git.InitScopeRepo(dir, body.Scope, remote != ""); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize git at scope: "+err.Error())
		return
	}

	// Optionally wire the remote on the just-initialized scope repo.
	if remote != "" {
		if err := git.SetOrAddRemote(dir, remote); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to set git remote: "+err.Error())
			return
		}
	}

	// Persist the scope. "skills" is the default — store it as empty to keep
	// config.yaml clean and consistent with the CLI.
	if body.Scope == "skills" {
		s.cfg.GitRoot = ""
	} else {
		s.cfg.GitRoot = body.Scope
	}
	if err := s.saveAndReloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Otherwise the files skillshare itself wrote would block the first pull.
	// The CLI's init commits them too.
	commitError := ""
	if err := git.CommitScaffold(dir, body.Scope); err != nil {
		commitError = err.Error()
	}

	s.writeOpsLog("git-root", "ok", start, map[string]any{"scope": body.Scope}, commitError)

	writeJSON(w, map[string]any{
		"success":     true,
		"scope":       body.Scope,
		"gitRoot":     dir,
		"commitError": commitError,
	})
}

type gitBranchesResponse struct {
	Current    string   `json:"current"`
	Local      []string `json:"local"`
	Remote     []string `json:"remote"`
	IsDirty    bool     `json:"isDirty"`
	DirtyFiles []string `json:"dirtyFiles"`
}

// handleGitBranches returns local/remote branches for the source directory.
// Pass ?fetch=true to run git fetch first (discovers new remote branches).
func (s *Server) handleGitBranches(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	src, ok := s.gitSource(w)
	skills := s.cfg.EffectiveSkillsSource()
	s.mu.RUnlock()
	if !ok {
		return
	}

	if !git.IsRepo(src) {
		writeError(w, http.StatusBadRequest, "source directory is not a git repository")
		return
	}

	// Optional: fetch from remote first to discover new branches
	if r.URL.Query().Get("fetch") == "true" && git.HasRemote(src) {
		if err := git.FetchWithEnv(src, git.AuthEnvForRepo(src, s.parseOpts())); err != nil {
			writeError(w, http.StatusInternalServerError, "git fetch failed: "+err.Error())
			return
		}
	}

	resp := gitBranchesResponse{
		Local:      make([]string, 0),
		Remote:     make([]string, 0),
		DirtyFiles: make([]string, 0),
	}

	if branch, err := git.GetCurrentBranch(src); err == nil {
		resp.Current = branch
	}

	if local, err := git.ListLocalBranches(src); err == nil && len(local) > 0 {
		resp.Local = local
	}

	if remote, err := git.ListRemoteBranches(src); err == nil && len(remote) > 0 {
		resp.Remote = remote
	}

	if files, err := git.GetDirtyFiles(src, git.SourcePathspec(src, skills)...); err == nil {
		resp.IsDirty = len(files) > 0
		resp.DirtyFiles = files
	}

	writeJSON(w, resp)
}

type checkoutRequest struct {
	Branch string `json:"branch"`
}

type checkoutResponse struct {
	Success bool   `json:"success"`
	Branch  string `json:"branch"`
	Message string `json:"message"`
}

// handleGitCheckout switches to a different branch
func (s *Server) handleGitCheckout(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body checkoutRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Branch == "" {
		writeError(w, http.StatusBadRequest, "branch is required")
		return
	}

	src, ok := s.gitSource(w)
	if !ok {
		return
	}

	if !git.IsRepo(src) {
		writeError(w, http.StatusBadRequest, "source directory is not a git repository")
		return
	}

	// Dirty check
	files, err := git.GetDirtyFiles(src, s.sourcePathspec(src)...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check git status: "+err.Error())
		return
	}
	if len(files) > 0 {
		resp := map[string]any{
			"error":      "working tree has uncommitted changes — commit or stash before switching branches",
			"isDirty":    true,
			"dirtyFiles": files,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
		return
	}

	// Fetch before checkout only when the branch is not local yet.
	if !git.HasLocalBranch(src, body.Branch) && git.HasRemote(src) {
		if err := git.FetchWithEnv(src, git.AuthEnvForRepo(src, s.parseOpts())); err != nil {
			s.writeOpsLog("checkout", "error", start, map[string]any{
				"branch": body.Branch,
				"scope":  "ui",
			}, err.Error())
			writeError(w, http.StatusInternalServerError, "git fetch failed: "+err.Error())
			return
		}
	}

	// Checkout
	if err := git.Checkout(src, body.Branch); err != nil {
		s.writeOpsLog("checkout", "error", start, map[string]any{
			"branch": body.Branch,
			"scope":  "ui",
		}, err.Error())
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("checkout", "ok", start, map[string]any{
		"branch": body.Branch,
		"scope":  "ui",
	}, "")

	writeJSON(w, checkoutResponse{
		Success: true,
		Branch:  body.Branch,
		Message: "switched to branch " + body.Branch,
	})
}

type pushRequest struct {
	Message string `json:"message"`
	DryRun  bool   `json:"dryRun"`
}

type pushResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	DryRun  bool   `json:"dryRun"`
	// Warnings are also in Message, for clients that show only that.
	Warnings []string `json:"warnings,omitempty"`
	// NotBackedUp are the sources outside the repo. The dashboard words them, so they are not in Message.
	NotBackedUp []config.UnbackedSource `json:"notBackedUp,omitempty"`
}

// handleGitCommit stages and commits changes without pushing.
func (s *Server) handleGitCommit(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body pushRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	src, ok := s.gitSource(w)
	if !ok {
		return
	}

	if !git.IsRepo(src) {
		writeError(w, http.StatusBadRequest, "source directory is not a git repository")
		return
	}

	if _, blocked := s.gitScopeGuard(w, src, body.DryRun); blocked {
		return
	}

	getStatus := git.CommitStatus
	if body.DryRun {
		getStatus = git.PreviewStatus
	}
	status, err := getStatus(src, s.sourcePathspec(src)...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get git status: "+err.Error())
		return
	}
	warnings := git.IgnoredSkillWarnings(src, s.cfg.EffectiveSkillsSource())
	if status == "" {
		s.writeOpsLog("commit", "ok", start, map[string]any{
			"summary": "nothing to commit",
			"dry_run": body.DryRun,
			"scope":   "ui",
		}, "")
		writeJSON(w, pushResponse{Success: true, Message: stagingMessage("nothing to commit (working tree clean)", warnings), Warnings: warnings, DryRun: body.DryRun})
		return
	}
	if err := git.CheckConflicts(src); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if body.DryRun {
		warnings = append(warnings, git.SourceLinkWarnings(src, s.cfg.EffectiveSkillsSource(), "commit")...)
		s.writeOpsLog("commit", "ok", start, map[string]any{
			"summary": "dry run",
			"dry_run": true,
			"scope":   "ui",
		}, "")
		writeJSON(w, pushResponse{Success: true, Message: stagingMessage("dry run: would stage and commit changes", warnings), Warnings: warnings, DryRun: true})
		return
	}

	if err := git.StageAll(src, s.cfg.EffectiveSkillsSource(), "commit", func(w string) { warnings = append(warnings, w) }); err != nil {
		writeError(w, http.StatusInternalServerError, stagingMessage("failed to stage changes: "+err.Error(), warnings))
		return
	}

	msg := body.Message
	if msg == "" {
		msg = "Update skills"
	}
	if memoryGitBlocked(w, git.CheckMemoryIndex(src, s.cfg)) {
		return
	}
	if err := git.Commit(src, msg); err != nil {
		writeError(w, http.StatusInternalServerError, stagingMessage(err.Error(), warnings))
		return
	}

	s.writeOpsLog("commit", "ok", start, map[string]any{
		"message": msg,
		"dry_run": false,
		"scope":   "ui",
	}, "")

	writeJSON(w, pushResponse{Success: true, Message: stagingMessage("committed successfully", warnings), Warnings: warnings})
}

// handlePush commits pending changes, then pushes every commit the remote
// does not have yet. The first push sets upstream.
func (s *Server) handlePush(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body pushRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	src, ok := s.gitSource(w)
	if !ok {
		return
	}

	if !git.IsRepo(src) {
		writeError(w, http.StatusBadRequest, "source directory is not a git repository")
		return
	}
	if !git.HasRemote(src) {
		writeError(w, http.StatusBadRequest, "no git remote configured")
		return
	}
	if s.pushHistoryGuard(w, src) {
		return
	}

	unbacked, blocked := s.gitScopeGuard(w, src, body.DryRun)
	if blocked {
		return
	}

	getStatus := git.CommitStatus
	if body.DryRun {
		getStatus = git.PreviewStatus
	}
	status, err := getStatus(src, s.sourcePathspec(src)...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get git status: "+err.Error())
		return
	}
	ahead := git.AheadCount(src)
	warnings := git.IgnoredSkillWarnings(src, s.cfg.EffectiveSkillsSource())
	if status == "" && ahead == 0 {
		s.writeOpsLog("push", "ok", start, map[string]any{
			"summary": "nothing to push",
			"dry_run": body.DryRun,
			"scope":   "ui",
		}, "")
		writeJSON(w, pushResponse{Success: true, Message: stagingMessage("nothing to push (working tree clean)", warnings), Warnings: warnings, DryRun: body.DryRun, NotBackedUp: unbacked})
		return
	}
	if status != "" {
		if err := git.CheckConflicts(src); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if body.DryRun {
		if status != "" {
			warnings = append(warnings, git.SourceLinkWarnings(src, s.cfg.EffectiveSkillsSource(), "push")...)
		}
		s.writeOpsLog("push", "ok", start, map[string]any{
			"summary": "dry run",
			"dry_run": true,
			"scope":   "ui",
		}, "")
		msg := "dry run: would stage, commit, and push changes"
		if status == "" {
			msg = fmt.Sprintf("dry run: would push %d commit(s)", ahead)
		}
		writeJSON(w, pushResponse{Success: true, Message: stagingMessage(msg, warnings), Warnings: warnings, DryRun: true, NotBackedUp: unbacked})
		return
	}

	msg := body.Message
	if msg == "" {
		msg = "Update skills"
	}
	args := map[string]any{"message": msg, "dry_run": false, "scope": "ui"}
	fail := func(err error) {
		s.writeOpsLog("push", "error", start, args, err.Error())
		writeError(w, http.StatusInternalServerError, stagingMessage(err.Error(), warnings))
	}

	if status != "" {
		if err := git.StageAll(src, s.cfg.EffectiveSkillsSource(), "push", func(w string) { warnings = append(warnings, w) }); err != nil {
			fail(fmt.Errorf("failed to stage changes: %w", err))
			return
		}
		if memoryGitBlocked(w, git.CheckMemoryIndex(src, s.cfg)) {
			return
		}
		if err := git.Commit(src, msg); err != nil {
			fail(err)
			return
		}
	} else {
		args["message"] = "" // nothing new was committed
	}

	if s.pushHistoryGuard(w, src) {
		return
	}
	if err := git.PushRemoteWithAuth(src, s.parseOpts()); err != nil {
		if errors.Is(err, git.ErrPushRejected) {
			// The UI offers a pull for this code.
			s.writeOpsLog("push", "error", start, args, err.Error())
			writeCodedError(w, http.StatusConflict, "push_rejected", stagingMessage(err.Error(), warnings), nil)
			return
		}
		fail(err)
		return
	}

	s.writeOpsLog("push", "ok", start, args, "")
	writeJSON(w, pushResponse{Success: true, Message: stagingMessage("pushed successfully", warnings), Warnings: warnings, NotBackedUp: unbacked})
}

func memoryGitBlocked(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	var secret *git.MemorySecretError
	if errors.As(err, &secret) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		writeJSON(w, map[string]any{"error": err.Error(), "error_code": "memory_secret_git", "error_params": map[string][]string{"paths": secret.Paths}})
	} else {
		writeError(w, http.StatusInternalServerError, err.Error())
	}
	return true
}

// Check history before staging and again before uploading new commits.
func (s *Server) pushHistoryGuard(w http.ResponseWriter, src string) bool {
	err := git.CheckPushHistory(src, s.cfg, s.parseOpts())
	var historyErr *git.UnpushedConfigHistoryError
	if errors.As(err, &historyErr) {
		writeCodedError(w, http.StatusConflict, "unpushed_config_history", err.Error(), nil)
		return true
	}
	return memoryGitBlocked(w, err)
}

// gitSource validates the configured git_root scope and returns the directory
// git operations run on. On an invalid scope it writes a 400 and returns
// ok=false — mirroring the CLI's resolveGitRoot, so a hand-edited bad git_root
// can't silently fall back to the skills scope (ScopeDir's default). Callers
// must hold at least s.mu.RLock.
func (s *Server) gitSource(w http.ResponseWriter) (string, bool) {
	if !config.ValidGitRoot(s.cfg.GitRoot) {
		writeError(w, http.StatusBadRequest,
			"invalid git_root \""+s.cfg.GitRoot+"\" (valid: "+strings.Join(config.ValidGitRoots, ", ")+")")
		return "", false
	}
	return s.cfg.EffectiveGitRoot(), true
}

// sourcePathspec keeps leftover staging folders out of the source repo's status.
// Callers must hold at least s.mu.RLock.
func (s *Server) sourcePathspec(src string) []string {
	return git.SourcePathspec(src, s.cfg.EffectiveSkillsSource())
}

// gitScopeGuard checks the scope's repo before staging (server-side parity with
// the CLI push sweep). It blocks the request with a 400 when nested git repos
// would upload as empty submodules or when the commit would delete the files of
// a source that moved out of the repo and, at the root scope, keeps config.yaml
// untracked. The config mutation runs only on a real request — on dry-run the
// guard is strictly read-only so a preview never writes .gitignore or rewrites
// the index. Returns the sources the repo does not back up, and
// blocked=true once it has written an error response.
func (s *Server) gitScopeGuard(w http.ResponseWriter, src string, dryRun bool) (unbacked []config.UnbackedSource, blocked bool) {
	if nested, err := git.NestedRepos(src, s.cfg.EffectiveSkillsSource()); err == nil && len(nested) > 0 {
		writeError(w, http.StatusBadRequest,
			"nested git repositories must be disabled before committing (they upload as empty submodules): "+strings.Join(nested, ", "))
		return nil, true
	}
	folders, unbacked := s.cfg.GitRootSources()
	if err := git.CheckMovedSources(src, folders); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return nil, true
	}
	if memoryGitBlocked(w, git.CheckMemoryChanges(src, s.cfg)) {
		return nil, true
	}
	if dryRun {
		return unbacked, false
	}
	if err := git.SettleDisabledRepos(src); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to prepare disabled repositories: "+err.Error())
		return nil, true
	}
	if s.cfg.GitRoot == "root" {
		_, _ = git.EnsureConfigUntracked(src)
	}
	return unbacked, false
}

type absorbNestedRequest struct {
	Subdirs []string `json:"subdirs"`
}

// handleAbsorbNested disables nested git repos under the git scope by renaming
// each <sub>/.git to <sub>/.git.disabled, so the directory's files get tracked
// normally instead of as an empty submodule. Global mode only; each
// subdir must match a currently-detected nested repo (this also blocks path
// traversal).
func (s *Server) handleAbsorbNested(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, "git_root is only available in global mode")
		return
	}

	var body absorbNestedRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if len(body.Subdirs) == 0 {
		writeError(w, http.StatusBadRequest, "no subdirectories specified")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	src, ok := s.gitSource(w)
	if !ok {
		return
	}

	allowed := make(map[string]bool)
	if nested, err := git.NestedRepos(src, s.cfg.EffectiveSkillsSource()); err == nil {
		for _, n := range nested {
			allowed[n] = true
		}
	}

	disabled := make([]string, 0, len(body.Subdirs))
	for _, sub := range body.Subdirs {
		if !allowed[sub] {
			writeError(w, http.StatusBadRequest, "not a detected nested repository: "+sub)
			return
		}
		if err := git.DisableNestedRepo(src, sub); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to disable "+sub+": "+err.Error())
			return
		}
		disabled = append(disabled, sub)
	}

	s.writeOpsLog("git-absorb-nested", "ok", start, map[string]any{"subdirs": disabled}, "")

	writeJSON(w, map[string]any{"success": true, "disabled": disabled})
}

type pullResponse struct {
	Success     bool               `json:"success"`
	UpToDate    bool               `json:"upToDate"`
	Commits     []git.CommitInfo   `json:"commits"`
	Stats       git.DiffStats      `json:"stats"`
	SyncResults []syncTargetResult `json:"syncResults"`
	DryRun      bool               `json:"dryRun"`
	Message     string             `json:"message,omitempty"`
	Warnings    []string           `json:"warnings,omitempty"`
	Unmatched   []unmatchedInclude `json:"unmatched,omitempty"`
	SharedNames []sharedName       `json:"shared_names,omitempty"`
}

// handlePull pulls changes and syncs to targets
func (s *Server) handlePull(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body struct {
		DryRun bool `json:"dryRun"`
		// Force replaces local files with the remote on a first pull instead of merging.
		Force      bool                `json:"force"`
		Resolution *git.PullResolution `json:"resolution"`
		// AlwaysSync syncs targets even when nothing new was pulled, as the
		// CLI's push --pull does (the dashboard's Sync both ways).
		AlwaysSync bool `json:"alwaysSync"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); errors.Is(err, errBodyTooLarge) {
		return
	}

	src, ok := s.gitSource(w)
	if !ok {
		return
	}

	if !git.IsRepo(src) {
		writeError(w, http.StatusBadRequest, "source directory is not a git repository")
		return
	}
	if !git.HasRemote(src) {
		writeError(w, http.StatusBadRequest, "no git remote configured")
		return
	}

	// The CLI or a second dashboard may be pulling into the same checkout.
	if !body.DryRun {
		unlock, err := install.LockCheckout(src)
		if err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		defer unlock()
	}

	// Check dirty
	changes, err := git.GetStatus(src, s.sourcePathspec(src)...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check git status: "+err.Error())
		return
	}
	if changes != "" {
		writeError(w, http.StatusBadRequest, "working tree has uncommitted changes — commit or stash before pulling")
		return
	}

	if body.DryRun {
		s.writeOpsLog("pull", "ok", start, map[string]any{
			"summary": "dry run",
			"dry_run": true,
			"scope":   "ui",
		}, "")
		writeJSON(w, pullResponse{Success: true, DryRun: true, Message: "dry run: would pull and sync"})
		return
	}

	// A branch without upstream (e.g. a repo created here with a remote added
	// later) is attached to the remote default branch first, like the CLI.
	var info *git.UpdateInfo
	remoteTracksConfig := false
	if git.HasUpstream(src) {
		// Root scope keeps this machine's config.yaml when the remote tracks
		// one: Git would otherwise replace the ignored file (#353). A first
		// pull refuses that case instead (ErrRemoteTracksConfig).
		restoreConfig := func() (bool, error) { return false, nil }
		if s.cfg.GitRoot == "root" {
			if restoreConfig, err = git.KeepLocalConfig(src); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		info, err = git.PullWithResolution(src, body.Resolution, s.parseOpts())
		// A restore failure joins the pull's own error so a conflict is still
		// reported as one and the failure is logged below.
		var restoreErr error
		remoteTracksConfig, restoreErr = restoreConfig()
		err = errors.Join(err, restoreErr)
	} else {
		if body.Resolution != nil {
			writeError(w, http.StatusBadRequest, "conflict resolution requires an upstream branch")
			return
		}
		info, err = git.FirstPull(src, body.Force, s.parseOpts())
	}
	if errors.Is(err, git.ErrNoRemoteBranches) {
		// Sync both ways pushes on this code, like push --pull.
		writeCodedError(w, http.StatusBadRequest, "remote_empty", "the remote has no branches yet; push first", nil)
		return
	}
	if errors.Is(err, git.ErrRemoteTracksConfig) {
		writeCodedError(w, http.StatusBadRequest, "remote_tracks_config",
			"the remote repository tracks machine-specific config.yaml; untrack it on the remote via 'skillshare push' before pulling", nil)
		return
	}
	if err != nil {
		s.writeOpsLog("pull", "error", start, map[string]any{"dry_run": false, "force": body.Force, "scope": "ui"}, err.Error())
		var conflict *git.PullConflictError
		if errors.As(err, &conflict) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			writeJSON(w, map[string]any{"error": err.Error(), "error_code": "pull_conflict", "error_params": conflict})
			return
		}
		if errors.Is(err, git.ErrMergeFailed) {
			// The UI offers a force pull for this code.
			writeCodedError(w, http.StatusConflict, "merge_failed", "git pull failed: "+err.Error(), nil)
			return
		}
		if strings.Contains(err.Error(), "Permission denied") {
			// Usually files a sudo run left owned by root; the UI shows how to take them back.
			writeCodedError(w, http.StatusInternalServerError, "permission_denied", "git pull failed: "+err.Error(), map[string]string{"path": src})
			return
		}
		writeError(w, http.StatusInternalServerError, "git pull failed: "+err.Error())
		return
	}

	resp := pullResponse{
		Success:     true,
		UpToDate:    info.UpToDate,
		Commits:     info.Commits,
		Stats:       info.Stats,
		SyncResults: make([]syncTargetResult, 0),
	}
	if resp.Commits == nil {
		resp.Commits = make([]git.CommitInfo, 0)
	}
	if remoteTracksConfig {
		resp.Warnings = append(resp.Warnings, "The remote tracks config.yaml; kept this machine's copy. Push to remove it from the remote.")
	}

	// Sync what the pulled scope holds, as the CLI does. Skills always sync
	// from the skills source, whatever directory git_root points at.
	syncPulledExtras := func() {
		if err := s.validateExtra(); err != nil {
			resp.Warnings = append(resp.Warnings, fmt.Sprintf("extras sync failed: %v", err))
			return
		}
		for _, extra := range s.syncExtras("", false, false) {
			for _, msg := range extra.Warnings {
				resp.Warnings = append(resp.Warnings, fmt.Sprintf("extras %s: %s", extra.Name, msg))
			}
			for _, t := range extra.Targets {
				for _, msg := range append([]string{t.Error}, t.Errors...) {
					if msg != "" {
						resp.Warnings = append(resp.Warnings, fmt.Sprintf("extras sync failed for %s (%s): %s", extra.Name, t.Target, msg))
					}
				}
				for _, msg := range t.Warnings {
					resp.Warnings = append(resp.Warnings, fmt.Sprintf("extras %s (%s): %s", extra.Name, t.Target, msg))
				}
			}
		}
	}
	switch scope := s.cfg.GitRoot; {
	case info.UpToDate && !body.AlwaysSync:
	case scope == "extras":
		syncPulledExtras()
	default:
		kind := "" // root holds both, plus extras below
		if scope == "" || scope == "skills" {
			kind = kindSkill
		} else if scope == "agents" {
			kind = kindAgent
		}
		if out, _, err := s.syncResources(start, false, false, kind, ""); err != nil {
			resp.Warnings = append(resp.Warnings, "sync after pull failed: "+err.Error())
		} else {
			resp.SyncResults = out.results
			resp.Warnings = append(resp.Warnings, out.warnings...)
			resp.Unmatched = out.unmatched
			resp.SharedNames = out.sharedNames
			if out.listingErr != nil {
				resp.Warnings = append(resp.Warnings, out.listingErr.Error())
			}
		}
		if scope == "root" {
			syncPulledExtras()
		}
	}

	s.writeOpsLog("pull", "ok", start, map[string]any{
		"dry_run":      false,
		"up_to_date":   resp.UpToDate,
		"commits":      len(resp.Commits),
		"force":        body.Force,
		"targets_sync": len(resp.SyncResults),
		"scope":        "ui",
	}, "")

	writeJSON(w, resp)
}

func stagingMessage(message string, warnings []string) string {
	for _, warning := range warnings {
		message += "\nWarning: " + warning
	}
	return message
}
