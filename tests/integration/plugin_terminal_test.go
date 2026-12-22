//go:build (darwin || linux) && !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/testutil"
)

func TestPluginNamedTargetCancel(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	root := filepath.Join(sb.Home, "fixture")
	const manifest = `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"demo","version":"1.0.0","description":"Demo"}`
	sb.WriteFile(filepath.Join(root, "plugin.json"), manifest)
	sb.WriteFile(filepath.Join(root, ".cursor-plugin/plugin.json"), manifest)
	const skill = "skills/alpha/SKILL.md"
	const original = "---\nname: alpha\ndescription: Alpha skill\n---\nAlpha body\n"
	sb.WriteFile(filepath.Join(root, skill), original)
	sb.RunCLI("plugin", "add", root, "--target", "cursor", "--json", "-g").AssertSuccess(t)
	sb.RunCLI("plugin", "unpack", root, "--all-skills", "--no-mcp", "--json", "-g").AssertSuccess(t)
	sb.WriteFile(filepath.Join(root, skill), original+"Updated\n")

	for _, action := range []string{"update", "remove"} {
		const prompt = "Apply these changes?"
		out, elapsed := runInTerminalOn(t, sb, prompt, "\x1b", map[string]string{"SKILLSHARE_THEME": "dark"}, "plugin", action, "demo", "--target", "cursor", "-g")
		if !strings.Contains(out, prompt) || elapsed >= 20*time.Second {
			t.Fatalf("%s did not confirm and exit on Esc: %q", action, out)
		}
		for _, path := range []string{filepath.Join(sb.Home, ".cursor/plugins/local/demo", skill), filepath.Join(sb.SourcePath, "alpha/SKILL.md")} {
			if got := sb.ReadFile(path); got != original {
				t.Errorf("%s changed %s: %q", action, path, got)
			}
		}
	}
}
