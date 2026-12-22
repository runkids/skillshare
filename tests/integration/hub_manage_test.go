//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestHubAdd_Basic(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("hub", "add", "https://example.com/hub.json", "--label", "test")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Added hub")
	result.AssertAnyOutputContains(t, "test")
	// First add should auto-set default
	result.AssertAnyOutputContains(t, "default")
}

func TestHubAdd_DeriveLabel(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("hub", "add", "https://internal.corp/skills/team-hub.json")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "team-hub")
}

func TestHubList_Empty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("hub", "list")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No saved hubs")
}

func TestHubList_ShowsHubs(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\nhub:\n  default: alpha\n  hubs:\n    - label: alpha\n      url: https://a.com/hub.json\n    - label: beta\n      url: https://b.com/hub.json\n")

	result := sb.RunCLI("hub", "list")
	result.AssertSuccess(t)
	combined := result.Stdout + result.Stderr
	if !strings.Contains(combined, "https://a.com/hub.json · default") {
		t.Errorf("expected alpha marked as default in output, got:\n%s", combined)
	}
	result.AssertAnyOutputContains(t, "alpha")
	result.AssertAnyOutputContains(t, "beta")
}

func TestHubRemove_Basic(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\nhub:\n  default: test\n  hubs:\n    - label: test\n      url: https://example.com/hub.json\n")

	result := sb.RunCLI("hub", "remove", "test")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Removed")

	// List should be empty now
	result = sb.RunCLI("hub", "list")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No saved hubs")
}

func TestHubDefault_Show(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\nhub:\n  default: team\n  hubs:\n    - label: team\n      url: https://example.com/hub.json\n")

	result := sb.RunCLI("hub", "default")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "team")
	result.AssertAnyOutputContains(t, "https://example.com/hub.json")
}

func TestHubDefault_Set(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\nhub:\n  hubs:\n    - label: alpha\n      url: https://a.com/hub.json\n    - label: beta\n      url: https://b.com/hub.json\n")

	result := sb.RunCLI("hub", "default", "beta")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "beta")

	// Verify it's set
	result = sb.RunCLI("hub", "default")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "beta")
}

func TestHubDefault_Reset(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\nhub:\n  default: team\n  hubs:\n    - label: team\n      url: https://example.com/hub.json\n")

	result := sb.RunCLI("hub", "default", "--reset")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "cleared")

	// Verify cleared
	result = sb.RunCLI("hub", "default")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No default")
}

func TestHubDefault_NotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("hub", "default", "nonexistent")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestHub_HelpShowsSubcommands(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("hub", "help")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "add")
	result.AssertAnyOutputContains(t, "list")
	result.AssertAnyOutputContains(t, "remove")
	result.AssertAnyOutputContains(t, "default")
	result.AssertAnyOutputContains(t, "index")
}

func TestHubAdd_GlobalRelativePathResolvesToAbsolute(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	dirA := filepath.Join(sb.Home, "dir-a")
	dirB := filepath.Join(sb.Home, "dir-b")
	dirC := filepath.Join(sb.Home, "dir-c")
	for _, d := range []string{dirA, dirB, dirC} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	sb.WriteFile(filepath.Join(dirA, "catalog.json"), `{"schemaVersion":1,"skills":[{"name":"alpha","description":"alpha skill","source":"example/alpha"}]}`)
	sb.WriteFile(filepath.Join(dirB, "catalog.json"), `{"schemaVersion":1,"skills":[{"name":"beta","description":"beta skill","source":"example/beta"}]}`)

	addRes := sb.RunCLIInDir(dirA, "hub", "add", "./catalog.json", "-g", "-l", "team")
	addRes.AssertSuccess(t)
	addRes.AssertAnyOutputContains(t, filepath.Join(dirA, "catalog.json"))

	// Searching from dirA, dirB (which has a different catalog.json), and dirC
	// (which has none) must all return alpha.
	for _, dir := range []string{dirA, dirB, dirC} {
		res := sb.RunCLIInDir(dir, "search", "", "--hub", "team", "-g", "--json")
		res.AssertSuccess(t)
		res.AssertOutputContains(t, `"alpha"`)
		res.AssertOutputNotContains(t, `"beta"`)
	}

	// Project hub should keep relative paths untouched.
	projDir := filepath.Join(sb.Home, "proj")
	sb.WriteFile(filepath.Join(projDir, ".skillshare", "config.yaml"), "targets: []\n")
	projAdd := sb.RunCLIInDir(projDir, "hub", "add", "./catalog.json", "-p", "-l", "local")
	projAdd.AssertSuccess(t)
	projCfg, err := os.ReadFile(filepath.Join(projDir, ".skillshare", "config.yaml"))
	if err != nil {
		t.Fatalf("read project config: %v", err)
	}
	if !strings.Contains(string(projCfg), "./catalog.json") {
		t.Fatalf("expected project hub URL to stay relative, got:\n%s", string(projCfg))
	}
}

