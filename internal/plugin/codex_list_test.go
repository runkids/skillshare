package plugin

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// Codex's full plugin list downloads its remote catalog when the cached copy is stale, which can
// take longer than CommandTimeout. Operations that know their plugins' IDs never ask for it.
func TestCodexOperationsSkipTheRemoteCatalog(t *testing.T) {
	source := fixture(t)
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	apply := func(r Request) *Result {
		t.Helper()
		p, err := s.Preview(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		result, err := s.Apply(t.Context(), r, p.Revision)
		if err != nil {
			t.Fatalf("%s: %v", r.Action, err)
		}
		if agents.catalogReads != 0 {
			t.Fatalf("%s read the remote catalog", r.Action)
		}
		return result
	}
	status := func(r *Result) string { return r.Results[0].Status }

	apply(Request{Action: "add", Source: source, Plugin: "demo", Targets: []string{"codex"}})
	if got := status(apply(Request{Action: "sync"})); got != "unchanged" {
		t.Fatalf("sync of an installed plugin: %s", got)
	}
	agents.installed["codex"] = nil
	if got := status(apply(Request{Action: "sync"})); got != "installed" {
		t.Fatalf("sync of a missing plugin: %s", got)
	}
	bumpDemo(t, source, agents)
	if p, err := s.Preview(t.Context(), Request{Action: "check"}); err != nil || p.Changes[0].Action != "update-available" || agents.catalogReads != 0 {
		t.Fatalf("check: %+v %v, catalog reads %d", p, err, agents.catalogReads)
	}
	apply(Request{Action: "update", Name: "demo"})
	if got := agents.installed["codex"][0].Version; got != "2.0.0" {
		t.Fatalf("updated to %s", got)
	}
	apply(Request{Action: "remove", Name: "demo"})
	if len(agents.installed["codex"]) != 0 || len(agents.market("codex")) != 0 {
		t.Fatalf("remove left %+v %+v", agents.installed, agents.markets)
	}
}

// The catalog is still read for a plugin that comes from it, and to show everything installed.
func TestCodexReadsTheRemoteCatalogWhenItIsNeeded(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"codex": {{PluginID: "gmail@" + codexCatalogMarket, Installed: true, Enabled: true, Version: "1"}}}}
	s := agents.service(t)
	r := Request{Action: "import", From: "codex", Plugin: "gmail@" + codexCatalogMarket}
	p, err := s.Preview(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(t.Context(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	p, err = s.Preview(t.Context(), Request{Action: "sync"})
	if err != nil || p.Changes[0].Action != "noop" {
		t.Fatalf("an installed catalog plugin was not found: %+v %v", p, err)
	}
	agents.catalogReads = 0
	inventory, err := s.Inventory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(inventory.Hosts, func(h Host) bool { return h.Target == "codex" })
	if len(inventory.Hosts[i].Installed) != 1 || agents.catalogReads != 1 {
		t.Fatalf("inventory %+v, catalog reads %d", inventory.Hosts[i], agents.catalogReads)
	}
}

// Managing one plugin of the catalog does not make an update of another plugin read it.
func TestCodexUpdateOfAnotherPluginSkipsTheRemoteCatalog(t *testing.T) {
	source := fixture(t)
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Plugin: "demo", Targets: []string{"codex"}})
	agents.installed["codex"] = append(agents.installed["codex"], Installed{PluginID: "gmail@" + codexCatalogMarket, Installed: true, Enabled: true})
	applyPluginRequest(t, s, Request{Action: "import", From: "codex", Plugin: "gmail@" + codexCatalogMarket, Name: "gmail"})
	bumpDemo(t, source, agents)
	agents.catalogReads = 0
	applyPluginRequest(t, s, Request{Action: "update", Name: "demo"})
	if agents.catalogReads != 0 || agents.installed["codex"][0].Version != "2.0.0" {
		t.Fatalf("catalog reads %d, installed %+v", agents.catalogReads, agents.installed["codex"])
	}
}

// When a marketplace cannot be listed by itself, the full list answers with the same plugins, so a
// plan made one way still applies the other way.
func TestCodexFallsBackToTheFullList(t *testing.T) {
	item := func(id string) Installed {
		return Installed{PluginID: id, Installed: true, Enabled: true, Version: "1"}
	}
	agents := &fakeAgents{
		installed: map[string][]Installed{"codex": {item("z@zeta"), item("gmail@" + codexCatalogMarket), item("a@alpha")}},
		markets:   map[string]map[string]string{"codex": {"zeta": "/zeta", "alpha": "/alpha"}},
	}
	s := agents.service(t)
	scoped := s.boundHost(t.Context(), "codex")
	agents.failScoped = agentError{key: "plugins.error.commandFailed", message: "codex command failed"}
	full := s.boundHost(t.Context(), "codex")
	if len(full.Installed) != 2 || full.Installed[0].ID != "a@alpha" || !reflect.DeepEqual(scoped, full) || agents.catalogReads != 1 {
		t.Fatalf("scoped %+v\nfull %+v\ncatalog reads %d", scoped, full, agents.catalogReads)
	}
}

// A Codex that does not answer is not asked again for the longer list.
func TestCodexTimeoutDoesNotStartTheFullList(t *testing.T) {
	for _, hung := range []string{"plugin marketplace list --json", "plugin list --marketplace team --json"} {
		agents := &fakeAgents{markets: map[string]map[string]string{"codex": {"team": "/team"}}}
		s := agents.service(t)
		run := s.Run
		s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
			if strings.Join(args, " ") == hung {
				return nil, agentError{key: "plugins.error.timeout", message: "codex timed out"}
			}
			return run(ctx, dir, env, bin, args...)
		}
		h := s.boundHost(t.Context(), "codex")
		if h.ErrorKey != "plugins.error.timeout" || agents.catalogReads != 0 {
			t.Fatalf("%s: %+v, catalog reads %d", hung, h, agents.catalogReads)
		}
	}
}

// A Codex account lists its own marketplaces the same way.
func TestCodexAccountSkipsTheRemoteCatalog(t *testing.T) {
	agents := &fakeAgents{
		installed: map[string][]Installed{"codex": {{PluginID: "demo@team", Installed: true}}},
		markets:   map[string]map[string]string{"codex": {"team": "/team"}},
	}
	s := agents.service(t)
	s.Accounts = map[string]Account{"codex-work": {Agent: "codex", Dir: t.TempDir()}}
	h := s.boundHost(t.Context(), "codex-work")
	if h.Error != "" || len(h.Installed) != 1 || agents.catalogReads != 0 {
		t.Fatalf("%+v, catalog reads %d", h, agents.catalogReads)
	}
}

// Wherever a plugin of the catalog is recorded, looking it up reads the catalog.
func TestCodexReadsTheRemoteCatalogForEveryRecordOfItsPlugin(t *testing.T) {
	id := "gmail@" + codexCatalogMarket
	record := &receipt{Binding: Binding{ID: id}}
	state := func(b localBinding) document {
		return document{state: localState{Bindings: map[string]map[string]localBinding{"gmail": {"codex": b}}}}
	}
	for name, d := range map[string]document{
		"declared native ID": {intent: map[string]packageDeclaration{"gmail": {Bindings: map[string]declaration{"codex": {Native: id}}}}},
		"legacy config":      {legacy: map[string]Package{"gmail": {Bindings: map[string]Binding{"codex": {ID: id}}}}},
		"applied receipt":    state(localBinding{Applied: record}),
		"pending receipt":    state(localBinding{Pending: record}),
		"legacy receipt":     state(localBinding{Legacy: record}),
	} {
		if (&Service{}).skipsCatalog("codex", d.boundIDs("codex")) {
			t.Errorf("%s: skipped the catalog", name)
		}
	}
}

// A check does not wait for the page's read of everything installed, which may be downloading
// the catalog.
func TestCodexCheckDoesNotJoinThePageRead(t *testing.T) {
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Plugin: "demo", Targets: []string{"codex"}})
	s.HostReads = &HostReads{}
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go s.HostReads.read(context.Background(), "\x00codex\x00\x00\x00\x00", func(context.Context) Host {
		close(started)
		<-release
		return Host{Target: "codex"}
	})
	<-started
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	p, err := s.Preview(ctx, Request{Action: "check"})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
		t.Fatalf("%+v %v", p, err)
	}
}

// Naming the bound packages, which update --all and remove do before they plan, asks no Agent.
func TestBoundPackagesAsksNoAgent(t *testing.T) {
	s := &Service{ConfigPath: filepath.Join(t.TempDir(), "config.yaml"), StateDir: t.TempDir(), Run: func(context.Context, string, []string, string, ...string) ([]byte, error) {
		t.Error("asked an Agent")
		return nil, ErrCLIMissing
	}}
	writeFile(t, filepath.Dir(s.ConfigPath), "config.yaml", "plugins:\n  version: 2\n  packages:\n    demo:\n      source: owner/repo\n      bindings:\n        codex:\n          source: owner/repo\n          plugin: demo\n")
	packages, err := s.BoundPackages(t.Context())
	if err != nil || len(packages["demo"].Bindings) != 1 {
		t.Fatalf("%+v %v", packages, err)
	}
}
