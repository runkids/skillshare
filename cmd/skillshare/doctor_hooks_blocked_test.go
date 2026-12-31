package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/hooks"
)

// A config may hold only hooks.blocked rules. Doctor then still checks them, and names
// the file of a hook that sync leaves in place.
func TestDoctor_ChecksBlockedRulesWithoutEntries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", "")
	config := filepath.Join(home, "config.yaml")
	codex := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(codex), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte("targets: {}\nhooks:\n  blocked:\n    - command: '*pane*'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	service := func() *hooks.Service {
		return &hooks.Service{Home: home, ConfigPath: config, StateDir: filepath.Join(home, "state")}
	}
	check := func() doctorCheck {
		result := &doctorResult{}
		captureStdout(t, func() { checkHooksEntries(service(), result) })
		return result.checks[len(result.checks)-1]
	}

	if got := check(); got.Status != checkPass || got.Message != "Hooks in sync" {
		t.Errorf("nothing to take out = %+v, want a plain pass", got)
	}
	inline := "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = \"command\"\ncommand = \"/opt/pane y\"\n"
	if err := os.WriteFile(codex, []byte(inline), 0o644); err != nil {
		t.Fatal(err)
	}
	got := check()
	if got.Status != checkWarning || !strings.Contains(strings.Join(got.Details, "\n"), filepath.Join(".codex", "config.toml")) {
		t.Errorf("a hook that stays = %+v, want a warning naming its file", got)
	}
}
