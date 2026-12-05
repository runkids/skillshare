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
	gotParent, err := os.Stat(filepath.Dir(filepath.Dir(got)))
	if err != nil {
		t.Fatal(err)
	}
	wantParent, err := os.Stat(real)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(gotParent, wantParent) {
		t.Fatalf("CanonicalPath() = %q, which does not resolve below %q", got, real)
	}
}
