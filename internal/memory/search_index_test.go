package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestIncrementalSearch(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := notesIn(t, map[string]string{"index.md": "---\nokf_version: \"0.3\"\n---\n[nav](a.md)", "a.md": "# 發版\n[ops](ops/b.md) [d](draft.md) [old](old.md) [x](https://example.org/x.md)\n\n`[code](code.md)`", "ops/b.md": "# Metrics\n[c](../c.md)", "z.md": "[see](a.md#title)", "c.md": "two hops", "code.md": "# Ignore", "draft.md": "---\nstatus: draft\n---\n# Draft", "old.md": archivedText("2026-03-01", "retired", "# old")})
	search := func() Results {
		r, err := Recall(root, "發版", 8, History{Related: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	a := search()
	if !reflect.DeepEqual(paths(a.Hits), []string{"a.md", "ops/b.md", "z.md"}) || a.Hits[2].Relation != "backlink" {
		t.Fatalf("%+v", a)
	}
	before := recentSearch.Load()
	f := filepath.Join(root, "ops/b.md")
	info, _ := os.Stat(f)
	if err := os.WriteFile(f, []byte("# Changed\n[c](../c.md)"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(f, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	b := search()
	after := recentSearch.Load()
	if b.Hits[1].Heading != "Changed" || a.Hits[1].Version == b.Hits[1].Version || before.docs["z.md"] != after.docs["z.md"] {
		t.Fatalf("reuse %+v", b)
	}
	if err := os.Rename(f, filepath.Join(root, "gone.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "z.md")); err != nil {
		t.Fatal(err)
	}
	if got := paths(search().Hits); !reflect.DeepEqual(got, []string{"a.md"}) {
		t.Fatal(got)
	}
	if err := os.Symlink(filepath.Join(root, "gone.md"), f); err == nil && len(search().Hits) != 1 {
		t.Error("followed symlink")
	}
}

func TestSearchSignatures(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{"a.md": "---\ntags: [\"\\u0061rtifact\"]\n---\n# Hello\nCafé Доставка 測試筆記 デプロイ 배포 ค้นหา\n"}
	for i := range 260 {
		files[fmt.Sprintf("f%03d.md", i)] = "# Nothing\nSecret example."
	}
	root := notesIn(t, files)
	queries := []string{"artifact", "CAFÉ", "Дос", "檢查測試筆記內容", "デプロイを確認して", "배포를", "ค้นหาข้อมูล", "a.md", "fé", "l"}
	for _, q := range queries {
		got, err := Recall(root, q, 10, History{})
		if err != nil || len(got.Hits) == 0 || got.Hits[0].Path != "a.md" {
			t.Fatalf("%s: %+v %v", q, got, err)
		}
		recentSearch.Store(nil)
	}
	p := signaturePath(root)
	raw, err := os.ReadFile(p)
	if err != nil || strings.Contains(string(raw), "example") || strings.Contains(string(raw), "f050.md") {
		t.Fatalf("cache %v", err)
	}
	if err = os.WriteFile(p, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := Recall(root, "Café", 1, History{})
	if err != nil || len(r.Hits) != 1 || len(loadSignatures(root)) == 0 {
		t.Fatal("could not reconstruct")
	}
}

func TestSearchMatchesUnfilteredRanking(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	files := map[string]string{
		"one.md":   "# QA\nCafé\n## Builds\n> Keywords: shipping\n\n測試",
		"two.md":   "# Release\nship\n## Build\nship\n## Release\nship",
		"again.md": "[run](two.md)\n## Поставка\nготово",
		"test.md":  "---\ndescription: '中文'\n---\n# Docker\n배포 ค้นหา",
	}
	for i := range 80 {
		files[fmt.Sprintf("ops/%03d.md", i)] = strings.Repeat("## Release\nship\n", 1+i%4)
	}
	root := notesIn(t, files)
	for _, q := range []string{"Release", "ship", "shipping", "測試內容", "Cafeé Café", "Ops", "Поставка", "배포를", "ค้นหาข้อมูล", "中文", "again.md", "build release"} {
		task := parseTask(q)
		idx := newSearchIndex(root, task)
		idx.probes = nil
		lib, err := idx.library()
		if err != nil {
			t.Fatal(err)
		}
		all, err := searchCatalog(idx, task, lib, searchOptions{limit: 1000})
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []int{1, 3, 20, 50} {
			res, err := Recall(root, q, k, History{})
			if err != nil || !reflect.DeepEqual(res.Hits, all.hits[:min(len(all.hits), k)]) {
				t.Fatalf("query=%q limit=%d err=%v", q, k, err)
			}
		}
	}
}

func TestSearchVisibilityChanges(t *testing.T) {
	root := notesIn(t, map[string]string{"index.md": "---\nokf_version: \"0.3\"\n---\n", "a.md": "# Deploy\n[see](b.md)", "b.md": "# Check"})
	assert := func(want string) {
		t.Helper()
		r, err := Recall(root, "Deploy", 10, History{Related: true})
		if err != nil || strings.Join(paths(r.Hits), ",") != want {
			t.Fatalf("want %q got %+v %v", want, r, err)
		}
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	assert("a.md,b.md")
	write("b.md", "---\nstatus: draft\n---\n# Check")
	assert("a.md")
	write("b.md", "---\nstatus: deprecated\nsuperseded_by: ./c.md\n---\n# Check")
	write("c.md", "# Review")
	assert("a.md,c.md")
	r, err := Recall(root, "Deploy", 10, History{Related: true})
	if err != nil || len(r.Hits) != 2 || r.Hits[1].Replaces != "b.md" {
		t.Fatalf("missing original link: %+v %v", r, err)
	}
	write("a.md", "# Deploy")
	assert("a.md")
	write("a.md", archivedText("2026-02-01", "done", "# Deploy"))
	assert("")
	write("x.md", "---\nstatus: draft\n---\n# Deploy")
	assert("")
	write("index.md", "# Plain")
	assert("x.md")
}

func TestSearchConcurrentReaders(t *testing.T) {
	root := notesIn(t, map[string]string{"a.md": "# Deploy\n[see](b.md)", "b.md": "# Check"})
	var readers sync.WaitGroup
	for i := range 16 {
		readers.Go(func() {
			r, err := Recall(root, "Deploy", 5, History{Related: i%2 == 0})
			if err != nil || len(r.Hits) != 2-i%2 {
				t.Errorf("read: %+v %v", r, err)
			}
		})
	}
	readers.Wait()
}

func TestSearchCacheOutsideNotebook(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	if err := os.Symlink(root, filepath.Join(cache, "skillshare")); err != nil {
		t.Skip(err)
	}
	if p := signaturePath(root); p != "" {
		t.Fatalf("cache inside notebook: %s", p)
	}
	t.Setenv("XDG_CACHE_HOME", root)
	if p := signaturePath(root); p != "" {
		t.Fatalf("nested cache: %s", p)
	}
}

func TestCompactBriefBudget(t *testing.T) {
	root := notesIn(t, map[string]string{
		"index.md": "# Notes\n## Pinned\nCheck first.\n## Notes\n[ops](ops.md)\n[link](link.md)",
		"ops.md":   "# Deploy\n[next](link.md)",
		"link.md":  "# Review\n" + strings.Repeat("long ", 40),
	})
	for _, q := range []string{"", "Deploy"} {
		res, err := TaskBrief(root, "", q, 60, false, BriefOptions{Compact: true, Related: q != ""})
		if err != nil || len(res.Sections) == 0 || res.Sections[0].Kind != "pinned" || res.Used > res.Budget {
			t.Fatalf("invalid brief: %+v %v", res, err)
		}
		for _, sec := range res.Sections {
			if !sec.Included || q != "" && sec.Kind == "index" {
				t.Fatalf("unexpected section: %+v", sec)
			}
		}
		if q == "" && !strings.Contains(res.Text, "ops.md") || q != "" && (!res.Truncated || res.Omitted == 0) {
			t.Fatalf("%q: %+v", q, res)
		}
	}
	if _, err := TaskBrief(root, "", "Deploy", 5, false, BriefOptions{Compact: true}); err == nil {
		t.Error("lost pinned guidance")
	}
}

func TestRelatedDoesNotExpandHistory(t *testing.T) {
	root := notesIn(t, map[string]string{
		"index.md": "---\nokf_version: \"0.3\"\n---\n",
		"draft.md": "---\nstatus: draft\n---\n# Deploy\n[see](a.md)",
		"gone.md":  archivedText("2026-02-01", "retired", "# Deploy\n[see](a.md)"),
		"old.md":   "---\nstatus: deprecated\nsuperseded_by: ./new.md\n---\n# Deploy\n[see](a.md)",
		"new.md":   "# Current",
		"a.md":     "# Unrelated",
	})
	got, err := Recall(root, "Deploy", 10, History{Archived: true, Superseded: true, Skipped: true, Related: true})
	if err != nil || strings.Join(paths(got.Hits), ",") != "draft.md,gone.md,old.md" {
		t.Fatalf("%+v %v", got, err)
	}
}
