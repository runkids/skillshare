//go:build !windows

package sync

import (
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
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

func TestPullSkills_FifoSkillIgnore(t *testing.T) {
	source, local := t.TempDir(), t.TempDir()
	dest := filepath.Join(source, "team")
	writeFile(t, filepath.Join(dest, "alpha", "SKILL.md"), "edited")
	writeFile(t, filepath.Join(local, "SKILL.md"), "new")
	if err := syscall.Mkfifo(filepath.Join(dest, ".skillignore"), 0644); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}

	var result *PullResult
	var err error
	done := make(chan struct{})
	go func() {
		result, err = PullSkills([]LocalSkillInfo{{Name: "team", Path: local}}, source, PullOptions{})
		close(done)
	}()
	select {
	case <-done:
		if err != nil || len(result.Failed) > 0 {
			t.Fatalf("pull: %+v, %v", result, err)
		}
		if !slices.Contains(result.Skipped, "team") || result.Warnings["team"] != ErrHoldsSkills.Error() {
			t.Errorf("expected group warning: %+v", result)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("PullSkills blocked on a FIFO named .skillignore")
	}
}
