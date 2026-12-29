//go:build !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

const removedAccountConfig = `targets:
  work:
    agent: claude
    config_dir: ~/.claude-work
`

func TestRemovedAccountMCP(t *testing.T) {
	for _, action := range []string{"remove", "edit"} {
		t.Run(action, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig(removedAccountConfig + `mcp:
  servers:
    docs: {command: echo, targets: [work]}
    keep: {command: echo, targets: [cursor]}
`)
			sb.RunCLI("target", "remove", "work", "-g").AssertSuccess(t)
			sb.RunCLI("sync", "mcp", "-g", "--dry-run").AssertFailure(t)
			args := []string{"mcp", action, "docs", "-g", "--json"}
			if action == "edit" {
				args = append(args, "--target", "cursor")
			}
			sb.RunCLI(append(args, "--dry-run")...).AssertSuccess(t)
			sb.RunCLI(args...).AssertSuccess(t)
			r := sb.RunCLI("mcp", "list", "-g", "--json")
			r.AssertSuccess(t)
			r.AssertOutputContains(t, "keep")
			if strings.Contains(r.Stdout, "docs") != (action == "edit") {
				t.Fatal(r.Stdout)
			}
		})
	}
}

func TestRemovedAccountPlugin(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(removedAccountConfig + `plugins:
  version: 2
  packages:
    review:
      bindings:
        work: {imported: true}
        claude: {imported: true}
`)
	for _, args := range [][]string{{"target", "remove", "work", "-g", "--dry-run"}, {"target", "remove", "work", "-g"}} {
		r := sb.RunCLI(args...)
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, "plugins.packages.review")
	}
	sb.RunCLI("plugin", "remove", "review", "--target", "typo", "-g", "--json").AssertFailure(t)
	args := []string{"plugin", "remove", "review", "--target", "work", "-g", "--json"}
	sb.RunCLI(append(args, "--dry-run")...).AssertSuccess(t)
	sb.RunCLI(args...).AssertSuccess(t)
	data := sb.ReadFile(filepath.Join(sb.Home, ".config", "skillshare", "config.yaml"))
	if strings.Contains(data, "work:") || !strings.Contains(data, "claude:") {
		t.Fatal(data)
	}
	sb.RunCLI("plugin", "list", "-g", "--json").AssertSuccess(t)
}

func TestRemovedAccountSeveralServers(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(removedAccountConfig + `mcp:
  servers:
    docs: {command: echo, targets: [work]}
    second: {command: echo, targets: [work]}
`)
	sb.RunCLI("target", "remove", "work", "-g").AssertSuccess(t)
	sb.RunCLI("mcp", "edit", "docs", "--target", "typo", "-g", "--json").AssertFailure(t)
	sb.RunCLI("mcp", "remove", "docs", "--sync", "-g", "--json").AssertFailure(t)
	preview := sb.RunCLI("mcp", "remove", "docs", "--dry-run", "-g", "--json")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, `"saveOnly":true`)
	preview.AssertOutputContains(t, `"blocked":true`)
	sb.RunCLI("mcp", "remove", "docs", "--revision", "stale", "-g", "--json").AssertFailure(t)
	sb.RunCLI("mcp", "remove", "docs", "-g", "--json").AssertSuccess(t)
	sb.RunCLI("mcp", "edit", "second", "--target", "cursor", "-g", "--json").AssertSuccess(t)
	sb.RunCLI("mcp", "list", "-g", "--json").AssertSuccess(t)
}
