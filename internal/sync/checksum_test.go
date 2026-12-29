package sync

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDirChecksum_Deterministic(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("world"), 0644)

	c1, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Errorf("checksums not deterministic: %q vs %q", c1, c2)
	}
	if len(c1) != 64 {
		t.Errorf("expected 64-char hex SHA256, got len=%d", len(c1))
	}
}

func TestDirChecksum_StableEncoding(t *testing.T) {
	dir := t.TempDir()
	files := map[string][]byte{
		"a.bin":                          {0x00, 0xff, 'x'},
		filepath.Join("nested", "b.txt"): []byte("text\x00value"),
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatal(err)
		}
	}

	checksum, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	const want = "3127884dfc609a08274125e9473a307c9023d09ea67030be548a4235a32efdbd"
	if checksum != want {
		t.Fatalf("unexpected checksum encoding: got %q, want %q", checksum, want)
	}
}

func TestDirChecksum_DifferentContent(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	os.WriteFile(filepath.Join(dir1, "file.txt"), []byte("content-a"), 0644)
	os.WriteFile(filepath.Join(dir2, "file.txt"), []byte("content-b"), 0644)

	c1, err := DirChecksum(dir1)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := DirChecksum(dir2)
	if err != nil {
		t.Fatal(err)
	}
	if c1 == c2 {
		t.Error("different content should produce different checksums")
	}
}

func TestDirChecksum_SkipsGit(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("main"), 0644)
	os.MkdirAll(filepath.Join(dir, ".git"), 0755)
	os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main"), 0644)

	// Checksum without .git
	dirClean := t.TempDir()
	os.WriteFile(filepath.Join(dirClean, "file.txt"), []byte("main"), 0644)

	c1, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := DirChecksum(dirClean)
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Error("checksum should be the same when .git is ignored")
	}
}

func TestDirChecksumWithIgnore_SkipsIgnoredArtifacts(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("main"), 0644)
	os.MkdirAll(filepath.Join(dir, "scripts", "__pycache__"), 0755)
	os.WriteFile(filepath.Join(dir, "scripts", "__pycache__", "tool.pyc"), []byte("v1"), 0644)

	c1, err := DirChecksumWithIgnore(dir, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}

	os.WriteFile(filepath.Join(dir, "scripts", "__pycache__", "tool.pyc"), []byte("v2"), 0644)
	c2, err := DirChecksumWithIgnore(dir, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Error("ignored artifact changes should not change checksum")
	}
}

func TestDirChecksumWithIgnore_NegationReincludesFileUnderIgnoredDir(t *testing.T) {
	dir := t.TempDir()
	writeIgnoreTestFiles(t, dir, map[string]string{
		"SKILL.md":     "# A",
		"docs/keep.md": "v1",
		"tmp/note.txt": "v1",
	})
	// "!*.md" is unanchored, so the walk must enter tmp/ as well as docs/.
	patterns := EffectiveFileIgnorePatterns([]string{"docs/", "tmp/", "!*.md"})

	c1, err := DirChecksumWithIgnore(dir, patterns)
	if err != nil {
		t.Fatal(err)
	}
	writeIgnoreTestFiles(t, dir, map[string]string{"tmp/note.txt": "v2"})
	c2, err := DirChecksumWithIgnore(dir, patterns)
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Error("changing an ignored file should not change the checksum")
	}
	writeIgnoreTestFiles(t, dir, map[string]string{"docs/keep.md": "v2"})
	c3, err := DirChecksumWithIgnore(dir, patterns)
	if err != nil {
		t.Fatal(err)
	}
	if c2 == c3 {
		t.Error("changing a re-included file should change the checksum")
	}
}

func TestDirChecksum_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	c, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c == "" {
		t.Error("expected non-empty checksum for empty dir")
	}
}

func TestDirChecksum_NestedFiles(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(sub, 0755)
	os.WriteFile(filepath.Join(dir, "root.txt"), []byte("root"), 0644)
	os.WriteFile(filepath.Join(sub, "nested.txt"), []byte("nested"), 0644)

	c, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c == "" {
		t.Error("expected non-empty checksum for dir with nested files")
	}

	// Changing nested file should change checksum
	os.WriteFile(filepath.Join(sub, "nested.txt"), []byte("changed"), 0644)
	c2, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c == c2 {
		t.Error("changing nested file should change checksum")
	}
}

func TestDirChecksum_SymlinkDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior differs on Windows")
	}

	dir := t.TempDir()
	realA := filepath.Join(dir, "real-a")
	realB := filepath.Join(dir, "real-b")
	os.MkdirAll(realA, 0755)
	os.MkdirAll(realB, 0755)
	os.WriteFile(filepath.Join(realA, "data.txt"), []byte("A"), 0644)
	os.WriteFile(filepath.Join(realB, "data.txt"), []byte("B"), 0644)

	linkPath := filepath.Join(dir, "data")
	if err := os.Symlink("real-a", linkPath); err != nil {
		t.Skipf("symlink not supported in this environment: %v", err)
	}

	c1, err := DirChecksum(dir)
	if err != nil {
		t.Fatalf("checksum should support symlinked directories: %v", err)
	}

	if err := os.Remove(linkPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real-b", linkPath); err != nil {
		t.Fatal(err)
	}

	c2, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c1 == c2 {
		t.Error("changing symlinked directory content should change checksum")
	}
}

// --- DirStampWithIgnore tests ---

// Every change that alters the copy must alter the stamp, also when SKILL.md
// stays the newest file (issue 1431).
func TestDirStamp_ChangesWithTheFiles(t *testing.T) {
	older := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC)
	write := func(t *testing.T, path, body string, mtime time.Time) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
	patterns := EffectiveFileIgnorePatterns([]string{"docs/", "!docs/keep.md"})
	for name, tc := range map[string]struct {
		change  func(t *testing.T, dir string)
		changed bool
	}{
		"nothing": {func(*testing.T, string) {}, false},
		"deleted file": {func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "references", "guide.md")); err != nil {
				t.Fatal(err)
			}
		}, true},
		"renamed file": {func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, "references", "guide.md"), filepath.Join(dir, "references", "new.md")); err != nil {
				t.Fatal(err)
			}
		}, true},
		"added older file": {func(t *testing.T, dir string) { write(t, filepath.Join(dir, "extra.md"), "x", older) }, true},
		"replaced by older": {func(t *testing.T, dir string) {
			write(t, filepath.Join(dir, "references", "guide.md"), "guide", older.Add(-time.Hour))
		}, true},
		"other size": {func(t *testing.T, dir string) {
			write(t, filepath.Join(dir, "references", "guide.md"), "longer guide", older)
		}, true},
		"re-included file":   {func(t *testing.T, dir string) { write(t, filepath.Join(dir, "docs", "keep.md"), "keep", newer) }, true},
		"ignored file":       {func(t *testing.T, dir string) { write(t, filepath.Join(dir, "docs", "drop.md"), "drop", newer) }, false},
		"ignored by default": {func(t *testing.T, dir string) { write(t, filepath.Join(dir, "__pycache__", "a.pyc"), "x", newer) }, false},
		"git internals":      {func(t *testing.T, dir string) { write(t, filepath.Join(dir, ".git", "HEAD"), "ref", newer) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "SKILL.md"), "# A", newer)
			write(t, filepath.Join(dir, "references", "guide.md"), "guide", older)
			before, err := DirStampWithIgnore(dir, patterns)
			if err != nil || before <= 0 {
				t.Fatalf("stamp = %d, %v; want a positive one", before, err)
			}
			tc.change(t, dir)
			after, err := DirStampWithIgnore(dir, patterns)
			if err != nil {
				t.Fatal(err)
			}
			if (after != before) != tc.changed {
				t.Errorf("stamp %d → %d, want changed = %v", before, after, tc.changed)
			}
		})
	}
}

func TestDirStamp_EmptyDirHasNone(t *testing.T) {
	if stamp, err := DirStampWithIgnore(t.TempDir(), nil); err != nil || stamp != 0 {
		t.Errorf("stamp = %d, %v; want 0", stamp, err)
	}
}

// A pre-upgrade stamp has no mode information. It must not hide a chmod -x
// made before the first sync with the new binary.
func TestDirStamp_LegacyExecutableRemoved(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no executable bit")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "run.sh")
	if err := os.WriteFile(path, []byte("run"), 0755); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("run.sh\x00%d\x00%d\x00", info.Size(), info.ModTime().UnixNano())))
	old := int64(binary.BigEndian.Uint64(sum[:])>>1) | 1
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if stamp, err := DirStampWithIgnore(dir, nil); err != nil || stamp == old {
		t.Fatalf("stamp %d still matches legacy stamp %d or failed: %v", stamp, old, err)
	}
}
