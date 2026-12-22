//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/testutil"
)

func TestAnalyze_TableOutput(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "---\nname: skill1\ndescription: First skill description\n---\n# Skill 1\nBody content",
	})
	sb.CreateSkill("skill2", map[string]string{
		"SKILL.md": "---\nname: skill2\ndescription: Second skill\n---\n# Skill 2\nMore body",
	})

	target1 := sb.CreateTarget("claude")
	target2 := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target1 + `
  cursor:
    path: ` + target2 + `
`)

	result := sb.RunCLI("analyze")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Always loaded  ")
	result.AssertOutputContains(t, "On-demand max  ")
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "cursor")
}

func TestAnalyze_Verbose(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for i := 1; i <= 12; i++ {
		name := fmt.Sprintf("skill%d", i)
		desc := strings.Repeat("x", i*50)
		content := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n# %s\nBody", name, desc, name)
		sb.CreateSkill(name, map[string]string{"SKILL.md": content})
	}

	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "--verbose")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "12 skills")
	result.AssertOutputContains(t, "Always loaded  ")
	result.AssertOutputContains(t, "Largest descriptions")
	result.AssertOutputContains(t, "… 2 more skills")
}

func TestAnalyze_SingleTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "---\nname: skill1\ndescription: test\n---\n# S1",
	})
	target1 := sb.CreateTarget("claude")
	target2 := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target1 + `
  cursor:
    path: ` + target2 + `
`)

	result := sb.RunCLI("analyze", "claude")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputNotContains(t, "cursor")
}

func TestAnalyze_JSON(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "---\nname: skill1\ndescription: A test skill\n---\n# Skill 1\nBody here",
	})
	target := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)

	var output struct {
		Targets []struct {
			Name         string `json:"name"`
			SkillCount   int    `json:"skill_count"`
			AlwaysLoaded struct {
				Chars           int `json:"chars"`
				EstimatedTokens int `json:"estimated_tokens"`
			} `json:"always_loaded"`
			OnDemandMax struct {
				Chars int `json:"chars"`
			} `json:"on_demand_max"`
			Skills []struct {
				Name             string `json:"name"`
				DescriptionChars int    `json:"description_chars"`
				BodyChars        int    `json:"body_chars"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
		t.Fatalf("failed to parse JSON: %v\noutput: %s", err, result.Stdout)
	}
	if len(output.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(output.Targets))
	}
	tgt := output.Targets[0]
	if tgt.Name != "claude" {
		t.Errorf("expected target name 'claude', got %q", tgt.Name)
	}
	if tgt.SkillCount != 1 {
		t.Errorf("expected 1 skill, got %d", tgt.SkillCount)
	}
	if tgt.AlwaysLoaded.Chars <= 0 {
		t.Errorf("expected positive always_loaded.chars, got %d", tgt.AlwaysLoaded.Chars)
	}
	if tgt.OnDemandMax.Chars <= 0 {
		t.Errorf("expected positive on_demand_max.chars, got %d", tgt.OnDemandMax.Chars)
	}
	if len(tgt.Skills) != 1 {
		t.Fatalf("expected 1 skill in list, got %d", len(tgt.Skills))
	}
	if tgt.Skills[0].DescriptionChars <= 0 {
		t.Errorf("expected positive description_chars, got %d", tgt.Skills[0].DescriptionChars)
	}
}

func TestAnalyze_EmptySource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No skills to analyze")
}

func TestAnalyze_NoTargets_SaysSo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("s1", map[string]string{"SKILL.md": "---\nname: s1\ndescription: d\n---\n"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("analyze", "--no-tui")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No targets configured")
}

func TestAnalyze_NoSkillReachesTarget_DoesNotSuggestTargetAdd(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("cursor-only", map[string]string{"SKILL.md": "---\nname: cursor-only\ntargets: [cursor]\ndescription: d\n---\n"})
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n")

	result := sb.RunCLI("analyze", "--no-tui")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No skills reach any target")
	result.AssertOutputNotContains(t, "target add")
}

func TestAnalyze_UnknownTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "---\nname: s\n---\n# S"})
	target := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "nonexistent")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not configured")
}

func TestAnalyze_ProjectMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectDir, "proj-skill", map[string]string{
		"SKILL.md": "---\nname: proj-skill\ndescription: project skill\n---\n# Project",
	})

	// claude, gemini and codebuddy read ./AGENTS.md by import, link and fallback;
	// qwen's own file hides it.
	sb.WriteFile(filepath.Join(projectDir, ".skillshare", "config.yaml"), `targets:
  - claude
  - codebuddy
  - gemini
  - qwen
extras:
  - name: house
    file: AGENTS.md
    targets:
      - path: .
        as: CLAUDE.md
        mode: import
      - path: .
        mode: prepend
  - name: team
    file: AGENTS.md
    targets:
      - path: .
        mode: prepend
  - name: folder
    file: AGENTS.md
    targets:
      - path: sub
        mode: copy
`)
	for _, name := range []string{"house", "team", "folder"} {
		sb.WriteFile(filepath.Join(projectDir, ".skillshare", "extras", name, "AGENTS.md"), "abcdefgh")
	}
	sb.WriteFile(filepath.Join(projectDir, "CLAUDE.md"), "@AGENTS.md\n")
	sb.WriteFile(filepath.Join(projectDir, "QWEN.md"), "own\n")
	sb.CreateSymlink("AGENTS.md", filepath.Join(projectDir, "GEMINI.md"))
	sb.RunCLIInDir(projectDir, "sync", "extras", "-p").AssertSuccess(t)
	result := sb.RunCLIInDir(projectDir, "analyze", "-p", "--no-tui")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "folder")
	result.AssertOutputContains(t, "~2 tokens")
	result = sb.RunCLIInDir(projectDir, "analyze", "-p", "--json")
	result.AssertSuccess(t)
	var report struct {
		Files []struct {
			Name   string
			Tokens int `json:"estimated_tokens"`
		} `json:"instruction_files"`
		Instructions []struct {
			Name   string
			Tokens int `json:"estimated_tokens"`
			Files  []struct{ Name, Status string }
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Files) != 3 || report.Files[2].Name != "folder" || report.Files[2].Tokens != 2 {
		t.Errorf("unexpected project instruction files: %+v", report.Files)
	}
	var got []string
	for _, target := range report.Instructions {
		got = append(got, fmt.Sprintf("%s %d %v", target.Name, target.Tokens, target.Files))
	}
	// house is attached to CLAUDE.md and ./AGENTS.md, and counts once.
	want := []string{
		"claude 4 [{house synced} {team synced}]",
		"codebuddy 4 [{house synced} {team synced}]",
		"gemini 4 [{house synced} {team synced}]",
	}
	if !slices.Equal(got, want) {
		t.Errorf("project instructions = %q, want %q", got, want)
	}
}

func TestAnalyze_HelpShowsNoTUI(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("analyze", "--help")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-tui")
}

func TestAnalyze_JSONFilter(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create skills in different groups — use CreateNestedSkill
	sb.CreateNestedSkill("frontend/react", map[string]string{
		"SKILL.md": "---\nname: react\ndescription: React best practices for building UIs\n---\n# React\nBody content here",
	})
	sb.CreateNestedSkill("frontend/vue", map[string]string{
		"SKILL.md": "---\nname: vue\ndescription: Vue framework patterns\n---\n# Vue\nVue body",
	})
	sb.CreateNestedSkill("backend/go", map[string]string{
		"SKILL.md": "---\nname: go\ndescription: Go patterns and idioms\n---\n# Go\nGo body content",
	})

	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "claude", "--json", "--filter", "frontend")
	result.AssertSuccess(t)

	var output struct {
		Filter          string `json:"filter"`
		MatchedCount    int    `json:"matched_count"`
		TotalCount      int    `json:"total_count"`
		FilteredSummary struct {
			AlwaysLoaded struct {
				Chars  int `json:"chars"`
				Tokens int `json:"tokens"`
			} `json:"always_loaded"`
			OnDemand struct {
				Chars  int `json:"chars"`
				Tokens int `json:"tokens"`
			} `json:"on_demand"`
			Total struct {
				Chars  int `json:"chars"`
				Tokens int `json:"tokens"`
			} `json:"total"`
		} `json:"filtered_summary"`
		Skills []struct {
			Name string `json:"name"`
		} `json:"skills"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
		t.Fatalf("failed to parse JSON: %v\noutput: %s", err, result.Stdout)
	}
	if output.Filter != "frontend" {
		t.Errorf("expected filter 'frontend', got %q", output.Filter)
	}
	if output.MatchedCount != 2 {
		t.Errorf("expected 2 matched skills, got %d", output.MatchedCount)
	}
	if output.TotalCount != 3 {
		t.Errorf("expected 3 total skills, got %d", output.TotalCount)
	}
	if len(output.Skills) != 2 {
		t.Fatalf("expected 2 skills in array, got %d", len(output.Skills))
	}
	if output.FilteredSummary.AlwaysLoaded.Chars <= 0 {
		t.Errorf("expected positive always_loaded.chars, got %d", output.FilteredSummary.AlwaysLoaded.Chars)
	}
	if output.FilteredSummary.Total.Chars <= 0 {
		t.Errorf("expected positive total.chars, got %d", output.FilteredSummary.Total.Chars)
	}
}

func TestAnalyze_JSONFilterNoMatch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "---\nname: skill1\ndescription: A test skill\n---\n# Skill 1\nBody",
	})
	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "claude", "--json", "--filter", "nonexistent")
	result.AssertSuccess(t)

	var output struct {
		MatchedCount int `json:"matched_count"`
		TotalCount   int `json:"total_count"`
		Skills       []struct {
			Name string `json:"name"`
		} `json:"skills"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
		t.Fatalf("failed to parse JSON: %v\noutput: %s", err, result.Stdout)
	}
	if output.MatchedCount != 0 {
		t.Errorf("expected 0 matched skills, got %d", output.MatchedCount)
	}
	if output.TotalCount != 1 {
		t.Errorf("expected 1 total skill, got %d", output.TotalCount)
	}
	if len(output.Skills) != 0 {
		t.Fatalf("expected 0 skills in array, got %d", len(output.Skills))
	}
}

func TestAnalyze_JSONLintIssues(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Skill with lint issues: no description, empty body
	sb.CreateSkill("bad-skill", map[string]string{
		"SKILL.md": "---\nname: bad-skill\n---\n",
	})
	// Clean skill
	sb.CreateSkill("good-skill", map[string]string{
		"SKILL.md": "---\nname: good-skill\ndescription: Use this skill when you need to do good things and help users accomplish tasks efficiently\n---\n# Good Skill\nThis is the body content.",
	})

	target := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + target + `
`)

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)

	var output struct {
		Targets []struct {
			Name   string `json:"name"`
			Skills []struct {
				Name       string `json:"name"`
				LintIssues []struct {
					Rule     string `json:"rule"`
					Severity string `json:"severity"`
					Category string `json:"category"`
					Message  string `json:"message"`
				} `json:"lint_issues"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if len(output.Targets) == 0 {
		t.Fatal("expected at least one target")
	}

	// Find bad-skill and verify it has lint issues
	var badSkillIssues int
	var goodSkillIssues int
	for _, target := range output.Targets {
		for _, skill := range target.Skills {
			switch skill.Name {
			case "bad-skill":
				badSkillIssues = len(skill.LintIssues)
				hasDesc := false
				hasBody := false
				for _, issue := range skill.LintIssues {
					if issue.Rule == "missing-description" {
						hasDesc = true
						if issue.Severity != "error" {
							t.Errorf("missing-description should be error, got %s", issue.Severity)
						}
						if issue.Category != "structure" {
							t.Errorf("missing-description category should be structure, got %s", issue.Category)
						}
					}
					if issue.Rule == "empty-body" {
						hasBody = true
					}
				}
				if !hasDesc {
					t.Error("bad-skill should have missing-description issue")
				}
				if !hasBody {
					t.Error("bad-skill should have empty-body issue")
				}
			case "good-skill":
				goodSkillIssues = len(skill.LintIssues)
			}
		}
	}

	if badSkillIssues == 0 {
		t.Error("bad-skill should have lint issues")
	}
	if goodSkillIssues != 0 {
		t.Errorf("good-skill should have no lint issues, got %d", goodSkillIssues)
	}
}

const analyzeCleanSkill = "---\nname: good-skill\ndescription: Use this skill when you need to do good things and help users accomplish tasks efficiently\n---\n# Good Skill\nThis is the body content."

func TestAnalyze_FailOn(t *testing.T) {
	// warn-skill has one warning (no trigger phrase); bad-skill has errors.
	warnSkill := "---\nname: warn-skill\ndescription: This analyzes CSV data and generates reports for the user every single day\n---\n# Warn\nBody."
	badSkill := "---\nname: bad-skill\n---\n"

	cases := []struct {
		name     string
		skills   map[string]string
		args     []string
		wantFail string // error text; empty means the gate passes
	}{
		{"clean source passes", map[string]string{"good-skill": analyzeCleanSkill}, []string{"--fail-on", "warning"}, ""},
		{"warning passes an error gate", map[string]string{"warn-skill": warnSkill}, []string{"--fail-on", "error"}, ""},
		{"warning fails a warning gate", map[string]string{"warn-skill": warnSkill}, []string{"--fail-on=warning"}, "1 skill has lint warnings or errors (--fail-on warning)"},
		{"error fails an error gate", map[string]string{"bad-skill": badSkill, "warn-skill": warnSkill}, []string{"--fail-on", "error"}, "1 skill has lint errors (--fail-on error)"},
		{"filter narrows the gate", map[string]string{"bad-skill": badSkill, "good-skill": analyzeCleanSkill}, []string{"--fail-on", "error", "--filter", "good"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			for name, content := range tc.skills {
				sb.CreateSkill(name, map[string]string{"SKILL.md": content})
			}
			target := sb.CreateTarget("claude")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n")

			text := sb.RunCLI(append([]string{"analyze"}, tc.args...)...)
			jsonRun := sb.RunCLI(append([]string{"analyze", "--json"}, tc.args...)...)
			var parsed map[string]any
			if err := json.Unmarshal([]byte(jsonRun.Stdout), &parsed); err != nil {
				t.Fatalf("--json output must stay valid JSON: %v\n%s", err, jsonRun.Stdout)
			}
			if tc.wantFail == "" {
				text.AssertSuccess(t)
				jsonRun.AssertSuccess(t)
				return
			}
			text.AssertFailure(t)
			text.AssertAnyOutputContains(t, tc.wantFail)
			text.AssertOutputContains(t, "Lint issues")
			jsonRun.AssertFailure(t)
		})
	}
}

func TestAnalyze_FailOn_ChecksSkillsThatReachNoTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("bad-skill", map[string]string{"SKILL.md": "---\nname: bad-skill\n---\n"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("analyze", "--fail-on", "error")
	result.AssertFailure(t)
	result.AssertOutputContains(t, "Missing required 'description' field")
}

func TestAnalyze_FailOn_ChecksTargetLocalSkillsWhenTheSourceIsEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	local := filepath.Join(target, "local-bad")
	if err := os.MkdirAll(local, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "SKILL.md"), []byte("---\nname: local-bad\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n    mode: merge\n")

	result := sb.RunCLI("analyze", "claude", "--fail-on", "error")
	result.AssertFailure(t)
	result.AssertOutputContains(t, "Missing required 'description' field")

	jsonRun := sb.RunCLI("analyze", "claude", "--json", "--fail-on", "error")
	jsonRun.AssertFailure(t)
	jsonRun.AssertOutputContains(t, "local-bad")
}

func TestAnalyze_ReportsTargetErrorWhenTheSourceIsEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n    mode: merge\n    include: [\"[\"]\n")

	result := sb.RunCLI("analyze", "claude", "--no-tui")
	result.AssertFailure(t)
	result.AssertOutputContains(t, "target claude")
	result.AssertOutputNotContains(t, "No skills to analyze")
}

func TestAnalyze_FailOn_RejectsUnknownSeverity(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("analyze", "--fail-on", "info")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--fail-on must be error or warning")
}

func TestAnalyze_JSON_ReportsHiddenFilesInASkillFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("good-skill", map[string]string{"SKILL.md": analyzeCleanSkill, ".env": "TOKEN=x\n"})
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n")

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, `"rule": "hidden-files"`)
	result.AssertOutputContains(t, "(.env)")
}

// claudeSkillLoad is the note Claude Code logs each time a skill loads; a tool-use
// id marks a load Claude started, and none marks one the user typed.
func claudeSkillLoad(id, dir, toolUse string) string {
	source := ""
	if toolUse != "" {
		source = `"sourceToolUseID":"` + toolUse + `",`
	}
	return `{"type":"user","isMeta":true,"uuid":"` + id + `",` + source + `"timestamp":"` + time.Now().UTC().Format(time.RFC3339) +
		`","message":{"role":"user","content":[{"type":"text","text":"Base directory for this skill: ` + dir + `\n\nSteps."}]}}` + "\n"
}

func TestAnalyze_JSON_CountsSkillLoadsFromClaudeLogs(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("used", map[string]string{
		"SKILL.md": "---\nname: used\ndescription: A skill that gets loaded\n---\n# Used",
	})
	sb.CreateSkill("idle", map[string]string{
		"SKILL.md": "---\nname: idle\ndescription: A skill nobody loads\n---\n# Idle",
	})
	claude := sb.CreateTarget("claude")
	cursor := sb.CreateTarget("cursor")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claude + `
  cursor:
    path: ` + cursor + `
`)
	sb.RunCLI("sync").AssertSuccess(t)
	// Claude Code names the skill by its place in the target, a link into the source.
	loaded := filepath.Join(claude, "used")
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "projects", "p", "session.jsonl"),
		claudeSkillLoad("a", loaded, "toolu_1")+claudeSkillLoad("b", loaded, "toolu_2")+claudeSkillLoad("c", loaded, ""))

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)

	type skillUsage struct {
		Count   int `json:"count"`
		ByUser  int `json:"by_user"`
		ByAgent int `json:"by_agent"`
	}
	var out struct {
		Targets []struct {
			Name  string `json:"name"`
			Usage *struct {
				Days         int  `json:"days"`
				Who          bool `json:"who"`
				UnusedSkills int  `json:"unused_skills"`
				UnusedTokens int  `json:"unused_tokens"`
			} `json:"usage"`
			Skills []struct {
				Name              string      `json:"name"`
				DescriptionTokens int         `json:"description_tokens"`
				Usage             *skillUsage `json:"usage"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	for _, target := range out.Targets {
		switch target.Name {
		case "claude":
			if target.Usage == nil || target.Usage.Days != 30 || !target.Usage.Who || target.Usage.UnusedSkills != 1 {
				t.Fatalf("claude usage = %+v", target.Usage)
			}
			for _, skill := range target.Skills {
				switch skill.Name {
				case "used":
					if skill.Usage == nil || *skill.Usage != (skillUsage{Count: 3, ByUser: 1, ByAgent: 2}) {
						t.Errorf("used = %+v", skill.Usage)
					}
				case "idle":
					if skill.Usage == nil || skill.Usage.Count != 0 {
						t.Errorf("idle = %+v", skill.Usage)
					}
					if target.Usage.UnusedTokens != skill.DescriptionTokens {
						t.Errorf("unused tokens = %d, want idle's %d", target.Usage.UnusedTokens, skill.DescriptionTokens)
					}
				}
			}
		case "cursor":
			// Cursor keeps no log skillshare reads: no data, not "unused".
			if target.Usage != nil || target.Skills[0].Usage != nil {
				t.Errorf("cursor must carry no usage: %+v", target.Usage)
			}
		}
	}
	if len(out.Targets) != 2 {
		t.Fatalf("targets = %d, want 2", len(out.Targets))
	}

	plain := sb.RunCLI("analyze", "claude", "--no-tui")
	plain.AssertSuccess(t)
	plain.AssertOutputContains(t, "Not used in 30 days  1 skill, ~")
	plain.AssertOutputContains(t, "tokens · 3 uses")
	plain.AssertOutputContains(t, "tokens · not used")

	// A filter that leaves only used skills leaves nothing to call unused.
	filtered := sb.RunCLI("analyze", "claude", "--no-tui", "--filter", "used")
	filtered.AssertSuccess(t)
	filtered.AssertOutputNotContains(t, "Not used in 30 days")

	// The filtered JSON counts the matched skills only.
	idle := sb.RunCLI("analyze", "claude", "--json", "--filter", "idle")
	idle.AssertSuccess(t)
	idle.AssertOutputContains(t, `"unused_skills": 1`)
	used := sb.RunCLI("analyze", "claude", "--json", "--filter", "used")
	used.AssertSuccess(t)
	used.AssertOutputContains(t, `"unused_skills": 0`)
}

func TestAnalyzeProject_JSON_CountsLoadsFromTheProjectFolderOnly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(root, "deploy", map[string]string{
		"SKILL.md": "---\nname: deploy\ndescription: Ships the app\n---\n# Deploy",
	})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	// One load from this project's folder, one of a same-named skill from the global folder.
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "projects", "p", "session.jsonl"),
		claudeSkillLoad("a", filepath.Join(root, ".claude", "skills", "deploy"), "toolu_1")+
			claudeSkillLoad("b", filepath.Join(sb.Home, ".claude", "skills", "deploy"), "toolu_2"))

	result := sb.RunCLIInDir(root, "analyze", "-p", "--json")
	result.AssertSuccess(t)

	var out struct {
		Targets []struct {
			Skills []struct {
				Name  string `json:"name"`
				Usage *struct {
					Count int `json:"count"`
				} `json:"usage"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	if len(out.Targets) != 1 || len(out.Targets[0].Skills) != 1 {
		t.Fatalf("unexpected shape:\n%s", result.Stdout)
	}
	if u := out.Targets[0].Skills[0].Usage; u == nil || u.Count != 1 {
		t.Fatalf("deploy usage = %+v, want 1 load", u)
	}
}

// codex and universal both sync to ~/.agents/skills, so one Codex load from there
// counts for each; each says which other target counted it.
func TestAnalyze_NamesTheTargetsThatCountedTheSameLoads(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("review", map[string]string{
		"SKILL.md": "---\nname: review\ndescription: Reviews a change\n---\n# Review",
	})
	shared := filepath.Join(sb.Home, ".agents", "skills")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  codex:
    path: ` + shared + `
  universal:
    path: ` + shared + `
`)
	sb.WriteFile(filepath.Join(sb.Home, ".codex", "sessions", "2026", "12", "01", "rollout-a.jsonl"),
		`{"timestamp":"`+time.Now().UTC().Format(time.RFC3339)+`","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"cat\",\"`+shared+`/review/SKILL.md\"]}"}}`+"\n")

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)
	var out struct {
		Targets []struct {
			Name  string `json:"name"`
			Usage *struct {
				Shared []string `json:"shared"`
			} `json:"usage"`
			Skills []struct {
				Usage *struct {
					Shared []string `json:"shared"`
				} `json:"usage"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	want := map[string]string{"codex": "universal", "universal": "codex"}
	for _, target := range out.Targets {
		if target.Usage == nil || strings.Join(target.Usage.Shared, ",") != want[target.Name] {
			t.Errorf("%s usage = %+v, want shared with %s", target.Name, target.Usage, want[target.Name])
		}
		if len(target.Skills) != 1 || target.Skills[0].Usage == nil || strings.Join(target.Skills[0].Usage.Shared, ",") != want[target.Name] {
			t.Errorf("%s review usage = %+v, want shared with %s", target.Name, target.Skills, want[target.Name])
		}
	}
	if len(out.Targets) != 2 {
		t.Fatalf("targets = %d, want 2:\n%s", len(out.Targets), result.Stdout)
	}

	plain := sb.RunCLI("analyze", "universal", "--no-tui")
	plain.AssertSuccess(t)
	plain.AssertRowContains(t, "Also counted for", "codex")
}

func TestAnalyze_JSON_NoUsageWithoutRecentSessions(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("idle", map[string]string{
		"SKILL.md": "---\nname: idle\ndescription: A skill nobody loads\n---\n# Idle",
	})
	claude := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claude + `
`)

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)

	// Claude Code was never run here, so every skill would look unused.
	if strings.Contains(result.Stdout, `"usage"`) {
		t.Fatalf("usage reported without any session log:\n%s", result.Stdout)
	}
}

func TestSync_BudgetWarningNamesUnusedSkillsFromTheLastAnalyze(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("used", map[string]string{
		"SKILL.md": "---\nname: used\ndescription: " + strings.Repeat("loaded often ", 40) + "\n---\n# Used",
	})
	sb.CreateSkill("idle", map[string]string{
		"SKILL.md": "---\nname: idle\ndescription: " + strings.Repeat("never loaded ", 40) + "\n---\n# Idle",
	})
	claude := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
context_budget:
  warn_always_loaded_tokens: 50
targets:
  claude:
    path: ` + claude + `
`)
	sb.RunCLI("sync").AssertSuccess(t)
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "projects", "p", "session.jsonl"),
		claudeSkillLoad("a", filepath.Join(claude, "used"), "toolu_1"))

	// sync never reads the logs itself: before analyze has, it says nothing.
	before := sb.RunCLI("sync")
	before.AssertSuccess(t)
	if strings.Contains(before.Output(), "Not used") {
		t.Fatalf("sync read the session logs:\n%s", before.Output())
	}

	sb.RunCLI("analyze", "--json").AssertSuccess(t)
	after := sb.RunCLI("sync")
	after.AssertSuccess(t)
	after.AssertOutputContains(t, "Not used in 30 days: 1 skill, ~")

	asJSON := sb.RunCLI("sync", "--json")
	asJSON.AssertSuccess(t)
	asJSON.AssertOutputContains(t, `"unused_skills": 1`)
}

// A project declared in the global config shares the global source and the global
// Claude logs; a load still counts only for the target whose folder it came from.
func TestAnalyze_JSON_KeepsManagedProjectLoadsApartFromGlobal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("deploy", map[string]string{
		"SKILL.md": "---\nname: deploy\ndescription: Ships the app\n---\n# Deploy",
	})
	claude := sb.CreateTarget("claude")
	app := filepath.Join(sb.Home, "work", "app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claude + `
projects:
  ` + app + `:
    targets: [claude]
    skills: {}
`)
	sb.RunCLI("sync").AssertSuccess(t)
	inProject := filepath.Join(app, ".claude", "skills", "deploy")
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "projects", "p", "session.jsonl"),
		claudeSkillLoad("a", inProject, "toolu_1")+claudeSkillLoad("b", inProject, "toolu_2")+
			claudeSkillLoad("c", filepath.Join(claude, "deploy"), "toolu_3"))

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)

	var out struct {
		Targets []struct {
			Name   string `json:"name"`
			Skills []struct {
				Usage *struct {
					Count int `json:"count"`
				} `json:"usage"`
			} `json:"skills"`
		} `json:"targets"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	got := map[string]int{}
	for _, target := range out.Targets {
		if len(target.Skills) != 1 || target.Skills[0].Usage == nil {
			t.Fatalf("%s: unexpected skills:\n%s", target.Name, result.Stdout)
		}
		got[target.Name] = target.Skills[0].Usage.Count
	}
	if got["claude"] != 1 || got["app@claude"] != 2 || len(got) != 2 {
		t.Fatalf("loads per target = %v, want claude 1 and app@claude 2", got)
	}
}

// Under standard naming a nested skill's folder in the target is its own name, not
// the flat one, and that is the folder the agent's log names.
func TestAnalyze_JSON_CountsLoadsUnderStandardNaming(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateNestedSkill("frontend/dev", map[string]string{
		"SKILL.md": "---\nname: dev\ndescription: Front-end work\n---\n# Dev",
	})
	claude := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
target_naming: standard
targets:
  claude:
    path: ` + claude + `
    mode: copy
`)
	sb.RunCLI("sync").AssertSuccess(t)
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "projects", "p", "session.jsonl"),
		claudeSkillLoad("a", filepath.Join(claude, "dev"), "toolu_1"))

	result := sb.RunCLI("analyze", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, `"unused_skills": 0`)
	result.AssertOutputContains(t, `"count": 1`)
}

func TestAnalyze_SharedInstructions(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	env := sb.MachineEnv()
	env["CODEX_HOME"] = filepath.Join(sb.Home, ".codex")
	env["CLAUDE_CONFIG_DIR"] = filepath.Join(sb.Home, ".claude")

	setupSingleFileExtra(t, sb, "house", "AGENTS.md", "abcdefgh")
	setupSingleFileExtra(t, sb, "team", "AGENTS.md", "中文語")
	setupSingleFileExtra(t, sb, "spare", "AGENTS.md", "abcd")
	base := `source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + sb.CreateTarget("claude") + `
  gemini:
    path: ` + sb.CreateTarget("gemini") + `
  universal:
    path: ~/.agents/skills
`
	run := func(args ...string) *testutil.Result {
		t.Helper()
		result := sb.RunCLIEnv(env, append([]string{"analyze", "-g"}, args...)...)
		result.AssertSuccess(t)
		return result
	}
	sb.WriteConfig(base)
	run("--json").AssertOutputNotContains(t, `"instructions"`)
	sharedConfig := base + `extras:
  - name: house
    file: AGENTS.md
    targets:
      - path: ~/.claude
        as: CLAUDE.md
        mode: import
      - path: ~/.gemini
        as: GEMINI.md
        mode: copy
      - path: ~/.codex
        mode: copy
  - name: team
    file: AGENTS.md
    targets:
      - path: ~/.claude
        as: CLAUDE.md
        mode: import
  - name: spare
    file: AGENTS.md
    targets: []
`
	sb.WriteConfig(sharedConfig)

	check := func(want string, args ...string) {
		t.Helper()
		var report struct {
			Instructions any `json:"instructions"`
		}
		result := run(append(args, "--json")...)
		if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
			t.Fatal(err)
		}
		var expected any
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(report.Instructions, expected) {
			t.Errorf("instructions = %v, want %s", report.Instructions, want)
		}
	}
	const house = `{"name":"house","estimated_tokens":2,"status":"synced"}`
	const claude = `{"name":"claude","estimated_tokens":5,"files":[` + house + `,{"name":"team","estimated_tokens":3,"status":"synced"}]}`
	const all = `[` + claude + `,{"name":"codex","estimated_tokens":2,"files":[` + house + `]},
		{"name":"gemini","estimated_tokens":2,"files":[` + house + `]}]`
	t.Run("unattached", func(t *testing.T) {
		result := run("--json")
		var report struct {
			Files []struct {
				Name   string
				Tokens int `json:"estimated_tokens"`
			} `json:"instruction_files"`
		}
		if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
			t.Fatal(err)
		}
		if len(report.Files) != 3 || report.Files[2].Name != "spare" || report.Files[2].Tokens != 1 {
			t.Errorf("unexpected files: %+v", report.Files)
		}
		run("--no-tui").AssertOutputContains(t, "All shared instruction files")
	})
	t.Run("unsynced", func(t *testing.T) {
		run("--no-tui").AssertOutputContains(t, "~3 tokens (not synced, not in total)")
		check(`[{"name":"claude","estimated_tokens":0,"files":[{"name":"house","estimated_tokens":2,"status":"not synced"},{"name":"team","estimated_tokens":3,"status":"not synced"}]}]`, "claude")
	})
	t.Run("missing source", func(t *testing.T) {
		sb.WriteConfig(base + `extras:
  - name: missing
    file: AGENTS.md
    targets:
      - path: ~/.claude
        as: CLAUDE.md
        mode: import
`)
		result := run("--no-tui")
		result.AssertOutputContains(t, "no source")
		result.AssertOutputNotContains(t, "~0 tokens (no source")
		check(`[{"name":"claude","estimated_tokens":0,"files":[{"name":"missing","status":"no source"}]}]`)
	})
	sb.WriteConfig(sharedConfig)
	sb.RunCLIEnv(env, "sync", "extras", "-g").AssertSuccess(t)
	checkSynced := func() {
		t.Helper()
		check(all)
		check("["+claude+"]", "claude")
	}
	checkSynced()
	run("--no-tui").AssertOutputContains(t, "Shared instruction files")

	sb.CreateSkill("sample", map[string]string{"SKILL.md": "---\nname: sample\ndescription: Example\n---\nBody"})
	checkSynced()
	result := run("--no-tui")
	for _, part := range []string{"Shared instruction files", "house", "team", "~5 tokens", "~2 tokens", "~3 tokens"} {
		result.AssertOutputContains(t, part)
	}
	run("--filter", "sample", "--json").AssertOutputNotContains(t, `"instructions"`)
	run("--filter", "sample", "--no-tui").AssertOutputNotContains(t, "Shared instruction files")
}
