package shared

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"skillshare/internal/config"
	"skillshare/internal/hooks"
	"skillshare/internal/mcp"
	"skillshare/internal/plugin"
)

func nativeState() *State {
	return &State{Approved: map[string]string{}, Applied: map[string]string{}, Off: map[string]bool{}}
}

func TestNativeReview(t *testing.T) {
	for kind, revisions := range map[string][]string{
		"mcp":     {`{"command":"npx","targets":[],"args":["demo"],"env":{"A":{"fromEnv":"FIXTURE"}}}`, `{"url":"https://example.org","targets":["codex"],"headers":{"X-Auth":{"fromEnv":"FIXTURE"}}}`},
		"hooks":   {`{"bindings":{"pi":{"code":"export default function one() {}"}}}`, `{"bindings":{"pi":{"code":"export default function two() {}"}}}`},
		"plugins": {`{"source":"npm:demo","bindings":{"pi":{"sync":false}}}`, `{"bindings":{"claude":{"native":"demo@market","marketplace":"owner/repo"}}}`},
	} {
		t.Run(kind, func(t *testing.T) {
			cfg, m, s := &config.Config{}, &Manifest{}, nativeState()
			key := kind + "/demo"
			for i, version := range revisions {
				raw := json.RawMessage(version)
				m.Section(kind)["demo"] = raw
				if err := validateNative(cfg, m); err != nil {
					t.Fatal(err)
				}
				before, _ := yaml.Marshal(cfg)
				if notices, err := reconcileNative(cfg, m, s, false); err != nil || len(notices) == 0 {
					t.Fatalf("pending: %v %v", notices, err)
				}
				after, _ := yaml.Marshal(cfg)
				if string(before) != string(after) {
					t.Fatal("unapproved revision changed local config")
				}
				s.Approved[key] = digest(raw)
				if _, err := reconcileNative(cfg, m, s, false); err != nil {
					t.Fatal(err)
				}
				data, err := yaml.Marshal(cfg)
				if err != nil {
					t.Fatal(err)
				}
				cfg = &config.Config{}
				if err := yaml.Unmarshal(data, cfg); err != nil {
					t.Fatal(err)
				}
				copy := &Manifest{}
				if err := publishNative(cfg, copy, nativeState(), kind, "demo"); err != nil {
					t.Fatal(err)
				}
				if digest(copy.Section(kind)["demo"]) != digest(raw) {
					t.Errorf("revision %d lost fields: %s", i, copy.Section(kind)["demo"])
				}
				if notices, err := reconcileNative(cfg, m, s, false); err != nil || len(notices) > 0 {
					t.Fatalf("repeat: %v %v", notices, err)
				}
			}
			s.Off[key] = true
			if _, err := reconcileNative(cfg, m, s, false); err != nil {
				t.Fatal(err)
			}
			if err := publishNative(cfg, &Manifest{}, nativeState(), kind, "demo"); err == nil {
				t.Fatal("disabled definition retained")
			}
			delete(s.Off, key)
			if _, err := reconcileNative(cfg, m, s, false); err != nil {
				t.Fatal(err)
			}
			restored := &Manifest{}
			if err := publishNative(cfg, restored, nativeState(), kind, "demo"); err != nil {
				t.Fatalf("re-enable: %v", err)
			}
			if digest(restored.Section(kind)["demo"]) != digest(m.Section(kind)["demo"]) {
				t.Fatal("re-enable did not restore the approved definition")
			}
			delete(m.Section(kind), "demo")
			if _, err := reconcileNative(cfg, m, s, false); err != nil {
				t.Fatal(err)
			}
			if err := publishNative(cfg, &Manifest{}, nativeState(), kind, "demo"); err == nil {
				t.Fatal("removed definition retained")
			}
		})
	}
}

func TestNativeRejectPrivateFields(t *testing.T) {
	for kind, entries := range map[string][]string{
		"mcp": {
			`{"command":"demo","env":{"A":"private-fixture"}}`,
			`{"command":"demo","args":["--token","private-fixture"]}`,
			`{"url":"https://example.org/?x=private-fixture"}`,
			`{"url":"https://example.org","headers":{"X-Name":"private-fixture"}}`,
			`{"url":"https://example.org","bearerToken":"private-fixture"}`,
			`{"command":"demo","options":{"pi":{"name":"private-fixture"}}}`,
			`{"command":"demo","global":false}`,
		},
		"hooks": {
			`{"bindings":{"pi":{"codeFile":"private-fixture"}}}`,
			`{"bindings":{"pi":{"code":"const TOKEN = 'private-fixture'"}}}`,
		},
		"plugins": {
			`{"source":"https://private-fixture@example.org/repo","bindings":{"pi":{}}}`,
			`{"bindings":{"pi":{"source":"npm:demo","options":{"a":"private-fixture"}}}}`,
			`{"bindings":{"pi":{"source":"npm:demo","secrets":{"a":"private-fixture"}}}}`,
			`{"source":"/private-fixture","bindings":{"pi":{}}}`,
		},
	} {
		for _, entry := range entries {
			m := &Manifest{}
			m.Section(kind)["demo"] = json.RawMessage(entry)
			err := validateNative(&config.Config{}, m)
			if err == nil || strings.Contains(err.Error(), "private-fixture") {
				t.Errorf("unsafe %s entry passed or leaked: %s", kind, entry)
			}
		}
	}
}

func TestNativeServiceEdits(t *testing.T) {
	cfg, path := manifestFixture(t)
	cfg.MCP = &config.MCPConfig{Targets: []string{"claude"}}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	mc := &mcp.Service{ConfigPath: config.ConfigPath(), Home: t.TempDir(), StateDir: t.TempDir(), SaveShared: NativeSave("mcp")}
	hc := &hooks.Service{ConfigPath: config.ConfigPath(), Home: t.TempDir(), StateDir: t.TempDir(), SaveShared: NativeSave("hooks")}
	if _, err := mc.Mutate(mcp.Mutation{Name: "demo", Server: &mcp.Server{Command: "one"}}, "", false); err != nil {
		t.Fatal(err)
	}
	entry := hooks.Entry{Bindings: map[string]hooks.Binding{"pi": {Code: "export default function test() {}"}}}
	if _, err := hc.Mutate(hooks.Mutation{Name: "demo", Entry: &entry}, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("new native declarations were automatically published")
	}
	cfg, err := config.LoadReadOnly()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"mcp", "hooks"} {
		if _, err := Change(cfg, "publish", kind, "demo", nil); err != nil {
			t.Fatal(err)
		}
	}
	// The publisher must refuse the edit before either config or manifest changes.
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before, previous := read(config.ConfigPath()), read(path)
	if _, err := mc.Mutate(mcp.Mutation{Name: "demo", Replace: true, Server: &mcp.Server{Command: "two", Env: map[string]mcp.Value{"REGION": {Literal: "private-fixture"}}}}, "", false); err == nil || strings.Contains(err.Error(), "private-fixture") {
		t.Fatal("private edit was allowed or echoed")
	}
	if read(config.ConfigPath()) != before {
		t.Fatal("unsafe edit changed local config")
	}
	if read(path) != previous {
		t.Fatal("unsafe edit changed the manifest")
	}
	if _, err := mc.MutateBatch([]mcp.Mutation{
		{Name: "demo", Replace: true, Server: &mcp.Server{Command: "two"}},
		{Name: "local", Server: &mcp.Server{Command: "other", Env: map[string]mcp.Value{"REGION": {Literal: "private-fixture"}}}},
	}, "", false); err != nil {
		t.Fatal(err)
	}
	entry.Description = "changed"
	if _, err := hc.Mutate(hooks.Mutation{Name: "demo", Entry: &entry}, "", false); err != nil {
		t.Fatal(err)
	}
	m, _, err := Read(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(m.Hooks["demo"]), "changed") || !strings.Contains(string(m.MCP["demo"]), "two") || len(m.MCP) != 1 {
		t.Fatal("edits didn't follow published names")
	}
	if _, err := hc.Mutate(hooks.Mutation{Name: "demo", Remove: true}, "", false); err != nil {
		t.Fatal(err)
	}
	if err := Update(cfg, func(m *Manifest, s *State) error {
		if len(m.Hooks) != 0 {
			t.Fatal("removed hook still published")
		}
		m.MCP["demo"] = json.RawMessage(`{"command":"three"}`)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := mc.Mutate(mcp.Mutation{Name: "demo", Remove: true}, "", false); err == nil {
		t.Fatal("removed a newer incoming server")
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "private-fixture") {
		t.Fatal("private value reached repository")
	}
}

func TestNativeReconcilePreservesLocalConfig(t *testing.T) {
	cfg, _ := manifestFixture(t)
	body := "source: " + cfg.Source + `
sources:
  mcp: private.yaml
hooks:
  entries:
    demo:
      bindings:
        pi: {code: local}
  projects: {}
plugins:
  version: 2
  packages:
    local:
      source: npm:private
      bindings: {pi: {}}
`
	if err := os.WriteFile(config.ConfigPath(), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Update(cfg, func(m *Manifest, s *State) error {
		m.Hooks["demo"] = json.RawMessage(`{"bindings":{"pi":{"code":"foreign"}}}`)
		m.MCP["demo"] = json.RawMessage(`{"command":"foreign"}`)
		m.Plugins["demo"] = json.RawMessage(`{"source":"npm:demo","bindings":{"pi":{"sync":false}}}`)
		for _, k := range nativeKinds {
			s.Approved[k+"/demo"] = digest(m.Section(k)["demo"])
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := Reconcile(cfg, true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(config.ConfigPath()); string(data) != body {
		t.Fatal("preview changed local config")
	}
	if _, err := Reconcile(cfg, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "foreign") {
		t.Fatal("local collision or external MCP replaced")
	}
	for _, want := range []string{"local", "private.yaml", "projects:", "npm:private", "npm:demo", "sync: false"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("missing %s", want)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(config.ConfigPath()), "private.yaml")); !os.IsNotExist(err) {
		t.Fatal("wrote external source")
	}
}

func TestNativeInheritMCPDefaults(t *testing.T) {
	cfg, m, s := &config.Config{}, &Manifest{}, nativeState()
	raw := json.RawMessage(`{"url":"https://example.org","bearerToken":{"fromEnv":"DEMO_TOKEN"}}`)
	m.Section("mcp")["demo"] = raw
	s.Approved["mcp/demo"] = digest(raw)
	if err := validateNative(cfg, m); err != nil {
		t.Fatal(err)
	}
	if notices, err := reconcileNative(cfg, m, s, false); err != nil || len(notices) == 0 || cfg.MCP != nil {
		t.Fatal("inherited empty defaults would block MCP sync")
	}
	cfg.MCP = &config.MCPConfig{Targets: []string{"codex"}}
	if _, err := reconcileNative(cfg, m, s, false); err != nil || cfg.MCP.Servers == nil {
		t.Fatal("server did not inherit the receiving defaults")
	}
}

func TestNativePluginRemovalAndScope(t *testing.T) {
	cfg, _ := manifestFixture(t)
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	m, s := &Manifest{}, nativeState()
	m.Section("plugins")["demo"] = json.RawMessage(`{"source":"npm:demo","bindings":{"pi":{"sync":false}}}`)
	m.Section("hooks")["demo"] = json.RawMessage(`{"bindings":{"pi":{"code":"export default function demo() {}"}}}`)
	for _, k := range []string{"hooks", "plugins"} {
		s.Approved[k+"/demo"] = digest(m.Section(k)["demo"])
	}
	if _, err := reconcileNative(cfg, m, s, false, "plugins"); err != nil {
		t.Fatal(err)
	}
	if cfg.Hooks.Kind != 0 {
		t.Fatal("scoped plugin sync changed hooks")
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := Change(cfg, "publish", "plugins", "demo", nil); err != nil {
		t.Fatal(err)
	}
	ps := &plugin.Service{ConfigPath: config.ConfigPath(), StateDir: t.TempDir(), SaveShared: NativeSave("plugins"), Run: func(context.Context, string, []string, string, ...string) ([]byte, error) { return []byte("[]"), nil }}
	req := plugin.Request{Action: "remove", Name: "demo"}
	plan, err := ps.Preview(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ps.Apply(t.Context(), req, plan.Revision); err != nil {
		t.Fatal(err)
	}
	m, _, err = Read(cfg)
	if err != nil || len(m.Plugins) != 0 {
		t.Fatalf("removed declaration retained: %v", err)
	}
}

func TestNativePreviewConfig(t *testing.T) {
	cfg, _ := manifestFixture(t)
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	path := config.ConfigPath()
	before, _ := os.ReadFile(path)
	mc := &mcp.Service{ConfigPath: path, Home: t.TempDir(), StateDir: t.TempDir()}
	hc := &hooks.Service{ConfigPath: path, Home: t.TempDir(), StateDir: t.TempDir()}
	data := []byte(`mcp:
  servers:
    demo: {command: demo, targets: [claude]}
hooks:
  entries:
    test:
      bindings:
        pi: {code: "export default function test() {}"}
`)
	mp, err := mc.PreviewConfig(data)
	if err != nil || len(mp.Changes) == 0 {
		t.Fatalf("MCP draft: %v", err)
	}
	hp, err := hc.PreviewConfig(data)
	if err != nil || len(hp.Changes) == 0 {
		t.Fatalf("hook draft: %v", err)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("preview saved draft")
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := mc.Preview(); err != nil || got.Revision != mp.Revision {
		t.Fatal("MCP preview revision changed after save")
	}
	if got, err := hc.Preview(); err != nil || got.Revision != hp.Revision {
		t.Fatal("hook preview revision changed after save")
	}
}
