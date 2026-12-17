//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// listingWarnings runs sync with args and returns context_cost.skill_listing.
func listingWarnings(t *testing.T, sb *testutil.Sandbox, args ...string) []struct {
	Target      string `json:"target"`
	Limit       int    `json:"limit"`
	LimitSource string `json:"limit_source"`
} {
	t.Helper()
	result := sb.RunCLI(append([]string{"sync", "--json"}, args...)...)
	result.AssertSuccess(t)
	var out struct {
		ContextCost struct {
			SkillListing []struct {
				Target      string `json:"target"`
				Limit       int    `json:"limit"`
				LimitSource string `json:"limit_source"`
			} `json:"skill_listing"`
		} `json:"context_cost"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("parse sync --json: %v\n%s", err, result.Stdout)
	}
	return out.ContextCost.SkillListing
}

func TestSync_ListingComparesWithTheSettingItLeaves(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	claudeDir := filepath.Join(sb.Home, ".claude")
	sb.SetEnv("CLAUDE_CONFIG_DIR", claudeDir)

	// 100 descriptions of ~400 characters: ~40,000, over Claude Code's 1% of a
	// 1M window (30,000 characters) and under 2%.
	desc := strings.TrimSpace(strings.Repeat("Checks the listing limit with plain words. ", 9))
	for i := range 100 {
		name := fmt.Sprintf("skill-%02d", i)
		sb.CreateSkill(name, map[string]string{
			"SKILL.md": "---\nname: " + name + "\ndescription: " + desc + "\n---\n# Body",
		})
	}
	targetPath := sb.CreateTarget("claude")
	config := func(budget string) {
		sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    skills:
      path: ` + targetPath + budget + `
`)
	}

	config("\n      listing_budget: 0.02")
	if got := listingWarnings(t, sb); len(got) != 0 {
		t.Fatalf("the budget covers the listing, got %+v", got)
	}
	settings := filepath.Join(claudeDir, "settings.json")
	if !strings.Contains(sb.ReadFile(settings), `"skillListingBudgetFraction": 0.02`) {
		t.Fatalf("settings.json = %s", sb.ReadFile(settings))
	}

	// Without the budget, sync removes the key it wrote: a dry run compares
	// with the default it would leave, and so does the sync that removes it.
	config("")
	for _, args := range [][]string{{"--dry-run"}, nil} {
		got := listingWarnings(t, sb, args...)
		if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != "default" || got[0].Limit != 30000 {
			t.Fatalf("sync %v = %+v", args, got)
		}
	}
	if strings.Contains(sb.ReadFile(settings), "skillListingBudgetFraction") {
		t.Fatalf("settings.json = %s", sb.ReadFile(settings))
	}

	// A value set by hand stays, so Claude Code keeps applying it: the budget
	// it blocks is not the limit compared, in sync, its dry run or analyze.
	sb.WriteFile(settings, `{"skillListingBudgetFraction": 0.005}`)
	config("\n      listing_budget: 0.02")
	handSet := func(what string, got []struct {
		Target      string `json:"target"`
		Limit       int    `json:"limit"`
		LimitSource string `json:"limit_source"`
	}) {
		t.Helper()
		if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != "agent setting" || got[0].Limit != 15000 {
			t.Fatalf("%s = %+v", what, got)
		}
	}
	for _, args := range [][]string{{"--dry-run"}, nil} {
		handSet(fmt.Sprintf("sync %v", args), listingWarnings(t, sb, args...))
	}
	if !strings.Contains(sb.ReadFile(settings), "0.005") {
		t.Fatalf("settings.json = %s", sb.ReadFile(settings))
	}
	analyzed := sb.RunCLI("analyze", "--json")
	analyzed.AssertSuccess(t)
	var out struct {
		SkillListing []struct {
			Target      string `json:"target"`
			Limit       int    `json:"limit"`
			LimitSource string `json:"limit_source"`
		} `json:"skill_listing"`
	}
	if err := json.Unmarshal([]byte(analyzed.Stdout), &out); err != nil {
		t.Fatalf("parse analyze --json: %v\n%s", err, analyzed.Stdout)
	}
	handSet("analyze", out.SkillListing)
	sb.WriteFile(settings, `{}`)
	config("")

	// Claude Code lists no skill with disable-model-invocation: true.
	for i := range 40 {
		name := fmt.Sprintf("skill-%02d", i)
		sb.WriteFile(filepath.Join(sb.SourcePath, name, "SKILL.md"),
			"---\nname: "+name+"\ndescription: "+desc+"\ndisable-model-invocation: true\n---\n# Body")
	}
	if got := listingWarnings(t, sb); len(got) != 0 {
		t.Fatalf("manual-only skills do not count, got %+v", got)
	}
}

// A project target's own listing_budget is the limit its comparison uses, and
// a project sync never writes the Agent's user-wide setting.
func TestSyncProject_ListingUsesTheProjectBudgetAndWritesNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	claudeDir := filepath.Join(sb.Home, ".claude")
	sb.SetEnv("CLAUDE_CONFIG_DIR", claudeDir)
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	root := sb.SetupProjectDir("claude")
	// ~40,000 characters of descriptions, over a project budget of 0.5% (15,000).
	desc := strings.TrimSpace(strings.Repeat("Checks the listing limit with plain words. ", 9))
	for i := range 100 {
		name := fmt.Sprintf("skill-%02d", i)
		sb.CreateProjectSkill(root, name, map[string]string{
			"SKILL.md": "---\nname: " + name + "\ndescription: " + desc + "\n---\n# Body",
		})
	}
	sb.WriteProjectConfig(root, `targets:
  - name: claude
    skills:
      listing_budget: 0.005
`)

	result := sb.RunCLIInDir(root, "sync", "-p", "--json")
	result.AssertSuccess(t)
	var out struct {
		ContextCost struct {
			SkillListing []struct {
				Target       string `json:"target"`
				Limit        int    `json:"limit"`
				LimitSource  string `json:"limit_source"`
				BudgetTarget string `json:"budget_target"`
			} `json:"skill_listing"`
		} `json:"context_cost"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("parse sync -p --json: %v\n%s", err, result.Stdout)
	}
	got := out.ContextCost.SkillListing
	if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != "listing_budget" || got[0].Limit != 15000 || got[0].BudgetTarget != "" {
		t.Fatalf("skill_listing = %+v", got)
	}
	if sb.FileExists(filepath.Join(claudeDir, "settings.json")) {
		t.Fatalf("a project sync wrote settings.json: %s", sb.ReadFile(filepath.Join(claudeDir, "settings.json")))
	}
}
