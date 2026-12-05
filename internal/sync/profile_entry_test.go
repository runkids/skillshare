package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirChecksumWithRewrittenName(t *testing.T) {
	root := t.TempDir()
	skill := filepath.Join(root, "source")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo\n---\nbody\n"
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("---\nname: repo-demo\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := DirChecksumWithRewrittenName(skill, "repo-demo", DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	want, err := DirChecksumWithIgnore(target, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("rewritten checksum mismatch: got %s want %s", got, want)
	}
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("---\nname: repo-demo\n---\nedited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := DirChecksumWithIgnore(target, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if changed == got {
		t.Fatal("edited target retained generated checksum")
	}
}
