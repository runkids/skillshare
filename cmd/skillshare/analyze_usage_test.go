package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"skillshare/internal/usage"
)

func TestUsageFact(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time {
		at := now.Add(-d)
		return &at
	}
	claude := &usage.TargetUsage{Days: 30, Who: true}
	codex := &usage.TargetUsage{Days: 30}
	cases := []struct {
		name   string
		skill  *usage.SkillUsage
		target *usage.TargetUsage
		want   string
	}{
		{"unused", &usage.SkillUsage{}, claude, "not in the last 30 days"},
		{"used today", &usage.SkillUsage{Count: 1, ByAgent: 1, LastUsed: ago(2 * time.Hour)}, claude,
			"1 time in 30 days · 1 by the agent, 0 typed · last today"},
		{"used days ago", &usage.SkillUsage{Count: 14, ByAgent: 12, ByUser: 2, LastUsed: ago(49 * time.Hour)}, claude,
			"14 times in 30 days · 12 by the agent, 2 typed · last 2 days ago"},
		{"agent that cannot tell who", &usage.SkillUsage{Count: 3, LastUsed: ago(25 * time.Hour)}, codex,
			"3 times in 30 days · last 1 day ago"},
		{"counted for another target too", &usage.SkillUsage{Count: 2, LastUsed: ago(2 * time.Hour), Shared: []string{"universal"}}, codex,
			"2 times in 30 days · last today · also counted for universal"},
	}
	for _, tc := range cases {
		if got := usageFact(tc.skill, tc.target, now); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Two targets with the same totals are still two when a skill was used more often
// in one: a merged section would show one target's counts under both names.
func TestGroupAnalyzeTargets_KeepsTargetsWithDifferentCountsApart(t *testing.T) {
	entry := func(name string, count int) analyzeTargetEntry {
		return analyzeTargetEntry{
			Name:       name,
			SkillCount: 1,
			Usage:      &usage.TargetUsage{Days: 30},
			Skills:     []analyzeSkillEntry{{Name: "review", Usage: &usage.SkillUsage{Count: count}}},
		}
	}

	groups := groupAnalyzeTargets([]analyzeTargetEntry{entry("codex", 5), entry("pi", 1), entry("pi-2", 1)})

	if len(groups) != 2 || len(groups[1].names) != 2 {
		t.Fatalf("groups = %+v, want codex alone and the two pi targets together", groups)
	}
}

func TestGroupAnalyzeTargets_SkillsAndTokens(t *testing.T) {
	skill := func(name string, desc, body int) analyzeSkillEntry {
		return analyzeSkillEntry{Name: name, DescriptionTokens: desc, BodyTokens: body}
	}
	east, west := skill("east", 13, 1), skill("west", 4, 2)
	for _, tc := range []struct {
		name          string
		first, second analyzeSkillEntry
		wantGroups    int
	}{
		{"another order", west, east, 1},
		{"different skills", skill("north", 13, 1), west, 2},
		{"description tokens", skill("east", 4, 1), west, 2},
		{"body tokens", skill("east", 13, 2), west, 2},
		{"swapped sizes", skill("east", 4, 2), skill("west", 13, 1), 2},
	} {
		groups := groupAnalyzeTargets([]analyzeTargetEntry{
			{Name: "claude", Skills: []analyzeSkillEntry{east, west}},
			{Name: "codex", Skills: []analyzeSkillEntry{tc.first, tc.second}},
		})
		if len(groups) != tc.wantGroups {
			t.Errorf("%s: got %d groups, want %d", tc.name, len(groups), tc.wantGroups)
		}
	}
}

func TestGroupAnalyzeTargets_DifferentPaths(t *testing.T) {
	entry := func(target string) analyzeTargetEntry {
		return analyzeTargetEntry{Name: target, Skills: []analyzeSkillEntry{
			{Name: "mine", path: target + "/mine/SKILL.md", DescriptionTokens: 2, BodyTokens: 1},
		}}
	}
	groups := groupAnalyzeTargets([]analyzeTargetEntry{entry("claude"), entry("codex")})
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
}

func TestGroupAnalyzeTargets_LinkedFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "claude", "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "claude"), filepath.Join(root, "codex")); err != nil {
		t.Fatal(err)
	}
	entry := func(target string) analyzeTargetEntry {
		return analyzeTargetEntry{Name: target, Skills: []analyzeSkillEntry{
			{Name: "mine", path: filepath.Join(root, target, "mine")},
		}}
	}
	groups := groupAnalyzeTargets([]analyzeTargetEntry{entry("claude"), entry("codex")})
	if len(groups) != 1 {
		t.Fatalf("got %d groups, want 1", len(groups))
	}
}
