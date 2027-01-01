package config

import (
	"slices"
	"testing"
)

func TestLaunchCommand(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		{"copilot", []string{"copilot"}},
		{"antigravity-cli", []string{"agy"}},    // the command has another name than the target
		{"goose", []string{"goose", "session"}}, // the interactive session is a subcommand
		{"factory", []string{"droid"}},          // an alias
		{"antigravity", nil},                    // a desktop app
		{"universal", nil},                      // a shared folder, not a tool
		{"no-such-tool", nil},
	}
	for _, tt := range tests {
		if got := LaunchCommand(tt.name); !slices.Equal(got, tt.want) {
			t.Errorf("LaunchCommand(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
