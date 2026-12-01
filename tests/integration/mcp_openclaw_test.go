//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestMCPOpenClawImportAndSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	state := filepath.Join(sb.Home, "openclaw-state")
	if err := os.MkdirAll(state, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(state, "openclaw.json")
	before := `{
  // personal settings
  "gateway": {"port": 18789},
  "mcp": {
    "servers": {
      "docs": {"url": "https://example.com/mcp", "transport": "streamable-http", "toolFilter": {"exclude": ["delete_*"]}, "requestTimeoutMs": 120000},
      "personal": {"command": "mine"}
    }
  }
}
`
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"OPENCLAW_STATE_DIR": state}
	sb.RunCLIEnv(env, "mcp", "import", "--from", "openclaw", "docs", "--target", "claude", "--target", "openclaw", "-g").AssertSuccess(t)
	sb.RunCLIEnv(env, "sync", "mcp", "--dry-run", "-g").AssertSuccess(t)
	if sb.ReadFile(path) != before {
		t.Fatal("preview rewrote native config")
	}
	sb.RunCLIEnv(env, "sync", "mcp", "-g").AssertSuccess(t)
	written := sb.ReadFile(path)
	for _, want := range []string{`"transport": "streamable-http"`, `"delete_*"`, `"requestTimeoutMs": 120000`, "// personal settings", `"port": 18789`, `"personal": {"command": "mine"}`} {
		if !strings.Contains(written, want) {
			t.Fatalf("missing %s:\n%s", want, written)
		}
	}
	if !strings.Contains(sb.ReadFile(filepath.Join(sb.Home, ".claude.json")), "https://example.com/mcp") {
		t.Fatal("server not shared with Claude Code")
	}
	sb.RunCLIEnv(env, "mcp", "remove", "docs", "--sync", "-g").AssertSuccess(t)
	after := sb.ReadFile(path)
	if strings.Contains(after, "example.com/mcp") || !strings.Contains(after, `"personal": {"command": "mine"}`) || !strings.Contains(after, "// personal settings") {
		t.Fatalf("removal did not preserve unmanaged config: %s", after)
	}
	if _, err := os.Stat(filepath.Join(sb.Home, ".openclaw", "openclaw.json")); !os.IsNotExist(err) {
		t.Fatal("OPENCLAW_STATE_DIR wrote the default config")
	}
}
