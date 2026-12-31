package main

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/ui"
)

func TestCheckAgentTargetInline_ExtensionUnavailable(t *testing.T) {
	dir := t.TempDir()
	_, err := resolveExtension("x", dir)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md"}}
	for name, path := range map[string]string{"synced before": t.TempDir(), "never synced": filepath.Join(t.TempDir(), "agents")} {
		target := config.TargetConfig{Agents: &config.ResourceTargetConfig{Path: path, Extension: "x"}}
		var result doctorResult
		checkAgentTargetInline("codex", dir, target, nil, t.TempDir(), agents, &result, func(mark, kind, text string) {
			if mark != ui.MarkFail || kind != "agents" || !strings.Contains(text, err.Error()) {
				t.Errorf("%s: unexpected row: %s %s %s", name, mark, kind, text)
			}
		})
		if result.errors != 1 || len(result.next) != 0 || len(result.checks) != 1 || result.checks[0].Status != checkError || !strings.Contains(result.checks[0].Message, err.Error()) {
			t.Errorf("%s: checks=%+v next=%v", name, result.checks, result.next)
		}
	}
}
