package backup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/config"
)

func TestCopyDir_RegularFiles(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeTestFile(t, filepath.Join(src, "file1.txt"), "hello")
	os.MkdirAll(filepath.Join(src, "subdir"), 0755)
	writeTestFile(t, filepath.Join(src, "subdir", "file2.txt"), "world")

	if err := copyDir(src, dst, nil); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	assertFileContent(t, filepath.Join(dst, "file1.txt"), "hello")
	assertFileContent(t, filepath.Join(dst, "subdir", "file2.txt"), "world")
}

func TestCopyDir_SkipsSourceLinks(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeTestFile(t, filepath.Join(src, "real.txt"), "keep me")

	symlinkTarget := t.TempDir()
	writeTestFile(t, filepath.Join(symlinkTarget, "secret.txt"), "do not copy")

	// Symlink to a file
	if err := os.Symlink(
		filepath.Join(symlinkTarget, "secret.txt"),
		filepath.Join(src, "linked-file.txt"),
	); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	// Symlink to a directory (simulates Windows junction)
	if err := os.Symlink(symlinkTarget, filepath.Join(src, "linked-dir")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if err := copyDir(src, dst, func(link string) bool { return linksInto(link, symlinkTarget) }); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	assertFileContent(t, filepath.Join(dst, "real.txt"), "keep me")

	if _, err := os.Lstat(filepath.Join(dst, "linked-file.txt")); !os.IsNotExist(err) {
		t.Error("symlinked file should not be copied to backup")
	}
	if _, err := os.Lstat(filepath.Join(dst, "linked-dir")); !os.IsNotExist(err) {
		t.Error("symlinked directory should not be copied to backup")
	}
}

func TestCopyDir_MixedContent(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	// Real local skills (should be backed up)
	os.MkdirAll(filepath.Join(src, "my-local-skill"), 0755)
	writeTestFile(t, filepath.Join(src, "my-local-skill", "SKILL.md"), "# Local Skill")
	os.MkdirAll(filepath.Join(src, "another-local"), 0755)
	writeTestFile(t, filepath.Join(src, "another-local", "SKILL.md"), "# Another")

	// Symlinked skill (simulates merge-mode junction)
	sourceDir := t.TempDir()
	os.MkdirAll(filepath.Join(sourceDir, "agent-browser"), 0755)
	writeTestFile(t, filepath.Join(sourceDir, "agent-browser", "SKILL.md"), "# Agent")

	if err := os.Symlink(
		filepath.Join(sourceDir, "agent-browser"),
		filepath.Join(src, "agent-browser"),
	); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if err := copyDir(src, dst, func(link string) bool { return linksInto(link, sourceDir) }); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	assertFileContent(t, filepath.Join(dst, "my-local-skill", "SKILL.md"), "# Local Skill")
	assertFileContent(t, filepath.Join(dst, "another-local", "SKILL.md"), "# Another")

	if _, err := os.Lstat(filepath.Join(dst, "agent-browser")); !os.IsNotExist(err) {
		t.Error("symlinked skill 'agent-browser' should not be copied to backup")
	}
}

func TestCopyDir_BrokenSymlink(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	writeTestFile(t, filepath.Join(src, "real.txt"), "safe")

	if err := os.Symlink("/nonexistent/path", filepath.Join(src, "broken-link")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if err := copyDir(src, dst, nil); err != nil {
		t.Fatalf("copyDir should not fail on broken symlink: %v", err)
	}

	assertFileContent(t, filepath.Join(dst, "real.txt"), "safe")

	if link, err := os.Readlink(filepath.Join(dst, "broken-link")); err != nil || link != filepath.FromSlash("/nonexistent/path") {
		t.Errorf("broken link = %q, %v; want it kept as a link", link, err)
	}
}

func TestCopyDir_EmptyDir(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	if err := copyDir(src, dst, nil); err != nil {
		t.Fatalf("copyDir on empty dir failed: %v", err)
	}

	entries, _ := os.ReadDir(dst)
	if len(entries) != 0 {
		t.Errorf("expected empty dst, got %d entries", len(entries))
	}
}

func TestCopyDir_MergeMode_BacksUpOnlyLocalSkills(t *testing.T) {
	// Simulate merge-mode target: directory with per-skill symlinks.
	// Symlinks point into the source, which is already the single source of
	// truth — copying their content would duplicate large source artifacts
	// into every snapshot (issue #252). Only local content is backed up.
	source := t.TempDir() // acts as "source" skill repo
	target := t.TempDir() // acts as merge-mode target
	dst := t.TempDir()    // backup destination

	os.MkdirAll(filepath.Join(source, "skill-a"), 0755)
	writeTestFile(t, filepath.Join(source, "skill-a", "SKILL.md"), "# Skill A")
	// A heavy artifact living under the source skill: must never be copied.
	os.MkdirAll(filepath.Join(source, "skill-a", ".venv"), 0755)
	writeTestFile(t, filepath.Join(source, "skill-a", ".venv", "big.bin"), "payload")

	// Create symlink in target (merge mode)
	if err := os.Symlink(
		filepath.Join(source, "skill-a"),
		filepath.Join(target, "skill-a"),
	); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	// Also add a local (non-symlink) skill
	os.MkdirAll(filepath.Join(target, "local-skill"), 0755)
	writeTestFile(t, filepath.Join(target, "local-skill", "SKILL.md"), "# Local")

	if err := copyDir(target, dst, func(link string) bool { return linksInto(link, source) }); err != nil {
		t.Fatalf("copyDir failed: %v", err)
	}

	// Local skill is the only thing at risk from sync — it must be backed up.
	assertFileContent(t, filepath.Join(dst, "local-skill", "SKILL.md"), "# Local")

	// Symlinked skill must not be resolved into the backup.
	if _, err := os.Lstat(filepath.Join(dst, "skill-a")); !os.IsNotExist(err) {
		t.Error("symlinked skill should be skipped, not copied into the backup")
	}
}

func TestCreateInDir_ManifestNeedsLocalContent(t *testing.T) {
	backupDir, target := t.TempDir(), t.TempDir()
	const manifest = ".skillshare-manifest.json"
	writeTestFile(t, filepath.Join(target, manifest), "{}")

	if path, err := CreateInDir(backupDir, "claude", target, ""); err != nil || path != "" {
		t.Fatalf("manifest alone produced backup %q, error %v", path, err)
	}

	writeTestFile(t, filepath.Join(target, ".DS_Store"), "metadata")
	if path, err := CreateInDir(backupDir, "claude", target, ""); err != nil || path != "" {
		t.Fatalf("manifest with Finder metadata produced backup %q, error %v", path, err)
	}

	t.Run("folder without local files", func(t *testing.T) {
		dir := filepath.Join(target, "empty")
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, ".DS_Store"), "metadata")
		if path, err := CreateInDir(t.TempDir(), "claude", target, ""); err != nil || path != "" {
			t.Fatalf("metadata-only folder produced backup %q, error %v", path, err)
		}
	})

	writeTestFile(t, filepath.Join(target, "notes.txt"), "original")
	t.Run("manifest alone after copy", func(t *testing.T) {
		path, err := createInDir(t.TempDir(), "claude", target, time.Now(), Skills, func(_, dst string) error {
			writeTestFile(t, filepath.Join(dst, manifest), "{}")
			return nil
		})
		if err != nil || path != "" {
			t.Fatalf("staged manifest produced backup %q, error %v", path, err)
		}
	})

	path, err := CreateInDir(backupDir, "claude", target, "")
	if err != nil || path == "" {
		t.Fatalf("expected backup with local content, got %q, error %v", path, err)
	}
	assertFileContent(t, filepath.Join(path, ".DS_Store"), "metadata")
	assertFileContent(t, filepath.Join(path, manifest), "{}")
	assertFileContent(t, filepath.Join(path, "notes.txt"), "original")
}

func TestCreateInDir_CopyFailureRemovesIncompleteSnapshot(t *testing.T) {
	backupDir := t.TempDir()
	targetDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(targetDir, "local-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(targetDir, "local-skill", "SKILL.md"), "# Local")
	copyErr := errors.New("copy failed")
	listedDuringCopy := false

	backupPath, err := createInDir(backupDir, "claude", targetDir, time.Now(), Skills, func(_, dst string) error {
		if err := os.MkdirAll(filepath.Join(dst, "local-skill"), 0755); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dst, "local-skill", "partial.txt"), "partial")
		backups, err := ListInDir(backupDir)
		if err != nil {
			t.Fatal(err)
		}
		listedDuringCopy = len(backups) != 0
		return copyErr
	})
	if !errors.Is(err, copyErr) {
		t.Fatalf("createInDir error = %v, want %v", err, copyErr)
	}
	if backupPath != "" {
		t.Errorf("backupPath = %q, want empty", backupPath)
	}
	if listedDuringCopy {
		t.Error("staging snapshot was listed as a completed backup")
	}

	backups, err := ListInDir(backupDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Fatalf("incomplete snapshot was retained: %+v", backups)
	}
}

func TestCleanupInDir_OverSizeCap_KeepsNewestBackup(t *testing.T) {
	backupDir := t.TempDir()
	payload := make([]byte, 2<<20) // 2 MB — each snapshot alone exceeds the 1 MB cap

	// Three snapshots, oldest first, with explicit mtimes so ordering is stable.
	base := time.Now().Add(-3 * time.Hour)
	for i, name := range []string{"2026-01-01_00-00-00", "2026-01-02_00-00-00", "2026-01-03_00-00-00"} {
		dir := filepath.Join(backupDir, name, "claude")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "big.bin"), payload, 0644); err != nil {
			t.Fatal(err)
		}
		stamp := base.Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(filepath.Join(backupDir, name), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}

	count, freed, err := PreviewCleanupInDir(backupDir, CleanupConfig{MaxSizeMB: 1})
	if err != nil || count != 2 || freed != 4<<20 {
		t.Fatalf("preview = (%d, %d, %v), want (2, 4194304, nil)", count, freed, err)
	}
	removed, err := CleanupInDir(backupDir, CleanupConfig{MaxSizeMB: 1})
	if err != nil {
		t.Fatalf("CleanupInDir failed: %v", err)
	}
	if removed != 2 {
		t.Errorf("expected 2 backups removed, got %d", removed)
	}

	// The newest snapshot must survive even though it alone busts the cap —
	// otherwise an over-cap backup dir leaves the user with no restore point.
	if _, err := os.Stat(filepath.Join(backupDir, "2026-01-03_00-00-00", "claude", "big.bin")); err != nil {
		t.Errorf("newest backup must be kept: %v", err)
	}
}

func TestCleanupInDir_SizeCapCountsOnlyRetainedBackups(t *testing.T) {
	backupDir := t.TempDir()
	base := time.Now().Add(-3 * time.Hour)
	snapshots := []struct {
		name string
		size int
	}{
		{"2026-01-01_00-00-00", 400 << 10},
		{"2026-01-02_00-00-00", 700 << 10},
		{"2026-01-03_00-00-00", 400 << 10},
	}

	for i, snapshot := range snapshots {
		dir := filepath.Join(backupDir, snapshot.name, "claude")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "payload.bin"), make([]byte, snapshot.size), 0644); err != nil {
			t.Fatal(err)
		}
		stamp := base.Add(time.Duration(i) * time.Hour)
		if err := os.Chtimes(filepath.Join(backupDir, snapshot.name), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}

	count, freed, err := PreviewCleanupInDir(backupDir, CleanupConfig{MaxSizeMB: 1})
	if err != nil || count != 1 || freed != 700<<10 {
		t.Fatalf("preview = (%d, %d, %v), want (1, 716800, nil)", count, freed, err)
	}
	removed, err := CleanupInDir(backupDir, CleanupConfig{MaxSizeMB: 1})
	if err != nil {
		t.Fatalf("CleanupInDir failed: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}

	for _, name := range []string{"2026-01-01_00-00-00", "2026-01-03_00-00-00"} {
		if _, err := os.Stat(filepath.Join(backupDir, name, "claude", "payload.bin")); err != nil {
			t.Errorf("retained backup %s is missing: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(backupDir, "2026-01-02_00-00-00")); !os.IsNotExist(err) {
		t.Errorf("over-cap backup should be removed, stat error = %v", err)
	}
}

func TestCleanupInDir_IgnoresActiveStagingDirectory(t *testing.T) {
	backupDir, targetDir := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(targetDir, "SKILL.md"), "local")
	_, err := createInDir(backupDir, "claude", targetDir, time.Now(), Skills, func(_, stagingPath string) error {
		removed, err := CleanupInDir(backupDir, DefaultCleanupConfig())
		if err != nil || removed != 0 {
			t.Fatalf("cleanup during copy = (%d, %v), want (0, nil)", removed, err)
		}
		if _, err := os.Stat(stagingPath); err != nil {
			t.Errorf("active staging directory was removed: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBackupDir_RespectsXDGDataHome(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/custom/data")

	got := BackupDir()
	want := filepath.Join("/custom/data", "skillshare", "backups")
	if got != want {
		t.Errorf("BackupDir() = %q, want %q", got, want)
	}
}

func TestValidateRestore_SymlinkTarget_IsAllowed(t *testing.T) {
	tmp := t.TempDir()
	backupPath := filepath.Join(tmp, "backup")
	os.MkdirAll(filepath.Join(backupPath, "claude"), 0755)
	os.WriteFile(filepath.Join(backupPath, "claude", "SKILL.md"), []byte("# X"), 0644)

	// Create a symlink as destination pointing to a non-empty directory.
	// With os.Stat (buggy): resolves symlink, sees non-empty dir, requires --force.
	// With os.Lstat (fixed): detects symlink, returns nil immediately.
	destPath := filepath.Join(tmp, "target")
	realDir := filepath.Join(tmp, "real")
	os.MkdirAll(realDir, 0755)
	os.WriteFile(filepath.Join(realDir, "existing.txt"), []byte("data"), 0644)
	os.Symlink(realDir, destPath)

	err := ValidateRestore(backupPath, "claude", destPath, RestoreOptions{})
	if err != nil {
		t.Errorf("symlink target should be allowed without force, got: %v", err)
	}
}

func TestListTargetsWithBackups_Empty(t *testing.T) {
	dir := t.TempDir()

	summaries, err := ListTargetsWithBackups(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summaries) != 0 {
		t.Errorf("expected 0 summaries, got %d", len(summaries))
	}
}

func TestListTargetsWithBackups_NonExistentDir(t *testing.T) {
	summaries, err := ListTargetsWithBackups("/nonexistent/path/backups")
	if err != nil {
		t.Fatalf("unexpected error for non-existent dir: %v", err)
	}
	if summaries != nil {
		t.Errorf("expected nil, got %v", summaries)
	}
}

func TestListTargetsWithBackups_MultiBacks(t *testing.T) {
	dir := t.TempDir()

	// Create 3 timestamp directories with various targets
	// Timestamp format matches backup.Create: 2006-01-02_15-04-05
	timestamps := []string{
		"2025-01-10_08-00-00",
		"2025-02-15_12-30-00",
		"2025-03-20_18-45-00",
	}

	// ts0: claude, cursor
	os.MkdirAll(filepath.Join(dir, timestamps[0], "claude"), 0755)
	os.MkdirAll(filepath.Join(dir, timestamps[0], "cursor"), 0755)

	// ts1: claude, windsurf
	os.MkdirAll(filepath.Join(dir, timestamps[1], "claude"), 0755)
	os.MkdirAll(filepath.Join(dir, timestamps[1], "windsurf"), 0755)

	// ts2: claude
	os.MkdirAll(filepath.Join(dir, timestamps[2], "claude"), 0755)

	summaries, err := ListTargetsWithBackups(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(summaries) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(summaries))
	}

	// Should be sorted by target name: claude, cursor, windsurf
	if summaries[0].TargetName != "claude" {
		t.Errorf("summaries[0].TargetName = %q, want %q", summaries[0].TargetName, "claude")
	}
	if summaries[1].TargetName != "cursor" {
		t.Errorf("summaries[1].TargetName = %q, want %q", summaries[1].TargetName, "cursor")
	}
	if summaries[2].TargetName != "windsurf" {
		t.Errorf("summaries[2].TargetName = %q, want %q", summaries[2].TargetName, "windsurf")
	}

	// claude: 3 backups, oldest=ts0, latest=ts2
	if summaries[0].BackupCount != 3 {
		t.Errorf("claude BackupCount = %d, want 3", summaries[0].BackupCount)
	}
	wantOldest := time.Date(2025, 1, 10, 8, 0, 0, 0, time.Local)
	wantLatest := time.Date(2025, 3, 20, 18, 45, 0, 0, time.Local)
	if !summaries[0].Oldest.Equal(wantOldest) {
		t.Errorf("claude Oldest = %v, want %v", summaries[0].Oldest, wantOldest)
	}
	if !summaries[0].Latest.Equal(wantLatest) {
		t.Errorf("claude Latest = %v, want %v", summaries[0].Latest, wantLatest)
	}

	// cursor: 1 backup
	if summaries[1].BackupCount != 1 {
		t.Errorf("cursor BackupCount = %d, want 1", summaries[1].BackupCount)
	}

	// windsurf: 1 backup
	if summaries[2].BackupCount != 1 {
		t.Errorf("windsurf BackupCount = %d, want 1", summaries[2].BackupCount)
	}
}

func TestListTargetsWithBackups_SkipsFiles(t *testing.T) {
	dir := t.TempDir()

	// Create a timestamp dir with a target
	os.MkdirAll(filepath.Join(dir, "2025-01-10_08-00-00", "claude"), 0755)
	// Create a plain file at timestamp level (should be skipped)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignore"), 0644)
	// Create a plain file inside timestamp dir (should be skipped as target)
	os.WriteFile(filepath.Join(dir, "2025-01-10_08-00-00", "readme.txt"), []byte("ignore"), 0644)

	summaries, err := ListTargetsWithBackups(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("expected 1 target, got %d", len(summaries))
	}
	if summaries[0].TargetName != "claude" {
		t.Errorf("TargetName = %q, want %q", summaries[0].TargetName, "claude")
	}
}

func TestListBackupVersions_Empty(t *testing.T) {
	dir := t.TempDir()

	result, err := ListBackupVersions(dir, "claude")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 versions, got %d", len(result))
	}
}

func TestListBackupVersions_NonExistentDir(t *testing.T) {
	result, err := ListBackupVersions("/nonexistent/path/backups", "claude")
	if err != nil {
		t.Fatalf("unexpected error for non-existent dir: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestListBackupVersions_ReturnsSkillInfo(t *testing.T) {
	dir := t.TempDir()

	// ts1 (older): claude with 1 skill
	ts1 := "2025-01-10_08-00-00"
	skillDir1 := filepath.Join(dir, ts1, "claude", "my-skill")
	os.MkdirAll(skillDir1, 0755)
	writeTestFile(t, filepath.Join(skillDir1, "SKILL.md"), "# My Skill")

	// ts2 (newer): claude with 2 skills
	ts2 := "2025-03-20_18-45-00"
	skillDir2a := filepath.Join(dir, ts2, "claude", "skill-a")
	skillDir2b := filepath.Join(dir, ts2, "claude", "skill-b")
	os.MkdirAll(skillDir2a, 0755)
	os.MkdirAll(skillDir2b, 0755)
	writeTestFile(t, filepath.Join(skillDir2a, "SKILL.md"), "# Skill A")
	writeTestFile(t, filepath.Join(skillDir2b, "SKILL.md"), "# Skill B content here")

	result, err := ListBackupVersions(dir, "claude")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 versions, got %d", len(result))
	}

	// Should be sorted newest first
	wantNewest := time.Date(2025, 3, 20, 18, 45, 0, 0, time.Local)
	wantOldest := time.Date(2025, 1, 10, 8, 0, 0, 0, time.Local)

	if !result[0].Timestamp.Equal(wantNewest) {
		t.Errorf("result[0].Timestamp = %v, want %v", result[0].Timestamp, wantNewest)
	}
	if !result[1].Timestamp.Equal(wantOldest) {
		t.Errorf("result[1].Timestamp = %v, want %v", result[1].Timestamp, wantOldest)
	}

	// Newer version: 2 skills
	if result[0].SkillCount != 2 {
		t.Errorf("result[0].SkillCount = %d, want 2", result[0].SkillCount)
	}
	if len(result[0].SkillNames) != 2 {
		t.Errorf("result[0].SkillNames len = %d, want 2", len(result[0].SkillNames))
	}

	// Older version: 1 skill
	if result[1].SkillCount != 1 {
		t.Errorf("result[1].SkillCount = %d, want 1", result[1].SkillCount)
	}
	if len(result[1].SkillNames) != 1 || result[1].SkillNames[0] != "my-skill" {
		t.Errorf("result[1].SkillNames = %v, want [my-skill]", result[1].SkillNames)
	}

	// Label format
	wantLabel := "2025-03-20 18:45:00"
	if result[0].Label != wantLabel {
		t.Errorf("result[0].Label = %q, want %q", result[0].Label, wantLabel)
	}

	// Dir should point to the target subdir
	wantDir := filepath.Join(dir, ts2, "claude")
	if result[0].Dir != wantDir {
		t.Errorf("result[0].Dir = %q, want %q", result[0].Dir, wantDir)
	}

	// TotalSize should be > 0 (we wrote files)
	if result[0].TotalSize <= 0 {
		t.Errorf("result[0].TotalSize = %d, want > 0", result[0].TotalSize)
	}
}

func TestListBackupVersions_IgnoresOtherTargets(t *testing.T) {
	dir := t.TempDir()

	ts := "2025-06-01_10-00-00"
	// claude and cursor both exist
	os.MkdirAll(filepath.Join(dir, ts, "claude", "skill-x"), 0755)
	os.MkdirAll(filepath.Join(dir, ts, "cursor", "skill-y"), 0755)

	result, err := ListBackupVersions(dir, "claude")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 version, got %d", len(result))
	}
	if result[0].SkillCount != 1 {
		t.Errorf("SkillCount = %d, want 1", result[0].SkillCount)
	}
	if result[0].SkillNames[0] != "skill-x" {
		t.Errorf("SkillNames = %v, want [skill-x]", result[0].SkillNames)
	}
}

func TestListBackupVersions_SkipsInvalidTimestamps(t *testing.T) {
	dir := t.TempDir()

	// Valid timestamp
	os.MkdirAll(filepath.Join(dir, "2025-01-10_08-00-00", "claude", "skill"), 0755)
	// Invalid timestamp directory name
	os.MkdirAll(filepath.Join(dir, "not-a-timestamp", "claude", "skill"), 0755)
	// Plain file at top level
	writeTestFile(t, filepath.Join(dir, "notes.txt"), "ignore")

	result, err := ListBackupVersions(dir, "claude")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 version, got %d", len(result))
	}
}

// --- helpers ---

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writeTestFile(%s): %v", path, err)
	}
}

func assertFileContent(t *testing.T, path, expected string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	if string(data) != expected {
		t.Errorf("%s: got %q, want %q", path, string(data), expected)
	}
}

func TestRetentionConfig_OverridesOnlySetLimits(t *testing.T) {
	count, size, negative := 3, int64(0), -1
	got := []CleanupConfig{
		RetentionConfig(nil),
		RetentionConfig(&config.Config{Backup: config.BackupConfig{MaxCount: &count, MaxSizeMB: &size}}),
		RetentionConfig(&config.Config{Backup: config.BackupConfig{MaxCount: &negative}}),
	}
	def := DefaultCleanupConfig()
	want := []CleanupConfig{def, {MaxAge: def.MaxAge, MaxCount: 3, MaxSizeMB: 0}, def}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("case %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A restore removed the target first and copied then: a copy that failed halfway
// left neither the backup nor the skills that were there.
func TestRestoreToPath_FailedCopyKeepsTheTarget(t *testing.T) {
	backupPath, parent := t.TempDir(), t.TempDir()
	dest := filepath.Join(parent, "skills")
	write := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(backupPath, "claude", "a", "SKILL.md"), "backup", 0o644)
	unreadable := filepath.Join(backupPath, "claude", "b", "SKILL.md")
	write(unreadable, "backup", 0o000)
	if _, err := os.ReadFile(unreadable); err == nil {
		t.Skip("this user can read mode-000 files")
	}
	write(filepath.Join(dest, "mine", "SKILL.md"), "mine", 0o644)

	entries := func(dir string) string {
		t.Helper()
		var names []string
		list, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range list {
			names = append(names, e.Name())
		}
		return strings.Join(names, " ")
	}
	if err := RestoreToPath(backupPath, "claude", dest, RestoreOptions{Force: true}); err == nil {
		t.Fatal("expected the unreadable file to fail the restore")
	}
	if got := entries(dest); got != "mine" {
		t.Errorf("after the failed restore the target holds %q", got)
	}

	if err := os.Chmod(unreadable, 0o644); err != nil {
		t.Skip("cannot change the mode back:", err)
	}
	if err := RestoreToPath(backupPath, "claude", dest, RestoreOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	if got := entries(dest); got != "a b" {
		t.Errorf("after the restore the target holds %q", got)
	}
	if got := entries(parent); got != "skills" {
		t.Errorf("left next to the target: %q", got)
	}
}

// A target path may end in a slash. Its parent was taken to be the target
// itself then, which cannot be moved into a folder inside it.
func TestRestoreToPath_TrailingSlash(t *testing.T) {
	for _, linked := range []bool{false, true} {
		backupPath, parent, elsewhere := t.TempDir(), t.TempDir(), t.TempDir()
		dest := filepath.Join(parent, "skills")
		old := dest
		if linked {
			old = elsewhere
			if err := os.Symlink(elsewhere, dest); err != nil {
				t.Skip("cannot create a link:", err)
			}
		}
		for _, dir := range []string{filepath.Join(backupPath, "tool", "saved"), filepath.Join(old, "mine")} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		// A link is replaced without --force, whether or not the path has a slash.
		slashed := dest + string(filepath.Separator)
		opts := RestoreOptions{Force: !linked}
		if err := ValidateRestore(backupPath, "tool", slashed, opts); err != nil {
			t.Fatalf("linked=%v: validate: %v", linked, err)
		}
		if err := RestoreToPath(backupPath, "tool", slashed, opts); err != nil {
			t.Fatalf("linked=%v: restore: %v", linked, err)
		}
		assertFileContent(t, filepath.Join(dest, "saved", "SKILL.md"), "x")
		if _, err := os.Stat(filepath.Join(dest, "mine")); !os.IsNotExist(err) {
			t.Errorf("linked=%v: the old content is still in the target: %v", linked, err)
		}
		if linked {
			assertFileContent(t, filepath.Join(elsewhere, "mine", "SKILL.md"), "x")
		}
		if list, err := os.ReadDir(parent); err != nil || len(list) != 1 {
			t.Errorf("linked=%v: left next to the target: %v, %v", linked, list, err)
		}
	}
}

// Regression for #1889: a backup left out every link, so restoring it removed
// the links the user made, which nothing creates again.
func TestBackupAndRestore_KeepTheUsersLinks(t *testing.T) {
	root := t.TempDir()
	source, target, dev, backups := filepath.Join(root, "source"), filepath.Join(root, "target"), filepath.Join(root, "dev"), filepath.Join(root, "backups")
	for _, dir := range []string{filepath.Join(source, "synced"), filepath.Join(target, "local", "docs"), filepath.Join(dev, "mine")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(source, "synced", "SKILL.md"), "synced")
	writeTestFile(t, filepath.Join(dev, "mine", "SKILL.md"), "mine")
	writeTestFile(t, filepath.Join(target, "local", "SKILL.md"), "local")
	writeTestFile(t, filepath.Join(target, "local", "docs", "guide.md"), "guide")
	links := map[string]string{
		filepath.Join("local", "AGENTS.md"): filepath.Join("docs", "guide.md"),
		"mine":                              filepath.Join(dev, "mine"),
		"near":                              filepath.Join("..", "dev", "mine"),
	}
	for name, to := range links {
		if err := os.Symlink(to, filepath.Join(target, name)); err != nil {
			t.Skipf("symlink not supported: %v", err)
		}
	}
	for name, to := range map[string]string{"synced": filepath.Join(source, "synced"), "removed": filepath.Join("..", "source", "removed")} {
		if err := os.Symlink(to, filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}

	path, err := CreateInDir(backups, "claude", target, source)
	if err != nil || path == "" {
		t.Fatalf("CreateInDir = %q, %v", path, err)
	}
	if info, err := os.Lstat(filepath.Join(path, "mine")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("a link must be saved as a link, not followed: %v, %v", info, err)
	}
	if err := RestoreToPath(filepath.Dir(path), "claude", target, RestoreOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	for name, want := range links {
		if got, err := os.Readlink(filepath.Join(target, name)); err != nil || got != want {
			t.Errorf("%s -> %q, %v; want %q", name, got, err, want)
		}
	}
	assertFileContent(t, filepath.Join(target, "local", "AGENTS.md"), "guide")
	assertFileContent(t, filepath.Join(target, "mine", "SKILL.md"), "mine")
	assertFileContent(t, filepath.Join(target, "near", "SKILL.md"), "mine")
	for _, name := range []string{"synced", "removed"} {
		if _, err := os.Lstat(filepath.Join(target, name)); !os.IsNotExist(err) {
			t.Errorf("%s leads into the source, so the backup must leave it out: %v", name, err)
		}
	}
}

// Two backups within one second must both be kept when the content changed in
// between, and share one snapshot when it did not (#1987).
func TestCreateInDir_SameSecond(t *testing.T) {
	backupDir, targetDir := t.TempDir(), t.TempDir()
	file := filepath.Join(targetDir, "notes", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	create := func(text string) string {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		path, err := CreateInDirAt(backupDir, "claude", targetDir, "", at, Skills)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	first, again, second := create("first"), create("first"), create("second")
	if again != first {
		t.Errorf("an unchanged target got another snapshot: %s and %s", first, again)
	}
	for path, want := range map[string]string{first: "first", second: "second"} {
		if got, _ := os.ReadFile(filepath.Join(path, "notes", "SKILL.md")); string(got) != want {
			t.Errorf("%s holds %q, want %q", path, got, want)
		}
	}
}

// Links are compared by what they point to: a link to a folder and a broken one
// cannot be read as files, which made an unchanged target look changed.
func TestCreateInDir_SameSecondWithLinks(t *testing.T) {
	backupDir, targetDir, other := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(targetDir, "SKILL.md"), "local")
	link := filepath.Join(targetDir, "folder")
	if err := os.Symlink(other, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if err := os.Symlink(filepath.Join(other, "gone"), filepath.Join(targetDir, "broken")); err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	create := func() string {
		t.Helper()
		path, err := CreateInDirAt(backupDir, "claude", targetDir, "", at, Skills)
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	first := create()
	if again := create(); again != first {
		t.Errorf("an unchanged target got another snapshot: %s and %s", first, again)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backupDir, link); err != nil {
		t.Fatal(err)
	}
	if changed := create(); changed == first {
		t.Error("a link that points elsewhere now shares the old snapshot")
	}
}

// The folder of a container image cannot be renamed (EXDEV), and a swap that
// fails puts the target back.
func TestRestoreToPath_RenameFails(t *testing.T) {
	for name, tc := range map[string]struct {
		fails func(dest, from, to string) bool
		want  string
	}{
		"target cannot be moved away":  {func(dest, from, _ string) bool { return from == dest }, "saved"},
		"backup cannot be moved there": {func(dest, from, to string) bool { return to == dest && filepath.Base(from) != "previous" }, "mine"},
	} {
		t.Run(name, func(t *testing.T) {
			backupPath, parent := t.TempDir(), t.TempDir()
			dest := filepath.Join(parent, "skills")
			for _, dir := range []string{filepath.Join(backupPath, "claude", "saved"), filepath.Join(dest, "mine")} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			err := restoreToPath(backupPath, "claude", dest, RestoreOptions{Force: true}, func(from, to string) error {
				if tc.fails(dest, from, to) {
					return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EXDEV}
				}
				return os.Rename(from, to)
			})
			if (err == nil) != (tc.want == "saved") {
				t.Errorf("restore: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dest, tc.want, "SKILL.md")); err != nil {
				t.Error(err)
			}
			for _, dir := range []string{dest, parent} {
				if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
					t.Errorf("%s holds %v (%v), want one entry", dir, entries, err)
				}
			}
		})
	}
}

// A folder that can be neither renamed nor removed as a whole keeps everything.
func TestRestoreToPath_PutsBackWhatItCouldNotReplace(t *testing.T) {
	backupPath, parent := t.TempDir(), t.TempDir()
	dest := filepath.Join(parent, "skills")
	locked := filepath.Join(dest, "locked")
	for _, dir := range []string{filepath.Join(backupPath, "claude", "saved"), filepath.Join(dest, "mine"), locked} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	if os.WriteFile(filepath.Join(locked, "probe"), nil, 0o644) == nil {
		t.Skip("this user can write to read-only folders")
	}
	err := restoreToPath(backupPath, "claude", dest, RestoreOptions{Force: true}, func(from, to string) error {
		if from == dest {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: syscall.EXDEV}
		}
		return os.Rename(from, to)
	})
	if err == nil {
		t.Fatal("expected the read-only folder to fail the restore")
	}
	for _, name := range []string{"mine", "locked"} {
		if data, err := os.ReadFile(filepath.Join(dest, name, "SKILL.md")); err != nil || string(data) != "x" {
			t.Errorf("%s = %q (%v)", name, data, err)
		}
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 1 {
		t.Errorf("left next to the target: %v (%v)", entries, err)
	}
}

func TestBackupOrigin(t *testing.T) {
	root, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	const entry = "app@claude-agents"
	at := time.Now()
	create := func(dir string, kind Kind) string {
		t.Helper()
		writeTestFile(t, filepath.Join(dir, "writer.md"), "saved")
		path, err := CreateInDirAt(root, entry, dir, "", at, kind)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Dir(path)
	}
	snapshot := create(first, Agents)
	if snapshot == create(first, Skills) || snapshot == create(second, Agents) {
		t.Fatal("identical content from different origins shared a snapshot")
	}
	opts := RestoreOptions{Kind: Agents, Force: true}
	if err := ValidateRestore(snapshot, entry, first, opts); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(second, "writer.md"), "keep")
	if err := RestoreToPath(snapshot, entry, second, opts); err == nil {
		t.Fatal("restored into a different project")
	}
	if data, err := os.ReadFile(filepath.Join(second, "writer.md")); err != nil || string(data) != "keep" {
		t.Fatalf("new project changed: %q, %v", data, err)
	}
	if err := ValidateRestore(snapshot, entry, first, RestoreOptions{Kind: Skills, Force: true}); err == nil {
		t.Fatal("accepted an agent snapshot as skills in the same directory")
	}
	writeTestFile(t, originFile(filepath.Join(snapshot, entry)), "invalid")
	if err := ValidateRestore(snapshot, entry, first, opts); err == nil {
		t.Fatal("accepted an invalid origin")
	}
}

func TestCleanupInterruptedOrigin(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(target, "writer.md"), "saved")
	path, err := CreateInDir(root, "claude", target, "")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Dir(path), old, old); err != nil {
		t.Fatal(err)
	}
	interrupted := snapshotDir(root, time.Now().Add(time.Minute))
	if err := os.Mkdir(interrupted, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, originFile(filepath.Join(interrupted, "claude")), "partial")
	if _, err := CleanupInDir(root, CleanupConfig{MaxCount: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("lost the only complete snapshot: %v", err)
	}
	if _, err := os.Stat(interrupted); !os.IsNotExist(err) {
		t.Fatalf("interrupted snapshot remains: %v", err)
	}
}
