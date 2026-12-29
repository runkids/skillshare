//go:build !online

package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"skillshare/internal/testutil"
)

// A project's files leave out the login of a source URL, and the machine that
// installed with one goes on using it: to install the skill again, to follow a
// commit that a teammate locked, and to follow a skill moved by hand.
func TestInstallProject_SourceLoginStaysOnThisMachine(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	const clean = "https://localhost:1/o/r.git" // nothing answers there
	login := strings.Replace(clean, "://", "://user:s3cret@", 1)
	repo := filepath.Join(sb.Root, "upstream")
	upstream := filepath.Join(repo, "skills", "x", "SKILL.md")
	sb.WriteFile(upstream, "---\nname: x\n---\n# V1")
	initGitRepo(t, repo)
	// Only the URL with the login reaches the repository.
	sb.SetEnv("GIT_CONFIG_COUNT", "2")
	sb.SetEnv("GIT_CONFIG_KEY_0", "url.file://"+filepath.ToSlash(repo)+".insteadOf")
	sb.SetEnv("GIT_CONFIG_VALUE_0", login)
	sb.SetEnv("GIT_CONFIG_KEY_1", "protocol.file.allow")
	sb.SetEnv("GIT_CONFIG_VALUE_1", "always")

	root := sb.SetupProjectDir("claude")
	skills := filepath.Join(root, ".skillshare", "skills")
	run := func(args ...string) *testutil.Result {
		t.Helper()
		res := sb.RunCLIInDir(root, args...)
		res.AssertSuccess(t)
		return res
	}
	shared := func() string {
		t.Helper()
		all := ""
		for _, name := range []string{"config.yaml", "skills.lock.json"} {
			text := sb.ReadFile(filepath.Join(root, ".skillshare", name))
			if strings.Contains(text, "s3cret") || !strings.Contains(text, clean) {
				t.Fatalf("%s must hold the source without its login:\n%s", name, text)
			}
			all += text
		}
		return all
	}

	run("install", login, "-s", "x", "-p").AssertAnyOutputContains(t, "their own access")
	first := shared()

	if err := os.RemoveAll(filepath.Join(skills, "x")); err != nil {
		t.Fatal(err)
	}
	run("install", "-p")
	if got := shared(); got != first {
		t.Errorf("installing again changed the shared files:\n%s\nwant:\n%s", got, first)
	}

	// A teammate updates: only the lockfile changes here.
	sb.WriteFile(upstream, "---\nname: x\n---\n# V2")
	testutil.RunGit(t, repo, "commit", "-qam", "v2")
	lockFile := filepath.Join(root, ".skillshare", "skills.lock.json")
	was := testutil.RunGit(t, repo, "rev-parse", "HEAD~1")
	now := testutil.RunGit(t, repo, "rev-parse", "HEAD")
	lock := strings.ReplaceAll(sb.ReadFile(lockFile), strings.TrimSpace(was), strings.TrimSpace(now))
	treeWas := strings.TrimSpace(testutil.RunGit(t, repo, "rev-parse", "HEAD~1:skills/x"))
	treeNow := strings.TrimSpace(testutil.RunGit(t, repo, "rev-parse", "HEAD:skills/x"))
	sb.WriteFile(lockFile, strings.ReplaceAll(lock, treeWas, treeNow))
	run("install", "-p", "--force")
	run("install", "-p", "--frozen")
	if got := sb.ReadFile(filepath.Join(skills, "x", "SKILL.md")); !strings.Contains(got, "V2") {
		t.Errorf("skill = %q, want the locked commit", got)
	}

	if err := os.Mkdir(filepath.Join(skills, "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(skills, "x"), filepath.Join(skills, "tools", "x")); err != nil {
		t.Fatal(err)
	}
	run("install", "-p")
	if shared(); sb.FileExists(filepath.Join(skills, "x")) {
		t.Error("the skill was installed again beside the copy that was moved")
	}
	if text := sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml")); !strings.Contains(text, "group: tools") {
		t.Errorf("config.yaml does not follow the move:\n%s", text)
	}
	run("check", "-p").AssertAnyOutputContains(t, "up to date")

	// As an older release wrote it: it stays, and doctor names it.
	config := filepath.Join(root, ".skillshare", "config.yaml")
	legacy := strings.ReplaceAll(sb.ReadFile(config), clean, login)
	sb.WriteFile(config, legacy)
	run("install", "-p")
	if got := sb.ReadFile(config); got != legacy {
		t.Errorf("config.yaml written by an older release changed:\n%s", got)
	}
	doctor := sb.RunCLIInDir(root, "doctor", "-p")
	doctor.AssertAnyOutputContains(t, "config.yaml: tools/x")
	if strings.Contains(doctor.Output(), "s3cret") {
		t.Errorf("doctor repeats the login:\n%s", doctor.Output())
	}
}

// Once a token is revoked, the error on this machine names the way out, and that
// way works: the repo is recorded and shared as coming from the URL without it.
func TestInstallProject_TrackedRepoRecoversFromARevokedLogin(t *testing.T) {
	for _, kind := range []string{"skill", "agent"} {
		t.Run(kind, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			work, bare := filepath.Join(sb.Root, "work"), filepath.Join(sb.Root, "srv", "r.git")
			file := "x/SKILL.md"
			if kind == "agent" {
				file = "agents/x.md"
			}
			sb.WriteFile(filepath.Join(work, filepath.FromSlash(file)), "---\nname: x\ndescription: d\n---\n# X")
			initGitRepo(t, work)
			testutil.RunGit(t, work, "branch", "dev")
			testutil.RunGit(t, sb.Root, "clone", "-q", "--bare", work, bare)
			testutil.RunGit(t, bare, "update-server-info")

			var password atomic.Value
			password.Store("s3cret")
			files := http.FileServer(http.Dir(filepath.Dir(bare)))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, got, _ := r.BasicAuth(); got != password.Load() {
					w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				files.ServeHTTP(w, r)
			}))
			defer srv.Close()
			clean := srv.URL + "/r.git"
			login := strings.Replace(clean, "://", "://user:s3cret@", 1)

			// Git saves a login that worked, and macOS's system-wide keychain helper
			// waits for a prompt in this empty home.
			sb.SetEnv("GIT_CONFIG_NOSYSTEM", "1")
			root := sb.SetupProjectDir("claude")
			projDir := filepath.Join(root, ".skillshare")
			run := func(args ...string) *testutil.Result {
				t.Helper()
				return sb.RunCLIInDir(root, args...)
			}
			run("install", login, "--track", "--kind", kind, "-p").AssertSuccess(t)

			password.Store("new")
			sb.SetEnv("GIT_CONFIG_COUNT", "1")
			sb.SetEnv("GIT_CONFIG_KEY_0", "credential.helper")
			sb.SetEnv("GIT_CONFIG_VALUE_0", "!f() { echo username=user; echo password=new; }; f")
			update := []string{"update", "--all", "-p"}
			if kind == "agent" {
				update = []string{"update", "agents", "--all", "-p"}
			}
			refused := run(update...)
			refused.AssertFailure(t)
			refused.AssertAnyOutputContains(t, "the login in the source URL did not work")
			refused.AssertOutputNotContains(t, "try --force")

			run("install", login, "--track", "--kind", kind, "--update", "-p").AssertAnyOutputContains(t, "the login in the source URL did not work")

			run("install", clean, "--track", "--kind", kind, "--force", "-p").AssertSuccess(t)
			lock := kind + "s.lock.json"
			for _, name := range []string{"config.yaml", lock} {
				if text := sb.ReadFile(filepath.Join(projDir, name)); strings.Contains(text, "s3cret") || !strings.Contains(text, clean) {
					t.Errorf("%s does not name the new source:\n%s", name, text)
				}
			}
			run(update...).AssertSuccess(t)

			if err := os.RemoveAll(filepath.Join(projDir, kind+"s", "_r")); err != nil {
				t.Fatal(err)
			}
			run("install", "-p").AssertSuccess(t)
			run(update...).AssertSuccess(t)

			// Another branch of the same URL is recorded as well.
			run("install", clean, "--track", "--kind", kind, "-b", "dev", "--force", "-p").AssertSuccess(t)
			if text := sb.ReadFile(filepath.Join(projDir, "config.yaml")); !strings.Contains(text, "branch: dev") {
				t.Errorf("config.yaml does not name the new branch:\n%s", text)
			}
			run(update...).AssertSuccess(t)
		})
	}
}
