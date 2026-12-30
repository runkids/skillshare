package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDetectPathOverlap_CrossRuntimeDiscovery(t *testing.T) {
	// codex's runtime reads ~/.agents/skills, which universal writes to.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"codex":     {Skills: &ResourceTargetConfig{Path: "~/.codex/skills"}},
		"universal": {Skills: &ResourceTargetConfig{Path: "~/.agents/skills"}},
	}, "")

	for _, want := range []string{"codex", "universal"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_ProjectCrossRuntimeDiscovery(t *testing.T) {
	// cursor's runtime reads a project's .claude/skills, which claude writes to.
	// Project targets resolve to absolute paths under the project root.
	root := t.TempDir()
	targets, err := ResolveProjectTargets(root, &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "cursor"}, {Name: "claude"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	involved := DetectPathOverlap(targets, root)

	for _, want := range []string{"cursor", "claude"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_AccountTargetCrossRuntimeDiscovery(t *testing.T) {
	// opencode-work is an account of opencode; its runtime reads ~/.claude/skills, which claude writes to.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"opencode-work": {Agent: "opencode", ConfigDir: "~/.config/opencode-work", Skills: &ResourceTargetConfig{Path: "~/.config/opencode-work/skills"}},
		"claude":        {Skills: &ResourceTargetConfig{Path: "~/.claude/skills"}},
	}, "")

	for _, want := range []string{"opencode-work", "claude"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_CodexAccountCrossRuntimeDiscovery(t *testing.T) {
	// codex-work is an account of codex; its runtime still reads universal's ~/.agents/skills.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"codex-work": {Agent: "codex", ConfigDir: "~/.codex-work", Skills: &ResourceTargetConfig{Path: "~/.codex-work/skills"}},
		"universal":  {Skills: &ResourceTargetConfig{Path: "~/.agents/skills"}},
	}, "")

	for _, want := range []string{"codex-work", "universal"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_CodexAccountDoesNotReadDefaultCodexSkills(t *testing.T) {
	// A custom target writing to ~/.codex/skills should not conflict with codex-work,
	// because codex-work reads ~/.codex-work/skills and ~/.agents/skills, not ~/.codex/skills.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"codex-work":   {Agent: "codex", ConfigDir: "~/.codex-work", Skills: &ResourceTargetConfig{Path: "~/.codex-work/skills"}},
		"other-writer": {Skills: &ResourceTargetConfig{Path: "~/.codex/skills"}},
	}, "")

	if slices.Contains(involved, "codex-work") {
		t.Errorf("DetectPathOverlap = %v, unexpectedly contains codex-work for ~/.codex/skills", involved)
	}
}

func TestDetectPathOverlap_CodexSharesUniversalPath(t *testing.T) {
	// Default codex path is universal's ~/.agents/skills — a shared-primary overlap.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"codex":     {Skills: &ResourceTargetConfig{Path: "~/.agents/skills"}},
		"universal": {Skills: &ResourceTargetConfig{Path: "~/.agents/skills"}},
	}, "")

	for _, want := range []string{"codex", "universal"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_LegacyGoosePathStillWarns(t *testing.T) {
	// A config written before the default moved keeps goose on its own path;
	// goose still reads universal's ~/.agents/skills, so the warning must stay.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"goose":     {Skills: &ResourceTargetConfig{Path: "~/.config/goose/skills"}},
		"universal": {Skills: &ResourceTargetConfig{Path: "~/.agents/skills"}},
	}, "")

	for _, want := range []string{"goose", "universal"} {
		if !slices.Contains(involved, want) {
			t.Errorf("DetectPathOverlap = %v, missing %s", involved, want)
		}
	}
}

func TestDetectPathOverlap_IgnoresScannerOwnPath(t *testing.T) {
	// claude's runtime scans its own ~/.claude/skills; that is not an overlap
	// with the unrelated target writing elsewhere.
	involved := DetectPathOverlap(map[string]TargetConfig{
		"claude": {Skills: &ResourceTargetConfig{Path: "~/.claude/skills"}},
		"junie":  {Skills: &ResourceTargetConfig{Path: "~/.junie/skills"}},
	}, "")

	if len(involved) != 0 {
		t.Errorf("expected no overlap, got %v", involved)
	}
}

func TestSkillsFolderConflicts_DifferentFilters(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"universal": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Exclude: []string{"feature-radar*"}}},
		"codex":     {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills/"}},
		"claude":    {Skills: &ResourceTargetConfig{Path: "/tmp/claude/skills"}},
	}, "", "")
	want := []SkillsFolderConflict{{Path: "/tmp/agents/skills", Targets: []string{"codex", "universal"}, Keep: "universal", Stop: []string{"codex"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

// Regression for #1859: targets that meet in one folder through a link removed
// each other's skills on every sync, and nothing said so.
func TestSkillsFolderConflicts_FolderReachedThroughALink(t *testing.T) {
	dir := t.TempDir()
	own, link, source := filepath.Join(dir, "claude"), filepath.Join(dir, "agents"), filepath.Join(dir, "source")
	for _, d := range []string{own, source} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for l, to := range map[string]string{link: own, filepath.Join(dir, "s1"): source, filepath.Join(dir, "s2"): source} {
		if err := os.Symlink(to, l); err != nil {
			t.Skipf("symlink not supported: %v", err)
		}
	}
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"claude":    {Skills: &ResourceTargetConfig{Path: own, Include: []string{"a*"}}},
		"universal": {Skills: &ResourceTargetConfig{Path: link, Include: []string{"b*"}}},
		// Left from symlink mode, so the next sync gives each its own folder.
		"one": {Skills: &ResourceTargetConfig{Path: filepath.Join(dir, "s1")}},
		"two": {Skills: &ResourceTargetConfig{Path: filepath.Join(dir, "s2"), Include: []string{"x"}}},
	}, "", source)
	want := []SkillsFolderConflict{{Path: own, Targets: []string{"claude", "universal"}, Keep: "universal", Stop: []string{"claude"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

// Two targets with one path stay one group when that path is a link and only
// one of them is in symlink mode.
func TestSkillsFolderConflicts_OnePathThatIsALink(t *testing.T) {
	dir := t.TempDir()
	real, link := filepath.Join(dir, "real"), filepath.Join(dir, "link")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"a": {Skills: &ResourceTargetConfig{Path: link, Mode: "symlink"}},
		"b": {Skills: &ResourceTargetConfig{Path: link}},
	}, "", filepath.Join(dir, "source"))
	want := []SkillsFolderConflict{{Path: link, Targets: []string{"a", "b"}, Keep: "a", Stop: []string{"b"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

func TestSkillsFolderConflicts_SameSettingsNoConflict(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"universal": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Include: []string{"a", "b"}}},
		"codex":     {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Include: []string{"b", "a"}}},
	}, "", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict, got %+v", got)
	}
}

func TestSkillsFolderConflicts_DifferentFiltersKeepsFirstName(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"warp":  {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Include: []string{"x*"}}},
		"amp":   {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills"}},
		"witsy": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills"}},
	}, "", "")
	want := []SkillsFolderConflict{{Path: "/tmp/agents/skills", Targets: []string{"amp", "warp", "witsy"}, Keep: "amp", Stop: []string{"warp", "witsy"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

func TestSkillsFolderConflicts_KeepsTheProjectTargetWithoutSkills(t *testing.T) {
	// app@claude only prunes the folder, and its skills cannot be turned off.
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"amp":        {Skills: &ResourceTargetConfig{Path: "/tmp/app/.claude/skills"}},
		"app@claude": {Skills: &ResourceTargetConfig{Path: "/tmp/app/.claude/skills", Exclude: []string{"*"}}, projectRoot: "/tmp/app", noSkills: true},
	}, "", "")
	want := []SkillsFolderConflict{{Path: "/tmp/app/.claude/skills", Targets: []string{"amp", "app@claude"}, Keep: "app@claude", Stop: []string{"amp"}, KeepWritesNoSkills: true}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

func TestSkillsFolderConflicts_DifferentTargetNaming(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"aflat": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "merge", TargetNaming: "flat"}},
		"bstd":  {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "merge", TargetNaming: "standard"}},
	}, "", "")
	want := []SkillsFolderConflict{{Path: "/tmp/agents/skills", Targets: []string{"aflat", "bstd"}, Keep: "aflat", Stop: []string{"bstd"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

func TestSkillsFolderConflicts_DifferentMode(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"amerge": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "merge"}},
		"bcopy":  {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "copy"}},
	}, "", "")
	want := []SkillsFolderConflict{{Path: "/tmp/agents/skills", Targets: []string{"amerge", "bcopy"}, Keep: "amerge", Stop: []string{"bcopy"}}}
	if !slices.EqualFunc(got, want, conflictEqual) {
		t.Errorf("SkillsFolderConflicts = %+v, want %+v", got, want)
	}
}

func TestSkillsFolderConflicts_SymlinkIgnoresTargetNaming(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"aflat": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "symlink", TargetNaming: "flat"}},
		"bstd":  {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", TargetNaming: "standard"}},
	}, "symlink", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict, got %+v", got)
	}
}

func TestSkillsFolderConflicts_SymlinkIgnoresFilters(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"universal": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "symlink", Exclude: []string{"x"}}},
		"codex":     {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "symlink"}},
	}, "", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict, got %+v", got)
	}
}

func TestSkillsFolderConflicts_UnsetEqualsDefault(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"unset":    {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills"}},
		"explicit": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "merge", TargetNaming: "flat"}},
	}, "", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict, got %+v", got)
	}
}

func TestSkillsFolderConflicts_UnsetModeInheritsDefault(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"unset":    {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills"}},
		"explicit": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Mode: "copy"}},
	}, "copy", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict, got %+v", got)
	}
}

func TestSkillsFolderConflicts_IgnoresSkillsOff(t *testing.T) {
	got := SkillsFolderConflicts(map[string]TargetConfig{
		"universal": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills", Exclude: []string{"x"}}},
		"codex":     disabledAt("/tmp/agents/skills"),
	}, "", "")
	if len(got) != 0 {
		t.Errorf("expected no conflict with skills off, got %+v", got)
	}
}

func conflictEqual(a, b SkillsFolderConflict) bool {
	return filepath.ToSlash(a.Path) == filepath.ToSlash(b.Path) && a.Keep == b.Keep && slices.Equal(a.Targets, b.Targets) && slices.Equal(a.Stop, b.Stop) && a.KeepWritesNoSkills == b.KeepWritesNoSkills
}

func TestSkillsSharedWith(t *testing.T) {
	targets := map[string]TargetConfig{
		"universal": {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills"}},
		"codex":     {Skills: &ResourceTargetConfig{Path: "/tmp/agents/skills/"}},
		"off":       disabledAt("/tmp/agents/skills"),
		"claude":    {Skills: &ResourceTargetConfig{Path: "/tmp/claude/skills"}},
	}
	if got := SkillsSharedWith(targets, "universal"); !slices.Equal(got, []string{"codex"}) {
		t.Errorf("SkillsSharedWith(universal) = %v, want [codex]", got)
	}
	if got := SkillsSharedWith(targets, "off"); got != nil {
		t.Errorf("SkillsSharedWith(off) = %v, want nil for a target with skills off", got)
	}
	if got := SkillsSharedWith(targets, "claude"); got != nil {
		t.Errorf("SkillsSharedWith(claude) = %v, want nil", got)
	}
}

func TestDetectPathOverlap_RegisteredProjectMatchesProjectMode(t *testing.T) {
	// A project in the global config overlaps as its tools do in project mode.
	overlapped := false
	for _, tools := range [][]string{{"claude", "goose"}, {"claude", "opencode"}, {"claude", "omp"}, {"claude", "jcode"}, {"claude", "cursor"}, {"claude", "gemini"}} {
		t.Run(strings.Join(tools, "+"), func(t *testing.T) {
			cfg, root, err := loadWithProjects(t, "  $ROOT/app:\n    targets: ["+strings.Join(tools, ", ")+"]\n    skills: {}\n", "app")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, name := range DetectPathOverlap(cfg.Targets, "") {
				_, tool, _ := SplitProjectTarget(name)
				got = append(got, tool)
			}
			var entries []ProjectTargetEntry
			for _, tool := range tools {
				entries = append(entries, ProjectTargetEntry{Name: tool})
			}
			projectRoot := filepath.Join(root, "app")
			targets, err := ResolveProjectTargets(projectRoot, &ProjectConfig{Targets: entries})
			if err != nil {
				t.Fatal(err)
			}
			want := DetectPathOverlap(targets, projectRoot)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("registered project overlaps %v, project mode %v", got, want)
			}
			overlapped = overlapped || len(want) > 0
		})
	}
	if !overlapped {
		t.Error("no case overlapped, so the comparison proves nothing")
	}
}

func TestDetectPathOverlap_RegisteredProjectGroupReadsAsEachTool(t *testing.T) {
	// codex and goose share .agents/skills as one target; goose also reads .claude/skills.
	cfg, _, err := loadWithProjects(t, "  $ROOT/app:\n    targets: [claude, codex, goose]\n    skills: {}\n", "app")
	if err != nil {
		t.Fatal(err)
	}
	if got := DetectPathOverlap(cfg.Targets, ""); len(got) != 2 || !slices.Contains(got, "app@claude") {
		t.Errorf("DetectPathOverlap = %v, want app@claude and the .agents/skills target", got)
	}
}

func TestDetectPathOverlap_RegisteredProjectsStayApart(t *testing.T) {
	cases := map[string]string{
		"two projects": "  $ROOT/one:\n    targets: [claude]\n    skills: {}\n  $ROOT/two:\n    targets: [goose]\n    skills: {}\n",
		// Without skills, the project's targets sync none, so no folder holds any.
		"agents only": "  $ROOT/one:\n    targets: [claude, goose]\n    agents: {}\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, _, err := loadWithProjects(t, body, "one", "two")
			if err != nil {
				t.Fatal(err)
			}
			if got := DetectPathOverlap(cfg.Targets, ""); len(got) != 0 {
				t.Errorf("DetectPathOverlap = %v, want none", got)
			}
		})
	}
}

// DetectPathOverlap names every target in a skills folder overlap.
func DetectPathOverlap(targets map[string]TargetConfig, projectRoot string) []string {
	var involved []string
	for _, o := range SkillsFolderOverlaps(targets, projectRoot) {
		if o.Scanner != "" {
			involved = append(involved, o.Scanner)
		}
		involved = append(involved, o.Writers...)
	}
	slices.Sort(involved)
	return slices.Compact(involved)
}
