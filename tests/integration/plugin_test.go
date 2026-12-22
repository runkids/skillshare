//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/plugin"
	"skillshare/internal/testutil"
)

func TestPluginCLIDiscoveryAndSelection(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\nplugins:\n  packages:\n    demo:\n      bindings:\n        codex:\n          id: demo@team\n")
	root := filepath.Join(sb.Home, "fixture")
	if err := os.MkdirAll(filepath.Join(root, ".codex-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".codex-plugin/plugin.json"), []byte(`{"name":"demo","version":"1.0.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	r := sb.RunCLI("plugin", "discover", root, "--json", "-g")
	r.AssertSuccess(t)
	var d struct {
		Candidates []struct {
			Name string `json:"name"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Candidates) != 1 || d.Candidates[0].Name != "demo" {
		t.Fatal("source discovery failed")
	}
	sb.RunCLI("plugin", "disable", "demo", "--target", "codex", "--json", "-g").AssertSuccess(t)
	config := filepath.Join(sb.Home, ".config/skillshare/config.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "sync: false") {
		t.Fatalf("selection not saved: %s", data)
	}
	sb.RunCLI("plugin", "enable", "demo", "--target", "codex", "--dry-run", "--json", "-g").AssertSuccess(t)
	after, _ := os.ReadFile(config)
	if string(after) != string(data) {
		t.Fatal("preview changed configuration")
	}
	if _, err := os.Stat(filepath.Join(sb.Home, ".codex/config.toml")); !os.IsNotExist(err) {
		t.Fatal("selection created native config")
	}
	sb.RunCLI("sync", "plugins", "--help").AssertSuccess(t)
}

// Pi itself installs an npm package from pi.dev; the preview says it runs install scripts.
func TestPluginAddNpmPackageThroughPi(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	home := sb.Home
	bin := filepath.Join(home, "bin")
	agentDir := filepath.Join(home, ".pi/agent")
	fake := "#!/bin/sh\ncase \"$1\" in\n--version) echo 0.99.2 ;;\ninstall) [ \"$2\" = --help ] || printf '{\"packages\":[\"%s\"]}' \"$2\" > \"$PI_CODING_AGENT_DIR/settings.json\" ;;\nesac\n"
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "pi"), []byte(fake), 0755); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PATH": bin + ":" + os.Getenv("PATH"), "PI_CODING_AGENT_DIR": agentDir}

	r := sb.RunCLIEnv(env, "plugin", "add", "npm:demo", "--target", "pi", "--no-tui", "-g")
	r.AssertSuccess(t)
	settings, _ := os.ReadFile(filepath.Join(agentDir, "settings.json"))
	if string(settings) != `{"packages":["npm:demo"]}` {
		t.Fatalf("Pi did not install the package: %s\n%s", settings, r.Stdout+r.Stderr)
	}
	config, _ := os.ReadFile(filepath.Join(sb.Home, ".config/skillshare/config.yaml"))
	if !strings.Contains(string(config), "source: npm:demo") || strings.Contains(string(config), "id:") || strings.Contains(string(config), "pending:") {
		t.Fatalf("shared intent lost source or exported native state: %s", config)
	}
	listed := sb.RunCLIEnv(env, "plugin", "list", "--json", "-g")
	listed.AssertSuccess(t)
	var inventory plugin.Inventory
	if err := json.Unmarshal([]byte(listed.Stdout), &inventory); err != nil {
		t.Fatal(err)
	}
	if binding := inventory.Packages["demo"].Bindings["pi"]; binding.ID != "npm:demo" || binding.Pending != "" {
		t.Fatalf("local binding not recorded: %+v", binding)
	}
}

func TestPluginDiscoverShowsSeparateOMPBuild(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	root := filepath.Join(sb.Home, "fixture")
	for path, data := range map[string]string{
		".claude-plugin/marketplace.json":                `{"name":"claude-market","plugins":[{"name":"kata","source":"./plugins/claude-code"}]}`,
		".omp-plugin/marketplace.json":                   `{"name":"omp-market","plugins":[{"name":"kata","source":"./plugins/oh-my-pi"}]}`,
		"plugins/claude-code/.claude-plugin/plugin.json": `{"name":"kata","version":"0.1.0","hooks":"./hooks/hooks.json"}`,
		"plugins/oh-my-pi/package.json":                  `{"name":"kata","version":"2.0.0","omp":{"extensions":["./kata.ts"]}}`,
		"plugins/oh-my-pi/kata.ts":                       "export default function () {}",
	} {
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r := sb.RunCLI("plugin", "discover", root, "-g")
	r.AssertSuccess(t)
	var omp, claude bool
	for _, line := range strings.Split(r.Stdout, "\n") {
		if strings.Contains(line, "omp") && strings.Contains(line, "extensions") && strings.Contains(line, "plugins/oh-my-pi") && !strings.Contains(line, "hooks") && !strings.Contains(line, "claude") {
			omp = true
		}
		if strings.Contains(line, "claude") && strings.Contains(line, "hooks") && strings.Contains(line, "plugins/claude-code") && !strings.Contains(line, "omp") && !strings.Contains(line, "extensions") {
			claude = true
		}
	}
	if !omp || !claude {
		t.Fatalf("native builds were not shown separately:\n%s", r.Stdout)
	}
}

func TestPluginDiscoverNpmPointsToAdd(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\n")
	r := sb.RunCLI("plugin", "discover", "npm:demo", "--json", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "skillshare plugin add npm:demo --target pi")
}

// With --json, stdout is one JSON value even when the command fails: the error itself, or
// the plan or result that was already written, never followed by a plain-text error line.
func TestPluginJSONFailuresKeepStdoutJSON(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	// OMP takes no npm range: one could move under the copy it installed.
	sb.WriteConfig("targets: {}\nplugins:\n  version: 2\n  packages:\n    demo:\n      source: npm:demo\n      bindings:\n        omp:\n          source: npm:demo@^1.0.0\n")
	r := sb.RunCLI("plugin", "sync", "demo", "--dry-run", "--json", "-g")
	r.AssertFailure(t)
	var failure struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &failure); err != nil || !strings.Contains(failure.Error, "invalid npm declaration") {
		t.Fatalf("configuration error is not JSON: %v %q", err, r.Stdout)
	}

	sb.WriteConfig("targets: {}\nplugins:\n  version: 2\n  packages:\n    demo:\n      source: npm:demo\n      bindings:\n        pi:\n          source: npm:demo\n")
	// A named target whose CLI is missing stays blocked; an unnamed one is skipped (#1189).
	empty := filepath.Join(sb.Home, "empty-bin")
	if err := os.MkdirAll(empty, 0755); err != nil {
		t.Fatal(err)
	}
	r = sb.RunCLIEnv(map[string]string{"PATH": empty}, "plugin", "sync", "demo", "--target", "pi", "--dry-run", "--json", "-g")
	r.AssertFailure(t)
	var plan struct {
		Blocked bool `json:"blocked"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &plan); err != nil || !plan.Blocked {
		t.Fatalf("blocked plan is not the only JSON on stdout: %v %q", err, r.Stdout)
	}
	if !strings.Contains(r.Stderr, "plugin changes are blocked") {
		t.Fatalf("error not reported on stderr: %q", r.Stderr)
	}
}

// A native: binding installs from the Agent's marketplace only once approved:
// without a terminal, sync waits for --accept-native.
func TestPluginSyncInstallsADeclaredNativeIDWhenAccepted(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\nplugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        claude:\n          native: demo@claude-plugins-official\n          marketplace: anthropics/claude-plugins-official\n")
	bin := filepath.Join(sb.Home, "bin")
	state := filepath.Join(sb.Home, "claude-state")
	for _, dir := range []string{bin, state} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	fake := `#!/bin/sh
s="` + state + `"
case "$*" in
--version) echo 2.1.0 ;;
*--help*) echo "install add remove uninstall update enable disable --json --scope" ;;
"plugin list --json") cat "$s/installed" 2>/dev/null || echo '[]' ;;
"plugin marketplace list --json")
  if [ -f "$s/market" ]; then echo '[{"name":"claude-plugins-official","source":"github","repo":"anthropics/claude-plugins-official","installLocation":"/m"}]'; else echo '[]'; fi ;;
"plugin marketplace add"*) echo "$*" >> "$s/log"; touch "$s/market"; echo '{}' ;;
"plugin install"*) echo "$*" >> "$s/log"; printf '[{"id":"%s","pluginId":"%s","installed":true,"enabled":true,"enabledKnown":true,"scope":"user"}]' "$3" "$3" > "$s/installed"; echo '{}' ;;
*) echo "$*" >> "$s/log"; echo '{}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(fake), 0755); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PATH": bin + ":" + os.Getenv("PATH")}

	waiting := sb.RunCLIEnv(env, "plugin", "sync", "--no-tui", "-g")
	waiting.AssertSuccess(t)
	waiting.AssertAnyOutputContains(t, "--accept-native")
	if log, _ := os.ReadFile(filepath.Join(state, "log")); len(log) != 0 {
		t.Fatalf("sync changed Claude without approval: %s", log)
	}

	sb.RunCLIEnv(env, "plugin", "sync", "--accept-native", "--no-tui", "-g").AssertSuccess(t)
	log, _ := os.ReadFile(filepath.Join(state, "log"))
	want := "plugin marketplace add anthropics/claude-plugins-official --scope user\nplugin install demo@claude-plugins-official --scope user --json\n"
	if string(log) != want {
		t.Fatalf("native commands:\n%s\nwant:\n%s", log, want)
	}
}
