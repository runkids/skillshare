package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
)

// crossScopeFixture returns a global claude target at Claude's global skills
// folder and a project claude target, each selecting the given skills.
func crossScopeFixture(t *testing.T) (home string, global, project func(skills ...DiscoveredSkill) ScopedTargets) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)   // os.UserHomeDir on Windows
	t.Setenv("XDG_CONFIG_HOME", "") // so ~/.config moves with HOME
	t.Setenv("OPENCODE_CONFIG_DIR", "")
	target := func(path string) map[string]config.TargetConfig {
		return map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{Path: path, Mode: "merge", TargetNaming: "standard"}}}
	}
	global = func(skills ...DiscoveredSkill) ScopedTargets {
		return ScopedTargets{Skills: skills, Targets: target(filepath.Join(home, ".claude", "skills"))}
	}
	project = func(skills ...DiscoveredSkill) ScopedTargets {
		return ScopedTargets{Skills: skills, Targets: target(filepath.Join(home, "app", ".claude", "skills")), Root: filepath.Join(home, "app")}
	}
	return home, global, project
}

func writeSkillBody(t *testing.T, s DiscoveredSkill, name, body string) DiscoveredSkill {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.SourcePath, "SKILL.md"), []byte("---\nname: "+name+"\n---\n"+body), 0644); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCrossScopeNames_DifferentSkillsShareAName(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")

	got := CrossScopeNames(global(g), project(p))

	want := CrossScopeName{Tool: "claude", Name: "review", ProjectTarget: "claude", ProjectSkill: "review", GlobalTarget: "claude", GlobalSkill: "review"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
}

func TestCrossScopeNames_SameSkillInBothScopes(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	s := createTempSkill(t, t.TempDir(), "review", "review")

	if got := CrossScopeNames(global(s), project(s)); len(got) != 0 {
		t.Fatalf("got %+v, want none for one skill synced to both scopes", got)
	}
}

func TestCrossScopeNames_IdenticalCopies(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	g := createTempSkill(t, t.TempDir(), "review", "review")
	p := createTempSkill(t, t.TempDir(), "review", "review")

	if got := CrossScopeNames(global(g), project(p)); len(got) != 0 {
		t.Fatalf("got %+v, want none for identical copies", got)
	}
}

func TestCrossScopeNames_GlobalFolderTheToolDoesNotRead(t *testing.T) {
	home, _, project := crossScopeFixture(t)
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")
	custom := ScopedTargets{Skills: []DiscoveredSkill{g}, Targets: map[string]config.TargetConfig{
		"notes": {Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, "notes", "skills"), Mode: "merge", TargetNaming: "standard"}},
	}}

	if got := CrossScopeNames(custom, project(p)); len(got) != 0 {
		t.Fatalf("got %+v, want none: no tool reads the custom global folder", got)
	}
}

// Under flat naming team/review syncs as team__review, but its name: is still
// review, so a tool that loads skills by name: sees it next to the global one.
func TestCrossScopeNames_MatchesByNameField(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "team/review", "review"), "review", "project")
	p.FlatName = "team__review"
	proj := project(p)
	proj.Targets["claude"].Skills.TargetNaming = "flat"

	got := CrossScopeNames(global(g), proj)

	if len(got) != 1 || got[0].Name != "review" || got[0].ProjectSkill != "team/review" {
		t.Fatalf("got %+v, want team/review sharing review", got)
	}
}

// Both scopes sync the same two skills named foo. The clash inside one scope
// is shared_skill_names' finding, not a cross-scope one.
func TestCrossScopeNames_SameSkillsUnderSeveralNames(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	dir := t.TempDir()
	foo := writeSkillBody(t, createTempSkill(t, dir, "foo", "foo"), "foo", "top")
	team := writeSkillBody(t, createTempSkill(t, dir, "team/foo", "foo"), "foo", "team")
	team.FlatName = "team__foo"
	g, p := global(foo, team), project(foo, team)
	g.Targets["claude"].Skills.TargetNaming = "flat"
	p.Targets["claude"].Skills.TargetNaming = "flat"

	if got := CrossScopeNames(g, p); len(got) != 0 {
		t.Fatalf("got %+v, want none: both scopes hold the same skills", got)
	}
}

// A prefixed copy of team/foo gets name: team-foo, so the tool never sees it
// as foo.
func TestCrossScopeNames_PrefixedCopyName(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	team := writeSkillBody(t, createTempSkill(t, t.TempDir(), "_team/foo", "foo"), "foo", "global")
	team.IsInRepo, team.RepoRelPath = true, "_team"
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "foo", "foo"), "foo", "project")
	g := global(team)
	g.Targets["claude"].Skills.Mode, g.Targets["claude"].Skills.TargetNaming = "copy", "prefixed" // prefixed is copy-only

	if got := CrossScopeNames(g, project(p)); len(got) != 0 {
		t.Fatalf("got %+v, want none: the global copy is named team-foo", got)
	}
}

// The project copy matches one global review but not the other, and the tool
// still has two different skills named review.
func TestCrossScopeNames_IdenticalToOneOfSeveral(t *testing.T) {
	_, global, project := crossScopeFixture(t)
	dir := t.TempDir()
	copied := writeSkillBody(t, createTempSkill(t, dir, "a/review", "review"), "review", "team")
	copied.FlatName = "a__review"
	other := writeSkillBody(t, createTempSkill(t, dir, "review", "review"), "review", "personal")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "team")
	g := global(copied, other)
	g.Targets["claude"].Skills.TargetNaming = "flat"

	got := CrossScopeNames(g, project(p))

	if len(got) != 1 || got[0].GlobalSkill != "review" {
		t.Fatalf("got %+v, want a clash with the personal review", got)
	}
}

// OpenCode also reads a project's .claude/skills, so a project skill written
// for Claude clashes with a different skill in OpenCode's global folder.
func TestCrossScopeNames_ToolReadsAnotherTargetsProjectFolder(t *testing.T) {
	home, _, project := crossScopeFixture(t)
	for _, v := range []string{"OPENCODE_DISABLE_CLAUDE_CODE_SKILLS", "OPENCODE_DISABLE_CLAUDE_CODE", "OPENCODE_DISABLE_EXTERNAL_SKILLS"} {
		t.Setenv(v, "")
	}
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")
	opencode := ScopedTargets{Skills: []DiscoveredSkill{g}, Targets: map[string]config.TargetConfig{
		"opencode": {Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, ".config", "opencode", "skills"), Mode: "merge", TargetNaming: "standard"}},
	}}

	got := CrossScopeNames(opencode, project(p))

	want := CrossScopeName{Tool: "opencode", Name: "review", ProjectTarget: "claude", ProjectSkill: "review", GlobalTarget: "opencode", GlobalSkill: "review"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
}

// An account target reads its own config directory's skills folder, so a skill
// synced there clashes with a project skill the Agent also reads.
func TestCrossScopeNames_AccountTargetReadsItsOwnFolder(t *testing.T) {
	home, _, project := crossScopeFixture(t)
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")
	dir := filepath.Join(home, ".claude-work")
	account := ScopedTargets{Skills: []DiscoveredSkill{g}, Targets: map[string]config.TargetConfig{
		"claude-work": {Agent: "claude", ConfigDir: dir, Skills: &config.ResourceTargetConfig{Path: filepath.Join(dir, "skills"), Mode: "merge", TargetNaming: "standard"}},
	}}

	got := CrossScopeNames(account, project(p))

	want := CrossScopeName{Tool: "claude-work", Name: "review", ProjectTarget: "claude", ProjectSkill: "review", GlobalTarget: "claude-work", GlobalSkill: "review"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %+v, want [%+v]", got, want)
	}
}

// A symlink-mode account target is skipped, as a symlink-mode target is, even
// where it reads another target's folder: codex-work reads universal's.
func TestCrossScopeNames_SymlinkModeAccountIsSkipped(t *testing.T) {
	home, _, _ := crossScopeFixture(t)
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")
	merge := func(path string) *config.ResourceTargetConfig {
		return &config.ResourceTargetConfig{Path: path, Mode: "merge", TargetNaming: "standard"}
	}
	dir := filepath.Join(home, ".codex-work")
	global := ScopedTargets{Skills: []DiscoveredSkill{g}, Targets: map[string]config.TargetConfig{
		"universal":  {Skills: merge(filepath.Join(home, ".agents", "skills"))},
		"codex-work": {Agent: "codex", ConfigDir: dir, Skills: &config.ResourceTargetConfig{Path: filepath.Join(dir, "skills"), Mode: "symlink"}},
	}}
	root := filepath.Join(home, "app")
	project := ScopedTargets{Skills: []DiscoveredSkill{p}, Root: root, Targets: map[string]config.TargetConfig{
		"universal": {Skills: merge(filepath.Join(root, ".agents", "skills"))},
	}}

	for _, c := range CrossScopeNames(global, project) {
		if c.Tool == "codex-work" {
			t.Fatalf("symlink-mode account checked: %+v", c)
		}
	}
}

// An account may name its Agent by an alias; it reads what the Agent reads:
// an oh-my-pi account reads universal's folder and a project's .claude/skills.
func TestCrossScopeNames_AccountAgentAlias(t *testing.T) {
	home, _, project := crossScopeFixture(t)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	g := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "global")
	p := writeSkillBody(t, createTempSkill(t, t.TempDir(), "review", "review"), "review", "project")
	dir := filepath.Join(home, ".omp-work")
	global := ScopedTargets{Skills: []DiscoveredSkill{g}, Targets: map[string]config.TargetConfig{
		"universal": {Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, ".agents", "skills"), Mode: "merge", TargetNaming: "standard"}},
		"omp-work":  {Agent: "oh-my-pi", ConfigDir: dir, Skills: &config.ResourceTargetConfig{Path: filepath.Join(dir, "skills"), Mode: "merge", TargetNaming: "standard"}},
	}}

	var tools []string
	for _, c := range CrossScopeNames(global, project(p)) {
		tools = append(tools, c.Tool)
	}
	if !slices.Contains(tools, "omp-work") {
		t.Fatalf("tools %v, want omp-work among them", tools)
	}
}
