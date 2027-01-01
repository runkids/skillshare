package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
)

func TestBackupHelp_DisclosesStagingCleanup(t *testing.T) {
	output := captureStdout(t, printBackupHelp)
	if !strings.Contains(output, "abandoned incomplete directories") {
		t.Fatalf("help does not disclose staging cleanup: %q", output)
	}
}

func TestBackupCleanup_StagingOnly(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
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
	if err := backupCleanup(modeGlobal, root, root, backup.CleanupConfig{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(staging); !os.IsNotExist(err) {
		t.Fatalf("CLI cleanup skipped staging-only directory: %v", err)
	}
}

func TestBackupCleanup_LogsOperation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	backupDir := filepath.Join(root, "backups")

	for _, ts := range []string{"2024-01-01_00-00-00", "2024-01-02_00-00-00"} {
		target := filepath.Join(backupDir, ts, "claude")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := backupCleanup(modeGlobal, root, backupDir, backup.CleanupConfig{MaxCount: 1}); err != nil {
		t.Fatalf("backupCleanup() error = %v", err)
	}

	entries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read() error = %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d log entries, want 1: %+v", len(entries), entries)
	}
	e := entries[0]
	if e.Command != "backup" || e.Status != "ok" {
		t.Errorf("entry cmd/status = %q/%q, want backup/ok", e.Command, e.Status)
	}
	if got := e.Args["action"]; got != "cleanup" {
		t.Errorf("args.action = %v, want cleanup", got)
	}
	if got := e.Args["removed"]; got != float64(1) {
		t.Errorf("args.removed = %v, want 1", got)
	}
	if freed, ok := e.Args["freed"].(float64); !ok || freed <= 0 {
		t.Errorf("args.freed = %v, want positive bytes", e.Args["freed"])
	}
}
