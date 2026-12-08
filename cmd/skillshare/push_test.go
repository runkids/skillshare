package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	gitops "skillshare/internal/git"
	"skillshare/internal/testutil"
)

func TestCommitConfigSafety_LeavesOtherEditsUncommitted(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.email", "t@t.com")
	runGit(t, repo, "config", "user.name", "t")
	for name, body := range map[string]string{"config.yaml": "k: v\n", "skill.md": "# a\n"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "track config")
	if _, err := gitops.EnsureConfigUntracked(repo); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "skill.md"), []byte("# edited during pull\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := commitConfigSafety(repo); err != nil {
		t.Fatal(err)
	}
	if tree := runGit(t, repo, "ls-tree", "--name-only", "HEAD"); strings.Contains(tree, "config.yaml") || !strings.Contains(tree, ".gitignore") {
		t.Fatalf("HEAD tree = %q; want config.yaml removed and .gitignore committed", tree)
	}
	if status := runGit(t, repo, "status", "--porcelain"); status != "M skill.md" {
		t.Fatalf("status = %q; want only the unrelated edit left uncommitted", status)
	}
}

func TestCommitConfigSafety_RefusesOtherGitignoreEdits(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.email", "t@t.com")
	runGit(t, repo, "config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(repo, "config.yaml"), []byte("k: v\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "track config")
	if _, err := gitops.EnsureConfigUntracked(repo); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(repo, ".gitignore"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("node_modules/\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	head := runGit(t, repo, "rev-parse", "HEAD")

	if err := commitConfigSafety(repo); err == nil {
		t.Fatal("commitConfigSafety() = nil; want an error for a concurrent .gitignore edit")
	}
	if got := runGit(t, repo, "rev-parse", "HEAD"); got != head {
		t.Fatal("commitConfigSafety() committed despite the concurrent .gitignore edit")
	}
}

func TestPushPullRejectsRemoteInvalidSharedFile(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, bare, "main", map[string]string{"team.yaml": "version: 1\n"})
	testutil.RunGit(t, "", "clone", bare, sb.SourcePath)
	testutil.ConfigureGitUser(t, sb.SourcePath)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + filepath.Join(sb.SourcePath, "team.yaml") + "}\n")
	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", bare, other)
	testutil.ConfigureGitUser(t, other)
	if err := os.WriteFile(filepath.Join(other, "team.yaml"), []byte("version: 2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, other, "add", "team.yaml")
	testutil.RunGit(t, other, "commit", "-m", "invalid")
	testutil.RunGit(t, other, "push")
	if err := os.WriteFile(filepath.Join(sb.SourcePath, "notes.txt"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	before := testutil.RunGit(t, bare, "show-ref")
	err := cmdPush([]string{"--pull"})
	if err == nil || !strings.Contains(err.Error(), "version") || strings.Contains(err.Error(), "nothing staged") {
		t.Fatalf("invalid shared file accepted: %v", err)
	}
	if after := testutil.RunGit(t, bare, "show-ref"); after != before {
		t.Fatalf("remote changed: %s", after)
	}
}
