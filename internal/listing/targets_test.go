package listing

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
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
	// A value set in the Agent by hand stays where sync leaves it, so a
	// budget cannot raise it there; a project may read one skillshare wrote.
	if err := os.WriteFile(filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), "settings.json"), []byte(`{"skillListingBudgetFraction": 0.005}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := budgets(false); got["claude"] != "" || got["claude-work"] != "claude-work" {
		t.Fatalf("global, value set in the Agent = %v", got)
	}
	if got := budgets(true); got["claude"] != "claude" {
		t.Fatalf("project, value set in the Agent = %v", got)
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
	// A sync analyzes both: still one comparison, under the target that
	// carries the budget, which stands for codex too.
	both := map[string][]Skill{"codex": listOf(50, 400), "universal": listOf(50, 400)}
	got = Check(both, targets, false, nil)
	if len(got) != 1 || got[0].Target != "universal" || got[0].Limit != 3000 || len(got[0].Also) != 1 || got[0].Also[0] != "codex" {
		t.Fatalf("both analyzed = %+v", got)
	}
	// Without a budget the first by name is compared, so the hint names one target.
	plain := config.WithSharedSkillsTargets(map[string]config.TargetConfig{
		"codex":     {Skills: &config.ResourceTargetConfig{Path: dir}},
		"universal": {Skills: &config.ResourceTargetConfig{Path: dir}},
	}, "merge")
	// Analyzed alone, universal is compared itself rather than the codex
	// writer it shares the folder with.
	got = Check(map[string][]Skill{"universal": listOf(50, 400)}, plain, false, nil)
	if len(got) != 1 || got[0].Target != "universal" || got[0].Group != "" || got[0].Also != nil {
		t.Fatalf("universal analyzed alone = %+v", got)
	}
	got = Check(both, plain, false, nil)
	if len(got) != 1 || got[0].Target != "codex" || got[0].BudgetTarget != "codex" || len(got[0].Also) != 1 || got[0].Also[0] != "universal" {
		t.Fatalf("both analyzed without a budget = %+v", got)
	}
	// The comparison that stands for both keeps universal's note on the
	// other programs scanning the folder.
	if got[0].Reader != "Codex" || got[0].Others == "" {
		t.Fatalf("shared warning lost universal's reader = %+v", got[0])
	}
	// A value set in Codex by hand is not replaced by a higher budget, so
	// Codex still applies it, under the target that carries the budget too.
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte("[skills]\nmax_context_tokens = 4000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	high := 8000.0
	raised := config.WithSharedSkillsTargets(map[string]config.TargetConfig{
		"codex":     {Skills: &config.ResourceTargetConfig{Path: dir}},
		"universal": {Skills: &config.ResourceTargetConfig{Path: dir, ListingBudget: &high}},
	}, "merge")
	got = Check(both, raised, false, nil)
	if len(got) != 1 || got[0].Target != "universal" || got[0].Limit != 4000 || got[0].LimitSource != LimitAgent || len(got[0].Also) != 1 || got[0].Also[0] != "codex" {
		t.Fatalf("hand-set value under a higher budget = %+v", got)
	}
	// A project's universal budget is only compared: there the stricter
	// Codex value read by the codex writer is the one reported.
	if got = Check(both, raised, true, nil); len(got) != 1 || got[0].Target != "codex" || got[0].Limit != 4000 || got[0].LimitSource != LimitAgent {
		t.Fatalf("project, hand-set value under a higher budget = %+v", got)
	}
	// Its budget writes Codex's own setting.
	wants := Wants(map[string]config.TargetConfig{"universal": {Skills: &config.ResourceTargetConfig{ListingBudget: &low}}}, nil)
	if len(wants) != 1 || wants[0].File != filepath.Join(home, "config.toml") || wants[0].Key != "skills.max_context_tokens" || *wants[0].Value != 3000 {
		t.Fatalf("wants = %+v", wants)
	}
}

func TestCheckLeavesOutManualOnlySkillsWhereTheAgentDoes(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	// 30 skills of 400 characters are ~3,000 tokens, over Claude Code's 2,000.
	// With 10 of them manual-only, Claude Code lists 2,000 tokens: at the limit.
	list := listOf(30, 400)
	for i := range list {
		list[i].Tokens = 100
		list[i].ManualOnly = i < 10
	}
	targets := map[string]config.TargetConfig{"claude": {}, "claude-work": {Agent: "claude", ConfigDir: t.TempDir()}, "qwen": {}}
	got := Check(map[string][]Skill{"claude": list, "claude-work": list, "qwen": listOf(30, 400)}, targets, false, nil)
	if len(got) != 1 || got[0].Target != "qwen" {
		t.Fatalf("got %+v", got)
	}
	// An Agent that documents no such rule counts every skill.
	qwen := slices.Clone(list)
	if got := Check(map[string][]Skill{"qwen": qwen[:24]}, targets, false, nil); len(got) != 1 || got[0].Listing != 24*400 {
		t.Fatalf("qwen = %+v", got)
	}
	if list[0].ManualOnly != true {
		t.Fatal("Check changed the caller's list")
	}
	// VS Code, whose limit the copilot target gets, leaves them out too: 50
	// skills of 400 characters are over its 15,000, the 35 it lists are not.
	copilot := map[string]config.TargetConfig{"copilot": {}}
	vscode := listOf(50, 400)
	if got := Check(map[string][]Skill{"copilot": vscode}, copilot, false, nil); len(got) != 1 || got[0].Listing != 20000 {
		t.Fatalf("copilot = %+v", got)
	}
	for i := range 15 {
		vscode[i].ManualOnly = true
	}
	if got := Check(map[string][]Skill{"copilot": vscode}, copilot, false, nil); len(got) != 0 {
		t.Fatalf("copilot with manual-only skills = %+v", got)
	}
}

func TestCheckIgnoresABudgetSyncRefuses(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	// ~5,000 tokens, over Codex's default 4,000 and Copilot's 15,000 characters.
	skills := map[string][]Skill{"codex": listOf(50, 400), "copilot": listOf(50, 400)}
	over, zero := 20000.0, 0.0
	targets := map[string]config.TargetConfig{
		"codex":   {Skills: &config.ResourceTargetConfig{ListingBudget: &over}},
		"copilot": {Skills: &config.ResourceTargetConfig{ListingBudget: &zero}},
	}
	if config.ValidateListingBudget("codex", targets["codex"]) == nil || config.ValidateListingBudget("copilot", targets["copilot"]) == nil {
		t.Fatal("both budgets must be invalid")
	}
	// sync skips both targets and writes nothing, so each Agent keeps its default.
	got := Check(skills, targets, false, nil)
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	for _, w := range got {
		if w.LimitSource != LimitDefault || w.BudgetTarget != "" {
			t.Fatalf("an invalid budget is not the limit, got %+v", w)
		}
	}
	if got[0].Limit != 4000 || got[1].Limit != 15000 {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestCurrentReadsASymlinkedSetting(t *testing.T) {
	dir := t.TempDir()
	actual := filepath.Join(dir, "dotfiles-settings.json")
	if err := os.WriteFile(actual, []byte(`{"skillListingBudgetFraction": 0.03}`), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "settings.json")
	if err := os.Symlink(actual, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	// The Agent reads through the link, so the comparison does too.
	if v, ok := Current(link, "skillListingBudgetFraction"); !ok || v != 0.03 {
		t.Fatalf("Current = %v, %v", v, ok)
	}
}

func TestCheckPlannedReadsTheSettingAsTheDryRunLeavesIt(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte(`{"skillListingBudgetFraction": 0.02}`), 0o644); err != nil {
		t.Fatal(err)
	}
	skills := map[string][]Skill{"claude": listOf(30, 400)}
	targets := map[string]config.TargetConfig{"claude": {}}
	if got := Check(skills, targets, false, nil); len(got) != 0 {
		t.Fatalf("the file's 2%% covers the listing, got %+v", got)
	}
	// A planned removal leaves the default 1%, which the listing is over.
	remove := &Result{Changes: []Change{{File: file, Key: "skillListingBudgetFraction", Action: ActionRemove}}}
	if got := CheckPlanned(skills, targets, false, nil, remove); len(got) != 1 || got[0].LimitSource != LimitDefault || got[0].Limit != 2000 {
		t.Fatalf("planned removal = %+v", got)
	}
	// A planned value is the one compared; a conflict leaves the file's.
	update := &Result{Changes: []Change{{File: file, Key: "skillListingBudgetFraction", Action: ActionUpdate, Value: "0.005"}}}
	if got := CheckPlanned(skills, targets, false, nil, update); len(got) != 1 || got[0].LimitSource != LimitAgent || got[0].Limit != 1000 {
		t.Fatalf("planned update = %+v", got)
	}
	conflict := &Result{Changes: []Change{{File: file, Key: "skillListingBudgetFraction", Action: ActionConflict, Value: "0.005"}}}
	if got := CheckPlanned(skills, targets, false, nil, conflict); len(got) != 0 {
		t.Fatalf("conflict = %+v", got)
	}
	if got := CheckPlanned(skills, targets, false, nil, nil); len(got) != 0 {
		t.Fatalf("no plan = %+v", got)
	}
}

func TestCheckGivesWayToAValueTheBudgetCannotReplace(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	file := filepath.Join(dir, "settings.json")
	set := func(v string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(`{"skillListingBudgetFraction": `+v+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// ~3,000 tokens: within a 2% budget (4,000), over a hand-set 0.5% (1,000).
	skills := map[string][]Skill{"claude": listOf(30, 400)}
	budget := func(v float64) map[string]config.TargetConfig {
		return map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &v}}}
	}
	handSet := func(t *testing.T, got []Warning) {
		t.Helper()
		if len(got) != 1 || got[0].LimitSource != LimitAgent || got[0].Limit != 1000 || got[0].BudgetTarget != "" {
			t.Fatalf("the Agent keeps its own 0.5%%, and the budget is no way to raise it, got %+v", got)
		}
	}

	set("0.005")
	targets := budget(0.02)
	handSet(t, Check(skills, targets, false, nil))
	planned, err := Sync(Wants(targets, nil), StatePath(), true)
	if err != nil {
		t.Fatal(err)
	}
	handSet(t, CheckPlanned(skills, targets, false, nil, planned))
	synced, err := Sync(Wants(targets, nil), StatePath(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(synced.Changes) != 1 || synced.Changes[0].Action != ActionConflict {
		t.Fatalf("a hand-set value is a conflict, got %+v", synced.Changes)
	}
	handSet(t, CheckSynced(skills, targets, nil))
	// A project's own budget only changes its comparison, whatever the file holds.
	if got := Check(skills, targets, true, nil); len(got) != 0 {
		t.Fatalf("a project budget is compared as set, got %+v", got)
	}

	// A key sync keeps for a target with invalid settings is not written
	// either: without it, the Agent applies its default 1%.
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	kept, err := Sync(Wants(targets, map[string]error{"claude": errors.New("invalid")}), StatePath(), true)
	if err != nil {
		t.Fatal(err)
	}
	if got := CheckPlanned(skills, targets, false, nil, kept); len(got) != 1 || got[0].LimitSource != LimitDefault || got[0].Limit != 2000 {
		t.Fatalf("kept key = %+v", got)
	}
	// A value skillshare wrote is replaced by a new budget, which applies.
	if _, err := Sync(Wants(targets, nil), StatePath(), false); err != nil {
		t.Fatal(err)
	}
	if got := CheckSynced(skills, targets, nil); len(got) != 0 {
		t.Fatalf("a written budget applies, got %+v", got)
	}
	if got := Check(skills, budget(0.03), false, nil); len(got) != 0 {
		t.Fatalf("an update applies the new budget, got %+v", got)
	}
	// Once changed by hand, it is the Agent's own value again.
	set("0.005")
	handSet(t, Check(skills, targets, false, nil))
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

func TestCheckWithoutAPlanComparesWhatTheSettingHolds(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"skillListingBudgetFraction": 0.005}`), 0o644); err != nil {
		t.Fatal(err)
	}
	// A damaged journal stops sync before it writes anything.
	journal := filepath.Dir(StatePath())
	if err := os.MkdirAll(journal, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pendingPath(journal), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	budget := 0.02
	targets := map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	if _, err := Sync(Wants(targets, nil), StatePath(), true); err == nil {
		t.Fatal("the plan must fail")
	}
	// ~3,000 tokens: over the 1,000 the Agent keeps, under the 4,000 asked for.
	got := Check(map[string][]Skill{"claude": listOf(30, 400)}, targets, false, nil)
	if len(got) != 1 || got[0].LimitSource != LimitAgent || got[0].Limit != 1000 || got[0].BudgetTarget != "" {
		t.Fatalf("got %+v", got)
	}
}

// A plain target follows CLAUDE_CONFIG_DIR, which a terminal may set and the
// dashboard, started without it, may not. Syncing from both keeps the key in
// each directory instead of removing it from one and writing the other on
// every run; removing the budget removes it from both.
func TestSyncTargetsKeepsTheKeyWhereTheEnvironmentMovedIt(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	def := filepath.Join(home, ".claude", "settings.json")
	moved := filepath.Join(home, "claude-work", "settings.json")
	for _, f := range []string{def, moved} {
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	budget := 0.02
	targets := map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	sync := func(env string) *Result {
		t.Helper()
		t.Setenv("CLAUDE_CONFIG_DIR", env)
		r, err := SyncTargets(targets, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	sync("")
	sync(filepath.Dir(moved))
	for _, c := range sync("").Changes {
		if c.Action != ActionUnchanged {
			t.Fatalf("a sync without the variable changed %+v", c)
		}
	}
	for _, f := range []string{def, moved} {
		if v, ok := Current(f, "skillListingBudgetFraction"); !ok || v != budget {
			t.Fatalf("%s holds %v, %v", f, v, ok)
		}
	}

	// A new budget reaches both directories, so the one the variable picks
	// does not keep the old limit.
	budget = 0.03
	sync("")
	for _, f := range []string{def, moved} {
		if v, ok := Current(f, "skillListingBudgetFraction"); !ok || v != budget {
			t.Fatalf("%s holds %v, %v after the budget changed", f, v, ok)
		}
	}

	targets["claude"] = config.TargetConfig{}
	sync("")
	for _, f := range []string{def, moved} {
		if v, ok := Current(f, "skillListingBudgetFraction"); ok {
			t.Fatalf("%s still holds %v after the budget was removed", f, v)
		}
	}
}

// A directory the variable no longer points at whose key was deleted is let
// go: sync does not write the key back there.
func TestSyncTargetsLetsGoOfAKeyDeletedWhereTheEnvironmentMovedIt(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	moved := filepath.Join(home, "claude-work", "settings.json")
	for _, d := range []string{filepath.Join(home, ".claude"), filepath.Dir(moved)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	budget := 0.02
	targets := map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	sync := func(env string) {
		t.Helper()
		t.Setenv("CLAUDE_CONFIG_DIR", env)
		if _, err := SyncTargets(targets, nil, false); err != nil {
			t.Fatal(err)
		}
	}
	sync(filepath.Dir(moved))
	if err := os.WriteFile(moved, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sync("")
	budget = 0.03
	sync("")
	if v, ok := Current(moved, "skillListingBudgetFraction"); ok {
		t.Fatalf("the deleted key was written back: %v", v)
	}
}

// An account target's file is its config_dir, not the environment: moving
// config_dir removes the key from the old directory.
func TestSyncTargetsRemovesTheKeyFromAnAccountsOldConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	old, next := filepath.Join(home, "work-old"), filepath.Join(home, "work-new")
	for _, d := range []string{old, next} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	budget := 0.02
	account := func(dir string) map[string]config.TargetConfig {
		return map[string]config.TargetConfig{"claude-work": {Agent: "claude", ConfigDir: dir, Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	}
	if _, err := SyncTargets(account(old), nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncTargets(account(next), nil, false); err != nil {
		t.Fatal(err)
	}
	if v, ok := Current(filepath.Join(old, "settings.json"), "skillListingBudgetFraction"); ok {
		t.Fatalf("old config_dir still holds %v", v)
	}
	if _, ok := Current(filepath.Join(next, "settings.json"), "skillListingBudgetFraction"); !ok {
		t.Fatal("new config_dir has no key")
	}
}

// The CLI and the dashboard log a listing step only when it wrote or failed.
func TestLogEntryRecordsOnlyAWriteOrAFailure(t *testing.T) {
	applied := &Result{Applied: true}
	if e := LogEntry(applied, nil, true, 0); e != nil {
		t.Fatalf("dry run logged %+v", e)
	}
	if e := LogEntry(&Result{}, nil, false, 0); e != nil {
		t.Fatalf("a sync that wrote nothing logged %+v", e)
	}
	if e := LogEntry(applied, nil, false, 0); e == nil || e.Command != "sync listing" || e.Status != "ok" {
		t.Fatalf("write = %+v", e)
	}
	if e := LogEntry(nil, errors.New("cannot read settings.json"), false, 0); e == nil || e.Status != "error" || e.Message != "cannot read settings.json" {
		t.Fatalf("failure = %+v", e)
	}
}

// A budget sync refuses leaves the key alone in every directory, the one the
// variable picked before included.
func TestSyncTargetsLeavesTheMovedKeyAloneWhenTheBudgetIsRefused(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	moved := filepath.Join(home, "claude-work", "settings.json")
	for _, d := range []string{filepath.Join(home, ".claude"), filepath.Dir(moved)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	budget := 0.02
	targets := map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	sync := func(env string, invalid map[string]error) {
		t.Helper()
		t.Setenv("CLAUDE_CONFIG_DIR", env)
		if _, err := SyncTargets(targets, invalid, false); err != nil {
			t.Fatal(err)
		}
	}
	sync(filepath.Dir(moved), nil)
	sync("", nil)
	budget = 2
	sync("", map[string]error{"claude": errors.New("must be at most 1")})
	if v, ok := Current(moved, "skillListingBudgetFraction"); !ok || v != 0.02 {
		t.Fatalf("the refused budget reached %s: %v, %v", moved, v, ok)
	}
}

// An account target's config_dir is its own, even where the plain target's
// key was written before the account was added.
func TestSyncTargetsLetsAnAccountDirectoryGoFromThePlainTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	work := filepath.Join(home, "claude-work")
	moved := filepath.Join(work, "settings.json")
	for _, d := range []string{filepath.Join(home, ".claude"), work} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	budget := 0.02
	targets := map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{ListingBudget: &budget}}}
	sync := func(env string) {
		t.Helper()
		t.Setenv("CLAUDE_CONFIG_DIR", env)
		if _, err := SyncTargets(targets, nil, false); err != nil {
			t.Fatal(err)
		}
	}
	sync(work)
	targets["claude-work"] = config.TargetConfig{Agent: "claude", ConfigDir: work}
	budget = 0.03
	sync("")
	if v, ok := Current(moved, "skillListingBudgetFraction"); ok {
		t.Fatalf("the plain target's budget still reaches the account's settings: %v", v)
	}
}
