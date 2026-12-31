package memory

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func recallCorpus(t *testing.T, notes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, content := range notes {
		if _, err := Write(root, path, content, ""); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRecallMarkdownSections(t *testing.T) {
	content := "intro\r\n# First\r\n~~~\r\n## example\r\n~~~\r\n\r\nNext\r\n----\r\nbody\r\n"
	want := []passage{
		{0, "", "intro", 1, 1},
		{1, "First", "~~~\r\n## example\r\n~~~", 2, 5},
		{2, "Next", "body", 7, 9},
	}
	if got := markdownSections(content, 6); !reflect.DeepEqual(got, want) {
		t.Fatalf("sections = %#v", got)
	}
}

func TestRecallEvaluation(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"LEARNED.md": "Preface\n# Docker\ncheck pnpm\n# Docker\ncheck proxy\n# 安裝\nrun build.sh\n",
		"notes.md":   "# Tools\nDocker\nPNPM\n",
		"other.md":   "# Other\nDocker\n",
		"setup.md":   "# CLI\n" + strings.Repeat("工具", 250) + " --force-sync\n",
		"old.md":     "---\nstatus: deprecated\nsuperseded_by: new.md\n---\n# Legacy\n",
		"new.md":     "# Current\nNew method\n",
	})
	cases := []struct {
		query string
		want  []string
	}{
		{"Docker pnpm", []string{"LEARNED.md:2", "notes.md:1"}},
		{"proxy Docker", []string{"LEARNED.md:4"}},
		{"安裝 build.sh", []string{"LEARNED.md:6"}},
		{"--force-sync", []string{"setup.md:1"}},
		{"preface", []string{"LEARNED.md:1"}},
		{"legacy", []string{"new.md:1"}},
	}
	top1, size := 0, 0
	for _, tc := range cases {
		hits, err := recallHits(root, tc.query, 5, History{})
		if err != nil {
			t.Fatal(err)
		}
		rerun, err := recallHits(root, tc.query, 5, History{})
		if err != nil || !reflect.DeepEqual(hits, rerun) {
			t.Fatalf("%q: nondeterministic results %v %v", tc.query, rerun, err)
		}
		found := 0
		for i, hit := range hits {
			key := fmt.Sprintf("%s:%d", hit.Path, hit.Start)
			if slices.Contains(tc.want, key) {
				found++
				if i == 0 {
					top1++
				}
			}
			size = max(size, utf8.RuneCountInString(hit.Excerpt))
			if tc.query == "--force-sync" && !strings.Contains(hit.Excerpt, tc.query) {
				t.Errorf("lost match in excerpt %q", hit.Excerpt)
			}
		}
		t.Logf("%q Recall@5 = %d/%d", tc.query, found, len(tc.want))
		if found != len(tc.want) || len(hits) == 0 || hits[0].Partial {
			t.Errorf("%q: %+v", tc.query, hits)
		}
	}
	t.Logf("top-1 = %d/%d, maximum excerpt = %d code points", top1, len(cases), size)
	if top1 != len(cases) || size > 240 {
		t.Fail()
	}
	if hits, err := recallHits(root, "unknown", 5, History{}); err != nil || len(hits) != 0 {
		t.Fatalf("no results expected: %+v %v", hits, err)
	}
}

func TestRecallOrderingAndLimits(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"a.md":   "# First\nxyz\n# Second\nxyz\n",
		"b.md":   "# Xyz\n",
		"xyz.md": "# Filename\n",
	})
	hits, err := recallHits(root, "Xyz xyz absent", 3, History{})
	if err != nil || len(hits) != 3 || hits[0].Path != "b.md" || hits[1].Path != "xyz.md" || hits[2].Start != 1 || !hits[0].Partial || !slices.Equal(hits[0].Matched, []string{"xyz"}) {
		t.Fatalf("ranking: %+v, %v", hits, err)
	}
	for _, limit := range []int{0, 51} {
		if _, err := recallHits(root, "xyz", limit, History{}); err == nil {
			t.Errorf("accepted limit %d", limit)
		}
	}
	if _, err := recallHits(root, "   ", 5, History{}); err == nil {
		t.Error("accepted blank query")
	}
}

func TestRecallReplacementChains(t *testing.T) {
	marker := func(path string) string { return "---\nstatus: deprecated\nsuperseded_by: " + path + "\n---\n" }
	root := recallCorpus(t, map[string]string{
		"past/old.md": marker("../middle.md") + "# Obsolete\n",
		"middle.md":   marker("new%20file.md"),
		"new file.md": "# Current\nUse this\n",
		"cycle1.md":   marker("cycle2.md"),
		"cycle2.md":   marker("cycle1.md"),
		"broken.md":   marker("unknown.md") + "# Missing\n",
		"via.md":      marker("broken.md"),
		"rooted.md":   marker("/new%20file.md"),
		"quote.md":    "> Superseded by [new](middle.md)\n",
		"active.md":   "---\nsuperseded_by: middle.md\n---\n",
		"external.md": marker("https://example.com/demo.md"),
		"outside.md":  marker("../note.md"),
		"code.md":     "```md\n" + marker("unknown.md") + "```\n",
		"late.md":     strings.Repeat("\n", 20) + marker("unknown.md"),
	})
	catalog, err := scanCatalog(root, library{}, nil, nil)
	valid, issues := catalog.targets, catalog.issues
	if err != nil || len(valid) != 3 || valid["rooted.md"] != "new file.md" || valid["past/old.md"] != "new file.md" || valid["middle.md"] != "new file.md" {
		t.Fatalf("valid: %v %v", valid, err)
	}
	if err != nil || len(issues) != 6 {
		t.Fatalf("issues: %v %v", issues, err)
	}
	for rel, code := range map[string]string{
		"cycle1.md": "replacement_cycle", "cycle2.md": "replacement_cycle",
		"broken.md": "replacement_missing", "via.md": "replacement_missing",
		"external.md": "replacement_invalid", "outside.md": "replacement_invalid",
	} {
		if issues[rel] != code {
			t.Errorf("issue for %s = %s, want %s", rel, issues[rel], code)
		}
	}
	hits, err := recallHits(root, "Obsolete", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Replaces != "past/old.md" || hits[0].Excerpt != "Use this" {
		t.Fatalf("redirect: %+v %v", hits, err)
	}
	hits, err = recallHits(root, "Obsolete", 5, History{Superseded: true})
	if err != nil || len(hits) != 1 || hits[0].Path != "past/old.md" {
		t.Fatalf("history: %+v %v", hits, err)
	}
	hits, err = recallHits(root, "Missing", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Warning == "" {
		t.Fatalf("missing warning: %+v %v", hits, err)
	}
}

func TestRecallReplacementDeduplicatesCurrentPassage(t *testing.T) {
	for _, old := range []string{"a.md", "z.md"} {
		root := recallCorpus(t, map[string]string{
			old:      "---\nstatus: deprecated\nsuperseded_by: new.md\n---\n# Setup\n",
			"new.md": "# Current\n## Setup\nUse this\n",
		})
		hits, err := recallHits(root, "setup", 5, History{})
		if err != nil || len(hits) != 1 || hits[0].Replaces != old || hits[0].Start != 2 || hits[0].Path != "new.md" {
			t.Fatalf("duplicate or lost replacement: %+v %v", hits, err)
		}
	}
}
