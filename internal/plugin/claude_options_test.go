package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"skillshare/internal/hooks"
)

const optionsSchema = `{"pluginId":"demo","schema":{
 "refGuard":{"type":"boolean","title":"R","description":"d","default":true},
 "limit":{"type":"number","title":"L","description":"d","max":10},
 "mode":{"type":"string","title":"M","description":"d","options":["a","b"],"default":"a"},
 "token":{"type":"string","title":"T","description":"d","sensitive":true}}}`

// optionsService is a Claude Code that installs anything, answers configure --json with
// optionsSchema, and keeps its user settings in a temporary CLAUDE_CONFIG_DIR.
func optionsService(t *testing.T, version string) (*Service, string, *[]string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	// Claude Code creates its config directory when it installs a plugin.
	claudeDir := filepath.Join(home, "claude")
	if err := os.MkdirAll(claudeDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	installed := []Installed{}
	calls := []string{}
	// Inventory asks every Agent at once.
	var mu sync.Mutex
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state"), Run: func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		joined := strings.Join(args, " ")
		calls = append(calls, joined)
		switch {
		case joined == "--version":
			return []byte(version), nil
		case strings.Contains(joined, "--help"):
			return []byte("install add remove uninstall update enable disable --json --scope"), nil
		case joined == "plugin list --json":
			return json.Marshal(installed)
		case joined == "plugin marketplace list --json":
			return []byte(`[]`), nil
		case strings.HasPrefix(joined, "plugin configure "):
			return []byte(optionsSchema), nil
		}
		if len(args) > 2 && args[1] == "install" {
			installed = append(installed, Installed{ID: args[2], PluginID: args[2], Installed: true, Enabled: true, Scope: "user"})
		}
		if len(args) > 2 && args[1] == "uninstall" {
			installed = slices.DeleteFunc(installed, func(i Installed) bool { return i.ID == args[2] })
		}
		return []byte(`{}`), nil
	}}
	return s, filepath.Join(claudeDir, "settings.json"), &calls
}

func writeOptionsConfig(t *testing.T, s *Service, root, options string) {
	t.Helper()
	config := "plugins:\n  version: 2\n  packages:\n    demo:\n      source: " + root + "\n      plugin: demo\n      bindings:\n        claude:\n"
	if options == "" {
		config += "          sync: true\n"
	} else {
		config += "          options:\n" + options
	}
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
}

func syncPlugins(t *testing.T, s *Service) (*Plan, *Result, error) {
	t.Helper()
	r := Request{Action: "sync"}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Apply(context.Background(), r, p.Revision)
	return p, result, err
}

func readSettings(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	return settings
}

// pluginOptions reads the options Claude Code would read for the only configured plugin.
func pluginOptions(t *testing.T, path string) map[string]any {
	t.Helper()
	configs, _ := readSettings(t, path)["pluginConfigs"].(map[string]any)
	if len(configs) != 1 {
		t.Fatalf("want one plugin entry, got %v", configs)
	}
	for _, entry := range configs {
		options, _ := entry.(map[string]any)["options"].(map[string]any)
		return options
	}
	return nil
}

func TestSyncWritesDeclaredOptionsWhenItInstalls(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            refGuard: false\n            limit: 5\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	got := pluginOptions(t, settings)
	if got["refGuard"] != false || got["limit"] != float64(5) || len(got) != 2 {
		t.Fatalf("options = %v", got)
	}
}

func TestSyncSetsChangedOptionsAndKeepsOtherSettings(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("{\n  \"model\": \"opus\",\n  \"enabledPlugins\": {}\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            mode: b\n")
	p, _, err := syncPlugins(t, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].Action != "configure" || !slices.Equal(p.Changes[0].Options.Set, []string{"mode"}) {
		t.Fatalf("plan = %+v", p.Changes)
	}
	if got := readSettings(t, settings); got["model"] != "opus" || pluginOptions(t, settings)["mode"] != "b" {
		t.Fatalf("settings = %v", got)
	}
}

func TestSecondSyncLeavesMatchingOptionsAlone(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            refGuard: false\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	p, _, err := syncPlugins(t, s)
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
		t.Fatalf("second sync = %+v %v", p.Changes, err)
	}
}

func TestSyncRemovesOnlyTheOptionsSkillshareSet(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            refGuard: false\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	// The user sets another option in Claude Code itself.
	data := readSettings(t, settings)
	for _, entry := range data["pluginConfigs"].(map[string]any) {
		entry.(map[string]any)["options"].(map[string]any)["mode"] = "b"
	}
	raw, _ := json.Marshal(data)
	if err := os.WriteFile(settings, raw, 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "")
	p, _, err := syncPlugins(t, s)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].Action != "configure" || len(p.Changes[0].Options.Unset) != 1 {
		t.Fatalf("plan = %+v", p.Changes)
	}
	if got := pluginOptions(t, settings); len(got) != 1 || got["mode"] != "b" {
		t.Fatalf("options = %v", got)
	}
}

func TestCheckReportsChangedOptionsWithoutWriting(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(settings)
	writeOptionsConfig(t, s, root, "            mode: b\n")
	p, err := s.Preview(context.Background(), Request{Action: "check"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "configure" {
		t.Fatalf("check = %+v %v", p, err)
	}
	if after, _ := os.ReadFile(settings); string(after) != string(before) {
		t.Fatal("check wrote the settings")
	}
}

func TestCheckReportsChangedOptionsBesideAnUpdate(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude-plugin", "plugin.json"), []byte(`{"name":"demo","version":"1.1.0"}`), 0644); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            mode: b\n")
	p, err := s.Preview(context.Background(), Request{Action: "check"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "update-available" || p.Changes[0].Options == nil || !slices.Equal(p.Changes[0].Options.Set, []string{"mode"}) {
		t.Fatalf("check = %+v %v", p, err)
	}
}

func TestInventoryMarksOptionsThatDiffer(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	changed := func() bool {
		inv, err := s.Inventory(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return inv.Packages["demo"].Bindings["claude"].OptionsChanged
	}
	if changed() {
		t.Fatal("options marked changed right after sync")
	}
	writeOptionsConfig(t, s, root, "            mode: b\n")
	if !changed() {
		t.Fatal("changed options not marked")
	}
}

func TestSyncRefusesOptionsThePluginCannotTake(t *testing.T) {
	for name, option := range map[string]string{
		"unknown":   "            missing: 1\n",
		"sensitive": "            token: s3cret\n",
		"type":      "            refGuard: \"no\"\n",
		"range":     "            limit: 11\n",
		"choice":    "            mode: c\n",
	} {
		t.Run(name, func(t *testing.T) {
			s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
			root := fixture(t)
			writeOptionsConfig(t, s, root, "")
			if _, _, err := syncPlugins(t, s); err != nil {
				t.Fatal(err)
			}
			writeOptionsConfig(t, s, root, option)
			p, _, err := syncPlugins(t, s)
			if err == nil || !p.Changes[0].Failed {
				t.Fatalf("sync accepted %s: %+v", name, p.Changes)
			}
			if raw, _ := os.ReadFile(settings); strings.Contains(string(raw), "pluginConfigs") {
				t.Fatalf("settings were written: %s", raw)
			}
			if name == "sensitive" && strings.Contains(p.Changes[0].Message, "s3cret") {
				t.Fatal("the message shows the secret")
			}
		})
	}
}

func TestSyncRefusesOptionsOnOldClaudeCode(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.278 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            refGuard: false\n")
	p, _, err := syncPlugins(t, s)
	if err == nil || p.Changes[0].MessageKey != "plugins.error.optionsClaudeVersion" {
		t.Fatalf("sync = %+v %v", p.Changes, err)
	}
}

func TestSyncRefusesOptionsOnOldClaudeCodeBeforeInstalling(t *testing.T) {
	s, _, calls := optionsService(t, "2.1.278 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            refGuard: false\n")
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil || len(p.Changes) != 1 || !p.Changes[0].Failed || p.Changes[0].MessageKey != "plugins.error.optionsClaudeVersion" {
		t.Fatalf("preview = %+v %v", p, err)
	}
	if _, err := s.Apply(context.Background(), Request{Action: "sync"}, p.Revision); err == nil {
		t.Fatal("sync succeeded")
	}
	for _, call := range *calls {
		if strings.HasPrefix(call, "plugin install demo@") {
			t.Fatalf("installed the plugin: %v", *calls)
		}
	}
}

func TestSyncKeepsInstalledPluginWhenReplacementNeedsNewerClaude(t *testing.T) {
	s, _, calls := optionsService(t, "2.1.278 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "")
	initial, _, err := syncPlugins(t, s)
	if err != nil {
		t.Fatal(err)
	}
	id := initial.Changes[0].ID
	*calls = nil
	writeOptionsConfig(t, s, fixture(t), "            refGuard: false\n")
	p, _, err := syncPlugins(t, s)
	if err == nil || len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.error.optionsClaudeVersion" {
		t.Fatalf("replacement must only report the version problem: %+v, %v (calls: %v)", p.Changes, err, *calls)
	}
	out, err := s.Run(context.Background(), "", nil, "claude", "plugin", "list", "--json")
	if err != nil || !strings.Contains(string(out), id) {
		t.Fatalf("previous installation was lost: %s, %v", out, err)
	}
}

func TestClaudeOptionValuesAreNeverInPlanOrInventoryJSON(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	const value = "example-private-value"
	writeOptionsConfig(t, s, root, "            token: "+value+"\n")
	assertPrivate := func(v any) {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), value) {
			t.Fatal("JSON exposed the option value")
		}
	}
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	assertPrivate(p) // The native schema is not yet available.

	writeOptionsConfig(t, s, root, "")
	if _, _, err = syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            token: "+value+"\n")
	p, err = s.Preview(context.Background(), Request{Action: "check"})
	if err != nil || len(p.Changes) != 1 || !p.Changes[0].Failed || p.Changes[0].MessageKey != "plugins.error.optionSensitive" {
		t.Fatalf("check did not refuse the sensitive option: %v", err)
	}
	assertPrivate(p)
	inv, err := s.Packages()
	if err != nil {
		t.Fatal(err)
	}
	assertPrivate(inv)
}

func TestPluginOptionsRejectNonFiniteNumbers(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	for _, value := range []string{".nan", ".inf", "-.inf"} {
		t.Run(value, func(t *testing.T) {
			writeOptionsConfig(t, s, root, "            limit: "+value+"\n")
			if _, err := s.Preview(context.Background(), Request{Action: "sync"}); err == nil || !strings.Contains(err.Error(), "limit") {
				t.Fatalf("preview must refuse non-finite limit: %v", err)
			}
		})
	}
}

func TestSyncConfiguresAnAlreadyInstalledNativePluginOnAdoption(t *testing.T) {
	s, settings, calls := optionsService(t, "2.1.337 (Claude Code)")
	if _, err := s.Run(context.Background(), "", nil, "claude", "plugin", "install", "demo@market"); err != nil {
		t.Fatal(err)
	}
	*calls = nil
	writeNativeConfig(t, s, "claude: {native: demo@market, options: {mode: b}}")
	p, _, err := syncPlugins(t, s)
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "import" || p.Changes[0].Options == nil {
		t.Fatalf("first sync must adopt and configure: %+v, %v", p.Changes, err)
	}
	if got := pluginOptions(t, settings); got["mode"] != "b" {
		t.Fatalf("adopted plugin options: %v", got)
	}
	for _, call := range *calls {
		if strings.HasPrefix(call, "plugin install demo@") {
			t.Fatalf("adoption reinstalled the plugin: %v", *calls)
		}
	}
}

func TestReplacementAdoptsNativeOptionsWithoutPreviousPluginsOwnership(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(context.Background(), "", nil, "claude", "plugin", "install", "demo@market"); err != nil {
		t.Fatal(err)
	}
	setOptionInClaude(t, settings, "demo@market", "mode", "b")
	writeNativeConfig(t, s, "claude: {native: demo@market}")
	p, _, err := syncPlugins(t, s)
	if err != nil || len(p.Changes) != 2 || p.Changes[1].Action != "import" || p.Changes[1].Options != nil {
		t.Fatalf("replacement must not claim ownership of the native plugin's options: %+v, %v", p.Changes, err)
	}
	if got := pluginOptions(t, settings); got["mode"] != "b" {
		t.Fatalf("replacement lost the native plugin's option: %v", got)
	}
}

func TestClaudeOptionsAndHooksShareSettingsWriteLock(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	home := filepath.Dir(s.ConfigPath)
	project := filepath.Join(home, "project")
	claudeDir := filepath.Join(project, ".claude")
	if err := os.MkdirAll(claudeDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "plugin-cache"))
	settings := filepath.Join(claudeDir, "settings.json")
	const hooksJSON = `{"Stop":[{"hooks":[{"type":"command","command":"echo old"}]}]}`
	if err := os.WriteFile(settings, []byte(`{"hooks":`+hooksJSON+`}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("hooks:\n  projects:\n    "+project+":\n      entries: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	h := &hooks.Service{ConfigPath: s.ConfigPath, StateDir: s.StateDir, Home: home}
	var before map[string]any
	if err := json.Unmarshal([]byte(hooksJSON), &before); err != nil {
		t.Fatal(err)
	}
	edits := []hooks.NativeEdit{{Target: "claude", Root: project, Before: before}}
	p, err := h.PreviewNativeEdits(edits)
	if err != nil {
		t.Fatal(err)
	}
	run := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") == "plugin configure demo@market --json" {
			t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "hooks-cache"))
			if _, err := h.ApplyNativeEdits(edits, p.Revision); err == nil || !strings.Contains(err.Error(), "in use") {
				t.Errorf("hooks should not write while options are being set: %v", err)
			}
		}
		return run(ctx, dir, env, bin, args...)
	}
	if _, err := s.applyOptions(context.Background(), "claude", "demo@market", "2.1.337", map[string]any{"mode": "b"}, nil); err != nil {
		t.Fatal(err)
	}
	p, err = h.PreviewNativeEdits(edits)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.ApplyNativeEdits(edits, p.Revision); err != nil {
		t.Fatal(err)
	}
	if got := pluginOptions(t, settings); got["mode"] != "b" {
		t.Fatalf("hooks discarded plugin options: %v", got)
	}
}

func TestSyncKeepsOtherOptionValuesAsWritten(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(settings)
	if err := os.WriteFile(settings, []byte(strings.Replace(string(raw), `"mode": "a"`, `"id": 12345678901234567890, "mode": "a"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(settings); !strings.Contains(string(raw), "12345678901234567890") || pluginOptions(t, settings)["mode"] != "b" {
		t.Fatalf("settings = %s", raw)
	}
}

func TestSyncLeavesSettingsItCannotReadAlone(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	broken := []byte(`{"pluginConfigs": {"other@market": 1}}`)
	if err := os.WriteFile(settings, broken, 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err == nil {
		t.Fatal("sync succeeded")
	}
	if after, _ := os.ReadFile(settings); string(after) != string(broken) {
		t.Fatalf("settings = %s", after)
	}
}

func TestOptionsOfARemovedBindingAreForgotten(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	d, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	delete(d.intent["demo"].Bindings, "claude")
	local := d.state.Bindings["demo"]["claude"]
	local.Applied = nil
	d.putLocal("demo", "claude", local)
	if err := s.saveState(d); err != nil {
		t.Fatal(err)
	}
	if d, _ = s.load(); len(d.state.Bindings["demo"]["claude"].Options) != 0 {
		t.Fatalf("owned options kept: %v", d.state.Bindings["demo"]["claude"])
	}
}

// setOptionInClaude stands for the user setting an option in Claude Code itself.
func setOptionInClaude(t *testing.T, settings, id, key, value string) {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"pluginConfigs": map[string]any{id: map[string]any{"options": map[string]any{key: value}}}})
	if err := os.WriteFile(settings, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSyncForgetsOptionsClaudeCodeNoLongerHas(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	p, _, err := syncPlugins(t, s)
	if err != nil {
		t.Fatal(err)
	}
	id := p.Changes[0].ID
	// Claude Code dropped the plugin's options, as a reinstall in Claude Code does.
	if err := os.WriteFile(settings, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	setOptionInClaude(t, settings, id, "mode", "b")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if got := pluginOptions(t, settings); got["mode"] != "b" {
		t.Fatalf("sync removed the user's option: %v", got)
	}
}

func TestReinstallForgetsOptionsNoLongerDeclared(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	p, _, err := syncPlugins(t, s)
	if err != nil {
		t.Fatal(err)
	}
	id := p.Changes[0].ID
	// The plugin was removed in Claude Code, which drops its options; sync installs it again.
	if _, err := s.Run(context.Background(), "", nil, "claude", "plugin", "uninstall", id); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	writeOptionsConfig(t, s, root, "")
	if p, _, err := syncPlugins(t, s); err != nil || p.Changes[0].Action != "install" {
		t.Fatalf("sync = %+v %v", p, err)
	}
	setOptionInClaude(t, settings, id, "mode", "b")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if got := pluginOptions(t, settings); got["mode"] != "b" {
		t.Fatalf("sync removed the user's option: %v", got)
	}
}

func TestCheckReportsChangedOptionsOfAnImport(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	if _, err := s.Run(context.Background(), "", nil, "claude", "plugin", "install", "demo@market"); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "import", From: "claude", Plugin: "demo@market"})
	config := "plugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        claude:\n          imported: true\n          options:\n            mode: b\n"
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := s.Preview(context.Background(), Request{Action: "check"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Options == nil || !slices.Equal(p.Changes[0].Options.Set, []string{"mode"}) {
		t.Fatalf("check = %+v %v", p, err)
	}
}

func TestOptionsAreForGlobalClaudeBindingsOnly(t *testing.T) {
	codex := "plugins:\n  version: 2\n  packages:\n    demo:\n      source: /src\n      bindings:\n        codex:\n          options:\n            a: 1\n"
	if err := Validate([]byte(codex), nil); err == nil || !strings.Contains(err.Error(), "Claude Code only") {
		t.Fatalf("codex options: %v", err)
	}
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, "/src", "            a: 1\n")
	s.ProjectRoot = t.TempDir()
	if _, err := s.Preview(context.Background(), Request{Action: "sync"}); err == nil || !strings.Contains(err.Error(), "global config only") {
		t.Fatalf("project options: %v", err)
	}
}

func TestChangingOptionsKeepsTheInstallation(t *testing.T) {
	s, _, calls := optionsService(t, "2.1.337 (Claude Code)")
	root := fixture(t)
	writeOptionsConfig(t, s, root, "            mode: a\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	*calls = nil
	writeOptionsConfig(t, s, root, "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	for _, call := range *calls {
		if strings.HasPrefix(call, "plugin install") || strings.HasPrefix(call, "plugin uninstall") {
			t.Fatalf("an options change reinstalled the plugin: %v", *calls)
		}
	}
}

func setOptions(t *testing.T, s *Service, options map[string]any) (*Plan, error) {
	t.Helper()
	r := Request{Action: "options", Name: "demo", Targets: []string{"claude"}, Options: options}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		return nil, err
	}
	_, err = s.Apply(context.Background(), r, p.Revision)
	return p, err
}

func TestOptionsActionSavesConfigAndLeavesClaudeToSync(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	// JSON gives every number as a float64.
	p, err := setOptions(t, s, map[string]any{"limit": float64(8), "mode": "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].Action != "options" || !slices.Equal(p.Changes[0].Options.Set, []string{"limit", "mode"}) {
		t.Fatalf("plan = %+v", p.Changes)
	}
	raw, _ := os.ReadFile(s.ConfigPath)
	if !strings.Contains(string(raw), "limit: 8\n") || !strings.Contains(string(raw), "mode: b\n") {
		t.Fatalf("config = %s", raw)
	}
	if raw, err := os.ReadFile(settings); err == nil && strings.Contains(string(raw), "pluginConfigs") {
		t.Fatalf("saving options wrote Claude Code's settings: %s", raw)
	}
	if p, _, err := syncPlugins(t, s); err != nil || p.Changes[0].Action != "configure" {
		t.Fatalf("sync = %+v %v", p.Changes, err)
	}
	if p, _, err := syncPlugins(t, s); err != nil || p.Changes[0].Action != "noop" {
		t.Fatalf("second sync = %+v %v", p.Changes, err)
	}
}

func TestOptionsActionDropsTheOptionsLeftOut(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	p, err := setOptions(t, s, map[string]any{})
	if err != nil || len(p.Changes) != 1 || !slices.Equal(p.Changes[0].Options.Unset, []string{"mode"}) {
		t.Fatalf("plan = %+v %v", p, err)
	}
	if raw, _ := os.ReadFile(s.ConfigPath); strings.Contains(string(raw), "options") {
		t.Fatalf("config = %s", raw)
	}
}

func TestOptionsActionRefusesWhatThePluginCannotTake(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "")
	if _, err := setOptions(t, s, map[string]any{"mode": "b"}); err == nil {
		t.Fatal("options of a plugin not installed yet were saved")
	} else if key, _ := ErrorKey(err); key != "plugins.error.optionsNotInstalled" {
		t.Fatalf("not installed: %v", err)
	}
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	for options, want := range map[string]map[string]any{
		"plugins.error.optionOutOfRange": {"limit": float64(11)},
		"plugins.error.optionSensitive":  {"token": "secret"},
	} {
		_, err := setOptions(t, s, want)
		if key, _ := ErrorKey(err); key != options {
			t.Fatalf("%v: err = %v", want, err)
		}
	}
	if raw, _ := os.ReadFile(s.ConfigPath); strings.Contains(string(raw), "options") {
		t.Fatalf("config = %s", raw)
	}
}

func TestOptionsFormListsOptionsInThePluginsOrder(t *testing.T) {
	s, settings, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "            mode: b\n")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	// The user sets limit in Claude Code; a token value must never come back.
	data := readSettings(t, settings)
	for _, entry := range data["pluginConfigs"].(map[string]any) {
		options := entry.(map[string]any)["options"].(map[string]any)
		options["limit"], options["token"] = 5, "secret"
	}
	raw, _ := json.Marshal(data)
	if err := os.WriteFile(settings, raw, 0600); err != nil {
		t.Fatal(err)
	}
	form, err := s.OptionsForm(context.Background(), "demo", "claude")
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, f := range form.Options {
		keys = append(keys, f.Key)
	}
	if !slices.Equal(keys, []string{"refGuard", "limit", "mode", "token"}) {
		t.Fatalf("keys = %v", keys)
	}
	limit, mode, token := form.Options[1], form.Options[2], form.Options[3]
	if limit.Declared != nil || limit.Current != float64(5) || mode.Declared != "b" || !token.Sensitive || token.Current != nil {
		t.Fatalf("form = %+v", form.Options)
	}
	s.ProjectRoot = t.TempDir()
	if _, err := s.OptionsForm(context.Background(), "demo", "claude"); err == nil {
		t.Fatal("project mode answered a form")
	} else if key, _ := ErrorKey(err); key != "plugins.error.optionsGlobalOnly" {
		t.Fatalf("project mode: %v", err)
	}
}

func TestOptionsFormNamesTheClaudeCodeItNeeds(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.278 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "")
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	_, err := s.OptionsForm(context.Background(), "demo", "claude")
	if key, _ := ErrorKey(err); key != "plugins.error.optionsClaudeVersion" {
		t.Fatalf("err = %v", err)
	}
}

func TestOptionsOfANativeBindingAfterAdoption(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	if _, err := s.Run(context.Background(), "", nil, "claude", "plugin", "install", "demo@market"); err != nil {
		t.Fatal(err)
	}
	writeNativeConfig(t, s, "claude: {native: demo@market}")
	if _, err := s.OptionsForm(context.Background(), "demo", "claude"); err == nil {
		t.Fatal("a native plugin not adopted yet answered a form")
	} else if key, _ := ErrorKey(err); key != "plugins.error.optionsNotInstalled" {
		t.Fatalf("before adoption: %v", err)
	}
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if _, err := setOptions(t, s, map[string]any{"mode": "b"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(s.ConfigPath)
	if !strings.Contains(string(raw), "native: demo@market") || !strings.Contains(string(raw), "mode: b") {
		t.Fatalf("config = %s", raw)
	}
	form, err := s.OptionsForm(context.Background(), "demo", "claude")
	if err != nil || form.ID != "demo@market" {
		t.Fatalf("form = %+v %v", form, err)
	}
}

// Saving options rewrites the binding in shared config: this machine's own selection stays out of it.
func TestOptionsActionKeepsAMachineLocalSelectionOutOfConfig(t *testing.T) {
	s, _, _ := optionsService(t, "2.1.337 (Claude Code)")
	writeOptionsConfig(t, s, fixture(t), "")
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"claude"}})
	applyPluginRequest(t, s, Request{Action: "enable", Name: "demo", Targets: []string{"claude"}, MachineLocal: true})
	if _, _, err := syncPlugins(t, s); err != nil {
		t.Fatal(err)
	}
	if _, err := setOptions(t, s, map[string]any{"mode": "b"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(s.ConfigPath)
	if !strings.Contains(string(raw), "sync: false") || !strings.Contains(string(raw), "mode: b") || strings.Contains(string(raw), "machineLocal") {
		t.Fatalf("config = %s", raw)
	}
}
