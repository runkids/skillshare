package listing

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/tokens"
)

// listOf is n skills whose name and description take descChars characters.
func listOf(n, descChars int) []Skill {
	desc := strings.Repeat("a", descChars-6)
	list := make([]Skill, n)
	for i := range list {
		text := "skill " + desc
		list[i] = Skill{Chars: len(text), Tokens: tokens.Estimate(text), Description: desc}
	}
	return list
}

func TestMeasureCapsOnlyTheDescription(t *testing.T) {
	long := strings.Repeat("a", 6144)
	text := "a-long-skill " + long
	list := []Skill{{Chars: len(text), Tokens: tokens.Estimate(text), Description: long}, {Chars: 100, Tokens: 25, Description: "short"}}
	// The name and its separator count whole; the description up to the cap.
	if got := Measure(list, config.ListingUnitChars, 1536); got != len("a-long-skill ")+1536+100 {
		t.Fatalf("chars = %d", got)
	}
	capped := tokens.Estimate("a-long-skill " + long[:1536])
	if got := Measure(list, config.ListingUnitTokens, 1536); got < capped+25-1 || got > capped+25+1 {
		t.Fatalf("tokens = %d, want about %d", got, capped+25)
	}
	if got := Measure(list, config.ListingUnitTokens, 0); got != list[0].Tokens+25 {
		t.Fatalf("without a cap = %d", got)
	}
}

func TestCheckReadsThePlainTargetsOwnSettingWhenTheEnvironmentPointsAtAnAccount(t *testing.T) {
	work := t.TempDir()
	// The account raised its own limit; the plain target must not read it.
	if err := os.WriteFile(filepath.Join(work, "settings.json"), []byte(`{"skillListingBudgetFraction": 0.05}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// The variable names the account directory by another path: a symlink, or
	// a case variant where links need a privilege (Windows).
	alias := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(work, alias); err != nil {
		alias = strings.ToUpper(work)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", alias)
	targets := map[string]config.TargetConfig{
		"claude":      {},
		"claude-work": {Agent: "claude", ConfigDir: work},
	}
	got := Check(map[string][]Skill{"claude": listOf(30, 400), "claude-work": listOf(30, 400)}, targets, false, nil)
	if len(got) != 1 || got[0].Target != "claude" || got[0].LimitSource != LimitDefault {
		t.Fatalf("got %+v", got)
	}
}

func TestCheckNamesTheGlobalTargetWhoseBudgetSetsTheLimit(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	targets := map[string]config.TargetConfig{
		"claude":      {},
		"claude-work": {Agent: "claude", ConfigDir: t.TempDir()},
		"qwen":        {},
	}
	skills := map[string][]Skill{"claude": listOf(30, 400), "claude-work": listOf(30, 400), "qwen": listOf(40, 400)}
	budgets := func(project bool) map[string]string {
		out := map[string]string{}
		for _, w := range Check(skills, targets, project, nil) {
			out[w.Target] = w.BudgetTarget
		}
		return out
	}
	// An account's limit lives in its own config_dir, so its own budget sets
	// it; Qwen Code has no setting to write.
	if got := budgets(false); got["claude"] != "claude" || got["claude-work"] != "claude-work" || got["qwen"] != "" || len(got) != 3 {
		t.Fatalf("global = %v", got)
	}
	// A project sync never writes the setting: the Agent's global target does.
	if got := budgets(true); got["claude-work"] != "claude" || got["claude"] != "claude" {
		t.Fatalf("project = %v", got)
	}
	// A project target's own budget is the limit compared, so no global
	// target can clear the warning.
	low := 0.005
	targets["claude"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{ListingBudget: &low}}
	for _, w := range Check(skills, targets, true, nil) {
		if w.Target == "claude" && (w.LimitSource != LimitBudget || w.BudgetTarget != "") {
			t.Fatalf("project budget = %+v", w)
		}
	}
}

func TestCheckComparesEveryAgentSharingAFolder(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	dir := t.TempDir()
	targets := config.WithSharedSkillsTargets(map[string]config.TargetConfig{
		"codex": {Skills: &config.ResourceTargetConfig{Path: dir}},
		"qwen":  {Skills: &config.ResourceTargetConfig{Path: dir}},
	}, "merge")
	// One analyzed target stands for the folder, as a managed project's does:
	// 50 entries of 400 characters are over Codex's ~4,000 tokens and over
	// Qwen Code's 8,000 characters.
	got := Check(map[string][]Skill{"codex": listOf(50, 400)}, targets, false, nil)
	if len(got) != 2 || got[0].Target != "codex" || got[1].Target != "qwen" || got[1].Group != "codex" || got[1].Unit != config.ListingUnitChars {
		t.Fatalf("got %+v", got)
	}
}

func TestCheckGivesUniversalCodexsLimit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", home)
	dir := t.TempDir()
	// universal writes the folder Codex reads as its own.
	got := Check(map[string][]Skill{"universal": listOf(50, 400)}, map[string]config.TargetConfig{"universal": {}}, false, nil)
	if len(got) != 1 || got[0].Agent != "codex" || got[0].Limit != 4000 || got[0].Reader != "Codex" || got[0].Setting != "skills.max_context_tokens" || got[0].BudgetTarget != "universal" {
		t.Fatalf("universal = %+v", got)
	}
	// A project's universal folder names the global universal target.
	if got := Check(map[string][]Skill{"universal": listOf(50, 400)}, map[string]config.TargetConfig{"universal": {}}, true, nil); len(got) != 1 || got[0].BudgetTarget != "universal" {
		t.Fatalf("project universal = %+v", got)
	}
	// With codex writing the same folder, Codex's one limit is compared once,
	// under the analyzed target, which carries the budget.
	low := 3000.0
	targets := config.WithSharedSkillsTargets(map[string]config.TargetConfig{
		"codex":     {Skills: &config.ResourceTargetConfig{Path: dir}},
		"universal": {Skills: &config.ResourceTargetConfig{Path: dir, ListingBudget: &low}},
	}, "merge")
	got = Check(map[string][]Skill{"universal": listOf(50, 400)}, targets, false, nil)
	if len(got) != 1 || got[0].Target != "universal" || got[0].Limit != 3000 || got[0].LimitSource != LimitBudget {
		t.Fatalf("shared folder = %+v", got)
	}
	// Its budget writes Codex's own setting.
	wants := Wants(map[string]config.TargetConfig{"universal": {Skills: &config.ResourceTargetConfig{ListingBudget: &low}}}, nil)
	if len(wants) != 1 || wants[0].File != filepath.Join(home, "config.toml") || wants[0].Key != "skills.max_context_tokens" || *wants[0].Value != 3000 {
		t.Fatalf("wants = %+v", wants)
	}
}

func TestWants(t *testing.T) {
	work := t.TempDir()
	// An account shell: CLAUDE_CONFIG_DIR points at the account's directory.
	t.Setenv("CLAUDE_CONFIG_DIR", work)
	v := 0.02
	targets := map[string]config.TargetConfig{
		"claude":      {Skills: &config.ResourceTargetConfig{ListingBudget: &v}},
		"claude-work": {Agent: "claude", ConfigDir: work},
		"codex":       {},
	}
	wants := Wants(targets, map[string]error{"codex": errors.New("invalid")})
	byTarget := map[string]Want{}
	for _, w := range wants {
		byTarget[w.Target] = w
	}
	if w := byTarget["claude"]; w.File != config.DefaultListingSettingFile("claude") || w.Value == nil || *w.Value != 0.02 {
		t.Fatalf("the plain target must keep the default directory, got %+v", w)
	}
	if w := byTarget["claude-work"]; w.File != filepath.Join(work, "settings.json") || w.Value != nil {
		t.Fatalf("got %+v", w)
	}
	if w := byTarget["codex"]; !w.Keep {
		t.Fatalf("an invalid target keeps its key, got %+v", w)
	}
}
