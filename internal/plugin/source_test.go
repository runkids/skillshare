package plugin

import (
	"path/filepath"
	"strings"
	"testing"
)

// A folder recorded before its bytecode was left out, from a source that ships __pycache__,
// still matches the digest of the whole folder.
func TestFolderUnchangedAcceptsADigestThatCountedBytecode(t *testing.T) {
	dir := fixture(t)
	writeBytecode(t, dir)
	whole, err := treeDigest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged, err := folderUnchanged(dir, whole, isPycache); err != nil || !unchanged {
		t.Fatal("a digest of the whole folder no longer matches")
	}
}

// markedFolder is a folder whose marker was written after its files, as an install leaves it.
func markedFolder(t *testing.T) (dir, marker string) {
	t.Helper()
	dir = t.TempDir()
	writePluginFile(t, dir, "main.js", "first")
	marker = filepath.Join(t.TempDir(), "marker")
	writePluginFile(t, filepath.Dir(marker), "marker", "{}")
	return dir, marker
}

// What an Agent writes at run time does not crowd out the file the person edited.
func TestEditedDetailNamesTheEditBeforeRuntimeFiles(t *testing.T) {
	dir, marker := markedFolder(t)
	for _, name := range []string{"node_modules/a/index.js", "node_modules/b/index.js", "node_modules/c/index.js", "main.js"} {
		editLater(t, filepath.Join(dir, filepath.FromSlash(name)))
	}
	if got := editedDetail(dir, marker, herdrIgnore); !strings.Contains(got, "changed: main.js") || strings.Contains(got, "node_modules") {
		t.Fatalf("detail = %q", got)
	}
}

// Only a run-time file is newer, so the cause may be a removal or a permission change, or the
// source's own __pycache__ rewritten: the detail keeps both.
func TestEditedDetailKeepsTheRemovalHintBesideRuntimeFiles(t *testing.T) {
	dir, marker := markedFolder(t)
	editLater(t, filepath.Join(dir, "__pycache__", "run.cpython-314.pyc"))
	got := editedDetail(dir, marker, isPycache)
	if !strings.Contains(got, "may have been removed") || !strings.Contains(got, "__pycache__/run.cpython-314.pyc") {
		t.Fatalf("detail = %q", got)
	}
}
