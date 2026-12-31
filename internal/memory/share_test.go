package memory

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSensitiveNotesStayOutOfSharedContext(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"index.md":        "# Index\n\n## Pinned\nmustard " + fakeToken + "\n",
		"old.md":          "# mustard " + fakeToken + "\n[link](ok.md)\n",
		fakeToken + ".md": "# mustard\n",
		"ok.md":           "# mustard\n\npublic\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, all := range []bool{false, true} {
		hits, err := Recall(root, "mustard", 10, History{Skipped: all, Archived: all, Superseded: all, Related: true})
		if err != nil || hits.Skipped["sensitive"] != 3 || len(hits.Hits) != 1 || hits.Hits[0].Path != "ok.md" {
			t.Errorf("recall skipped=%v, hits=%d, err=%v", hits.Skipped, len(hits.Hits), err)
		}
		b, err := TaskBrief(root, "", "mustard", 2000, false, BriefOptions{Compact: all, Related: true})
		if err != nil || b.Skipped["sensitive"] != 3 || len(b.Sections) != 1 || b.Sections[0].Path != "ok.md" {
			t.Errorf("brief skipped=%v, sections=%d, err=%v", b.Skipped, len(b.Sections), err)
		}
	}
	if _, err := Recall(root, fakeToken, 10, History{}); !errors.Is(err, ErrSecret) {
		t.Errorf("query: %v", err)
	}
	if _, err := Brief(root, "", fakeToken, 2000, false); !errors.Is(err, ErrSecret) {
		t.Errorf("task: %v", err)
	}
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, f := range findings {
		if f.Code == "unindexed" {
			t.Error("do not offer repairs to a sensitive index")
		}
		if f.Code == "sensitive_note" {
			count++
		}
	}
	if count != 3 {
		t.Errorf("sensitive findings: %d", count)
	}
	graph, err := ReadGraph(root)
	if err != nil || len(graph.Links) != 0 {
		t.Errorf("graph: %d %v", len(graph.Links), err)
	}
	notes, all, err := ListWithReplacements(root, "")
	if err != nil {
		t.Fatal(err)
	}
	overview, err := Recent(root)
	if err != nil {
		t.Fatal(err)
	}
	report, err := Recap(root, "", 7, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal([]any{notes, all, graph, findings, overview, report})
	if err != nil || strings.Contains(string(data), fakeToken) {
		t.Fatal("metadata leak")
	}
}

func TestLegacyReplacementOnlyWarns(t *testing.T) {
	root := recallCorpus(t, map[string]string{"before.md": "# Before\n\n> Superseded by [after](after.md)\n\nmustard\n", "after.md": "# After\n\n~~~\n> Superseded by [before](before.md)\n~~~\n"})
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, f := range findings {
		if f.Code == "legacy_replacement" {
			count++
			if f.Path != "before.md" || f.Target != "" || f.Start != 3 || f.End != 3 {
				t.Fatal(f)
			}
		}
	}
	if count != 1 {
		t.Errorf("legacy findings: %d", count)
	}
	hits, err := Recall(root, "mustard", 10, History{})
	if err != nil || len(hits.Hits) != 1 || hits.Hits[0].Path != "before.md" {
		t.Fatal("legacy quote changed routing")
	}
}

func TestGlobalRestoreRecognizesExternalNotebook(t *testing.T) {
	home, _ := secretHome(t)
	root := filepath.Join(home, "external", "memory")
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "fixture.md")
	if err := CheckBackupRestore("", file, []byte(fakeToken)); !errors.Is(err, ErrSecretBackup) {
		t.Errorf("unsafe global preview: %v", err)
	}
	if _, err := Write(root, "fixture.md", "# Clean\n", ""); err != nil {
		t.Fatal(err)
	}
	if err := CheckBackupRestore(root, file, []byte("# Safe")); err != nil {
		t.Error(err)
	}
}
