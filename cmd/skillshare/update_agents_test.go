package main

import (
	"testing"

	"skillshare/internal/ui"
)

func TestAgentUpdateNoChangesSummary(t *testing.T) {
	tests := []struct {
		name          string
		noun          string
		modifiedCount int
		wantMark      string
		wantMsg       string
	}{
		{
			name:          "no modified agents reports up to date",
			noun:          "agents",
			modifiedCount: 0,
			wantMark:      ui.MarkOK,
			wantMsg:       "All agents are up to date",
		},
		{
			name:          "one skipped modified agent warns",
			noun:          "agents",
			modifiedCount: 1,
			wantMark:      ui.MarkWarn,
			wantMsg:       "No agents updated (1 agent skipped due to local changes)",
		},
		{
			name:          "multiple skipped project agents warn",
			noun:          "project agents",
			modifiedCount: 2,
			wantMark:      ui.MarkWarn,
			wantMsg:       "No project agents updated (2 agents skipped due to local changes)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMark, gotMsg := agentUpdateNoChangesSummary(tt.noun, tt.modifiedCount)
			if gotMark != tt.wantMark {
				t.Errorf("mark = %q, want %q", gotMark, tt.wantMark)
			}
			if gotMsg != tt.wantMsg {
				t.Errorf("msg = %q, want %q", gotMsg, tt.wantMsg)
			}
		})
	}
}
