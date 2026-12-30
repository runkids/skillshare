package install

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Reading a pipe would block for good.
func TestInstall_PipeInAFolderWithoutRecord(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "demo")
	writeTree(t, dest, map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"})
	if err := syscall.Mkfifo(filepath.Join(dest, "pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	for name, install := range skillInstalls(t, cleanSkill) {
		if err := install(dest, InstallOptions{SourceDir: root}); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("%s: err = %v, want already exists", name, err)
		}
	}
}

func TestInstall_PermissionsOfAFolderWithoutRecord(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "demo")
	writeTree(t, dest, map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"})
	if err := os.Chmod(filepath.Join(dest, "ref"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, install := range skillInstalls(t, cleanSkill) {
		if err := install(dest, InstallOptions{SourceDir: root}); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("%s: err = %v, want already exists", name, err)
		}
	}
}

// A source shared through a setgid folder keeps its group for new skills.
func TestInstall_KeepsTheGroupOfASharedSource(t *testing.T) {
	for name, install := range skillInstalls(t, cleanSkill) {
		root := t.TempDir()
		if err := os.Chmod(root, 0o755|os.ModeSetgid); err != nil {
			t.Skip(err) // a Nix build sandbox forbids the bit
		}
		if err := install(filepath.Join(root, "demo"), InstallOptions{SourceDir: root}); err != nil {
			t.Fatal(err)
		}
		for _, dir := range []string{"demo", "demo/ref"} {
			if info, err := os.Stat(filepath.Join(root, dir)); err != nil || info.Mode()&os.ModeSetgid == 0 {
				t.Errorf("%s: %s = %v, %v, want the setgid bit of the source", name, dir, info.Mode(), err)
			}
		}
	}
}
