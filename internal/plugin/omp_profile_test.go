package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func ompProfileService(t *testing.T) (*Service, string, *[][]string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{"XDG_DATA_HOME", "PI_CONFIG_DIR", "PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	envs := &[][]string{}
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, env []string, bin string, args ...string) ([]byte, error) {
		*envs = append(*envs, append([]string(nil), env...))
		if bin != "omp" {
			return nil, fmt.Errorf("unexpected binary %s", bin)
		}
		switch command := strings.Join(args, " "); command {
		case "--version":
			return []byte("omp/18.8.7"), nil
		case "plugin list --json":
			return []byte(`{"npm":[],"marketplace":[]}`), nil
		case "plugin marketplace list":
			return []byte("No marketplaces configured\n"), nil
		default:
			if strings.Contains(command, "--help") {
				return []byte("--json --scope upgrade"), nil
			}
			return nil, fmt.Errorf("unexpected omp command %q", command)
		}
	}
	return s, home, envs
}

func TestOMPNamedProfileHostUsesProfileStore(t *testing.T) {
	s, home, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "work")
	h := s.host(context.Background(), "omp")
	want := filepath.Join(home, ".omp", "profiles", "work", "plugins", "cache", "plugins")
	if h.Status != HostReady || h.Error != "" || h.ompCacheRoot != want {
		t.Fatalf("profile host: %+v cache=%q want %q", h, h.ompCacheRoot, want)
	}
	if got := s.storeIdentity("omp"); !strings.Contains(got, filepath.Join("profiles", "work", "plugins", "cache", "plugins")) {
		t.Fatalf("profile store identity: %s", got)
	}
}

func TestOMPProfileEnvPrecedence(t *testing.T) {
	s, home, _ := ompProfileService(t)
	t.Setenv("PI_PROFILE", "legacy")
	h := s.host(context.Background(), "omp")
	if h.Error != "" || h.ompCacheRoot != filepath.Join(home, ".omp", "profiles", "legacy", "plugins", "cache", "plugins") {
		t.Fatalf("PI_PROFILE fallback: %+v cache=%q", h, h.ompCacheRoot)
	}
	t.Setenv("OMP_PROFILE", "")
	h = s.host(context.Background(), "omp")
	if h.Error != "" || h.ompCacheRoot != filepath.Join(home, ".omp", "plugins", "cache", "plugins") {
		t.Fatalf("empty OMP_PROFILE did not win: %+v cache=%q", h, h.ompCacheRoot)
	}
}

func TestOMPProfileAccountTargetUsesOnlyItsProfile(t *testing.T) {
	s, home, envs := ompProfileService(t)
	accountDir := filepath.Join(home, ".omp", "profiles", "work", "agent")
	if err := os.MkdirAll(accountDir, 0755); err != nil {
		t.Fatal(err)
	}
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: accountDir}}
	if !slices.Contains(s.targets(), "omp-work") {
		t.Fatalf("profile account not offered: %v", s.targets())
	}
	if !slices.ContainsFunc(s.TargetDefinitions(), func(d TargetDefinition) bool {
		return d.Target == "omp-work" && d.Agent == "omp" && !d.Project
	}) {
		t.Fatalf("profile account definition missing: %+v", s.TargetDefinitions())
	}
	if got := s.Accounts["omp-work"].env(); !slices.Equal(got, []string{"OMP_PROFILE=work"}) {
		t.Fatalf("account env = %q", got)
	}
	t.Setenv("OMP_PROFILE", "personal")
	h := s.host(context.Background(), "omp-work")
	want := filepath.Join(home, ".omp", "profiles", "work", "plugins", "cache", "plugins")
	if h.Status != HostReady || h.Error != "" || h.ompCacheRoot != want {
		t.Fatalf("account host: %+v cache=%q want %q", h, h.ompCacheRoot, want)
	}
	if len(*envs) == 0 || !slices.Contains((*envs)[0], "OMP_PROFILE=work") {
		t.Fatalf("account CLI env = %v", *envs)
	}
	if roots, key, _, _ := s.ompRoots("omp"); key != "" || roots.cacheRoot != filepath.Join(home, ".omp", "profiles", "personal", "plugins", "cache", "plugins") {
		t.Fatalf("plain target roots = %+v key=%q", roots, key)
	}
}

func TestOMPProfileAccountStoreIdentityTracksRoots(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("OMP XDG routing is Unix-only")
	}
	s, home, _ := ompProfileService(t)
	accountDir := filepath.Join(home, ".omp", "profiles", "work", "agent")
	if err := os.MkdirAll(accountDir, 0755); err != nil {
		t.Fatal(err)
	}
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: accountDir}}
	before := s.storeIdentity("omp-work")
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	if err := os.MkdirAll(filepath.Join(xdg, "omp", "profiles", "work"), 0700); err != nil {
		t.Fatal(err)
	}
	after := s.storeIdentity("omp-work")
	if before == after || !strings.Contains(after, filepath.Join(xdg, "omp", "profiles", "work", "plugins", "cache", "plugins")) {
		t.Fatalf("store identity did not follow profile root: before=%s after=%s", before, after)
	}
}

func TestOMPPlainTargetBlocksWhenProfileMatchesAccount(t *testing.T) {
	s, home, _ := ompProfileService(t)
	accountDir := filepath.Join(home, ".omp", "profiles", "work", "agent")
	if err := os.MkdirAll(accountDir, 0755); err != nil {
		t.Fatal(err)
	}
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: accountDir}}
	t.Setenv("OMP_PROFILE", "work")
	h := s.host(context.Background(), "omp")
	if h.Status != HostBlocked || h.ErrorKey != "plugins.error.ompAccountStore" || h.ErrorArgs["account"] != "omp-work" || !strings.Contains(h.Error, "omp-work") {
		t.Fatalf("plain target was not blocked for account store: %+v", h)
	}
	if h := s.host(context.Background(), "omp-work"); h.Status != HostReady {
		t.Fatalf("account target blocked: %+v", h)
	}
	t.Setenv("OMP_PROFILE", "personal")
	if h := s.host(context.Background(), "omp"); h.Status != HostReady {
		t.Fatalf("plain target blocked for another profile: %+v", h)
	}
}

func TestOMPNamedProfileMarketplaceIdentityIsPerProfile(t *testing.T) {
	s, _, _ := ompProfileService(t)
	source := fixture(t)
	add := func(profile string) string {
		t.Helper()
		t.Setenv("OMP_PROFILE", profile)
		p, err := s.Preview(context.Background(), Request{Action: "add", Source: source, Targets: []string{"omp"}})
		if err != nil || len(p.Changes) != 1 || p.Blocked || p.Changes[0].Action != "install" {
			t.Fatalf("profile %q preview: %+v %v", profile, p, err)
		}
		return p.Changes[0].ID
	}
	work := add("work")
	personal := add("personal")
	if work == personal {
		t.Fatalf("profiles shared marketplace identity %s", work)
	}
	if again := add("personal"); again != personal {
		t.Fatalf("personal profile identity changed: %s != %s", again, personal)
	}
	if def := add(""); def == work || def == personal {
		t.Fatalf("default profile shared a named profile identity: %s", def)
	}
}

func TestOMPProfileSwitchBlocksExistingBinding(t *testing.T) {
	s, _, _ := ompProfileService(t)
	installed := map[string][]Installed{
		"work":     {{ID: "demo@team", Name: "demo", Marketplace: "team", Version: "1.0.0", Scope: "user", Installed: true, Enabled: true, EnabledKnown: true}},
		"personal": {{ID: "demo@team", Name: "demo", Marketplace: "team", Version: "1.0.0", Scope: "user", Installed: true, Enabled: true, EnabledKnown: true}},
	}
	markets := map[string]map[string]string{"work": {"team": "https://example.com/team"}, "personal": {"team": "https://example.com/team"}}
	s.Run = func(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
		if bin != "omp" {
			return nil, fmt.Errorf("unexpected binary %s", bin)
		}
		profile := os.Getenv("OMP_PROFILE")
		switch command := strings.Join(args, " "); command {
		case "--version":
			return []byte("omp/18.8.7"), nil
		case "plugin list --json":
			mp := []map[string]any{}
			for _, item := range installed[profile] {
				mp = append(mp, map[string]any{"id": item.ID, "scope": "user", "entries": []map[string]any{{"version": item.Version}}})
			}
			data, err := json.Marshal(map[string]any{"npm": []any{}, "marketplace": mp})
			return data, err
		case "plugin marketplace list":
			var text strings.Builder
			text.WriteString("Configured Marketplaces:\n\n")
			for name, root := range markets[profile] {
				text.WriteString("  " + name + "  " + root + "\n")
			}
			return []byte(text.String()), nil
		default:
			if strings.Contains(command, "--help") {
				return []byte("--json --scope upgrade"), nil
			}
			return nil, fmt.Errorf("unexpected omp command %q", command)
		}
	}
	t.Setenv("OMP_PROFILE", "work")
	applyPluginRequest(t, s, Request{Action: "import", From: "omp", Plugin: "demo@team", Name: "demo"})
	t.Setenv("OMP_PROFILE", "personal")
	for _, r := range []Request{
		{Action: "sync"},
		{Action: "import", From: "omp", Plugin: "demo@team", Name: "demo"},
		{Action: "remove", Name: "demo"},
	} {
		p, err := s.Preview(context.Background(), r)
		if err != nil || !p.Blocked || len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.note.accountChanged" {
			t.Fatalf("%s after profile switch: %+v %v", r.Action, p, err)
		}
	}
}

func TestOMPProfileValidationAndDirectoryOverrides(t *testing.T) {
	s, _, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "Bad/Name")
	if h := s.host(context.Background(), "omp"); h.Status != HostBlocked || h.ErrorKey != "plugins.error.ompRootEnv" {
		t.Fatalf("invalid profile: %+v", h)
	}
	t.Setenv("OMP_PROFILE", "")
	dir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	if h := s.host(context.Background(), "omp"); h.Status != HostBlocked || h.ErrorKey != "plugins.error.ompRootEnv" {
		t.Fatalf("default agent override: %+v", h)
	}
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("PI_CONFIG_DIR", "custom")
	if h := s.host(context.Background(), "omp"); h.Status != HostBlocked || h.ErrorKey != "plugins.error.ompRootEnv" {
		t.Fatalf("config dir override: %+v", h)
	}
	t.Setenv("PI_CONFIG_DIR", "")
	t.Setenv("OMP_PROFILE", "work")
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	if h := s.host(context.Background(), "omp"); h.Status != HostReady {
		t.Fatalf("named profile ignores PI_CODING_AGENT_DIR: %+v", h)
	}
}

func TestOMPProfileXDGDataRoot(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("OMP XDG routing is Unix-only")
	}
	s, home, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "work")
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	if h := s.host(context.Background(), "omp"); h.ompCacheRoot != filepath.Join(home, ".omp", "profiles", "work", "plugins", "cache", "plugins") {
		t.Fatalf("without XDG profile root: %q", h.ompCacheRoot)
	}
	if err := os.MkdirAll(filepath.Join(xdg, "omp", "profiles", "work"), 0700); err != nil {
		t.Fatal(err)
	}
	if h := s.host(context.Background(), "omp"); h.ompCacheRoot != filepath.Join(xdg, "omp", "profiles", "work", "plugins", "cache", "plugins") {
		t.Fatalf("with XDG profile root: %q", h.ompCacheRoot)
	}
}

// The hint for a copy an OMP store still keeps names the target that manages that store: the
// plain target cannot clean up a profile that belongs to an account.
func TestPluginCopyKeptByOMPNamesTheTargetToPrune(t *testing.T) {
	const name = "skillshare-demo-0123456789abcdef"
	for store, want := range map[string]string{
		".omp":                   "omp",
		".omp/profiles/work":     "omp-work",
		".omp/profiles/personal": "omp",
		"xdg/omp/profiles/work":  "omp-work",
	} {
		t.Run(store, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			if strings.HasPrefix(store, "xdg") {
				if runtime.GOOS == "windows" {
					t.Skip("OMP uses XDG folders on Linux and macOS only")
				}
				t.Setenv("XDG_DATA_HOME", filepath.Join(home, "xdg"))
			}
			s := &Service{StateDir: filepath.Join(home, "state"), Accounts: map[string]Account{"omp-work": {Agent: "omp", Dir: filepath.Join(home, ".omp", "profiles", "work", "agent")}}}
			writeFile(t, home, store+"/plugins/marketplaces.json", name)
			registries, unreadable := s.copyRegistries()
			if unreadable != "" {
				t.Fatalf("unreadable: %s", unreadable)
			}
			if reason, _, target := copyReference(registries, name); reason != CopyOMP || target != want {
				t.Fatalf("reason %q target %q, want %q", reason, target, want)
			}
		})
	}
}

// Plugins the plain target installed in a profile stay removable after an account is declared
// for that profile; once they are gone, the account alone manages the store.
func TestOMPPlainTargetKeepsItsPluginsAfterAccountIsDeclared(t *testing.T) {
	s, home, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "work")
	b := Binding{ID: "demo@team", Imported: true}
	store := s.storeIdentity("omp")
	write := func(store string) {
		t.Helper()
		state := localState{Version: 1, Bindings: map[string]map[string]localBinding{"demo": {"omp": {Applied: &receipt{Store: store, Binding: b}}}}}
		raw, err := json.Marshal(state)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(s.statePath()), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.statePath(), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(store)
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: filepath.Join(home, ".omp", "profiles", "work", "agent")}}
	if h := s.host(context.Background(), "omp"); h.Status != HostReady {
		t.Fatalf("plain target lost its own plugins: %+v", h)
	}
	if got := s.storeIdentity("omp"); got != store {
		t.Fatalf("store identity changed: %s != %s", got, store)
	}
	t.Setenv("OMP_PROFILE", "")
	write(s.storeIdentity("omp"))
	t.Setenv("OMP_PROFILE", "work")
	if h := s.host(context.Background(), "omp"); h.ErrorKey != "plugins.error.ompAccountStore" {
		t.Fatalf("a plugin of the default profile opened the account's store: %+v", h)
	}
}

// The default profile keeps the marketplace name of releases before profiles, or an update
// would reinstall every plugin under a new one.
func TestOMPDefaultProfileKeepsItsMarketplaceName(t *testing.T) {
	s, _, _ := ompProfileService(t)
	source := fixture(t)
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: source, Targets: []string{"omp"}})
	if err != nil || len(p.Changes) != 1 {
		t.Fatalf("%+v %v", p, err)
	}
	c := p.Changes[0]
	want := hash([]byte(s.ConfigPath + "\x00" + c.Binding.Source + "\x00" + c.Name + "\x00omp"))[:16]
	if !strings.HasSuffix(c.ID, "-"+want) {
		t.Fatalf("marketplace %s does not end in %s", c.ID, want)
	}
}

func TestOMPNormalizeProfile(t *testing.T) {
	for raw, want := range map[string]string{"work": "work", " work ": "work", "": "", "default": "", "a.b_c-1": "a.b_c-1"} {
		if got, err := ompNormalizeProfile(raw); err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"Work", "work.", "con", "nul.txt", "a/b", "..", strings.Repeat("a", 65)} {
		if got, err := ompNormalizeProfile(raw); err == nil {
			t.Errorf("%q accepted as %q", raw, got)
		}
	}
}

func TestOMPRelativeXDGDataHomeIsRefused(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("OMP XDG routing is Unix-only")
	}
	s, _, _ := ompProfileService(t)
	t.Setenv("XDG_DATA_HOME", "relative")
	if h := s.host(context.Background(), "omp"); h.Status != HostBlocked || !strings.Contains(h.Error, "XDG_DATA_HOME") {
		t.Fatalf("relative XDG_DATA_HOME: %+v", h)
	}
}

func TestOMPAccountOutsideAProfileSaysWhyItGetsNoPlugins(t *testing.T) {
	s, home, _ := ompProfileService(t)
	s.Accounts = map[string]Account{"omp-misc": {Agent: "omp", Dir: filepath.Join(home, ".omp-misc")}}
	_, err := s.Preview(context.Background(), Request{Action: "add", Source: fixture(t), Targets: []string{"omp-misc"}})
	if err == nil || !strings.Contains(err.Error(), "profiles/<name>/agent") {
		t.Fatalf("got %v", err)
	}
}

// One profile's store has one owner per plugin, even while plain omp still has some there.
func TestOMPOwnerConflict(t *testing.T) {
	s, home, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "work")
	state := localState{Version: 1, Bindings: map[string]map[string]localBinding{"demo": {"omp": {Applied: &receipt{Store: s.storeIdentity("omp"), Binding: Binding{ID: "demo@team", Imported: true}}}}}}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(s.statePath()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.statePath(), raw, 0600); err != nil {
		t.Fatal(err)
	}
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: filepath.Join(home, ".omp", "profiles", "work", "agent")}}
	for _, tt := range []struct{ name, id, target, want string }{
		{"demo", "demo@team", "omp", ""},
		{"other", "other@team", "omp", "plugins.error.ompAccountStore"},
		{"demo", "demo@elsewhere", "omp-work", "plugins.error.ompPlainOwns"},
		{"renamed", "demo@team", "omp-work", "plugins.error.ompPlainOwns"},
		{"other", "other@team", "omp-work", ""},
	} {
		for request, action := range map[string]string{"add": "install", "import": "import"} {
			c := s.prepareChange(context.Background(), Request{Action: request}, &document{}, func(target string) Host { return Host{Target: target, Status: HostReady} }, Change{Name: tt.name, Target: tt.target, ID: tt.id, Action: action}, nil)
			got := c.MessageKey
			if got == "plugins.error.ompInstallSafety" {
				got = "" // The empty host stops an install later on, for its own reason.
			}
			if got != tt.want {
				t.Errorf("%s %s %s on %s: %s %q, want %q", request, tt.name, tt.id, tt.target, c.Action, got, tt.want)
			}
			if got == "plugins.error.ompPlainOwns" && c.MessageArgs["name"] != "demo" {
				t.Errorf("%s %s: message names %q, not the plugin to remove", request, tt.name, c.MessageArgs["name"])
			}
		}
	}
}

func TestOMPAccountProfileNeedsAProfileAgentFolder(t *testing.T) {
	home := t.TempDir()
	for dir, want := range map[string]string{
		".omp/profiles/work/agent":       "work",
		".omp/profiles/work":             "",
		".omp/profiles/work/other":       "",
		".omp/other/work/agent":          "",
		".omp/profiles/default/agent":    "",
		".omp/profiles/Work/agent":       "",
		".omp/profiles/work/agent/inner": "",
		"elsewhere/profiles/work/agent":  "",
	} {
		got, ok := ompAccountProfile(home, filepath.Join(home, filepath.FromSlash(dir)))
		if got != want || ok != (want != "") {
			t.Errorf("%s = %q, %v; want %q", dir, got, ok, want)
		}
	}
}

func TestOMPProfileXDGDataRootMustBeAFolder(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("OMP XDG routing is Unix-only")
	}
	home, xdg := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)
	writeFile(t, xdg, "omp/profiles/work", "not a folder")
	roots, err := ompProfileRoots(home, "work")
	if want := filepath.Join(home, ".omp", "profiles", "work"); err != nil || roots.dataRoot != want {
		t.Fatalf("data root %q, %v; want %q", roots.dataRoot, err, want)
	}
}

func TestOMPLinkedProfilePluginRootIsNotUsed(t *testing.T) {
	s, home, _ := ompProfileService(t)
	t.Setenv("OMP_PROFILE", "work")
	profile := filepath.Join(home, ".omp", "profiles", "work")
	if err := os.MkdirAll(profile, 0755); err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(filepath.Join(profile, "plugins"))
	if err := os.Symlink(t.TempDir(), filepath.Join(profile, "plugins")); err != nil {
		t.Skip(err)
	}
	if roots, key, _, _ := s.ompRoots("omp"); key != "" || roots.cacheRoot != "" {
		t.Fatalf("linked plugin root used: %+v key=%q", roots, key)
	}
}

// Updating the only plugin plain omp has in an account's profile removes it before it installs
// the new version, and must stay in that profile throughout.
func TestOMPUpdatesItsLastPluginInAnAccountsProfile(t *testing.T) {
	s, root, install, emulate := ompProfileFake(t, false, "work")
	source := ompReplacementSource(t, "demo-runtime")
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"omp"}})
	old := hostPackages(t, s)["demo"].Bindings["omp"]
	install(old.ID, s.snapshotPath(old, "omp"), "")
	emulate()
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: filepath.Join(filepath.Dir(root), "agent")}}
	writeFile(t, source, "package.json", `{"name":"demo-runtime","version":"2.0.0"}`)
	writeFile(t, source, ".claude-plugin/plugin.json", `{"name":"demo","version":"2.0.0"}`)

	applyPluginRequest(t, s, Request{Action: "update", Name: "demo"})

	b := hostPackages(t, s)["demo"].Bindings["omp"]
	if b.ID == old.ID || b.Pending != "" || b.ContextChanged {
		t.Fatalf("update not finished: %+v", b)
	}
	if got := readState(t, s).state.Bindings["demo"]["omp"].Applied.Store; !strings.Contains(got, filepath.Join("profiles", "work")) {
		t.Fatalf("receipt moved to another store: %s", got)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo", Targets: []string{"omp"}})
	if h := s.host(context.Background(), "omp"); h.ErrorKey != "plugins.error.ompAccountStore" {
		t.Fatalf("the account does not own the store after the last removal: %+v", h)
	}
}

// A plugin plain omp has in the default profile stays as it is in a shell that selects an
// account's profile, and the message says which variable to unset.
func TestOMPDefaultProfilePluginInAnAccountsShell(t *testing.T) {
	s, _, install, emulate := ompProfileFake(t, false, "")
	source := ompReplacementSource(t, "demo-runtime")
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"omp"}})
	b := hostPackages(t, s)["demo"].Bindings["omp"]
	install(b.ID, s.snapshotPath(b, "omp"), "")
	emulate()
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: filepath.Join(os.Getenv("HOME"), ".omp", "profiles", "work", "agent")}}
	t.Setenv("OMP_PROFILE", "work")

	for _, r := range []Request{{Action: "sync"}, {Action: "update", Name: "demo"}, {Action: "remove", Name: "demo"}, {Action: "add", Source: source, Targets: []string{"omp"}}} {
		p, err := s.Preview(context.Background(), r)
		if err != nil || !p.Blocked || p.Changes[0].MessageKey != "plugins.error.ompAccountStore" {
			t.Errorf("%s: %+v %v", r.Action, p, err)
		}
	}
}
