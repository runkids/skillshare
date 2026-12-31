package sync

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
)

// A forced sync replaces local files, so the size cap must not remove the
// copies this run just made of them.
func TestBackupTargets_SizeCapKeepsWholeRun(t *testing.T) {
	root := t.TempDir()
	targets := map[string]config.TargetConfig{}
	for _, name := range []string{"one", "two"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Join(path, "mine"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "mine", "big.bin"), make([]byte, 700<<10), 0o644); err != nil {
			t.Fatal(err)
		}
		targets[name] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: path}}
	}
	dir := filepath.Join(root, "backups")
	at := time.Now().Add(-time.Hour)

	warnings, _ := backupTargetsAt(at, targets, true, false, BackupTargetsOptions{Dir: dir, Retention: backup.CleanupConfig{MaxSizeMB: 1}})
	if len(warnings) > 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	for name := range targets {
		if _, err := os.Stat(filepath.Join(dir, at.Format("2006-01-02_15-04-05"), name, "mine", "big.bin")); err != nil {
			t.Errorf("backup of %s: %v", name, err)
		}
	}
}
