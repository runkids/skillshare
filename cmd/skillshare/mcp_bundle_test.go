package main

import (
	"os"
	"strings"
	"testing"

	"skillshare/internal/mcp"
)

// unpackBundleForMCPTest unpacks the demo fixture with its MCP server into an
// isolated global scope and returns the config path.
func unpackBundleForMCPTest(t *testing.T) string {
	t.Helper()
	cfgPath, _, _ := setupGlobalBundleHome(t, "")
	repo := makeCLIBundleFixture(t, "1.0.0")
	var runErr error
	out := captureStdout(t, func() {
		runErr = cmdPlugin([]string{"unpack", repo, "--skills", "alpha", "--mcp", "demo-mcp", "--target", "none", "-g", "--json"})
	})
	if runErr != nil {
		t.Fatalf("plugin unpack failed: %v\n%s", runErr, out)
	}
	return cfgPath
}

// A server an unpacked plugin bundle owns is not removed by `mcp remove`: the
// next `plugin update` would write it back. The refusal names the bundle and
// the unpack command that drops the server for good, and the config stays as it
// was. Removing the server as a bundle-owned server still works through the
// plugin commands, and an ordinary server removes as before.
func TestCLI_MCPRemove_RefusesAServerAnUnpackedPluginOwns(t *testing.T) {
	cfgPath := unpackBundleForMCPTest(t)
	before, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	var removeErr error
	out := captureStdout(t, func() {
		removeErr = cmdMCP([]string{"remove", "demo-mcp", "-g"})
	})
	if removeErr == nil {
		t.Fatalf("mcp remove accepted a server an unpacked plugin owns:\n%s", out)
	}
	for _, want := range []string{`MCP server "demo-mcp" comes from unpacked plugin bundle "demo-bundle"`, "skillshare plugin unpack <source> --name demo-bundle --skills <the skills to keep> --mcp <the servers to keep>"} {
		if !strings.Contains(removeErr.Error(), want) {
			t.Fatalf("error %q does not contain %q", removeErr, want)
		}
	}
	if after, _ := os.ReadFile(cfgPath); string(after) != string(before) {
		t.Fatalf("a refused mcp remove changed the config:\n%s", after)
	}

	// An ordinary server of the same scope removes as before.
	if err := cmdMCP([]string{"add", "extra", "-g", "--target", "none", "--", "uvx", "extra-mcp"}); err != nil {
		t.Fatalf("mcp add: %v", err)
	}
	if err := cmdMCP([]string{"remove", "extra", "-g"}); err != nil {
		t.Fatalf("mcp remove of an unowned server: %v", err)
	}

	// The bundle itself removes its server when it is told to (plugin remove).
	out = captureStdout(t, func() {
		removeErr = cmdPlugin([]string{"remove", "demo-bundle", "-g", "--json"})
	})
	if removeErr != nil {
		t.Fatalf("plugin remove failed: %v\n%s", removeErr, out)
	}
	src, err := mcp.LoadSource(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := src.Servers["demo-mcp"]; ok {
		t.Fatal("plugin remove kept the bundle's server")
	}
	listed, err := bundleServiceForProjectRoot("")
	if err != nil {
		t.Fatal(err)
	}
	if items, err := listed.List(); err != nil || len(items) != 0 {
		t.Fatalf("bundle still listed after plugin remove: %+v (%v)", items, err)
	}
}
