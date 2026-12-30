//go:build !windows

package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestMetadataBatch_InterruptFinishesCurrentSkillAndSavesCompletedRecords(t *testing.T) {
	t.Run("first copy", func(t *testing.T) { interruptBatchCopy(t, 0) })
	t.Run("after a flush", func(t *testing.T) { interruptBatchCopy(t, maxPendingRecords+1) })
}

func interruptBatchCopy(t *testing.T, interruptIdx int) {
	total := maxPendingRecords + 3
	srcRoot := t.TempDir()
	skills := make([]SkillInfo, total)
	for i := range total {
		name := fmt.Sprintf("skill-%03d", i)
		dir := filepath.Join(srcRoot, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name+"\n"), 0644); err != nil {
			t.Fatal(err)
		}
		skills[i] = SkillInfo{Name: name, Path: name}
	}

	// Block the selected copy until SIGINT arrives.
	pipe := filepath.Join(srcRoot, skills[interruptIdx].Path, "asset")
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}

	discovery := &DiscoveryResult{
		RepoPath: srcRoot,
		Skills:   skills,
		Source:   &Source{Type: SourceTypeLocalPath, Path: srcRoot},
	}
	sourceDir := t.TempDir()
	done := make(chan error, 1)
	installed := 0
	go func() {
		batch := NewMetadataBatch(sourceDir, MetadataBatchOptions{CatchSignals: true})
		opts := batch.InstallOptions(InstallOptions{SourceDir: sourceDir, SkipAudit: true})
		for _, skill := range skills {
			if batch.Halted() {
				break
			}
			if _, err := InstallFromDiscovery(discovery, skill, filepath.Join(sourceDir, skill.Name), opts); err != nil {
				_ = batch.Close()
				done <- err
				return
			}
			installed++
			_ = batch.FlushIfFull()
		}
		done <- batch.Close()
	}()

	signalDuringCopy(t, pipe, syscall.SIGINT, done)
	err := <-done
	if err == nil || !strings.Contains(err.Error(), "install interrupted") {
		t.Fatalf("expected interrupt error, got: %v", err)
	}
	wantCompleted := interruptIdx + 1
	if installed != wantCompleted {
		t.Fatalf("installed = %d, want %d", installed, wantCompleted)
	}
	store := LoadMetadataOrNew(sourceDir)
	if len(store.Entries) != wantCompleted {
		t.Fatalf("saved metadata entries = %d, want %d", len(store.Entries), wantCompleted)
	}
	// The remaining skill after the interrupted one was never copied.
	if _, err := os.Stat(filepath.Join(sourceDir, skills[total-1].Name)); !os.IsNotExist(err) {
		t.Fatalf("expected trailing skill not to be installed, stat err=%v", err)
	}
}
