package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLockFrozen(t *testing.T) {
	sha := strings.Repeat("a", 40)
	lock := &Lock{Skills: map[string]LockEntry{
		"ok":       {Source: "src/ok", Commit: sha},
		"moved":    {Source: "src/old", Commit: sha},
		"nocommit": {Source: "src/nc"},
		"short":    {Source: "src/short", Commit: "abc123"},
		"login":    {Source: "https://user:s3cret@example.com/o/r.git", Commit: sha},
	}}
	tests := []struct {
		name, source string
		want         FrozenStatus
	}{
		{"ok", "src/ok", FrozenMatch},
		{"absent", "src/absent", FrozenNotLocked},
		{"moved", "src/new", FrozenSourceDiffers},
		{"nocommit", "src/nc", FrozenNoCommit},
		{"short", "src/short", FrozenNoCommit},
		{"login", "https://example.com/o/r.git", FrozenMatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := lock.Frozen(tt.name, tt.source); got != tt.want {
				t.Fatalf("status = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVerifyFrozen_Tree(t *testing.T) {
	sha := strings.Repeat("b", 40)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hashes, err := ComputeFileHashes(dir)
	if err != nil {
		t.Fatal(err)
	}
	meta := &MetadataEntry{Commit: sha, TreeHash: "tree1", RepoURL: "https://example.com/r.git", FileHashes: hashes}
	pin := LockEntry{Source: "s", Commit: sha, TreeHash: "tree1"}

	if got := VerifyFrozen(pin, dir, meta); got != FrozenMatch {
		t.Fatalf("untouched = %q, want match", got)
	}
	pin.TreeHash = "tree2"
	if got := VerifyFrozen(pin, dir, meta); got != FrozenTreeDiffers {
		t.Fatalf("other tree = %q, want tree_differs", got)
	}
	pin.TreeHash = "tree1"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := VerifyFrozen(pin, dir, meta); got != FrozenTreeDiffers {
		t.Fatalf("edited file = %q, want tree_differs", got)
	}
	pin.Commit = strings.Repeat("c", 40)
	if got := VerifyFrozen(pin, dir, meta); got != FrozenCommitDiffers {
		t.Fatalf("other commit = %q, want commit_differs", got)
	}
}

// Without a tree hash in the pin (a whole-repo skill), edited files still differ.
func TestVerifyFrozen_EditedFilesWithoutPinnedTree(t *testing.T) {
	sha := strings.Repeat("d", 40)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hashes, err := ComputeFileHashes(dir)
	if err != nil {
		t.Fatal(err)
	}
	meta := &MetadataEntry{Commit: sha, RepoURL: "https://example.com/r.git", FileHashes: hashes}
	pin := LockEntry{Source: "s", Commit: sha}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := VerifyFrozen(pin, dir, meta); got != FrozenTreeDiffers {
		t.Fatalf("edited skill = %q, want tree_differs", got)
	}
}
