package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/bundle"
	"skillshare/internal/gitenv"
	"skillshare/internal/mcp"
	"skillshare/internal/plugin"
)

func TestParsePluginUnpackOptions(t *testing.T) {
	o, err := parsePluginUnpackOptions([]string{
		"aws/agent-toolkit-for-aws",
		"--plugin", "aws-core",
		"--skills", "aws-cdk,aws-investigation",
		"--mcp", "aws-mcp",
		"--target", "claude",
		"--target", "agy",
		"--into", "aws",
		"--dry-run",
	})
	if err != nil {
		t.Fatalf("parsePluginUnpackOptions: %v", err)
	}
	if o.source != "aws/agent-toolkit-for-aws" || o.plugin != "aws-core" || o.into != "aws" || !o.dryRun {
		t.Fatalf("unexpected parsed options: %+v", o)
	}
	if !slices.Equal(o.includeSkills, []string{"aws-cdk", "aws-investigation"}) {
		t.Fatalf("includeSkills = %v", o.includeSkills)
	}
	if !slices.Equal(o.includeMCP, []string{"aws-mcp"}) {
		t.Fatalf("includeMCP = %v", o.includeMCP)
	}
	if !slices.Equal(o.mcpTargets, []string{"claude", "antigravity"}) {
		t.Fatalf("mcpTargets = %v", o.mcpTargets)
	}

	// Conflicting selection modes must fail.
	for _, bad := range [][]string{
		{},
		{"owner/repo", "--skills", "a", "--exclude-skills", "b"},
		{"owner/repo", "--skills", "a", "--all-skills"},
		{"owner/repo", "--mcp", "a", "--no-mcp"},
		{"owner/repo", "--unknown-flag"},
	} {
		if _, err := parsePluginUnpackOptions(bad); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}

func makeCLIBundleFixture(t *testing.T, mcpPin string) string {
	t.Helper()
	repo := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := gitenv.Command(args...)
		cmd.Dir = repo
		cmd.Env = append(cmd.Env,
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(rel, content string) {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "-b", "main")
	write("plugin.json", `{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "demo-bundle",
  "version": "1.0.0"
}`)
	write("mcp.json", `{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "demo-mcp": {
      "type": "stdio",
      "command": "uvx",
      "args": ["demo-mcp==`+mcpPin+`"]
    }
  }
}`)
	write("skills/alpha/SKILL.md", "---\nname: alpha\ndescription: Alpha skill\n---\nAlpha body\n")
	write("skills/beta/SKILL.md", "---\nname: beta\ndescription: Beta skill\n---\nBeta body\n")
	runGit("add", "-A")
	runGit("commit", "-m", "initial")
	return repo
}

func TestCLI_PluginUnpack_Check_Update_Remove_JSON(t *testing.T) {
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config", "skillshare")
	skillsDir := filepath.Join(cfgDir, "skills")
	stateDir := filepath.Join(home, ".local", "state", "skillshare")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("source: "+skillsDir+"\ntargets: {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("SKILLSHARE_STATE_DIR", stateDir)

	repo := makeCLIBundleFixture(t, "1.0.0")

	// 1. plugin unpack --json
	var runErr error
	out := captureStdout(t, func() {
		runErr = cmdPlugin([]string{"unpack", repo, "--skills", "alpha", "--mcp", "demo-mcp", "--target", "claude", "-g", "--json"})
	})
	if runErr != nil {
		t.Fatalf("plugin unpack failed: %v\n%s", runErr, out)
	}
	var unpackRes bundle.UnpackResult
	if err := json.Unmarshal([]byte(out), &unpackRes); err != nil {
		t.Fatalf("decode unpack json: %v\n%s", err, out)
	}
	if unpackRes.Bundle.EffectiveName() != "demo-bundle" {
		t.Fatalf("bundle name = %q, want demo-bundle", unpackRes.Bundle.EffectiveName())
	}

	// 2. skillshare check --json reports bundle up_to_date.
	out = captureStdout(t, func() {
		runErr = cmdCheck([]string{"-g", "--json"})
	})
	if runErr != nil {
		t.Fatalf("check failed: %v\n%s", runErr, out)
	}
	var chk checkOutput
	if err := json.Unmarshal([]byte(out), &chk); err != nil {
		t.Fatalf("decode check json: %v\n%s", err, out)
	}
	if len(chk.Bundles) != 1 || chk.Bundles[0].Status != "up_to_date" {
		t.Fatalf("expected 1 up_to_date bundle, got %+v", chk.Bundles)
	}

	// 3. Upstream bumps demo-mcp to 1.1.0.
	if err := os.WriteFile(filepath.Join(repo, "mcp.json"), []byte(`{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "demo-mcp": {
      "type": "stdio",
      "command": "uvx",
      "args": ["demo-mcp==1.1.0"]
    }
  }
}`), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := gitenv.Command("commit", "-am", "bump mcp")
	cmd.Dir = repo
	cmd.Env = append(cmd.Env,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	if gitOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, gitOut)
	}

	// 4. skillshare update --all -g --json updates demo-mcp to 1.1.0.
	out = captureStdout(t, func() {
		runErr = cmdUpdate([]string{"--all", "-g", "--json"})
	})
	if runErr != nil {
		t.Fatalf("update --all failed: %v\n%s", runErr, out)
	}
	var upd updateJSONOutput
	if err := json.Unmarshal([]byte(out), &upd); err != nil {
		t.Fatalf("decode update json: %v\n%s", err, out)
	}
	if len(upd.Bundles) != 1 || upd.Bundles[0].Status != "updated" {
		t.Fatalf("expected 1 updated bundle, got %+v", upd.Bundles)
	}
	mcpSrc, err := mcp.LoadSource(cfgPath)
	if err != nil {
		t.Fatalf("mcp.LoadSource: %v", err)
	}
	if !slices.Contains(mcpSrc.Servers["demo-mcp"].Args, "demo-mcp==1.1.0") {
		t.Fatalf("expected demo-mcp==1.1.0, got %v", mcpSrc.Servers["demo-mcp"].Args)
	}

	// 5. plugin remove demo-bundle -g --json removes skill and MCP server.
	out = captureStdout(t, func() {
		runErr = cmdPlugin([]string{"remove", "demo-bundle", "-g", "--json"})
	})
	if runErr != nil {
		t.Fatalf("plugin remove failed: %v\n%s", runErr, out)
	}
	if !strings.Contains(out, `"demo-bundle"`) {
		t.Fatalf("unexpected remove output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, "alpha")); !os.IsNotExist(err) {
		t.Fatalf("expected alpha skill removed")
	}
	mcpSrc, _ = mcp.LoadSource(cfgPath)
	if _, exists := mcpSrc.Servers["demo-mcp"]; exists {
		t.Fatalf("expected demo-mcp removed")
	}
}

func TestCLI_ProjectMode_NamedBundleUpdate(t *testing.T) {
	home := t.TempDir()
	projRoot := t.TempDir()
	projDir := filepath.Join(projRoot, ".skillshare")
	projSkills := filepath.Join(projDir, "skills")
	stateDir := filepath.Join(home, ".local", "state", "skillshare")
	if err := os.MkdirAll(projSkills, 0755); err != nil {
		t.Fatal(err)
	}
	projCfg := filepath.Join(projDir, "config.yaml")
	if err := os.WriteFile(projCfg, []byte("targets:\n  - claude\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("SKILLSHARE_STATE_DIR", stateDir)

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projRoot); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	repo := makeCLIBundleFixture(t, "1.0.0")
	if err := cmdPlugin([]string{"unpack", repo, "--skills", "alpha", "--mcp", "demo-mcp", "--target", "claude", "-p", "--no-tui"}); err != nil {
		t.Fatalf("project plugin unpack: %v", err)
	}

	// Bump upstream demo-mcp to 1.2.0.
	if err := os.WriteFile(filepath.Join(repo, "mcp.json"), []byte(`{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "demo-mcp": {
      "type": "stdio",
      "command": "uvx",
      "args": ["demo-mcp==1.2.0"]
    }
  }
}`), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := gitenv.Command("commit", "-am", "bump mcp 1.2.0")
	cmd.Dir = repo
	cmd.Env = append(cmd.Env,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}

	// Named project update should resolve and update demo-bundle.
	res, err := cmdUpdateProject([]string{"demo-bundle"}, projRoot)
	if err != nil {
		t.Fatalf("cmdUpdateProject(demo-bundle): %v", err)
	}
	if res == nil || len(res.bundles) != 1 || res.bundles[0].Status != "updated" {
		t.Fatalf("expected 1 updated project bundle, got %+v", res)
	}
	mcpSrc, err := mcp.LoadSource(projCfg)
	if err != nil {
		t.Fatalf("mcp.LoadSource(projCfg): %v", err)
	}
	if !slices.Contains(mcpSrc.Servers["demo-mcp"].Args, "demo-mcp==1.2.0") {
		t.Fatalf("expected demo-mcp==1.2.0 in project config, got %v", mcpSrc.Servers["demo-mcp"].Args)
	}
}

// bumpCLIBundleMCP commits a new demo-mcp pin to a makeCLIBundleFixture repo.
func bumpCLIBundleMCP(t *testing.T, repo, pin string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, "mcp.json"), []byte(`{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
  "mcpServers": {
    "demo-mcp": {
      "type": "stdio",
      "command": "uvx",
      "args": ["demo-mcp==`+pin+`"]
    }
  }
}`), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := gitenv.Command("commit", "-am", "bump mcp "+pin)
	cmd.Dir = repo
	cmd.Env = append(cmd.Env,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

// setupGlobalBundleHome points the global config at a fresh home and returns
// the config path, skills source, and state directory.
func setupGlobalBundleHome(t *testing.T, extraConfig string) (string, string, string) {
	t.Helper()
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config", "skillshare")
	skillsDir := filepath.Join(cfgDir, "skills")
	stateDir := filepath.Join(home, ".local", "state", "skillshare")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("source: "+skillsDir+"\ntargets: {}\n"+extraConfig), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("SKILLSHARE_STATE_DIR", stateDir)
	return cfgPath, skillsDir, stateDir
}

func demoMCPArgs(t *testing.T, cfgPath string) []string {
	t.Helper()
	src, err := mcp.LoadSource(cfgPath)
	if err != nil {
		t.Fatalf("mcp.LoadSource: %v", err)
	}
	return src.Servers["demo-mcp"].Args
}

// A stale --revision or a dry run of `plugin update --all` must not write
// bundles; only a real run that passed the revision check updates them.
func TestPluginUpdateAll_BundlesWaitForRevisionCheck(t *testing.T) {
	cfgPath, _, stateDir := setupGlobalBundleHome(t,
		"plugins:\n  version: 2\n  packages:\n    native:\n      source: /missing-fixture-source\n      plugin: native\n      bindings:\n        claude: {}\n")
	s := &plugin.Service{ConfigPath: cfgPath, StateDir: stateDir}
	s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
		return nil, errors.New("fixture agent unavailable")
	}

	repo := makeCLIBundleFixture(t, "1.0.0")
	if _, err := bundleServiceFromPluginService(s).Unpack(context.Background(), bundle.UnpackRequest{
		Source: repo,
		MCP:    &bundle.MCPSelection{Include: bundle.StringList{"demo-mcp"}, Targets: mcp.TargetList{"claude"}},
	}); err != nil {
		t.Fatalf("Unpack: %v", err)
	}
	bumpCLIBundleMCP(t, repo, "1.1.0")
	update := plugin.Request{Action: "update", All: true}

	var runErr error
	captureStdout(t, func() {
		runErr = executePlugin(s, pluginOptions{request: update, revision: "stale", noTUI: true})
	})
	if runErr == nil || !strings.Contains(runErr.Error(), "preview again") {
		t.Fatalf("stale revision: got %v", runErr)
	}
	if args := demoMCPArgs(t, cfgPath); !slices.Contains(args, "demo-mcp==1.0.0") {
		t.Fatalf("stale revision updated the bundle: %v", args)
	}

	out := captureStdout(t, func() {
		runErr = executePlugin(s, pluginOptions{request: update, dryRun: true, json: true, noTUI: true})
	})
	var preview struct {
		Bundles []bundle.UpdateResult `json:"bundles"`
	}
	if err := json.Unmarshal([]byte(out), &preview); err != nil || len(preview.Bundles) != 1 || preview.Bundles[0].Status != "updated" {
		t.Fatalf("dry run should preview the bundle update: %v\n%s", err, out)
	}
	if args := demoMCPArgs(t, cfgPath); !slices.Contains(args, "demo-mcp==1.0.0") {
		t.Fatalf("dry run updated the bundle: %v", args)
	}

	captureStdout(t, func() {
		runErr = executePlugin(s, pluginOptions{request: update, noTUI: true})
	})
	if args := demoMCPArgs(t, cfgPath); !slices.Contains(args, "demo-mcp==1.1.0") {
		t.Fatalf("real run did not update the bundle (err %v): %v", runErr, args)
	}
}

// An invalid bundles: entry must fail check and update instead of the bundles
// being skipped with exit 0; a config without bundles keeps succeeding.
func TestCheckAndUpdate_ReportBundleConfigErrors(t *testing.T) {
	setupGlobalBundleHome(t, "bundles:\n  - name: demo-bundle\n")
	var runErr error
	captureStdout(t, func() { runErr = cmdCheck([]string{"-g"}) })
	if runErr == nil || !strings.Contains(runErr.Error(), "bundle requires a source") {
		t.Fatalf("check: want bundle config error, got %v", runErr)
	}
	captureStdout(t, func() { runErr = cmdUpdate([]string{"--all", "-g"}) })
	if runErr == nil || !strings.Contains(runErr.Error(), "bundle requires a source") {
		t.Fatalf("update --all: want bundle config error, got %v", runErr)
	}

	setupGlobalBundleHome(t, "")
	captureStdout(t, func() { runErr = cmdCheck([]string{"-g"}) })
	if runErr != nil {
		t.Fatalf("check without bundles: %v", runErr)
	}
	captureStdout(t, func() { runErr = cmdUpdate([]string{"--all", "-g"}) })
	if runErr != nil {
		t.Fatalf("update --all without bundles: %v", runErr)
	}
}

// The same invalid bundles: entry must fail `plugin check` and
// `plugin update --all` instead of those commands skipping the bundles.
func TestPluginCheckAndUpdateAll_ReportBundleConfigErrors(t *testing.T) {
	cfgPath, _, stateDir := setupGlobalBundleHome(t, "bundles:\n  - name: demo-bundle\n")
	s := &plugin.Service{ConfigPath: cfgPath, StateDir: stateDir}
	for _, r := range []plugin.Request{{Action: "check"}, {Action: "update", All: true}} {
		var runErr error
		captureStdout(t, func() { runErr = executePlugin(s, pluginOptions{request: r, noTUI: true}) })
		if runErr == nil || !strings.Contains(runErr.Error(), "bundle requires a source") {
			t.Fatalf("plugin %s: want bundle config error, got %v", r.Action, runErr)
		}
	}
}

func TestPluginHelpListsUnpackFlags(t *testing.T) {
	out := captureStdout(t, printPluginHelp)
	for _, flag := range []string{"--no-skills", "--no-mcp", "-f, --force", "--skip-audit", "--audit-threshold"} {
		if !strings.Contains(out, flag) {
			t.Errorf("plugin help omits %s", flag)
		}
	}
}
