package mcp

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

const (
	pinnedTools = `[{"name":"echo","description":"Echo text","inputSchema":{"type":"object","properties":{"text":{"type":"string"}}}},{"name":"ls","description":"List files"}]`
	// Same definitions as pinnedTools with the keys in another order and extra whitespace.
	pinnedToolsReordered = `[{"name":"ls", "description":"List files"}, {"inputSchema":{"properties":{"text":{"type":"string"}},"type":"object"},"description":"Echo text","name":"echo"}]`
)

// probePinned points the fake server at tools, probes it, and returns the tool-change findings.
func probePinned(t *testing.T, s *Service, tools string, accept bool) []CheckFinding {
	t.Helper()
	config := liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": tools})
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	opts := liveCheck(10*time.Second, tokenEnv)
	if accept {
		t.Fatal("a review revision is required")
	}
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	assertNoSecret(t, report)
	var out []CheckFinding
	for _, f := range report.Servers[0].Findings {
		if f.Check == "tool-change" {
			out = append(out, f)
		}
	}
	return out
}

func TestToolPinHashKeepsLargeNumbers(t *testing.T) {
	var a, b liveTool
	if json.Unmarshal([]byte(`{"name":"n","inputSchema":{"maximum":9007199254740992}}`), &a) != nil || json.Unmarshal([]byte(`{"name":"n","inputSchema":{"maximum":9007199254740993}}`), &b) != nil {
		t.Fatal("decode")
	}
	if a.hash() == b.hash() {
		t.Fatal("bounds past 2^53 hash the same")
	}
}
