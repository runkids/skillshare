package main

import (
	"strings"
	"testing"

	"skillshare/internal/check"
)

func TestRenderAgentResults_AttentionVerb(t *testing.T) {
	tests := []struct {
		name    string
		results []check.AgentCheckResult
		want    string
	}{
		{
			name: "singular",
			results: []check.AgentCheckResult{
				{Name: "x", Status: "drifted", Message: "file content changed since install"},
				{Name: "y", Status: "up_to_date"},
			},
			want: "1 agent needs attention",
		},
		{
			name: "plural",
			results: []check.AgentCheckResult{
				{Name: "x", Status: "drifted", Message: "file content changed since install"},
				{Name: "y", Status: "error", Message: "failed to read"},
			},
			want: "2 agents need attention",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := captureStdout(t, func() { renderAgentResults(tt.results) })
			if !strings.Contains(out, tt.want) {
				t.Errorf("renderAgentResults() output = %q, want substring %q", out, tt.want)
			}
		})
	}
}
