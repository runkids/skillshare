package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
)

// sync --all backs up agents after the skills are synced and applies the size
// cap again. The skill copies it made first must survive that too.
func TestSyncAllBackups_SizeCapKeepsWholeRun(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	write := func(path string, size int) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	limit := int64(1)
	cfg := &config.Config{
		Source:       filepath.Join(root, "skills"),
		AgentsSource: filepath.Join(root, "agents"),
		Backup:       config.BackupConfig{MaxSizeMB: &limit},
		Targets:      map[string]config.TargetConfig{},
	}
	if err := os.MkdirAll(cfg.AgentsSource, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		skills, agents := filepath.Join(root, name, "skills"), filepath.Join(root, name, "agents")
		write(filepath.Join(skills, "mine", "big.bin"), 700<<10)
		write(filepath.Join(agents, "mine.md"), 10)
		cfg.Targets[name] = config.TargetConfig{
			Skills: &config.ResourceTargetConfig{Path: skills},
			Agents: &config.ResourceTargetConfig{Path: agents},
		}
	}

	start := time.Now().Add(-time.Hour)
	batch := backup.NewRun(backup.BackupDir(), start, true)
	if failed := backupTargetsBeforeSync(cfg, batch); len(failed) > 0 {
		t.Fatalf("failed = %v", failed)
	}
	if _, err := syncAgentsGlobal(cfg, nil, false, true, false, start, batch); err != nil {
		t.Fatal(err)
	}

	snapshot := filepath.Join(backup.BackupDir(), start.Format("2006-01-02_15-04-05"))
	for _, path := range []string{"one/mine/big.bin", "two/mine/big.bin", "one-agents/mine.md", "two-agents/mine.md"} {
		if _, err := os.Stat(filepath.Join(snapshot, path)); err != nil {
			t.Errorf("backup %s: %v", path, err)
		}
	}
}

func TestBackupTargetsBeforeSync_SameSecondKeepsAllTargets(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	limit := 1
	cfg := &config.Config{
		Backup:  config.BackupConfig{MaxCount: &limit},
		Targets: map[string]config.TargetConfig{},
	}
	start := time.Now()
	for _, name := range []string{"claude", "cursor"} {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		cfg.Targets[name] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: dir}}
		file := filepath.Join(dir, "SKILL.md")
		if err := os.WriteFile(file, []byte("old"), 0644); err != nil {
			t.Fatal(err)
		}
		if name == "cursor" {
			if _, err := backup.CreateInDirAt(backup.BackupDir(), backup.SkillsEntry(name), dir, "", start); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(file, []byte("local"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	batch := backup.NewRun(backup.BackupDir(), start, true)
	if failed := backupTargetsBeforeSync(cfg, batch); len(failed) > 0 {
		t.Fatal(failed)
	}
	backups, err := backup.List()
	if err != nil || len(backups) != 1 {
		t.Fatalf("snapshots = %v, %v", backups, err)
	}
	for name := range cfg.Targets {
		got, err := os.ReadFile(filepath.Join(backups[0].Path, name, "SKILL.md"))
		if err != nil || string(got) != "local" {
			t.Errorf("%s local files lost: %q, %v", name, got, err)
		}
	}
}
