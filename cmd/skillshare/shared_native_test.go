package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/shared"
)

func TestSharedNativePreviewAndStaleRevision(t *testing.T) {
	for _, kind := range []string{"mcp", "hooks", "plugins", "all"} {
		t.Run(kind, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
			for _, key := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "PI_CODING_AGENT_DIR"} {
				t.Setenv(key, "")
			}
			t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
			cfg := &config.Config{Source: filepath.Join(home, "skills"), Targets: map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, ".claude", "skills")}}}}
			if err := os.Mkdir(cfg.Source, 0755); err != nil {
				t.Fatal(err)
			}
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			if err := shared.Update(cfg, func(m *shared.Manifest, s *shared.State) error {
				m.MCP["docs"] = json.RawMessage(`{"command":"demo","targets":["claude"]}`)
				m.Hooks["lint"] = json.RawMessage(`{"bindings":{"pi":{"code":"export default function lint() {}"}}}`)
				m.Plugins["sample"] = json.RawMessage(`{"source":"npm:sample","bindings":{"pi":{"sync":false}}}`)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			names := map[string]string{"mcp": "docs", "hooks": "lint", "plugins": "sample"}
			for k, n := range names {
				if _, err := shared.Change(cfg, "review", k, n, func(json.RawMessage) (bool, error) { return true, nil }); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := os.ReadFile(config.ConfigPath())
			args := []string{kind, "-g", "--json"}
			want := names[kind]
			if kind == "all" {
				args = []string{"--all", "--plugins", "-g", "--json"}
				want = names["plugins"]
			}
			var err error
			output := captureStdout(t, func() { err = cmdSync(append(args, "--dry-run")) })
			var preview struct {
				Revision string
				Changes  []struct{ Name string }
				Plugins  struct {
					Plan struct{ Changes []struct{ Name string } }
				}
			}
			if err != nil || json.Unmarshal([]byte(output), &preview) != nil {
				t.Fatalf("preview: %v %s", err, output)
			}
			changes := preview.Changes
			if kind == "all" {
				changes = preview.Plugins.Plan.Changes
			}
			if len(changes) == 0 || changes[0].Name != want {
				t.Fatalf("missing candidate in preview: %s", output)
			}
			if kind != "all" {
				if preview.Revision == "" {
					t.Fatal("preview returned no revision")
				}
				captureStdout(t, func() { err = cmdSync(append(args, "--revision", "stale")) })
				diagnostic := "configuration changed since preview"
				if kind == "plugins" {
					diagnostic = "plugin state changed; preview again"
				}
				if err == nil || !strings.Contains(err.Error(), diagnostic) {
					t.Fatalf("expected stale revision diagnostic, got %v", err)
				}
			}
			after, _ := os.ReadFile(config.ConfigPath())
			if !bytes.Equal(before, after) {
				t.Fatal("preview or stale revision changed config")
			}
			_, s, err := shared.Read(cfg)
			if err != nil || len(s.Applied) != 0 {
				t.Fatal("shared state changed")
			}
			if kind == "all" {
				return
			}
			captureStdout(t, func() { err = cmdSync(append(args, "--revision", preview.Revision)) })
			if err != nil {
				t.Fatalf("approved revision: %v", err)
			}
			_, s, err = shared.Read(cfg)
			if err != nil {
				t.Fatal(err)
			}
			key := kind + "/" + want
			if len(s.Applied) != 1 || s.Applied[key] == "" || s.Applied[key] != s.Approved[key] {
				t.Fatalf("expected only the approved %s revision, got %v", key, s.Applied)
			}
			if _, err := shared.Change(cfg, "disable", kind, want, nil); err != nil {
				t.Fatal(err)
			}
			before, _ = os.ReadFile(config.ConfigPath())
			output = captureStdout(t, func() { err = cmdSync(append(args, "--dry-run")) })
			if err != nil {
				t.Fatal(err)
			}
			if kind != "plugins" && !strings.Contains(output, "remove") {
				t.Fatalf("missing removal: %s", output)
			}
			after, _ = os.ReadFile(config.ConfigPath())
			if !bytes.Equal(before, after) {
				t.Fatal("removal preview changed config")
			}
		})
	}
}
