package memory

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func parsed(content string) Note {
	n := Note{Path: "a.md", Content: content}
	n.readContent()
	return n
}

func TestMetadataFollowsTheFormat(t *testing.T) {
	n := parsed("---\ntype: guide\ntitle: \"Release: 發版\"\ntags: release, CI\nstatus: stable\nstale_after: 2027-03-01\nsources: {resource: https://example.com, title: Docs}\n---\n\n# Heading\n")
	m := n.Metadata
	if m == nil || n.Title != "Release: 發版" || !slices.Equal(m.Tags, []string{"release, CI"}) || m.StaleAfter != "2027-03-01" || len(m.Sources) != 1 || m.Sources[0].Title != "Docs" {
		t.Fatalf("%+v %+v", n, m)
	}
	if n.body() != "\n# Heading\n" || n.bodyLine() != 8 {
		t.Fatalf("body %q at %d", n.body(), n.bodyLine())
	}
}

func TestMetadataTrustCountsCurrentEventsOnly(t *testing.T) {
	for yaml, want := range map[string]string{
		"verified: {by: agent, at: 2026-01-01}":                                           TrustMachine,
		"verified: [{by: agent, at: 2026-01-02}, {by: 'human:ada', at: 2026-01-01}]":      TrustHuman,
		"verified: {by: 'human:ada', at: 2026-01-01}\ngenerated: {by: x, at: 2026-01-02}": "",
		"verified: {by: 'human:ada', at: 2026-01-01}\ngenerated: {by: x, at: 2026-01-01}": TrustHuman,
		"verified: {by: 'human:', at: 2026-01-01}":                                        TrustMachine,
		"verified: {by: 'human:ada'}":                                                     "",
		"verified: {at: 2026-01-01}":                                                      "",
		"verified: {by: 'human:ada', at: '2026-01-01T10:00:00'}":                          "",
		"verified: yes": "",
	} {
		if got := parsed("---\n" + yaml + "\n---\n").Metadata.Trust; got != want {
			t.Errorf("%s: %q, want %q", yaml, got, want)
		}
	}
}

func TestOnlyALeadingBlockIsFrontmatter(t *testing.T) {
	for content, want := range map[string]bool{
		"---\ntype: a\n---\n":             true,
		"\ufeff---\r\ntype: a\r\n---\r\n": true,
		"---\ntype: a\n---":               true,
		"\n---\ntype: a\n---\n":           false,
		" ---\ntype: a\n---\n":            false,
		"--- \ntype: a\n---\n":            false,
		"---\ntype: a\n":                  false,
		"---\n---\n":                      false,
		"---\nplain text\n---\n":          false,
	} {
		if n := parsed(content); (n.Metadata != nil) != want || n.broken {
			t.Errorf("%q: %+v", content, n)
		}
	}
}

func TestBrokenFrontmatterStaysReadableAndIsReported(t *testing.T) {
	root := recallCorpus(t, map[string]string{"bad.md": "---\ntype: [\n# not a title\n---\n# Upload\nRetry the job.\n"})
	hits, err := recallHits(root, "retry", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Start != 5 {
		t.Fatalf("%+v %v", hits, err)
	}
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 1 || findings[0].Reason != "frontmatter_invalid" {
		t.Fatalf("%+v %v", findings, err)
	}
	if note, _ := Read(root, "bad.md"); note.Title != "Upload" {
		t.Fatalf("title %q", note.Title)
	}
}

// v0.38.10 found words in frontmatter because it read them as a heading.
func TestRecallFindsFrontmatterWords(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"a.md":    "---\ntitle: Publishing\ndescription: Before a release\ntags: [發版, ci]\nowner: Ada\nx-skillshare-archive-note: hidden\n---\n\nIntro.\n\n# Steps\nUpload the package.\n",
		"only.md": "---\ndescription: Nothing but a summary\n---\n",
	})
	for query, want := range map[string]int{"發版": 8, "publishing": 8, "ada": 8, "upload 發版": 11, "summary": 1} {
		hits, err := recallHits(root, query, 5, History{})
		if err != nil || len(hits) == 0 || hits[0].Start != want || hits[0].Partial || strings.Contains(hits[0].Excerpt, "tags") {
			t.Errorf("%s: %+v %v", query, hits, err)
		}
	}
	if hits, _ := recallHits(root, "x-skillshare", 5, History{}); len(hits) != 0 {
		t.Errorf("found Skillshare's own key: %+v", hits)
	}
}

func TestMetadataEditKeepsOtherKeys(t *testing.T) {
	before := "---\n  # comment\n  type: guide\n  status: \"a \\\" b\"   # why\n  list:\n    - status: x\n  日期: 2026-01-01\n---\ntext\n"
	got, err := editMeta(before, metaEdit{key: keyStatus, value: "draft"}, metaEdit{key: "new", value: quoted("ü: 1")})
	want := "---\n  # comment\n  type: guide\n  status: draft   # why\n  list:\n    - status: x\n  日期: 2026-01-01\n  new: \"ü: 1\"\n---\ntext\n"
	if err != nil || got != want {
		t.Fatalf("%q %v", got, err)
	}
	back, err := editMeta(got, metaEdit{key: keyStatus, value: `"a \" b"`}, metaEdit{key: "new", remove: true})
	if err != nil || back != before {
		t.Fatalf("%q %v", back, err)
	}
}

func TestMetadataEditChangesOneLineOrRefuses(t *testing.T) {
	for block, want := range map[string]string{
		"status: draft\t# why\n":                   "status: stable\t# why\n",
		"status: 'it''s' # why\n":                  "status: stable # why\n",
		"status:\ntype: a\n":                       "status: stable\ntype: a\n",
		"{status: \"draft\", type: a}\n":           "",
		"{status: draft, type: a}\n":               "",
		"status: draft\ntype: [\n":                 "",
		"status: &s draft\ntype: *s\n":             "",
		"type: &s draft\nstatus: *s\n":             "",
		"status: |\n  draft\n":                     "",
		"status: !!str draft\n":                    "",
		"status:\n  draft\n":                       "",
		"status: draft\n  more\n":                  "",
		"status: \"a\n  b\"\n":                     "",
		"status: [draft]\n":                        "",
		"base: &b {status: x}\n<<: *b\ntype: a\n":  "base: &b {status: x}\n<<: *b\ntype: a\nstatus: stable\n",
		"type: a\nstatus: draft\nstatus: stable\n": "",
	} {
		got, err := editMeta("---\n"+block+"---\ntext\n", metaEdit{key: keyStatus, value: StatusStable})
		if want == "" {
			if !errors.Is(err, ErrFrontmatter) {
				t.Errorf("%q was changed to %q %v", block, got, err)
			}
			continue
		}
		if err != nil || got != "---\n"+want+"---\ntext\n" {
			t.Errorf("%q: %q %v", block, got, err)
		}
	}
}

func TestAliasesCannotMultiplyAShortBlock(t *testing.T) {
	anchor := "x: &a \"" + strings.Repeat("A", 10_000) + "\"\n"
	if meta, _, broken := parseMeta("---\n" + anchor + "tags: [*a, b]\n---\n"); broken || len(meta.Tags) != 2 {
		t.Errorf("an ordinary alias: %v", broken)
	}
	many := anchor + "tags: [" + strings.Repeat("*a, ", 1000) + "b]\n"
	nested := anchor + "m: &m {resource: r, title: *a}\nsources: [" + strings.Repeat("*m, ", 1000) + "b]\n"
	for _, block := range []string{many, nested, "a: &a [*a]\n"} {
		if meta, _, broken := parseMeta("---\n" + block + "---\n"); !broken || meta != nil {
			t.Errorf("read %.30q...", block)
		}
	}
}

func TestMetadataEditNeverJoinsTheRestToAnotherKey(t *testing.T) {
	// Without its first line, the second one would continue the value above.
	content := "---\ntype: a\nold: b\n  c\n---\ntext\n"
	if got, err := editMeta(content, metaEdit{key: "old", remove: true}); !errors.Is(err, ErrFrontmatter) {
		t.Errorf("%q %v", got, err)
	}
}
