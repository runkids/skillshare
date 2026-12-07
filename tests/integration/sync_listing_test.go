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

	// 30 descriptions of ~400 characters: ~3,000 tokens, over Claude Code's
	// 1% of a 200K window (2,000 tokens) and under 2%.
	desc := strings.TrimSpace(strings.Repeat("Checks the listing limit with plain words. ", 9))
	for i := range 30 {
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
		if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != "default" || got[0].Limit != 2000 {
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
		if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != "agent setting" || got[0].Limit != 1000 {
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
	for i := range 20 {
		name := fmt.Sprintf("skill-%02d", i)
		sb.WriteFile(filepath.Join(sb.SourcePath, name, "SKILL.md"),
			"---\nname: "+name+"\ndescription: "+desc+"\ndisable-model-invocation: true\n---\n# Body")
	}
	if got := listingWarnings(t, sb); len(got) != 0 {
		t.Fatalf("manual-only skills do not count, got %+v", got)
	}
}
