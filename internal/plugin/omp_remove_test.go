package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func ompRemovalFixture(t *testing.T, project bool) (*Service, Binding, string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{"XDG_DATA_HOME", "PI_CONFIG_DIR", "PI_CODING_AGENT_DIR", "OMP_PROFILE", "PI_PROFILE"} {
		t.Setenv(key, "")
	}
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	root := filepath.Join(home, ".omp", "plugins")
	scope := "user"
	if project {
		s.ProjectRoot = filepath.Join(home, "project")
		root = filepath.Join(s.ProjectRoot, ".omp", "plugins")
		scope = "project"
	}
	b := Binding{ID: "demo@team", Version: "1.0.0"}
	cache := ompCachePath(filepath.Join(home, ".omp", "plugins", "cache", "plugins"), b.ID, b.Version)
	writeFile(t, cache, "package.json", `{"name":"demo-runtime","version":"1.0.0"}`)
	writeFile(t, cache, "sentinel.txt", "other projects still need this")
	writeFile(t, root, "installed_plugins.json", `{"version":2,"opaque":9007199254740993,"plugins":{"demo@team":[{"scope":"`+scope+`","installPath":`+strconv.Quote(cache)+`,"version":"1.0.0"}]}}`)
	writeFile(t, root, "omp-plugins.lock.json", `{"version":1,"plugins":{"demo-runtime":{"version":"1.0.0","enabled":true},"other":{"enabled":false}},"settings":{"demo-runtime":{"token":"KEEP"},"other":{"opaque":9007199254740993}}}`)
	if err := os.MkdirAll(filepath.Join(root, "node_modules"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cache, filepath.Join(root, "node_modules", "demo-runtime")); err != nil {
		t.Fatal(err)
	}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		switch strings.Join(args, " ") {
		case "--version":
			return []byte("omp/18.8.7"), nil
		case "plugin marketplace list":
			return []byte("No marketplaces configured\n"), nil
		case "plugin uninstall --help":
			return []byte("uninstall"), nil
		case "plugin list --json":
			raw, err := os.ReadFile(filepath.Join(root, "installed_plugins.json"))
			if err != nil {
				return nil, err
			}
			var reg struct {
				Plugins map[string]json.RawMessage `json:"plugins"`
			}
			if err := json.Unmarshal(raw, &reg); err != nil {
				return nil, err
			}
			list := []any{}
			for id, entries := range reg.Plugins {
				list = append(list, map[string]any{"id": id, "scope": scope, "entries": entries})
			}
			return json.Marshal(map[string]any{"npm": []any{}, "marketplace": list})
		default:
			t.Fatalf("unsafe native command: %v", args)
			return nil, nil
		}
	}
	applyPluginRequest(t, s, Request{Action: "import", From: "omp", Plugin: b.ID})
	return s, b, root, cache
}

func TestOMPRemoveRetainsCacheUsedByInvisibleProject(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "user", true: "project"}[project], func(t *testing.T) {
			s, _, root, cache := ompRemovalFixture(t, project)
			foreign := filepath.Join(t.TempDir(), ".omp", "plugins")
			writeFile(t, foreign, "installed_plugins.json", `{"version":2,"plugins":{"demo@team":[{"installPath":`+strconv.Quote(cache)+`}]}}`)
			if err := os.MkdirAll(filepath.Join(foreign, "node_modules"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(cache, filepath.Join(foreign, "node_modules", "demo-runtime")); err != nil {
				t.Fatal(err)
			}
			applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
			reg, err := os.ReadFile(filepath.Join(root, "installed_plugins.json"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(reg), "demo@team") || !strings.Contains(string(reg), "9007199254740993") {
				t.Fatalf("registry: %s", reg)
			}
			lock, err := os.ReadFile(filepath.Join(root, "omp-plugins.lock.json"))
			if err != nil {
				t.Fatal(err)
			}
			var cfg struct {
				Plugins  map[string]json.RawMessage
				Settings map[string]json.RawMessage
			}
			if err := json.Unmarshal(lock, &cfg); err != nil {
				t.Fatal(err)
			}
			if _, ok := cfg.Plugins["demo-runtime"]; ok || len(cfg.Plugins) != 1 || !strings.Contains(string(cfg.Settings["demo-runtime"]), "KEEP") {
				t.Fatalf("runtime config: %s", lock)
			}
			if _, err := os.Lstat(filepath.Join(root, "node_modules", "demo-runtime")); !os.IsNotExist(err) {
				t.Fatalf("runtime link survived: %v", err)
			}
			if data, err := os.ReadFile(filepath.Join(foreign, "node_modules", "demo-runtime", "sentinel.txt")); err != nil || string(data) != "other projects still need this" {
				t.Fatalf("foreign project damaged: %s %v", data, err)
			}
			if _, err := os.Stat(filepath.Join(cache, "package.json")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The removal revision feeds the plan revision that apply compares with its
// preview, so it must not depend on map iteration order.
func TestOMPRemovalRevisionIsDeterministic(t *testing.T) {
	s, b, root, cache := ompRemovalFixture(t, false)
	entries := []string{`"demo@team":[{"scope":"user","installPath":` + strconv.Quote(cache) + `,"version":"1.0.0"}]`}
	for _, name := range []string{"a", "b", "c", "d"} {
		other := ompCachePath(filepath.Dir(cache), name+"@team", "1.0.0")
		writeFile(t, other, "package.json", `{"name":"`+name+`-runtime"}`)
		entries = append(entries, `"`+name+`@team":[{"scope":"user","installPath":`+strconv.Quote(other)+`,"version":"1.0.0"}]`)
	}
	writeFile(t, root, "installed_plugins.json", `{"version":2,"plugins":{`+strings.Join(entries, ",")+`}}`)
	want := ""
	for range 20 {
		p, err := s.ompRemovalPlan(b, filepath.Dir(cache))
		if err != nil {
			t.Fatal(err)
		}
		if want == "" {
			want = p.revision
		} else if p.revision != want {
			t.Fatalf("revision changed between identical plans: %s != %s", p.revision, want)
		}
	}
}

func TestOMPRemovalRefusesForeignLinkAndStaleNativeFile(t *testing.T) {
	s, _, root, _ := ompRemovalFixture(t, false)
	r := Request{Action: "remove", Name: "demo"}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	writeFile(t, root, "omp-plugins.lock.json", `{"plugins":{"demo-runtime":{"enabled":false}},"settings":{"concurrent":"KEEP"}}`)
	if _, err := s.Apply(context.Background(), r, p.Revision); err == nil {
		t.Fatal("stale plan applied")
	}
	link := filepath.Join(root, "node_modules", "demo-runtime")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	foreign := t.TempDir()
	if err := os.Symlink(foreign, link); err != nil {
		t.Fatal(err)
	}
	p, err = s.Preview(context.Background(), r)
	if err != nil || !p.Blocked {
		t.Fatalf("foreign link allowed: %+v %v", p, err)
	}
	if got, err := os.Readlink(link); err != nil || got != foreign {
		t.Fatalf("foreign link changed: %s %v", got, err)
	}
}

func TestOMPRemovalRefusesUnsafeMetadata(t *testing.T) {
	for name, corrupt := range map[string]func(*testing.T, string){
		"duplicate keys": func(t *testing.T, root string) {
			writeFile(t, root, "omp-plugins.lock.json", `{"plugins":{},"plugins":{"demo-runtime":{}}}`)
		},
		"invalid JSON": func(t *testing.T, root string) { writeFile(t, root, "omp-plugins.lock.json", `{broken`) },
		"unknown registry": func(t *testing.T, root string) {
			writeFile(t, root, "installed_plugins.json", `{"version":99,"plugins":{}}`)
		},
		"npm ownership": func(t *testing.T, root string) {
			writeFile(t, root, "package.json", `{"dependencies":{"demo-runtime":"1.0.0"}}`)
		},
		"real module directory": func(t *testing.T, root string) {
			link := filepath.Join(root, "node_modules", "demo-runtime")
			if err := os.Remove(link); err != nil {
				t.Fatal(err)
			}
			writeFile(t, link, "keep.txt", "KEEP")
		},
		"linked metadata": func(t *testing.T, root string) {
			file := filepath.Join(root, "omp-plugins.lock.json")
			if err := os.Remove(file); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "config.json")
			writeFile(t, filepath.Dir(target), "config.json", `{"plugins":{}}`)
			if err := os.Symlink(target, file); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, root, cache := ompRemovalFixture(t, false)
			corrupt(t, root)
			before, err := os.ReadFile(filepath.Join(root, "installed_plugins.json"))
			if err != nil {
				t.Fatal(err)
			}
			p, err := s.Preview(context.Background(), Request{Action: "remove", Name: "demo"})
			if err != nil || !p.Blocked || p.Changes[0].MessageKey != "plugins.error.ompRemovalSafety" {
				t.Fatalf("unsafe removal: %+v %v", p, err)
			}
			after, err := os.ReadFile(filepath.Join(root, "installed_plugins.json"))
			if err != nil || string(before) != string(after) {
				t.Fatal("preview changed registration")
			}
			if _, err := os.Stat(filepath.Join(cache, "sentinel.txt")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOMPRemovalRejectsUnverifiedNativeIdentity(t *testing.T) {
	for _, variant := range []string{"scope", "relative", "foreign path", "unsafe version", "duplicate"} {
		t.Run(variant, func(t *testing.T) {
			s, b, root, cache := ompRemovalFixture(t, false)
			scope, path, version := "user", cache, "1.0.0"
			switch variant {
			case "scope":
				scope = "project"
			case "relative":
				path = "relative"
			case "foreign path":
				path = filepath.Join(t.TempDir(), "foreign")
			case "unsafe version":
				version = "nested/other"
				path = ompCachePath(filepath.Join(os.Getenv("HOME"), ".omp/plugins/cache/plugins"), b.ID, version)
				writeFile(t, path, "package.json", `{"name":"demo-runtime","version":"nested/other"}`)
				link := filepath.Join(root, "node_modules", "demo-runtime")
				if err := os.Remove(link); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path, link); err != nil {
					t.Fatal(err)
				}
			}
			entry := map[string]string{"scope": scope, "installPath": path, "version": version}
			entries := []any{entry}
			if variant == "duplicate" {
				entries = append(entries, entry)
			}
			raw, _ := json.Marshal(map[string]any{"version": 2, "plugins": map[string]any{b.ID: entries}})
			writeFile(t, root, "installed_plugins.json", string(raw))
			same := unchanged(t, filepath.Join(root, "installed_plugins.json"), filepath.Join(root, "omp-plugins.lock.json"))
			if _, err := s.ompRemovalPlan(b, filepath.Join(os.Getenv("HOME"), ".omp/plugins/cache/plugins")); err == nil {
				t.Fatal("unverified identity accepted")
			}
			same()
		})
	}
}

func TestOMPReinstallAllocatesFreshIdentityWithoutTouchingRetainedCache(t *testing.T) {
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	source := fixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"omp"}})
	old := agents.installed["omp"][0].ID
	cache := ompCachePath(ompDefaultCacheRoot(), old, "1.0.0")
	writeFile(t, cache, "package.json", `{"name":"demo","version":"1.0.0"}`)
	writeFile(t, cache, "keep.txt", "another project uses this")
	agents.installed["omp"] = nil
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
	agents.commands = nil
	r := Request{Action: "add", Source: source, Targets: []string{"omp"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked || p.Changes[0].ID == old || p.Changes[0].MessageKey != "plugins.note.ompFreshCache" {
		t.Fatalf("reinstall: %+v %v", p, err)
	}
	again, err := s.Preview(context.Background(), r)
	if err != nil || again.Revision != p.Revision {
		t.Fatalf("unstable preview: %+v %v", again, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	if len(agents.commands) != 2 || !strings.HasPrefix(agents.commands[1], "omp plugin install "+p.Changes[0].ID) {
		t.Fatalf("commands: %v", agents.commands)
	}
	if data, err := os.ReadFile(filepath.Join(cache, "keep.txt")); err != nil || string(data) != "another project uses this" {
		t.Fatalf("retained cache changed: %s %v", data, err)
	}
}

func TestOMPRemovalResumesAfterRegistryWasAlreadyRemoved(t *testing.T) {
	s, _, root, _ := ompRemovalFixture(t, false)
	writeFile(t, root, "installed_plugins.json", `{"version":2,"plugins":{}}`)
	applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
	if _, err := os.Lstat(filepath.Join(root, "node_modules", "demo-runtime")); !os.IsNotExist(err) {
		t.Fatalf("partial removal link remained: %v", err)
	}
	t.Run("forget after native uninstall with another plugin", func(t *testing.T) {
		s, _, root, cache := ompRemovalFixture(t, false)
		writeFile(t, root, "installed_plugins.json", `{"version":2,"plugins":{}}`)
		lock := `{"plugins":{"other":{"enabled":false}},"settings":{"other":{"keep":true}}}`
		writeFile(t, root, "omp-plugins.lock.json", lock)
		writeFile(t, root, "node_modules/other/keep.txt", "KEEP")
		for _, path := range []string{filepath.Join(root, "node_modules", "demo-runtime"), filepath.Join(cache, "package.json"), filepath.Join(cache, "sentinel.txt"), cache} {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
		r := Request{Action: "remove", Name: "demo"}
		p, err := s.Preview(context.Background(), r)
		if err != nil || p.Blocked || p.Changes[0].Action != "forget" {
			t.Fatalf("native-uninstalled binding cannot be forgotten: %+v %v", p, err)
		}
		if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(filepath.Join(root, "omp-plugins.lock.json")); err != nil || string(data) != lock {
			t.Fatalf("forget changed unrelated runtime state: %s %v", data, err)
		}
		if data, err := os.ReadFile(filepath.Join(root, "node_modules", "other", "keep.txt")); err != nil || string(data) != "KEEP" {
			t.Fatalf("forget damaged another plugin: %s %v", data, err)
		}
		inv, err := s.Packages()
		if err != nil || len(inv.Packages) != 0 {
			t.Fatalf("forgotten binding remained: %+v %v", inv, err)
		}
	})
}

func TestOMPDisabledRemovedTargetIsQuietNoop(t *testing.T) {
	s, _, _, _ := ompRemovalFixture(t, false)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"omp"}})
	applyPluginRequest(t, s, Request{Action: "sync"})
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Changes) != 1 || p.Changes[0].Action != "noop" || p.Changes[0].Message != "" || p.Changes[0].Guidance {
		t.Fatalf("idle removal shown as work: %+v", p)
	}
}

// A plugin without a package.json leaves nothing that names its runtime package once it is
// removed, while the cache stays. Its binding must still be left alone or forgotten.
func TestOMPRemovedPluginWithoutManifestIsForgotten(t *testing.T) {
	removed := func(t *testing.T) (*Service, string, string) {
		s, _, root, cache := ompRemovalFixture(t, false)
		if err := os.Remove(filepath.Join(cache, "package.json")); err != nil {
			t.Fatal(err)
		}
		applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"omp"}})
		applyPluginRequest(t, s, Request{Action: "sync"})
		return s, root, cache
	}
	t.Run("sync", func(t *testing.T) {
		s, _, _ := removed(t)
		p, err := s.Preview(context.Background(), Request{Action: "sync"})
		if err != nil || p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
			t.Fatalf("second sync: %+v %v", p, err)
		}
	})
	t.Run("remove", func(t *testing.T) {
		s, _, cache := removed(t)
		applyPluginRequest(t, s, Request{Action: "remove", Name: "demo"})
		if inv, err := s.Packages(); err != nil || len(inv.Packages) != 0 {
			t.Fatalf("binding remained: %+v %v", inv, err)
		}
		if _, err := os.Stat(filepath.Join(cache, "sentinel.txt")); err != nil {
			t.Fatal("shared cache changed", err)
		}
	})
	for file, body := range map[string]string{
		"installed_plugins.json": `{"version":2,"plugins":{"demo@team":[{"scope":"user","installPath":%q,"version":"1.0.0"}]}}`,
		"omp-plugins.lock.json":  `{"plugins":{"demo":{"enabled":true}},"settings":{"cache":%q}}`,
	} {
		t.Run("still in "+file, func(t *testing.T) {
			s, root, cache := removed(t)
			writeFile(t, root, file, fmt.Sprintf(body, cache))
			p, err := s.Preview(context.Background(), Request{Action: "remove", Name: "demo"})
			if err != nil || !p.Blocked || p.Changes[0].MessageKey != "plugins.error.ompRemovalSafety" {
				t.Fatalf("an installation OMP still records was forgotten: %+v %v", p, err)
			}
		})
	}
	for _, name := range []string{"demo-runtime", "@scope/demo-runtime"} {
		t.Run("link left: "+name, func(t *testing.T) {
			s, root, cache := removed(t)
			link := filepath.Join(root, "node_modules", filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(cache, link); err != nil {
				t.Fatal(err)
			}
			p, err := s.Preview(context.Background(), Request{Action: "remove", Name: "demo"})
			if err != nil || !p.Blocked || p.Changes[0].MessageKey != "plugins.error.ompRemovalSafety" {
				t.Fatalf("a link without an owner was ignored: %+v %v", p, err)
			}
		})
	}
}
