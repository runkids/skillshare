//go:build !windows

package sync

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestCompareContentRejectsPipe(t *testing.T) {
	dir := t.TempDir()
	source, target := filepath.Join(dir, "pipe"), filepath.Join(dir, "copy")
	if err := syscall.Mkfifo(source, 0600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	if err := os.WriteFile(target, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	if equal, err := CompareContent(source, target); err == nil || equal {
		t.Fatal("expected a comparison error for a named pipe")
	}
}
