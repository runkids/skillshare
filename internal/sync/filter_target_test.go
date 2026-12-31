package sync

import (
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

func TestSelectTargetSkills_AppliesDisabledFiltersAndTargets(t *testing.T) {
	skills := []DiscoveredSkill{
		{FlatName: "keep"},
		{FlatName: "off", Disabled: true},
		{FlatName: "dropped"},
		{FlatName: "cursor-only", Targets: []string{"cursor"}},
	}
	got, err := SelectTargetSkills(skills, "claude", config.ResourceTargetConfig{Exclude: []string{"dropped"}})
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, got, []string{"keep"})
}

func TestFilterAgentsByTarget_NilPassesThrough(t *testing.T) {
	agents := []resource.DiscoveredResource{{FlatName: "no-targets.md", Targets: nil}}
	if got := FilterAgentsByTarget(agents, "claude"); len(got) != 1 {
		t.Errorf("nil Targets should pass through, got %d", len(got))
	}
}

func TestFilterAgentsByTarget_RestrictsToDeclaredTarget(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "all.md", Targets: nil},
		{FlatName: "claude-only.md", Targets: []string{"claude"}},
		{FlatName: "opencode-only.md", Targets: []string{"opencode"}},
	}
	got := FilterAgentsByTarget(agents, "claude-code") // alias of claude
	if len(got) != 2 || got[0].FlatName != "all.md" || got[1].FlatName != "claude-only.md" {
		t.Errorf("expected [all.md claude-only.md], got %v", got)
	}
}

func TestSelectTargetSkills_MatchesAccountAgent(t *testing.T) {
	skills := []DiscoveredSkill{
		{FlatName: "all", RelPath: "all"},
		{FlatName: "claude-only", RelPath: "claude-only", Targets: []string{"claude"}},
		{FlatName: "claude-alias", RelPath: "claude-alias", Targets: []string{"claude-code"}},
		{FlatName: "work-only", RelPath: "work-only", Targets: []string{"claude-work"}},
		{FlatName: "cursor-only", RelPath: "cursor-only", Targets: []string{"cursor"}},
	}

	// Second Claude account (added with --agent claude) gets claude, claude-code, and claude-work skills.
	gotWork, err := SelectTargetSkills(skills, "claude-work", config.ResourceTargetConfig{Agent: "claude"})
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, gotWork, []string{"all", "claude-only", "claude-alias", "work-only"})

	// Primary Claude account gets claude and claude-code skills, NOT claude-work-only skills.
	gotPrimary, err := SelectTargetSkills(skills, "claude", config.ResourceTargetConfig{})
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, gotPrimary, []string{"all", "claude-only", "claude-alias"})

	// A custom target without Agent does not match targets: [claude].
	gotCustom, err := SelectTargetSkills(skills, "claude-work", config.ResourceTargetConfig{})
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, gotCustom, []string{"all", "work-only"})
}

func TestSelectTargetAgents_MatchesAccountAgent(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "all.md", Targets: nil},
		{FlatName: "claude-only.md", Targets: []string{"claude"}},
		{FlatName: "claude-alias.md", Targets: []string{"claude-code"}},
		{FlatName: "work-only.md", Targets: []string{"claude-work"}},
		{FlatName: "cursor-only.md", Targets: []string{"cursor"}},
	}

	gotWork, warnings := SelectTargetAgents(agents, "claude-work", config.ResourceTargetConfig{Agent: "claude"})
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	var names []string
	for _, a := range gotWork {
		names = append(names, a.FlatName)
	}
	want := []string{"all.md", "claude-only.md", "claude-alias.md", "work-only.md"}
	if len(names) != len(want) {
		t.Fatalf("got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("got[%d] = %q, want %q", i, names[i], want[i])
		}
	}

	// Primary claude account should not receive work-only.md.
	gotPrimary, _ := SelectTargetAgents(agents, "claude", config.ResourceTargetConfig{})
	if len(gotPrimary) != 3 {
		t.Fatalf("primary got %d agents, want 3", len(gotPrimary))
	}
}

