package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRunLog_MissingFlagValues(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing --cmd", []string{"--no-tui", "--cmd"}, "--cmd requires a value"},
		{"empty --cmd", []string{"--no-tui", "--cmd", ""}, "--cmd requires a value"},
		{"whitespace --cmd", []string{"--no-tui", "--cmd", "   "}, "--cmd requires a value"},
		{"flag after --cmd", []string{"--cmd", "--no-tui"}, "--cmd requires a value"},
		{"short flag after --cmd", []string{"--cmd", "-a"}, "--cmd requires a value"},
		{"missing --status", []string{"--no-tui", "--status"}, "--status requires a value"},
		{"empty --status", []string{"--no-tui", "--status", ""}, "--status requires a value"},
		{"missing --since", []string{"--no-tui", "--since"}, "--since requires a value"},
		{"empty --since", []string{"--no-tui", "--since", ""}, "--since requires a value"},
		{"whitespace --since", []string{"--no-tui", "--since", "  "}, "--since requires a value"},
		{"missing --tail", []string{"--no-tui", "--tail"}, "--tail requires a value"},
		{"empty --tail", []string{"--no-tui", "--tail", ""}, "--tail requires a value"},
		{"missing -t", []string{"--no-tui", "-t"}, "-t requires a value"},
		{"empty -t", []string{"--no-tui", "-t", ""}, "-t requires a value"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runLog(tc.args, cfgPath)
			if err == nil {
				t.Fatalf("runLog(%v) succeeded, want error containing %q", tc.args, tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("runLog(%v) error = %q, want containing %q", tc.args, err.Error(), tc.want)
			}
		})
	}
}
