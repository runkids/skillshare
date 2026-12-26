//go:build !online

package integration

import (
	"encoding/json"
	"testing"

	"skillshare/internal/testutil"
)

func TestSync_TokenSummary(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ndescription: A test skill for token counting\n---\n# Body content",
	})
	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + `
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Context  ~")
	result.AssertAnyOutputContains(t, "always loaded")
	result.AssertAnyOutputContains(t, "on demand")
}

func TestSync_TokenSummary_Quiet(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ndescription: A test skill\n---\n# Body",
	})
	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + `
`)

	result := sb.RunCLI("sync", "--quiet")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Context  ~")
}

func TestSync_BudgetWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ndescription: This is a skill with a sufficiently long description text for testing budget warnings\n---\n# Body content here",
	})
	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + `
context_budget:
  warn_always_loaded_tokens: 1
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Always-loaded context is")
	result.AssertAnyOutputContains(t, "over budget (")
}

func TestSync_JSON_ContextCost(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ndescription: A test skill\n---\n# Body",
	})
	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + `
`)

	result := sb.RunCLI("sync", "--json")
	result.AssertSuccess(t)

	var output map[string]json.RawMessage
	if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
		t.Fatalf("failed to parse JSON output: %v", err)
	}
	if _, ok := output["context_cost"]; !ok {
		t.Error("expected context_cost field in JSON output")
	}

	var cost struct {
		Groups []struct {
			Targets            []string `json:"targets"`
			AlwaysLoadedTokens int      `json:"always_loaded_tokens"`
			OnDemandTokens     int      `json:"on_demand_tokens"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(output["context_cost"], &cost); err != nil {
		t.Fatalf("failed to parse context_cost: %v", err)
	}
	if len(cost.Groups) == 0 {
		t.Error("expected at least one context cost group")
	}
}

func TestSync_BudgetWarning_Quiet_Suppresses_Text(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ndescription: Some description\n---\n# Body",
	})
	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + `
context_budget:
  warn_always_loaded_tokens: 1
`)

	result := sb.RunCLI("sync", "--quiet")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Always-loaded context is")
}

func TestSync_JSON_ContextCostDisabledSymlink(t *testing.T) {
	for _, scope := range []string{"global", "project"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			files := map[string]string{
				"SKILL.md": "---\nname: one\ndescription: A long enough description\n---\nBody",
			}
			const budget = `context_budget:
  warn_always_loaded_tokens: 1
`
			run := sb.RunCLI
			if scope == "project" {
				root := sb.SetupProjectDir("claude")
				sb.CreateProjectSkill(root, "one", files)
				sb.WriteProjectConfig(root, `targets:
  - name: claude
    skills:
      mode: symlink
`+budget)
				run = func(args ...string) *testutil.Result {
					return sb.RunCLIInDir(root, append(args, "-p")...)
				}
			} else {
				sb.CreateSkill("one", files)
				sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: symlink
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + "\n" + budget)
			}
			run("disable", "one").AssertSuccess(t)
			summary := run("sync")
			summary.AssertSuccess(t)
			summary.AssertAnyOutputContains(t, "Synced 0 skills to 1 target")

			result := run("sync", "--json")
			result.AssertSuccess(t)
			var output struct {
				Cost struct {
					Warnings []struct {
						Target string `json:"target"`
					} `json:"warnings"`
				} `json:"context_cost"`
			}
			if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
				t.Fatal(err)
			}
			if len(output.Cost.Warnings) != 1 || output.Cost.Warnings[0].Target != "claude" {
				t.Fatalf("expected budget warning for linked skill, got %s", result.Stdout)
			}
		})
	}
}
