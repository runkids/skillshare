package install

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLocalCommitLookupDoesNotChangeDiscoveryVersion(t *testing.T) {
	repo := initTestRepo(t)
	writeCommit(t, repo, "skills/demo", "# demo\n")
	d := &DiscoveryResult{RepoPath: repo, Source: &Source{Type: SourceTypeLocalPath, Path: repo}}
	first := d.commitHash()
	if first == "" || d.commitHash() != first || d.CommitHash != "" {
		t.Fatalf("fallback = %q, discovery version = %q", first, d.CommitHash)
	}
}

func TestDiscoveryTreeIndex_MatchesLegacyGitLookups(t *testing.T) {
	repo := initTestRepo(t)
	writeCommit(t, repo, "store/foo", "# foo\n")
	writeCommit(t, repo, "store/nested", "# nested\n")
	writeCommit(t, repo, "store/with-link", "# linked\n")
	writeCommit(t, repo, "shared", "# shared\n")
	writeCommit(t, repo, "foo", "# top\n")

	if err := os.MkdirAll(filepath.Join(repo, "agents"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "agents", "helper.md"), []byte("# helper\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".agents", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	symlinks := map[string]string{
		".agents/skills/foo":        filepath.Join("..", "..", "store", "foo"),
		".agents/skills/with-link":  filepath.Join("..", "..", "store", "with-link"),
		"store/with-link/shared.md": filepath.Join("..", "..", "shared", "SKILL.md"),
		"pack":                      "store",
		"alias":                     "store/nested",
		"publish":                   "alias/../foo",
		"agents/linked-agent.md":    filepath.Join("..", "agents", "helper.md"),
	}
	for link, target := range symlinks {
		if err := os.Symlink(target, filepath.Join(repo, link)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "add skills, agents, and symlinks")

	discovery := &DiscoveryResult{
		RepoPath: repo,
		Source:   &Source{Type: SourceTypeLocalPath, Path: repo},
	}

	subdirs := []string{
		"",
		"/",
		"store/foo",
		"/store/foo",
		"store/nested",
		"store/with-link",
		".agents/skills/foo",
		".agents/skills/with-link",
		"pack/foo",
		"publish",
		"missing/dir",
		"agents/helper.md",
	}
	for _, subdir := range subdirs {
		want := getSubdirTreeHash(repo, subdir)
		got := discovery.subdirTreeHash(subdir)
		if got != want {
			t.Errorf("subdirTreeHash(%q) = %q, want %q", subdir, got, want)
		}
	}
	if got := discovery.subdirTreeHash("store/foo"); got == "" {
		t.Fatal("expected non-empty tree hash for store/foo")
	}
	if got := discovery.subdirTreeHash("store/with-link"); got != "" {
		t.Fatalf("expected empty tree hash for subdir holding symlink, got %q", got)
	}

	files := []string{
		"",
		"agents/helper.md",
		"/agents/helper.md",
		"agents/linked-agent.md",
		"store/foo",
		"missing.md",
	}
	for _, f := range files {
		want := getFileBlobHash(repo, f)
		got := discovery.fileBlobHash(f)
		if got != want {
			t.Errorf("fileBlobHash(%q) = %q, want %q", f, got, want)
		}
	}
	if got := discovery.fileBlobHash("agents/helper.md"); got == "" {
		t.Fatal("expected non-empty blob hash for agents/helper.md")
	}
}

func TestDiscoveryTreeIndex_NonGitDirAndSubdirOfGitRepo(t *testing.T) {
	t.Run("non-git local directory caches miss", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "a"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a", "SKILL.md"), []byte("# a\n"), 0644); err != nil {
			t.Fatal(err)
		}
		d := &DiscoveryResult{
			RepoPath: dir,
			Source:   &Source{Type: SourceTypeLocalPath, Path: dir},
		}
		if got := d.subdirTreeHash("a"); got != "" {
			t.Fatalf("subdirTreeHash on non-git dir = %q, want empty", got)
		}
		if !d.treeIndexDone || d.treeIndex != nil {
			t.Fatalf("expected cached nil treeIndex, done=%v idx=%v", d.treeIndexDone, d.treeIndex)
		}
		if got := d.commitHash(); got != "" {
			t.Fatalf("commitHash on non-git dir = %q, want empty", got)
		}
		if !d.commitDone {
			t.Fatal("expected commitDone to be cached after miss")
		}
	})

	t.Run("upstreamPaths reuses tree index and honors skillignore", func(t *testing.T) {
		repo := initTestRepo(t)
		writeCommit(t, repo, "skills/a", "# a\n")
		writeCommit(t, repo, "skills/b", "# b\n")
		if err := os.WriteFile(filepath.Join(repo, ".skillignore"), []byte("skills/b\n"), 0644); err != nil {
			t.Fatal(err)
		}
		gitAdd(t, repo, ".")
		gitCommit(t, repo, "ignore b")

		source, err := ParseSource("file://" + repo)
		if err != nil {
			t.Fatal(err)
		}
		d, err := DiscoverFromGit(source)
		if err != nil {
			t.Fatal(err)
		}
		defer CleanupDiscovery(d)

		// Trigger treeIndex first, then upstreamPaths reuses it.
		if got := d.subdirTreeHash("skills/a"); got == "" {
			t.Fatal("expected tree hash for skills/a")
		}
		paths, ok := d.upstreamPaths()
		if !ok {
			t.Fatal("expected upstreamPaths ok")
		}
		if !slices.Equal(paths, []string{"skills/a"}) {
			t.Fatalf("upstreamPaths = %v, want [skills/a]", paths)
		}
	})
}
