package config

import (
	"testing"
)

func TestMatchesTargetName_SameName(t *testing.T) {
	if !MatchesTargetName("claude", "claude", false, false) {
		t.Error("identical names should match")
	}
}

func TestMatchesTargetName_CrossMode(t *testing.T) {
	// "claude" is the canonical name, "claude-code" is an alias for the same spec
	if !MatchesTargetName("claude", "claude-code", false, false) {
		t.Error("claude should match claude-code (cross-mode)")
	}
	if !MatchesTargetName("claude-code", "claude", false, false) {
		t.Error("claude-code should match claude (cross-mode)")
	}
}

func TestMatchesTargetName_DifferentTargets(t *testing.T) {
	if MatchesTargetName("claude", "cursor", false, false) {
		t.Error("claude should not match cursor")
	}
}

func TestMatchesTargetName_UnknownName(t *testing.T) {
	if MatchesTargetName("unknown-tool", "claude", false, false) {
		t.Error("unknown target should not match claude")
	}
}

func TestMatchesTargetName_SharedProjectPath(t *testing.T) {
	// codex and universal share skills.project ".agents/skills"
	if !MatchesTargetName("codex", "universal", false, true) {
		t.Error("codex should match universal (shared project path)")
	}
	if !MatchesTargetName("universal", "codex", false, true) {
		t.Error("universal should match codex (shared project path)")
	}
}

func TestMatchesTargetName_SharedPath_NoFalsePositive(t *testing.T) {
	// claude (.claude/skills) and cursor (.agents/skills) have different project and global paths
	if MatchesTargetName("claude", "cursor", false, false) {
		t.Error("claude should not match cursor (different paths)")
	}
}

func TestKnownTargetNames(t *testing.T) {
	names := KnownTargetNames()
	if len(names) == 0 {
		t.Fatal("expected known target names to be non-empty")
	}

	// Verify some well-known names are present
	found := map[string]bool{}
	for _, n := range names {
		found[n] = true
	}
	for _, want := range []string{"claude", "claude-code", "cursor"} {
		if !found[want] {
			t.Errorf("expected %q in known target names", want)
		}
	}
}

func TestMatchesTargetName_ResourceAndScope(t *testing.T) {
	for _, tt := range []struct {
		declared, target string
		agents, project  bool
		want             bool
	}{
		{"cursor", "muse", false, false, false},
		{"cursor", "muse", false, true, true},
		{"cursor", "muse", true, false, false},
		{"cursor", "muse", true, true, false},
		{"cursor", "universal", false, false, false},
		{"codex", "universal", false, false, true},
		{"codex", "universal", false, true, true},
		{"claude-code", "claude", true, true, true},
		{"muse", "app@cursor", false, false, true},
		{"muse", "app@cursor", true, false, false},
	} {
		if got := MatchesTargetName(tt.declared, tt.target, tt.agents, tt.project); got != tt.want {
			t.Errorf("MatchesTargetName(%q, %q, %t, %t) = %t, want %t", tt.declared, tt.target, tt.agents, tt.project, got, tt.want)
		}
	}
}
