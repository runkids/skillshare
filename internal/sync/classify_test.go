package sync

import (
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestClassifySkillForTarget(t *testing.T) {
	tests := []struct {
		name       string
		flatName   string
		targets    []string
		targetName string
		include    []string
		exclude    []string
		wantStatus string
		wantReason string
	}{
		{name: "synced_no_filters", flatName: "my-skill", targets: nil, targetName: "claude", wantStatus: "synced"},
		{name: "excluded_by_pattern", flatName: "legacy-tool", targets: nil, targetName: "claude", exclude: []string{"legacy*"}, wantStatus: "excluded", wantReason: "legacy*"},
		{name: "not_included", flatName: "backend-api", targets: nil, targetName: "claude", include: []string{"frontend*"}, wantStatus: "not_included"},
		{name: "included_by_pattern", flatName: "frontend-design", targets: nil, targetName: "claude", include: []string{"frontend*"}, wantStatus: "synced"},
		{name: "skill_target_mismatch", flatName: "my-skill", targets: []string{"cursor"}, targetName: "claude", wantStatus: "skill_target_mismatch", wantReason: "cursor"},
		{name: "skill_target_match", flatName: "my-skill", targets: []string{"claude", "cursor"}, targetName: "claude", wantStatus: "synced"},
		{name: "exclude_wins_over_include", flatName: "frontend-legacy", targets: nil, targetName: "claude", include: []string{"frontend*"}, exclude: []string{"*legacy*"}, wantStatus: "excluded", wantReason: "*legacy*"},
		{name: "include_miss_beats_exclude_match", flatName: "legacy-tool", targets: nil, targetName: "claude", include: []string{"frontend*"}, exclude: []string{"legacy*"}, wantStatus: "not_included"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, reason := ClassifySkillForTarget(tt.flatName, tt.targets, tt.targetName, tt.include, tt.exclude, false, false)
			if status != tt.wantStatus {
				t.Errorf("status = %q, want %q", status, tt.wantStatus)
			}
			if tt.wantReason != "" && reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}

func TestClassifyForTarget_AccountAgentIdentity(t *testing.T) {
	sc := config.ResourceTargetConfig{
		Agent:   "claude",
		Exclude: []string{"blocked-*"},
	}
	skills := []DiscoveredSkill{
		{FlatName: "claude-skill", RelPath: "claude-skill", Targets: []string{"claude"}},
		{FlatName: "blocked-claude", RelPath: "blocked-claude", Targets: []string{"claude"}},
		{FlatName: "cursor-skill", RelPath: "cursor-skill", Targets: []string{"cursor"}},
	}

	rows, err := ClassifySkillsForTarget(skills, "claude-work", sc)
	if err != nil {
		t.Fatal(err)
	}
	if got := rows["claude-skill"].Status; got != "synced" {
		t.Errorf("claude-skill status = %q, want synced", got)
	}
	if got := rows["blocked-claude"].Status; got != "excluded" {
		t.Errorf("blocked-claude status = %q, want excluded", got)
	}
	if got := rows["cursor-skill"].Status; got != "skill_target_mismatch" {
		t.Errorf("cursor-skill status = %q, want skill_target_mismatch", got)
	}

	status, _ := ClassifyAgentForTarget("helper", []string{"claude"}, "claude-work", sc)
	if status != "synced" {
		t.Errorf("ClassifyAgentForTarget(claude -> claude-work) = %q, want synced", status)
	}
	status, _ = ClassifyAgentForTarget("helper", []string{"cursor"}, "claude-work", sc)
	if status != "skill_target_mismatch" {
		t.Errorf("ClassifyAgentForTarget(cursor -> claude-work) = %q, want skill_target_mismatch", status)
	}
}

// Preview rows follow the target's target_naming policy: a skill standard or
// prefixed naming skips is reported as skipped with its reason (issue #1918),
// while flat naming, the default, keeps it synced.
func TestClassifySkillsForTarget_StandardNamingSkipsInvalidNames(t *testing.T) {
	dir := t.TempDir()
	skills := []DiscoveredSkill{
		createTempSkill(t, dir, "frontend/dev", "wrong-name"),
		createTempSkill(t, dir, "alpha", "alpha"),
	}

	rows, err := ClassifySkillsForTarget(skills, "claude", config.ResourceTargetConfig{TargetNaming: "standard"})
	if err != nil {
		t.Fatal(err)
	}
	if row := rows["frontend/dev"]; row.Status != "skipped" || row.ReasonCode != "sync_matrix.naming" || !strings.Contains(row.Reason, "wrong-name") {
		t.Errorf("frontend/dev = %+v, want skipped with naming reason", row)
	}
	if row := rows["alpha"]; row.Status != "synced" || row.ReasonCode != "" {
		t.Errorf("alpha = %+v, want synced", row)
	}

	flat, err := ClassifySkillsForTarget(skills, "claude", config.ResourceTargetConfig{})
	if err != nil {
		t.Fatal(err)
	}
	if row := flat["frontend/dev"]; row.Status != "synced" {
		t.Errorf("flat naming: frontend/dev = %+v, want synced", row)
	}

	// A skill whose include/exclude filter already skips it keeps the filter's
	// status: naming never overrides a more specific reason.
	filtered, err := ClassifySkillsForTarget(skills, "claude", config.ResourceTargetConfig{TargetNaming: "standard", Exclude: []string{"alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	if row := filtered["alpha"]; row.Status != "excluded" || row.ReasonCode != "" {
		t.Errorf("excluded alpha = %+v, want excluded", row)
	}
}

// Prefixed naming renames a tracked repo's skills; one whose prefixed name is
// invalid is skipped, as sync skips it.
func TestClassifySkillsForTarget_PrefixedNamingSkipsInvalidPrefixedName(t *testing.T) {
	dir := t.TempDir()
	skill := createTempSkill(t, dir, "_repo/skills/long", "long")
	skill.IsInRepo, skill.RepoRelPath = true, "_repo"
	skills := []DiscoveredSkill{skill}

	rows, err := ClassifySkillsForTarget(skills, "claude", config.ResourceTargetConfig{TargetNaming: "prefixed"})
	if err != nil {
		t.Fatal(err)
	}
	// "repo-long" is valid, so the skill syncs.
	if row := rows["_repo/skills/long"]; row.Status != "synced" {
		t.Errorf("valid prefixed name = %+v, want synced", row)
	}

	// Standard naming skips the nested skill because SKILL.md name "long" does
	// not match folder "long"... it does match, so this stays synced too.
	rows, err = ClassifySkillsForTarget(skills, "claude", config.ResourceTargetConfig{TargetNaming: "standard"})
	if err != nil {
		t.Fatal(err)
	}
	if row := rows["_repo/skills/long"]; row.Status != "synced" {
		t.Errorf("standard naming matching folder = %+v, want synced", row)
	}

	// A skill whose flat name is another skill's name too is skipped, as sync
	// skips it (see TestResolveTargetSkillsForTarget_SkipsFlatNamesThatStillClash).
	clash := []DiscoveredSkill{
		createTempSkill(t, dir, "p/bar", "foo"),
		createTempSkill(t, dir, "p/x/foo", "foo"),
		createTempSkill(t, dir, "p/y/bar", "bar"),
	}
	clash[0].FlatName = "bar" // its name collides with p/y/bar under prefixed naming
	rows, err = ClassifySkillsForTarget(clash, "claude", config.ResourceTargetConfig{TargetNaming: "prefixed"})
	if err != nil {
		t.Fatal(err)
	}
	if row := rows["p/bar"]; row.Status != "skipped" || row.ReasonCode != "sync_matrix.naming" || !strings.Contains(row.Reason, "both taken") {
		t.Errorf("clashing flat name = %+v, want skipped with shared-name naming reason", row)
	}
	for _, rel := range []string{"p/x/foo", "p/y/bar"} {
		if row := rows[rel]; row.Status != "synced" {
			t.Errorf("%s = %+v, want synced", rel, row)
		}
	}
}
