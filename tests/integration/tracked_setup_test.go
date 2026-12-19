//go:build !online && !windows

package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestTrackedSetupLifecycle(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + sb.Home + "/.claude/skills\n  codex:\n    path: " + sb.Home + "/.codex/skills\n")
	repo := filepath.Join(sb.Root, "editor")
	write := func(rel, body string) {
		t.Helper()
		path := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("SKILL.md", "---\nname: editor\ndescription: Example\n---\n# Editor")
	write("agents/codex/editor.toml", "name = 'editor'")
	write("agents/codex/ignore.md", "Wrong format")
	write("agents/claude/editor.md", "Claude")
	write("agents/opencode/editor.md", "OpenCode")
	write("hooks/hooks.json", `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"node \"${PLUGIN_ROOT}/hooks/check.js\"","timeout":60}]}]}}`)
	write("hooks/check.js", "throw Error('do not execute')")
	initGitRepo(t, repo)
	install := func(flags ...string) *testutil.Result {
		return sb.RunCLI(append([]string{"install", "file://" + repo, "--track", "--name", "editor", "-g", "--json", "--with-setup"}, flags...)...)
	}
	preview := func() string {
		t.Helper()
		result := install("--dry-run")
		result.AssertSuccess(t)
		var out struct{ Setup struct{ Revision string } }
		if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil || out.Setup.Revision == "" {
			t.Fatalf("missing review: %s %v", result.Stdout, err)
		}
		return out.Setup.Revision
	}
	rev := preview()
	missing := func(path string) {
		t.Helper()
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected file %s: %v", path, err)
		}
	}
	missing(filepath.Join(sb.SourcePath, "_editor"))
	install("--accept-setup=stale").AssertFailure(t)
	missing(filepath.Join(sb.SourcePath, "_editor"))
	install("--accept-setup=" + rev).AssertSuccess(t)
	syncAll := func() { sb.RunCLI("sync", "--all", "-g").AssertSuccess(t) }
	syncAll()
	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(sb.Home, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if read(".claude/agents/editor.md") != "Claude" {
		t.Fatal("wrong host variant")
	}
	missing(filepath.Join(sb.Home, ".codex/agents/ignore.md"))
	first := read(".codex/hooks.json")
	if !strings.Contains(first, "tracked-hooks") {
		t.Fatal(first)
	}
	write("hooks/check.js", "// changed")
	write("agents/codex/new.toml", "name = 'new'")
	for _, args := range [][]string{{"add", "agents", "hooks"}, {"commit", "-m", "new setup"}} {
		c := exec.Command("git", args...)
		c.Dir = repo
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	update := sb.RunCLI("update", "_editor", "-g")
	update.AssertSuccess(t)
	update.AssertAnyOutputContains(t, "reviewed snapshot")
	applied := sb.RunCLI("sync", "--all", "-g")
	applied.AssertSuccess(t)
	applied.AssertAnyOutputContains(t, "reviewed snapshot")
	sb.RunCLI("status", "-g", "--json").AssertOutputContains(t, "setup_warnings")
	sb.RunCLI("check", "-g", "--json").AssertOutputContains(t, "reviewed snapshot")
	if read(".codex/agents/new.toml") != "name = 'new'" || read(".codex/hooks.json") != first {
		t.Fatal("agent update must leave reviewed hooks intact")
	}
	install("--accept-setup=" + rev).AssertFailure(t)
	install("--accept-setup=" + preview()).AssertSuccess(t)
	syncAll()
	if read(".codex/hooks.json") == first {
		t.Fatal("review did not advance the snapshot")
	}
	sb.RunCLI("uninstall", "_editor", "--force", "-g").AssertSuccess(t)
	sb.RunCLI("sync", "hooks", "-g").AssertSuccess(t)
	missing(filepath.Join(sb.Home, ".codex/agents/new.toml"))
	missing(filepath.Join(sb.Home, ".codex/hooks.json"))
}
