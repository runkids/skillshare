package plugin

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// materializedSnapshot writes a reviewed snapshot of a local source for the Claude target.
func materializedSnapshot(t *testing.T) (*Service, Binding, string) {
	t.Helper()
	home := t.TempDir()
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	source := fixture(t)
	digest, err := treeDigest(source)
	if err != nil {
		t.Fatal(err)
	}
	b := Binding{ID: "demo@skillshare-abc", Source: source, Plugin: "demo", Digest: digest}
	if _, err := s.materialize(context.Background(), b, "claude"); err != nil {
		t.Fatal(err)
	}
	return s, b, filepath.Join(s.snapshotPath(b, "claude"), "content")
}

// An Agent running a plugin's Python script from the snapshot leaves bytecode beside it.
func writeBytecode(t *testing.T, content string) {
	t.Helper()
	writePluginFile(t, filepath.Join(content, "skills", "demo", "__pycache__"), "run.cpython-314.pyc", "bytecode")
}

func TestSnapshotWithPythonBytecodeStaysOwned(t *testing.T) {
	s, b, content := materializedSnapshot(t)
	writeBytecode(t, content)
	if !s.ownedSnapshot(b, "claude") {
		t.Fatal("bytecode Python wrote at run time was read as an edit to the snapshot")
	}
}

func TestSnapshotWithPythonBytecodeSyncsAnUpdate(t *testing.T) {
	s, b, content := materializedSnapshot(t)
	writeBytecode(t, content)
	writePluginFile(t, filepath.Join(b.Source, "skills", "demo"), "SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
	digest, err := treeDigest(b.Source)
	if err != nil {
		t.Fatal(err)
	}
	b.Digest = digest
	if _, err := s.materialize(context.Background(), b, "claude"); err != nil {
		t.Fatalf("update refused over run-time bytecode: %v", err)
	}
}

// The refusal names the folder and the file, so a report says what to look at.
func TestSnapshotWithAnEditedFileIsRefused(t *testing.T) {
	s, b, content := materializedSnapshot(t)
	editLater(t, filepath.Join(content, "skills", "demo", "SKILL.md"))
	_, err := s.materialize(context.Background(), b, "claude")
	if err == nil || !strings.Contains(err.Error(), content) || !strings.Contains(err.Error(), "skills/demo/SKILL.md") {
		t.Fatalf("refusal does not say what changed: %v", err)
	}
}

// A file the snapshot digest cannot read is reported as itself, not as an edit.
func TestSnapshotWithASpecialFileSaysSo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX FIFO")
	}
	s, b, content := materializedSnapshot(t)
	if err := exec.Command("mkfifo", filepath.Join(content, "pipe")).Run(); err != nil {
		t.Fatal(err)
	}
	_, err := s.materialize(context.Background(), b, "claude")
	if err == nil || !strings.Contains(err.Error(), "unsupported special file") {
		t.Fatalf("special file reported as: %v", err)
	}
}

// editLater edits a file and dates it after the copy, as a later edit would be.
func editLater(t *testing.T, file string) {
	t.Helper()
	writePluginFile(t, filepath.Dir(file), filepath.Base(file), "edited")
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(file, later, later); err != nil {
		t.Fatal(err)
	}
}
