package check

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

func TestParallelCheckRepos_Empty(t *testing.T) {
	results := ParallelCheckRepos(nil, nil)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParallelCheckRepos_CallbackCount(t *testing.T) {
	inputs := []RepoCheckInput{
		{Name: "repo-a", RepoPath: "/nonexistent/a"},
		{Name: "repo-b", RepoPath: "/nonexistent/b"},
		{Name: "repo-c", RepoPath: "/nonexistent/c"},
	}

	var count int64
	results := ParallelCheckRepos(inputs, func() {
		atomic.AddInt64(&count, 1)
	})

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}
	if count != 3 {
		t.Errorf("expected onDone called 3 times, got %d", count)
	}
	for i, r := range results {
		if r.Status != "error" {
			t.Errorf("result[%d]: expected status 'error', got %q", i, r.Status)
		}
	}

	// Verify index alignment
	if results[0].Name != "repo-a" {
		t.Errorf("results[0].Name = %q, want %q", results[0].Name, "repo-a")
	}
	if results[1].Name != "repo-b" {
		t.Errorf("results[1].Name = %q, want %q", results[1].Name, "repo-b")
	}
	if results[2].Name != "repo-c" {
		t.Errorf("results[2].Name = %q, want %q", results[2].Name, "repo-c")
	}
}

func TestParallelCheckRepos_NilCallback(t *testing.T) {
	inputs := []RepoCheckInput{{Name: "x", RepoPath: "/nonexistent"}}
	results := ParallelCheckRepos(inputs, nil)
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestParallelCheckURLs_Empty(t *testing.T) {
	results := ParallelCheckURLs(nil, nil)
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestParallelCheckURLs_CallbackCount(t *testing.T) {
	inputs := []URLCheckInput{
		{RepoURL: "https://invalid.example.com/a.git"},
		{RepoURL: "https://invalid.example.com/b.git"},
	}

	var count int64
	results := ParallelCheckURLs(inputs, func() {
		atomic.AddInt64(&count, 1)
	})

	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
	if count != 2 {
		t.Errorf("expected onDone called 2 times, got %d", count)
	}
	for i, r := range results {
		if r.Err == nil {
			t.Errorf("result[%d]: expected error, got nil", i)
		}
	}
}

func TestParallelCheckURLs_IndexAlignment(t *testing.T) {
	inputs := []URLCheckInput{
		{RepoURL: "https://invalid.example.com/first.git"},
		{RepoURL: "https://invalid.example.com/second.git"},
	}

	results := ParallelCheckURLs(inputs, nil)
	if results[0].RepoURL != inputs[0].RepoURL {
		t.Errorf("results[0].RepoURL = %q, want %q", results[0].RepoURL, inputs[0].RepoURL)
	}
	if results[1].RepoURL != inputs[1].RepoURL {
		t.Errorf("results[1].RepoURL = %q, want %q", results[1].RepoURL, inputs[1].RepoURL)
	}
}

func TestCheckOneRepo_UnbornLinkedBranch(t *testing.T) {
	dir, source := t.TempDir(), t.TempDir()
	gitRun(t, dir, "init", "-b", "main")
	link := filepath.Join(source, "_dev")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	input := RepoCheckInput{Name: "_dev", RepoPath: link, SourceDir: source, Follow: sourcewalk.NewFollow(source, nil)}
	if got := checkOneRepo(input); got.Status != "local" || got.Branch != "main" {
		t.Errorf("unborn linked branch: %+v", got)
	}
}

func TestCheckOneRepo_UnpushedBranch(t *testing.T) {
	origin := setupBareRepoWithSubdir(t, "mine", "SKILL.md", "# Mine")
	root := t.TempDir()
	dir := filepath.Join(root, "_dev")
	gitRun(t, "", "clone", origin, dir)
	gitRun(t, dir, "checkout", "-b", "feature")
	source := t.TempDir()
	link := filepath.Join(source, "_dev")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	unlinked := RepoCheckInput{Name: "_dev", RepoPath: dir, SourceDir: root}
	input := RepoCheckInput{Name: "_dev", RepoPath: link, SourceDir: source, Follow: sourcewalk.NewFollow(source, nil)}
	record := func(branch string) {
		t.Helper()
		store := install.NewMetadataStore()
		store.Set("_dev", &install.MetadataEntry{Source: origin, Tracked: true, Branch: branch})
		for _, path := range []string{root, source} {
			if err := store.Save(path); err != nil {
				t.Fatal(err)
			}
		}
	}

	gitRun(t, dir, "commit", "--allow-empty", "-m", "advance feature")
	gitRun(t, dir, "push", "origin", "feature")
	gitRun(t, dir, "checkout", "-B", "feature", "HEAD~1")
	record("main")
	if got := checkOneRepo(input); got.Status != "local" || got.Behind != 0 || got.Message != "not checked: checked out feature, tracking main" {
		t.Errorf("linked off branch: %+v", got)
	}
	if got := checkOneRepo(unlinked); got.Status != "error" || got.Message != "checked out feature, tracking main" {
		t.Errorf("unlinked off branch: %+v", got)
	}

	record("")
	gitRun(t, dir, "tag", "feature")
	if got := checkOneRepo(input); got.Status != "behind" || got.Behind != 1 || got.Branch != "feature" {
		t.Errorf("branch also named by a tag: %+v", got)
	}
	gitRun(t, dir, "checkout", "-b", "topic")
	if got := checkOneRepo(unlinked); got.Status != "error" {
		t.Errorf("unlinked unpushed branch: %+v", got)
	}
	if got := checkOneRepo(input); got.Status != "local" || got.Message != "not checked: no matching origin branch for topic" {
		t.Errorf("unpushed branch: %+v", got)
	}

	gitRun(t, dir, "remote", "set-url", "origin", t.TempDir())
	if got := checkOneRepo(input); got.Status != "error" {
		t.Errorf("unreachable remote: %+v", got)
	}

	gitRun(t, dir, "remote", "remove", "origin")
	if got := checkOneRepo(input); got.Status != "local" {
		t.Errorf("no remote: %+v", got)
	}
}
