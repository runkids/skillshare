package toggle

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func source(t *testing.T, agent bool, files map[string]string) Source {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return Source{Agent: agent, Root: root}
}

func lines(t *testing.T, src Source, arg string, enable bool) []string {
	t.Helper()
	set, err := src.Discover()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := set.Lines(arg, enable)
	return got
}

func TestApply_BlockedNamesTheFileThatDecides(t *testing.T) {
	src := source(t, false, map[string]string{
		"frontend/react-ui/SKILL.md": "# ui",
		".skillignore":               "frontend/\n",
		"_team/.git/HEAD":            "ref: refs/heads/main\n",
		"_team/foo/SKILL.md":         "# foo",
		"_team/.skillignore":         "foo\n",
	})
	res, err := src.Apply(true, nil, []string{"frontend/react-ui", "_team/foo"})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"another rule in .skillignore or .skillignore.local", "_team/.skillignore"} {
		if msg := res.Items[i].Blocked; !strings.Contains(msg, want) {
			t.Errorf("%s: Blocked = %q, want it to name %q", res.Items[i].RelPath, msg, want)
		}
	}
}

func TestApply_DisableOverriddenByNegation(t *testing.T) {
	src := source(t, true, map[string]string{"mine.md": "# m", ".agentignore.local": "!mine.md\n"})
	res, err := src.Apply(false, []string{"mine.md"}, []string{"mine.md"})
	if err != nil {
		t.Fatal(err)
	}
	if msg := res.Items[0].Blocked; !strings.Contains(msg, "still enabled") {
		t.Errorf("Blocked = %q, want still enabled", msg)
	}
}

// A "!" rule keeps the agent enabled, so the line disable wrote does nothing.
func TestApply_DisableOverriddenByNegationLeavesNoLine(t *testing.T) {
	src := source(t, true, map[string]string{"mine.md": "# m", ".agentignore.local": "!mine.md\n"})
	if _, err := src.Apply(false, []string{"mine.md"}, []string{"mine.md"}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(src.IgnorePath()); strings.Contains(string(data), "mine.md") {
		t.Errorf(".agentignore = %q, want no mine.md line", data)
	}
}

func TestApply_ReportsTheLinesThatChangedAnItem(t *testing.T) {
	src := source(t, false, map[string]string{"group/inner/SKILL.md": "# i", ".skillignore": "group/inner\n"})
	res, err := src.Apply(true, []string{"inner", "group/inner"}, []string{"group/inner"})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Items[0]; got.Blocked != "" || !slices.Equal(got.Lines, []string{"group/inner"}) {
		t.Errorf("outcome = %+v, want enabled by the group/inner line", got)
	}
}

func TestItemLines(t *testing.T) {
	src := source(t, false, map[string]string{
		"solo/one/SKILL.md": "# o",
		"a/dup/SKILL.md":    "# d",
		"b/dup/SKILL.md":    "# d",
		"top/SKILL.md":      "# t",
	})
	set, err := src.Discover()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		relPaths []string
		enable   bool
		want     []string
	}{
		{[]string{"solo/one"}, true, []string{"solo/one", "/solo/one", "one"}},
		{[]string{"solo/one"}, false, []string{"solo/one"}},
		{[]string{"a/dup"}, true, []string{"a/dup", "/a/dup"}}, // "dup" also disables b/dup
		{[]string{"a/dup", "b/dup"}, true, []string{"a/dup", "b/dup", "/a/dup", "dup", "/b/dup"}},
		{[]string{"top"}, true, []string{"top", "/top"}},
	} {
		if got := set.ItemLines(tc.relPaths, tc.enable); !slices.Equal(got, tc.want) {
			t.Errorf("ItemLines(%q, %v) = %v, want %v", tc.relPaths, tc.enable, got, tc.want)
		}
	}
}

func TestLines(t *testing.T) {
	skills := map[string]string{
		"frontend/react-ui/SKILL.md": "# ui",
		"react-ui/SKILL.md":          "# ui",
		"archive/old/SKILL.md":       "# old",
		"group/inner/SKILL.md":       "# i",
		"other/inner/SKILL.md":       "# i",
	}
	agents := map[string]string{
		"reviewer.md":      "# r",
		"team/helper.md":   "# h",
		"rev.md":           "---\nname: critic\n---\n",
		"sub/reviewer2.md": "# r2",
	}
	for _, tc := range []struct {
		name   string
		agent  bool
		arg    string
		enable bool
		want   []string
	}{
		{"glob is written as typed", false, "draft-*", false, []string{"draft-*"}},
		{"glob is removed as typed", false, "draft-*", true, []string{"draft-*"}},
		{"folder is written as typed", false, "group", false, []string{"group"}},
		{"enable removes both forms of a folder", false, "group", true, []string{"group", "/group"}},
		{"enable removes the .md forms of a removed agent", true, "gone", true, []string{"gone", "/gone", "gone.md", "/gone.md"}},
		{"top-level name another skill nests is anchored", false, "react-ui", false, []string{"/react-ui"}},
		{"skill flat name writes the relPath", false, "archive__old", false, []string{"archive/old"}},
		{"enable removes the relPath line of every skill a folder name names", false, "inner", true, []string{"inner", "group/inner", "other/inner", "/group/inner", "/other/inner"}},
		{"exact relPath names that skill alone", false, "react-ui", true, []string{"react-ui", "/react-ui"}},
		{"agent without .md gets .md", true, "reviewer", false, []string{"reviewer.md"}},
		{"nested agent without .md gets .md", true, "team/helper", false, []string{"team/helper.md"}},
		{"agent frontmatter name writes the relPath", true, "critic", false, []string{"rev.md"}},
		{"agent flat name writes the relPath", true, "sub__reviewer2.md", false, []string{"sub/reviewer2.md"}},
		{"nested agent file name with .md names it", true, "reviewer2.md", true, []string{"reviewer2.md", "sub/reviewer2.md", "/sub/reviewer2.md"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := skills
			if tc.agent {
				files = agents
			}
			if got := lines(t, source(t, tc.agent, files), tc.arg, tc.enable); !slices.Equal(got, tc.want) {
				t.Errorf("Lines(%q) = %v, want %v", tc.arg, got, tc.want)
			}
		})
	}
}

// A bare "tdd" line matches a folder of that name at any depth, so disabling
// the top-level copy of a skill installed twice would disable the other copy too.
func TestLines_TopLevelNameSharedWithNestedSkillIsAnchored(t *testing.T) {
	src := source(t, false, map[string]string{"tdd/SKILL.md": "# t", "matt-pocock/tdd/SKILL.md": "# t"})
	got := lines(t, src, "tdd", false)
	if !slices.Equal(got, []string{"/tdd"}) {
		t.Fatalf("Lines = %q, want [/tdd]", got)
	}
	if _, err := src.Apply(false, got, []string{"tdd"}); err != nil {
		t.Fatal(err)
	}
	assertDisabled(t, src, map[string]bool{"tdd": true, "matt-pocock/tdd": false})
}

func TestItemLines_TopLevelNameSharedWithNestedSkillIsAnchored(t *testing.T) {
	src := source(t, false, map[string]string{"tdd/SKILL.md": "# t", "matt-pocock/tdd/SKILL.md": "# t"})
	set, err := src.Discover()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := src.Apply(false, set.ItemLines([]string{"tdd"}, false), []string{"tdd"}); err != nil {
		t.Fatal(err)
	}
	assertDisabled(t, src, map[string]bool{"tdd": true, "matt-pocock/tdd": false})

	res, err := src.Apply(true, set.ItemLines([]string{"tdd"}, true), []string{"tdd"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Items[0].Blocked != "" || !slices.Equal(res.Items[0].Lines, []string{"/tdd"}) {
		t.Errorf("enable outcome = %+v, want /tdd removed", res.Items[0])
	}
	assertDisabled(t, src, map[string]bool{"tdd": false, "matt-pocock/tdd": false})
}

// Moving a top-level skill disabled with "/tdd" into a folder keeps the anchor,
// so enabling it must remove "/new/tdd" as well as "new/tdd".
func TestEnable_RemovesAnchoredLineOfNestedItem(t *testing.T) {
	for name, enableLines := range map[string]func(*Set) []string{
		"cli":       func(set *Set) []string { got, _ := set.Lines("new/tdd", true); return got },
		"dashboard": func(set *Set) []string { return set.ItemLines([]string{"new/tdd"}, true) },
	} {
		t.Run(name, func(t *testing.T) {
			src := source(t, false, map[string]string{
				"new/tdd/SKILL.md":         "# t",
				"matt-pocock/tdd/SKILL.md": "# t",
				".skillignore":             "/new/tdd\n",
			})
			assertDisabled(t, src, map[string]bool{"new/tdd": true, "matt-pocock/tdd": false})
			set, err := src.Discover()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := src.Apply(true, enableLines(set), []string{"new/tdd"}); err != nil {
				t.Fatal(err)
			}
			assertDisabled(t, src, map[string]bool{"new/tdd": false, "matt-pocock/tdd": false})
		})
	}
}

func assertDisabled(t *testing.T, src Source, want map[string]bool) {
	t.Helper()
	set, err := src.Discover()
	if err != nil {
		t.Fatal(err)
	}
	for rel, disabled := range want {
		if got := set.byRelPath[rel].Disabled; got != disabled {
			t.Errorf("%s disabled = %v, want %v", rel, got, disabled)
		}
	}
}

// Preview must report what Apply then does, and write nothing.
func TestPreview_MatchesApply(t *testing.T) {
	team := map[string]string{"_team/.git/HEAD": "ref: refs/heads/main\n", "_team/foo/SKILL.md": "# foo"}
	with := func(base map[string]string, extra map[string]string) map[string]string {
		files := maps.Clone(base)
		maps.Copy(files, extra)
		return files
	}
	for _, tc := range []struct {
		name   string
		agent  bool
		files  map[string]string
		enable bool
		args   []string
	}{
		{"disable with no ignore file", false, map[string]string{"alpha/SKILL.md": "# a"}, false, []string{"alpha"}},
		{"disable a repeated name", false, map[string]string{"alpha/SKILL.md": "# a"}, false, []string{"alpha", "alpha"}},
		{"disable an already disabled skill", false, map[string]string{"alpha/SKILL.md": "# a", ".skillignore": "alpha\n"}, false, []string{"alpha"}},
		{"disable with a glob", false, map[string]string{"alpha/SKILL.md": "# a", "beta/SKILL.md": "# b"}, false, []string{"al*"}},
		{"enable a skill a .local rule disables", false, map[string]string{"gamma/SKILL.md": "# g", ".skillignore.local": "gamma\n"}, true, []string{"gamma"}},
		{"enable a skill a glob disables", false, map[string]string{"alpha/SKILL.md": "# a", ".skillignore": "al*\n"}, true, []string{"alpha"}},
		{"enable a skill a folder rule disables", false, map[string]string{"frontend/ui/SKILL.md": "# ui", ".skillignore": "frontend/\n"}, true, []string{"frontend/ui"}},
		{"enable removes path lines", false, map[string]string{"group/inner/SKILL.md": "# i", ".skillignore": "inner\ngroup/inner\n"}, true, []string{"inner"}},
		{"enable a skill its repo disables", false, with(team, map[string]string{"_team/.skillignore": "foo\n"}), true, []string{"_team/foo"}},
		{"disable a skill in a tracked repo", false, team, false, []string{"_team/foo"}},
		{"enable a skill in a folder that is not a repo", false, map[string]string{"_foo/bar/SKILL.md": "# b", "_foo/.skillignore": "bar\n"}, true, []string{"_foo/bar"}},
		{"enable an enabled agent", true, map[string]string{"mine.md": "# m"}, true, []string{"mine.md"}},
		{"disable an agent a .local negation keeps", true, map[string]string{"mine.md": "# m", ".agentignore.local": "!mine.md\n"}, false, []string{"mine.md"}},
		{"disable an agent past a negation in the main file", true, map[string]string{"mine.md": "# m", ".agentignore": "!mine.md\n"}, false, []string{"mine.md"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			preview, applied := source(t, tc.agent, tc.files), source(t, tc.agent, tc.files)
			set, err := preview.Discover()
			if err != nil {
				t.Fatal(err)
			}
			var lines, rels []string
			for _, arg := range tc.args {
				l, items := set.Lines(arg, tc.enable)
				lines = append(lines, l...)
				for _, it := range items {
					rels = append(rels, it.RelPath)
				}
			}
			before, _ := os.ReadFile(preview.IgnorePath())
			got := preview.Preview(set, tc.enable, lines, rels)
			if after, _ := os.ReadFile(preview.IgnorePath()); !bytes.Equal(before, after) {
				t.Errorf("Preview wrote %q", after)
			}
			want, err := applied.Apply(tc.enable, lines, rels)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Preview = %+v\nApply   = %+v", got, want)
			}
		})
	}
}

func TestAgentSelection(t *testing.T) {
	set, err := source(t, true, map[string]string{
		"team/guide.md":  "# Nested",
		"team__guide.md": "# Literal",
		"a/check.MD":     "# Check",
		"b/check.MD":     "# Check",
		"a/lint.Md":      "# Lint",
		"b/other.md":     "---\nname: lint.Md\n---\n",
	}).Discover()
	if err != nil {
		t.Fatal(err)
	}
	if items := set.Named("team__guide.md"); len(items) != 1 || items[0].RelPath != "team__guide.md" {
		t.Errorf("expected the exact path, got %v", items)
	}
	if items := set.Named("check.MD"); len(items) != 2 {
		t.Errorf("expected both check.MD files, got %v", items)
	}
	if err := set.ValidateName("lint.Md"); err == nil {
		t.Error("expected a filename and frontmatter alias to be ambiguous")
	}
}

func TestValidateName(t *testing.T) {
	set, err := source(t, true, map[string]string{
		"a/guide.md": "# Guide",
		"b/guide.md": "# Guide",
		"c/x.md":     "---\nname: guide\n---\n",
		"a/rev.md":   "---\nname: critic\n---\n",
		"b/check.md": "---\nname: critic\n---\n",
		"d/lint.md":  "---\nname: helper\n---\n",
		"e/y.md":     "---\nname: lint\n---\n",
	}).Discover()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"guide.md", "lint.md", "a/rev", "a/rev.md", "b__check.md"} {
		if err := set.ValidateName(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"guide", "lint", "critic"} {
		if err := set.ValidateName(name); err == nil {
			t.Errorf("%s: expected ambiguous agent name", name)
		}
	}
	set, err = source(t, true, map[string]string{
		"a/guide.md": "---\nname: guide\n---\n",
		"b/guide.md": "---\nname: guide\n---\n",
	}).Discover()
	if err != nil {
		t.Fatal(err)
	}
	if err := set.ValidateName("guide"); err != nil {
		t.Errorf("guide declared only by guide.md files: %v", err)
	}
}

// Issue 1449: each line was a separate rewrite of the ignore file, compared
// with every item. Bytes allocated show that growth without timing anything.
func TestToggle_WorkGrowsInStepWithTheNames(t *testing.T) {
	allocated := func(n int, enable, preview bool) float64 {
		files := map[string]string{".skillignore": "# mine\n"}
		var args []string
		for i := range n {
			name := fmt.Sprintf("note-%04d", i)
			files[name+"/SKILL.md"] = "# n"
			args = append(args, name)
			if enable {
				files[".skillignore"] += name + "\n"
			}
		}
		src := source(t, false, files)
		set, err := src.Discover()
		if err != nil {
			t.Fatal(err)
		}
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		var lines, rels []string
		for _, arg := range args {
			l, items := set.Lines(arg, enable)
			lines = append(lines, l...)
			rels = append(rels, items[0].RelPath)
		}
		var res Result
		if preview {
			res = src.Preview(set, enable, lines, rels)
		} else if res, err = src.Apply(enable, lines, rels); err != nil {
			t.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		if len(res.Changed) != n || len(res.Items) != n {
			t.Fatalf("changed %d lines for %d items, want %d", len(res.Changed), len(res.Items), n)
		}
		return float64(after.TotalAlloc - before.TotalAlloc)
	}
	for _, tc := range []struct {
		name            string
		enable, preview bool
	}{{"disable", false, false}, {"enable", true, false}, {"disable preview", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			if growth := allocated(800, tc.enable, tc.preview) / allocated(100, tc.enable, tc.preview); growth > 16 {
				t.Errorf("8 times the names allocated %.0f times the memory", growth)
			}
		})
	}
}

// A batch keeps the first-seen order, writes a repeated line once and takes
// back only the lines that disable nothing.
func TestApply_BatchWritesEachLineOnce(t *testing.T) {
	src := source(t, false, map[string]string{
		"a/SKILL.md": "# a", "b/SKILL.md": "# b", "g/c/SKILL.md": "# c",
		".skillignore": "# mine\nb", ".skillignore.local": "!a\n",
	})
	res, err := src.Apply(false, []string{"g/c", "a", "b", "c", "g/c"}, []string{"g/c", "a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(src.IgnorePath()); string(data) != "# mine\nb\ng/c\nc\n" {
		t.Errorf("ignore file = %q", data)
	}
	if want := map[string]bool{"g/c": true, "c": true}; !maps.Equal(res.Changed, want) {
		t.Errorf("Changed = %v, want %v", res.Changed, want)
	}
	if got := res.Items[0].Lines; !slices.Equal(got, []string{"g/c", "c", "g/c"}) {
		t.Errorf("lines of g/c = %q", got)
	}
}
