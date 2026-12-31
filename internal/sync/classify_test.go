package sync

import (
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

