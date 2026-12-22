package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type bunCall struct{ dir, command string }

const depsPackage = `{"name":"demo-runtime","version":"1.0.0","dependencies":{"parse5":"^7.0.0"}}`

// ompDependencyFixture installs demo-runtime into OMP, then gives its source the package.json
// under test. bun is not found while missing is set, and install fails while failInstall is
// set; a successful install leaves parse5 in the cache's node_modules, as bun does.
func ompDependencyFixture(t *testing.T, project bool, pkg string, missing, failInstall *bool) (*Service, string, *[]bunCall) {
	t.Helper()
	s, source, root, _ := ompSourceChangeFixture(t, project, "demo-runtime")
	writeFile(t, source, "package.json", pkg)
	calls := &[]bunCall{}
	run := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if bin != "bun" {
			return run(ctx, dir, env, bin, args...)
		}
		command := strings.Join(args, " ")
		*calls = append(*calls, bunCall{dir, command})
		if missing != nil && *missing {
			return nil, agentError{cause: ErrCLIMissing, key: "plugins.error.cliMissing", message: "bun CLI is not installed"}
		}
		if command == "--version" {
			return []byte("1.4.5"), nil
		}
		if failInstall != nil && *failInstall {
			return nil, agentError{key: "plugins.error.commandFailed", message: "bun command failed"}
		}
		writeFile(t, filepath.Join(dir, "node_modules", "parse5"), "package.json", `{"name":"parse5"}`)
		return nil, nil
	}
	return s, root, calls
}

func bunInstalls(calls []bunCall) []bunCall {
	var installs []bunCall
	for _, c := range calls {
		if c.command != "--version" {
			installs = append(installs, c)
		}
	}
	return installs
}

// Issue #1152: OMP copies a marketplace plugin into its cache without installing the
// packages it imports, so the plugin fails to load until they are installed there.
func TestOMPInstallsPluginDependenciesInItsCache(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprintf("project=%t", project), func(t *testing.T) {
			s, root, calls := ompDependencyFixture(t, project, depsPackage, nil, nil)
			r := Request{Action: "update", Name: "demo"}
			p, err := s.Preview(context.Background(), r)
			if err != nil || p.Blocked || len(p.Changes) != 2 || p.Changes[1].MessageKey != "plugins.note.ompFreshCacheDependencies" {
				t.Fatalf("plan does not say it installs dependencies: %+v %v", p, err)
			}
			if installs := bunInstalls(*calls); len(installs) != 0 {
				t.Fatalf("preview installed dependencies: %+v", installs)
			}
			if result, err := s.Apply(context.Background(), r, p.Revision); err != nil {
				t.Fatalf("update failed: %+v %v", result, err)
			}
			cache, err := os.Readlink(filepath.Join(root, "node_modules", "demo-runtime"))
			if err != nil {
				t.Fatal(err)
			}
			want := []bunCall{{cache, "install --production --omit=peer --ignore-scripts"}}
			if got := bunInstalls(*calls); len(got) != 1 || got[0] != want[0] {
				t.Fatalf("bun calls = %+v, want %+v", got, want)
			}
		})
	}
}

// Dev and peer dependencies are not needed at runtime: OMP supplies the Pi runtime itself.
func TestOMPInstallSkipsBunWithoutRuntimeDependencies(t *testing.T) {
	s, _, calls := ompDependencyFixture(t, false, `{"name":"demo-runtime","version":"1.0.0","devDependencies":{"typescript":"^5"},"peerDependencies":{"@earendil-works/pi-coding-agent":"*"}}`, nil, nil)
	r := Request{Action: "update", Name: "demo"}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked {
		t.Fatalf("update blocked: %+v %v", p, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 0 {
		t.Fatalf("bun ran for a plugin without runtime dependencies: %+v", *calls)
	}
}

func TestOMPInstallWithDependenciesNeedsBun(t *testing.T) {
	missing := true
	s, _, _ := ompDependencyFixture(t, false, depsPackage, &missing, nil)
	p, err := s.Preview(context.Background(), Request{Action: "update", Name: "demo"})
	if err != nil || !p.Blocked || p.Changes[len(p.Changes)-1].MessageKey != "plugins.error.ompBunMissing" {
		t.Fatalf("install without bun was not blocked: %+v %v", p, err)
	}
}

// A plugin OMP registered without its dependencies would fail at OMP's next start. Undo
// this scope's registration so a later sync installs it again into a fresh cache.
func TestOMPDependencyFailureUndoesTheInstall(t *testing.T) {
	fail := true
	s, root, calls := ompDependencyFixture(t, false, depsPackage, nil, &fail)
	r := Request{Action: "update", Name: "demo"}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked {
		t.Fatalf("update blocked: %+v %v", p, err)
	}
	result, err := s.Apply(context.Background(), r, p.Revision)
	if err == nil || result.Results[len(result.Results)-1].MessageKey != "plugins.error.ompDependencies" {
		t.Fatalf("failed dependency install was not reported: %+v %v", result, err)
	}
	if _, err := os.Lstat(filepath.Join(root, "node_modules", "demo-runtime")); !os.IsNotExist(err) {
		t.Fatalf("runtime link left for a plugin without dependencies: %v", err)
	}
	if reg := readJSON(t, filepath.Join(root, "installed_plugins.json")); len(reg["plugins"].(map[string]any)) != 0 {
		t.Fatalf("registration left for a plugin without dependencies: %v", reg)
	}
	failed := bunInstalls(*calls)[0].dir
	if _, err := os.Stat(filepath.Join(failed, "package.json")); err != nil {
		t.Fatal("undo removed the shared cache", err)
	}

	fail = false
	p, err = s.Preview(context.Background(), Request{Action: "sync", Name: "demo"})
	if err != nil || p.Blocked {
		t.Fatalf("retry blocked: %+v %v", p, err)
	}
	if result, err := s.Apply(context.Background(), Request{Action: "sync", Name: "demo"}, p.Revision); err != nil {
		t.Fatalf("retry failed: %+v %v", result, err)
	}
	if installs := bunInstalls(*calls); len(installs) != 2 || installs[1].dir == failed {
		t.Fatalf("retry did not install into a fresh cache: %+v", installs)
	}
}

// A crash during bun, after omp registered the plugin, leaves a pending install with only some
// of its dependencies. Sync adopts it and installs the rest; without bun it adopts it as it is.
func TestOMPAdoptedPendingInstallInstallsDependencies(t *testing.T) {
	missing := false
	s, root, calls := ompDependencyFixture(t, false, depsPackage, &missing, nil)
	applyPluginRequest(t, s, Request{Action: "update", Name: "demo"})
	cache, err := os.Readlink(filepath.Join(root, "node_modules", "demo-runtime"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(cache, "node_modules", "parse5")); err != nil {
		t.Fatal(err)
	}
	d := readState(t, s)
	local := d.state.Bindings["demo"]["omp"]
	local.Pending = local.Applied
	local.Pending.Action = "install"
	local.Applied = nil
	d.putLocal("demo", "omp", local)
	if err := s.saveState(d); err != nil {
		t.Fatal(err)
	}
	missing = true
	applyPluginRequest(t, s, Request{Action: "sync"})
	if got := hostPackages(t, s)["demo"].Bindings["omp"]; got.Pending != "" {
		t.Fatalf("pending install not adopted without bun: %+v", got)
	}
	if _, err := os.Lstat(filepath.Join(root, "node_modules", "demo-runtime")); err != nil {
		t.Fatal("adoption without bun removed the plugin", err)
	}
	missing = false
	*calls = nil
	applyPluginRequest(t, s, Request{Action: "sync"})
	if installs := bunInstalls(*calls); len(installs) != 1 || installs[0].dir != cache {
		t.Fatalf("sync did not install the missing dependency: %+v", installs)
	}
}

// A first install keeps OMP's own cache identity, so its plan names only the bun step.
func TestOMPFirstInstallPlanNamesDependencies(t *testing.T) {
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	source := fixture(t)
	writeFile(t, source, "package.json", depsPackage)
	run := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if bin == "bun" {
			return []byte("1.4.5"), nil
		}
		return run(ctx, dir, env, bin, args...)
	}
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: source, Targets: []string{"omp"}})
	if err != nil || p.Blocked || p.Changes[0].MessageKey != "plugins.note.ompDependencies" {
		t.Fatalf("plan does not name the bun step: %+v %v", p, err)
	}
}

// ompMissingDependencies installs demo with its dependencies, then empties its cache of
// them, as an install by a Skillshare without the bun step left it.
func ompMissingDependencies(t *testing.T, project bool, missing, fail *bool) (*Service, string, *[]bunCall) {
	t.Helper()
	s, root, calls := ompDependencyFixture(t, project, depsPackage, missing, fail)
	applyPluginRequest(t, s, Request{Action: "update", Name: "demo"})
	cache, err := os.Readlink(filepath.Join(root, "node_modules", "demo-runtime"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(cache, "node_modules")); err != nil {
		t.Fatal(err)
	}
	*calls = nil
	return s, cache, calls
}

func TestOMPSyncInstallsMissingDependencies(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, r := range []Request{{Action: "sync"}, {Action: "update", Name: "demo"}} {
			t.Run(fmt.Sprintf("project=%t/%s", project, r.Action), func(t *testing.T) {
				s, cache, calls := ompMissingDependencies(t, project, nil, nil)
				p, err := s.Preview(context.Background(), r)
				if err != nil || p.Blocked || len(p.Changes) != 1 || !p.Changes[0].Guidance || p.Changes[0].MessageKey != "plugins.note.ompDependenciesMissing" {
					t.Fatalf("plan does not name the missing dependencies: %+v %v", p, err)
				}
				if installs := bunInstalls(*calls); len(installs) != 0 {
					t.Fatalf("preview installed dependencies: %+v", installs)
				}
				result, err := s.Apply(context.Background(), r, p.Revision)
				if err != nil || result.Results[0].Status != "unchanged" || result.Results[0].MessageKey != "plugins.outcome.ompDependenciesInstalled" {
					t.Fatalf("%s failed: %+v %v", r.Action, result, err)
				}
				if installs := bunInstalls(*calls); len(installs) != 1 || installs[0].dir != cache {
					t.Fatalf("bun calls = %+v, want one install in %s", installs, cache)
				}
				if p, err := s.Preview(context.Background(), r); err != nil || p.Changes[0].Guidance {
					t.Fatalf("installed dependencies still reported missing: %+v %v", p, err)
				}
			})
		}
	}
}

// The plugin was installed before, so a sync that cannot add its dependencies leaves it be,
// and without bun only says what is missing instead of blocking every other plugin.
func TestOMPSyncKeepsPluginWhenDependenciesCannotBeInstalled(t *testing.T) {
	missing, fail := false, false
	s, cache, _ := ompMissingDependencies(t, false, &missing, &fail)
	fail = true
	result, err := s.Apply(context.Background(), Request{Action: "sync"}, mustPreviewRevision(t, s, Request{Action: "sync"}))
	if err == nil || result.Results[0].Status != "failed" || result.Results[0].MessageKey != "plugins.error.ompDependenciesRepair" {
		t.Fatalf("failed dependency install was not reported: %+v %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(cache, "package.json")); err != nil {
		t.Fatal("failed repair removed the plugin's cache", err)
	}
	if got := hostPackages(t, s)["demo"].Bindings["omp"]; got.Pending != "" {
		t.Fatalf("failed repair left the binding pending: %+v", got)
	}

	missing = true
	p, err := s.Preview(context.Background(), Request{Action: "sync"})
	if err != nil || p.Blocked || p.Changes[0].Action != "noop" || p.Changes[0].MessageKey != "plugins.note.ompDependenciesNeedBun" {
		t.Fatalf("missing bun blocked sync or went unreported: %+v %v", p, err)
	}
}

// A disabled binding is left alone until sync uninstalls it, so update must not install
// its dependencies either.
func TestOMPUpdateSkipsRepairForDisabledPlugin(t *testing.T) {
	s, _, calls := ompMissingDependencies(t, false, nil, nil)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo", Targets: []string{"omp"}})
	r := Request{Action: "update", Name: "demo"}
	p, err := s.Preview(context.Background(), r)
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Guidance {
		t.Fatalf("disabled plugin planned a dependency repair: %+v %v", p, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	if installs := bunInstalls(*calls); len(installs) != 0 {
		t.Fatalf("bun ran for a disabled plugin: %+v", installs)
	}
}
