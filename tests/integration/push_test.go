//go:build !online

package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

func TestPush_NoConfig_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("push")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "config not found")
}

func TestPush_NoGitRepo_ShowsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("push")

	result.AssertFailure(t)
	result.AssertOutputContains(t, "not a git repository")
}

func TestPush_NoRemote_ShowsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git but no remote
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	result := sb.RunCLI("push")

	result.AssertFailure(t)
	result.AssertOutputContains(t, "No git remote")
}

func TestPush_DryRun_ShowsWhatWouldBePushed(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git with remote
	initGitWithRemote(t, sb)

	// Create a skill (uncommitted)
	sb.CreateSkill("new-skill", map[string]string{"SKILL.md": "# New"})

	result := sb.RunCLI("push", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run — nothing was written")
	result.AssertOutputContains(t, "would commit 1 file")
}

func TestPush_NoChanges_ShowsNoChanges(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git with remote and commit everything
	initGitWithRemote(t, sb)
	commitAll(t, sb.SourcePath, "initial")

	result := sb.RunCLI("push", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "nothing to commit")
}

// The token is for origin's address; a push URL elsewhere never receives it. Only
// someone without a token should be told to set one.
func TestPushPull_LoginAdviceFitsTheToken(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	initGitWithRemote(t, sb)
	commitAll(t, sb.SourcePath, "initial")
	bare := filepath.Join(sb.Home, "remote.git")
	testutil.RunGit(t, sb.SourcePath, "init", "--bare", bare)
	testutil.RunGit(t, sb.SourcePath, "remote", "set-url", "origin", bare)
	testutil.RunGit(t, sb.SourcePath, "push", "-u", "origin", "HEAD") // so pull is not the first one
	testutil.RunGit(t, sb.SourcePath, "commit", "--allow-empty", "-m", "unpushed")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	testutil.RunGit(t, sb.SourcePath, "remote", "set-url", "origin", "https://git.example.com/team/kit.git")
	testutil.RunGit(t, sb.SourcePath, "remote", "set-url", "--push", "origin", server.URL+"/team/kit.git")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_SSL_NO_VERIFY", "true")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("GIT_ASKPASS", "")
	t.Setenv("SSH_ASKPASS", "")
	t.Setenv("SKILLSHARE_GIT_TOKEN", "tok")

	unsent := sb.RunCLI("push")
	unsent.AssertFailure(t)
	unsent.AssertOutputContains(t, "the token was not sent to "+server.URL)
	unsent.AssertOutputNotContains(t, "Token env var")

	testutil.RunGit(t, sb.SourcePath, "remote", "set-url", "origin", server.URL+"/team/kit.git")
	refused := sb.RunCLI("pull")
	refused.AssertFailure(t)
	refused.AssertOutputContains(t, "token rejected")
	refused.AssertOutputNotContains(t, "Token env var")

	t.Setenv("SKILLSHARE_GIT_TOKEN", "")
	none := sb.RunCLI("push")
	none.AssertFailure(t)
	none.AssertOutputContains(t, "Token env var")
}

func TestPush_CustomMessage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	initGitWithRemote(t, sb)
	sb.CreateSkill("test-skill", map[string]string{"SKILL.md": "# Test"})

	result := sb.RunCLI("push", "-m", "Custom commit message", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Custom commit message")
}

func TestPush_CommitHookOutputStaysOutOfLog(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	initGitRepo(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", filepath.Join(sb.Home, "remote.git"))
	hook := filepath.Join(sb.SourcePath, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'hook diagnostic: private-fixture' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sb.CreateSkill("new", map[string]string{"SKILL.md": "# New"})
	result := sb.RunCLI("push", "-m", "test")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "hook diagnostic: private-fixture")
	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("push log: %v, %v", entries, err)
	}
	if msg := entries[0].Message; !strings.Contains(msg, "failed to commit") || strings.Contains(msg, "private-fixture") {
		t.Fatalf("unexpected push log message: %q", msg)
	}
}

func TestPush_ActualPush_ToLocalBareRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create bare repo as "remote"
	bareRepo := filepath.Join(sb.Home, "remote.git")
	cmd := exec.Command("git", "init", "--bare", bareRepo)
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	// Initialize git and add remote
	cmd = exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "remote", "add", "origin", bareRepo)
	cmd.Dir = sb.SourcePath
	cmd.Run()

	testutil.ConfigureGitUser(t, sb.SourcePath)

	// Initial commit and push to set up tracking
	cmd = exec.Command("git", "commit", "--allow-empty", "-m", "initial")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "push", "-u", "origin", "master")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		// Try main branch
		cmd = exec.Command("git", "push", "-u", "origin", "main")
		cmd.Dir = sb.SourcePath
		cmd.Run()
	}

	// Create a skill
	sb.CreateSkill("pushed-skill", map[string]string{"SKILL.md": "# Pushed"})

	result := sb.RunCLI("push", "-m", "Test push")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Push")
}

func TestPush_NoUpstream_RemoteMain_LocalMaster_PushesToMain_NoMasterCreated(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	bareRepo := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, bareRepo, "main", map[string]string{
		"README.md": "# main",
	})

	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bareRepo)
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "fetch", "origin")
	testutil.RunGit(t, sb.SourcePath, "checkout", "-b", "master", "origin/main")
	testutil.RunGit(t, sb.SourcePath, "branch", "--unset-upstream")

	sb.CreateSkill("local-skill", map[string]string{"SKILL.md": "# Local"})

	result := sb.RunCLI("push", "-m", "sync to main")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Push")

	refs := testutil.RunGit(t, bareRepo, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if !strings.Contains(refs, "main") {
		t.Fatalf("expected remote to contain main branch, got: %s", refs)
	}
	if strings.Contains(refs, "master") {
		t.Fatalf("expected no master branch to be created, got: %s", refs)
	}
}

func TestPush_NoUpstream_RemoteCustomDefault_PushesToRemoteDefault(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	bareRepo := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, bareRepo, "trunk", map[string]string{
		"README.md": "# trunk",
	})

	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bareRepo)
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "fetch", "origin")
	testutil.RunGit(t, sb.SourcePath, "checkout", "-b", "feature", "origin/trunk")
	testutil.RunGit(t, sb.SourcePath, "branch", "--unset-upstream")

	sb.CreateSkill("local-skill", map[string]string{"SKILL.md": "# Local"})

	result := sb.RunCLI("push", "-m", "sync to trunk")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Push")

	upstream := testutil.RunGit(t, sb.SourcePath, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if upstream != "origin/trunk" {
		t.Fatalf("expected upstream origin/trunk, got %q", upstream)
	}

	refs := testutil.RunGit(t, bareRepo, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if !strings.Contains(refs, "trunk") {
		t.Fatalf("expected remote to contain trunk branch, got: %s", refs)
	}
	if strings.Contains(refs, "feature") {
		t.Fatalf("expected no feature branch to be created, got: %s", refs)
	}
}

func TestPush_NoUpstream_RemoteEmpty_UsesLocalBranch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	bareRepo := testutil.SetupBareRemoteRepo(t, sb.Home)

	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bareRepo)
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "commit", "--allow-empty", "-m", "initial")

	localBranch := testutil.RunGit(t, sb.SourcePath, "branch", "--show-current")
	sb.CreateSkill("local-skill", map[string]string{"SKILL.md": "# Local"})

	result := sb.RunCLI("push", "-m", "first push")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Push")

	refs := testutil.RunGit(t, bareRepo, "for-each-ref", "--format=%(refname:short)", "refs/heads")
	if !strings.Contains(refs, localBranch) {
		t.Fatalf("expected remote to contain local branch %s, got: %s", localBranch, refs)
	}
}

// Helper functions

func initGitWithRemote(t *testing.T, sb *testutil.Sandbox) {
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	// Add a fake remote (won't actually push but passes remote check)
	cmd = exec.Command("git", "remote", "add", "origin", "git@github.com:test/test.git")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	testutil.ConfigureGitUser(t, sb.SourcePath)
}

func commitAll(t *testing.T, dir, message string) {
	testutil.RunGit(t, dir, "add", "-A")
	testutil.RunGit(t, dir, "commit", "-m", message, "--allow-empty")
}

// Git exports GIT_DIR to hooks; push run from one must commit in the source
// repo, not the hook's repository (#852).
func TestPush_IgnoresCallerGitDir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	bareRepo := filepath.Join(sb.Home, "remote.git")
	testutil.RunGit(t, "", "init", "--bare", bareRepo)
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bareRepo)
	testutil.ConfigureGitUser(t, sb.SourcePath)

	caller := filepath.Join(sb.Home, "caller")
	testutil.RunGit(t, "", "init", caller)
	testutil.ConfigureGitUser(t, caller)
	testutil.RunGit(t, caller, "remote", "add", "origin", filepath.Join(sb.Home, "caller-remote.git"))
	testutil.RunGit(t, caller, "commit", "--allow-empty", "-m", "caller")

	sb.CreateSkill("pushed-skill", map[string]string{"SKILL.md": "# Pushed"})
	sb.RunCLIEnv(map[string]string{"GIT_DIR": filepath.Join(caller, ".git")}, "push", "-m", "Test push")

	if got := testutil.RunGit(t, caller, "rev-list", "--count", "HEAD"); got != "1" {
		t.Errorf("caller repository has %s commits, want 1", got)
	}
}

// Regression for #1665: with status.showUntrackedFiles=no push said that there
// is nothing to commit, so a new skill never left the machine.
func TestPush_NewSkillWhateverGitShows(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	remote := filepath.Join(sb.Root, "remote.git")
	run(t, sb.Root, "git", "init", "--bare", remote)
	sb.WriteFile(filepath.Join(sb.SourcePath, "one", "SKILL.md"), "# One")
	initGitRepo(t, sb.SourcePath)
	run(t, sb.SourcePath, "git", "remote", "add", "origin", remote)
	run(t, sb.SourcePath, "git", "push", "-u", "origin", "HEAD")
	run(t, sb.SourcePath, "git", "config", "status.showUntrackedFiles", "no")

	sb.WriteFile(filepath.Join(sb.SourcePath, "two", "SKILL.md"), "# Two")
	sb.WriteFile(filepath.Join(sb.SourcePath, "two", "notes.md"), "notes")
	preview := sb.RunCLI("push", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "two/notes.md")
	result := sb.RunCLI("push", "-m", "two")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "2 files")

	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", "HEAD")
	cmd.Dir = remote
	if out, err := cmd.Output(); err != nil || !strings.Contains(string(out), "two/SKILL.md") {
		t.Errorf("the remote holds %q (%v), want the new skill", out, err)
	}
}

// Regression for #1552: push committed the personal overrides, so they applied
// on every machine.
func TestPush_LeavesLocalOverridesOut(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	remote, other := filepath.Join(sb.Root, "remote.git"), filepath.Join(sb.Root, "other")
	run(t, sb.Root, "git", "init", "--bare", remote)
	sb.WriteFile(filepath.Join(sb.SourcePath, "wip", "SKILL.md"), "# WIP")
	sb.WriteFile(filepath.Join(sb.SourcePath, ".skillignore"), "wip\n")
	initGitRepo(t, sb.SourcePath)
	run(t, sb.SourcePath, "git", "remote", "add", "origin", remote)
	run(t, sb.SourcePath, "git", "push", "-u", "origin", "HEAD")

	local := filepath.Join(sb.SourcePath, ".skillignore.local")
	sb.WriteFile(local, "!wip\n")
	sb.WriteFile(filepath.Join(sb.SourcePath, "two", "SKILL.md"), "# Two")
	preview := sb.RunCLI("push", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertOutputNotContains(t, ".skillignore.local")
	sb.RunCLI("push").AssertSuccess(t)

	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", "HEAD")
	cmd.Dir = remote
	out, err := cmd.Output()
	if err != nil || strings.Contains(string(out), ".skillignore.local") || !strings.Contains(string(out), "two/SKILL.md") {
		t.Errorf("the remote holds %q (%v)", out, err)
	}

	// Another machine did commit its own: pull must not replace this one.
	run(t, sb.Root, "git", "clone", remote, other)
	sb.WriteFile(filepath.Join(other, ".skillignore.local"), "theirs\n")
	run(t, other, "git", "add", "-A")
	run(t, other, "git", "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-m", "theirs")
	run(t, other, "git", "push")
	sb.RunCLI("pull").AssertFailure(t)
	if got := sb.ReadFile(local); got != "!wip\n" {
		t.Errorf("the local file changed: %q", got)
	}
}

func TestPush_RejectsUnmergedConflicts(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	bareRepo := filepath.Join(sb.Home, "remote.git")
	testutil.RunGit(t, "", "init", "--bare", bareRepo)

	// Initialize source repo with initial commit pushed to bare remote.
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bareRepo)
	testutil.ConfigureGitUser(t, sb.SourcePath)
	sb.CreateSkill("notes", map[string]string{
		"SKILL.md": "---\nname: notes\n---\n# Base",
		"ref.md":   "base ref",
	})
	commitAll(t, sb.SourcePath, "initial")
	branch := strings.TrimSpace(testutil.RunGit(t, sb.SourcePath, "rev-parse", "--abbrev-ref", "HEAD"))
	testutil.RunGit(t, sb.SourcePath, "push", "-u", "origin", branch)

	// Clone a second repo, modify both files, and push to bare remote.
	peer := filepath.Join(sb.Home, "peer")
	testutil.RunGit(t, "", "clone", bareRepo, peer)
	testutil.ConfigureGitUser(t, peer)
	sb.WriteFile(filepath.Join(peer, "notes", "SKILL.md"), "---\nname: notes\n---\n# Peer")
	sb.WriteFile(filepath.Join(peer, "notes", "ref.md"), "ref from peer")
	commitAll(t, peer, "peer edit")
	testutil.RunGit(t, peer, "push", "origin", branch)

	// Make conflicting local edits in source repo.
	sb.WriteFile(filepath.Join(sb.SourcePath, "notes", "SKILL.md"), "---\nname: notes\n---\n# Local")
	sb.WriteFile(filepath.Join(sb.SourcePath, "notes", "ref.md"), "ref from local")
	commitAll(t, sb.SourcePath, "local edit")

	// Trigger a merge conflict on both files, resolve only SKILL.md, leave ref.md unmerged.
	pullCmd := exec.Command("git", "pull", "--no-rebase", "origin", branch)
	pullCmd.Dir = sb.SourcePath
	_ = pullCmd.Run() // expected non-zero exit due to merge conflicts

	sb.WriteFile(filepath.Join(sb.SourcePath, "notes", "SKILL.md"), "---\nname: notes\n---\n# Resolved")
	testutil.RunGit(t, sb.SourcePath, "add", "notes/SKILL.md")

	// Previews and commit must refuse too, or they promise what a push cannot do.
	for _, args := range [][]string{
		{"push", "-m", "should fail"},
		{"push", "--dry-run"},
		{"push", "--pull", "-m", "should fail"},
		{"commit", "-m", "should fail"},
		{"commit", "--dry-run"},
	} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "unresolved merge conflicts")
		result.AssertAnyOutputContains(t, "notes/ref.md")
	}

	// Verify ref.md was not staged and remote still has peer's clean commit.
	unmerged := strings.TrimSpace(testutil.RunGit(t, sb.SourcePath, "diff", "--name-only", "--diff-filter=U"))
	if !strings.Contains(unmerged, "notes/ref.md") {
		t.Fatalf("expected notes/ref.md to remain unmerged, got %q", unmerged)
	}
	remoteRef := testutil.RunGit(t, bareRepo, "show", branch+":notes/ref.md")
	if strings.Contains(remoteRef, "<<<<<<<") {
		t.Fatalf("remote ref.md contains conflict markers: %s", remoteRef)
	}

	// Once the last file is resolved and staged, the same push goes through.
	sb.WriteFile(filepath.Join(sb.SourcePath, "notes", "ref.md"), "ref resolved")
	testutil.RunGit(t, sb.SourcePath, "add", "notes/ref.md")
	sb.RunCLI("push", "-m", "resolved").AssertSuccess(t)
	if got := testutil.RunGit(t, bareRepo, "show", branch+":notes/ref.md"); strings.TrimSpace(got) != "ref resolved" {
		t.Errorf("remote ref.md = %q", got)
	}
}

func TestPush_IgnoredSkillFiles(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	remote := filepath.Join(sb.Root, "remote.git")
	run(t, sb.Root, "git", "init", "--bare", remote)
	skill := sb.CreateNestedSkill("group/tool", map[string]string{"SKILL.md": "# Tool", "tracked.js": "tracked"})
	initGitRepo(t, sb.SourcePath)
	run(t, sb.SourcePath, "git", "remote", "add", "origin", remote)
	excludes := filepath.Join(sb.Home, "ignore")
	sb.WriteFile(excludes, "*.js\n")
	run(t, sb.SourcePath, "git", "config", "core.excludesFile", excludes)
	sb.WriteFile(filepath.Join(sb.SourcePath, "outside.js"), "outside")
	sb.WriteFile(filepath.Join(skill, "helper.js"), "helper")
	sb.WriteFile(filepath.Join(skill, ".gitignore"), "dist/\n")
	sb.WriteFile(filepath.Join(skill, "dist", "cli file"), "bundle")

	for _, args := range [][]string{{"commit", "--dry-run"}, {"push"}, {"commit"}, {"push", "--dry-run"}} {
		result := sb.RunCLI(args...)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "group/tool/dist/cli file")
		result.AssertOutputContains(t, "group/tool/helper.js")
		result.AssertOutputNotContains(t, "outside.js")
		result.AssertOutputNotContains(t, "tracked.js")
	}
	tree := testutil.RunGit(t, remote, "ls-tree", "-r", "--name-only", "HEAD")
	if strings.Contains(tree, "helper.js") || strings.Contains(tree, "cli file") || !strings.Contains(tree, "group/tool/.gitignore") {
		t.Fatalf("unexpected remote files: %s", tree)
	}
}

func TestPush_RejectionAdvice(t *testing.T) {
	for _, reason := range []string{"remote rejected", "fetch first", "non-fast-forward"} {
		t.Run(reason, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			sb.CreateSkill("base", map[string]string{"SKILL.md": "# Base"})
			initGitRepo(t, sb.SourcePath)
			remote := filepath.Join(sb.Root, "remote")
			run(t, sb.Root, "git", "clone", sb.SourcePath, remote)
			run(t, sb.SourcePath, "git", "remote", "add", "origin", remote)
			run(t, sb.SourcePath, "git", "push", "-u", "origin", "HEAD")
			// A checked-out branch refuses even a fast-forward. If the remote
			// advances, Git rejects locally before that server rule applies.
			run(t, remote, "git", "config", "receive.denyCurrentBranch", "refuse")
			if reason != "remote rejected" {
				testutil.ConfigureGitUser(t, remote)
				sb.WriteFile(filepath.Join(remote, "remote.md"), "remote")
				commitAll(t, remote, "remote change")
				if reason == "non-fast-forward" {
					run(t, sb.SourcePath, "git", "fetch", "origin")
				}
			}
			sb.CreateSkill("local", map[string]string{"SKILL.md": "# Local"})
			result := sb.RunCLI("push")
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, reason)
			if reason == "remote rejected" {
				result.AssertOutputContains(t, "The server refused the push")
				result.AssertOutputNotContains(t, "Remote may have newer changes")
				result.AssertOutputNotContains(t, "skillshare pull")
			} else {
				result.AssertOutputContains(t, "Remote may have newer changes")
				result.AssertOutputContains(t, "skillshare pull")
			}
		})
	}
}

func TestGitDryRunUnicodePaths(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	file := filepath.Join(sb.SourcePath, "會議記錄", "SKILL.md")
	sb.WriteFile(file, "# Original")
	initGitRepo(t, sb.SourcePath)
	run(t, sb.SourcePath, "git", "remote", "add", "origin", testutil.SetupBareRemoteRepo(t, sb.Root))
	run(t, sb.SourcePath, "git", "config", "core.quotePath", "true")
	sb.WriteFile(file, "# Edited")
	sb.WriteFile(filepath.Join(sb.SourcePath, "日本語　メモ", "SKILL.md"), "# New")

	for _, op := range []string{"commit", "push"} {
		preview := sb.RunCLI(op, "--dry-run")
		preview.AssertSuccess(t)
		preview.AssertAnyOutputContains(t, "~ 會議記錄/SKILL.md")
		preview.AssertAnyOutputContains(t, "+ 日本語　メモ/SKILL.md")
	}
}

func TestCommitAndPushLeavePythonCachesLocal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	src := sb.SourcePath
	cache := filepath.Join(src, "own", "__pycache__", "helpers.cpython-311.pyc")
	sb.WriteFile(filepath.Join(src, "own", "SKILL.md"), "# Own")
	sb.WriteFile(cache, "old")
	initGitRepo(t, src)
	run(t, src, "git", "remote", "add", "origin", testutil.SetupBareRemoteRepo(t, sb.Root))
	sb.WriteFile(cache, "staged")
	run(t, src, "git", "add", "--", cache)
	sb.WriteFile(cache, "regenerated")
	sb.WriteFile(filepath.Join(src, "other.pyc"), "local")
	sb.WriteFile(filepath.Join(src, "own", "__pycache__", "temp"), "local")

	index := testutil.RunGit(t, src, "write-tree")
	preview := sb.RunCLI("commit", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "- own/__pycache__/helpers.cpython-311.pyc")
	if testutil.RunGit(t, src, "write-tree") != index {
		t.Fatal("preview changed the staged cache")
	}
	sb.RunCLI("commit").AssertSuccess(t)
	if data, err := os.ReadFile(cache); err != nil || string(data) != "regenerated" {
		t.Fatalf("local cache = %q, %v", data, err)
	}
	sb.WriteFile(filepath.Join(src, "own", "helpers.py"), "x = 1")
	sb.RunCLI("push").AssertSuccess(t)
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", "HEAD")
	cmd.Dir = src
	if out, err := cmd.Output(); err != nil || string(out) != "own/SKILL.md\nown/helpers.py\n" {
		t.Fatalf("unexpected committed files: %q, %v", out, err)
	}
	sb.RunCLI("push", "--dry-run").AssertAnyOutputContains(t, "nothing to commit")
}
