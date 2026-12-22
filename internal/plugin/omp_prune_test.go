package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ompLeftBehind reinstalls a plugin into a fresh identity, as an update does, and returns the
// old marketplace, its cache folder and snapshot, and the new marketplace.
func ompLeftBehind(t *testing.T, project ...bool) (*Service, *fakeAgents, string, string, string, string) {
	t.Helper()
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	if len(project) > 0 && project[0] {
		s.ProjectRoot = filepath.Join(os.Getenv("HOME"), "project")
		s.ConfigPath = filepath.Join(s.ProjectRoot, ".skillshare", "config.yaml")
	}
	source := fixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"omp"}})
	old := agents.installed["omp"][0].ID
	cache := ompCachePath(ompDefaultCacheRoot(), old, "1.0.0")
	writeFile(t, cache, "package.json", `{"name":"demo","version":"1.0.0"}`)
	agents.installed["omp"] = nil
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"omp"}})
	_, oldMarket, _ := strings.Cut(old, "@")
	_, newMarket, _ := strings.Cut(agents.installed["omp"][0].ID, "@")
	if oldMarket == newMarket {
		t.Fatalf("reinstall kept identity %s", old)
	}
	agents.commands = nil
	return s, agents, oldMarket, cache, filepath.Join(s.managedRoot(), oldMarket), newMarket
}

func pruneNames(entries []OMPPruneEntry) []string {
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Marketplace)
	}
	return names
}

func TestOMPPruneRemovesOnlyUnusedIdentities(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			pruneOnlyUnused(t, project)
		})
	}
}

func pruneOnlyUnused(t *testing.T, project bool) {
	s, agents, oldMarket, cache, snapshot, newMarket := ompLeftBehind(t, project)
	ctx := context.Background()
	preview, err := s.PruneOMP(ctx, "omp", true)
	if err != nil || !slices.Equal(pruneNames(preview.Removed), []string{oldMarket}) || !slices.Equal(pruneNames(preview.Kept), []string{newMarket}) {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	if len(agents.commands) != 0 || plainDir(cache) != nil || plainDir(snapshot) != nil {
		t.Fatalf("dry run changed something: %v", agents.commands)
	}
	result, err := s.PruneOMP(ctx, "omp", false)
	if err != nil || len(result.Removed) != 1 {
		t.Fatalf("prune: %+v %v", result, err)
	}
	if !slices.Equal(agents.commands, []string{"omp plugin marketplace remove " + oldMarket}) {
		t.Fatalf("commands: %v", agents.commands)
	}
	for _, gone := range []string{cache, snapshot} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s remains: %v", gone, err)
		}
	}
	if plainDir(filepath.Join(s.managedRoot(), newMarket)) != nil {
		t.Fatal("the installed identity's snapshot was removed")
	}
}

// Another project, known only from OMP's index or another configuration's receipts, keeps
// the cache it registers or links.
func TestOMPPruneKeepsWhatAnotherProjectUses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, s *Service, project, cache string)
	}{
		{"indexed registry", func(t *testing.T, s *Service, project, cache string) {
			writeFile(t, filepath.Join(project, ".omp", "plugins"), "installed_plugins.json", `{"version":2,"plugins":{"other@elsewhere":[{"scope":"project","installPath":"`+cache+`","version":"1.0.0"}]}}`)
			writeFile(t, filepath.Dir(filepath.Dir(ompDefaultCacheRoot())), "project_registries.json", `{"version":1,"registries":["`+filepath.Join(project, ".omp", "plugins", "installed_plugins.json")+`"]}`)
		}},
		{"scoped link from another configuration's project", func(t *testing.T, s *Service, project, cache string) {
			modules := filepath.Join(project, ".omp", "plugins", "node_modules", "@team")
			if err := os.MkdirAll(modules, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(cache, filepath.Join(modules, "demo")); err != nil {
				t.Fatal(err)
			}
			store := `[\"omp\",\"x\",\"\",\"` + project + `\"]`
			writeFile(t, filepath.Join(s.StateDir, "plugins", "0123456789abcdef"), "state.json", `{"version":1,"bindings":{"demo":{"omp":{"applied":{"intent":"x","store":"`+store+`","binding":{"id":"demo@skillshare-other"}}}}}}`)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, agents, oldMarket, cache, snapshot, _ := ompLeftBehind(t)
			tc.setup(t, s, t.TempDir(), cache)
			result, err := s.PruneOMP(context.Background(), "omp", false)
			if err != nil || len(result.Removed) != 0 || !slices.Contains(pruneNames(result.Kept), oldMarket) {
				t.Fatalf("prune: %+v %v", result, err)
			}
			if len(agents.commands) != 0 || plainDir(cache) != nil || plainDir(snapshot) != nil {
				t.Fatalf("a used identity was removed: %v", agents.commands)
			}
		})
	}
}

// An update whose install failed after removing the old version leaves a pending receipt.
func TestOMPPruneKeepsAPendingIdentity(t *testing.T) {
	s, agents, oldMarket, cache, _, _ := ompLeftBehind(t)
	d, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	local := d.state.Bindings["demo"]["omp"]
	pending := *local.Applied
	pending.Binding.ID, pending.Action = "demo@"+oldMarket, "install"
	local.Pending = &pending
	d.state.Bindings["demo"]["omp"] = local
	raw, err := json.Marshal(d.state)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Dir(s.statePath()), "state.json", string(raw))
	result, err := s.PruneOMP(context.Background(), "omp", false)
	if err != nil || len(result.Removed) != 0 || len(agents.commands) != 0 || plainDir(cache) != nil {
		t.Fatalf("a pending identity was pruned: %+v %v %v", result, err, agents.commands)
	}
}

func TestOMPPruneKeepsEverythingWhenARegistryIsUnreadable(t *testing.T) {
	for name, file := range map[string][2]string{
		"duplicate keys":     {"installed_plugins.json", `{"version":2,"plugins":{},"plugins":{}}`},
		"another version":    {"installed_plugins.json", `{"version":3,"installs":{}}`},
		"no plugins map":     {"installed_plugins.json", `{"version":2}`},
		"index without list": {"project_registries.json", `{"version":2,"projects":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			s, agents, _, cache, _, _ := ompLeftBehind(t)
			writeFile(t, filepath.Dir(filepath.Dir(ompDefaultCacheRoot())), file[0], file[1])
			if _, err := s.PruneOMP(context.Background(), "omp", false); err == nil || !strings.Contains(err.Error(), "nothing was removed") {
				t.Fatalf("prune with an unreadable %s: %v", file[0], err)
			}
			if len(agents.commands) != 0 || plainDir(cache) != nil {
				t.Fatalf("removed despite an unreadable %s: %v", file[0], agents.commands)
			}
		})
	}
}

// A skillshare-* marketplace rooted elsewhere belongs to another configuration.
func TestOMPPruneLeavesAnotherConfigurationsMarketplace(t *testing.T) {
	s, agents, _, _, _, _ := ompLeftBehind(t)
	foreign := filepath.Join(t.TempDir(), "skillshare-0123456789abcdef")
	agents.market("omp")["skillshare-0123456789abcdef"] = foreign
	foreignCache := ompCachePath(ompDefaultCacheRoot(), "demo@skillshare-0123456789abcdef", "1.0.0")
	writeFile(t, foreignCache, "package.json", `{}`)
	result, err := s.PruneOMP(context.Background(), "omp", false)
	if err != nil || slices.Contains(pruneNames(result.Removed), "skillshare-0123456789abcdef") {
		t.Fatalf("prune: %+v %v", result, err)
	}
	if plainDir(foreignCache) != nil || slices.Contains(agents.commands, "omp plugin marketplace remove skillshare-0123456789abcdef") {
		t.Fatalf("another configuration's marketplace was removed: %v", agents.commands)
	}
}

// A linked cache folder would make prune delete inside the link's target.
func TestOMPPruneRefusesALinkedCacheRoot(t *testing.T) {
	s, agents, _, _, _, _ := ompLeftBehind(t)
	cacheRoot := ompDefaultCacheRoot()
	moved := filepath.Join(t.TempDir(), "plugins")
	if err := os.Rename(cacheRoot, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, cacheRoot); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadDir(moved)
	if _, err := s.PruneOMP(context.Background(), "omp", false); err == nil {
		t.Fatal("pruned through a linked cache folder")
	}
	after, _ := os.ReadDir(moved)
	if len(agents.commands) != 0 || len(after) != len(before) {
		t.Fatalf("removed through a linked cache folder: %v", agents.commands)
	}
}
