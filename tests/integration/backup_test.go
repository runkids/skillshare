//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofrs/flock"

	"skillshare/internal/backup"
	"skillshare/internal/testutil"
)

func TestBackup_AfterSync_SkipsSymlinkedSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("agent-browser", map[string]string{"SKILL.md": "# Agent Browser"})
	targetPath := sb.CreateTarget("claude")

	// Create a local skill that should be preserved in backup
	localSkillPath := filepath.Join(targetPath, "my-local")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	// Sync first — creates symlink for agent-browser in target
	syncResult := sb.RunCLI("sync")
	syncResult.AssertSuccess(t)

	// Verify symlink was created
	agentPath := filepath.Join(targetPath, "agent-browser")
	info, err := os.Lstat(agentPath)
	if err != nil {
		t.Fatalf("agent-browser should exist after sync: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("agent-browser should be a symlink after sync")
	}

	// Backup should succeed despite symlinks in target
	backupResult := sb.RunCLI("backup")
	backupResult.AssertSuccess(t)

	// Verify backup contains the local skill only.
	backupDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil || len(entries) == 0 {
		t.Fatal("backup directory should contain a timestamp directory")
	}

	// os.ReadDir returns entries sorted ascending, so the newest backup —
	// the one taken after the symlink existed — is the last entry.
	latest := entries[len(entries)-1]
	backupPath := filepath.Join(backupDir, latest.Name(), "claude")
	if _, err := os.Stat(filepath.Join(backupPath, "my-local", "SKILL.md")); err != nil {
		t.Error("local skill should be in backup")
	}
	// Symlinked skills live in the source and are recreated by sync, so the
	// backup must not duplicate their content (issue #252).
	if _, err := os.Lstat(filepath.Join(backupPath, "agent-browser")); !os.IsNotExist(err) {
		t.Error("symlinked skill should be skipped, not copied into the backup")
	}
}

func TestBackup_SpecificTarget_BackupsOnlyThat(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	// Create files in both targets
	os.MkdirAll(filepath.Join(claudePath, "skill"), 0755)
	os.WriteFile(filepath.Join(claudePath, "skill", "SKILL.md"), []byte("# Claude Skill"), 0644)
	os.MkdirAll(filepath.Join(codexPath, "skill"), 0755)
	os.WriteFile(filepath.Join(codexPath, "skill", "SKILL.md"), []byte("# Codex Skill"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("backup", "--target", "claude")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
}

func TestBackup_EmptyTarget_ShowsNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	// Target is empty

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("backup")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "nothing to back up")
}

func TestBackup_SymlinkTarget_ShowsNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})

	// Create target as symlink to source
	targetPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(filepath.Dir(targetPath), 0755)
	os.Symlink(sb.SourcePath, targetPath)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: symlink
`)

	result := sb.RunCLI("backup")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "nothing to back up")
}

func TestBackup_CleanupBusy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	root := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	lock := flock.New(filepath.Join(root, ".backup.lock"))
	if err := lock.RLock(); err != nil {
		t.Fatal(err)
	}
	defer lock.Unlock() //nolint:errcheck

	for _, args := range [][]string{{"backup", "--cleanup"}, {"backup", "--cleanup", "--dry-run"}} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "cleanup skipped")
	}
}

// The retention limits are in the config; the defaults keep fewer backups.
func TestBackup_CleanupKeepsBackupsWhenTheConfigDoesNotLoad(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: ./skills\nbackup:\n  max_count: 20\ntargets: {}\n")
	backups := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	snapshot := func(hoursAgo int) string {
		return filepath.Join(backups, time.Now().Add(-time.Duration(hoursAgo)*time.Hour).Format("2006-01-02_15-04-05"))
	}
	oldest := snapshot(12)
	sb.WriteFile(filepath.Join(oldest, "claude", "mine", "SKILL.md"), "# Mine")
	for i := 11; i > 0; i-- { // cleanup goes by modification time, so the oldest is written first
		sb.WriteFile(filepath.Join(snapshot(i), "claude", "mine", "SKILL.md"), "# Mine")
	}

	sb.RunCLI("backup", "--cleanup").AssertFailure(t)
	if !sb.FileExists(oldest) {
		t.Error("cleanup removed a backup without reading its retention limits")
	}
}

func TestBackup_CleanupInterruptedSnapshot(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	staging := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", ".snapshot-orphan")
	if err := os.MkdirAll(staging, 0755); err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(staging, "partial.txt")
	if err := os.WriteFile(payload, []byte("partial"), 0644); err != nil {
		t.Fatal(err)
	}

	listed := sb.RunCLI("backup", "--list")
	listed.AssertSuccess(t)
	listed.AssertOutputContains(t, "No backups")

	preview := sb.RunCLI("backup", "--cleanup", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "Would remove 1 backup directory, freeing 7 B")
	if _, err := os.Stat(payload); err != nil {
		t.Fatalf("dry run changed incomplete snapshot: %v", err)
	}

	cleaned := sb.RunCLI("backup", "--cleanup")
	cleaned.AssertSuccess(t)
	cleaned.AssertOutputContains(t, "Removed 1 backup directory, freed 7 B")
	cleaned.AssertOutputContains(t, "0 backups left")
	if _, err := os.Stat(staging); !os.IsNotExist(err) {
		t.Fatalf("incomplete snapshot remains after cleanup: %v", err)
	}
}

func TestBackup_List_Empty_ShowsNone(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("backup", "--list")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No backups")
}

func TestBackup_TargetNotFound_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("backup", "--target", "nonexistent")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestBackup_Cleanup_Works(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("backup", "--cleanup")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No backups to clean up")
}

func TestBackup_DryRun_DoesNotCreateBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	localSkillPath := filepath.Join(targetPath, "local-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("backup", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	backupDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("failed to read backup dir: %v", err)
	}
	if len(entries) != 0 {
		t.Error("dry-run should not create backups")
	}
}

func TestBackup_CleanupDryRun_DoesNotRemoveBackups(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	backupRoot := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	timestampDir := filepath.Join(backupRoot, "2024-01-01_00-00-00")
	backupPath := filepath.Join(timestampDir, "claude", "old-skill")
	os.MkdirAll(backupPath, 0755)
	os.WriteFile(filepath.Join(backupPath, "SKILL.md"), []byte("# Old"), 0644)

	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	os.Chtimes(timestampDir, oldTime, oldTime)

	result := sb.RunCLI("backup", "--cleanup", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	if !sb.FileExists(timestampDir) {
		t.Error("dry-run should not remove backups")
	}
}

// --- Restore integration tests ---

func TestRestore_LatestBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	skillPath := filepath.Join(targetPath, "my-skill")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Original"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	sb.RunCLI("backup").AssertSuccess(t)

	// Modify the skill
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Modified"), 0644)

	// Restore
	result := sb.RunCLI("restore", "claude", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Restored")

	content, err := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("failed to read restored file: %v", err)
	}
	if string(content) != "# Original" {
		t.Errorf("expected '# Original', got '%s'", string(content))
	}
}

func TestRestore_SpecificTimestamp(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	skillPath := filepath.Join(targetPath, "my-skill")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# V1"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	sb.RunCLI("backup").AssertSuccess(t)

	// Get the completed snapshot, excluding lock files and staging directories.
	backupDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
	backups, err := backup.ListInDir(backupDir)
	if err != nil || len(backups) == 0 {
		t.Fatal("expected at least one backup directory")
	}
	firstTimestamp := backups[0].Timestamp

	// Wait to ensure different timestamp
	time.Sleep(1100 * time.Millisecond)

	// Modify and create second backup
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# V2"), 0644)
	sb.RunCLI("backup").AssertSuccess(t)

	// Modify again
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# V3"), 0644)

	// Restore from first backup specifically
	result := sb.RunCLI("restore", "claude", "--from", firstTimestamp, "--force")
	result.AssertSuccess(t)

	content, _ := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if string(content) != "# V1" {
		t.Errorf("expected '# V1' from first backup, got '%s'", string(content))
	}
}

func TestRestore_TargetNotInBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := filepath.Join(sb.Home, ".codex", "skills")
	os.MkdirAll(codexPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	// Create files and backup only claude (codex is empty, skipped)
	skillPath := filepath.Join(claudePath, "my-skill")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# X"), 0644)
	sb.RunCLI("backup").AssertSuccess(t)

	// Try to restore codex (which had no files to backup)
	result := sb.RunCLI("restore", "codex")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "no backup found")
}

func TestRestore_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	skillPath := filepath.Join(targetPath, "my-skill")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Original"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	sb.RunCLI("backup").AssertSuccess(t)

	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Modified"), 0644)

	result := sb.RunCLI("restore", "claude", "--dry-run", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	// Verify file was NOT restored
	content, _ := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if string(content) != "# Modified" {
		t.Error("dry-run should not modify files")
	}
}

func TestRestore_DryRun_NonEmptyWithoutForce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	skill := filepath.Join(targetPath, "my-skill", "SKILL.md")
	sb.WriteFile(skill, "# Original")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	sb.RunCLI("backup").AssertSuccess(t)
	sb.WriteFile(skill, "# Modified")

	result := sb.RunCLI("restore", "claude", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "restore needs --force")
	result.AssertAnyOutputContains(t, "Would restore claude ")
	result.AssertOutputContains(t, "Dry run")

	if got := sb.ReadFile(skill); got != "# Modified" {
		t.Errorf("dry-run should not modify files, got %q", got)
	}
}

func TestRestore_NoForce_NonEmpty_Fails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	skillPath := filepath.Join(targetPath, "my-skill")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Original"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	sb.RunCLI("backup").AssertSuccess(t)

	// Restore without --force on non-empty target
	result := sb.RunCLI("restore", "claude")
	result.AssertFailure(t)
	// The error message includes "not empty" or "use --force"
	combined := result.Stdout + result.Stderr
	if !strings.Contains(combined, "not empty") && !strings.Contains(combined, "--force") {
		t.Errorf("expected error about non-empty target, got: %s", combined)
	}

	// Verify files are intact
	content, _ := os.ReadFile(filepath.Join(skillPath, "SKILL.md"))
	if string(content) != "# Original" {
		t.Error("failed restore should not modify files")
	}
}

func TestBackup_DryRunMatchesMergeBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("notes", map[string]string{"SKILL.md": "# Notes"})
	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)
	sb.RunCLI("sync").AssertSuccess(t)

	check := func(preview, actual string) {
		t.Helper()
		dry := sb.RunCLI("backup", "claude", "--dry-run")
		dry.AssertSuccess(t)
		real := sb.RunCLI("backup", "claude")
		real.AssertSuccess(t)
		real.AssertOutputContains(t, actual)
		dry.AssertOutputContains(t, preview)
	}
	check("nothing to back up", "Nothing to back up")
	sb.WriteFile(filepath.Join(target, "local.txt"), "original")
	check("would back up to", "Backed up 1 target")
}
