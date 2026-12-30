package main

import (
	"slices"
	"testing"

	"skillshare/internal/config"
)

func TestTargetAliasManagedProject(t *testing.T) {
	entry, err := patchProject(config.ManagedProject{}, projectOptions{
		action: "add", values: map[string][]string{"--target": {"claude-code,claude"}},
	})
	if err != nil || !slices.Equal(entry.Targets, []string{"claude"}) {
		t.Fatalf("targets = %v, err = %v", entry.Targets, err)
	}
}

func TestTargetAliasClients(t *testing.T) {
	for name, want := range map[string]string{"factory": "factory", "claude-code": "claude", "agy": "antigravity", "mistral-vibe": "mistral-vibe"} {
		if got := mcpClientName(name); got != want {
			t.Errorf("mcpClientName(%q) = %q, want %q", name, got, want)
		}
	}
	opts, err := parsePluginOptions([]string{"import", "--target", "oh-my-pi", "--from", "claude-code"})
	if err != nil || !slices.Equal(opts.request.Targets, []string{"omp"}) || opts.request.From != "claude" {
		t.Fatalf("targets = %v, from = %q, err = %v", opts.request.Targets, opts.request.From, err)
	}
}
