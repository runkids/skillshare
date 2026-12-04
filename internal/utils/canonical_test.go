package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalPathResolvesSymlinkedAncestorWithMissingTail(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	got := CanonicalPath(filepath.Join(alias, "missing", "child"))
	want := filepath.Join(real, "missing", "child")
	if !PathsEqual(got, want) {
		t.Fatalf("CanonicalPath() = %q, want %q", got, want)
	}
}
