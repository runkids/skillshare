//go:build linux && !online

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestPluginAddPickerFitsRequestedTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	// Cursor installs without a CLI, so the preview does not depend on what this machine has.
	if err := os.MkdirAll(filepath.Join(sb.Home, ".cursor"), 0o755); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(sb.Home, "market")
	// for-codex is discovered first, and only for-cursor fits Cursor.
	for path, content := range map[string]string{
		".agents/plugins/marketplace.json":     `{"name":"market","plugins":[{"name":"for-codex","source":{"source":"local","path":"./plugins/x"}}]}`,
		".cursor-plugin/marketplace.json":      `{"name":"market","plugins":[{"name":"for-cursor","source":"./plugins/c"}]}`,
		"plugins/x/.codex-plugin/plugin.json":  `{"name":"for-codex","version":"1.0.0"}`,
		"plugins/c/.cursor-plugin/plugin.json": `{"name":"for-cursor","version":"1.0.0"}`,
	} {
		sb.WriteFile(filepath.Join(root, filepath.FromSlash(path)), content)
	}
	enter, esc := auditTTYStep{"Choose a plugin", ttyAnswer("\r")}, auditTTYStep{"Apply these changes?", ttyAnswer("\x1b")}
	pick := func(steps []auditTTYStep, args ...string) *testutil.Result {
		return runAuditTTY(t, sb, sb.Home, append([]string{"plugin", "add", root, "-g"}, args...), steps)
	}

	fits := pick([]auditTTYStep{enter, esc}, "--plugin", "nope", "--target", "cursor")
	fits.AssertAnyOutputContains(t, `plugin "nope" not found in source`)
	fits.AssertAnyOutputContains(t, "for-cursor  cursor")
	fits.AssertOutputNotContains(t, "for-codex")

	none := pick([]auditTTYStep{enter}, "--target", "opencode")
	none.AssertAnyOutputContains(t, "no plugin in this source supports opencode")
	none.AssertAnyOutputContains(t, "for-codex  opencode")

	unknown := pick(nil, "--target", "claud")
	unknown.AssertAnyOutputContains(t, `unsupported plugin target "claud"`)
	unknown.AssertOutputNotContains(t, "Choose a plugin")

	// --place needs Herdr app as the only target, which the picker asks for later.
	pick([]auditTTYStep{{"Choose a plugin", ttyAnswer("\x1b")}}, "--place")
}

func TestPluginUnpackPickerListsAvailable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	root := filepath.Join(sb.Home, "bundle")
	sb.WriteFile(filepath.Join(root, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"demo","version":"1.0.0"}`)
	sb.WriteFile(filepath.Join(root, "skills", "one", "SKILL.md"), "---\nname: one\ndescription: x\n---\n")

	wrong := runAuditTTY(t, sb, sb.Home, []string{"plugin", "unpack", root, "--plugin", "nope", "-g"}, nil)
	wrong.AssertAnyOutputContains(t, `plugin "nope" not found in source (available: demo)`)
}
