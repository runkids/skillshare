//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestTargetAliasInit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("init", "--no-copy", "--targets", "mistral-vibe,claude-code,gemini-cli,claude", "-g").AssertSuccess(t)
	data := sb.ReadFile(sb.ConfigPath)
	for _, name := range []string{"vibe", "claude", "gemini"} {
		if !strings.Contains(data, name+":") {
			t.Errorf("missing target %s in %s", name, data)
		}
	}
}

func TestTargetAliasCommands(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + filepath.Join(sb.Home, ".claude", "skills") + "\n")
	sb.CreateSkill("example", map[string]string{"SKILL.md": "# Example"})
	for _, args := range [][]string{
		{"target", "claude-code"}, {"diff", "claude-code"}, {"backup", "claude-code", "--dry-run"},
		{"collect", "claude-code", "--dry-run"}, {"analyze", "claude-code", "--json"},
		{"mcp", "add", "docs", "--url", "https://example.com/mcp", "--target", "claude-code"},
	} {
		t.Run(args[0], func(t *testing.T) {
			sb.RunCLI(append(args, "-g")...).AssertSuccess(t)
		})
	}
}

func TestTargetAliasProject(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("codex")
	sb.RunCLIInDir(root, "target", "add", "claude-code", "-p").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml")), "claude-code") {
		t.Error("project saved alias")
	}
	sb.RunCLIInDir(root, "target", "add", "claude", "-p").AssertFailure(t)
	sb.RunCLIInDir(root, "target", "claude-code", "-p").AssertSuccess(t)
}

func TestTargetAliasLegacyProject(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude-code")
	sb.RunCLIInDir(root, "target", "claude", "-p").AssertSuccess(t)
	sb.RunCLIInDir(root, "target", "add", "claude", "-p").AssertFailure(t)
}

func TestTargetAliasDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	if err := os.MkdirAll(filepath.Join(sb.Home, ".claude", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("init", "--discover", "--select", "claude-code").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(sb.ConfigPath), "claude:") {
		t.Error("discover did not add claude")
	}
}
