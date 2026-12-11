package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"skillshare/internal/sourcewalk"
)

// fakeMuse answers the muse plugins commands Skillshare runs, holding one installed plugin.
// called lists the commands that start with a prefix, leaving out --help probes.
type fakeMuse struct {
	calls          []string
	id, path       string
	enabled        bool
	enabledUnknown bool // list omits enabled
	failInstall    bool
	failList       bool
	failDisable    bool
}

func (f *fakeMuse) run(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
	command := strings.Join(args, " ")
	f.calls = append(f.calls, command)
	switch {
	case bin != "muse":
		return nil, fmt.Errorf("unexpected binary %s", bin)
	case command == "--version":
		return []byte("muse 1.4.0"), nil
	case strings.HasSuffix(command, "--help"):
		return []byte("usage"), nil
	case command == "plugins list --json" && f.failList:
		return nil, fmt.Errorf("muse list failed")
	case command == "plugins disable demo" && f.failDisable:
		return nil, fmt.Errorf("muse disable failed")
	case command == "plugins list --json":
		plugins := []any{}
		if f.id != "" {
			record := map[string]any{"id": f.id, "version": "0.0.0", "enabled": f.enabled, "source": map[string]any{"provenance": "claude-compatible", "path": f.path}}
			if f.enabledUnknown {
				delete(record, "enabled")
			}
			plugins = append(plugins, map[string]any{"record": record, "valid": true})
		}
		return json.Marshal(map[string]any{"plugins": plugins})
	case len(args) >= 3 && args[0] == "plugins" && args[1] == "install":
		// Muse records the folder with its symlinks resolved.
		rebind, path := slices.Contains(args, "--scope"), sourcewalk.Canonical(args[2])
		if f.failInstall || f.id != "" && f.path != path && !rebind {
			return nil, agentError{key: "plugins.error.commandFailed", message: "muse command failed"}
		}
		// Muse documents that a reinstall from the same folder keeps the enabled state, but
		// not what a rebind does, so the fake enables it.
		if f.id == "" || rebind {
			f.enabled = true
		}
		f.id, f.path = "demo", path
	case command == "plugins remove demo":
		f.id = ""
	case command == "plugins disable demo":
		f.enabled = false
	default:
		return nil, fmt.Errorf("unexpected muse command: %s", command)
	}
	return nil, nil
}

func (f *fakeMuse) called(prefix string) []string {
	var out []string
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) && !strings.HasSuffix(c, "--help") {
			out = append(out, c)
		}
	}
	return out
}

func museService(t *testing.T) (*Service, *fakeMuse) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	f := &fakeMuse{}
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = f.run
	return s, f
}

func TestMuseInstallsAndRemovesWithItsCLI(t *testing.T) {
	s, f := museService(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse"}})
	installs := f.called("plugins install ")
	if len(installs) != 1 || !strings.HasPrefix(f.path, s.StateDir) || strings.Contains(installs[0], "--scope") {
		t.Fatalf("a new install must pass the managed snapshot and never rebind: %v", installs)
	}
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Changes {
		if c.Action == "install" || c.Action == "update" || c.Action == "remove" {
			t.Fatalf("a second sync must have nothing to do: %+v", p.Changes)
		}
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
	if removes := f.called("plugins remove"); !slices.Equal(removes, []string{"plugins remove demo"}) || f.id != "" {
		t.Fatalf("remove must keep the plugin's data: %v", removes)
	}
}

// An update installs the managed snapshot again. It rebinds only a plugin installed from
// another of Skillshare's snapshots, keeps a disabled plugin disabled, and never disables
// one whose state it does not know.
func TestMuseUpdateKeepsTheEnabledState(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		before                   func(s *Service, f *fakeMuse)
		wantRebind, wantDisabled bool
	}{
		{name: "same folder, disabled", before: func(_ *Service, f *fakeMuse) { f.enabled = false }, wantDisabled: true},
		{name: "moved snapshot, disabled", before: func(s *Service, f *fakeMuse) {
			f.enabled, f.path = false, filepath.Join(s.managedRoot(), "skillshare-old", "content")
		}, wantRebind: true, wantDisabled: true},
		{name: "enabled state unknown", before: func(_ *Service, f *fakeMuse) { f.enabledUnknown = true }},
		{name: "removed in Muse", before: func(_ *Service, f *fakeMuse) { f.id, f.path = "", "" }},
		{name: "state folder behind a symlink", before: func(s *Service, _ *fakeMuse) {
			link := filepath.Join(filepath.Dir(s.StateDir), "state-link")
			if err := os.Symlink(s.StateDir, link); err != nil {
				panic(err)
			}
			s.StateDir = link
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, f := museService(t)
			source := fixture(t)
			applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"muse"}})
			tc.before(s, f)
			writeFile(t, source, "skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nChanged")
			applyPluginRequest(t, s, Request{Action: "update", Name: "demo"})
			installs := f.called("plugins install ")
			if rebind := strings.HasSuffix(installs[len(installs)-1], "--scope user"); rebind != tc.wantRebind {
				t.Fatalf("rebind = %v, want %v: %v", rebind, tc.wantRebind, installs)
			}
			if f.enabled == tc.wantDisabled {
				t.Fatalf("enabled = %v after update: %v", f.enabled, f.calls)
			}
			if disables := f.called("plugins disable"); len(disables) > 0 && !tc.wantDisabled {
				t.Fatalf("disabled a plugin it did not know was disabled: %v", f.calls)
			}
		})
	}
}

// A plugin the user installed from their own folder under the same id is never rebound.
func TestMuseUpdateLeavesTheUsersOwnInstall(t *testing.T) {
	s, f := museService(t)
	source := fixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"muse"}})
	f.path = filepath.Join(t.TempDir(), "my-demo")
	writeFile(t, source, "skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nChanged")
	applyFailure(t, s, Request{Action: "update", Name: "demo"})
	for _, c := range f.called("plugins install ") {
		if strings.Contains(c, "--scope") {
			t.Fatalf("rebound the user's own install: %v", f.calls)
		}
	}
}

// Muse ids are lowercase, so a package Muse would refuse is blocked before anything runs.
func TestMuseRefusesAnUppercaseName(t *testing.T) {
	s, f := museService(t)
	source := t.TempDir()
	writeFile(t, source, ".claude-plugin/plugin.json", `{"name":"Demo"}`)
	writeFile(t, source, "skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nHello")
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: source, Targets: []string{"muse"}})
	if err == nil && !p.Blocked {
		t.Fatalf("an uppercase id must be blocked for Muse: %+v", p.Changes)
	}
	if len(f.called("plugins install")) != 0 {
		t.Fatalf("muse ran: %v", f.calls)
	}
}

func TestMuseInstallFailureNamesValidate(t *testing.T) {
	s, f := museService(t)
	f.failInstall = true
	result := applyFailure(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse"}})
	raw, _ := json.Marshal(result)
	if !strings.Contains(string(raw), "muse plugins validate") {
		t.Fatalf("a refused install must point at muse plugins validate: %s", raw)
	}
}

func TestMuseIsGlobalOnly(t *testing.T) {
	s, f := museService(t)
	s.ProjectRoot = t.TempDir()
	if h := s.host(context.Background(), "muse"); h.Status != HostBlocked || h.ErrorKey != "plugins.error.globalScopeOnly" || len(f.calls) != 0 {
		t.Fatalf("project mode must not reach the user store: %+v %v", h, f.calls)
	}
}

// A Muse account without data_dir would share your own plugin store, so it gets no plugins.
func TestMuseAccountWithoutDataDirIsNotAPluginTarget(t *testing.T) {
	s, f := museService(t)
	s.Accounts = map[string]Account{"muse-work": {Agent: "muse", Dir: filepath.Join(t.TempDir(), "muse")}}
	if _, ok := s.account("muse-work"); ok {
		t.Fatal("a Muse account without data_dir must not resolve as a plugin account")
	}
	// The error says what to set, since such an account is otherwise a target like any other.
	if _, err := s.Preview(context.Background(), Request{Action: "add", Source: fixture(t), Targets: []string{"muse-work"}}); err == nil || !strings.Contains(err.Error(), "data_dir") {
		t.Fatalf("err = %v", err)
	}
	if len(f.called("plugins install")) != 0 {
		t.Fatalf("muse ran for an account: %v", f.calls)
	}
}

// museStores answers muse for each plugin store, picked by the XDG_DATA_HOME a call sets;
// "" is your own store.
type museStores struct {
	stores map[string]*fakeMuse
	envs   map[string][]string // the XDG variables each store's calls set
}

func (m *museStores) run(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
	store, xdg := "", []string{}
	for _, e := range env {
		if strings.HasPrefix(e, "XDG_") {
			xdg = append(xdg, e)
		}
		if v, ok := strings.CutPrefix(e, "XDG_DATA_HOME="); ok {
			store = v
		}
	}
	if m.stores[store] == nil {
		m.stores[store] = &fakeMuse{}
	}
	m.envs[store] = xdg
	return m.stores[store].run(ctx, dir, env, bin, args...)
}

// museAccount is a Skillshare with the plain muse target and a Muse account with data_dir.
func museAccount(t *testing.T) (*Service, *museStores, string) {
	t.Helper()
	s, _ := museService(t)
	root := t.TempDir()
	s.Accounts = map[string]Account{"muse-work": {Agent: "muse", Dir: filepath.Join(root, "work", "muse"), DataDir: filepath.Join(root, "data", "muse")}}
	m := &museStores{stores: map[string]*fakeMuse{}, envs: map[string][]string{}}
	s.Run = m.run
	return s, m, root
}

// A Muse account runs muse with XDG_CONFIG_HOME and XDG_DATA_HOME above its config_dir and
// data_dir, so its plugins go to its own store and never touch yours.
func TestMuseAccountUsesItsOwnStore(t *testing.T) {
	s, m, root := museAccount(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse", "muse-work"}})
	account, own := m.stores[filepath.Join(root, "data")], m.stores[""]
	if account == nil || account.id != "demo" || own == nil || own.id != "demo" {
		t.Fatalf("stores = %+v", m.stores)
	}
	want := []string{"XDG_CONFIG_HOME=" + filepath.Join(root, "work"), "XDG_DATA_HOME=" + filepath.Join(root, "data")}
	if got := m.envs[filepath.Join(root, "data")]; !slices.Equal(got, want) || len(m.envs[""]) != 0 {
		t.Fatalf("env = %v, own %v", got, m.envs[""])
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo", Targets: []string{"muse-work"}})
	if account.id != "" || own.id != "demo" || len(own.called("plugins remove")) != 0 {
		t.Fatalf("removing the account's plugin touched yours: account %+v, own %v", account, own.calls)
	}
}

// A config_dir written with a trailing slash still sets XDG_CONFIG_HOME to the folder above it.
func TestMuseAccountEnvIgnoresATrailingSlash(t *testing.T) {
	a := Account{Agent: "muse", Dir: filepath.Join("/w", "muse") + string(filepath.Separator), DataDir: filepath.Join("/d", "muse") + string(filepath.Separator)}
	want := []string{"XDG_CONFIG_HOME=" + filepath.Clean("/w"), "XDG_DATA_HOME=" + filepath.Clean("/d")}
	if got := a.env(); !slices.Equal(got, want) {
		t.Fatalf("env = %v, want %v", got, want)
	}
}

func TestMuseAccountBlocksAPluginFromAnotherDataDir(t *testing.T) {
	s, _, root := museAccount(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse-work"}})
	a := s.Accounts["muse-work"]
	a.DataDir = filepath.Join(root, "other", "muse")
	s.Accounts["muse-work"] = a
	p, err := s.Preview(context.Background(), Request{Action: "update", Name: "demo"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "blocked" || p.Changes[0].MessageKey != "plugins.note.accountChanged" {
		t.Fatalf("plan = %+v, %v", p.Changes, err)
	}
}

// An account whose data_dir changed reads another store, so it never joins a read of the old one.
func TestMuseAccountReadIsNotSharedAcrossDataDirs(t *testing.T) {
	s, m, root := museAccount(t)
	s.HostReads = &HostReads{}
	other := *s
	other.Accounts = map[string]Account{"muse-work": {Agent: "muse", Dir: s.Accounts["muse-work"].Dir, DataDir: filepath.Join(root, "other", "muse")}}
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	var once sync.Once
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		once.Do(func() { close(started) })
		<-release
		return m.run(ctx, dir, env, bin, args...)
	}
	go s.readHost(t.Context(), "muse-work")
	<-started
	done := make(chan Host, 1)
	go func() { done <- other.readHost(t.Context(), "muse-work") }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the read for another data_dir joined the running one")
	}
}

// With XDG_DATA_HOME above an account's data_dir, the plain muse target would share the
// account's store, and each would replace or remove the other's plugins.
func TestMuseIsBlockedInAnAccountsStore(t *testing.T) {
	s, m, root := museAccount(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	h := s.host(context.Background(), "muse")
	if h.Status != HostBlocked || h.ErrorKey != "plugins.error.museAccountStore" || h.ErrorArgs["account"] != "muse-work" {
		t.Fatalf("host = %+v", h)
	}
	if len(m.stores) != 0 {
		t.Fatalf("muse ran: %+v", m.stores)
	}
}

func TestParseMuseInventory(t *testing.T) {
	items, err := parseMuseInventory([]byte(`{"plugins":[{"record":{"id":"weather","version":"0.1.0","enabled":false},"valid":true}]}`))
	if err != nil || len(items) != 1 || items[0].ID != "weather" || !items[0].EnabledKnown || items[0].Enabled {
		t.Fatalf("items = %+v, %v", items, err)
	}
	for _, bad := range []string{`[]`, `{}`, `{"plugins":[{"record":{"id":"-x"}}]}`, `not json`} {
		if _, err := parseMuseInventory([]byte(bad)); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

// Muse reads one manifest, in its own order, and runs only some of another Agent's components.
func TestMuseReadsTheManifestMuseWould(t *testing.T) {
	museOf := func(t *testing.T, files map[string]string) (TargetPackage, bool) {
		t.Helper()
		root := t.TempDir()
		for name, data := range files {
			writeFile(t, root, name, data)
		}
		d, err := Discover(context.Background(), root)
		if err != nil || len(d.Candidates) != 1 {
			t.Fatalf("discover: %+v %v", d, err)
		}
		info, ok := d.Candidates[0].TargetInfo["muse"]
		return info, ok
	}
	skill := "---\nname: demo\ndescription: Demo\n---\nHello"
	t.Run("native first", func(t *testing.T) {
		info, ok := museOf(t, map[string]string{
			".muse-plugin/plugin.json":   `{"schemaVersion":1,"name":"demo","version":"2.0.0","capabilities":{"skills":[{"id":"demo","path":"skills/demo/SKILL.md"}],"commands":[]}}`,
			".claude-plugin/plugin.json": `{"name":"demo","version":"1.0.0"}`,
			"skills/demo/SKILL.md":       skill,
			"agents/a.md":                "agent",
		})
		if !ok || info.Manifest != ".muse-plugin/plugin.json" || !slices.Equal(info.Components, []string{"skills"}) {
			t.Fatalf("muse = %+v", info)
		}
	})
	t.Run("claude before codex, without agents", func(t *testing.T) {
		info, ok := museOf(t, map[string]string{
			".claude-plugin/plugin.json": `{"name":"demo"}`,
			".codex-plugin/plugin.json":  `{"name":"demo","skills":"./skills"}`,
			"skills/demo/SKILL.md":       skill,
			"commands/brief.md":          "brief",
			"agents/a.md":                "agent",
		})
		if !ok || info.Manifest != ".claude-plugin/plugin.json" || !slices.Equal(info.Components, []string{"commands", "skills"}) {
			t.Fatalf("muse = %+v", info)
		}
	})
	t.Run("codex", func(t *testing.T) {
		info, ok := museOf(t, map[string]string{".codex-plugin/plugin.json": `{"name":"demo","skills":"./skills"}`, "skills/demo/SKILL.md": skill})
		if !ok || info.Manifest != ".codex-plugin/plugin.json" {
			t.Fatalf("muse = %+v", info)
		}
	})
	t.Run("nothing Muse runs", func(t *testing.T) {
		if info, ok := museOf(t, map[string]string{".claude-plugin/plugin.json": `{"name":"demo"}`, "agents/a.md": "agent"}); ok {
			t.Fatalf("an agents-only package must not be offered to Muse: %+v", info)
		}
	})
	// Muse skips a root plugin.json it cannot parse or with another schema.
	for name, root := range map[string]string{"unknown root schema": `{"$schema":"https://example.com/x","name":"demo"}`, "unparseable root": `{`} {
		t.Run(name, func(t *testing.T) {
			info, ok := museOf(t, map[string]string{
				"plugin.json":              root,
				".muse-plugin/plugin.json": `{"schemaVersion":1,"name":"demo","capabilities":{"skills":[{"id":"demo","path":"skills/demo/SKILL.md"}]}}`,
				"skills/demo/SKILL.md":     skill,
			})
			if !ok || info.Problem != "" || info.Manifest != ".muse-plugin/plugin.json" {
				t.Fatalf("muse = %+v", info)
			}
		})
	}
	t.Run("claude mod", func(t *testing.T) {
		info, ok := museOf(t, map[string]string{".claude-plugin/plugin.json": `{"name":"demo"}`, "hooks/hooks.json": `{"modules":["./register.ts"]}`})
		if !ok || !strings.Contains(info.Problem, "Claude Code mod") {
			t.Fatalf("a Claude Code mod must be blocked for Muse with the reason: %+v", info)
		}
	})
}

// Replacing an imported plugin with its shared source removes it from Muse and installs
// the snapshot; a plugin the user disabled stays disabled.
func TestMuseManageKeepsADisabledImportDisabled(t *testing.T) {
	s, f := museService(t)
	f.id, f.path = "demo", filepath.Join(t.TempDir(), "my-demo")
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      source: "+fixture(t)+"\n      plugin: demo\n      bindings:\n        muse: {imported: true, sync: true}\n")
	applyPluginRequest(t, s, Request{Action: "import", From: "muse", Plugin: "demo", Name: "review"})
	applyPluginRequest(t, s, Request{Action: "manage", Name: "review", Targets: []string{"muse"}})
	if !strings.HasPrefix(f.path, s.StateDir) || f.enabled {
		t.Fatalf("manage must install the snapshot and keep it disabled: path %s, %v", f.path, f.calls)
	}
}

// A changed source removes the plugin from Muse and installs the new snapshot; a plugin the
// user disabled stays disabled.
func TestMuseSourceChangeKeepsADisabledPluginDisabled(t *testing.T) {
	s, f := museService(t)
	source := fixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"muse"}})
	f.enabled = false
	data, err := os.ReadFile(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	moved := fixture(t)
	if err := os.WriteFile(s.ConfigPath, []byte(strings.ReplaceAll(string(data), source, moved)), 0o644); err != nil {
		t.Fatal(err)
	}
	old := f.path
	applyPluginRequest(t, s, Request{Action: "sync"})
	if f.path == old || f.enabled {
		t.Fatalf("a source change must install the new snapshot and keep it disabled: %v", f.calls)
	}
}

// Muse keeps plugins under $XDG_DATA_HOME/muse, so a plugin installed there is not touched
// once the variable points somewhere else.
func TestMuseBlocksAPluginFromAnotherDataHome(t *testing.T) {
	s, _ := museService(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "one"))
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse"}})
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "two"))
	p, err := s.Preview(context.Background(), Request{Action: "update", Name: "demo"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "blocked" || p.Changes[0].MessageKey != "plugins.note.accountChanged" {
		t.Fatalf("plan = %+v, %v", p.Changes, err)
	}
}

// Without Muse's list, Skillshare cannot tell whose plugin it would replace or whether it was
// disabled, so it installs nothing.
func TestMuseInstallNeedsItsList(t *testing.T) {
	s, f := museService(t)
	f.failList = true
	if _, _, err := s.museInstallArgs(context.Background(), "muse", "demo", "/snapshot", nil); err == nil {
		t.Fatal("an install must stop when Muse's list fails")
	}
}

func TestMuseUpdateReportsAFailedDisable(t *testing.T) {
	s, f := museService(t)
	source := fixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"muse"}})
	f.enabled, f.failDisable = false, true
	writeFile(t, source, "skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nChanged")
	result := applyFailure(t, s, Request{Action: "update", Name: "demo"})
	if len(result.Results) != 1 || !strings.Contains(result.Results[0].Message, "did not keep it disabled") {
		t.Fatalf("result = %+v", result)
	}
}

// A plugin the user installed again from their own folder under the same id is theirs:
// deselecting or removing the Skillshare binding never removes it from Muse.
func TestMuseNeverRemovesTheUsersOwnInstall(t *testing.T) {
	for _, r := range []Request{{Action: "disable", Name: "demo"}, {Action: "remove", Name: "demo"}} {
		t.Run(r.Action, func(t *testing.T) {
			s, f := museService(t)
			applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"muse"}})
			own := filepath.Join(t.TempDir(), "my-demo")
			f.path = own
			applyPluginRequest(t, s, r)
			if r.Action == "disable" {
				applyPluginRequest(t, s, Request{Action: "sync"})
			}
			if removes := f.called("plugins remove"); len(removes) != 0 || f.id != "demo" || f.path != own {
				t.Fatalf("removed the user's own install: %v", f.calls)
			}
		})
	}
}
