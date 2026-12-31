package memory

import (
	"errors"
	"strings"
	"testing"
)

func TestIndexAssistancePreservesCustomContentAndChecksVersion(t *testing.T) {
	root := t.TempDir()
	index, err := Write(root, "INDEX.md", "# My custom index\n\nKeep this exact text.\n\n[Missing](wiki/missing.md)\n\n```md\n[Example](fake.md)\n```\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Write(root, "wiki/my note.md", "# Storage [decision]\n", ""); err != nil {
		t.Fatal(err)
	}
	status := InspectIndex(root, mustList(t, root))
	if len(status.Unindexed) != 1 || status.Unindexed[0] != "wiki/my note.md" || len(status.BrokenLinks) != 1 || status.BrokenLinks[0] != "wiki/missing.md" {
		t.Fatalf("index status: %+v", status)
	}
	if _, err := LinkFromIndex(root, "wiki/my note.md", "stale", ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale index: %v", err)
	}
	updated, err := LinkFromIndex(root, "wiki/my note.md", index.Version, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(updated.Content, index.Content) || !strings.Contains(updated.Content, "wiki/my%20note.md") {
		t.Fatalf("custom index changed: %s", updated.Content)
	}
	status = InspectIndex(root, mustList(t, root))
	if len(status.Unindexed) != 0 {
		t.Fatalf("link not recognized: %+v", status)
	}
	unchanged, err := LinkFromIndex(root, "wiki/my note.md", updated.Version, "")
	if err != nil || unchanged.Content != updated.Content {
		t.Fatalf("duplicate link: %+v %v", unchanged, err)
	}
}

func mustList(t *testing.T, root string) []Note {
	t.Helper()
	notes, err := List(root, "")
	if err != nil {
		t.Fatal(err)
	}
	return notes
}

// Where the format is not declared, an index below the root can be a note of the user's own.
func TestIndexStatusNamesFolderIndexesAndTheLog(t *testing.T) {
	notes := map[string]string{"ops/INDEX.md": "# Ops\n", "ops/deep/index.md": "# Deep\n", "ops/a.md": "# A\n"}
	notes["index.md"] = "---\nokf_version: \"0.3\"\nx-skillshare-log: true\n---\n# Notes\n"
	root := recallCorpus(t, notes)
	status := InspectIndex(root, mustList(t, root))
	if strings.Join(status.Folders, " ") != "ops/INDEX.md ops/deep/index.md" || !status.Log {
		t.Errorf("declared: %+v", status)
	}
	notes["index.md"] = "# Notes\n"
	root = recallCorpus(t, notes)
	if status = InspectIndex(root, mustList(t, root)); status.Folders != nil || status.Log {
		t.Errorf("undeclared: %+v", status)
	}
}
