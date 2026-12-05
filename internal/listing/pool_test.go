package listing

import (
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/mcp"
)

func TestCheckCountsMCPToolsInASharedLimit(t *testing.T) {
	targets := map[string]config.TargetConfig{"antigravity": {}}
	// 30 descriptions of 400 characters are about 3,000 tokens, well under
	// Antigravity's 20,000, until the MCP tools fill the same limit.
	skills := map[string][]Skill{"antigravity": listOf(30, 400)}
	if got := Check(skills, targets, false, nil); len(got) != 0 {
		t.Fatalf("descriptions alone = %+v", got)
	}
	got := Check(skills, targets, false, map[string]Pool{"antigravity": {Tokens: 18000, Uncounted: 1}})
	if len(got) != 1 || got[0].PoolTokens != 18000 || got[0].PoolUncounted != 1 || got[0].Listing <= 18000 || !got[0].Shared {
		t.Fatalf("with MCP tools = %+v", got)
	}
	// A limit that is not shared ignores the pool.
	if got := Check(map[string][]Skill{"claude": listOf(1, 400)}, map[string]config.TargetConfig{"claude": {}}, false, map[string]Pool{"claude": {Tokens: 50000}}); len(got) != 0 {
		t.Fatalf("unshared = %+v", got)
	}
	if !NeedsPools(targets) || NeedsPools(map[string]config.TargetConfig{"claude": {}}) {
		t.Fatal("NeedsPools")
	}
}

func TestMCPPoolsReadsTheRunsOwnGroups(t *testing.T) {
	now := time.Now()
	report := &mcp.ToolCostReport{Groups: []mcp.ToolCostGroup{
		{Target: "antigravity", Tokens: 1200, Measured: 1, Servers: []mcp.ToolCostServer{{Name: "a", Checked: &now}, {Name: "b"}}},
		{Root: "/work/app", Target: "antigravity", Tokens: 900, Measured: 1, Servers: []mcp.ToolCostServer{{Name: "c", Checked: &now}}},
	}}
	if got := MCPPools(report, false)["antigravity"]; got != (Pool{Tokens: 1200, Uncounted: 1}) {
		t.Fatalf("global = %+v", got)
	}
	if got := MCPPools(report, true)["antigravity"]; got != (Pool{Tokens: 2100, Uncounted: 1}) {
		t.Fatalf("project = %+v", got)
	}
	if MCPPools(nil, false) != nil {
		t.Fatal("nil report")
	}
}

func TestCheckNamesTheProgramWhoseLimitApplies(t *testing.T) {
	// The copilot folder is read by VS Code, which caps the listing, and by
	// Copilot CLI, which documents no limit.
	got := Check(map[string][]Skill{"copilot": listOf(50, 400)}, map[string]config.TargetConfig{"copilot": {}}, false, nil)
	if len(got) != 1 || got[0].Reader != "VS Code" || got[0].Others == "" || got[0].Unit != config.ListingUnitChars {
		t.Fatalf("got %+v", got)
	}
}
