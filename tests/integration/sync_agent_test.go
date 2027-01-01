//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestSync_AgentsAliasTargetUsesBuiltinAgentPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "droid.md"), []byte("# Droid"), 0644); err != nil {
		t.Fatal(err)
	}

	factorySkills := filepath.Join(sb.Home, ".factory", "skills")
	if err := os.MkdirAll(factorySkills, 0755); err != nil {
		t.Fatal(err)
	}

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  factory:
    path: ` + factorySkills + `
`)

	result := sb.RunCLI("sync", "agents")
	result.AssertSuccess(t)

	if !sb.IsSymlink(filepath.Join(sb.Home, ".factory", "droids", "droid.md")) {
		t.Fatal("factory alias should sync agents to droid builtin path")
	}
}

func TestSync_Agents_DisabledAgentsNotSynced(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	os.MkdirAll(agentsDir, 0755)
	os.WriteFile(filepath.Join(agentsDir, "active.md"), []byte("# Active"), 0644)
	os.WriteFile(filepath.Join(agentsDir, "disabled-one.md"), []byte("# Disabled One"), 0644)
	os.WriteFile(filepath.Join(agentsDir, "disabled-two.md"), []byte("# Disabled Two"), 0644)

	// Disable two agents via .agentignore
	os.WriteFile(filepath.Join(agentsDir, ".agentignore"), []byte("disabled-one.md\ndisabled-two.md\n"), 0644)

	claudeSkills := filepath.Join(sb.Home, ".claude", "skills")
	claudeAgents := filepath.Join(sb.Home, ".claude", "agents")
	os.MkdirAll(claudeSkills, 0755)
	os.MkdirAll(claudeAgents, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: "` + claudeSkills + `"
    agents:
      path: "` + claudeAgents + `"
`)

	result := sb.RunCLI("sync", "agents")
	result.AssertSuccess(t)

	// Active agent should be synced
	if _, err := os.Lstat(filepath.Join(claudeAgents, "active.md")); err != nil {
		t.Error("active.md should be synced")
	}

	// Disabled agents should NOT be synced
	if _, err := os.Lstat(filepath.Join(claudeAgents, "disabled-one.md")); !os.IsNotExist(err) {
		t.Error("disabled-one.md should NOT be synced (disabled via .agentignore)")
	}
	if _, err := os.Lstat(filepath.Join(claudeAgents, "disabled-two.md")); !os.IsNotExist(err) {
		t.Error("disabled-two.md should NOT be synced (disabled via .agentignore)")
	}
}

func TestSync_Agents_DisabledNestedAgent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	os.MkdirAll(filepath.Join(agentsDir, "team"), 0755)
	os.WriteFile(filepath.Join(agentsDir, "top-level.md"), []byte("# Top"), 0644)
	os.WriteFile(filepath.Join(agentsDir, "team", "reviewer.md"), []byte("# Reviewer"), 0644)
	os.WriteFile(filepath.Join(agentsDir, "team", "debugger.md"), []byte("# Debugger"), 0644)

	// Disable one nested agent
	os.WriteFile(filepath.Join(agentsDir, ".agentignore"), []byte("team/debugger.md\n"), 0644)

	claudeSkills := filepath.Join(sb.Home, ".claude", "skills")
	claudeAgents := filepath.Join(sb.Home, ".claude", "agents")
	os.MkdirAll(claudeSkills, 0755)
	os.MkdirAll(claudeAgents, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: "` + claudeSkills + `"
    agents:
      path: "` + claudeAgents + `"
`)

	result := sb.RunCLI("sync", "agents")
	result.AssertSuccess(t)

	// Top-level and enabled nested agent should be synced
	if _, err := os.Lstat(filepath.Join(claudeAgents, "top-level.md")); err != nil {
		t.Error("top-level.md should be synced")
	}
	if _, err := os.Lstat(filepath.Join(claudeAgents, "team__reviewer.md")); err != nil {
		t.Error("team__reviewer.md should be synced")
	}

	// Disabled nested agent should NOT be synced
	if _, err := os.Lstat(filepath.Join(claudeAgents, "team__debugger.md")); !os.IsNotExist(err) {
		t.Error("team__debugger.md should NOT be synced (disabled via .agentignore)")
	}
}

func TestSync_Agents_SkipsTargetsWithoutAgentsPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create agents source with an agent
	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	os.MkdirAll(agentsDir, 0755)
	os.WriteFile(filepath.Join(agentsDir, "helper.md"), []byte("# Helper"), 0644)

	// Configure a target WITH agents path and one WITHOUT
	claudeSkills := filepath.Join(sb.Home, ".claude", "skills")
	claudeAgents := filepath.Join(sb.Home, ".claude", "agents")
	windsurf := filepath.Join(sb.Home, ".windsurf", "skills")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: "` + claudeSkills + `"
    agents:
      path: "` + claudeAgents + `"
  windsurf:
    skills:
      path: "` + windsurf + `"
`)

	result := sb.RunCLI("sync", "agents")
	result.AssertSuccess(t)

	// Agent should be synced to claude
	if !sb.FileExists(filepath.Join(claudeAgents, "helper.md")) {
		t.Error("agent should be synced to claude agents dir")
	}

	// Warning should mention windsurf was skipped
	result.AssertAnyOutputContains(t, "No agents folder: windsurf")
}

func TestSync_Agents_TargetFailureExitsNonZero(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	os.MkdirAll(agentsDir, 0755)
	os.WriteFile(filepath.Join(agentsDir, "helper.md"), []byte("# Helper"), 0644)

	cursorAgents := filepath.Join(sb.Home, ".cursor", "agents")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: "` + filepath.Join(sb.Home, ".claude", "skills") + `"
    agents:
      path: "` + filepath.Join(sb.Home, ".claude", "agents") + `"
      include: ["["]
  cursor:
    skills:
      path: "` + filepath.Join(sb.Home, ".cursor", "skills") + `"
    agents:
      path: "` + cursorAgents + `"
`)

	result := sb.RunCLI("sync", "agents")
	result.AssertFailure(t)
	result.AssertRowContains(t, "claude", "invalid agent filter")
	result.AssertAnyOutputContains(t, "some agent targets failed to sync")

	if !sb.FileExists(filepath.Join(cursorAgents, "helper.md")) {
		t.Error("healthy target should still sync when another target fails")
	}
}

func TestSync_Agents_FrontmatterTargetsRestrictsTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	os.MkdirAll(agentsDir, 0755)
	os.WriteFile(filepath.Join(agentsDir, "shared.md"), []byte("# Shared"), 0644)
	os.WriteFile(filepath.Join(agentsDir, "claude-only.md"), []byte("---\ntargets: [claude]\n---\n# Claude only"), 0644)

	claudeAgents := filepath.Join(sb.Home, ".claude", "agents")
	cursorAgents := filepath.Join(sb.Home, ".cursor", "agents")
	os.MkdirAll(claudeAgents, 0755)
	os.MkdirAll(cursorAgents, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: "` + filepath.Join(sb.Home, ".claude", "skills") + `"
    agents:
      path: "` + claudeAgents + `"
  cursor:
    skills:
      path: "` + filepath.Join(sb.Home, ".cursor", "skills") + `"
    agents:
      path: "` + cursorAgents + `"
`)

	sb.RunCLI("sync", "agents").AssertSuccess(t)

	if _, err := os.Lstat(filepath.Join(claudeAgents, "claude-only.md")); err != nil {
		t.Error("claude-only.md should be synced to claude")
	}
	if _, err := os.Lstat(filepath.Join(cursorAgents, "shared.md")); err != nil {
		t.Error("shared.md (no targets field) should be synced to cursor")
	}
	if _, err := os.Lstat(filepath.Join(cursorAgents, "claude-only.md")); !os.IsNotExist(err) {
		t.Error("claude-only.md should NOT be synced to cursor")
	}
}

func TestSync_Agents_MuseProjectTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := sb.SetupProjectDir("muse")
	names := []string{"cursor", "muse"}
	for _, name := range names {
		sb.WriteFile(filepath.Join(root, ".skillshare", "agents", name+".md"), "---\ntargets: ["+name+"]\n---\n# "+name)
	}
	result := sb.RunCLIInDir(root, "sync", "agents", "-p", "--json")
	result.AssertSuccess(t)
	var synced struct {
		Agents []struct{ Linked int }
	}
	if err := json.Unmarshal([]byte(result.Stdout), &synced); err != nil || len(synced.Agents) != 1 || synced.Agents[0].Linked != 1 {
		t.Fatalf("expected one linked agent: %s", result.Stdout)
	}
	for _, name := range names {
		if sb.FileExists(filepath.Join(root, ".agents", "agents", name+".md")) != (name == "muse") {
			t.Errorf("unexpected delivery of %s to muse", name)
		}
	}
	result = sb.RunCLIInDir(root, "status", "-p", "--json")
	result.AssertSuccess(t)
	var status struct {
		Agents struct {
			Targets []struct{ Expected int }
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &status); err != nil || len(status.Agents.Targets) != 1 || status.Agents.Targets[0].Expected != 1 {
		t.Fatalf("expected one agent in status: %s", result.Stdout)
	}
}

func TestSync_PendingAgentHint(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	target := filepath.Join(sb.Home, ".claude", "agents")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + filepath.Join(sb.Home, ".claude", "skills") + `
    agents:
      path: ` + target + `
      mode: copy
`)
	sb.WriteFile(filepath.Join(source, "review.md"), "# Review")
	sb.WriteFile(filepath.Join(source, "ignored.md"), "# Ignored")
	sb.WriteFile(filepath.Join(source, ".agentignore"), "ignored.md\n")
	sb.WriteFile(filepath.Join(source, "other.md"), "---\ntargets: cursor\n---\n# Other")
	sb.WriteFile(filepath.Join(source, "local.md"), "# Source")
	sb.WriteFile(filepath.Join(target, "local.md"), "# My own")

	for _, flag := range []string{"--quiet", "--json", "--dry-run", "skills"} {
		result := sb.RunCLI("sync", "-g", flag)
		result.AssertSuccess(t)
		result.AssertOutputNotContains(t, "not synced. Run skillshare sync agents")
	}
	check := func() {
		t.Helper()
		result := sb.RunCLI("sync", "-g")
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "1 agent not synced. Run skillshare sync agents -g")
	}
	check()
	if _, err := os.Lstat(filepath.Join(target, "review.md")); !os.IsNotExist(err) {
		t.Fatalf("plain sync wrote an agent: %v", err)
	}
	sb.RunCLI("sync", "agents", "-g").AssertSuccess(t)
	synced := sb.RunCLI("sync", "-g")
	synced.AssertSuccess(t)
	synced.AssertOutputNotContains(t, "not synced. Run skillshare sync agents")
	sb.WriteFile(filepath.Join(source, "review.md"), "# Updated")
	check()
}

func TestSyncProject_PendingAgentHintCountsEachAgentOnce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := setupProjectWithMultipleAgentTargets(t, sb)
	source := filepath.Join(root, ".skillshare", "agents")
	sb.WriteFile(filepath.Join(source, "both.md"), "# Both")
	// These flatten to the same name but go to different targets.
	sb.WriteFile(filepath.Join(source, "team", "guide.md"), "---\ntargets: claude\n---\n# Claude")
	sb.WriteFile(filepath.Join(source, "team__guide.md"), "---\ntargets: cursor\n---\n# Cursor")
	result := sb.RunCLIInDir(root, "sync")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "3 agents not synced. Run skillshare sync agents -p")
	for _, args := range [][]string{{"-q"}, {"--json"}, {"--all"}, {}} {
		got := sb.RunCLIInDir(root, append([]string{"sync"}, args...)...)
		got.AssertSuccess(t)
		got.AssertOutputNotContains(t, "not synced. Run skillshare sync agents")
	}
}
