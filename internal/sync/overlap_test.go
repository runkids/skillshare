package sync

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"skillshare/internal/config"
)

func TestPathOverlaps_NamesWhatAScannerLoadsFromAnotherFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	agents := filepath.Join(home, ".agents", "skills")
	// A skill another tool keeps in universal's folder reaches omp, which also scans it.
	if err := os.MkdirAll(filepath.Join(agents, "orca"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "orca", "SKILL.md"), []byte("---\nname: orca\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	targets := map[string]config.TargetConfig{
		"universal": {Skills: &config.ResourceTargetConfig{Path: agents}},
		"omp":       {Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, ".omp", "agent", "skills")}},
	}

	got := PathOverlaps(targets, "", "merge", "", []DiscoveredSkill{{FlatName: "alpha"}})
	want := []PathOverlap{{Scanner: "omp", Targets: []string{"universal"}, Path: agents, Skills: []string{"orca"}, TurnOffSkills: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PathOverlaps = %+v, want %+v", got, want)
	}

	// omp's symlink is the whole source, .skillignore'd skills included, which
	// universal's merged folder lacks.
	targets["omp"].Skills.Mode = "symlink"
	if got := PathOverlaps(targets, "", "merge", "", []DiscoveredSkill{{FlatName: "alpha"}}); len(got) != 1 || got[0].TurnOffSkills {
		t.Errorf("symlink omp: PathOverlaps = %+v, want one overlap without TurnOffSkills", got)
	}
	targets["omp"].Skills.Mode = ""

	// With alpha kept out of universal, omp would lose it with its skill sync off.
	targets["universal"].Skills.Exclude = []string{"alpha"}
	if got := PathOverlaps(targets, "", "merge", "", []DiscoveredSkill{{FlatName: "alpha"}}); len(got) != 1 || got[0].TurnOffSkills {
		t.Errorf("PathOverlaps = %+v, want one overlap without TurnOffSkills", got)
	}
}

func TestPathOverlaps_NamesTargetsSyncingOneFolder(t *testing.T) {
	shared := filepath.Join(t.TempDir(), "skills")
	targets := map[string]config.TargetConfig{
		"work":     {Skills: &config.ResourceTargetConfig{Path: shared}},
		"personal": {Skills: &config.ResourceTargetConfig{Path: shared}},
	}

	skills := []DiscoveredSkill{{FlatName: "alpha"}, {FlatName: "beta"}}
	got := PathOverlaps(targets, "", "merge", "", skills)
	want := []PathOverlap{{Targets: []string{"personal", "work"}, Path: shared, Keep: "personal"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PathOverlaps = %+v, want %+v", got, want)
	}

	// Only work syncs beta, so only it can stay.
	skills[1].Targets = []string{"work"}
	if got := PathOverlaps(targets, "", "merge", "", skills); len(got) != 1 || got[0].Keep != "work" {
		t.Errorf("PathOverlaps = %+v, want work kept", got)
	}

	// Each syncs a skill the other leaves out: neither can go.
	skills[0].Targets = []string{"personal"}
	if got := PathOverlaps(targets, "", "merge", "", skills); len(got) != 1 || got[0].Keep != "" {
		t.Errorf("PathOverlaps = %+v, want none kept", got)
	}
}
