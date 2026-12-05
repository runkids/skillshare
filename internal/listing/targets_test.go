package listing

import (
	"errors"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func TestMeasureAppliesTheDescriptionCap(t *testing.T) {
	list := []Skill{{Chars: 6144, Tokens: 1536}, {Chars: 100, Tokens: 25}}
	if got := Measure(list, config.ListingUnitTokens, 1536); got != 384+25 {
		t.Fatalf("tokens = %d", got)
	}
	if got := Measure(list, config.ListingUnitChars, 1536); got != 1536+100 {
		t.Fatalf("chars = %d", got)
	}
	if got := Measure(list, config.ListingUnitTokens, 0); got != 1536+25 {
		t.Fatalf("without a cap = %d", got)
	}
}

func TestWants(t *testing.T) {
	work := t.TempDir()
	// An account shell: CLAUDE_CONFIG_DIR points at the account's directory.
	t.Setenv("CLAUDE_CONFIG_DIR", work)
	v := 0.02
	targets := map[string]config.TargetConfig{
		"claude":      {Skills: &config.ResourceTargetConfig{ListingBudget: &v}},
		"claude-work": {Agent: "claude", ConfigDir: work},
		"codex":       {},
	}
	wants := Wants(targets, map[string]error{"codex": errors.New("invalid")})
	byTarget := map[string]Want{}
	for _, w := range wants {
		byTarget[w.Target] = w
	}
	if w := byTarget["claude"]; w.File != config.DefaultListingSettingFile("claude") || w.Value == nil || *w.Value != 0.02 {
		t.Fatalf("the plain target must keep the default directory, got %+v", w)
	}
	if w := byTarget["claude-work"]; w.File != filepath.Join(work, "settings.json") || w.Value != nil {
		t.Fatalf("got %+v", w)
	}
	if w := byTarget["codex"]; !w.Keep {
		t.Fatalf("an invalid target keeps its key, got %+v", w)
	}
}
