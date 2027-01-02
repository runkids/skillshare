package main

import (
	"strings"
	"testing"
)

func TestTargetAddProject_AccountFlagsSuggestGlobal(t *testing.T) {
	root := t.TempDir()
	cases := [][]string{
		{"claude-work", "--agent", "claude", "--config-dir", "/tmp/claude-work"},
		{"claude-work", "--agent=claude", "--config-dir=/tmp/claude-work"},
		{"omo", "--cli", "omo"},
		{"muse-work", "--data-dir", "/tmp/muse-data"},
	}
	for _, args := range cases {
		err := targetAddProject(args, root)
		if err == nil {
			t.Fatalf("targetAddProject(%v) = nil, want error mentioning -g", args)
		}
		if !strings.Contains(err.Error(), "-g") {
			t.Errorf("targetAddProject(%v) error = %q, want hint to use -g", args, err.Error())
		}
	}
}
