package memory

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestPlanProperties(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	const body = "\n# Deploy\n\ntype: not a key  \n"
	for name, tt := range map[string]struct {
		in, want string
		p        Properties
	}{
		"nothing to change": {
			"---\ntype: guide\n---" + body, "---\ntype: guide\n---" + body, Properties{},
		},
		"no block yet": {
			"# Deploy\n", "---\ntype: guide\ntags: [ci, deploy]\n---\n# Deploy\n",
			Properties{Type: ptr("guide"), Tags: ptr([]string{"ci", "deploy"})},
		},
		"unknown keys, comments and quotes stay": {
			"---\n# mine\ntype: 'guide' # kind\nowner: {team: \"a\", on: [1, 2]}\nx-other:\n  - a: 1\n    b: |\n      two\n      lines\n---" + body,
			"---\n# mine\ntype: runbook # kind\nowner: {team: \"a\", on: [1, 2]}\nx-other:\n  - a: 1\n    b: |\n      two\n      lines\ndescription: 'Ship: it'\n---" + body,
			Properties{Type: ptr("runbook"), Description: ptr(" Ship:\nit ")},
		},
		"CRLF and a byte order mark stay": {
			"\ufeff---\r\ntype: guide\r\ntags:\r\n  - a\r\nx-a: 1\r\n---\r\n# A\r\n",
			"\ufeff---\r\ntype: guide\r\ntags:\r\n  - a\r\n  - b\r\nx-a: 1\r\n---\r\n# A\r\n",
			Properties{Tags: ptr([]string{"a", "b"})},
		},
		"tags on one line": {
			"---\ntags: [\"1.10\", b]\nx-a: 1\n---" + body, "---\ntags: [\"1.10\", c]\nx-a: 1\n---" + body,
			Properties{Tags: ptr([]string{"1.10", "c"})},
		},
		"tags without an indent": {
			"---\ntags:\n- a\n- b\nx-a: 1\n---" + body, "---\ntags:\n- b\nx-a: 1\n---" + body,
			Properties{Tags: ptr([]string{"b"})},
		},
		"no tags": {
			"---\nx-a: 1\ntags:\n- a\n---" + body, "---\nx-a: 1\n---" + body, Properties{Tags: ptr([]string{})},
		},
		"a tag that YAML reads as something else": {
			"---\ntags: [a]\n---" + body, "---\ntags: [a, \"true\", \"1.10\", 'x: y']\n---" + body,
			Properties{Tags: ptr([]string{"a", "true", "1.10", "x: y"})},
		},
		"the last key takes the block along": {
			"---\nstatus: draft\n---\n# A\n", "# A\n", Properties{Status: ptr("")},
		},
		"an interval sets the first date": {
			"---\ntype: guide\n---" + body,
			"---\ntype: guide\nstale_after: \"2027-02-09\"\nx-skillshare-review-interval: 30d\n---" + body,
			Properties{ReviewDays: ptr(30)},
		},
		"a date of the user's own": {
			"---\ntype: guide\n---" + body,
			"---\ntype: guide\nx-skillshare-review-interval: 30d\nstale_after: \"2027-05-01\"\n---" + body,
			Properties{ReviewDays: ptr(30), StaleAfter: ptr("2027-05-01")},
		},
		"another interval leaves a date that has passed": {
			"---\nstale_after: 2020-01-31\nx-skillshare-review-interval: 30d\n---" + body,
			"---\nstale_after: 2020-01-31\nx-skillshare-review-interval: 90d\n---" + body, Properties{ReviewDays: ptr(90)},
		},
		"no replacement, and a status in its place": {
			"---\nstatus: deprecated\nsuperseded_by: ./b.md\n---" + body, "---\nstatus: draft\n---" + body,
			Properties{SupersededBy: ptr(""), Status: ptr("draft")},
		},
		"no more reviews": {
			"---\ntype: guide\nx-skillshare-review-interval: 30d\nstale_after: 2027-05-01\n---" + body,
			"---\ntype: guide\n---" + body, Properties{ReviewDays: ptr(0), StaleAfter: ptr("")},
		},
		"a new source leaves the others alone": {
			"---\nsources:\n  # first\n  - resource: https://example.com/a\n    title: A # keep\n    accessed: 2026-01-01\nx-a: 1\n---" + body,
			"---\nsources:\n  # first\n  - resource: https://example.com/a\n    title: A # keep\n    accessed: 2026-01-01\n  - resource: ./b.md\n    title: 'B: b'\nx-a: 1\n---" + body,
			Properties{Sources: &[]Source{{"https://example.com/a", "A"}, {"./b.md", "B: b"}}},
		},
		"the first source": {
			"---\ntype: guide\n---" + body, "---\ntype: guide\nsources:\n  - resource: ./b.md\n---" + body,
			Properties{Sources: &[]Source{{"./b.md", ""}}},
		},
		"one source less": {
			"---\nsources:\n- resource: a\n  by: me\n- resource: b\n  x: {y: 1}\n---" + body,
			"---\nsources:\n- resource: b\n  x: {y: 1}\n---" + body,
			Properties{Sources: &[]Source{{"b", ""}}},
		},
		"no source": {
			"---\nsources:\n- resource: a\nx-a: 1\n---" + body, "---\nx-a: 1\n---" + body, Properties{Sources: &[]Source{}},
		},
		"a status marked deprecated by hand can change": {
			"---\nstatus: deprecated\n---" + body, "---\nstatus: stable\n---" + body, Properties{Status: ptr("stable")},
		},
		"a replacement that never retired the note": {
			"---\nstatus: stable\nsuperseded_by: ./b.md\n---" + body, "---\nstatus: stable\n---" + body,
			Properties{SupersededBy: ptr("")},
		},
		"no interval and no date": {
			"---\ntype: guide\nx-skillshare-review-interval: 30d\n---" + body, "---\ntype: guide\n---" + body,
			Properties{ReviewDays: ptr(0)},
		},
		"a comment below the tags stays": {
			"---\ntags:\n- a\n# about x\nx-a: 1\n---" + body, "---\ntags:\n- a\n- b\n# about x\nx-a: 1\n---" + body,
			Properties{Tags: ptr([]string{"a", "b"})},
		},
		"tags as the only key": {
			"---\ntags: [a]\n---\n# A\n", "# A\n", Properties{Tags: ptr([]string{})},
		},
		"the last key takes blank lines along": {
			"---\n\nstatus: draft\n\n---\n# A\n", "# A\n", Properties{Status: ptr("")},
		},
		"the same tag twice, an empty one, and quotes that stay": {
			"---\ntags: ['a', b]\n---" + body, "---\ntags: ['a', b, c]\n---" + body,
			Properties{Tags: ptr([]string{"a", "b", "c", " ", "c"})},
		},
		"a source with another title is another source": {
			"---\nsources:\n- resource: a\n  title: A\n---" + body, "---\nsources:\n- resource: a\n  title: B\n---" + body,
			Properties{Sources: &[]Source{{"a", "B"}}},
		},
		"a source the form cannot show stays": {
			"---\nsources:\n- title: a book\n- resource: a\n---" + body, "---\nsources:\n- title: a book\n---" + body,
			Properties{Sources: &[]Source{{" ", "no address"}}},
		},
		"the same tags in a form that cannot be edited": {
			"---\ntags:\n- a # why\n---" + body, "---\ntags:\n- a # why\n---" + body, Properties{Tags: ptr([]string{"a"})},
		},
		"a tag the note repeats": {
			"---\ntags: [a, a, b]\n---" + body, "---\ntags: [a, a, b, c]\n---" + body,
			Properties{Tags: ptr([]string{"a", "a", "b", "c", "c"})},
		},
		"a source with spaces in its address keeps what else it says": {
			"---\nsources:\n- resource: a  b\n  by: me\n---" + body, "---\nsources:\n- resource: a  b\n  by: me\n- resource: c\n---" + body,
			Properties{Sources: &[]Source{{"a  b", ""}, {"c", ""}}},
		},
		"one of two equal sources": {
			"---\nsources:\n- resource: a\n- resource: a\n---" + body, "---\nsources:\n- resource: a\n---" + body,
			Properties{Sources: &[]Source{{"a", ""}}},
		},
		"an interval without a date": {
			"---\ntype: guide\n---" + body, "---\ntype: guide\nx-skillshare-review-interval: 30d\n---" + body,
			Properties{ReviewDays: ptr(30), StaleAfter: ptr("")},
		},
		"the same sources in a form that cannot be edited": {
			"---\nsources: [{resource: a}]\n---" + body, "---\nsources: [{resource: a}]\n---" + body,
			Properties{Sources: &[]Source{{"a", ""}}},
		},
		"verified and generated are never touched": {
			"---\ngenerated: {by: x, at: 2026-01-01}\nverified:\n  - {by: me, at: 2026-02-01}\n---" + body,
			"---\ngenerated: {by: x, at: 2026-01-01}\nverified:\n  - {by: me, at: 2026-02-01}\nstatus: stable\n---" + body,
			Properties{Status: ptr("stable")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := PlanProperties(t.TempDir(), "a.md", tt.in, tt.p, now)
			if err != nil || got != tt.want {
				t.Errorf("%v\ngot  %q\nwant %q", err, got, tt.want)
			}
		})
	}
}

func TestPlanPropertiesRefuses(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	for name, tt := range map[string]struct {
		in   string
		p    Properties
		want error
	}{
		"broken YAML":           {"---\na: [\n---\n", Properties{Type: ptr("x")}, ErrFrontmatter},
		"broken YAML, tags":     {"---\na: [\n---\n", Properties{Tags: ptr([]string{"x"})}, ErrFrontmatter},
		"flow block":            {"---\n{type: a, tags: [b]}\n---\n", Properties{Tags: ptr([]string{"x"})}, ErrFrontmatter},
		"text over lines":       {"---\ndescription: |\n  a\n  b\n---\n", Properties{Description: ptr("x")}, ErrFrontmatter},
		"comment on a tag":      {"---\ntags:\n  - a # why\n  - b\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"comment among tags":    {"---\ntags:\n  - a\n  # why\n  - b\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"anchor":                {"---\ntags: &t [a]\nx-t: *t\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"sources on one line":   {"---\nsources: [{resource: a}]\n---\n", Properties{Sources: &[]Source{{"a", ""}, {"b", ""}}}, ErrFrontmatter},
		"comment in a source":   {"---\nsources:\n- resource: a\n  # why\n  by: me\n- resource: b\n---\n", Properties{Sources: &[]Source{{"b", ""}}}, ErrFrontmatter},
		"a tag with a value":    {"---\ntags: [a, {k: v}]\n---\n", Properties{Tags: ptr([]string{"a", "b"})}, ErrFrontmatter},
		"one of two lookalikes": {"---\nsources:\n- resource: a\n  by: me\n- resource: a\n  by: you\n---\n", Properties{Sources: &[]Source{{"a", ""}}}, ErrFrontmatter},
		"unused anchor":         {"---\ntags: [&t a]\n---\n", Properties{Tags: ptr([]string{"a", "b"})}, ErrFrontmatter},
		"gap among tags":        {"---\ntags:\n  - a\n\n  - b\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"dash on its own line":  {"---\nsources:\n-\n  resource: a\n---\n", Properties{Sources: &[]Source{{"a", ""}, {"b", ""}}}, ErrFrontmatter},
		"comment on the list":   {"---\nsources: # why\n- resource: a\n---\n", Properties{Sources: &[]Source{}}, ErrFrontmatter},
		"only a comment left":   {"---\n# mine\nstatus: draft\n---\n", Properties{Status: ptr("")}, ErrFrontmatter},
		"a comment, no tags":    {"---\n# mine\ntags: [a]\n---\n", Properties{Tags: ptr([]string{})}, ErrFrontmatter},
		"deprecated by hand":    {"# A\n", Properties{Status: ptr("deprecated")}, errStatus},
		"archived":              {"---\nstatus: deprecated\nx-skillshare-archived-at: 2027-01-01\n---\n", Properties{Status: ptr("stable")}, ErrRetired},
		"replaced":              {"---\nstatus: deprecated\nsuperseded_by: ./b.md\n---\n", Properties{Status: ptr("draft")}, ErrRetired},
		"an interval of years":  {"# A\n", Properties{ReviewDays: ptr(MaxReviewDays + 1)}, errReviewDays},
		"years with a date":     {"---\nstale_after: 2027-05-01\n---\n", Properties{ReviewDays: ptr(MaxReviewDays + 1)}, errReviewDays},
		"less than no days":     {"---\nstale_after: 2027-05-01\n---\n", Properties{ReviewDays: ptr(-1)}, errReviewDays},
		"a review in the past":  {"# A\n", Properties{StaleAfter: ptr("2026-01-01")}, ErrReviewLater},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := PlanProperties(t.TempDir(), "a.md", tt.in, tt.p, now); !errors.Is(err, tt.want) || got != "" {
				t.Errorf("%q, %v", got, err)
			}
		})
	}
}

func TestPlanPropertiesReplacement(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"index.md":     "---\nokf_version: \"0.3\"\n---\n# Index\n",
		"old.md":       "# Old\n",
		"new one.md":   "# New\n",
		"ops/a.md":     "# A\n",
		"ops/b/c.md":   "# C\n",
		"draft.md":     "---\nstatus: draft\n---\n# D\n",
		"gone.md":      "---\nstatus: deprecated\nx-skillshare-archived-at: 2027-01-01\n---\n# G\n",
		"replaced.md":  "---\nstatus: deprecated\nsuperseded_by: ./old.md\n---\n# R\n",
		"ops/index.md": "# Ops\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct{ from, to, link string }{
		{"old.md", "new one.md", "./new%20one.md"},
		{"old.md", "ops/a.md", "./ops/a.md"},
		{"ops/a.md", "old.md", "../old.md"},
		{"ops/b/c.md", "ops/a.md", "../a.md"},
		{"ops/a.md", "ops/b/c.md", "./b/c.md"},
	} {
		content, err := PlanProperties(root, tt.from, "# X\n", Properties{SupersededBy: &tt.to}, time.Now())
		if err != nil || !strings.Contains(content, "superseded_by: "+tt.link+"\n") || !strings.Contains(content, "status: deprecated\n") {
			t.Errorf("%s to %s: %q, %v", tt.from, tt.to, content, err)
			continue
		}
		back, err := PlanProperties(root, tt.from, content, Properties{SupersededBy: ptr("")}, time.Now())
		if err != nil || back != "# X\n" {
			t.Errorf("taking it back: %q, %v", back, err)
		}
	}
	for _, to := range []string{"old.md", "draft.md", "gone.md", "replaced.md", "ops/index.md", "index.md"} {
		if got, err := PlanProperties(root, "old.md", "# X\n", Properties{SupersededBy: &to}, time.Now()); !errors.Is(err, ErrReplacement) {
			t.Errorf("%s: %q, %v", to, got, err)
		}
	}
	for _, to := range []string{"missing.md", "../x.md"} {
		if got, err := PlanProperties(root, "old.md", "# X\n", Properties{SupersededBy: &to}, time.Now()); err == nil {
			t.Errorf("%s: %q", to, got)
		}
	}
	if _, err := PlanProperties(root, "learned.md", "# X\n", Properties{SupersededBy: ptr("ops/a.md")}, time.Now()); !errors.Is(err, ErrArchiveKept) {
		t.Errorf("the lessons file: %v", err)
	}
	for rel, want := range map[string]error{"ops/index.md": ErrNoProperties, "log.md": ErrNoProperties, "ops/log.md": ErrNoProperties, "index.md": nil, "learned.md": nil} {
		if _, err := PlanProperties(root, rel, "# X\n", Properties{Type: ptr("guide")}, time.Now()); !errors.Is(err, want) {
			t.Errorf("%s: %v", rel, err)
		}
	}
	state := ReadProperties("ops/a.md", "---\nstatus: deprecated\nsuperseded_by: ../new%20one.md\nx-skillshare-archived-at: 2027-01-01\n---\n")
	if state.SupersededBy != "new one.md" || !state.Archived {
		t.Errorf("state: %+v", state)
	}
	archived := "---\nstatus: deprecated\nx-skillshare-archived-at: 2027-01-01\n---\n"
	if _, err := PlanProperties(root, "gone.md", archived, Properties{SupersededBy: ptr("ops/a.md")}, time.Now()); !errors.Is(err, ErrRetired) {
		t.Errorf("an archived note: %v", err)
	}
}

func TestPropertiesWithoutTheFormat(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("INDEX.md", "# Index\n")
	write("a.md", "# A\n")
	if got, err := PlanProperties(root, "a.md", "# A\n", Properties{SupersededBy: ptr("INDEX.md")}, time.Now()); !errors.Is(err, ErrReplacement) {
		t.Errorf("the index as a replacement: %q, %v", got, err)
	}
	// A date left behind by hand does not make the note an archived one.
	kept := "---\nx-skillshare-archived-at: 2027-01-01\n---\n"
	write("b.md", "# B\n")
	if _, err := PlanProperties(root, "a.md", kept, Properties{SupersededBy: ptr("b.md")}, time.Now()); err != nil {
		t.Errorf("a note that is in use: %v", err)
	}
	if state := ReadProperties("a.md", "---\nstatus: stable\nsuperseded_by: ./b.md\n---\n"); state.SupersededBy != "" {
		t.Errorf("a note in use shows a replacement: %+v", state)
	}
	if state := ReadProperties("a.md", "---\nstatus: deprecated\nsuperseded_by: ../../b.md\n---\n"); state.SupersededBy != "../../b.md" {
		t.Errorf("a link that leads out: %+v", state)
	}
}

// Two indexes stop changes to the index, not to the notes.
func TestPropertiesWithTwoIndexes(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"index.md", "INDEX.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("# Index\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) < 2 {
		t.Skip("this disk ignores case")
	}
	if got, err := PlanProperties(root, "a.md", "# A\n", Properties{Type: ptr("guide")}, time.Now()); err != nil || !strings.Contains(got, "type: guide") {
		t.Errorf("%q, %v", got, err)
	}
}
