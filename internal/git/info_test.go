package git

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
)

// initTestRepo creates a temporary git repo with one commit
func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@test.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %s\n%s", args, err, out)
		}
	}

	run("init")
	run("config", "user.email", "test@test.com")
	run("config", "user.name", "test")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test"), 0644)
	run("add", "-A")
	run("commit", "-m", "initial")

	return dir
}

// TestPushRemoteWithEnv_TokenNotInError uses a fake git executable to verify
// that PushRemoteWithEnv sanitizes credential-bearing content from git error
// output. This does not assume every real git failure prints credentials; it
// verifies that this wrapper does not return sensitive subprocess output
// verbatim when such output is present.
func TestPushRemoteWithEnv_TokenNotInError(t *testing.T) {
	const token = "ghp_test_token_12345_redact"
	const fakeGitErr = "fatal: unable to access 'https://x-access-token:" + token + "@github.com/org/repo.git/': Could not resolve host: github.com"

	fakeBin := t.TempDir()
	fakeGit := filepath.Join(fakeBin, "git")

	script := "#!/bin/sh\n" +
		"echo \"" + fakeGitErr + "\" >&2\n" +
		"exit 128\n"

	if err := os.WriteFile(fakeGit, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GITHUB_TOKEN", token)

	extraEnv := install.AuthEnvForURL("https://github.com/org/repo.git", install.ParseOptions{})

	err := PushRemoteWithEnv(t.TempDir(), extraEnv)
	if err == nil {
		t.Fatal("expected git push to fail")
	}

	msg := err.Error()

	// Token must not appear in error output.
	if strings.Contains(msg, token) {
		t.Fatalf("token leaked in error: %v", err)
	}

	// Useful diagnostic text should survive sanitization.
	if !strings.Contains(msg, "Could not resolve host") && !strings.Contains(msg, "unable to access") {
		t.Fatalf("expected useful diagnostic in error, got: %v", err)
	}
}

func TestPushRemoteWithEnv_PreservesStdoutDiagnostics(t *testing.T) {
	const token = "ghp_stdout_token_12345_redact"
	const stdoutDiagnostic = "pre-push hook rejected branch https://x-access-token:" + token + "@github.com/org/repo.git/"

	fakeBin := t.TempDir()
	fakeGit := filepath.Join(fakeBin, "git")

	script := "#!/bin/sh\n" +
		"echo \"" + stdoutDiagnostic + "\"\n" +
		"echo \"error: failed to push some refs to 'https://github.com/org/repo.git'\" >&2\n" +
		"exit 1\n"

	if err := os.WriteFile(fakeGit, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GITHUB_TOKEN", token)

	extraEnv := install.AuthEnvForURL("https://github.com/org/repo.git", install.ParseOptions{})

	err := PushRemoteWithEnv(t.TempDir(), extraEnv)
	if err == nil {
		t.Fatal("expected git push to fail")
	}

	msg := err.Error()
	if strings.Contains(msg, token) {
		t.Fatalf("token leaked in error: %v", err)
	}
	if !strings.Contains(msg, "pre-push hook rejected branch") {
		t.Fatalf("expected stdout diagnostic in error, got: %v", err)
	}
	if !strings.Contains(msg, "failed to push some refs") {
		t.Fatalf("expected stderr diagnostic in error, got: %v", err)
	}
}

func TestIsRepo(t *testing.T) {
	repo := initTestRepo(t)
	if !IsRepo(repo) {
		t.Error("expected IsRepo to return true for a git repo")
	}

	notRepo := t.TempDir()
	if IsRepo(notRepo) {
		t.Error("expected IsRepo to return false for a non-repo dir")
	}
}

func TestHasRemote(t *testing.T) {
	repo := initTestRepo(t)
	if HasRemote(repo) {
		t.Error("expected HasRemote to return false for repo without remote")
	}

	// Add a remote
	cmd := exec.Command("git", "remote", "add", "origin", "https://example.com/repo.git")
	cmd.Dir = repo
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}

	if !HasRemote(repo) {
		t.Error("expected HasRemote to return true after adding remote")
	}
}

func TestComparisonBranchDetached(t *testing.T) {
	repo := initTestRepo(t)
	runGit(t, repo, "checkout", "--detach")
	if branch, err := ComparisonBranch(repo); err != nil || branch != "HEAD" {
		t.Fatalf("detached branch = %q, %v", branch, err)
	}
}

func TestGetCurrentBranch(t *testing.T) {
	repo := initTestRepo(t)
	branch, err := GetCurrentBranch(repo)
	if err != nil {
		t.Fatal(err)
	}
	// Default branch could be main or master depending on git config
	if branch != "main" && branch != "master" {
		t.Errorf("unexpected branch name: %s", branch)
	}
}

func TestStageAndCommit(t *testing.T) {
	repo := initTestRepo(t)

	// Create a new file
	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("hello"), 0644)

	// Stage all
	if err := StageAll(repo, repo, "commit", func(string) {}); err != nil {
		t.Fatalf("StageAll failed: %v", err)
	}

	// Commit
	if err := Commit(repo, "add new file"); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Should be clean now
	dirty, err := IsDirty(repo)
	if err != nil {
		t.Fatal(err)
	}
	if dirty {
		t.Error("expected repo to be clean after commit")
	}
}

func TestGetStatus(t *testing.T) {
	repo := initTestRepo(t)

	// Clean repo
	status, err := GetStatus(repo)
	if err != nil {
		t.Fatal(err)
	}
	if status != "" {
		t.Errorf("expected empty status for clean repo, got: %q", status)
	}

	// Create untracked file
	os.WriteFile(filepath.Join(repo, "untracked.txt"), []byte("x"), 0644)
	status, err = GetStatus(repo)
	if err != nil {
		t.Fatal(err)
	}
	if status == "" {
		t.Error("expected non-empty status after adding untracked file")
	}
}

func TestIsDirty_ErrorIncludesGitStderr(t *testing.T) {
	repo := initTestRepo(t)
	// A truncated index makes git status fail with a message on stderr.
	if err := os.WriteFile(filepath.Join(repo, ".git", "index"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := IsDirty(repo)
	if err == nil || !strings.Contains(err.Error(), "index") {
		t.Fatalf("expected git's stderr in the error, got %v", err)
	}
}

func TestIsDirtyAndGetDirtyFiles(t *testing.T) {
	repo := initTestRepo(t)

	dirty, err := IsDirty(repo)
	if err != nil {
		t.Fatal(err)
	}
	if dirty {
		t.Error("expected clean repo")
	}

	// Modify a file
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("# modified"), 0644)

	dirty, err = IsDirty(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !dirty {
		t.Error("expected dirty repo")
	}

	if err := os.WriteFile(filepath.Join(repo, "變更.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := GetDirtyFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(files, "?? 變更.md") {
		t.Errorf("expected readable file name, got %q", files)
	}
}

func addRemote(t *testing.T, repoPath, remoteURL string) {
	t.Helper()
	cmd := exec.Command("git", "remote", "add", "origin", remoteURL)
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to add remote: %v (%s)", err, strings.TrimSpace(string(out)))
	}
}

func TestAuthEnvForRepo_UsesGitHubToken(t *testing.T) {
	repo := initTestRepo(t)
	addRemote(t, repo, "https://github.com/org/private-repo.git")
	t.Setenv("GITHUB_TOKEN", "ghp_test_token_123")

	env := AuthEnvForRepo(repo, install.ParseOptions{})
	for _, want := range []string{
		"GIT_CONFIG_KEY_0=credential.https://github.com.helper",
		"SKILLSHARE_GIT_AUTH_USERNAME=x-access-token",
		"SKILLSHARE_GIT_AUTH_PASSWORD=ghp_test_token_123",
	} {
		if !slices.Contains(env, want) {
			t.Errorf("auth env %q missing %q", env, want)
		}
	}
}

func TestAuthEnvForRepo_UsesGitLabToken(t *testing.T) {
	repo := initTestRepo(t)
	addRemote(t, repo, "https://gitlab.com/group/private-repo.git")
	t.Setenv("GITLAB_TOKEN", "glpat_test_token_123")

	env := AuthEnvForRepo(repo, install.ParseOptions{})
	for _, want := range []string{
		"GIT_CONFIG_KEY_0=credential.https://gitlab.com.helper",
		"SKILLSHARE_GIT_AUTH_USERNAME=oauth2",
		"SKILLSHARE_GIT_AUTH_PASSWORD=glpat_test_token_123",
	} {
		if !slices.Contains(env, want) {
			t.Errorf("auth env %q missing %q", env, want)
		}
	}
}

func TestAuthEnvForRepo_NoTokenReturnsNil(t *testing.T) {
	repo := initTestRepo(t)
	addRemote(t, repo, "https://github.com/org/private-repo.git")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("SKILLSHARE_GIT_TOKEN", "")

	env := AuthEnvForRepo(repo, install.ParseOptions{})
	if env != nil {
		t.Fatalf("expected nil auth env without tokens, got: %v", env)
	}
}

func TestAuthEnvForRepo_SSHRemote_ReturnsNil(t *testing.T) {
	repo := initTestRepo(t)
	addRemote(t, repo, "git@github.com:org/private-repo.git")
	t.Setenv("GITHUB_TOKEN", "ghp_test_token_123")
	t.Setenv("SKILLSHARE_GIT_TOKEN", "generic-token")

	env := AuthEnvForRepo(repo, install.ParseOptions{})
	if env != nil {
		t.Fatalf("expected nil auth env for SSH remote, got: %v", env)
	}
}

func TestGetRemoteDefaultBranch_UsesOriginHEAD(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "trunk", map[string]string{
		"README.md": "# trunk\n",
	})
	repo := cloneRepo(t, remote)

	branch, err := GetRemoteDefaultBranch(repo)
	if err != nil {
		t.Fatalf("GetRemoteDefaultBranch failed: %v", err)
	}
	if branch != "trunk" {
		t.Fatalf("expected trunk, got %q", branch)
	}
}

func TestGetRemoteDefaultBranch_FallbackMainMaster(t *testing.T) {
	for _, wantBranch := range []string{"main", "master"} {
		t.Run(wantBranch, func(t *testing.T) {
			remote := createBareRemoteWithBranch(t, wantBranch, map[string]string{
				"README.md": "# " + wantBranch + "\n",
			})
			repo := cloneRepo(t, remote)
			runGit(t, repo, "update-ref", "-d", "refs/remotes/origin/HEAD")

			branch, err := GetRemoteDefaultBranch(repo)
			if err != nil {
				t.Fatalf("GetRemoteDefaultBranch failed: %v", err)
			}
			if branch != wantBranch {
				t.Fatalf("expected %s, got %q", wantBranch, branch)
			}
		})
	}
}

func TestGetRemoteDefaultBranch_FallbackFirstRemoteBranch(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "release", map[string]string{
		"README.md": "# release\n",
	})
	repo := cloneRepo(t, remote)
	runGit(t, repo, "update-ref", "-d", "refs/remotes/origin/HEAD")

	branch, err := GetRemoteDefaultBranch(repo)
	if err != nil {
		t.Fatalf("GetRemoteDefaultBranch failed: %v", err)
	}
	if branch != "release" {
		t.Fatalf("expected release, got %q", branch)
	}
}

func TestHasRemoteSkillDirs(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"README.md":            "# docs\n",
		"skill-one/SKILL.md":   "# one\n",
		"skill-two/README.txt": "x\n",
	})
	repo := cloneRepo(t, remote)

	hasSkills, err := HasRemoteSkillDirs(repo, "main")
	if err != nil {
		t.Fatalf("HasRemoteSkillDirs failed: %v", err)
	}
	if !hasSkills {
		t.Fatal("expected remote to have skill directories")
	}
}

func TestHasLocalContent(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".DS_Store\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".DS_Store"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	hasLocal, err := HasLocalContent(repo)
	if err != nil {
		t.Fatalf("HasLocalContent failed: %v", err)
	}
	if hasLocal {
		t.Fatal("expected .gitignore and ignored files alone to count as no local content")
	}

	if err := os.WriteFile(filepath.Join(repo, "reviewer.md"), []byte("# agent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hasLocal, err = HasLocalContent(repo)
	if err != nil {
		t.Fatalf("HasLocalContent failed: %v", err)
	}
	if !hasLocal {
		t.Fatal("expected a root-level file to count as local content")
	}
}

func TestGetChangedFiles_Rename(t *testing.T) {
	repo := initTestRepo(t)

	// Record the starting commit
	fromHash := runGit(t, repo, "rev-parse", "HEAD")

	// Rename README.md → GUIDE.md (keep content similar for rename detection)
	os.Rename(filepath.Join(repo, "README.md"), filepath.Join(repo, "GUIDE.md"))
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-m", "rename file")

	toHash := runGit(t, repo, "rev-parse", "HEAD")

	changes, err := GetChangedFiles(repo, fromHash, toHash)
	if err != nil {
		t.Fatalf("GetChangedFiles failed: %v", err)
	}

	// Should have at least one rename entry
	var found bool
	for _, c := range changes {
		if c.Status == "R" && c.Path == "GUIDE.md" {
			found = true
			if c.OldPath != "README.md" {
				t.Errorf("expected OldPath=README.md, got %q", c.OldPath)
			}
			break
		}
	}
	if !found {
		t.Errorf("expected rename entry for GUIDE.md, got: %+v", changes)
	}
}

func TestGetChangedFiles_AddModifyDelete(t *testing.T) {
	repo := initTestRepo(t)

	// Add a file to delete later
	os.WriteFile(filepath.Join(repo, "to-delete.txt"), []byte("delete me"), 0644)
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-m", "add to-delete")

	fromHash := runGit(t, repo, "rev-parse", "HEAD")

	// Add new, modify existing, delete file
	os.WriteFile(filepath.Join(repo, "new.txt"), []byte("new file"), 0644)
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("# modified"), 0644)
	os.Remove(filepath.Join(repo, "to-delete.txt"))
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-m", "mixed changes")

	toHash := runGit(t, repo, "rev-parse", "HEAD")

	changes, err := GetChangedFiles(repo, fromHash, toHash)
	if err != nil {
		t.Fatalf("GetChangedFiles failed: %v", err)
	}

	statuses := map[string]string{}
	for _, c := range changes {
		statuses[c.Path] = c.Status
	}

	if statuses["new.txt"] != "A" {
		t.Errorf("expected new.txt=A, got %q", statuses["new.txt"])
	}
	if statuses["README.md"] != "M" {
		t.Errorf("expected README.md=M, got %q", statuses["README.md"])
	}
	if statuses["to-delete.txt"] != "D" {
		t.Errorf("expected to-delete.txt=D, got %q", statuses["to-delete.txt"])
	}
}

func TestPullWithProgress(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"README.md": "# v1\n",
	})
	repo := cloneRepo(t, remote)

	updater := filepath.Join(t.TempDir(), "updater")
	runGit(t, "", "clone", remote, updater)
	runGit(t, updater, "config", "user.email", "test@test.com")
	runGit(t, updater, "config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(updater, "README.md"), []byte("# v2\n"), 0644); err != nil {
		t.Fatalf("failed writing update: %v", err)
	}
	runGit(t, updater, "add", "-A")
	runGit(t, updater, "commit", "-m", "update")
	runGit(t, updater, "push", "origin", "HEAD:main")

	info, err := PullWithProgress(repo, nil, func(string) {})
	if err != nil {
		t.Fatalf("PullWithProgress failed: %v", err)
	}
	if info.UpToDate {
		t.Fatalf("expected update to pull new commit")
	}
	if info.AfterHash == info.BeforeHash {
		t.Fatalf("expected before/after hash to differ")
	}
}

// divergeFromRemote commits remoteFile on another clone and pushes it, then
// commits localFile in repo without pushing, as two machines syncing would.
func divergeFromRemote(t *testing.T, remote, repo string, remoteFile, localFile [2]string) {
	t.Helper()
	other := cloneRepo(t, remote)
	for _, c := range []struct {
		dir  string
		file [2]string
	}{{other, remoteFile}, {repo, localFile}} {
		runGit(t, c.dir, "config", "user.email", "test@test.com")
		runGit(t, c.dir, "config", "user.name", "test")
		if err := os.WriteFile(filepath.Join(c.dir, c.file[0]), []byte(c.file[1]), 0644); err != nil {
			t.Fatal(err)
		}
		runGit(t, c.dir, "add", "-A")
		runGit(t, c.dir, "commit", "-m", "edit "+c.file[0])
	}
	runGit(t, other, "push", "origin", "HEAD:main")
}

func TestPullWithProgress_MergesDivergedHistory(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"README.md": "# v1\n"})
	repo := cloneRepo(t, remote)
	divergeFromRemote(t, remote, repo, [2]string{"remote.md", "r\n"}, [2]string{"local.md", "l\n"})

	if _, err := PullWithProgress(repo, nil, nil); err != nil {
		t.Fatalf("expected diverged pull to merge, got: %v", err)
	}
	for _, f := range []string{"remote.md", "local.md"} {
		if _, err := os.Stat(filepath.Join(repo, f)); err != nil {
			t.Errorf("expected %s after merge: %v", f, err)
		}
	}
}

func TestPullWithProgress_ConflictLeavesRepoClean(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"README.md": "# v1\n"})
	repo := cloneRepo(t, remote)
	divergeFromRemote(t, remote, repo, [2]string{"README.md", "# remote\n"}, [2]string{"README.md", "# local\n"})

	if _, err := PullWithProgress(repo, nil, nil); err == nil {
		t.Fatal("expected a conflicting pull to fail")
	}
	if status := runGit(t, repo, "status", "--porcelain"); status != "" {
		t.Fatalf("expected the merge to be aborted, got status:\n%s", status)
	}
}

// blockedPull pushes a remote commit that edits a.txt, adds added.txt, and
// edits sub/b.txt, then makes sub/ read-only so the pull fails partway: git
// writes a.txt and added.txt before it cannot unlink sub/b.txt.
func blockedPull(t *testing.T) string {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"a.txt": "a1\n", "sub/b.txt": "b1\n",
	})
	repo := cloneRepo(t, remote)
	other := cloneRepo(t, remote)
	runGit(t, other, "config", "user.email", "test@test.com")
	runGit(t, other, "config", "user.name", "test")
	for name, body := range map[string]string{"a.txt": "a2\n", "added.txt": "new\n", "sub/b.txt": "b2\n"} {
		if err := os.WriteFile(filepath.Join(other, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, other, "add", "-A")
	runGit(t, other, "commit", "-m", "remote edits")
	runGit(t, other, "push", "origin", "HEAD:main")

	sub := filepath.Join(repo, "sub")
	if err := os.Chmod(sub, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(sub, 0755) })
	return repo
}

func TestPullWithProgress_FailedCheckoutLeavesNoResidue(t *testing.T) {
	repo := blockedPull(t)

	if _, err := PullWithProgress(repo, nil, nil); err == nil {
		t.Fatal("expected the pull to fail on the read-only directory")
	}
	if status := runGit(t, repo, "status", "--porcelain", "-uall"); status != "" {
		t.Fatalf("expected the partial checkout to be undone, got status:\n%s", status)
	}
}

func TestPullWithProgress_FailedCheckoutKeepsLocalEdits(t *testing.T) {
	repo := blockedPull(t)
	notes := filepath.Join(repo, "notes.txt")
	if err := os.WriteFile(notes, []byte("mine\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := PullWithProgress(repo, nil, nil); err == nil {
		t.Fatal("expected the pull to fail on the read-only directory")
	}
	if got, err := os.ReadFile(notes); err != nil || string(got) != "mine\n" {
		t.Fatalf("expected the local edit to survive, got %q (%v)", got, err)
	}
}

// Whoever resolves the merge by hand has .metadata.json to resolve as well, so
// the message names it; the files to choose a side for leave it out (#1644).
// Git names files from the top of the repo, so the message has to name that
// folder too when the source is a folder inside a larger repo.
func TestCheckConflicts_NamesTheRepoFolder(t *testing.T) {
	repo := initTestRepo(t)
	source := filepath.Join(repo, "skills")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(text string) {
		if err := os.WriteFile(filepath.Join(source, "ref.md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, repo, "add", "-A")
		runGit(t, repo, "commit", "-m", text)
	}
	save("base")
	runGit(t, repo, "branch", "other")
	save("ours")
	ours := strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))
	runGit(t, repo, "checkout", "other")
	save("theirs")
	merge := exec.Command("git", "merge", ours)
	merge.Dir = repo
	_ = merge.Run() // expected to conflict

	err := CheckConflicts(source)
	want := "/" + filepath.Base(repo) + " with git add"
	if err == nil || !strings.Contains(err.Error(), "conflicts in skills/ref.md;") || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want skills/ref.md and a folder ending in %q", err, want)
	}
}

func TestPullWithProgress_ConflictNamesMetadata(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"README.md": "# v1\n", ".metadata.json": "{}\n"})
	repo := cloneRepo(t, remote)
	divergeFromRemote(t, remote, repo, [2]string{"README.md", "# remote\n"}, [2]string{"README.md", "# local\n"})
	divergeFromRemote(t, remote, repo,
		[2]string{".metadata.json", `{"version": 1}`}, [2]string{".metadata.json", `{"version": 2}`})

	_, err := PullWithProgress(repo, nil, nil)
	var conflict *PullConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("error = %v, want a conflict", err)
	}
	if !strings.Contains(err.Error(), "both changed README.md, .metadata.json;") {
		t.Errorf("message does not name both files: %v", err)
	}
	if got := conflict.Paths(); len(got) != 1 || got[0] != "README.md" {
		t.Errorf("files to choose for = %v, want README.md only", got)
	}
}

func TestPullWithProgress_ResolvesMetadataConflict(t *testing.T) {
	meta := func(entries string) string {
		return `{"version": 1, "entries": {` + entries + `}}` + "\n"
	}
	shared := func(at string) string {
		return `"shared": {"source": "github.com/o/r/shared", "installed_at": "` + at + `"}`
	}
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		".metadata.json": meta(shared("2026-01-01T00:00:00Z")),
	})
	repo := cloneRepo(t, remote)
	divergeFromRemote(t, remote, repo,
		[2]string{".metadata.json", meta(shared("2026-03-01T00:00:00Z") + `, "remote-only": {"source": "r"}`)},
		[2]string{".metadata.json", meta(shared("2026-02-01T00:00:00Z") + `, "local-only": {"source": "l"}`)})

	if _, err := PullWithProgress(repo, nil, nil); err != nil {
		t.Fatalf("expected a metadata-only conflict to resolve, got: %v", err)
	}
	store, err := install.LoadMetadata(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"remote-only", "local-only"} {
		if !store.Has(name) {
			t.Errorf("expected entry %q after merge", name)
		}
	}
	if got := store.Get("shared").InstalledAt.Format("2006-01-02"); got != "2026-03-01" {
		t.Errorf("expected the later installed_at to win, got %s", got)
	}
	if status := runGit(t, repo, "status", "--porcelain"); status != "" {
		t.Fatalf("expected the merge to be committed, got status:\n%s", status)
	}
}

func TestForcePullWithProgress(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"README.md": "# v1\n",
	})
	repo := cloneRepo(t, remote)
	runGit(t, repo, "config", "user.email", "test@test.com")
	runGit(t, repo, "config", "user.name", "test")

	// Add remote commit.
	updater := filepath.Join(t.TempDir(), "updater")
	runGit(t, "", "clone", remote, updater)
	runGit(t, updater, "config", "user.email", "test@test.com")
	runGit(t, updater, "config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(updater, "README.md"), []byte("# remote\n"), 0644); err != nil {
		t.Fatalf("failed writing remote update: %v", err)
	}
	runGit(t, updater, "add", "-A")
	runGit(t, updater, "commit", "-m", "remote update")
	runGit(t, updater, "push", "origin", "HEAD:main")

	// Create divergent local commit.
	if err := os.WriteFile(filepath.Join(repo, "local.txt"), []byte("local"), 0644); err != nil {
		t.Fatalf("failed writing local update: %v", err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-m", "local change")

	info, err := ForcePullWithProgress(repo, nil, func(string) {})
	if err != nil {
		t.Fatalf("ForcePullWithProgress failed: %v", err)
	}
	if info.UpToDate {
		t.Fatalf("expected force pull to change local hash")
	}
	if info.AfterHash == info.BeforeHash {
		t.Fatalf("expected before/after hash to differ")
	}

	content, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatalf("failed reading README after force pull: %v", err)
	}
	if !strings.Contains(string(content), "remote") {
		t.Fatalf("expected repo to reset to remote content, got: %s", content)
	}
}

func TestListLocalBranches(t *testing.T) {
	repo := initTestRepo(t)

	branches, err := ListLocalBranches(repo)
	if err != nil {
		t.Fatalf("ListLocalBranches failed: %v", err)
	}
	if len(branches) != 1 {
		t.Fatalf("expected 1 branch, got %d: %v", len(branches), branches)
	}

	// Create another branch
	runGit(t, repo, "branch", "feature-x")
	branches, err = ListLocalBranches(repo)
	if err != nil {
		t.Fatalf("ListLocalBranches failed: %v", err)
	}
	if len(branches) != 2 {
		t.Fatalf("expected 2 branches, got %d: %v", len(branches), branches)
	}
	found := false
	for _, b := range branches {
		if b == "feature-x" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected to find feature-x in %v", branches)
	}
}

func TestListRemoteBranches(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"README.md": "# test\n",
	})
	repo := cloneRepo(t, remote)

	// Push a second branch to remote
	updater := filepath.Join(t.TempDir(), "updater")
	runGit(t, "", "clone", remote, updater)
	runGit(t, updater, "config", "user.email", "test@test.com")
	runGit(t, updater, "config", "user.name", "test")
	runGit(t, updater, "checkout", "-b", "develop")
	os.WriteFile(filepath.Join(updater, "dev.txt"), []byte("dev"), 0644)
	runGit(t, updater, "add", "-A")
	runGit(t, updater, "commit", "-m", "dev branch")
	runGit(t, updater, "push", "origin", "develop")

	// Fetch so repo knows about remote develop
	runGit(t, repo, "fetch")

	remoteBranches, err := ListRemoteBranches(repo)
	if err != nil {
		t.Fatalf("ListRemoteBranches failed: %v", err)
	}

	// "main" is local, so only "develop" should appear as remote-only
	found := false
	for _, b := range remoteBranches {
		if b == "main" {
			t.Error("main should not be in remote-only list (it exists locally)")
		}
		if b == "develop" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected develop in remote branches, got: %v", remoteBranches)
	}
}

func TestCheckout_LocalBranch(t *testing.T) {
	repo := initTestRepo(t)

	// Create a local branch and switch back
	runGit(t, repo, "branch", "feature-a")

	if err := Checkout(repo, "feature-a"); err != nil {
		t.Fatalf("Checkout local branch failed: %v", err)
	}

	branch, _ := GetCurrentBranch(repo)
	if branch != "feature-a" {
		t.Errorf("expected branch feature-a, got %s", branch)
	}
}

func TestCheckout_RemoteBranch(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"README.md": "# test\n",
	})
	repo := cloneRepo(t, remote)

	// Push a develop branch to remote via another clone
	updater := filepath.Join(t.TempDir(), "updater")
	runGit(t, "", "clone", remote, updater)
	runGit(t, updater, "config", "user.email", "test@test.com")
	runGit(t, updater, "config", "user.name", "test")
	runGit(t, updater, "checkout", "-b", "develop")
	os.WriteFile(filepath.Join(updater, "dev.txt"), []byte("dev"), 0644)
	runGit(t, updater, "add", "-A")
	runGit(t, updater, "commit", "-m", "dev branch")
	runGit(t, updater, "push", "origin", "develop")

	// Fetch so repo sees origin/develop
	runGit(t, repo, "fetch")

	// Checkout remote-only branch
	if err := Checkout(repo, "develop"); err != nil {
		t.Fatalf("Checkout remote branch failed: %v", err)
	}

	branch, _ := GetCurrentBranch(repo)
	if branch != "develop" {
		t.Errorf("expected branch develop, got %s", branch)
	}
}

func TestCheckout_NonexistentBranch(t *testing.T) {
	repo := initTestRepo(t)

	err := Checkout(repo, "does-not-exist")
	if err == nil {
		t.Error("expected error for non-existent branch")
	}
}

func TestGetRemoteURL(t *testing.T) {
	dir := initTestRepo(t)

	// No remote → error (git exits non-zero when no remote configured)
	url, err := GetRemoteURL(dir)
	if err == nil {
		t.Fatal("GetRemoteURL() expected error for repo with no remote, got nil")
	}
	if url != "" {
		t.Errorf("GetRemoteURL() = %q, want empty on error", url)
	}

	// Add remote
	addRemote(t, dir, "https://github.com/test/repo.git")

	url, err = GetRemoteURL(dir)
	if err != nil {
		t.Fatalf("GetRemoteURL() error: %v", err)
	}
	if url != "https://github.com/test/repo.git" {
		t.Errorf("GetRemoteURL() = %q, want %q", url, "https://github.com/test/repo.git")
	}
}

func TestGetHeadMessage(t *testing.T) {
	dir := initTestRepo(t) // commits "initial"

	msg, err := GetHeadMessage(dir)
	if err != nil {
		t.Fatalf("GetHeadMessage() error: %v", err)
	}
	if msg != "initial" {
		t.Errorf("GetHeadMessage() = %q, want %q", msg, "initial")
	}
}

func TestGetTrackingBranch(t *testing.T) {
	dir := initTestRepo(t)

	// No upstream → empty string, no error
	branch, err := GetTrackingBranch(dir)
	if err != nil {
		t.Fatalf("GetTrackingBranch() error: %v", err)
	}
	if branch != "" {
		t.Errorf("GetTrackingBranch() = %q, want empty", branch)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()

	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v (%s)", args, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}

func createBareRemoteWithBranch(t *testing.T, branch string, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	remote := filepath.Join(root, "remote.git")
	runGit(t, "", "init", "--bare", remote)

	seed := filepath.Join(root, "seed")
	runGit(t, "", "clone", remote, seed)
	runGit(t, seed, "config", "user.email", "test@test.com")
	runGit(t, seed, "config", "user.name", "test")
	for rel, content := range files {
		path := filepath.Join(seed, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("failed to create dir for %s: %v", rel, err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", rel, err)
		}
	}
	runGit(t, seed, "add", "-A")
	runGit(t, seed, "commit", "-m", "seed "+branch)
	runGit(t, seed, "push", "origin", "HEAD:"+branch)
	runGit(t, remote, "symbolic-ref", "HEAD", "refs/heads/"+branch)
	return remote
}

func cloneRepo(t *testing.T, remote string) string {
	t.Helper()

	repo := filepath.Join(t.TempDir(), "repo")
	runGit(t, "", "clone", remote, repo)
	return repo
}

func TestSetOrAddRemote(t *testing.T) {
	repo := initTestRepo(t)

	// Adds origin when absent.
	if err := SetOrAddRemote(repo, "https://example.com/a.git"); err != nil {
		t.Fatalf("add origin: %v", err)
	}
	if got, _ := GetRemoteURL(repo); got != "https://example.com/a.git" {
		t.Errorf("origin = %q, want a.git", got)
	}

	// Updates the URL when origin already exists.
	if err := SetOrAddRemote(repo, "https://example.com/b.git"); err != nil {
		t.Fatalf("update origin: %v", err)
	}
	if got, _ := GetRemoteURL(repo); got != "https://example.com/b.git" {
		t.Errorf("origin = %q, want b.git", got)
	}

	// Rejects flag-smuggling URLs (argv injection) without invoking git.
	if err := SetOrAddRemote(repo, "--upload-pack=touch /tmp/pwned"); err == nil {
		t.Error("expected dash-prefixed remote URL to be rejected")
	}
	if got, _ := GetRemoteURL(repo); got != "https://example.com/b.git" {
		t.Errorf("origin changed after rejected input: %q", got)
	}
}

func TestAheadCount_CountsUnpushedCommits(t *testing.T) {
	repo := cloneRepo(t, createBareRemoteWithBranch(t, "main", map[string]string{"a/SKILL.md": "# a\n"}))
	runGit(t, repo, "-c", "user.name=test", "-c", "user.email=test@test.com", "commit", "--allow-empty", "-m", "local")

	if got := AheadCount(repo); got != 1 {
		t.Fatalf("AheadCount() = %d, want 1", got)
	}
}

func TestFirstPull_MergesUnrelatedRemoteHistory(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"remote-skill/SKILL.md": "# remote\n"})
	repo := initTestRepo(t)
	if err := os.MkdirAll(filepath.Join(repo, "local-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "remote", "add", "origin", remote)

	if _, err := FirstPull(repo, false, install.ParseOptions{}); err != nil {
		t.Fatalf("FirstPull() error: %v", err)
	}
	_, statErr := os.Stat(filepath.Join(repo, "remote-skill", "SKILL.md"))
	if statErr != nil || !HasUpstream(repo) {
		t.Fatalf("expected remote files merged and upstream set (stat err: %v, upstream: %v)", statErr, HasUpstream(repo))
	}
}

func TestFirstPull_KeepsFilesOnlyLocalCommits(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"remote-skill/SKILL.md": "# remote\n"})
	repo := initTestRepo(t) // commits README.md at the root, no directories
	runGit(t, repo, "remote", "add", "origin", remote)

	if _, err := FirstPull(repo, false, install.ParseOptions{}); err != nil {
		t.Fatalf("FirstPull() error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repo, "README.md")); err != nil {
		t.Fatalf("local committed file was discarded: %v", err)
	}
}

func TestFirstPull_RootScopeScaffoldMergesAndStaysClean(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{"skills/remote-skill/SKILL.md": "# remote\n"})
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@test.com")
	runGit(t, repo, "config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("config.yaml\n.DS_Store\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", ".gitignore")
	runGit(t, repo, "commit", "-m", "scaffold")
	if err := os.MkdirAll(filepath.Join(repo, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "config.yaml"), []byte("source: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "remote", "add", "origin", remote)

	if _, err := FirstPull(repo, false, install.ParseOptions{}); err != nil {
		t.Fatalf("FirstPull() error: %v", err)
	}
	if dirty, err := IsDirty(repo); err != nil || dirty {
		t.Fatalf("expected the root-scope ignore rule to survive (dirty=%v, err=%v): %s", dirty, err, runGit(t, repo, "status", "--porcelain"))
	}
}

func TestFirstPull_RootScopeRemoteTracksConfig_Refused(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"config.yaml":                  "source: remote\n",
		"skills/remote-skill/SKILL.md": "# remote\n",
	})
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@test.com")
	runGit(t, repo, "config", "user.name", "test")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("config.yaml\n.DS_Store\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", ".gitignore")
	runGit(t, repo, "commit", "-m", "scaffold")
	if err := os.MkdirAll(filepath.Join(repo, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "config.yaml"), []byte("source: local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "remote", "add", "origin", remote)

	// Merge path (force=false) must refuse
	_, err := FirstPull(repo, false, install.ParseOptions{})
	if !errors.Is(err, ErrRemoteTracksConfig) {
		t.Fatalf("FirstPull(force=false) err = %v, want ErrRemoteTracksConfig", err)
	}
	content, err := os.ReadFile(filepath.Join(repo, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "source: local\n" {
		t.Fatalf("local config.yaml was overwritten: got %q, want %q", string(content), "source: local\n")
	}

	// Reset path (force=true) must also refuse
	_, err = FirstPull(repo, true, install.ParseOptions{})
	if !errors.Is(err, ErrRemoteTracksConfig) {
		t.Fatalf("FirstPull(force=true) err = %v, want ErrRemoteTracksConfig", err)
	}
	content, err = os.ReadFile(filepath.Join(repo, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "source: local\n" {
		t.Fatalf("local config.yaml was overwritten on force: got %q, want %q", string(content), "source: local\n")
	}
}

func TestFirstPull_NonRootScopeRemoteTracksConfig_Allowed(t *testing.T) {
	// A non-root scope repo has no local config.yaml and does not ignore config.yaml.
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		"config.yaml":           "dummy\n",
		"remote-skill/SKILL.md": "# remote\n",
	})
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@test.com")
	runGit(t, repo, "config", "user.name", "test")
	runGit(t, repo, "remote", "add", "origin", remote)

	if _, err := FirstPull(repo, false, install.ParseOptions{}); err != nil {
		t.Fatalf("FirstPull() error: %v", err)
	}
}

func TestFirstPull_EmptyRemoteReportsNoBranches(t *testing.T) {
	remote := filepath.Join(t.TempDir(), "remote.git")
	runGit(t, "", "init", "--bare", remote)
	repo := initTestRepo(t)
	runGit(t, repo, "remote", "add", "origin", remote)

	if _, err := FirstPull(repo, false, install.ParseOptions{}); !errors.Is(err, ErrNoRemoteBranches) {
		t.Fatalf("FirstPull() error = %v, want ErrNoRemoteBranches", err)
	}
}

// Git exports GIT_DIR to hooks; commands on a skillshare repo must still act
// on that repo (#852).
func TestGetCurrentFullHash_IgnoresCallerGitDir(t *testing.T) {
	repo := initTestRepo(t)
	caller := initTestRepo(t)
	runGit(t, caller, "commit", "--allow-empty", "-m", "caller")
	want := runGit(t, repo, "rev-parse", "HEAD")

	t.Setenv("GIT_DIR", filepath.Join(caller, ".git"))
	got, err := GetCurrentFullHash(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("GetCurrentFullHash() = %s, want %s from the repo, not GIT_DIR", got, want)
	}
}

func TestAuthEnvForRepo_ConfiguredProviderOrigins(t *testing.T) {
	for _, provider := range []struct {
		name  string
		token string
		opts  install.ParseOptions
	}{
		{"gitea", "GITEA_TOKEN", install.ParseOptions{GiteaHosts: []string{"forge.example"}}},
		{"cnb", "CNB_TOKEN", install.ParseOptions{CNBHosts: []string{"forge.example"}}},
	} {
		t.Run(provider.name, func(t *testing.T) {
			t.Setenv("SKILLSHARE_GIT_TOKEN", "")
			t.Setenv(provider.token, "private-provider-token")
			for _, host := range []string{"forge.example", "forge.example.attacker.test"} {
				repo := initTestRepo(t)
				addRemote(t, repo, "https://"+host+"/org/repo.git")
				env := AuthEnvForRepo(repo, provider.opts)
				if host == "forge.example" {
					if !slices.Contains(env, "SKILLSHARE_GIT_AUTH_PASSWORD=private-provider-token") {
						t.Fatalf("configured provider origin missing credentials: %v", env)
					}
				} else if env != nil {
					t.Fatalf("lookalike origin received credentials: %v", env)
				}
				if env := AuthEnvForRepo(repo, install.ParseOptions{}); env != nil {
					t.Fatalf("unconfigured provider origin received credentials: %v", env)
				}
			}
		})
	}
}

// No status shows a personal override, so a first pull must not replace it unasked.
func TestFirstPull_KeepsALocalOverride(t *testing.T) {
	for name, tc := range map[string]struct{ force, ignored bool }{
		"force":          {force: true},
		"ignored":        {ignored: true},
		"ignored, force": {force: true, ignored: true},
	} {
		t.Run(name, func(t *testing.T) {
			remote := createBareRemoteWithBranch(t, "main", map[string]string{"skills/.skillignore.local": "theirs\n"})
			repo := initTestRepo(t)
			runGit(t, repo, "remote", "add", "origin", remote)
			local := filepath.Join(repo, "skills", ".skillignore.local")
			if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(local, []byte("mine\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.ignored {
				if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".skillignore.local\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				runGit(t, repo, "add", ".gitignore")
				runGit(t, repo, "commit", "-m", "ignore")
			}

			_, err := FirstPull(repo, tc.force, install.ParseOptions{})

			if got, _ := os.ReadFile(local); err == nil || string(got) != "mine\n" {
				t.Errorf("err = %v, file = %q", err, got)
			}
		})
	}
}

func TestFirstPull_MergesInstallRecords(t *testing.T) {
	remote := createBareRemoteWithBranch(t, "main", map[string]string{
		".metadata.json": `{"version":1,"entries":{"other":{"source":"remote"}}}`,
	})
	repo := initTestRepo(t)
	runGit(t, repo, "remote", "add", "origin", remote)
	if err := os.WriteFile(filepath.Join(repo, ".metadata.json"), []byte(`{"version":1,"entries":{"mine":{"source":"local"}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", ".metadata.json")
	runGit(t, repo, "commit", "-m", "local install")

	if _, err := FirstPull(repo, false, install.ParseOptions{}); err != nil {
		t.Fatal(err)
	}
	store, err := install.LoadMetadata(repo)
	if err != nil || !store.Has("mine") || !store.Has("other") || !HasUpstream(repo) {
		t.Fatalf("expected both records and upstream tracking: %v, %v", store, err)
	}
	if status := runGit(t, repo, "status", "--porcelain"); status != "" {
		t.Fatal(status)
	}
}

func TestPullManagedIgnore(t *testing.T) {
	const path = "skills/.gitignore"
	const start = "# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\n"
	const end = "# END SKILLSHARE MANAGED\n"
	for _, tc := range []struct {
		name, base, local, other, want string
	}{
		{"first block", "", start + "_one/\n" + end, start + "_two/\n" + end, start + "_one/\n_two/\n" + end},
		{"first block with local rule", "old\n", "old\nlocal\n\n" + start + "_one/\n" + end,
			"old\n\n" + start + "_two/\n" + end, "old\nlocal\n\n" + start + "_one/\n_two/\n" + end},
		{"keep user edits", "old\n" + start + "_shared/\n" + end, "new\n" + start + "_shared/\n_one/\n" + end,
			"old\n" + start + "_shared/\n_two/\n" + end, "new\n" + start + "_shared/\n_one/\n_two/\n" + end},
		{"user conflict", "old\n" + start + end, "mine\n" + start + "_one/\n" + end, "theirs\n" + start + "_two/\n" + end, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := createBareRemoteWithBranch(t, "main", map[string]string{path: tc.base})
			repo := cloneRepo(t, remote)
			divergeFromRemote(t, remote, repo, [2]string{path, tc.other}, [2]string{path, tc.local})
			_, err := PullWithProgress(repo, nil, nil)
			want := tc.want
			if want == "" {
				var conflict *PullConflictError
				if !errors.As(err, &conflict) || !slices.Equal(conflict.Paths(), []string{path}) {
					t.Fatalf("expected a user conflict, got %v", err)
				}
				want = tc.local
			} else if err != nil {
				t.Fatal(err)
			}
			if got := runGit(t, repo, "show", "HEAD:"+path); got != strings.TrimSpace(want) {
				t.Fatalf("got %q, want %q", got, want)
			}
			if status := runGit(t, repo, "status", "--porcelain"); status != "" {
				t.Fatal(status)
			}
		})
	}
}

func TestPushNeedsPull(t *testing.T) {
	for _, output := range []string{
		"remote: ! [rejected] main -> main (fetch first)\n ! [remote rejected] HEAD -> main (pre-receive hook declined)",
		" ! [rejected] HEAD -> non-fast-forward (stale info)",
		" ! [rejected] HEAD -> main (stale info)\nhint: fetch first",
		"fatal: Could not resolve host: example.invalid",
	} {
		if PushNeedsPull(output) {
			t.Errorf("unexpected pull advice for %q", output)
		}
	}
}

func TestFetchWithEnvRedactsCredentials(t *testing.T) {
	repo := initTestRepo(t)
	remote := "file://" + filepath.ToSlash(filepath.Join(t.TempDir(), "private-env.git")) + "?token=private-query"
	addRemote(t, repo, remote)
	t.Setenv("GITHUB_TOKEN", "private-env")
	err := FetchWithEnv(repo, nil)
	if err == nil || strings.Contains(err.Error(), "private-") || strings.Contains(err.Error(), "exit status") {
		t.Fatal("expected sanitized fetch diagnostic")
	}
}

func TestChangesForUpdate_OnlyUntrackedRootOverrides(t *testing.T) {
	dir := initTestRepo(t)
	for _, name := range []string{".skillignore.local", ".agentignore.local"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("!mine\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if changes, _, err := ChangesForUpdate(dir, true); err != nil || len(changes) != 0 {
		t.Fatalf("untracked overrides: %v, %v", changes, err)
	}
	if dirty, err := IsDirty(dir); err != nil || !dirty {
		t.Fatalf("destructive operations must still see untracked overrides: %v, %v", dirty, err)
	}
	runGit(t, dir, "add", ".agentignore.local")
	if err := os.WriteFile(filepath.Join(dir, "mine"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	want := []LocalChange{{Code: "A ", Path: ".agentignore.local"}, {Code: "??", Path: "mine"}}
	for _, list := range []bool{false, true} {
		if changes, _, err := ChangesForUpdate(dir, list); err != nil || !slices.Equal(changes, want) {
			t.Errorf("listFiles=%v: got %v, %v; want %v", list, changes, err, want)
		}
	}
}

func TestTopLevel(t *testing.T) {
	repo := initTestRepo(t)
	sub := filepath.Join(repo, "skills", "one")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	top, ok := TopLevel(sub)
	if !ok {
		t.Fatal("TopLevel said a folder in the repo is not in a work tree")
	}
	if !sameDir(top, repo) {
		t.Fatalf("TopLevel(%s) = %q, want %q", sub, top, repo)
	}
	if top, ok := TopLevel(t.TempDir()); ok || top != "" {
		t.Fatalf("TopLevel outside a repo = %q, %v; want \"\", false", top, ok)
	}
}

// sameDir compares two paths as directories, allowing for each spelling of
// the temp directory (on Windows, a short 8.3 name and its long form).
func sameDir(a, b string) bool {
	ai, aErr := os.Stat(a)
	bi, bErr := os.Stat(b)
	return aErr == nil && bErr == nil && os.SameFile(ai, bi)
}
