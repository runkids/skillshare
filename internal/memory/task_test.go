package memory

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestTaskBrief(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"INDEX.md":     "# Index\n\n## Pinned\n保留",
		"ui/search.md": "# Dashboard\n\n## 搜尋\n避免重複渲染。\n",
		"other.md":     "# 搜尋\n舊資料。",
		"old.md":       "---\nstatus: deprecated\nsuperseded_by: other.md\n---\n",
		"archive.md":   archivedText("2026-01-01", "obsolete", "# History\n"),
	})
	hits, err := recallHits(root, "Dashboard 搜尋，", 5, History{})
	if err != nil || len(hits) == 0 || hits[0].Heading != "搜尋" || hits[0].Path != "ui/search.md" || hits[0].Partial {
		t.Errorf("topic: %+v %v", hits, err)
	}
	hits, err = recallHits(root, "Dashboard 修正搜尋渲染問題", 1, History{})
	if err != nil || len(hits) != 1 || hits[0].Heading != "搜尋" || !hits[0].Partial {
		t.Errorf("mixed task: %+v %v", hits, err)
	}
	b, err := Brief(root, "", "修正搜尋渲染問題", 70, false)
	if err != nil || !strings.Contains(b.Text, "避免重複渲染") || utf8.RuneCountInString(b.Text) > 70 {
		t.Errorf("task: %+v %v", b, err)
	}
	if b.Used != utf8.RuneCountInString(b.Text) || b.Budget != 70 || b.Superseded != 1 || b.Archived != 1 {
		t.Errorf("preview: %+v", b)
	}
	if len(b.Sections) < 2 || b.Sections[1].Topic != "ui / Dashboard / 搜尋" || len(b.Sections[1].Matched) < 2 {
		t.Errorf("match reasons: %+v", b.Sections)
	}
}

func TestWatchSources(t *testing.T) {
	project := t.TempDir()
	root := recallCorpus(t, map[string]string{
		"guide.md":   "---\nsources:\n  - resource: cited.md\nx-skillshare-watch:\n  - README.md#Build\n  - README.md#Gone\n  - absent.json\n  - binary.md#Build\n  - ../secret.md\n  - link.md#Build\n---\n# Guide\n> Watch: quote.md\n\n[Link](linked.md)\n",
		"old.md":     "---\nstatus: deprecated\nsuperseded_by: guide.md\nx-skillshare-watch: missing.md\n---\n",
		"history.md": "---\nstatus: deprecated\nx-skillshare-archived-at: 2025-01-01\nx-skillshare-watch: retired.md\n---\n",
	})
	file := filepath.Join(project, "README.md")
	if err := os.WriteFile(file, []byte("# Build\n~~~\n# Gone\n~~~\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "binary.md"), []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(project, "link.md")); err != nil {
		t.Log(err)
	}
	for _, delta := range []time.Duration{-time.Hour, time.Hour} {
		at := time.Now().Add(delta)
		if err := os.Chtimes(file, at, at); err != nil {
			t.Fatal(err)
		}
		for _, scope := range []string{"", project} {
			findings, err := Doctor(root, scope)
			if err != nil {
				t.Fatal(err)
			}
			type issue struct{ code, reason string }
			got := map[string]issue{}
			for _, f := range findings {
				if strings.HasPrefix(f.Code, "source_") {
					got[f.Target] = issue{f.Code, f.Reason}
					if f.Reason == "file_unavailable" && !strings.Contains(f.Detail, f.Target) {
						t.Errorf("missing watch target %q in %q", f.Target, f.Detail)
					}
				}
			}
			want := map[string]issue{}
			if scope != "" {
				want["README.md#Gone"] = issue{"source_missing", "heading_missing"}
				for _, target := range []string{"absent.json", "binary.md#Build", "link.md#Build"} {
					want[target] = issue{"source_missing", "file_unavailable"}
				}
				if delta > 0 {
					want["README.md#Build"] = issue{"source_changed", ""}
				}
			}
			if !maps.Equal(got, want) {
				t.Errorf("scope %q date %v got %v want %v", scope, delta, got, want)
			}
		}
	}
}

func TestBriefSkipsNavigationAndMetadata(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"INDEX.md": "# Index",
		"guide.md": "---\nx-skillshare-watch: README.md#Dashboard\n---\n# Dashboard\n\n## Search\nCheck rendering.\n\n## Layout\nCheck width.\n",
	})
	b, err := Brief(root, "", "Dashboard rendering", 2000, false)
	if err != nil || strings.Contains(b.Text, "watch") || strings.Contains(b.Text, "Layout") || strings.Contains(b.Text, "4-4 Dashboard") || !strings.Contains(b.Text, "Check rendering.") {
		t.Fatalf("brief: %s %v", b.Text, err)
	}
}
