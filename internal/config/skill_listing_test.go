package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func budget(v float64) *ResourceTargetConfig { return &ResourceTargetConfig{ListingBudget: &v} }

func TestTargetSkillListingDefaults(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	cases := []struct {
		name        string
		limit       float64
		unit        string
		withSetting bool
	}{
		{"claude", 0.01, ListingUnitFraction, true},
		// Codex documents 2% of the window but its key counts tokens.
		{"codex", 5440, ListingUnitTokens, true},
		{"copilot", 15000, ListingUnitChars, false},
		{"qwen", 8000, ListingUnitChars, false},
		{"antigravity", 20000, ListingUnitTokens, false},
		// universal writes the folder Codex reads as its own.
		{"universal", 5440, ListingUnitTokens, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, ok := TargetSkillListing(c.name, TargetConfig{})
			if !ok {
				t.Fatal("no listing limit")
			}
			if l.Limit != c.limit || l.Unit != c.unit || (l.Setting != nil) != c.withSetting || l.Custom {
				t.Fatalf("got %+v", l)
			}
		})
	}
	codex, _ := TargetSkillListing("codex", TargetConfig{})
	for _, name := range []string{"universal", "agents"} {
		l, _ := TargetSkillListing(name, TargetConfig{})
		if l.Agent != "codex" || l.Via != "universal" || l.Reader != "Codex" || l.Others == "" || *l.Setting != *codex.Setting || l.Overflow != codex.Overflow {
			t.Fatalf("%s = %+v", name, l)
		}
	}
	if codex.Via != "" || codex.Reader != "" || codex.HidesManualOnly {
		t.Fatalf("codex = %+v", codex)
	}
	// Claude Code lists no skill with disable-model-invocation: true, in an
	// account too, and nor does VS Code, whose limit the copilot target gets.
	for name, tc := range map[string]TargetConfig{"claude": {}, "claude-work": {Agent: "claude", ConfigDir: t.TempDir()}, "copilot": {}} {
		if l, _ := TargetSkillListing(name, tc); !l.HidesManualOnly {
			t.Fatalf("%s = %+v", name, l)
		}
	}
	if _, ok := TargetSkillListing("cursor", TargetConfig{}); ok {
		t.Fatal("an Agent without a documented limit must report false")
	}
	l, _ := TargetSkillListing("claude", TargetConfig{})
	// Claude Code gives 1% of a 1M window three characters per token.
	if got, unit := l.LimitIn(l.Limit); got != 30000 || unit != ListingUnitChars {
		t.Fatalf("1%% of Claude Code's window = %v %s", got, unit)
	}
}

func TestTargetSkillListingSettingFile(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	l, _ := TargetSkillListing("claude", TargetConfig{})
	if l.Setting == nil || filepath.Base(l.Setting.File) != "settings.json" || l.Setting.Key != "skillListingBudgetFraction" {
		t.Fatalf("got %+v", l.Setting)
	}
	if l.Setting.File != DefaultListingSettingFile("claude") {
		t.Fatalf("default file %q, got %q", DefaultListingSettingFile("claude"), l.Setting.File)
	}

	dir := t.TempDir()
	l, _ = TargetSkillListing("claude-work", TargetConfig{Agent: "claude", ConfigDir: dir})
	if l.Setting == nil || l.Setting.File != filepath.Join(dir, "settings.json") {
		t.Fatalf("account target must use its own config dir, got %+v", l.Setting)
	}

	// The Agent reads its setting where its environment variable points.
	env := t.TempDir()
	t.Setenv("CODEX_HOME", env)
	l, _ = TargetSkillListing("codex", TargetConfig{})
	if l.Setting == nil || l.Setting.File != filepath.Join(env, "config.toml") {
		t.Fatalf("CODEX_HOME must move the setting, got %+v", l.Setting)
	}

	// A project target reads the same file to compare; only sync decides not to write it.
	l, ok := TargetSkillListing("myproject"+ProjectTargetSep+"codex", TargetConfig{projectRoot: dir})
	if !ok || l.Setting == nil || l.Unit != ListingUnitTokens {
		t.Fatalf("got %+v, %v", l, ok)
	}
}

func TestTargetSkillListingBudget(t *testing.T) {
	l, _ := TargetSkillListing("claude", TargetConfig{Skills: budget(0.02)})
	if !l.Custom || l.Limit != 0.02 || l.Unit != ListingUnitFraction {
		t.Fatalf("got %+v", l)
	}
	l, _ = TargetSkillListing("qwen", TargetConfig{Skills: budget(12000)})
	if !l.Custom || l.Limit != 12000 || l.Unit != ListingUnitChars {
		t.Fatalf("got %+v", l)
	}
}

func TestValidateListingBudget(t *testing.T) {
	cases := []struct {
		name, target string
		tc           TargetConfig
		value        float64
		err          string
	}{
		{"claude share", "claude", TargetConfig{}, 0.02, ""},
		{"claude over one", "claude", TargetConfig{}, 2, "at most 1"},
		{"zero", "claude", TargetConfig{}, 0, "greater than 0"},
		{"codex tokens", "codex", TargetConfig{}, 8000, ""},
		{"codex fraction", "codex", TargetConfig{}, 0.5, "whole number"},
		{"codex over max", "codex", TargetConfig{}, 20000, "at most 10000"},
		{"codex in a managed project", "app" + ProjectTargetSep + "codex", TargetConfig{projectRoot: "/work/app"}, 8000, ""},
		{"copilot characters", "copilot", TargetConfig{}, 20000, ""},
		{"copilot fraction", "copilot", TargetConfig{}, 0.5, "whole number"},
		{"unknown agent is left to the warning", "cursor", TargetConfig{}, 1000, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tc := c.tc
			tc.Skills = budget(c.value)
			err := ValidateListingBudget(c.target, tc)
			if c.err == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Fatalf("got %v, want %q", err, c.err)
			}
		})
	}
}

func TestListingBudgetWarning(t *testing.T) {
	if w := ListingBudgetWarning("cursor", TargetConfig{Skills: budget(1000)}); !strings.Contains(w, "ignored") {
		t.Fatalf("got %q", w)
	}
	if w := ListingBudgetWarning("claude", TargetConfig{Skills: budget(0.02)}); w != "" {
		t.Fatalf("got %q", w)
	}
	if w := ListingBudgetWarning("cursor", TargetConfig{}); w != "" {
		t.Fatalf("got %q", w)
	}
}
