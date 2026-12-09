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

	got := PathOverlaps(targets, "", "merge", []DiscoveredSkill{{FlatName: "alpha"}})
	want := []PathOverlap{{Scanner: "omp", Targets: []string{"universal"}, Path: agents, Skills: []string{"orca"}, TurnOffSkills: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PathOverlaps = %+v, want %+v", got, want)
	}

	// With alpha kept out of universal, omp would lose it with its skill sync off.
	targets["universal"].Skills.Exclude = []string{"alpha"}
	if got := PathOverlaps(targets, "", "merge", []DiscoveredSkill{{FlatName: "alpha"}}); len(got) != 1 || got[0].TurnOffSkills {
		t.Errorf("PathOverlaps = %+v, want one overlap without TurnOffSkills", got)
	}
}

func TestPathOverlaps_NamesTargetsSyncingOneFolder(t *testing.T) {
	shared := filepath.Join(t.TempDir(), "skills")
	targets := map[string]config.TargetConfig{
		"universal": {Skills: &config.ResourceTargetConfig{Path: shared}},
		"codex":     {Skills: &config.ResourceTargetConfig{Path: shared}},
	}

	got := PathOverlaps(targets, "", "merge", []DiscoveredSkill{{FlatName: "alpha"}})
	want := []PathOverlap{{Targets: []string{"codex", "universal"}, Path: shared}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PathOverlaps = %+v, want %+v", got, want)
	}
}
