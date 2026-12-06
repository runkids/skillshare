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

// pluginSyncSandbox declares one plugin package bound to claude, whose CLI the
// sandbox does not have, next to a skill so the rest of --all has work.
func pluginSyncSandbox(t *testing.T) *testutil.Sandbox {
	t.Helper()
	sb := testutil.NewSandbox(t)
	sb.CreateSkill("my-skill", map[string]string{"SKILL.md": "---\nname: my-skill\n---\n# My Skill"})
	targetPath := sb.CreateTarget("claude")
	source := filepath.Join(sb.Home, "plugin-src")
	for name, content := range map[string]string{".claude-plugin/plugin.json": `{"name":"demo","version":"1.0.0"}`, "skills/demo/SKILL.md": "---\nname: demo\ndescription: fixture\n---\nFixture"} {
		path := filepath.Join(source, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
plugins:
  version: 2
  packages:
    demo:
      source: ` + source + `
      plugin: demo
      bindings:
        claude: {}
`)
	return sb
}

func TestSyncAll_LeavesPluginsOutUnlessAsked(t *testing.T) {
	sb := pluginSyncSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("sync", "--all", "--dry-run", "--json")
	result.AssertSuccess(t)
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	if _, ok := out["plugins"]; ok {
		t.Errorf("sync --all reported plugins: %s", result.Stdout)
	}
}

func TestSyncAll_WithPluginsJSON(t *testing.T) {
	sb := pluginSyncSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("sync", "--all", "--plugins", "--json")
	result.AssertSuccess(t)
	var out struct {
		Targets int `json:"targets"`
		Plugins struct {
			Plan struct {
				Blocked        bool     `json:"blocked"`
				SkippedTargets []string `json:"skippedTargets"`
			} `json:"plan"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	// The plugin step ran after the skills: the same document carries both.
	if out.Targets != 1 || out.Plugins.Plan.Blocked || strings.Join(out.Plugins.Plan.SkippedTargets, ",") != "claude" {
		t.Errorf("unexpected plugins JSON: %s", result.Stdout)
	}
	// The JSON run applies plugins as `sync plugins` does, and logs it the same way.
	if op := lastOp(t, sb); op.Command != "plugin sync" {
		t.Errorf("last operation = %+v, want plugin sync", op)
	}
}

func TestSyncAll_WithPluginsText(t *testing.T) {
	sb := pluginSyncSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("sync", "--all", "--plugins", "--dry-run")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skipped: claude (not installed here)")
}

// Plugins wait for every earlier step: a failed extras sync leaves them alone.
func TestSyncAll_WithPluginsSkipsPluginsAfterAFailedStep(t *testing.T) {
	sb := pluginSyncSandbox(t)
	defer sb.Cleanup()
	rulesSource := filepath.Join(filepath.Dir(sb.SourcePath), "extras", "rules")
	if err := os.MkdirAll(rulesSource, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rulesSource, "coding.md"), []byte("# Coding"), 0644); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig(string(config) + `extras:
  - name: rules
    targets:
      - path: ` + filepath.Join(sb.Home, ".claude", "rules") + `
        extension: missing-ext
`)

	result := sb.RunCLI("sync", "--all", "--plugins", "--json")
	result.AssertFailure(t)
	var out map[string]json.RawMessage
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	if _, ok := out["plugins"]; ok {
		t.Errorf("plugins ran after a failed step: %s", result.Stdout)
	}
}
