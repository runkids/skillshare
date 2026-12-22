//go:build !windows

package sync

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/config"
)

// A FIFO named SKILL.md would block collect when it is read.
func TestHasSkillFile_RejectsFifoSkillMd(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "SKILL.md"), 0644); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	if HasSkillFile(dir) {
		t.Error("a FIFO named SKILL.md is not a skill file")
	}
}

// Removing a copy-mode extra compares each copy with its source; opening a
// FIFO there would wait forever. A linked source file is still compared.
func TestManagedExtraTargetFiles_SourceFifo(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(src, "pipe.md"), 0644); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	real := filepath.Join(t.TempDir(), "real.md")
	writeFile(t, real, "shared")
	if err := os.Symlink(real, filepath.Join(src, "linked.md")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dst, "pipe.md"), "mine")
	writeFile(t, filepath.Join(dst, "linked.md"), "shared")

	var got map[string]bool
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		got, err = ManagedExtraTargetFiles(config.ExtraTargetConfig{}, src, dst, "")
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("comparison is still waiting on the FIFO")
	}
	if err != nil {
		t.Fatal(err)
	}
	if got["pipe.md"] || !got["linked.md"] {
		t.Errorf("managed = %v, want only linked.md", got)
	}
}
