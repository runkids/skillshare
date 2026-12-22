package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"skillshare/internal/backup"
)

func TestBackupHelp_DisclosesStagingCleanup(t *testing.T) {
	output := captureStdout(t, printBackupHelp)
	if !strings.Contains(output, "abandoned incomplete directories") {
		t.Fatalf("help does not disclose staging cleanup: %q", output)
	}
}

func TestBackupCleanup_StagingOnly(t *testing.T) {
	root := t.TempDir()
	staging := filepath.Join(root, ".snapshot-orphan")
	if err := os.MkdirAll(staging, 0755); err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(staging, "partial.txt")
	if err := os.WriteFile(payload, []byte("partial"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := backupCleanupDryRun(root, backup.CleanupConfig{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(payload); err != nil {
		t.Fatalf("dry run modified staging: %v", err)
	}
	if err := backupCleanup(root, backup.CleanupConfig{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(staging); !os.IsNotExist(err) {
		t.Fatalf("CLI cleanup skipped staging-only directory: %v", err)
	}
}

func TestCreateAgentBackup_WaitsOnlyForRealRun(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".skillshare"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), []byte("targets:\n  - claude\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Time is frozen in the bubble, so it moves only if the backup sleeps.
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		if err := os.MkdirAll(backup.SnapshotDir(backup.ProjectBackupDir(root), start), 0755); err != nil {
			t.Fatal(err)
		}
		for _, run := range []struct {
			dryRun bool
			waited time.Duration
		}{{true, 0}, {false, time.Second}} {
			if err := createAgentBackup(modeProject, root, "", run.dryRun); err != nil {
				t.Fatal(err)
			}
			if got := time.Since(start); got != run.waited {
				t.Errorf("dryRun=%v: waited %v, want %v", run.dryRun, got, run.waited)
			}
		}
	})
}
