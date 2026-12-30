package memory

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDoctorAndBrief(t *testing.T) {
	root := t.TempDir()
	save := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("INDEX.md", "## Pinned\n先確認分支。\n## Notes\n- [A](a.md)\n- [missing](gone.md)\n\n~~~\n[x](fake.md)\n~~~")
	lesson := strings.Repeat("check logs ", 9)
	save("a.md", "# Build\n"+lesson)
	save("b.md", "# Duplicate\n- a checklist\n\n"+lesson)
	save("invalid.md", string([]byte{255}))
	save("old.md", "# Earlier\n> Superseded by [Latest](a.md)\n")
	save("bad.md", "> Superseded by [Missing](missing.md)\n")
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, f := range findings {
		codes[f.Code]++
		if f.Code == "duplicate" && strings.Join(f.Paths, ",") != "a.md,b.md" {
			t.Fatalf("duplicate: %+v", f)
		}
		if f.Code == "broken_link" && (f.Path != "INDEX.md" || f.Target != "gone.md") {
			t.Fatalf("link: %+v", f)
		}
	}
	if codes["broken_link"] != 1 || codes["duplicate"] != 1 || codes["unreadable"] != 1 || codes["replacement"] != 1 || codes["unindexed"] != 2 {
		t.Fatalf("%+v", findings)
	}
	b, err := Brief(root, "", "logs", 150, false)
	if err != nil || !strings.Contains(b.Text, "先確認分支。") || !strings.Contains(b.Text, "a.md") || !b.Truncated || utf8.RuneCountInString(b.Text) > 150 {
		t.Fatalf("%+v %v", b, err)
	}
	if _, err = Brief(root, "", "", 3, false); err == nil {
		t.Fatal("oversized pins")
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if _, err = Brief(root, "", "", 100, true); err != nil {
		t.Fatal(err)
	}
	save("INDEX.md", "[old](old.md) [missing](gone.md)")
	b, err = Brief(root, "", "missing", 200, false)
	if err != nil || !strings.Contains(b.Text, "a.md") || strings.Contains(b.Text, "old.md") || strings.Contains(b.Text, "gone.md") {
		t.Fatalf("obsolete link: %+v %v", b, err)
	}
}

func TestDoctorMissingIndex(t *testing.T) {
	root := t.TempDir()
	if _, err := Write(root, "note.md", "hello", ""); err != nil {
		t.Fatal(err)
	}
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 1 || findings[0].Code != "index_error" {
		t.Fatalf("%+v %v", findings, err)
	}
}

func TestBriefNestedPins(t *testing.T) {
	root := recallCorpus(t, map[string]string{"INDEX.md": "## Pinned\n### Release\nReview changes first.\n## Notes\nOther text."})
	b, err := Brief(root, "", "", 100, false)
	if err != nil || !strings.Contains(b.Text, "Review changes first.") || strings.Contains(b.Text, "Other text.") {
		t.Fatalf("%+v %v", b, err)
	}
	if _, err := Brief(root, "", "", 10, false); err == nil {
		t.Fatal("omitted nested pin")
	}
}

func TestRecallBlankReplacement(t *testing.T) {
	root := recallCorpus(t, map[string]string{"old.md": "# Legacy\n> Superseded by [new](new.md)", "new.md": " \n"})
	hits, err := Recall(root, "legacy", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Path != "old.md" || hits[0].Warning == "" || hits[0].Start != 1 {
		t.Fatalf("%+v %v", hits, err)
	}
}

func TestDoctorDuplicateLocations(t *testing.T) {
	body := strings.Repeat("shared text ", 8)
	root := recallCorpus(t, map[string]string{"INDEX.md": "[A](a.md) [B](b.md)", "a.md": "# A\n" + body + "\n\n" + body, "b.md": "# B\n" + strings.Replace(body, " ", "\n", 1)})
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 1 || findings[0].Code != "duplicate" {
		t.Fatalf("%+v %v", findings, err)
	}
	f := findings[0]
	want := []PassageLocation{{"a.md", 2, 2}, {"a.md", 4, 4}, {"b.md", 2, 3}}
	if !slices.Equal(f.Locations, want) || !slices.Equal(f.Paths, []string{"a.md", "b.md"}) {
		t.Fatalf("%+v", f)
	}
}
