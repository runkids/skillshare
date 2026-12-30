//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

func TestDisable_AddsToSkillignore(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# My Skill",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("disable", "my-skill")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "my-skill", "added to .skillignore")
	result.AssertAnyOutputContains(t, "skillshare sync")

	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")
	data, err := os.ReadFile(ignorePath)
	if err != nil {
		t.Fatalf("expected .skillignore to exist: %v", err)
	}
	if !strings.Contains(string(data), "my-skill") {
		t.Errorf(".skillignore should contain my-skill, got: %q", string(data))
	}
}

func TestDisable_AlreadyDisabled(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# My Skill",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("disable", "my-skill")

	result := sb.RunCLI("disable", "my-skill")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "already disabled")
}

func TestEnable_RemovesFromSkillignore(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# My Skill",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("disable", "my-skill")

	result := sb.RunCLI("enable", "my-skill")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "my-skill", "removed from .skillignore")

	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")
	data, err := os.ReadFile(ignorePath)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(string(data), "my-skill") {
		t.Errorf(".skillignore should not contain my-skill after enable, got: %q", string(data))
	}
}

func TestEnable_NotDisabled(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# My Skill",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("enable", "my-skill")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "not disabled")
}

// toggleSandbox has the given skills and agents, plus files written relative
// to the source root that "skills/" or "agents/" starts.
func toggleSandbox(t *testing.T, skills []string, files map[string]string) *testutil.Sandbox {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	for _, name := range skills {
		sb.CreateSkill(name, map[string]string{"SKILL.md": "---\nname: " + filepath.Base(name) + "\n---\n# Skill"})
	}
	for rel, content := range files {
		sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), rel), content)
	}
	agents := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	sb.WriteConfig("source: " + sb.SourcePath + "\nagents_source: " + agents + "\ntargets: {}\n")
	return sb
}

func lastOp(t *testing.T, sb *testutil.Sandbox) oplog.Entry {
	t.Helper()
	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("oplog: %+v %v", entries, err)
	}
	return entries[0]
}

func TestEnable_BlockedByAnotherRule(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-one"}, map[string]string{"skills/.skillignore": "draft-*\n"})

	result := sb.RunCLI("enable", "draft-one")
	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, "could not enable draft-one: still disabled: another rule in .skillignore")
	if n := strings.Count(result.Stdout, "still disabled"); n != 1 {
		t.Errorf("the reason is printed %d times, want once:\n%s", n, result.Stdout)
	}
}

func TestEnable_BlockedByAgentFolderRule(t *testing.T) {
	sb := toggleSandbox(t, nil, map[string]string{
		"agents/archive/reviewer.md": "---\nname: reviewer\n---\n# Agent",
		"agents/.agentignore":        "archive/\n",
	})

	result := sb.RunCLI("enable", "-g", "--kind", "agent", "archive/reviewer")
	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, "could not enable archive/reviewer.md: still disabled: another rule in .agentignore")
}

func TestDisable_OverriddenByNegationRule(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		ignore string
	}{
		{"skill", []string{"disable", "my-skill"}, "skills/.skillignore"},
		{"agent", []string{"disable", "-g", "--kind", "agent", "mine"}, "agents/.agentignore"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := toggleSandbox(t, []string{"my-skill"}, map[string]string{
				"agents/mine.md":            "# Agent",
				"skills/.skillignore.local": "!my-skill\n",
				"agents/.agentignore.local": "!mine.md\n",
			})

			result := sb.RunCLI(tc.args...)
			result.AssertExitCode(t, 1)
			result.AssertOutputContains(t, "still enabled")
			result.AssertOutputNotContains(t, "skillshare sync")
			if op := lastOp(t, sb); op.Command != "disable" || op.Status != "error" {
				t.Errorf("oplog = %+v, want a disable error", op)
			}
			// The line it wrote disables nothing, so it is removed again.
			if data, _ := os.ReadFile(filepath.Join(filepath.Dir(sb.SourcePath), tc.ignore)); strings.TrimSpace(string(data)) != "" {
				t.Errorf("%s = %q, want no line left", tc.ignore, data)
			}
		})
	}
}

// A name can refer to several skills; the ones another rule keeps disabled fail alone.
func TestEnable_PartialFailure(t *testing.T) {
	sb := toggleSandbox(t, []string{"group/inner", "other/inner"}, map[string]string{"skills/.skillignore": "group/inner\nother/\n"})

	result := sb.RunCLI("enable", "inner")
	result.AssertExitCode(t, 1)
	result.AssertRowContains(t, "group/inner", "removed from .skillignore")
	result.AssertOutputContains(t, "skillshare sync")
	result.AssertOutputContains(t, "could not enable other/inner: still disabled")
	if op := lastOp(t, sb); op.Status != "partial" || !strings.Contains(op.Message, "other/inner") {
		t.Errorf("oplog = %+v, want partial naming other/inner", op)
	}
}

func TestToggle_BlockedInProjectMode(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		file string
		want string
	}{
		{"skill", []string{"enable", "draft-one", "-p"}, "skills/.skillignore", "another rule in .skillignore"},
		{"agent", []string{"enable", "--kind", "agent", "draft-helper", "-p"}, "agents/.agentignore", "another rule in .agentignore"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir()
			sb.CreateProjectSkill(root, "draft-one", map[string]string{"SKILL.md": "---\nname: draft-one\n---\n# Skill"})
			sb.WriteFile(filepath.Join(root, ".skillshare", "agents", "draft-helper.md"), "# Agent")
			sb.WriteFile(filepath.Join(root, ".skillshare", tc.file), "draft-*\n")

			result := sb.RunCLIInDir(root, tc.args...)
			result.AssertExitCode(t, 1)
			result.AssertOutputContains(t, tc.want)
		})
	}
}

// A bare name also removes the line the list TUI or dashboard wrote for its relPath.
func TestEnable_BareNameRemovesRelPathLine(t *testing.T) {
	sb := toggleSandbox(t, []string{"group/inner"}, map[string]string{"skills/.skillignore": "group/inner\n"})

	result := sb.RunCLI("enable", "inner")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "group/inner", "removed from .skillignore")
}

func TestEnable_DryRunListsRelPathLine(t *testing.T) {
	sb := toggleSandbox(t, []string{"group/inner"}, map[string]string{"skills/.skillignore": "group/inner\n"})

	result := sb.RunCLI("enable", "inner", "--dry-run")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "group/inner", "would be removed from")
}

func TestDisable_AgentFrontmatterNameTakesEffect(t *testing.T) {
	sb := toggleSandbox(t, nil, map[string]string{"agents/rev.md": "---\nname: critic\n---\n# Agent"})

	result := sb.RunCLI("disable", "-g", "--kind", "agent", "critic")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "rev.md", "added to .agentignore")
}

// An exact relPath names that skill alone, not others in folders of that name.
func TestEnable_ExactRelPathWins(t *testing.T) {
	sb := toggleSandbox(t, []string{"react-ui", "archive/react-ui"}, map[string]string{"skills/.skillignore": "react-ui\narchive/\n"})

	result := sb.RunCLI("enable", "react-ui")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "react-ui", "removed from .skillignore")
}

func TestDisable_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{"SKILL.md": "# Skill"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("disable", "my-skill", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "would be added to")

	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")
	if _, err := os.Stat(ignorePath); err == nil {
		t.Error(".skillignore should not exist after dry-run")
	}
}

func TestDisable_UnknownSkill(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"name", []string{"nosuchskill"}, "nosuchskill"},
		{"negated name", []string{"alpha", "!nosuchskill"}, "!nosuchskill"},
		{"path", []string{"../missing"}, "../missing"},
		{"dry run", []string{"--dry-run", "nosuchskill"}, "nosuchskill"},
		{"mixed arguments", []string{"alpha", "nosuchskill"}, "nosuchskill"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := toggleSandbox(t, []string{"alpha", "beta"}, nil)

			result := sb.RunCLI(append([]string{"disable", "-g"}, tc.args...)...)
			result.AssertExitCode(t, 1)
			result.AssertOutputContains(t, "no skill matches")
			result.AssertOutputContains(t, tc.want)
			if _, err := os.Stat(filepath.Join(sb.SourcePath, ".skillignore")); !os.IsNotExist(err) {
				t.Fatalf("expected no .skillignore, stat error: %v", err)
			}
		})
	}
}

func TestDisable_Glob(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha", "group/beta"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	preview := sb.RunCLI("disable", "-g", "--dry-run", "*")
	preview.AssertSuccess(t)
	preview.AssertRowContains(t, "alpha", "matches *")
	preview.AssertRowContains(t, "group/beta", "matches *")
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run to leave no .skillignore, stat error: %v", err)
	}

	future := sb.RunCLI("disable", "-g", "future-*")
	future.AssertSuccess(t)
	future.AssertOutputContains(t, "! future-*")
	future.AssertRowContains(t, "future-*", "added to .skillignore (0 skills matched)")

	disable := sb.RunCLI("disable", "-g", "*")
	disable.AssertSuccess(t)
	disable.AssertRowContains(t, "*", "added to .skillignore (2 skills matched)")
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "future-*\n*\n" {
		t.Fatalf(".skillignore = %q, err = %v, want both glob rules", data, err)
	}

	enable := sb.RunCLI("enable", "-g", "*")
	enable.AssertSuccess(t)
	enable.AssertRowContains(t, "*", "removed from .skillignore")
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "future-*\n" {
		t.Fatalf(".skillignore = %q, err = %v, want only the future glob", data, err)
	}
}

func TestDisable_NegatedGlob(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-alpha", "group/draft-beta", "other"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	preview := sb.RunCLI("disable", "-g", "--dry-run", "!draft-*")
	preview.AssertSuccess(t)
	preview.AssertRowContains(t, "!draft-*", "would be added to")
	preview.AssertOutputNotContains(t, "matched)")
	preview.AssertOutputNotContains(t, "matches !draft-*")
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run to leave no .skillignore, stat error: %v", err)
	}

	result := sb.RunCLI("disable", "-g", "!draft-*", "!group/draft-beta")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "!draft-*", "added to .skillignore")
	result.AssertRowContains(t, "!group/draft-beta", "added to .skillignore")
	result.AssertOutputNotContains(t, "matched)")
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "!draft-*\n!group/draft-beta\n" {
		t.Fatalf(".skillignore = %q, err = %v, want both negated rules", data, err)
	}
}

// A misspelled name must not read as an enabled skill while the real one stays off.
func TestEnable_UnknownName(t *testing.T) {
	const rules = "alpha\n\n"
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"name", []string{"alhpa"}, `no skill matches "alhpa"`},
		{"trailing slash", []string{"alhpa/"}, `no skill matches "alhpa/"`},
		{"only a slash", []string{"/"}, `no skill matches "/"`},
		{"dry run", []string{"--dry-run", "alhpa"}, `no skill matches "alhpa"`},
		{"json", []string{"--json", "alhpa"}, `"error": "no skill matches \"alhpa\""`},
		{"mixed arguments", []string{"alpha", "alhpa"}, `no skill matches "alhpa"`},
		{"agent", []string{"--kind", "agent", "alpha"}, `no agent matches "alpha"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := toggleSandbox(t, []string{"alpha"}, map[string]string{"skills/.skillignore": rules, "agents/critic.md": "# Agent"})

			result := sb.RunCLI(append([]string{"enable", "-g"}, tc.args...)...)
			result.AssertExitCode(t, 1)
			result.AssertAnyOutputContains(t, tc.want)
			if data := sb.ReadFile(filepath.Join(sb.SourcePath, ".skillignore")); data != rules {
				t.Errorf(".skillignore = %q, want it unchanged", data)
			}
		})
	}
}

// A line can outlive its skill, and a glob or a folder names no single skill.
func TestEnable_LineOrFolderWithoutSkill(t *testing.T) {
	sb := toggleSandbox(t, []string{"docs/notes"}, map[string]string{
		"skills/.skillignore": "gone\n",
		"agents/.agentignore": "critic.md\n/team/rev.md\n",
	})

	sb.RunCLI("disable", "-g", "gone").AssertExitCode(t, 1)
	sb.RunCLI("enable", "-g", "gone").AssertRowContains(t, "gone", "removed from .skillignore")
	sb.RunCLI("enable", "-g", "--kind", "agent", "critic").AssertRowContains(t, "critic.md", "removed from .agentignore")
	sb.RunCLI("enable", "-g", "--kind", "agent", "team/rev/").AssertRowContains(t, "/team/rev.md", "removed from .agentignore")
	for _, arg := range []string{"docs", "draft-*"} {
		result := sb.RunCLI("enable", "-g", arg)
		result.AssertSuccess(t)
		result.AssertRowContains(t, arg, "not disabled")
	}
}

// Shell completion ends a folder name with "/". A line written with one is
// still removed as typed.
func TestEnable_TrailingSlash(t *testing.T) {
	for _, tc := range []struct{ name, arg, rules, want string }{
		{"skill", "demo/", "demo\nother\n", "other\n"},
		{"nested skill", "team/inner/", "team/inner\n", ""},
		{"folder", "team/", "/team\n", ""},
		{"line with a slash", "demo/", "demo/\nother\n", "other\n"},
		{"anchored line with a slash", "team/", "/team/\n", ""},
		{"glob", "de*/", "de*\n", "de*\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := toggleSandbox(t, []string{"demo", "team/inner"}, map[string]string{"skills/.skillignore": tc.rules})

			sb.RunCLI("enable", "-g", tc.arg).AssertSuccess(t)
			if data := sb.ReadFile(filepath.Join(sb.SourcePath, ".skillignore")); data != tc.want {
				t.Errorf(".skillignore = %q, want %q", data, tc.want)
			}
		})
	}
}

func TestDisable_UnknownAgent(t *testing.T) {
	sb := toggleSandbox(t, nil, map[string]string{"agents/group/critic.md": "# Agent"})
	ignorePath := filepath.Join(filepath.Dir(sb.SourcePath), "agents", ".agentignore")

	result := sb.RunCLI("disable", "-g", "--kind", "agent", "critic", "typo")
	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, `no agent matches "typo"`)
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected no .agentignore, stat error: %v", err)
	}

	// A folder name matches the agents inside it, so it is not rejected.
	folder := sb.RunCLI("disable", "-g", "--kind", "agent", "group")
	folder.AssertSuccess(t)
}

func TestDisable_AgentGlobs(t *testing.T) {
	sb := toggleSandbox(t, nil, map[string]string{
		"agents/draft-alpha.md":      "# Agent",
		"agents/group/draft-beta.md": "# Agent",
	})
	ignorePath := filepath.Join(filepath.Dir(sb.SourcePath), "agents", ".agentignore")

	preview := sb.RunCLI("disable", "-g", "--kind", "agent", "--dry-run", "draft-*")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "(2 agents matched)")
	preview.AssertRowContains(t, "draft-alpha.md", "matches draft-*")
	preview.AssertRowContains(t, "group/draft-beta.md", "matches draft-*")
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected no .agentignore after dry-run, stat error: %v", err)
	}

	result := sb.RunCLI("disable", "-g", "--kind", "agent", "draft-*", "future-*")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "draft-*", "added to .agentignore (2 agents matched)")
	result.AssertRowContains(t, "future-*", "added to .agentignore (0 agents matched)")
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "draft-*\nfuture-*\n" {
		t.Fatalf(".agentignore = %q, err = %v, want both glob rules", data, err)
	}
}

func TestDisable_ProjectPatterns(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir()
	sb.CreateProjectSkill(root, "group/draft-one", map[string]string{"SKILL.md": "# Project skill"})
	sb.CreateSkill("draft-global", map[string]string{"SKILL.md": "# Global skill"})
	ignorePath := filepath.Join(root, ".skillshare", "skills", ".skillignore")

	unknown := sb.RunCLIInDir(root, "disable", "-p", "group/draft-one", "missing")
	unknown.AssertExitCode(t, 1)
	unknown.AssertOutputContains(t, `no skill matches "missing"`)
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected no project .skillignore after validation failure, stat error: %v", err)
	}

	preview := sb.RunCLIInDir(root, "disable", "-p", "--dry-run", "draft-*")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "(1 skill matched)")
	preview.AssertRowContains(t, "group/draft-one", "matches draft-*")
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Fatalf("expected no project .skillignore after dry-run, stat error: %v", err)
	}

	result := sb.RunCLIInDir(root, "disable", "-p", "draft-*")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "draft-*", "added to .skillignore (1 skill matched)")
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "draft-*\n" {
		t.Fatalf("project .skillignore = %q, err = %v, want draft-*", data, err)
	}
}

func TestDisable_NoArgs(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("disable")
	result.AssertFailure(t)
}

// A repeated argument writes its line once, so the text output prints one row.
func TestDisable_RepeatedArgumentPrintsOneRow(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha"}, nil)

	result := sb.RunCLI("disable", "-g", "alpha", "alpha")
	result.AssertSuccess(t)
	if n := strings.Count(result.Stdout, "added to .skillignore"); n != 1 {
		t.Errorf("printed %d added rows, want 1:\n%s", n, result.Stdout)
	}
}

// An argument covered by an earlier one still prints the line it wrote itself.
func TestDisable_OverlappingArgumentsPrintEachLine(t *testing.T) {
	sb := toggleSandbox(t, []string{"group/foo"}, nil)

	result := sb.RunCLI("disable", "-g", "foo", "group/foo")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "foo", "added to .skillignore")
	result.AssertRowContains(t, "group/foo", "added to .skillignore")
}

// Arguments that name the same skill and change nothing print it once, as the
// lines they write do.
func TestToggle_UnchangedSkillPrintsOneRow(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"disable", "-g", "alpha", "alpha"}, "already disabled"},
		{[]string{"disable", "-g", "foo", "group/foo"}, "already disabled"},
		{[]string{"enable", "-g", "alpha", "alpha"}, "not disabled"},
	} {
		sb := toggleSandbox(t, []string{"alpha", "group/foo"}, nil)
		sb.RunCLI(tc.args...).AssertSuccess(t)

		result := sb.RunCLI(tc.args...)
		result.AssertSuccess(t)
		if n := strings.Count(result.Stdout, tc.want); n != 1 {
			t.Errorf("%v printed %q %d times, want 1:\n%s", tc.args, tc.want, n, result.Stdout)
		}
	}
}

// A preview lists each line once, as the run it previews writes it once.
func TestToggle_DryRunListsEachLineOnce(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha"}, nil)

	result := sb.RunCLI("disable", "-g", "alpha", "alpha", "--dry-run")
	result.AssertSuccess(t)
	if n := strings.Count(result.Stdout, "would be added"); n != 1 {
		t.Errorf("preview listed %d lines, want 1:\n%s", n, result.Stdout)
	}
}

// A preview of a change already in place says so, as the run would.
func TestToggle_DryRunReportsUnchangedSkill(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha", "beta"}, nil)
	sb.RunCLI("disable", "-g", "alpha").AssertSuccess(t)

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"disable", "-g", "alpha", "--dry-run"}, "already disabled"},
		{[]string{"enable", "-g", "beta", "--dry-run"}, "not disabled"},
	} {
		result := sb.RunCLI(tc.args...)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, tc.want)
		result.AssertOutputNotContains(t, "would be")
	}
}

// A preview reports a rule the run could not change, and writes nothing.
func TestToggle_DryRunReportsBlockedSkill(t *testing.T) {
	sb := toggleSandbox(t, []string{"gamma"}, map[string]string{"skills/.skillignore.local": "gamma\n"})

	result := sb.RunCLI("enable", "-g", "gamma", "--dry-run")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "still disabled")
	result.AssertOutputNotContains(t, "would be")
	if sb.FileExists(filepath.Join(sb.SourcePath, ".skillignore")) {
		t.Error("the preview wrote .skillignore")
	}
	if entries, _ := oplog.Read(sb.ConfigPath, oplog.OpsFile, 0); len(entries) != 0 {
		t.Errorf("the preview logged %+v", entries)
	}
}

// A skill another rule keeps in place is one failure, however many arguments
// name it.
func TestEnable_BlockedSkillNamedTwiceFailsOnce(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha"}, nil)
	sb.RunCLI("disable", "-g", "al*").AssertSuccess(t)

	result := sb.RunCLI("enable", "-g", "alpha", "alpha")
	result.AssertFailure(t)
	if out := result.Stdout + result.Stderr; strings.Count(out, "still disabled") != 1 {
		t.Errorf("want one failure for alpha, got:\n%s", out)
	}
}

// toggleJSONDocument is the document disable/enable print under --json.
type toggleJSONDocument struct {
	Results []struct {
		Name     string   `json:"name"`
		Success  bool     `json:"success"`
		Disabled bool     `json:"disabled"`
		Error    string   `json:"error"`
		Matched  *int     `json:"matched"`
		Matches  []string `json:"matches"`
	} `json:"results"`
	Summary struct {
		Updated   int `json:"updated"`
		Unchanged int `json:"unchanged"`
		Failed    int `json:"failed"`
	} `json:"summary"`
	IgnoreFile string `json:"ignore_file"`
	DryRun     bool   `json:"dry_run"`
}

// decodeToggleJSON fails unless stdout is exactly one JSON document.
func decodeToggleJSON(t *testing.T, result *testutil.Result) toggleJSONDocument {
	t.Helper()
	var doc toggleJSONDocument
	if err := json.Unmarshal([]byte(result.Stdout), &doc); err != nil {
		t.Fatalf("stdout is not one JSON document: %v\n%s", err, result.Stdout)
	}
	return doc
}

func TestDisable_JSON(t *testing.T) {
	sb := toggleSandbox(t, []string{"my-skill"}, nil)

	result := sb.RunCLI("disable", "-g", "my-skill", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if !strings.HasSuffix(doc.IgnoreFile, ".skillignore") {
		t.Errorf("ignore_file = %q, want it to end with .skillignore", doc.IgnoreFile)
	}
	if doc.DryRun {
		t.Error("dry_run = true, want false")
	}
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	r := doc.Results[0]
	if r.Name != "my-skill" || !r.Success || !r.Disabled || r.Error != "" {
		t.Errorf("result = %+v, want my-skill success and disabled", r)
	}
	if r.Matched != nil {
		t.Errorf("matched = %d, want it absent for a name", *r.Matched)
	}
	if doc.Summary.Updated != 1 || doc.Summary.Unchanged != 0 || doc.Summary.Failed != 0 {
		t.Errorf("summary = %+v, want one updated", doc.Summary)
	}
	if data, err := os.ReadFile(filepath.Join(sb.SourcePath, ".skillignore")); err != nil || !strings.Contains(string(data), "my-skill") {
		t.Errorf(".skillignore = %q, err = %v, want my-skill", data, err)
	}
}

func TestDisable_JSON_Glob(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-a", "group/draft-b", "other"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	result := sb.RunCLI("disable", "-g", "draft-*", "future-*", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 2 {
		t.Fatalf("results = %+v, want one per argument", doc.Results)
	}
	for i, want := range []int{2, 0} {
		r := doc.Results[i]
		if !r.Success || !r.Disabled {
			t.Errorf("result %d = %+v, want success and disabled", i, r)
		}
		if r.Matched == nil {
			t.Fatalf("result %d = %+v, want matched", i, r)
		}
		if *r.Matched != want {
			t.Errorf("result %d matched = %d, want %d", i, *r.Matched, want)
		}
	}
	if doc.Summary.Updated != 2 || doc.Summary.Unchanged != 0 || doc.Summary.Failed != 0 {
		t.Errorf("summary = %+v, want both updated", doc.Summary)
	}
	// A glob that matches nothing is still written, as the text output does.
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "draft-*\nfuture-*\n" {
		t.Errorf(".skillignore = %q, err = %v, want both globs", data, err)
	}
}

// A repeated argument writes one line, so only the first occurrence counts as
// updated, matching the single row the text output prints.
func TestDisable_JSON_DuplicateArgument(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	result := sb.RunCLI("disable", "-g", "alpha", "alpha", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 2 {
		t.Fatalf("results = %+v, want one per argument", doc.Results)
	}
	for i, r := range doc.Results {
		if r.Name != "alpha" || !r.Success || !r.Disabled {
			t.Errorf("result %d = %+v, want alpha success and disabled", i, r)
		}
	}
	if doc.Summary.Updated != 1 || doc.Summary.Unchanged != 1 || doc.Summary.Failed != 0 {
		t.Errorf("summary = %+v, want one updated and one unchanged", doc.Summary)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || strings.Count(string(data), "alpha") != 1 {
		t.Errorf(".skillignore = %q, err = %v, want the line once", data, err)
	}
}

// Enable never prints a matched count, so it must not report one.
func TestEnable_JSON_GlobHasNoMatched(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-a"}, map[string]string{"skills/.skillignore": "draft-*\n"})

	result := sb.RunCLI("enable", "-g", "draft-*", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	if doc.Results[0].Matched != nil {
		t.Errorf("matched = %d, want it absent for enable", *doc.Results[0].Matched)
	}
}

func TestDisable_JSON_BlockedByNegationRule(t *testing.T) {
	sb := toggleSandbox(t, []string{"my-skill"}, map[string]string{"skills/.skillignore.local": "!my-skill\n"})

	result := sb.RunCLI("disable", "-g", "my-skill", "--json")
	result.AssertExitCode(t, 1)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	r := doc.Results[0]
	if r.Success || r.Disabled || !strings.Contains(r.Error, "still enabled") {
		t.Errorf("result = %+v, want an enabled failure naming the other rule", r)
	}
	if doc.Summary.Failed != 1 {
		t.Errorf("summary = %+v, want one failed", doc.Summary)
	}
}

func TestDisable_JSON_DryRun(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha", "group/beta"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	result := sb.RunCLI("disable", "-g", "--dry-run", "--json", "*")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if !doc.DryRun {
		t.Error("dry_run = false, want true")
	}
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	r := doc.Results[0]
	if !r.Success || !r.Disabled {
		t.Errorf("result = %+v, want success and disabled", r)
	}
	if r.Matched == nil || *r.Matched != 2 {
		t.Errorf("matched = %v, want 2", r.Matched)
	}
	if want := []string{"alpha", "group/beta"}; !slices.Equal(r.Matches, want) {
		t.Errorf("matches = %v, want %v", r.Matches, want)
	}
	if doc.Summary.Updated != 1 {
		t.Errorf("summary = %+v, want the glob counted as updated", doc.Summary)
	}
	if _, err := os.Stat(ignorePath); !os.IsNotExist(err) {
		t.Errorf("dry-run left a .skillignore, stat error: %v", err)
	}
}

// The --json preview reports a skill another rule keeps disabled as the run
// would, and still exits 0.
func TestEnable_JSON_DryRunReportsBlockedSkill(t *testing.T) {
	sb := toggleSandbox(t, []string{"gamma"}, map[string]string{"skills/.skillignore.local": "gamma\n"})

	result := sb.RunCLI("enable", "-g", "gamma", "--dry-run", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	if r := doc.Results[0]; r.Success || !r.Disabled || !strings.Contains(r.Error, "still disabled") {
		t.Errorf("result = %+v, want gamma failed and still disabled", r)
	}
	if doc.Summary.Failed != 1 {
		t.Errorf("summary = %+v, want one failed", doc.Summary)
	}
}

func TestEnable_JSON(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha", "beta"}, map[string]string{"skills/.skillignore": "alpha\n"})

	removed := sb.RunCLI("enable", "-g", "alpha", "--json")
	removed.AssertSuccess(t)
	doc := decodeToggleJSON(t, removed)
	if len(doc.Results) != 1 || doc.Results[0].Disabled || !doc.Results[0].Success {
		t.Errorf("results = %+v, want alpha enabled", doc.Results)
	}
	if doc.Summary.Updated != 1 || doc.Summary.Unchanged != 0 {
		t.Errorf("summary = %+v, want one updated", doc.Summary)
	}

	unchanged := sb.RunCLI("enable", "-g", "beta", "--json")
	unchanged.AssertSuccess(t)
	doc = decodeToggleJSON(t, unchanged)
	if len(doc.Results) != 1 || !doc.Results[0].Success || doc.Results[0].Disabled {
		t.Errorf("results = %+v, want beta already enabled", doc.Results)
	}
	if doc.Summary.Updated != 0 || doc.Summary.Unchanged != 1 {
		t.Errorf("summary = %+v, want one unchanged", doc.Summary)
	}
}

func TestDisable_JSON_Agents(t *testing.T) {
	sb := toggleSandbox(t, nil, map[string]string{"agents/draft-a.md": "# Agent"})

	result := sb.RunCLI("disable", "-g", "--kind", "agents", "draft-a", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if !strings.HasSuffix(doc.IgnoreFile, ".agentignore") {
		t.Errorf("ignore_file = %q, want it to end with .agentignore", doc.IgnoreFile)
	}
	if len(doc.Results) != 1 || !doc.Results[0].Disabled || !doc.Results[0].Success {
		t.Errorf("results = %+v, want draft-a disabled", doc.Results)
	}
}

func TestDisable_JSON_OneResultPerArgumentInOrder(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha", "beta", "gamma"}, map[string]string{"skills/.skillignore": "beta\n"})

	result := sb.RunCLI("disable", "-g", "gamma", "beta", "alpha", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	var names []string
	for _, r := range doc.Results {
		names = append(names, r.Name)
	}
	if want := []string{"gamma", "beta", "alpha"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
	if doc.Summary.Updated != 2 || doc.Summary.Unchanged != 1 || doc.Summary.Failed != 0 {
		t.Errorf("summary = %+v, want two updated and one unchanged", doc.Summary)
	}
}

func TestDisable_JSON_UnknownSkill(t *testing.T) {
	sb := toggleSandbox(t, []string{"alpha"}, nil)

	for _, args := range [][]string{
		{"disable", "-g", "nosuchskill", "--json"},
		{"disable", "-g", "--json", "nosuchskill"},
		{"disable", "-g", "nosuchskill", "--json", "--bogus"},
	} {
		result := sb.RunCLI(args...)
		result.AssertExitCode(t, 1)
		var out struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
			t.Fatalf("%v: stdout is not one JSON document: %v\n%s", args, err, result.Stdout)
		}
		if !strings.Contains(out.Error, "nosuchskill") && !strings.Contains(out.Error, "bogus") {
			t.Errorf("%v: error = %q, want it to name the argument", args, out.Error)
		}
		if _, err := os.Stat(filepath.Join(sb.SourcePath, ".skillignore")); !os.IsNotExist(err) {
			t.Errorf("%v: left a .skillignore, stat error: %v", args, err)
		}
	}
}

func TestEnable_JSON_BlockedByAnotherRule(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-one"}, map[string]string{"skills/.skillignore": "draft-*\n"})

	result := sb.RunCLI("enable", "-g", "draft-one", "--json")
	result.AssertExitCode(t, 1)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	r := doc.Results[0]
	if r.Success || !r.Disabled || !strings.Contains(r.Error, "still disabled") {
		t.Errorf("result = %+v, want a disabled failure naming the other rule", r)
	}
	if doc.Summary.Failed != 1 || doc.Summary.Updated != 0 {
		t.Errorf("summary = %+v, want one failed", doc.Summary)
	}
}

// A name can be covered by an earlier argument and still supply its own line:
// the first argument owns the "foo" line and the second the "group/foo" line,
// so both count as updated.
func TestDisable_JSON_EachArgumentCountsItsOwnLine(t *testing.T) {
	sb := toggleSandbox(t, []string{"group/foo"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	result := sb.RunCLI("disable", "-g", "foo", "group/foo", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 2 {
		t.Fatalf("results = %+v, want one per argument", doc.Results)
	}
	for i, want := range []string{"foo", "group/foo"} {
		r := doc.Results[i]
		if r.Name != want || !r.Success || !r.Disabled {
			t.Errorf("result %d = %+v, want %s success and disabled", i, r, want)
		}
	}
	if doc.Summary.Updated != 2 || doc.Summary.Unchanged != 0 || doc.Summary.Failed != 0 {
		t.Errorf("summary = %+v, want each argument updated for its own line", doc.Summary)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "foo\ngroup/foo\n" {
		t.Errorf(".skillignore = %q, err = %v, want both lines", data, err)
	}

	// Repeating the pair writes nothing, so both arguments are unchanged.
	again := sb.RunCLI("disable", "-g", "foo", "group/foo", "--json")
	again.AssertSuccess(t)
	doc = decodeToggleJSON(t, again)
	if doc.Summary.Updated != 0 || doc.Summary.Unchanged != 2 {
		t.Errorf("summary = %+v, want both arguments unchanged", doc.Summary)
	}
}

// A negated pattern writes a re-inclusion rule, so under disable it leaves the
// matching resources enabled, in both the real and the preview document.
func TestDisable_JSON_NegatedPatternReportsEnabled(t *testing.T) {
	sb := toggleSandbox(t, []string{"draft-a", "draft-b", "other"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	first := sb.RunCLI("disable", "-g", "*", "--json")
	first.AssertSuccess(t)
	doc := decodeToggleJSON(t, first)
	if len(doc.Results) != 1 || !doc.Results[0].Disabled {
		t.Errorf("results = %+v, want the glob disabled", doc.Results)
	}

	preview := sb.RunCLI("disable", "-g", "--dry-run", "!draft-*", "--json")
	preview.AssertSuccess(t)
	doc = decodeToggleJSON(t, preview)
	if len(doc.Results) != 1 || !doc.Results[0].Success || doc.Results[0].Disabled {
		t.Errorf("preview results = %+v, want a success that leaves drafts enabled", doc.Results)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "*\n" {
		t.Errorf(".skillignore after dry-run = %q, err = %v, want only the glob", data, err)
	}

	second := sb.RunCLI("disable", "-g", "!draft-*", "--json")
	second.AssertSuccess(t)
	doc = decodeToggleJSON(t, second)
	r := doc.Results[0]
	if r.Name != "!draft-*" || !r.Success || r.Disabled {
		t.Errorf("result = %+v, want a success that leaves drafts enabled", r)
	}
	if r.Matched != nil {
		t.Errorf("matched = %d, want it absent for a negated pattern", *r.Matched)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "*\n!draft-*\n" {
		t.Errorf(".skillignore = %q, err = %v, want both rules", data, err)
	}
}

// One name can refer to several skills; when another rule blocks only some of
// them, the argument still fails but its error reports what was applied.
func TestEnable_JSON_PartialArgumentNamesAppliedCount(t *testing.T) {
	sb := toggleSandbox(t, []string{"a/inner", "b/inner"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	sb.RunCLI("disable", "-g", "inner").AssertSuccess(t)
	sb.RunCLI("disable", "-g", "a/*").AssertSuccess(t)

	result := sb.RunCLI("enable", "-g", "inner", "--json")
	result.AssertExitCode(t, 1)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 {
		t.Fatalf("results = %+v, want one", doc.Results)
	}
	r := doc.Results[0]
	if r.Success || !r.Disabled || !strings.Contains(r.Error, "applied to 1 of 2") || !strings.Contains(r.Error, "a/inner") {
		t.Errorf("result = %+v, want a failure naming the applied count and the blocked item", r)
	}
	if doc.Summary.Failed != 1 {
		t.Errorf("summary = %+v, want one failed", doc.Summary)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "a/*\n" {
		t.Errorf(".skillignore = %q, err = %v, want only the remaining glob", data, err)
	}
}

// An argument only reports the lines it supplied: a line an earlier argument
// wrote, even when it names this argument's items, is not what this argument
// applied. The text output credits it to the first argument, so JSON must not
// claim a partial application either.
func TestDisable_JSON_PartialCountOnlyOwnsItsLines(t *testing.T) {
	sb := toggleSandbox(t, []string{"a/inner", "b/inner"}, nil)
	ignorePath := filepath.Join(sb.SourcePath, ".skillignore")

	sb.RunCLI("disable", "-g", "inner").AssertSuccess(t)
	sb.RunCLI("disable", "-g", "!a/*").AssertSuccess(t)

	result := sb.RunCLI("disable", "-g", "b/inner", "inner", "--json")
	result.AssertExitCode(t, 1)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 2 {
		t.Fatalf("results = %+v, want one per argument", doc.Results)
	}
	first := doc.Results[0]
	if first.Name != "b/inner" || !first.Success || !first.Disabled {
		t.Errorf("first result = %+v, want b/inner applied", first)
	}
	second := doc.Results[1]
	if second.Name != "inner" || second.Success || second.Disabled || !strings.Contains(second.Error, "a/inner") {
		t.Errorf("second result = %+v, want inner failing on the blocked item", second)
	}
	if strings.Contains(second.Error, "applied to") {
		t.Errorf("error = %q, want no applied count: the inner argument wrote nothing", second.Error)
	}
	if doc.Summary.Updated != 1 || doc.Summary.Failed != 1 || doc.Summary.Unchanged != 0 {
		t.Errorf("summary = %+v, want one updated and one failed", doc.Summary)
	}
	if data, err := os.ReadFile(ignorePath); err != nil || string(data) != "inner\n!a/*\nb/inner\n" {
		t.Errorf(".skillignore = %q, err = %v, want the earlier rules and b/inner", data, err)
	}
}

func TestDisable_JSON_ProjectModeStdoutPurity(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir()
	sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Project skill"})

	result := sb.RunCLIInDir(root, "disable", "-p", "alpha", "--json")
	result.AssertSuccess(t)
	doc := decodeToggleJSON(t, result)
	if len(doc.Results) != 1 || !doc.Results[0].Disabled {
		t.Errorf("results = %+v, want alpha disabled", doc.Results)
	}
	if strings.Contains(result.Stdout, "skillshare sync") {
		t.Errorf("stdout carries the sync hint:\n%s", result.Stdout)
	}
	if !strings.HasSuffix(doc.IgnoreFile, ".skillignore") {
		t.Errorf("ignore_file = %q, want it to end with .skillignore", doc.IgnoreFile)
	}
}

func TestToggle_AmbiguousAgent(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := toggleSandbox(t, nil, nil)
			root := sb.SetupProjectDir()
			dir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
			if scope == "-p" {
				dir = filepath.Join(root, ".skillshare", "agents")
			}
			paths := []string{"other/check.md", "team/rev.md"}
			for _, rel := range paths {
				sb.WriteFile(filepath.Join(dir, rel), "---\nname: critic\n---\n# Agent")
			}
			run := func(cmd, name string, flags ...string) *testutil.Result {
				return sb.RunCLIInDir(root, append([]string{cmd, scope, "--kind", "agent", name}, flags...)...)
			}
			ignore := filepath.Join(dir, ".agentignore")
			for _, cmd := range []string{"disable", "enable"} {
				before, err := os.ReadFile(ignore)
				if err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				for _, flags := range [][]string{nil, {"--json"}, {"--dry-run"}, {"--dry-run", "--json"}} {
					result := run(cmd, "critic", flags...)
					result.AssertExitCode(t, 1)
					result.AssertAnyOutputContains(t, "ambiguous")
					for _, rel := range paths {
						result.AssertAnyOutputContains(t, rel)
					}
					after, readErr := os.ReadFile(ignore)
					if string(after) != string(before) || os.IsNotExist(readErr) != os.IsNotExist(err) {
						t.Fatalf("%s %v changed .agentignore to %q", cmd, flags, after)
					}
				}
				run(cmd, paths[0]).AssertSuccess(t)
				if cmd == "disable" {
					assertAgentIgnore(t, ignore, paths[0])
				} else {
					assertAgentIgnore(t, ignore, "")
				}
			}
			run("disable", paths[1]).AssertSuccess(t)
			assertAgentIgnore(t, ignore, paths[1])
			run("enable", paths[1]).AssertSuccess(t)
			assertAgentIgnore(t, ignore, "")
		})
	}
}

func assertAgentIgnore(t *testing.T, file, want string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil && !(want == "" && os.IsNotExist(err)) {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != want {
		t.Fatalf(".agentignore = %q, want %q", got, want)
	}
}

func TestToggle_AgentFilename(t *testing.T) {
	for _, tc := range []struct {
		name, disable, enable, rule string
	}{
		{"path", "a/guide", "guide", "a/guide.md"},
		{"frontmatter collision", "guide.md", "guide.md", "guide.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := toggleSandbox(t, nil, nil)
			dir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
			sb.WriteFile(filepath.Join(dir, "a/guide.md"), "# Guide")
			sb.WriteFile(filepath.Join(dir, "b/guide.md"), "# Guide")
			ignore := filepath.Join(dir, ".agentignore")
			if tc.name == "frontmatter collision" {
				sb.WriteFile(filepath.Join(dir, "c/x.md"), "---\nname: guide\n---\n# Agent")
				sb.RunCLI("disable", "-g", "--kind", "agent", "guide").AssertExitCode(t, 1)
				assertAgentIgnore(t, ignore, "")
			}
			sb.RunCLI("disable", "-g", "--kind", "agent", tc.disable).AssertSuccess(t)
			assertAgentIgnore(t, ignore, tc.rule)
			sb.RunCLI("enable", "-g", "--kind", "agent", tc.enable).AssertSuccess(t)
			assertAgentIgnore(t, ignore, "")
		})
	}
}
