package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/listing"
)

func listingEntry(name string, skills, descChars int) analyzeTargetEntry {
	e := analyzeTargetEntry{Name: name}
	for i := 0; i < skills; i++ {
		e.Skills = append(e.Skills, analyzeSkillEntry{
			Name:              fmt.Sprintf("skill-%02d", i),
			DescriptionChars:  descChars,
			DescriptionTokens: descChars / 4,
		})
	}
	return e
}

func TestCheckListing(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	// 100 skills of 400 characters: over Claude Code's 1% of a 1M window
	// (30,000 characters).
	entries := []analyzeTargetEntry{listingEntry("claude", 100, 400), listingEntry("cursor", 100, 400)}
	budget := 0.02

	got := checkListing(entries, map[string]config.TargetConfig{"claude": {}, "cursor": {}}, false, nil)
	if len(got) != 1 || got[0].Target != "claude" || got[0].Listing != 40000 || got[0].Limit != 30000 || got[0].Unit != "chars" ||
		got[0].Window != 1000000 || got[0].LimitSource != "default" || got[0].Setting != "skillListingBudgetFraction" {
		t.Fatalf("got %+v", got)
	}

	got = checkListing(entries, map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}, false, nil)
	if len(got) != 0 {
		t.Fatalf("a raised budget covers the listing, got %+v", got)
	}

	// A value set in the Agent's own settings is the limit the Agent applies.
	if err := os.WriteFile(filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"), []byte(`{"skillListingBudgetFraction": 0.02}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got = checkListing(entries, map[string]config.TargetConfig{"claude": {}}, false, nil); len(got) != 0 {
		t.Fatalf("the Agent's own value covers the listing, got %+v", got)
	}
	// A dry run that would remove that value compares with the default again.
	planned := &listing.Result{Changes: []listing.Change{{File: filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"), Key: "skillListingBudgetFraction", Action: listing.ActionRemove}}}
	if got = checkListing(entries, map[string]config.TargetConfig{"claude": {}}, false, planned); len(got) != 1 || got[0].LimitSource != listing.LimitDefault {
		t.Fatalf("a planned removal brings the default back, got %+v", got)
	}

	// Claude Code lists no manual-only skill: 25 of the 100 leave 30,000 characters, at the limit.
	for i := range 25 {
		entries[0].Skills[i].manualOnly = true
	}
	if got = checkListing(entries, map[string]config.TargetConfig{"claude": {}}, false, planned); len(got) != 0 {
		t.Fatalf("manual-only skills do not count, got %+v", got)
	}
}

func TestCheckListingCountsCharactersWhereTheAgentDoes(t *testing.T) {
	// 40 descriptions of 400 characters, in a script where each character is
	// one estimated token: 16,000 characters is over Qwen Code's 8,000.
	e := analyzeTargetEntry{Name: "qwen"}
	for i := 0; i < 40; i++ {
		e.Skills = append(e.Skills, analyzeSkillEntry{Name: fmt.Sprintf("s%d", i), DescriptionChars: 400, DescriptionTokens: 400})
	}
	got := checkListing([]analyzeTargetEntry{e}, map[string]config.TargetConfig{"qwen": {}}, false, nil)
	if len(got) != 1 || got[0].Unit != "chars" || got[0].Listing != 16000 || got[0].Limit != 8000 {
		t.Fatalf("got %+v", got)
	}
}

func TestPrintListingWarningNamesTheGlobalTargetsToRaise(t *testing.T) {
	out := captureStdout(t, func() {
		printListingWarning([]listing.Warning{
			{Target: "claude-work", Unit: "tokens", Listing: 3000, Limit: 2000, Setting: "skillListingBudgetFraction", BudgetTarget: "claude-work"},
			{Target: "qwen", Unit: "chars", Listing: 9000, Limit: 8000},
			{Target: "codex", Unit: "tokens", Listing: 5000, Limit: 3000, Setting: "skills.max_context_tokens", LimitSource: listing.LimitBudget},
			{Target: "claude", Unit: "tokens", Listing: 3000, Limit: 1000, Setting: "skillListingBudgetFraction", LimitSource: listing.LimitAgent},
		})
	})
	// A value set outside skillshare stays: the hint points at the setting.
	if !strings.Contains(out, "The limit of claude is the value already in the Agent's own setting, which sync leaves in place: raise it there.") {
		t.Fatalf("output = %q", out)
	}
	if !strings.Contains(out, "Raise it with skills.listing_budget on the global target claude-work; a global sync writes it to the Agent.") {
		t.Fatalf("output = %q", out)
	}
	// A project target's own budget is the limit compared: the hint points back to it.
	if !strings.Contains(out, "The limit of codex is the project's own skills.listing_budget, which only changes the comparison: raise or remove it there.") {
		t.Fatalf("output = %q", out)
	}
}

func TestPrintListingWarningNamesWhatElseFillsTheLimit(t *testing.T) {
	out := captureStdout(t, func() {
		printListingWarning([]listing.Warning{
			{Target: "antigravity", Unit: "tokens", Listing: 21000, Limit: 20000, Shared: true, PoolTokens: 18000, PoolUncounted: 2, Overflow: "drops the largest entries and keeps their names"},
			{Target: "copilot", Unit: "chars", Listing: 16000, Limit: 15000, Reader: "VS Code", Others: "Copilot CLI picks skills per turn and documents no listing limit", Overflow: "VS Code lists the remaining skills by name only"},
		})
	})
	for _, want := range []string{
		"~21,000 tokens (~18,000 tokens of it MCP tools), 2 MCP servers not counted yet, limit ~20,000 tokens, shared with MCP tools, subagents and workflows",
		"16,000 characters, limit 15,000 characters in VS Code",
		"Copilot CLI picks skills per turn and documents no listing limit",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
}

func TestListingLimitTextPrintsAPlainPercentage(t *testing.T) {
	for window, want := range map[int]string{200000: "(7% of a 200K window)", 1000000: "(7% of a 1M window)"} {
		if got := listingLimitText(listing.Warning{Unit: "chars", Limit: 14000, Fraction: 0.07, Window: window}); !strings.Contains(got, want) {
			t.Fatalf("listingLimitText = %q, want %q", got, want)
		}
	}
}
