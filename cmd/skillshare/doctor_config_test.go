package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// Sync refuses a global config that names an unknown mode, yet doctor used to
// print a passing Config row and exit 0 (#1850).
func TestConfigSyncProblems_GlobalSyncRefusals(t *testing.T) {
	source := t.TempDir()
	writeSkill(t, source, "demo")
	target := t.TempDir()
	file := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	negativeBudget := -5.0

	for _, tc := range []struct {
		name string
		cfg  *config.Config
		want []string
	}{
		{
			name: "invalid global mode",
			cfg:  &config.Config{Source: source, Mode: "mrge", Targets: map[string]config.TargetConfig{"claude": {Path: target}}},
			want: []string{`invalid global sync mode "mrge"`},
		},
		{
			name: "invalid global target naming",
			cfg:  &config.Config{Source: source, TargetNaming: "standrd", Targets: map[string]config.TargetConfig{"claude": {Path: target}}},
			want: []string{`invalid global target naming "standrd"`},
		},
		{
			name: "invalid target mode",
			cfg: &config.Config{Source: source, Targets: map[string]config.TargetConfig{
				"claude": {Path: target, Skills: &config.ResourceTargetConfig{Mode: "copi"}},
			}},
			want: []string{`claude: invalid sync mode "copi"`},
		},
		{
			name: "custom target without path",
			cfg: &config.Config{Source: source, Targets: map[string]config.TargetConfig{
				"claude": {Path: target},
				"mine":   {Skills: &config.ResourceTargetConfig{Mode: "merge"}},
			}},
			want: []string{"mine: missing path"},
		},
		{
			name: "target path is not a directory",
			cfg:  &config.Config{Source: source, Targets: map[string]config.TargetConfig{"claude": {Path: file}}},
			want: []string{"claude: path is not a directory"},
		},
		{
			name: "relative instructions path",
			cfg: &config.Config{Source: source, Targets: map[string]config.TargetConfig{
				"claude": {Path: target, Instructions: &config.TargetInstructionsConfig{Path: "rel/AGENTS.md"}},
			}},
			want: []string{"claude: instructions.path", "must be absolute or start with ~/"},
		},
		{
			name: "agents enabled",
			cfg: &config.Config{Source: source, Targets: map[string]config.TargetConfig{
				"claude": {Path: target, Agents: &config.ResourceTargetConfig{Path: target, Enabled: new(bool)}},
			}},
			want: []string{"claude: agents.enabled is not supported"},
		},
		{
			name: "invalid listing budget",
			cfg: &config.Config{Source: source, Targets: map[string]config.TargetConfig{
				"claude": {Path: target, Skills: &config.ResourceTargetConfig{ListingBudget: &negativeBudget}},
			}},
			want: []string{"skills.listing_budget must be greater than 0"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := configSyncProblems(tc.cfg)
			joined := strings.Join(got, "\n")
			for _, want := range tc.want {
				if !strings.Contains(joined, want) {
					t.Errorf("problems = %q, want %q", got, want)
				}
			}
		})
	}
}

func TestConfigSyncProblems_ValidConfigHasNoProblems(t *testing.T) {
	source := t.TempDir()
	writeSkill(t, source, "demo")
	cfg := &config.Config{
		Source:       source,
		Mode:         "merge",
		TargetNaming: "standard",
		Targets:      map[string]config.TargetConfig{"claude": {Path: t.TempDir()}},
	}
	if got := configSyncProblems(cfg); len(got) != 0 {
		t.Fatalf("problems = %q, want none", got)
	}
}

// A target whose folder is the source folder makes sync refuse it; doctor used
// to show the target as fine (#1850).
func TestCheckTargetIssues_TargetIsSourceFolder(t *testing.T) {
	source := t.TempDir()
	writeSkill(t, source, "demo")
	issues := checkTargetIssues(config.TargetConfig{Path: source}, source, "merge")
	if len(issues) != 1 || !strings.Contains(issues[0], "is the same folder as the source") {
		t.Fatalf("issues = %q, want the same-folder error", issues)
	}
}

func TestProjectConfigSyncProblems_OverlapAndInvalidSettings(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".claude", "skills", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude", "skills", "demo", "SKILL.md"), []byte("---\nname: demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("target is source", func(t *testing.T) {
		cfg := &config.ProjectConfig{
			Sources: config.ProjectSources{Skills: ".claude/skills"},
			Targets: []config.ProjectTargetEntry{{Name: "claude", Skills: &config.ResourceTargetConfig{}}},
		}
		got := projectConfigSyncProblems(cfg, root)
		if len(got) != 1 || !strings.Contains(got[0], "overlaps skills source") {
			t.Fatalf("problems = %q, want the overlap error", got)
		}
	})

	t.Run("invalid mode and naming", func(t *testing.T) {
		cfg := &config.ProjectConfig{
			TargetNaming: "standrd",
			Targets: []config.ProjectTargetEntry{{
				Name:   "claude",
				Skills: &config.ResourceTargetConfig{Mode: "copi"},
			}},
		}
		got := projectConfigSyncProblems(cfg, root)
		joined := strings.Join(got, "\n")
		if !strings.Contains(joined, "invalid project target naming") || !strings.Contains(joined, `invalid sync mode "copi"`) {
			t.Fatalf("problems = %q, want both naming and mode problems", got)
		}
	})
}

func TestReportConfigProblems_MarksConfigCheckAsError(t *testing.T) {
	result := &doctorResult{}
	captureStdout(t, func() {
		reportConfigProblems([]string{"invalid global sync mode \"mrge\"", "claude: missing path"}, result)
	})
	if result.errors != 1 {
		t.Fatalf("errors = %d, want 1", result.errors)
	}
	if len(result.checks) != 1 || result.checks[0].Name != "config_sync" || result.checks[0].Status != checkError {
		t.Fatalf("checks = %+v, want one config_sync error", result.checks)
	}
	if len(result.checks[0].Details) != 2 {
		t.Fatalf("details = %q, want both problems", result.checks[0].Details)
	}

	clean := &doctorResult{}
	captureStdout(t, func() { reportConfigProblems(nil, clean) })
	if clean.errors != 0 || len(clean.checks) != 0 {
		t.Fatalf("clean result = %+v, want no errors or checks", clean)
	}
}

func TestConfigRow_ShowsProblemsAsFailure(t *testing.T) {
	out := captureStdout(t, func() { configRow("config.yaml", nil) })
	if !strings.Contains(out, "Config") || strings.Contains(out, "sync refuses") {
		t.Fatalf("clean config row = %q", out)
	}

	out = captureStdout(t, func() { configRow("config.yaml", []string{"invalid global sync mode \"mrge\""}) })
	if !strings.Contains(out, "sync refuses this config") || !strings.Contains(out, `invalid global sync mode "mrge"`) {
		t.Fatalf("config row with problems = %q, want the refusal and the problem", out)
	}
}
