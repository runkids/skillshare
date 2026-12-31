package memory

import (
	"slices"
	"strings"
	"testing"
)

func TestRecallKeywordHints(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"release.md": "# Notes\n\n## Release checklist\n\n> Keywords: 發版, Publishing, CI, 發版\n\nVerify the release jobs before tagging.\n\n## Other\n\nUnrelated text.\n",
		"prose.md":   "# Diary\n\n今天討論了發版流程 and publishing plans.\n",
		"heading.md": "# 發版 publishing\n\nShort.\n",
		"fenced.md":  "# Example\n\n```md\n> Keywords: zebra\n```\n\nNothing else.\n",
		"INDEX.md":   "# Index\n",
		"plain-a.md": "# Alpha\n\nquokka\n",
		"plain-b.md": "# Beta\n\nquokka\n",
	})
	recall := func(query string) []Hit {
		t.Helper()
		hits, err := recallHits(root, query, 10, History{})
		if err != nil {
			t.Fatal(err)
		}
		return hits
	}
	order := func(hits []Hit) string {
		var out []string
		for _, hit := range hits {
			out = append(out, hit.Path)
		}
		return strings.Join(out, " ")
	}
	// Equally complete: the heading first, then the hint, then prose.
	hits := recall("發版 PUBLISHING")
	if order(hits) != "heading.md release.md prose.md" {
		t.Fatalf("order: %s", order(hits))
	}
	hinted := hits[1]
	if hinted.Heading != "Release checklist" || hinted.Start != 3 || hinted.End != 7 || hinted.Partial ||
		!slices.Equal(hinted.Matched, []string{"發版", "publishing"}) || !slices.Equal(hinted.Keywords, []string{"發版", "publishing"}) ||
		hinted.Excerpt != "Verify the release jobs before tagging." {
		t.Fatalf("hinted hit: %+v", hinted)
	}
	if len(hits[0].Keywords)+len(hits[2].Keywords) != 0 {
		t.Fatalf("keywords without hints: %+v", hits)
	}
	// A repeated term and a repeated hint count once.
	if hits = recall("發版 發版 ci"); hits[0].Path != "release.md" || !slices.Equal(hits[0].Matched, []string{"發版", "ci"}) {
		t.Fatalf("duplicates: %+v", hits)
	}
	// A term the heading already holds is not also a keyword match.
	if hits = recall("release ci"); hits[0].Path != "release.md" || !slices.Equal(hits[0].Keywords, []string{"ci"}) {
		t.Fatalf("heading and hint: %+v", hits[0])
	}
	// Hints belong to their own section, and a fenced example is prose.
	for _, hit := range recall("發版") {
		if hit.Path == "release.md" && hit.Heading != "Release checklist" {
			t.Errorf("hint leaked into %q", hit.Heading)
		}
	}
	if hits = recall("zebra"); len(hits) != 1 || len(hits[0].Keywords) != 0 || !strings.Contains(hits[0].Excerpt, "zebra") {
		t.Fatalf("fenced example: %+v", hits)
	}
	if hits = recall("quokka"); order(hits) != "plain-a.md plain-b.md" {
		t.Fatalf("ties: %s", order(hits))
	}
	brief, err := Brief(root, "", "發版", 4000, false)
	if err != nil || !strings.Contains(brief.Text, "release.md:3-7 Release checklist\nVerify the release jobs") {
		t.Fatalf("brief: %q %v", brief.Text, err)
	}
}
