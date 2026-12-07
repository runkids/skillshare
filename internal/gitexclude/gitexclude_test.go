package gitexclude

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	testutil.RunGit(t, dir, "init", "-q")
	return dir
}

func write(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func status(t *testing.T, dir string) string {
	t.Helper()
	return testutil.RunGit(t, dir, "status", "--porcelain", "--untracked-files=all")
}

// A pattern matches its own path, even one Git would read as a glob, and no other.
func TestPatternMatchesExactlyItsPath(t *testing.T) {
	repo := newRepo(t)
	names := []string{"a[1].md", "star*.md", "q?.md", `back\slash.md`, "trailing "}
	if runtime.GOOS == "windows" {
		names = []string{"a[1].md"}
	}
	var lines []string
	for _, n := range names {
		write(t, filepath.Join(repo, "d", n))
		lines = append(lines, Pattern("", "d/"+n))
	}
	write(t, filepath.Join(repo, "d", "a1.md"))
	write(t, filepath.Join(repo, "d", "starX.md"))
	file, _, err := Locate(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeBlock(file, "k", lines, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	want := "?? d/a1.md\n?? d/starX.md"
	if got := status(t, repo); got != want {
		t.Fatalf("git status = %q, want %q", got, want)
	}
}

// A pattern without a trailing slash also matches a link, as merge mode makes.
func TestPatternMatchesLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	repo := newRepo(t)
	if err := os.MkdirAll(filepath.Join(repo, ".claude", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(repo, ".claude", "skills", "pdf")); err != nil {
		t.Fatal(err)
	}
	file, _, _ := Locate(repo)
	if _, err := writeBlock(file, "k", []string{Pattern("", ".claude/skills/pdf")}, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if got := status(t, repo); got != "" {
		t.Fatalf("git status = %q, want clean", got)
	}
}

// A project in a subfolder is anchored from the top of the checkout, and a
// linked worktree writes the main checkout's file.
func TestLocate(t *testing.T) {
	repo := newRepo(t)
	sub := filepath.Join(repo, "apps", "web")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	file, prefix, err := Locate(sub)
	if err != nil {
		t.Fatal(err)
	}
	if prefix != "apps/web/" {
		t.Errorf("prefix = %q, want apps/web/", prefix)
	}
	got, _ := filepath.EvalSymlinks(filepath.Dir(file))
	want, _ := filepath.EvalSymlinks(filepath.Join(repo, ".git", "info"))
	if got != want || filepath.Base(file) != "exclude" {
		t.Errorf("file = %s, want %s/exclude", file, want)
	}

	testutil.ConfigureGitUser(t, repo)
	testutil.RunGit(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	wt := filepath.Join(t.TempDir(), "wt")
	testutil.RunGit(t, repo, "worktree", "add", "-q", wt)
	wtFile, _, err := Locate(wt)
	if err != nil {
		t.Fatal(err)
	}
	mainFile, _, _ := Locate(repo)
	a, _ := filepath.EvalSymlinks(filepath.Dir(wtFile))
	b, _ := filepath.EvalSymlinks(filepath.Dir(mainFile))
	if a != b || filepath.Base(wtFile) != "exclude" {
		t.Errorf("worktree file = %s, main file = %s", wtFile, mainFile)
	}

	if _, _, err := Locate(t.TempDir()); err != ErrNotCheckout {
		t.Errorf("outside a checkout: err = %v, want ErrNotCheckout", err)
	}
}

func TestTracked(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo, "AGENTS.md"))
	write(t, filepath.Join(repo, ".claude", "skills", "team", "SKILL.md"))
	testutil.RunGit(t, repo, "add", ".")
	got, err := Tracked(repo, []string{"AGENTS.md", ".claude/skills/team", ".claude/skills/pdf", "AGENTS"})
	if err != nil {
		t.Fatal(err)
	}
	if !got["AGENTS.md"] || !got[".claude/skills/team"] || got[".claude/skills/pdf"] || got["AGENTS"] {
		t.Fatalf("tracked = %v", got)
	}
}

// A block is replaced whole and leaves the user's lines and other projects'
// blocks; an empty block, or one keep rejects, is removed.
func TestWriteBlock(t *testing.T) {
	file := filepath.Join(t.TempDir(), "info", "exclude")
	keepAll := func(string) bool { return true }
	steps := []struct {
		key   string
		lines []string
		keep  func(string) bool
		want  string
	}{
		{"/a", []string{"/x"}, keepAll, beginMarker + "/a\n/x\n" + endMarker + "/a\n"},
		{"/b", []string{"/y"}, keepAll, beginMarker + "/a\n/x\n" + endMarker + "/a\n\n" + beginMarker + "/b\n/y\n" + endMarker + "/b\n"},
		{"/a", []string{"/z"}, keepAll, beginMarker + "/b\n/y\n" + endMarker + "/b\n\n" + beginMarker + "/a\n/z\n" + endMarker + "/a\n"},
		{"/a", nil, func(k string) bool { return k != "/b" }, ""},
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("# user\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, s := range steps {
		if _, err := writeBlock(file, s.key, s.lines, s.keep); err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(file)
		want := "# user\n*.log\n"
		if s.want != "" {
			want += "\n" + s.want
		}
		if string(data) != want {
			t.Fatalf("step %d:\n%s\nwant:\n%s", i, data, want)
		}
	}
	changed, err := writeBlock(file, "/a", nil, keepAll)
	if err != nil || changed {
		t.Fatalf("unchanged write: changed=%v err=%v", changed, err)
	}
}

// With no block to add or drop, the user's file is left byte for byte, even
// with CRLF endings, trailing blank lines and no final newline.
func TestWriteBlockLeavesAFileWithoutBlocks(t *testing.T) {
	file := filepath.Join(t.TempDir(), "exclude")
	original := "# user\r\n*.log\r\n\r\n\r\nbuild"
	if err := os.WriteFile(file, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := writeBlock(file, "/a", nil, func(string) bool { return true })
	if err != nil || changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if data, _ := os.ReadFile(file); string(data) != original {
		t.Fatalf("file rewritten: %q", data)
	}
}

// A symlinked info/exclude (into a dotfiles repo, say) stays a link; the
// block is written into the file it points at.
func TestWriteBlockWritesThroughALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles-exclude")
	if err := os.WriteFile(real, []byte("*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "exclude")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if _, err := writeBlock(link, "/a", []string{"/x"}, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link replaced: %v %v", info, err)
	}
	if data, _ := os.ReadFile(real); string(data) != "*.log\n\n"+beginMarker+"/a\n/x\n"+endMarker+"/a\n" {
		t.Fatalf("target = %q", data)
	}
}

// Removing a project whose folder is gone still clears its block.
func TestClearMissingFolder(t *testing.T) {
	repo := newRepo(t)
	sub := filepath.Join(repo, "apps", "gone")
	file, _, err := Locate(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeBlock(file, blockKey(sub), []string{"/apps/gone/x"}, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := Clear(sub); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(file); strings.Contains(string(data), beginMarker) {
		t.Fatalf("block left:\n%s", data)
	}
}

// Many paths do not overflow the command line.
func TestTrackedManyPaths(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo, "keep.md"))
	testutil.RunGit(t, repo, "add", ".")
	rels := []string{"keep.md"}
	for i := range 3000 {
		rels = append(rels, fmt.Sprintf(".claude/skills/some-rather-long-skill-name-%04d", i))
	}
	got, err := Tracked(repo, rels)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["keep.md"] {
		t.Fatalf("tracked = %v", got)
	}
}

func TestClearOutsideCheckout(t *testing.T) {
	if err := Clear(t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
