//go:build unix

package sync

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWriteManifest_RespectsUmask(t *testing.T) {
	dir := t.TempDir()
	defer syscall.Umask(syscall.Umask(0077))
	if err := WriteManifest(dir, &Manifest{}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Fatalf("manifest mode = %04o, want 0600", got)
	}
}
