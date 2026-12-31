package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

// setServerGitRoot rewrites the test server's config file with a given git_root
// scope. The auto-reload middleware reloads config from disk on every /api/*
// request, so persisting to the file (not mutating s.cfg) is what the handlers
// actually see. src is the skills source preserved from newTestServer.
func setServerGitRoot(t *testing.T, scope, src string) {
	t.Helper()
	content := "git_root: " + scope + "\nsource: " + src + "\nmode: merge\ntargets: {}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHandleGitCommit_NoRemote_CreatesLocalCommit(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	addSkill(t, src, "local-skill")

	req := httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"local checkpoint"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp pushResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success response: %+v", resp)
	}

	message := testutil.RunGit(t, src, "log", "-1", "--pretty=%s")
	if message != "local checkpoint" {
		t.Fatalf("commit message = %q, want %q", message, "local checkpoint")
	}

	status := testutil.RunGit(t, src, "status", "--porcelain")
	if status != "" {
		t.Fatalf("expected clean working tree, got %q", status)
	}
}

func TestHandleGitCommit_DryRun_DoesNotCreateCommit(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	addSkill(t, src, "dry-run-skill")

	req := httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"dry run checkpoint","dryRun":true}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	count := testutil.RunGit(t, src, "rev-list", "--count", "HEAD")
	if count != "1" {
		t.Fatalf("commit count = %q, want 1", count)
	}
}

func TestHandleGitCommit_NoChanges(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)

	req := httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp pushResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Message != "nothing to commit (working tree clean)" {
		t.Fatalf("message = %q, want nothing to commit", resp.Message)
	}
}

func initServerGitRepo(t *testing.T, dir string) {
	t.Helper()

	testutil.RunGit(t, dir, "init")
	testutil.ConfigureGitUser(t, dir)
	testutil.RunGit(t, dir, "commit", "--allow-empty", "-m", "initial")
}

func addFailingOriginRemote(t *testing.T, dir string) {
	t.Helper()
	missingRemote := "file://" + filepath.Join(t.TempDir(), "missing.git")
	testutil.RunGit(t, dir, "remote", "add", "origin", missingRemote)
}

func TestHandleGitBranches_FetchFailureReturnsError(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	addFailingOriginRemote(t, src)

	req := httptest.NewRequest(http.MethodGet, "/api/git/branches?fetch=true", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "git fetch failed") {
		t.Fatalf("response %q does not mention fetch failure", rr.Body.String())
	}
}

func TestHandleGitCheckout_FetchFailureStopsCheckout(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	base := testutil.RunGit(t, src, "branch", "--show-current")
	addFailingOriginRemote(t, src)

	req := httptest.NewRequest(http.MethodPost, "/api/git/checkout", strings.NewReader(`{"branch":"remote-only"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "git fetch failed") || strings.Contains(rr.Body.String(), "exit status") {
		t.Fatalf("response %q should report git's fetch error message", rr.Body.String())
	}
	if current := testutil.RunGit(t, src, "branch", "--show-current"); current != base {
		t.Fatalf("current branch = %q, want %q", current, base)
	}
}

func TestHandleGitCheckout_LocalBranchSwitchesWhenRemoteUnreachable(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	base := testutil.RunGit(t, src, "branch", "--show-current")
	testutil.RunGit(t, src, "checkout", "-b", "feature")
	testutil.RunGit(t, src, "checkout", base)
	addFailingOriginRemote(t, src)

	req := httptest.NewRequest(http.MethodPost, "/api/git/checkout", strings.NewReader(`{"branch":"feature"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if current := testutil.RunGit(t, src, "branch", "--show-current"); current != "feature" {
		t.Fatalf("current branch = %q, want feature", current)
	}
}

// POST /api/git/root with a non-default scope initializes a repo at that scope
// directory and persists git_root to config.
func TestHandleSetGitRoot_SwitchToAgents_InitsAndPersists(t *testing.T) {
	s, _ := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(`{"scope":"agents"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["scope"] != "agents" {
		t.Fatalf("scope = %v, want agents", resp["scope"])
	}
	dir, _ := resp["gitRoot"].(string)
	if dir == "" {
		t.Fatalf("missing gitRoot in response: %+v", resp)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		t.Errorf("expected .git initialized at agents scope %s: %v", dir, err)
	}
	if s.cfg.GitRoot != "agents" {
		t.Errorf("cfg.GitRoot = %q, want agents (persisted)", s.cfg.GitRoot)
	}
}

// POST /api/git/root with a remoteURL initializes the scope repo and wires the
// "origin" remote on it in one request (UI parity with the CLI's
// `init --git-root <scope> --remote <url>`).
func TestHandleSetGitRoot_WithRemote_WiresOrigin(t *testing.T) {
	s, _ := newTestServer(t)

	const remote = "https://example.com/skills.git"
	body := `{"scope":"agents","remoteURL":"` + remote + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	dir, _ := resp["gitRoot"].(string)
	if dir == "" {
		t.Fatalf("missing gitRoot in response: %+v", resp)
	}

	got := testutil.RunGit(t, dir, "remote", "get-url", "origin")
	if got != remote {
		t.Errorf("origin = %q, want %q", got, remote)
	}
}

// A computer set up without Git adds the remote on the page and pulls: the
// .gitignore the first request writes must not count as a local change.
func TestHandleSetGitRoot_WithRemote_CanPull(t *testing.T) {
	for _, first := range []string{"", `{"scope":"skills"}`} {
		t.Run("earlier request "+first, func(t *testing.T) {
			s, src := newTestServer(t)
			remote := filepath.Join(t.TempDir(), "remote.git")
			testutil.RunGit(t, "", "init", "--bare", remote)
			pushRemoteFile(t, remote, "pdf/SKILL.md", "# pdf\n")

			for _, body := range []string{first, `{"scope":"skills","remoteURL":"` + filepath.ToSlash(remote) + `"}`} {
				if body == "" {
					continue
				}
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(body)))
				if rr.Code != http.StatusOK {
					t.Fatalf("git/root: %d %s", rr.Code, rr.Body.String())
				}
			}

			if rr := postPull(s, `{}`); rr.Code != http.StatusOK {
				t.Fatalf("pull: %d %s", rr.Code, rr.Body.String())
			}
			if _, err := os.Stat(filepath.Join(src, "pdf", "SKILL.md")); err != nil {
				t.Error(err)
			}
		})
	}
}

// Discard deletes uncommitted skills once a repo has a commit, so adding a
// remote must not make the first one while there are any.
func TestHandleSetGitRoot_KeepsDiscardOffWithLocalSkills(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "mine")

	for _, path := range []string{"/api/git/root", "/api/git/discard"} {
		s.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"scope":"skills"}`)))
	}

	if _, err := os.Stat(filepath.Join(src, "mine", "SKILL.md")); err != nil {
		t.Error(err)
	}
}

// POST /api/git/root rejects unknown or empty scopes with 400.
func TestHandleSetGitRoot_InvalidScope_Rejected(t *testing.T) {
	s, _ := newTestServer(t)

	for _, scope := range []string{`"bogus"`, `""`} {
		req := httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(`{"scope":`+scope+`}`))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("scope %s: expected 400, got %d: %s", scope, rr.Code, rr.Body.String())
		}
	}
}

// git_root is global-only; project mode must reject the request.
func TestHandleSetGitRoot_ProjectMode_Rejected(t *testing.T) {
	s, _ := newProjectTargetServer(t, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(`{"scope":"root"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 in project mode, got %d: %s", rr.Code, rr.Body.String())
	}
}

// GET /api/git/status reports a scope mismatch when the configured root has no
// repo but a sibling scope directory does.
func TestHandleGitStatus_ScopeMismatch(t *testing.T) {
	s, _ := newTestServer(t)

	// git_root defaults to skills (the source). Plant a stray repo at the agents
	// scope dir so the configured root lacks .git but agents has one.
	agentsDir := s.cfg.EffectiveAgentsSource()
	if err := os.MkdirAll(filepath.Join(agentsDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/git/status", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp gitStatusResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.ScopeMismatch {
		t.Fatalf("expected scopeMismatch=true, got: %+v", resp)
	}
	if resp.MismatchScope != "agents" {
		t.Errorf("mismatchScope = %q, want agents", resp.MismatchScope)
	}
	if resp.MismatchDir != agentsDir {
		t.Errorf("mismatchDir = %q, want %q", resp.MismatchDir, agentsDir)
	}
}

// An invalid (hand-edited) git_root must not silently fall back to the skills
// scope — git operations reject it with a 400, mirroring the CLI's resolveGitRoot.
func TestHandleGitCommit_InvalidGitRoot_Rejected(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	setServerGitRoot(t, "agnets", src) // typo for "agents" — not a valid scope

	req := httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"x"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid git_root, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "invalid git_root") {
		t.Errorf("expected 'invalid git_root' in error, got: %s", rr.Body.String())
	}
}

// A nested git repo blocks commit with a 400 in every scope — committing it
// would record an empty submodule and silently drop its files. The page can
// disable it, which lifts the block.
func TestHandleGitCommit_NestedRepo_Blocked(t *testing.T) {
	for _, scope := range []string{"root", "skills"} {
		t.Run(scope, func(t *testing.T) {
			s, src := newTestServer(t)
			setServerGitRoot(t, scope, src)
			root := src
			if scope == "root" {
				root = config.BaseDir()
			}
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			initServerGitRepo(t, root)
			if err := os.MkdirAll(filepath.Join(root, "vendored", ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			call := func(method, path, body string) *httptest.ResponseRecorder {
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader(body)))
				return rr
			}

			rr := call(http.MethodPost, "/api/git/commit", `{"message":"x"}`)
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "nested git repositories") {
				t.Fatalf("commit = %d %s, want the nested-repo block", rr.Code, rr.Body.String())
			}
			if rr := call(http.MethodGet, "/api/git/status", ""); !strings.Contains(rr.Body.String(), `"nestedRepos":["vendored"]`) {
				t.Errorf("status does not list the nested repo: %s", rr.Body.String())
			}
			if rr := call(http.MethodPost, "/api/git/absorb-nested", `{"subdirs":["vendored"]}`); rr.Code != http.StatusOK {
				t.Fatalf("disable = %d %s", rr.Code, rr.Body.String())
			}
			if rr := call(http.MethodPost, "/api/git/commit", `{"message":"x","dryRun":true}`); rr.Code != http.StatusOK {
				t.Errorf("commit after disabling = %d %s", rr.Code, rr.Body.String())
			}
		})
	}
}

// Git reports no change after a committed gitlink's .git is renamed by hand. The
// page enables its buttons from the status, so both must count the files.
func TestHandleGit_ManuallyDisabledRepoIsAChange(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	if err := os.WriteFile(filepath.Join(src, ".gitignore"), []byte(".git.disabled\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(src, "helper")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "SKILL.md"), []byte("# h\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{sub, src} {
		testutil.RunGit(t, dir, "init")
		testutil.ConfigureGitUser(t, dir)
		testutil.RunGit(t, dir, "add", "-A")
		testutil.RunGit(t, dir, "commit", "-m", "x")
	}
	if err := os.Rename(filepath.Join(sub, ".git"), filepath.Join(sub, ".git.disabled")); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/git/status", nil))
	if body := rr.Body.String(); !strings.Contains(body, `"isDirty":true`) || !strings.Contains(body, "?? helper/") {
		t.Errorf("status = %s", body)
	}
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"x","dryRun":true}`)))
	if body := rr.Body.String(); !strings.Contains(body, "would stage and commit") {
		t.Errorf("dry run = %s", body)
	}
}

// A folder an interrupted update left behind is no change, even with its own
// .git, which at the root scope would otherwise block every commit.
func TestHandleGitCommit_LeftoverIsNothingToCommit(t *testing.T) {
	s, _ := newTestServer(t)
	base := config.BaseDir()
	src := filepath.Join(base, "skills")
	setServerGitRoot(t, "root", src)
	leftover := filepath.Join(src, ".skillshare-_team.old.dnrfdebdvb94")
	if err := os.MkdirAll(leftover, 0o755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, base)
	if err := os.WriteFile(filepath.Join(base, ".gitignore"), []byte("/config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, base, "add", ".gitignore")
	testutil.RunGit(t, base, "commit", "-m", "ignore config")
	initServerGitRepo(t, leftover)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"x"}`)))

	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "nothing to commit") {
		t.Errorf("got %d: %s", rr.Code, rr.Body.String())
	}
}

// A root-scope dry-run must be strictly read-only — it must not untrack
// config.yaml (no `git rm --cached`). Regression for the guard mutating the
// repo before the dry-run branch.
func TestHandleGitCommit_DryRun_DoesNotUntrackConfig(t *testing.T) {
	s, src := newTestServer(t)
	setServerGitRoot(t, "root", src)
	base := config.BaseDir() // root scope operates on BaseDir
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, base, "init")
	testutil.ConfigureGitUser(t, base)
	// A repo that (wrongly) tracks config.yaml: the real run would untrack it,
	// but a dry-run must leave it alone.
	if err := os.WriteFile(filepath.Join(base, "config.yaml"), []byte("x: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, base, "add", "config.yaml")
	testutil.RunGit(t, base, "commit", "-m", "initial with config")
	// A stageable change so the request reaches the dry-run branch.
	if err := os.WriteFile(filepath.Join(base, "note.md"), []byte("# n\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/git/commit", strings.NewReader(`{"message":"x","dryRun":true}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	tracked := testutil.RunGit(t, base, "ls-files", "--", "config.yaml")
	if !strings.Contains(tracked, "config.yaml") {
		t.Error("dry-run must not untrack config.yaml, but it is no longer tracked")
	}
}

func TestHandlePush_CleanTreePushesUnpushedCommits(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)

	req := httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(`{}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	branch := testutil.RunGit(t, src, "rev-parse", "--abbrev-ref", "HEAD")
	if got, want := testutil.RunGit(t, remote, "rev-parse", branch), testutil.RunGit(t, src, "rev-parse", "HEAD"); got != want {
		t.Fatalf("remote %s = %s, want local HEAD %s", branch, got, want)
	}
}

// git add -A marks a conflict as resolved, so staging one would publish its markers.
func TestGitCommitAndPush_RefuseUnresolvedConflicts(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)

	name := filepath.Join(src, "筆記.md")
	save := func(text string) {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		testutil.RunGit(t, src, "add", "-A")
		testutil.RunGit(t, src, "commit", "-m", text)
	}
	save("base")
	branch := testutil.RunGit(t, src, "rev-parse", "--abbrev-ref", "HEAD")
	testutil.RunGit(t, src, "checkout", "-b", "other")
	save("theirs")
	testutil.RunGit(t, src, "checkout", branch)
	save("ours")
	head := testutil.RunGit(t, src, "rev-parse", "HEAD")
	merge := exec.Command("git", "merge", "other")
	merge.Dir = src
	if err := merge.Run(); err == nil {
		t.Fatal("expected the merge to conflict")
	}

	for _, path := range []string{"/api/git/commit", "/api/push"} {
		for _, body := range []string{`{}`, `{"dryRun":true}`} {
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "unresolved merge conflicts in 筆記.md") {
				t.Errorf("%s %s: %d %s", path, body, rr.Code, rr.Body.String())
			}
		}
	}
	if got := testutil.RunGit(t, src, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved to %s", got)
	}
}

func TestHandlePush_RefusesUnpushedConfigHistory(t *testing.T) {
	for _, upstream := range []bool{true, false} {
		for _, body := range []string{`{}`, `{"dryRun":true}`} {
			t.Run(fmt.Sprintf("upstream=%t/%s", upstream, body), func(t *testing.T) {
				s, src := newTestServer(t)
				setServerGitRoot(t, "root", src)
				base := config.BaseDir()
				if err := os.MkdirAll(base, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(base, "config.yaml"), []byte("local: config\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				initServerGitRepo(t, base)
				if err := os.WriteFile(filepath.Join(base, ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, base, "add", ".gitignore")
				testutil.RunGit(t, base, "commit", "-m", "ignore config")
				remote := testutil.SetupBareRemoteRepo(t, t.TempDir())
				testutil.RunGit(t, base, "remote", "add", "origin", remote)
				if upstream {
					testutil.RunGit(t, base, "push", "-u", "origin", "HEAD")
				}
				testutil.RunGit(t, base, "add", "-f", "config.yaml")
				testutil.RunGit(t, base, "commit", "-m", "oops")
				head := testutil.RunGit(t, base, "rev-parse", "HEAD")
				badCommit := testutil.RunGit(t, base, "rev-parse", "--short", "HEAD")
				status := testutil.RunGit(t, base, "status", "--porcelain")
				refs := testutil.RunGit(t, remote, "for-each-ref", "--format=%(refname) %(objectname)")

				req := httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(body))
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, req)
				if rr.Code != http.StatusConflict {
					t.Fatalf("expected 409, got %d: %s", rr.Code, rr.Body.String())
				}
				var resp struct {
					Code  string `json:"error_code"`
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				if resp.Code != "unpushed_config_history" || !strings.Contains(resp.Error, badCommit) || !strings.Contains(resp.Error, "git rebase -i") {
					t.Errorf("missing stable code, commit, or remediation: %s", rr.Body.String())
				}
				if got := testutil.RunGit(t, base, "rev-parse", "HEAD"); got != head {
					t.Errorf("refused push changed HEAD: %s -> %s", head, got)
				}
				if got := testutil.RunGit(t, base, "status", "--porcelain"); got != status {
					t.Errorf("refused push changed status: %q -> %q", status, got)
				}
				if got := testutil.RunGit(t, remote, "for-each-ref", "--format=%(refname) %(objectname)"); got != refs {
					t.Errorf("refused push changed remote refs: %q -> %q", refs, got)
				}
				if got := testutil.RunGit(t, remote, "log", "--all", "--format=%h", "--", "config.yaml"); got != "" {
					t.Errorf("remote received config.yaml history: %s", got)
				}
			})
		}
	}
}

// Regression for #1715: the CLI may be pulling into the same checkout.
func TestHandlePull_WaitsForAnotherPullOfTheSameCheckout(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")

	unlock, err := install.LockCheckout(src)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- postPull(s, `{}`) }()
	select {
	case rr := <-done:
		t.Errorf("did not wait for the other pull: %d %s", rr.Code, rr.Body.String())
		done <- rr
	case <-time.After(700 * time.Millisecond):
	}
	unlock()
	if rr := <-done; rr.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_ReportsPulledCommits(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")

	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", remote, other)
	testutil.ConfigureGitUser(t, other)
	addSkill(t, other, "remote-skill")
	testutil.RunGit(t, other, "add", "-A")
	testutil.RunGit(t, other, "commit", "-m", "add remote skill")
	testutil.RunGit(t, other, "push", "origin", "HEAD")

	req := httptest.NewRequest(http.MethodPost, "/api/pull", strings.NewReader(`{}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Commits []map[string]string `json:"commits"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Commits) != 1 || resp.Commits[0]["message"] != "add remote skill" {
		t.Fatalf("expected the pulled commit with lowercase JSON keys, got %s", rr.Body.String())
	}
}

// pushRemoteFile commits a file from a separate clone of remote, as another machine would.
func pushRemoteFile(t *testing.T, remote, rel, content string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", remote, other)
	testutil.ConfigureGitUser(t, other)
	if err := os.MkdirAll(filepath.Dir(filepath.Join(other, rel)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, rel), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, other, "add", "-A")
	testutil.RunGit(t, other, "commit", "-m", "add "+rel)
	testutil.RunGit(t, other, "push", "origin", "HEAD")
}

func postPull(s *Server, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/pull", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	return rr
}

func TestHandleGitStatus_ReportsBehindAfterFetch(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "remote-skill/SKILL.md", "# remote\n")
	testutil.RunGit(t, src, "fetch")

	req := httptest.NewRequest(http.MethodGet, "/api/git/status", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	var resp struct {
		Behind int `json:"behind"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (%s)", err, rr.Body.String())
	}
	if resp.Behind != 1 {
		t.Fatalf("expected behind=1, got %d: %s", resp.Behind, rr.Body.String())
	}
}

func TestHandlePush_RemoteAheadReportsPushRejected(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "remote-skill/SKILL.md", "# remote\n")
	addSkill(t, src, "local-skill")

	req := httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(`{}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"push_rejected"`) {
		t.Fatalf("expected 409 push_rejected, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_PermissionDeniedLeavesTreeCleanAndNamesPath(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	addSkill(t, src, "skillshare")
	testutil.RunGit(t, src, "add", "-A")
	testutil.RunGit(t, src, "commit", "-m", "add skillshare")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, ".metadata.json", "{}\n")
	pushRemoteFile(t, remote, "skillshare/SKILL.md", "# newer\n")
	// As left by a sudo upgrade: this user can no longer replace files here.
	locked := filepath.Join(src, "skillshare")
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	rr := postPull(s, `{}`)
	if !strings.Contains(rr.Body.String(), `"permission_denied"`) || !strings.Contains(rr.Body.String(), src) {
		t.Fatalf("expected permission_denied naming %s, got %d: %s", src, rr.Code, rr.Body.String())
	}
	if status := testutil.RunGit(t, src, "status", "--porcelain", "-uall"); status != "" {
		t.Fatalf("expected no pull residue to block the next pull, got:\n%s", status)
	}
}

func TestHandlePull_FirstPullConflictCanBeForced(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	addSkill(t, src, "shared")
	testutil.RunGit(t, src, "add", "-A")
	testutil.RunGit(t, src, "commit", "-m", "local skill")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	pushRemoteFile(t, remote, "shared/SKILL.md", "# remote version\n")
	testutil.RunGit(t, src, "remote", "add", "origin", remote)

	if rr := postPull(s, `{}`); rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"merge_failed"`) {
		t.Fatalf("expected 409 merge_failed, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := postPull(s, `{"force":true}`); rr.Code != http.StatusOK {
		t.Fatalf("expected force pull to succeed, got %d: %s", rr.Code, rr.Body.String())
	}
	if got, _ := os.ReadFile(filepath.Join(src, "shared", "SKILL.md")); string(got) != "# remote version\n" {
		t.Fatalf("expected the remote file after force pull, got %q", got)
	}
}

func TestHandlePull_RootScopeRemoteTracksConfig_Refused(t *testing.T) {
	s, src := newTestServer(t)
	setServerGitRoot(t, "root", src)
	base := config.BaseDir()
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, base)
	if err := os.WriteFile(filepath.Join(base, ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, base, "add", ".gitignore")
	testutil.RunGit(t, base, "commit", "-m", "scaffold")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	pushRemoteFile(t, remote, "config.yaml", "sources: {}\n")
	pushRemoteFile(t, remote, "skills/test/SKILL.md", "# test\n")
	testutil.RunGit(t, base, "remote", "add", "origin", remote)

	rr := postPull(s, `{}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"remote_tracks_config"`) {
		t.Fatalf("expected 400 remote_tracks_config, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_ExtrasScopeSyncsExtras(t *testing.T) {
	s, src := newTestServer(t)
	extrasDir := filepath.Join(filepath.Dir(src), "extras")
	targetDir := t.TempDir()
	cfg := "git_root: extras\nsource: " + src + "\nmode: merge\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: " + targetDir + "\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(extrasDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, extrasDir)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, extrasDir, "remote", "add", "origin", remote)
	testutil.RunGit(t, extrasDir, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "rules/team.md", "# team rule\n")

	if rr := postPull(s, `{}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "team.md")); err != nil {
		t.Fatalf("expected the pulled extra synced to its target: %v", err)
	}
}

// setupExtrasScopePull makes an extras-scope repo tracking a bare remote, with
// one extra named "rules" synced to the returned target directory.
func setupExtrasScopePull(t *testing.T) (s *Server, extrasDir, remote, targetDir string) {
	t.Helper()
	s, src := newTestServer(t)
	extrasDir = filepath.Join(filepath.Dir(src), "extras")
	targetDir = t.TempDir()
	cfg := "git_root: extras\nsource: " + src + "\nmode: merge\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: " + targetDir + "\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(extrasDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, extrasDir)
	remote = filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, extrasDir, "remote", "add", "origin", remote)
	testutil.RunGit(t, extrasDir, "push", "-u", "origin", "HEAD")
	return s, extrasDir, remote, targetDir
}

func TestHandlePull_AlwaysSyncSyncsWhenUpToDate(t *testing.T) {
	s, extrasDir, _, targetDir := setupExtrasScopePull(t)
	if err := os.MkdirAll(filepath.Join(extrasDir, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extrasDir, "rules", "local.md"), []byte("# local rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, extrasDir, "add", "-A")
	testutil.RunGit(t, extrasDir, "commit", "-m", "local rule")

	if rr := postPull(s, `{"alwaysSync":true}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "local.md")); err != nil {
		t.Fatalf("expected an up-to-date pull with alwaysSync to sync targets: %v", err)
	}
}

func TestHandlePull_EmptyRemoteReturnsCode(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)

	rr := postPull(s, `{}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"error_code":"remote_empty"`) {
		t.Fatalf("expected 400 with remote_empty, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_ReportsUnmatchedIncludeFromItsSync(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "alpha")
	s.cfg.Targets["claude"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "claude-skills"), Include: []string{"missing"}}}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, src)
	testutil.RunGit(t, src, "add", "-A")
	testutil.RunGit(t, src, "commit", "-m", "alpha")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")

	rr := postPull(s, `{"alwaysSync":true}`)
	var resp struct {
		Unmatched []unmatchedInclude `json:"unmatched"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if rr.Code != http.StatusOK || len(resp.Unmatched) != 1 || resp.Unmatched[0].Target != "claude" {
		t.Fatalf("expected the unmatched include for claude, got %d: %s", rr.Code, rr.Body.String())
	}
}

// Folder overlaps are configuration, not news about the pull: the Sync page shows them.
func TestHandlePull_LeavesPathOverlapsOut(t *testing.T) {
	shared := filepath.Join(t.TempDir(), "agents-skills")
	s, src := newTestServerWithTargets(t, map[string]string{"universal": shared, "codex": shared})
	addSkill(t, src, "alpha")
	initServerGitRepo(t, src)
	testutil.RunGit(t, src, "add", "-A")
	testutil.RunGit(t, src, "commit", "-m", "alpha")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")

	rr := postPull(s, `{"alwaysSync":true}`)
	var resp struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if rr.Code != http.StatusOK || len(resp.Warnings) != 0 || strings.Contains(rr.Body.String(), "path_overlap") {
		t.Fatalf("expected no overlap in the pull response, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_ReportsExtrasSyncWarnings(t *testing.T) {
	s, _, remote, _ := setupExtrasScopePull(t)
	pushRemoteFile(t, remote, "other/readme.md", "# other\n")

	rr := postPull(s, `{}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Source directory does not exist") {
		t.Fatalf("expected the missing extra source reported as a warning, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePull_RootScopeSyncsExtras(t *testing.T) {
	s, _ := newTestServer(t)
	root := config.BaseDir()
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	targetDir := t.TempDir()
	cfg := "git_root: root\nsource: " + filepath.Join(root, "skills") + "\nmode: merge\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: " + targetDir + "\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".gitignore")
	testutil.RunGit(t, root, "commit", "-m", "ignore config")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, root, "remote", "add", "origin", remote)
	testutil.RunGit(t, root, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "extras/rules/team.md", "# team rule\n")

	if rr := postPull(s, `{}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "team.md")); err != nil {
		t.Fatalf("expected the pulled extra synced to its target: %v", err)
	}
}

func TestHandlePull_RootScopeKeepsLocalConfig(t *testing.T) {
	s, _ := newTestServer(t)
	root := config.BaseDir()
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	setServerGitRoot(t, "root", filepath.Join(root, "skills"))
	localConfig, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".gitignore")
	testutil.RunGit(t, root, "commit", "-m", "ignore config")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, root, "remote", "add", "origin", remote)
	testutil.RunGit(t, root, "push", "-u", "origin", "HEAD")

	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", remote, other)
	testutil.ConfigureGitUser(t, other)
	if err := os.WriteFile(filepath.Join(other, "config.yaml"), []byte("source: /other/machine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, other, "add", "-f", "config.yaml")
	testutil.RunGit(t, other, "commit", "-m", "track config by mistake")
	testutil.RunGit(t, other, "push", "origin", "HEAD")

	rr := postPull(s, `{}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "remote tracks config.yaml") {
		t.Fatalf("expected 200 with a config.yaml warning, got %d: %s", rr.Code, rr.Body.String())
	}
	if got, err := os.ReadFile(config.ConfigPath()); err != nil || string(got) != string(localConfig) {
		t.Fatalf("config.yaml = %q, %v; want this machine's copy kept", got, err)
	}
}

func TestHandleGitIgnoredSkillWarning(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	remote := t.TempDir()
	testutil.RunGit(t, remote, "init", "--bare")
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	dir := filepath.Join(src, "tool")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"SKILL.md": "# Tool", ".gitignore": "cli.js", "cli.js": "bundle"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, endpoint := range []string{"/api/git/commit", "/api/push", "/api/git/commit", "/api/push"} {
		req := httptest.NewRequest(http.MethodPost, endpoint, strings.NewReader("{}"))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		var response pushResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil || !response.Success ||
			!strings.Contains(response.Message, "tool/cli.js") || !strings.Contains(strings.Join(response.Warnings, ""), "tool/cli.js") {
			t.Errorf("%s: %s", endpoint, rr.Body.String())
		}
	}
}

func TestHandleGitCommit_SourceLinkWarning(t *testing.T) {
	for _, operation := range []string{"commit", "push"} {
		for _, dryRun := range []bool{true, false} {
			t.Run(operation+fmt.Sprint(dryRun), func(t *testing.T) {
				s, src := newTestServer(t)
				initServerGitRepo(t, src)
				if operation == "push" {
					remote := t.TempDir()
					testutil.RunGit(t, remote, "init", "--bare")
					testutil.RunGit(t, src, "remote", "add", "origin", remote)
				}
				if err := os.Symlink(t.TempDir(), filepath.Join(src, "_dev-skills")); err != nil {
					t.Fatal(err)
				}
				endpoint := "/api/git/commit"
				if operation == "push" {
					endpoint = "/api/push"
				}
				req := httptest.NewRequest(http.MethodPost, endpoint, strings.NewReader(fmt.Sprintf(`{"dryRun":%t}`, dryRun)))
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, req)
				if rr.Code != http.StatusOK {
					t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
				}
				var response pushResponse
				if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
					t.Fatal(err)
				}
				if strings.Count(response.Message, operation+" will stage source link") != 1 || !strings.Contains(response.Message, "/_dev-skills") {
					t.Fatalf("missing or duplicate warning: %s", response.Message)
				}
				if !dryRun && len(response.Warnings) != 1 {
					t.Fatalf("warnings = %v, want the source link one", response.Warnings)
				}
			})
		}
	}

}

// A listing key the sync after a pull cannot read is reported as a warning
// beside the skills that synced.
func TestHandlePull_KeepsTheSyncResultsWhenTheListingKeyFails(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "alpha")
	claudeDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	if err := os.Mkdir(filepath.Join(claudeDir, "settings.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	budget := 0.02
	s.cfg.Targets["claude"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(claudeDir, "skills"), ListingBudget: &budget}}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, src)
	testutil.RunGit(t, src, "add", "-A")
	testutil.RunGit(t, src, "commit", "-m", "alpha")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")

	rr := postPull(s, `{"alwaysSync":true}`)
	var resp struct {
		SyncResults []struct{ Target string } `json:"syncResults"`
		Warnings    []string                  `json:"warnings"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if rr.Code != http.StatusOK || len(resp.SyncResults) == 0 || !slices.ContainsFunc(resp.Warnings, func(w string) bool { return strings.Contains(w, "skill listing limit") }) {
		t.Fatalf("expected the sync results and the listing failure, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestGitOutsideSource(t *testing.T) {
	s, _ := newTestServer(t)
	outside := filepath.Join(t.TempDir(), "skills")
	setServerGitRoot(t, "root", outside)
	base := config.BaseDir()
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, base)
	git := func(args ...string) string { return testutil.RunGit(t, base, args...) }
	git("remote", "add", "origin", testutil.SetupBareRemoteRepo(t, t.TempDir()))
	addSkill(t, filepath.Join(base, "skills"), "demo")
	git("add", "skills")
	git("commit", "-m", "track skills")
	head := git("rev-parse", "HEAD")
	if err := os.Rename(filepath.Join(base, "skills"), outside); err != nil {
		t.Fatal(err)
	}
	git("add", "-u", "skills")
	for _, path := range []string{"/api/git/commit", "/api/push"} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"message":"x"}`)))
		if rr.Code != 400 || !strings.Contains(rr.Body.String(), "skills/demo") || git("rev-parse", "HEAD") != head {
			t.Fatalf("%s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
	git("commit", "-m", "Stop tracking skills")
	for _, body := range []string{`{"dryRun":true}`, `{}`, `{}`} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(body)))
		var resp pushResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || rr.Code != 200 || !slices.ContainsFunc(resp.NotBackedUp, func(u config.UnbackedSource) bool {
			return u.Name == "skills" && utils.SameDir(u.Path, outside)
		}) {
			t.Fatalf("%d %s", rr.Code, rr.Body.String())
		}
	}
}

func TestHandleSetGitRootRemoteLeavesAttributesToRemote(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/git/root", strings.NewReader(`{"scope":"skills","remoteURL":"https://example.com/skills.git"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("set root: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(s.cfg.EffectiveGitRoot(), ".gitattributes")); !os.IsNotExist(err) {
		t.Fatalf("unexpected attributes when connecting remote: %v", err)
	}
}

func TestHandleGitStatus_UnicodePaths(t *testing.T) {
	s, src := newTestServer(t)
	initServerGitRepo(t, src)
	testutil.RunGit(t, src, "config", "core.quotePath", "true")
	addSkill(t, src, "會議記錄")

	req := httptest.NewRequest(http.MethodGet, "/api/git/status", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	var resp gitStatusResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(resp.Files, "?? 會議記錄/SKILL.md") {
		t.Errorf("expected readable skill name, got %q", resp.Files)
	}
}

// The dashboard checks both previews and writes, even with a clean tree
// after a local commit removed a credential.
func TestGitMemoryGuard(t *testing.T) {
	s, src := newTestServer(t)
	setServerGitRoot(t, "root", src)
	base := config.BaseDir()
	if err := os.MkdirAll(base, 0755); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, base)
	remote := testutil.SetupBareRemoteRepo(t, t.TempDir())
	testutil.RunGit(t, base, "remote", "add", "origin", remote)
	testutil.RunGit(t, base, "push", "-u", "origin", "HEAD")
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	sensitivePath := filepath.Join(base, token+".md")
	if err := os.WriteFile(sensitivePath, []byte("text"), 0600); err != nil {
		t.Fatal(err)
	}
	status := serveJSON(t, s, http.MethodGet, "/api/git/status", "")
	if status.Code != 200 || strings.Contains(status.Body.String(), token) || !strings.Contains(status.Body.String(), "[hidden]") {
		t.Errorf("unsafe status %d", status.Code)
	}
	if err := os.Remove(sensitivePath); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(base, "AGENTS.md")
	if err := os.WriteFile(name, []byte(token), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(endpoint string) {
		for _, dry := range []bool{true, false} {
			rr := serveJSON(t, s, http.MethodPost, endpoint, fmt.Sprintf(`{"message":"save","dryRun":%t}`, dry))
			if rr.Code != 409 || !strings.Contains(rr.Body.String(), "memory_secret_git") || !strings.Contains(rr.Body.String(), `"paths":["AGENTS.md"]`) || strings.Contains(rr.Body.String(), token) {
				t.Fatalf("unsafe response %s dry=%t status=%d", endpoint, dry, rr.Code)
			}
		}
	}
	check("/api/git/commit")
	check("/api/push")
	testutil.RunGit(t, base, "add", "AGENTS.md")
	testutil.RunGit(t, base, "commit", "-m", "external edit")
	testutil.RunGit(t, base, "rm", "AGENTS.md")
	testutil.RunGit(t, base, "commit", "-m", "removed")
	check("/api/push")
}
