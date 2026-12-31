package sync

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
)

func TestFileCleanupPolicyAndExplicitPurge(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	file := filepath.Join(t.TempDir(), "old.md")
	dir := seedFileBackup(t, file, map[string]string{stamp(0) + ".bak": "ABC", stamp(1) + ".edit.bak": "new", "restore": "original"}, map[string]string{stamp(2) + ".bak": "edit"})
	if err := SaveFileRetention(FileRetention{Keep: 1}); err != nil {
		t.Fatal(err)
	}
	req := CleanupRequest{Action: "prune"}
	plan, err := CleanupFiles(req, nil)
	if err != nil || plan.Bytes != 3 || len(plan.Items) != 1 || plan.Items[0].ID != stamp(0) {
		t.Fatal(plan, err)
	}
	req.Token = plan.Token
	if err := os.WriteFile(filepath.Join(dir, stamp(0)+".bak"), []byte("XYZ"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = CleanupFiles(req, nil); !errors.Is(err, ErrBackupChanged) {
		t.Fatal(err)
	}
	req = CleanupRequest{Action: "delete", Path: file, ID: "drift:" + stamp(2)}
	plan, err = CleanupFiles(req, nil)
	if err != nil || len(plan.Items) != 1 || plan.Bytes != 4 {
		t.Fatal(plan, err)
	}
	req.Token = plan.Token
	if _, err = CleanupFiles(req, nil); err != nil {
		t.Fatal(err)
	}
	req = CleanupRequest{Action: "purge", Path: file}
	plan, err = CleanupFiles(req, nil)
	if err != nil || len(plan.Items) != 2 {
		t.Fatal(plan, err)
	}
	req.Token = plan.Token
	if _, err = CleanupFiles(req, nil); err != nil {
		t.Fatal(err)
	}
	versions, err := FileBackupVersions(file)
	if err != nil || len(versions) != 1 || versions[0].ID != "origin" {
		t.Fatal(versions, err)
	}
}

func TestFileCleanupMissingAndLinks(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	parent := t.TempDir()
	file := filepath.Join(parent, "a")
	dir := seedFileBackup(t, file, map[string]string{stamp(0) + ".bak": "x"}, nil)
	seedFileBackup(t, filepath.Join(parent, "offline", "b"), map[string]string{stamp(1) + ".bak": "y"}, nil)
	req := CleanupRequest{Action: "missing"}
	plan, err := CleanupFiles(req, nil)
	if err != nil || len(plan.Items) != 1 || plan.Items[0].Path != file {
		t.Fatal(plan, err)
	}
	req.Token = plan.Token
	if err = os.WriteFile(file, []byte("back"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = CleanupFiles(req, nil); !errors.Is(err, ErrBackupChanged) {
		t.Fatal(err)
	}
	if err = os.Symlink(file, filepath.Join(dir, stamp(3)+".bak")); err != nil {
		t.Skip(err)
	}
	if _, err = CleanupFiles(CleanupRequest{Action: "purge", Path: file}, nil); err == nil {
		t.Fatal("accepted symlink")
	}
	if got, _ := os.ReadFile(file); string(got) != "back" {
		t.Fatal("changed source")
	}
}

func TestFileRetentionAgeAndSpace(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	file := filepath.Join(t.TempDir(), "a")
	dir := seedFileBackup(t, file, map[string]string{stamp(0) + ".bak": "old", stamp(1) + ".bak": "b"}, nil)
	if err := SaveFileRetention(FileRetention{Days: 1}); err != nil {
		t.Fatal(err)
	}
	if err := storeTestBackup(file, "today"); err != nil {
		t.Fatal(err)
	}
	if n := len(extraBackupNames(dir)); n != 1 {
		t.Fatal(n)
	}
	if err := SaveFileRetention(FileRetention{MaxMB: 1}); err != nil {
		t.Fatal(err)
	}
	if err := storeTestBackup(file, strings.Repeat("a", 1<<20)); err != nil {
		t.Fatal(err)
	}
	if n := len(extraBackupNames(dir)); n != 1 {
		t.Fatal(n)
	}
	if err := storeTestBackup(file+"2", "x"); err != nil {
		t.Fatal(err)
	}
	if n := len(extraBackupNames(dir)); n != 1 {
		t.Fatal("last version removed")
	}
	if err := SaveFileRetention(FileRetention{}); err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		if err := storeTestBackup(file, strconv.Itoa(i)); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(extraBackupNames(dir)); n != 13 {
		t.Fatal(n)
	}
}

func TestFileBackupsSameClockTick(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	file := filepath.Join(t.TempDir(), "note.md")
	synctest.Test(t, func(t *testing.T) {
		for i, reason := range []string{BackupReasonEdit, BackupReasonEdit, BackupReasonDelete} {
			content := []byte(strconv.Itoa(i))
			if err := os.WriteFile(file, content, 0600); err != nil {
				t.Fatal(err)
			}
			if err := backupExtraFile(file, reason); err != nil {
				t.Fatal(err)
			}
			if err := backupExtraDrift(file, DriftReasonOverwrite); err != nil {
				t.Fatal(err)
			}
		}
	})
	dir := extraBackupDir(file)
	for _, folder := range []string{dir, filepath.Join(dir, "drift")} {
		names := extraBackupNames(folder)
		if len(names) != 3 {
			t.Errorf("expected three versions, got %v", names)
			continue
		}
		for i, name := range names {
			if data, err := os.ReadFile(filepath.Join(folder, name)); err != nil || string(data) != strconv.Itoa(i) {
				t.Errorf("version %d: got %q, %v", i, data, err)
			}
		}
	}
}

func TestFileBackupCollisionAfterDirectoryScan(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		// Both writers saw the same empty directory before the first write.
		for _, content := range []string{"first", "second"} {
			if _, err := writeExtraVersion(dir, nil, BackupReasonEdit, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
		}
	})
	names := extraBackupNames(dir)
	if len(names) != 2 {
		t.Fatalf("expected both versions, got %v", names)
	}
	if data, err := os.ReadFile(filepath.Join(dir, names[0])); err != nil || string(data) != "first" {
		t.Fatalf("first version overwritten: %q, %v", data, err)
	}
}

func storeTestBackup(path, data string) error {
	_, err := storeExtraBackupData(path, []byte(data), BackupReasonEdit)
	return err
}

func TestFileRetentionFailedRestorePreservesVersion(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "note.md")
	seedFileBackup(t, path, map[string]string{stamp(1) + ".bak": "old"}, nil)
	if err := os.WriteFile(path, []byte("new"), 0400); err != nil {
		t.Fatal(err)
	}
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("user can write read-only files")
	}
	if err := SaveFileRetention(FileRetention{Keep: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreFileBackup(path, stamp(1), false); err == nil {
		t.Fatal("expected write failure")
	}
	if data, _, err := ReadFileBackupVersion(path, stamp(1)); err != nil || string(data) != "old" {
		t.Fatal("failed restore lost its input", err)
	}
}

func TestFileCleanupInterrupted(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, name := range []string{"one", "two"} {
		seedFileBackup(t, filepath.Join(t.TempDir(), name), map[string]string{stamp(1) + ".bak": "old"}, nil)
	}
	plan, err := CleanupFiles(CleanupRequest{Action: "missing"}, nil)
	if err != nil || len(plan.Items) != 2 {
		t.Fatal(err)
	}
	if err = os.WriteFile(plan.Items[1].Path, []byte("back"), 0600); err != nil {
		t.Fatal(err)
	}
	removed, err := applyCleanup("missing", plan)
	if err == nil || errors.Is(err, ErrBackupChanged) || len(removed.Items) != 1 || removed.Bytes != 3 {
		t.Fatal(removed, err)
	}
	if _, err = os.Stat(plan.Items[1].name); err != nil {
		t.Fatal("removed restored file history")
	}
}
