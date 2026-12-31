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
		"broken YAML":          {"---\na: [\n---\n", Properties{Type: ptr("x")}, ErrFrontmatter},
		"broken YAML, tags":    {"---\na: [\n---\n", Properties{Tags: ptr([]string{"x"})}, ErrFrontmatter},
		"flow block":           {"---\n{type: a, tags: [b]}\n---\n", Properties{Tags: ptr([]string{"x"})}, ErrFrontmatter},
		"text over lines":      {"---\ndescription: |\n  a\n  b\n---\n", Properties{Description: ptr("x")}, ErrFrontmatter},
		"comment on a tag":     {"---\ntags:\n  - a # why\n  - b\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"comment among tags":   {"---\ntags:\n  - a\n  # why\n  - b\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"anchor":               {"---\ntags: &t [a]\nx-t: *t\n---\n", Properties{Tags: ptr([]string{"b"})}, ErrFrontmatter},
		"sources on one line":  {"---\nsources: [{resource: a}]\n---\n", Properties{Sources: &[]Source{{"a", ""}, {"b", ""}}}, ErrFrontmatter},
		"comment in a source":  {"---\nsources:\n- resource: a\n  # why\n  by: me\n- resource: b\n---\n", Properties{Sources: &[]Source{{"b", ""}}}, ErrFrontmatter},
		"deprecated by hand":   {"# A\n", Properties{Status: ptr("deprecated")}, errStatus},
		"archived":             {"---\nstatus: deprecated\nx-skillshare-archived-at: 2027-01-01\n---\n", Properties{Status: ptr("stable")}, ErrRetired},
		"replaced":             {"---\nstatus: deprecated\nsuperseded_by: ./b.md\n---\n", Properties{Status: ptr("draft")}, ErrRetired},
		"an interval of years": {"# A\n", Properties{ReviewDays: ptr(MaxReviewDays + 1)}, errReviewDays},
		"a review in the past": {"# A\n", Properties{StaleAfter: ptr("2026-01-01")}, ErrReviewLater},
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
