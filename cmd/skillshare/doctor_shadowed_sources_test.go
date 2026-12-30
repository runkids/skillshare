package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestCheckShadowedSourceSettings(t *testing.T) {
	base := t.TempDir()
	skillsNew := filepath.Join(base, "skills")
	skillsOld := filepath.Join(base, "old-skills")
	agentsNew := filepath.Join(base, "agents")
	agentsOld := filepath.Join(base, "my-agents")
	extrasNew := filepath.Join(base, "extras")
	extrasOld := filepath.Join(base, "my-extras")

	t.Run("warns when legacy source fields are shadowed by sources block", func(t *testing.T) {
		cfg := &config.Config{
			Source:       skillsOld,
			AgentsSource: agentsOld,
			ExtrasSource: extrasOld,
			Sources: config.GlobalSources{
				Skills: skillsNew,
				Agents: agentsNew,
				Extras: extrasNew,
			},
		}
		res := &doctorResult{}
		captureStdout(t, func() { checkShadowedSourceSettings(cfg, res) })
		if res.warnings != 3 || len(res.checks) != 3 {
			t.Fatalf("expected 3 warnings, got warnings=%d checks=%+v", res.warnings, res.checks)
		}
		for i, want := range []struct{ legacy, modern string }{
			{"source", "sources.skills"},
			{"agents_source", "sources.agents"},
			{"extras_source", "sources.extras"},
		} {
			c := res.checks[i]
			if c.Name != "shadowed_source_settings" || c.Status != checkWarning {
				t.Fatalf("check[%d] = %+v, want shadowed_source_settings warning", i, c)
			}
			if !strings.Contains(c.Message, want.legacy) || !strings.Contains(c.Message, want.modern) || !strings.Contains(c.Message, "takes precedence") {
				t.Errorf("check[%d].Message = %q, want %s shadowed by %s", i, c.Message, want.legacy, want.modern)
			}
		}
	})

	t.Run("warns when legacy field duplicates the same path", func(t *testing.T) {
		cfg := &config.Config{
			AgentsSource: agentsNew,
			Sources: config.GlobalSources{
				Agents: agentsNew,
			},
		}
		res := &doctorResult{}
		captureStdout(t, func() { checkShadowedSourceSettings(cfg, res) })
		if res.warnings != 1 || len(res.checks) != 1 {
			t.Fatalf("expected 1 warning, got warnings=%d checks=%+v", res.warnings, res.checks)
		}
		if !strings.Contains(res.checks[0].Message, "redundant") {
			t.Errorf("message = %q, want redundant hint", res.checks[0].Message)
		}
	})

	t.Run("no warning for sources-only or legacy-only configs", func(t *testing.T) {
		for _, cfg := range []*config.Config{
			{Sources: config.GlobalSources{Skills: skillsNew, Agents: agentsNew}},
			{Source: skillsOld, AgentsSource: agentsOld, ExtrasSource: extrasOld},
		} {
			res := &doctorResult{}
			captureStdout(t, func() { checkShadowedSourceSettings(cfg, res) })
			if res.warnings != 0 || len(res.checks) != 0 {
				t.Fatalf("expected 0 warnings, got warnings=%d checks=%+v", res.warnings, res.checks)
			}
		}
	})

	t.Run("warns after loading real config.yaml with init sources block plus legacy agents_source", func(t *testing.T) {
		cfgPath := filepath.Join(base, "config.yaml")
		yamlText := "sources:\n  skills: " + skillsNew + "\n  agents: " + agentsNew + "\nagents_source: " + agentsOld + "\nmode: merge\ntargets: {}\n"
		if err := os.WriteFile(cfgPath, []byte(yamlText), 0644); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.LoadReadOnlyPath(cfgPath)
		if err != nil {
			t.Fatalf("LoadReadOnlyPath: %v", err)
		}
		res := &doctorResult{}
		captureStdout(t, func() { checkShadowedSourceSettings(cfg, res) })
		if res.warnings != 1 || len(res.checks) != 1 || !strings.Contains(res.checks[0].Message, "agents_source") || !strings.Contains(res.checks[0].Message, "sources.agents") {
			t.Fatalf("expected 1 agents_source warning, got warnings=%d checks=%+v", res.warnings, res.checks)
		}
	})
}
