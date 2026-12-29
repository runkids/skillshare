//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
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

// A tracked repo replaced from another URL, such as the same one without a
// revoked login, is recorded and shared as coming from there.
func TestInstallProject_TrackedRepoReplacedFromAnotherSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.SetEnv("GIT_CONFIG_COUNT", "1")
	sb.SetEnv("GIT_CONFIG_KEY_0", "protocol.file.allow")
	sb.SetEnv("GIT_CONFIG_VALUE_0", "always")
	url := map[string]string{}
	for _, name := range []string{"one", "two"} {
		repo := filepath.Join(sb.Root, name)
		sb.WriteFile(filepath.Join(repo, "x", "SKILL.md"), "---\nname: x\n---\n# from "+name)
		initGitRepo(t, repo)
		url[name] = "file://" + filepath.ToSlash(repo)
	}
	root := sb.SetupProjectDir("claude")
	projDir := filepath.Join(root, ".skillshare")
	run := func(args ...string) {
		t.Helper()
		sb.RunCLIInDir(root, args...).AssertSuccess(t)
	}
	run("install", url["one"], "--track", "--name", "team", "-p")
	run("install", url["two"], "--track", "--name", "team", "--force", "-p")

	for _, file := range []string{"config.yaml", "skills.lock.json", "skills/.metadata.json"} {
		text := sb.ReadFile(filepath.Join(projDir, filepath.FromSlash(file)))
		if strings.Contains(text, url["one"]) || !strings.Contains(text, url["two"]) {
			t.Errorf("%s does not name the new source:\n%s", file, text)
		}
	}
	if err := os.RemoveAll(filepath.Join(projDir, "skills", "_team")); err != nil {
		t.Fatal(err)
	}
	run("install", "-p")
	if got := sb.ReadFile(filepath.Join(projDir, "skills", "_team", "x", "SKILL.md")); !strings.Contains(got, "from two") {
		t.Errorf("installed again: %q, want the new source", got)
	}
}
