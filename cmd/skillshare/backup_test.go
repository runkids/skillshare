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

	writeTestFile(t, root, ".claude/agents/review.md", "# Review")
	dir := backup.ProjectBackupDir(root)
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		seed := backup.SnapshotDir(dir, start)
		if err := os.MkdirAll(seed, 0755); err != nil {
			t.Fatal(err)
		}
		if err := createAgentBackup(modeProject, root, "", true); err != nil {
			t.Fatal(err)
		}
		// An agents-only preview prints no snapshot path, so it should never wait.
		if waited := time.Since(start); waited != 0 {
			t.Fatalf("dry run waited %v", waited)
		}

		if err := createAgentBackup(modeProject, root, "", false); err != nil {
			t.Fatal(err)
		}
		agent := filepath.Join("claude-agents", "review.md")
		if _, err := os.Stat(filepath.Join(seed, agent)); !os.IsNotExist(err) {
			t.Fatalf("expected no agent in seeded snapshot, stat error: %v", err)
		}
		next := backup.SnapshotDir(dir, start.Add(time.Second))
		if got, err := os.ReadFile(filepath.Join(next, agent)); err != nil || string(got) != "# Review" {
			t.Fatalf("backed-up agent = %q, want # Review (err: %v)", got, err)
		}
	})
}
