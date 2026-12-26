package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/sync"
)

func runGitInDir(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, out)
	}
}

func TestDisplayTrackedRepos_ShowsCleanAndBehindWithoutNetwork(t *testing.T) {
	tmp := t.TempDir()
	remote := filepath.Join(tmp, "remote.git")
	runGitInDir(t, tmp, "init", "--bare", "-b", "main", remote)

	seed := filepath.Join(tmp, "seed")
	runGitInDir(t, tmp, "clone", remote, seed)
	if err := os.MkdirAll(filepath.Join(seed, "my-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, "my-skill", "SKILL.md"), []byte("# v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitInDir(t, seed, "add", "-A")
	runGitInDir(t, seed, "commit", "-m", "v1")
	runGitInDir(t, seed, "push", "origin", "main")

	source := filepath.Join(tmp, "source")
	repoPath := filepath.Join(source, "_team")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitInDir(t, source, "clone", remote, repoPath)

	discovered, err := sync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	// Clean checkout with no fetched upstream commits ahead should say "clean", not "up to date".
	cleanOut := captureStdout(t, func() { displayTrackedRepos([]string{"_team"}, discovered, source) })
	if strings.Contains(cleanOut, "up to date") {
		t.Errorf("clean list output should not claim 'up to date' without remote check:\n%s", cleanOut)
	}
	if !strings.Contains(cleanOut, "clean") {
		t.Errorf("clean list output should report 'clean':\n%s", cleanOut)
	}

	// Advance remote and fetch locally (as `skillshare check` does) without merging.
	if err := os.WriteFile(filepath.Join(seed, "my-skill", "SKILL.md"), []byte("# v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitInDir(t, seed, "add", "-A")
	runGitInDir(t, seed, "commit", "-m", "v2")
	runGitInDir(t, seed, "push", "origin", "main")
	runGitInDir(t, repoPath, "fetch", "origin")

	behindOut := captureStdout(t, func() { displayTrackedRepos([]string{"_team"}, discovered, source) })
	if strings.Contains(behindOut, "up to date") || strings.Contains(behindOut, "clean") {
		t.Errorf("behind list output must not report clean/up to date:\n%s", behindOut)
	}
	if !strings.Contains(behindOut, "1 commit behind") {
		t.Errorf("behind list output should report '1 commit behind':\n%s", behindOut)
	}

	// Both dirty and behind should report both facts.
	if err := os.WriteFile(filepath.Join(repoPath, "local.md"), []byte("edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dirtyBehindOut := captureStdout(t, func() { displayTrackedRepos([]string{"_team"}, discovered, source) })
	if !strings.Contains(dirtyBehindOut, "has changes") || !strings.Contains(dirtyBehindOut, "1 commit behind") {
		t.Errorf("dirty+behind list output should report both 'has changes' and '1 commit behind':\n%s", dirtyBehindOut)
	}
}
