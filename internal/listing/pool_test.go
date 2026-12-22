package listing

import (
	"os"
	"path/filepath"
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
	got := Check(skills, targets, false, map[PoolKey]Pool{{Target: "antigravity"}: {Tokens: 18000, Uncounted: 1}})
	if len(got) != 1 || got[0].PoolTokens != 18000 || got[0].PoolUncounted != 1 || got[0].Listing <= 18000 || !got[0].Shared {
		t.Fatalf("with MCP tools = %+v", got)
	}
	// A limit that is not shared ignores the pool.
	if got := Check(map[string][]Skill{"claude": listOf(1, 400)}, map[string]config.TargetConfig{"claude": {}}, false, map[PoolKey]Pool{{Target: "claude"}: {Tokens: 50000}}); len(got) != 0 {
		t.Fatalf("unshared = %+v", got)
	}
	if !NeedsPools(targets) || NeedsPools(map[string]config.TargetConfig{"claude": {}}) {
		t.Fatal("NeedsPools")
	}
}

func TestCheckFindsEachTargetsMCPGroup(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "app")
	for _, dir := range []string{app, filepath.Join(root, "skills")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A managed project whose .agents/skills folder Antigravity shares with Codex.
	path := filepath.Join(root, "config.yaml")
	data := "source: " + filepath.ToSlash(filepath.Join(root, "skills")) + "\ntargets:\n  antigravity: {}\nprojects:\n  " +
		filepath.ToSlash(app) + ":\n    targets: [antigravity, codex]\n    skills: {}\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	t.Setenv("CODEX_HOME", t.TempDir())
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	var project string
	for name, tc := range cfg.Targets {
		if tc.ProjectRoot() != "" {
			project = name
		}
	}
	if project == "" {
		t.Fatalf("no project target in %v", cfg.Targets)
	}
	now := time.Now()
	// MCP sync groups by its own target name and the mcp.projects root.
	report := &mcp.ToolCostReport{Groups: []mcp.ToolCostGroup{
		{Target: "antigravity", Tokens: 1000, Measured: 1, Servers: []mcp.ToolCostServer{{Name: "a", Checked: &now}, {Name: "b"}}},
		{Root: app, Target: "antigravity", Tokens: 18000, Measured: 2, Servers: []mcp.ToolCostServer{{Name: "a", Checked: &now}, {Name: "c", Checked: &now}}},
	}}
	pools := func(r *mcp.ToolCostReport) map[string]Warning {
		out := map[string]Warning{}
		skills := map[string][]Skill{"antigravity": listOf(30, 400), project: listOf(30, 400)}
		for _, w := range Check(skills, cfg.Targets, false, MCPPools(r)) {
			out[w.Target] = w
		}
		return out
	}
	// The global target reads the global group; the project's Antigravity
	// reads the group under its root, which holds the global servers it loads.
	got := pools(report)
	want := config.ProjectTargetName("app", "antigravity")
	if w, ok := got[want]; !ok || w.PoolTokens != 18000 || w.PoolUncounted != 0 {
		t.Fatalf("project = %+v (all %+v)", w, got)
	}
	if _, over := got["antigravity"]; over {
		t.Fatalf("global = %+v", got["antigravity"])
	}
	// Without a group for the project, it loads the Agent's global servers.
	report.Groups = report.Groups[:1]
	report.Groups[0].Tokens = 19000
	got = pools(report)
	if w := got[want]; w.PoolTokens != 19000 || w.PoolUncounted != 1 {
		t.Fatalf("project without its own group = %+v", w)
	}
	if MCPPools(nil) != nil {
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
