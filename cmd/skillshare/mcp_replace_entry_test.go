package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_SyncMCP_ReplaceEntry(t *testing.T) {
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config", "skillshare")
	skillsDir := filepath.Join(cfgDir, "skills")
	stateDir := filepath.Join(home, ".local", "state", "skillshare")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Pre-populate an unmanaged antigravity mcp_config.json with an older aws-mcp entry.
	agyPath := filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if err := os.MkdirAll(filepath.Dir(agyPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agyPath, []byte(`{"mcpServers":{"aws-mcp":{"command":"uvx","args":["old-pin"]}}}`), 0644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte("source: "+skillsDir+"\ntargets: {}\nmcp:\n  servers:\n    aws-mcp:\n      transport: stdio\n      command: uvx\n      args:\n        - mcp-proxy-for-aws-cli==2.0.0\n      targets:\n        - antigravity\n"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("SKILLSHARE_STATE_DIR", stateDir)

	// Default sync mcp blocks safely on the unmanaged entry.
	if err := cmdSyncMCP([]string{"-g", "--dry-run"}); err == nil {
		t.Fatalf("expected conflict error without --replace-entry")
	}

	// Explicit --replace-entry backs up and overwrites the named entry.
	if err := cmdSyncMCP([]string{"-g", "--replace-entry", "antigravity:aws-mcp"}); err != nil {
		t.Fatalf("sync mcp --replace-entry failed: %v", err)
	}
	data, err := os.ReadFile(agyPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "mcp-proxy-for-aws-cli==2.0.0") {
		t.Fatalf("expected updated aws-mcp in antigravity config, got %s", string(data))
	}
	// Subsequent normal sync mcp succeeds with no conflicts.
	if err := cmdSyncMCP([]string{"-g", "--dry-run"}); err != nil {
		t.Fatalf("subsequent sync mcp should be clean: %v", err)
	}
}
