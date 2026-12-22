package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/plugin"
)

func TestPluginOptions(t *testing.T) {
	o, err := parsePluginOptions([]string{"add", "owner/repo", "--plugin", "demo", "--target", "claude", "--target", "codex", "--json", "--place"})
	if err != nil || o.request.Source != "owner/repo" || len(o.request.Targets) != 2 || !o.json || !o.request.HerdrPanel {
		t.Fatalf("%+v %v", o, err)
	}
	// add places a Herdr mod's panel when it can, unless told not to.
	if o, err := parsePluginOptions([]string{"add", "owner/repo"}); err != nil || !o.request.HerdrAuto || o.request.HerdrPanel {
		t.Fatalf("add: %+v %v", o.request, err)
	}
	if o, err := parsePluginOptions([]string{"add", "owner/repo", "--no-place"}); err != nil || o.request.HerdrAuto || o.request.HerdrPanel {
		t.Fatalf("add --no-place: %+v %v", o.request, err)
	}
	for _, args := range [][]string{{"unknown"}, {"add", "source", "--target"}, {"add", "source", "--place", "--no-place"}, {"update", "demo", "--no-place"}, {"remove", "a", "b"}, {"list", "--oops"}, {"update", "demo", "--all"}, {"update", "--name", "demo", "-a"}, {"update", "--all", "--source-ref", "main"}, {"sync", "--all"}, {"prune"}, {"prune", "--target", "claude"}, {"prune", "demo", "--target", "omp"}, {"prune", "--target", "omp", "--all"}, {"add", "source", "--accept-audit"}, {"check", "--yes"}, {"remove", "demo", "-y"}, {"remove", "demo", "--machine-local"}, {"update", "--all", "--machine-local"}} {
		if _, err := parsePluginOptions(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if p, err := parsePluginOptions([]string{"prune", "--target", "omp", "--dry-run"}); err != nil || p.request.Action != "prune" || !p.dryRun {
		t.Fatalf("prune: %+v %v", p, err)
	}
	for _, flag := range []string{"--all", "-a"} {
		u, err := parsePluginOptions([]string{"update", flag, "--target", "claude"})
		if err != nil || !u.request.All || u.request.Name != "" || len(u.request.Targets) != 1 {
			t.Fatalf("update %s: %+v %v", flag, u, err)
		}
	}
}

func TestPluginCompletionsIncludeAllFlag(t *testing.T) {
	want := map[string]string{
		"bash":       "plugin)     COMPREPLY=($(compgen -W \"add discover import unimport list inspect sync check update enable disable remove prune unpack --target --from --plugin --name --source-ref --entry --place --no-place --revision --all -a",
		"zsh":        "'--place[Require adding the Herdr mod panel to the current layout]' \\\n                        '--no-place[Install a Herdr mod without changing the layout]' \\\n                        '--revision[Preview revision]:revision:' \\\n                        '--all[Update all managed plugins (update only)]' \\\n                        '-a[Update all managed plugins (update only)]'",
		"fish":       "complete -c skillshare -n '__fish_skillshare_using_command plugin' -l place -d 'Require adding the Herdr mod panel to the current layout'\ncomplete -c skillshare -n '__fish_skillshare_using_command plugin' -l no-place",
		"powershell": "'plugin' = '--target', '--from', '--plugin', '--name', '--source-ref', '--entry', '--place', '--no-place', '--revision', '--all', '-a'",
		"nushell":    "--place\n    --no-place\n    --revision: string\n    --all(-a)",
	}
	for shell, snippet := range want {
		if !strings.Contains(shells[shell].script, snippet) {
			t.Fatalf("%s completion does not advertise plugin --all/-a", shell)
		}
	}
	prune := map[string]string{
		"bash":       "enable disable remove prune unpack --target",
		"zsh":        "(add discover import unimport list inspect sync check update enable disable remove prune unpack)",
		"fish":       "-a 'add discover import unimport list inspect sync check update enable disable remove prune unpack'",
		"powershell": "@{ Name = 'prune'; Desc = 'Plugin prune' }",
		"nushell":    "[add discover import unimport list inspect sync check update enable disable remove prune unpack]",
	}
	for shell, snippet := range prune {
		if !strings.Contains(shells[shell].script, snippet) {
			t.Fatalf("%s completion does not list plugin prune", shell)
		}
	}
}

func TestPluginAntigravityAlias(t *testing.T) {
	o, err := parsePluginOptions([]string{"add", "./demo", "--target", "agy", "--no-tui"})
	if err != nil || o.request.Targets[0] != "antigravity" {
		t.Fatalf("alias: %+v %v", o, err)
	}
}

func TestPluginWizardRefreshesEarlierAddDiscovery(t *testing.T) {
	home, source := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, ".pi/agent"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local/share"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local/state"))
	if err := os.MkdirAll(filepath.Join(source, "extensions"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "extensions/demo.ts"), []byte("export default () => {}"), 0644); err != nil {
		t.Fatal(err)
	}
	manifest := func(version string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(source, "package.json"), []byte(`{"name":"demo","version":"`+version+`","keywords":["pi-package"]}`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	manifest("1.0.0")
	s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
		return nil, errors.New("native CLI unavailable")
	}
	// This is the earlier manager action's discovery scope. A wizard must start
	// its own action, even when its source was already observed in this session.
	_ = s.WithDiscoveryCache(func() error {
		if _, err := s.Preview(context.Background(), plugin.Request{Action: "add", Source: source}); err != nil {
			t.Fatal(err)
		}
		manifest("2.0.0")
		request := plugin.Request{Action: "add", Source: source, Plugin: "demo", Targets: []string{"pi"}}
		output := captureStdout(t, func() {
			err := pluginWizard(s, pluginOptions{request: request, noTUI: true})
			if err == nil || !strings.Contains(err.Error(), "blocked") {
				t.Fatalf("expected unavailable native CLI to stop before confirmation: %v", err)
			}
		})
		fresh, err := s.Preview(context.Background(), request)
		if err != nil || len(fresh.Changes) != 1 || fresh.Changes[0].Binding.Version != "2.0.0" || !strings.Contains(output, fresh.Revision) {
			t.Fatalf("wizard reused the earlier add discovery: %+v %v output=%s", fresh, err, output)
		}
		return nil
	})
	for _, path := range []string{s.ConfigPath, s.StateDir} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("read-only blocked action wrote %s: %v", path, err)
		}
	}
}

func TestPluginUnimportOptions(t *testing.T) {
	o, err := parsePluginOptions([]string{"unimport", "review", "--target", "claude", "--dry-run", "--json"})
	if err != nil || o.request.Action != "unimport" || o.request.Name != "review" || len(o.request.Targets) != 1 || o.request.Targets[0] != "claude" || !o.dryRun || !o.json {
		t.Fatalf("unimport options: %+v %v", o, err)
	}
	for name, shell := range shells {
		if !strings.Contains(shell.script, "unimport") {
			t.Errorf("%s omits unimport", name)
		}
	}
}

func TestPluginRetainedImportListAndDoctor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		switch strings.Join(args, " ") {
		case "plugin list --json":
			return []byte(`[{"id":"demo@team","name":"demo","scope":"user","installed":true}]`), nil
		case "plugin marketplace list --json":
			return []byte(`[]`), nil
		default:
			return []byte("--json --scope"), nil
		}
	}
	raw := "plugins:\n  version: 2\n  packages:\n    review:\n      source: https://fixture.invalid/demo.git\n      plugin: demo\n      bindings:\n        claude: {}\n"
	if err := os.WriteFile(s.ConfigPath, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	req := plugin.Request{Action: "import", Name: "review", From: "claude", Plugin: "demo@team"}
	p, err := s.Preview(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(context.Background(), req, p.Revision); err != nil {
		t.Fatal(err)
	}
	raw = strings.Replace(raw, "      plugin: demo", "      source_ref: next\n      plugin: demo", 1)
	if err := os.WriteFile(s.ConfigPath, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	output := captureStdout(t, func() {
		if err := executePlugin(s, pluginOptions{request: plugin.Request{Action: "list"}, noTUI: true}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(output, "local import retained") {
		t.Errorf("list hid retained import: %s", output)
	}
	result := &doctorResult{}
	captureStdout(t, func() { checkPluginPackages(s, result) })
	if len(result.checks) != 1 || result.checks[0].Status != "warning" {
		t.Fatalf("doctor claimed in sync: %+v", result.checks)
	}
}

func TestPluginUpdateAllDryRunReportsFailures(t *testing.T) {
	for _, jsonOutput := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "json"}[jsonOutput], func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
			raw := "plugins:\n  version: 2\n  packages:\n    demo:\n      source: /missing-fixture-source\n      plugin: demo\n      bindings:\n        claude: {}\n"
			if err := os.WriteFile(s.ConfigPath, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}
			s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
				return nil, errors.New("fixture agent unavailable")
			}
			var runErr error
			output := captureStdout(t, func() {
				runErr = executePlugin(s, pluginOptions{request: plugin.Request{Action: "update", All: true}, dryRun: true, json: jsonOutput, noTUI: true})
			})
			if runErr == nil {
				t.Fatal("failed dry run returned success")
			}
			if jsonOutput {
				var plan plugin.Plan
				if err := json.Unmarshal([]byte(output), &plan); err != nil || len(plan.Changes) != 1 || !plan.Changes[0].Failed {
					t.Fatalf("bad JSON preview: %s %v", output, err)
				}
			} else if !strings.Contains(output, "· failed") || !strings.Contains(output, "demo") {
				t.Fatalf("missing failure: %s", output)
			}
		})
	}
}

func TestPluginUpdateAllDryRunReportsOMPFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{"PI_CONFIG_DIR", "PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE"} {
		t.Setenv(key, "")
	}
	source := filepath.Join(home, "source")
	if err := os.MkdirAll(filepath.Join(source, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, ".claude-plugin", "plugin.json"), []byte(`{"name":"demo","version":"1.0.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(source, "skills", "demo"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "skills", "demo", "SKILL.md"), []byte("---\nname: demo\ndescription: fixture\n---\nFixture"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	raw := "plugins:\n  version: 2\n  packages:\n    demo:\n      source: " + source + "\n      plugin: demo\n      bindings:\n        omp: {}\n"
	if err := os.WriteFile(s.ConfigPath, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
		return nil, errors.New("fixture OMP unavailable")
	}
	var runErr error
	output := captureStdout(t, func() {
		runErr = executePlugin(s, pluginOptions{request: plugin.Request{Action: "update", All: true}, dryRun: true, json: true, noTUI: true})
	})
	var plan plugin.Plan
	if err := json.Unmarshal([]byte(output), &plan); runErr == nil || err != nil || len(plan.Changes) != 1 || plan.Changes[0].Target != "omp" || !plan.Changes[0].Failed || !strings.Contains(plan.Changes[0].Message, "OMP") {
		t.Fatalf("OMP dry-run failure missing: %s error=%v json=%v", output, runErr, err)
	}
}

func TestPluginTargetCompletionsIncludeHerdr(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		if !strings.Contains(shells[shell].script, "herdr-app") {
			t.Errorf("%s omits Herdr app", shell)
		}
	}
	script := shells["powershell"].script
	condition := "if ($cmd -eq 'plugin' -and $previousIndex -ge 0 -and $elements[$previousIndex] -eq '--target')"
	if strings.Count(script, condition) != 1 {
		t.Fatal("PowerShell plugin target completion branch missing or duplicated")
	}
	shadow := "if ($cmd -eq 'plugin' -and $previousIndex -ge 0 -and $elements[$previousIndex] -in @('--target', '--from'))"
	if strings.Contains(script, shadow) {
		t.Fatal("PowerShell plugin target completion is shadowed by the combined branch")
	}
}

// Issue #1189: a shared config binds packages to Agents whose CLI is not installed on
// every machine; sync previews the rest and names each skipped Agent once.
func TestPluginSyncDryRunSkipsAgentWithoutCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	source := filepath.Join(home, "source")
	for name, content := range map[string]string{".claude-plugin/plugin.json": `{"name":"demo","version":"1.0.0"}`, "skills/demo/SKILL.md": "---\nname: demo\ndescription: fixture\n---\nFixture"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(source, name)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	raw := "plugins:\n  version: 2\n  packages:\n    demo:\n      source: " + source + "\n      plugin: demo\n      bindings:\n        claude: {}\n    other:\n      source: " + source + "\n      plugin: demo\n      bindings:\n        omp: {}\n"
	if err := os.WriteFile(s.ConfigPath, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	s.Run = func(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
		switch command := strings.Join(args, " "); {
		case bin == "omp":
			return nil, plugin.ErrCLIMissing
		case command == "--version":
			return []byte("test"), nil
		case strings.Contains(command, "--help"):
			return []byte("install add remove uninstall update enable disable --json --scope"), nil
		case command == "plugin list --json", command == "plugin marketplace list --json":
			return []byte(`[]`), nil
		}
		return []byte(`{}`), nil
	}
	for _, jsonOutput := range []bool{false, true} {
		var runErr error
		output := captureStdout(t, func() {
			runErr = executePlugin(s, pluginOptions{request: plugin.Request{Action: "sync"}, dryRun: true, json: jsonOutput, noTUI: true})
		})
		if runErr != nil {
			t.Fatalf("json=%t: %v\n%s", jsonOutput, runErr, output)
		}
		if jsonOutput {
			var plan plugin.Plan
			if err := json.Unmarshal([]byte(output), &plan); err != nil || plan.Blocked || len(plan.SkippedTargets) != 1 || plan.SkippedTargets[0] != "omp" {
				t.Fatalf("bad JSON preview: %s %v", output, err)
			}
		} else if strings.Count(output, "skipped: omp (not installed here)") != 1 || !strings.Contains(output, "claude · install") || strings.Contains(output, "blocked") {
			t.Fatalf("bad preview: %s", output)
		}
	}
}

func TestT3PluginOutput(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("T3CODE_HOME", home)
	s := &plugin.Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	root := filepath.Join(home, "roam-chat-context")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("setup"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"discover", "add"} {
		o, err := parsePluginOptions([]string{action, root, "--target", "t3", "--dry-run"})
		if err != nil {
			t.Fatal(err)
		}
		run := func() string {
			return captureStdout(t, func() {
				if err := executePlugin(s, o); err != nil {
					t.Fatal(err)
				}
			})
		}
		output := run()
		for _, part := range []string{"roam-chat-context", "unknown · No verified desktop requirement", "saved frontend", "Trust and Use", "Restore Bundled Frontend", root} {
			if !strings.Contains(output, part) {
				t.Fatalf("missing %s in %s", part, output)
			}
		}
		o.json = true
		raw := run()
		var out struct {
			Frontend *plugin.T3Frontend
			Changes  []plugin.Change
		}
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatal(err)
		}
		if action == "add" {
			if len(out.Changes) != 1 || out.Changes[0].Target != "t3" {
				t.Fatal(raw)
			}
			out.Frontend = out.Changes[0].Frontend
		}
		if out.Frontend == nil || out.Frontend.Compatibility != "unknown" || out.Frontend.Setup != root || out.Frontend.Desktop.Saved != "unknown" {
			t.Fatal(raw)
		}
	}
}
