package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func diffSkillFiles(t *testing.T, src, dst string) []FileDiff {
	t.Helper()
	files, err := DiffFiles(src, dst, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestDiffSkillFiles_IdenticalDirs(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello")
	mustWrite(t, filepath.Join(dst, "SKILL.md"), "# Hello")

	diffs := diffSkillFiles(t, src, dst)
	if len(diffs) != 0 {
		t.Fatalf("expected 0 diffs for identical dirs, got %d: %+v", len(diffs), diffs)
	}
}

func TestDiffSkillFiles_NewFile(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello")
	mustWrite(t, filepath.Join(src, "extra.md"), "extra content")
	mustWrite(t, filepath.Join(dst, "SKILL.md"), "# Hello")

	diffs := diffSkillFiles(t, src, dst)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d: %+v", len(diffs), diffs)
	}
	if diffs[0].Action != "add" {
		t.Errorf("expected action 'add', got %q", diffs[0].Action)
	}
	if diffs[0].RelPath != "extra.md" {
		t.Errorf("expected RelPath 'extra.md', got %q", diffs[0].RelPath)
	}
}

func TestDiffSkillFiles_DeletedFile(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello")
	mustWrite(t, filepath.Join(dst, "SKILL.md"), "# Hello")
	mustWrite(t, filepath.Join(dst, "old.md"), "old content")

	diffs := diffSkillFiles(t, src, dst)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d: %+v", len(diffs), diffs)
	}
	if diffs[0].Action != "delete" {
		t.Errorf("expected action 'delete', got %q", diffs[0].Action)
	}
	if diffs[0].RelPath != "old.md" {
		t.Errorf("expected RelPath 'old.md', got %q", diffs[0].RelPath)
	}
}

func TestDiffSkillFiles_ModifiedFile(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello v2")
	mustWrite(t, filepath.Join(dst, "SKILL.md"), "# Hello v1")

	diffs := diffSkillFiles(t, src, dst)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d: %+v", len(diffs), diffs)
	}
	if diffs[0].Action != "modify" {
		t.Errorf("expected action 'modify', got %q", diffs[0].Action)
	}
}

func TestDiffSkillFiles_SrcOnly(t *testing.T) {
	src := t.TempDir()
	mustWrite(t, filepath.Join(src, "a.md"), "aaa")
	mustWrite(t, filepath.Join(src, "b.md"), "bbb")

	diffs := diffSkillFiles(t, src, "/nonexistent_dir_that_does_not_exist")
	if len(diffs) != 2 {
		t.Fatalf("expected 2 diffs, got %d: %+v", len(diffs), diffs)
	}
	for _, d := range diffs {
		if d.Action != "add" {
			t.Errorf("expected action 'add', got %q for %s", d.Action, d.RelPath)
		}
	}
}

func TestDiffSkillFiles_NestedDir(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello")
	mustWrite(t, filepath.Join(dst, "SKILL.md"), "# Hello")

	// Add a nested file only in source
	subDir := filepath.Join(src, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(src, "sub", "extra.md"), "nested content")

	diffs := diffSkillFiles(t, src, dst)
	if len(diffs) != 1 {
		t.Fatalf("expected 1 diff, got %d: %+v", len(diffs), diffs)
	}
	if diffs[0].RelPath != "sub/extra.md" {
		t.Errorf("expected RelPath 'sub/extra.md', got %q", diffs[0].RelPath)
	}
	if diffs[0].Action != "add" {
		t.Errorf("expected action 'add', got %q", diffs[0].Action)
	}
}

func TestCopyChanges_PrefixedNameOnly(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, dir := range []string{src, dst} {
		mustWrite(t, filepath.Join(dir, "SKILL.md"), "---\nname: notes\n---\nbefore\n")
	}
	changes, err := CopyChanges(src, dst, "library-notes", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Path != "SKILL.md" || changes[0].Status != "modified" ||
		!strings.Contains(changes[0].Diff, "+ name: library-notes") {
		t.Fatalf("expected prefixed name change, got %+v", changes)
	}
}

// A link left by merge mode stands for no copy: sync replaces it with a full copy.
func TestCopyChanges_LinkListsEveryFileAsAdded(t *testing.T) {
	src := t.TempDir()
	mustWrite(t, filepath.Join(src, "SKILL.md"), "# Hello")
	dst := filepath.Join(t.TempDir(), "hello")
	if err := os.Symlink(src, dst); err != nil {
		t.Fatal(err)
	}

	changes, err := CopyChanges(src, dst, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Path != "SKILL.md" || changes[0].Status != "added" {
		t.Fatalf("expected SKILL.md added, got %+v", changes)
	}
}

func TestFileCopyChanges(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.md"), filepath.Join(dir, "dst.md")
	mustWrite(t, src, "new\n")

	if got := FileCopyChanges(src, dst, "a.md"); len(got) != 1 || got[0].Status != "added" {
		t.Fatalf("missing copy: want added, got %+v", got)
	}
	mustWrite(t, dst, "old\n")
	if got := FileCopyChanges(src, dst, "a.md"); len(got) != 1 || got[0].Status != "modified" || got[0].Path != "a.md" {
		t.Fatalf("differing copy: want modified a.md, got %+v", got)
	}
	mustWrite(t, dst, "new\n")
	if got := FileCopyChanges(src, dst, "a.md"); len(got) != 0 {
		t.Fatalf("equal copy: want no changes, got %+v", got)
	}
}

func TestDiffFile(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.md"), filepath.Join(dir, "dst.md")
	mustWrite(t, src, "line one\nline two\n")

	// Source only -> add
	diffs, err := DiffFile(src, dst, "team__src.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0].Action != "add" || diffs[0].RelPath != "team__src.md" {
		t.Fatalf("add: got %+v", diffs)
	}

	// Differing content -> modify with Patch reading srcFile/dstFile directly
	mustWrite(t, dst, "line one\nold two\n")
	diffs, err = DiffFile(src, dst, "team__src.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0].Action != "modify" || diffs[0].RelPath != "team__src.md" {
		t.Fatalf("modify: got %+v", diffs)
	}
	patch := diffs[0].Patch("", "")
	if !strings.Contains(patch, "- old two") || !strings.Contains(patch, "+ line two") {
		t.Fatalf("patch missing expected diff lines:\n%s", patch)
	}

	// Identical content -> empty
	mustWrite(t, dst, "line one\nline two\n")
	diffs, err = DiffFile(src, dst, "team__src.md")
	if err != nil || len(diffs) != 0 {
		t.Fatalf("equal: got %+v, err=%v", diffs, err)
	}

	// Destination only -> delete
	diffs, err = DiffFile("", dst, "orphan.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 1 || diffs[0].Action != "delete" || diffs[0].RelPath != "orphan.md" {
		t.Fatalf("delete: got %+v", diffs)
	}
}

func TestDiffFileDoesNotFollowTargetLink(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "agent.md"), filepath.Join(dir, "link.md")
	external := filepath.Join(t.TempDir(), "outside.md")
	mustWrite(t, src, "source")
	mustWrite(t, external, "outside")
	if err := os.Symlink(external, dst); err != nil {
		t.Fatal(err)
	}
	if diffs, err := DiffFile(src, dst, "agent.md"); err != nil || len(diffs) != 0 {
		t.Fatalf("unexpected diff for link: %+v, %v", diffs, err)
	}
}
