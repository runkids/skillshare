package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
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

func TestAnalyzeBySkill(t *testing.T) {
	opts, _, err := parseAnalyzeArgs([]string{"--by-skill=unused", "--json"})
	if err != nil || !opts.noTUI || opts.bySkill != "unused" {
		t.Fatalf("options: %+v, %v", opts, err)
	}
	if _, _, err := parseAnalyzeArgs([]string{"--by-skill=bad"}); err == nil {
		t.Fatal("accepted unknown sort")
	}
	entries := []analyzeTargetEntry{
		{Name: "claude", Skills: []analyzeSkillEntry{{Name: "review", path: "/src/review", relPath: "review", DescriptionTokens: 45, Usage: &usage.SkillUsage{}}}},
		{Name: "cursor", Skills: []analyzeSkillEntry{{Name: "review", path: "/src/review", relPath: "review", DescriptionTokens: 45}, {Name: "review", path: "/local/review", relPath: "synced/private/review", displayName: "review (claude.ai)", Local: true, DescriptionTokens: 90}}},
	}
	rows := groupBySkill(entries, make([]*usage.Target, len(entries)), nil, "/src", opts)
	if len(rows) != 2 || rows[0].UnusedTokens != 45 || len(rows[0].Targets) != 2 || rows[0].Loads == nil || *rows[0].Loads != 0 || rows[1].Source != "cursor:review (claude.ai)" || rows[1].Loads != nil || rows[1].UnusedTokens != 0 {
		t.Fatalf("rows: %+v", rows)
	}
	entries[0].Skills[0].description = strings.Repeat("a", 2048)
	entries[0].Skills[0].DescriptionTokens = 513
	row := groupBySkill(entries[:1], nil, map[string]config.TargetConfig{"claude": {}}, "/src", opts)[0]
	if row.UnusedTokens != 385 || row.Targets[0].ListingTokens != 385 {
		t.Errorf("Claude listing = %d, unused = %d, want 385", row.Targets[0].ListingTokens, row.UnusedTokens)
	}
}

func TestAnalyzeBySkillSeparateLinksToSource(t *testing.T) {
	source := t.TempDir()
	targets := map[string]config.TargetConfig{}
	var entries []analyzeTargetEntry
	for _, name := range []string{"claude", "codex"} {
		root := filepath.Join(t.TempDir(), "skills")
		if err := os.Symlink(source, root); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		targets[name] = config.TargetConfig{Path: root, Mode: "symlink"}
		entries = append(entries, analyzeTargetEntry{Name: name, Skills: []analyzeSkillEntry{{
			Name: "idle", path: filepath.Join(source, "idle"), DescriptionTokens: 25, Usage: &usage.SkillUsage{},
		}}})
	}
	rows := groupBySkill(entries, nil, targets, source, &analyzeOptions{})
	if len(rows) != 1 {
		t.Fatalf("got %d source rows, want 1", len(rows))
	}
	if rows[0].UnusedTokens != 50 {
		t.Fatalf("unused tokens = %d, want 50 for two independent listings", rows[0].UnusedTokens)
	}
}
