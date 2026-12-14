//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestSharedManifestPullAndPlainSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.SetEnv("CLAUDE_CONFIG_DIR", "")
	sb.SetEnv("CODEX_HOME", "")
	sb.SetEnv("PI_CODING_AGENT_DIR", "")
	sb.WriteConfig("git_root: extras\ntargets:\n  claude:\n    path: " + sb.CreateTarget("claude") + "\n")
	root := filepath.Join(filepath.Dir(sb.SourcePath), "extras")
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	body := `{"version":1,"extras":{"guide":{"source":"guide","targets":[{"tool":"claude","path":"rules","mode":"copy"}]}},"mcp":{"demo":{"command":"fixture-command","targets":[]}}}`
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{".skillshare.json": body, "guide/doc.md": "guide"})
	testutil.RunGit(t, sb.Root, "init", root)
	testutil.ConfigureGitUser(t, root)
	testutil.RunGit(t, root, "remote", "add", "origin", remote)
	result := sb.RunCLI("pull")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "shared review mcp demo")
	target := filepath.Join(sb.Home, ".claude", "rules", "doc.md")
	if got, err := os.ReadFile(target); err != nil || string(got) != "guide" {
		t.Fatalf("first pull missed rules: %v", err)
	}
	result = sb.RunCLIWithInput("yes\n", "shared", "review", "mcp", "demo", "-g")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "approval requires an interactive terminal")
	result = sb.RunCLI("shared", "review", "mcp", "demo", "--force", "-g")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "expected shared list or shared <publish|disable|enable|review> KIND NAME")
	sb.RunCLI("shared", "disable", "extras", "guide", "-g").AssertSuccess(t)
	sb.RunCLI("sync", "skills", "-g").AssertSuccess(t)
	sb.RunCLI("sync", "-g", "--dry-run").AssertSuccess(t)
	if !sb.FileExists(target) {
		t.Fatal("scoped or preview sync removed rules")
	}
	result = sb.RunCLI("sync", "--json", "--force", "-g")
	result.AssertSuccess(t)
	if !json.Valid([]byte(result.Stdout)) || !strings.Contains(result.Stdout, "pending review") {
		t.Fatal(result.Stdout)
	}
	if sb.FileExists(target) {
		t.Fatal("disabled rules still delivered")
	}
	sb.RunCLI("shared", "enable", "extras", "guide", "-g").AssertSuccess(t)
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if !sb.FileExists(target) {
		t.Fatal("plain sync missed rules")
	}
	cfg, err := os.ReadFile(sb.ConfigPath)
	if err != nil || strings.Contains(string(cfg), "fixture-command") {
		t.Fatal("unreviewed server applied")
	}
	if dirty := testutil.RunGit(t, root, "status", "--porcelain"); dirty != "" {
		t.Fatalf("local decisions dirtied source: %s", dirty)
	}
}
