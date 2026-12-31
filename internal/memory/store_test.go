package memory

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	syncpkg "skillshare/internal/sync"
)

func TestNoteMetadataTracksExternalEditsAndStarters(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	index, err := Read(root, "index.md")
	if err != nil || !index.Starter {
		t.Fatalf("expected untouched starter: %+v, %v", index, err)
	}
	path := filepath.Join(root, "index.md")
	if err := os.WriteFile(path, []byte("# Project decisions\n"), 0644); err != nil {
		t.Fatal(err)
	}
	modified := time.Date(2026, 10, 12, 8, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	notes, err := List(root, "decisions")
	if err != nil || len(notes) != 1 {
		t.Fatalf("list: %+v, %v", notes, err)
	}
	if notes[0].Starter || notes[0].ModifiedAt != modified.Format(time.RFC3339Nano) {
		t.Fatalf("external edit metadata missing: %+v", notes[0])
	}
}

func TestStoreNotesAndExternalEdit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "memory")
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	note, err := Write(root, "projects/build.md", "---\ntype: project\n---\n# Build notes\nUse the devcontainer.\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "Build notes" || note.Version == "" {
		t.Fatalf("unexpected note: %+v", note)
	}
	found, err := List(root, "DEVCONTAINER")
	if err != nil || len(found) != 1 || found[0].Path != note.Path {
		t.Fatalf("search: %+v, %v", found, err)
	}
	if err := os.WriteFile(filepath.Join(root, "projects/build.md"), []byte("# External edit\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(root, note.Path, "lost update", note.Version); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(root, note.Path))
	if string(data) != "# External edit\n" {
		t.Fatal("external edit overwritten")
	}
}

func TestStoreRejectsUnsafePathsAndSkipsEditorState(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "private.md"), []byte("private"), 0644)
	paths := []string{"../private.md", "/absolute.md", `..\private.md`, "C:/private.md", ".obsidian/hidden.md", "not-markdown.txt"}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err == nil {
		paths = append(paths, "linked/private.md")
	} else {
		t.Logf("directory symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "private.md"), filepath.Join(root, "link.md")); err == nil {
		paths = append(paths, "link.md")
	} else {
		t.Logf("file symlinks unavailable: %v", err)
	}
	os.MkdirAll(filepath.Join(root, ".obsidian"), 0755)
	os.WriteFile(filepath.Join(root, ".obsidian/hidden.md"), []byte("hidden"), 0644)
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			if _, err := Write(root, path, "changed", ""); err == nil {
				t.Fatal("unsafe path accepted")
			}
		})
	}
	entries, err := List(root, "")
	if err != nil || len(entries) != 0 {
		t.Fatalf("listed hidden or linked files: %+v, %v", entries, err)
	}
	data, _ := os.ReadFile(filepath.Join(outside, "private.md"))
	if string(data) != "private" {
		t.Fatal("outside file modified")
	}
}

func TestInitPreservesExistingIndex(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "INDEX.md"), []byte("# My index\n"), 0644)
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "INDEX.md"))
	if string(data) != "# My index\n" {
		t.Fatal("existing index overwritten")
	}
}

func TestInitStarterNotes(t *testing.T) {
	// The files an existing folder has, and the names it holds afterwards.
	for _, tc := range []struct {
		existing, index, learned string
		declared                 bool
	}{
		{"", "index.md", "learned.md", true},
		{"INDEX.md", "INDEX.md", "learned.md", false},
		{"LEARNED.md", "index.md", "LEARNED.md", false},
		{"INDEX.md LEARNED.md", "INDEX.md", "LEARNED.md", false},
		{"index.md learned.md", "index.md", "learned.md", false},
		{"log.md", "index.md", "learned.md", false},
	} {
		t.Run(tc.existing, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "memory")
			existing := strings.Fields(tc.existing)
			for _, path := range existing {
				if _, err := Write(root, path, "# My "+path+"\n", ""); err != nil {
					t.Fatal(err)
				}
			}
			for range 2 {
				if err := Init(root, false); err != nil {
					t.Fatal(err)
				}
			}
			var names []string
			for _, note := range mustList(t, root) {
				names = append(names, note.Path)
			}
			for _, path := range existing {
				if note, err := Read(root, path); err != nil || note.Content != "# My "+path+"\n" {
					t.Fatalf("existing %s changed: %v", path, err)
				}
			}
			index, _ := Read(root, tc.index)
			learned, _ := Read(root, tc.learned)
			if !slices.Contains(names, tc.index) || !slices.Contains(names, tc.learned) || len(names) > max(2, len(existing)+2) {
				t.Fatalf("files: %v", names)
			}
			if !slices.Contains(existing, tc.index) && (!strings.Contains(index.Content, "[Lessons learned]("+tc.learned+")") || !index.Starter) {
				t.Fatalf("index: %+v", index)
			}
			if !slices.Contains(existing, tc.learned) && (!strings.Contains(learned.Content, "Evidence:") || !learned.Starter) {
				t.Fatalf("lessons: %+v", learned)
			}
			if lib, err := openLibrary(root); err != nil || lib.okf != tc.declared {
				t.Fatalf("declared = %v, %v", lib.okf, err)
			}
		})
	}
}

func TestWriteBacksUpAndPreservesMode(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	before, err := Write(root, "note.md", "# Before\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(root, before.Path), 0600); err != nil {
		t.Fatal(err)
	}
	beforeInfo, err := os.Stat(filepath.Join(root, before.Path))
	if err != nil {
		t.Fatal(err)
	}
	after, err := Write(root, before.Path, "# After\n", before.Version)
	if err != nil || after.Version == before.Version {
		t.Fatalf("updated note: %+v, %v", after, err)
	}
	info, err := os.Stat(filepath.Join(root, before.Path))
	if err != nil || info.Mode().Perm() != beforeInfo.Mode().Perm() {
		t.Fatalf("mode not preserved: %v, %v", info, err)
	}
	versions, err := syncpkg.FileBackupVersions(filepath.Join(root, before.Path))
	if err != nil || len(versions) != 1 {
		t.Fatalf("backups: %+v, %v", versions, err)
	}
	data, _, err := syncpkg.ReadFileBackupVersion(filepath.Join(root, before.Path), versions[0].ID)
	if err != nil || string(data) != before.Content {
		t.Fatalf("backup: %q, %v", data, err)
	}
	if _, err := Write(root, before.Path, "too large"+strings.Repeat("x", MaxNoteBytes), after.Version); err == nil {
		t.Fatal("oversized edit accepted")
	}
	current, err := Read(root, before.Path)
	if err != nil || current.Version != after.Version {
		t.Fatal("rejected edit changed note")
	}
}

func TestDeleteBacksUpAndRejectsStaleVersions(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	note, err := Write(root, "wiki/note.md", "# Keep evidence\n", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"", "stale"} {
		if _, err := Delete(root, note.Path, version); !errors.Is(err, ErrConflict) {
			t.Fatalf("stale deletion: %v", err)
		}
	}
	if _, err := Read(root, note.Path); err != nil {
		t.Fatalf("rejected deletion changed note: %v", err)
	}
	if _, err := Delete(root, "../outside.md", note.Version); err == nil {
		t.Fatal("traversal accepted")
	}
	if _, err := Delete(root, note.Path, note.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, note.Path); !os.IsNotExist(err) {
		t.Fatalf("note still exists: %v", err)
	}
	abs := filepath.Join(root, note.Path)
	versions, err := syncpkg.FileBackupVersions(abs)
	if err != nil || len(versions) != 1 || versions[0].Reason != syncpkg.BackupReasonDelete {
		t.Fatalf("delete backup: %+v, %v", versions, err)
	}
	if _, err := syncpkg.RestoreFileBackup(abs, versions[0].ID, false); err != nil {
		t.Fatal(err)
	}
	restored, err := Read(root, note.Path)
	if err != nil || restored.Content != note.Content {
		t.Fatalf("restored: %+v, %v", restored, err)
	}
}

func TestListConfiguredLinkedRoot(t *testing.T) {
	root := t.TempDir()
	if _, err := Write(root, "note.md", "# Shared\n", ""); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "memory")
	if err := os.Symlink(root, link); err != nil {
		t.Skip(err)
	}
	notes, err := List(link, "")
	if err != nil || len(notes) != 1 {
		t.Fatalf("linked root: %+v, %v", notes, err)
	}
}

func TestMoveNote(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	note, err := Write(root, "wiki/note.md", "# Evidence\nKeep this content.\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(root, note.Path), 0600); err != nil {
		t.Fatal(err)
	}
	originalInfo, _ := os.Stat(filepath.Join(root, note.Path))
	renamed, err := Move(root, note.Path, "wiki/renamed.md", note.Version)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := Move(root, renamed.Path, "projects/deep/evidence.md", renamed.Version)
	if err != nil {
		t.Fatal(err)
	}
	if moved.Path != "projects/deep/evidence.md" || moved.Content != note.Content || moved.Version != note.Version {
		t.Fatalf("moved note: %+v", moved)
	}
	info, err := os.Stat(filepath.Join(root, moved.Path))
	if err != nil || info.Mode().Perm() != originalInfo.Mode().Perm() {
		t.Fatalf("mode: %v, %v", info, err)
	}
	for _, path := range []string{note.Path, renamed.Path} {
		if _, err := Read(root, path); !os.IsNotExist(err) {
			t.Fatalf("old path exists: %s: %v", path, err)
		}
		versions, err := syncpkg.FileBackupVersions(filepath.Join(root, path))
		if err != nil || len(versions) != 1 {
			t.Fatalf("backup: %+v, %v", versions, err)
		}
		data, _, err := syncpkg.ReadFileBackupVersion(filepath.Join(root, path), versions[0].ID)
		if err != nil || string(data) != note.Content {
			t.Fatalf("backup content: %q, %v", data, err)
		}
	}
}

func TestMoveRejectsConflictAndUnsafeDestination(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	note, err := Write(root, "note.md", "# Original\n", "")
	if err != nil {
		t.Fatal(err)
	}
	existing, err := Write(root, "existing.md", "# Existing\n", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"", "stale"} {
		if _, err := Move(root, note.Path, "new.md", version); !errors.Is(err, ErrConflict) {
			t.Fatalf("version: %v", err)
		}
	}
	paths := []string{"existing.md", "../outside.md", ".hidden/note.md", "note.txt", "wiki/../note.md"}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err == nil {
		paths = append(paths, "linked/note.md")
	}
	if err := os.Symlink(filepath.Join(outside, "absent.md"), filepath.Join(root, "dangling.md")); err == nil {
		paths = append(paths, "dangling.md")
	}
	for _, path := range paths {
		if _, err := Move(root, note.Path, path, note.Version); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
	current, err := Read(root, note.Path)
	if err != nil || current.Version != note.Version {
		t.Fatalf("source changed: %+v %v", current, err)
	}
	current, err = Read(root, existing.Path)
	if err != nil || current.Version != existing.Version {
		t.Fatalf("destination changed: %+v %v", current, err)
	}
	if _, err := Move(root, "absent.md", "new.md", note.Version); !os.IsNotExist(err) {
		t.Fatalf("missing source: %v", err)
	}
	same, err := Move(root, note.Path, note.Path, note.Version)
	if err != nil || same.Version != note.Version {
		t.Fatalf("same path: %+v %v", same, err)
	}
}

// Sync keeps the target links of a folder that is empty, so a note that leaves
// its folder must not leave an empty one behind.
func TestDeleteAndMoveRemoveTheFoldersTheyEmpty(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	for _, tt := range []struct {
		name string
		run  func(Note) error
	}{
		{"delete", func(n Note) error { _, err := Delete(root, n.Path, n.Version); return err }},
		{"move", func(n Note) error { _, err := Move(root, n.Path, "moved.md", n.Version); return err }},
	} {
		note, err := Write(root, tt.name+"/deep/note.md", "# Note\n", "")
		if err != nil {
			t.Fatal(err)
		}
		if err := tt.run(note); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(root, tt.name)); !os.IsNotExist(err) {
			t.Errorf("%s left its empty folder: %v", tt.name, err)
		}
	}
	if _, err := os.Stat(root); err != nil {
		t.Errorf("the root itself went: %v", err)
	}
}
