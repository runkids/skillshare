package main

import (
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/ui"
)

func TestCheckAgentTargetInline_ExtensionUnavailable(t *testing.T) {
	t.Setenv("SKILLSHARE_CONFIG", t.TempDir()+"/config.yaml")
	_, err := resolveExtension("x", globalExtensionsDir())
	target := config.TargetConfig{Agents: &config.ResourceTargetConfig{Path: t.TempDir(), Extension: "x"}}
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md"}}
	var result doctorResult
	checkAgentTargetInline("codex", globalExtensionsDir(), target, nil, t.TempDir(), agents, &result, func(mark, kind, text string) {
		if mark != ui.MarkFail || kind != "agents" || !strings.Contains(text, err.Error()) {
			t.Errorf("unexpected row: %s %s %s", mark, kind, text)
		}
	})
	if result.errors != 1 || len(result.next) != 0 || len(result.checks) != 1 || result.checks[0].Status != checkError || !strings.Contains(result.checks[0].Message, err.Error()) {
		t.Fatalf("checks=%+v next=%v", result.checks, result.next)
	}
}
