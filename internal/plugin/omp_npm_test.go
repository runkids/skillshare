package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ompNpmFixture is an OMP whose installs land the way OMP's do, and an npm registry that has
// published omp-tool 1.0.0.
func ompNpmFixture(t *testing.T, project bool) (*Service, string, *npmFixture) {
	t.Helper()
	s, root, _, emulate := ompFake(t, project)
	writeFile(t, root, "installed_plugins.json", `{"version":2,"plugins":{}}`)
	emulate()
	registry := newNpmFixture(t)
	registry.publish("omp-tool", "1.0.0", ompNpmPackage(t, "omp-tool", "1.0.0"))
	return s, root, registry
}

// Issue #1152: OMP installs an npm package from the tarball Skillshare downloaded and listed in
// the preview, through the same marketplace path as any other source.
func TestOMPInstallsAnNpmPackageFromItsTarball(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprintf("project=%t", project), func(t *testing.T) {
			s, root, _ := ompNpmFixture(t, project)
			applyPluginRequest(t, s, Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"omp"}})
			b := hostPackages(t, s)["omp-tool"].Bindings["omp"]
			if b.Source != "npm:omp-tool" || b.Plugin != "omp-tool" || b.Commit != "1.0.0" || !strings.HasPrefix(b.ID, "omp-tool@skillshare-") {
				t.Fatalf("binding: %+v", b)
			}
			if _, err := os.Stat(filepath.Join(root, "node_modules", "omp-tool", "index.js")); err != nil {
				t.Fatalf("OMP did not install the package: %v", err)
			}
			if p, err := s.Preview(context.Background(), Request{Action: "sync", Name: "omp-tool"}); err != nil || p.Changes[0].Action != "noop" {
				t.Fatalf("sync after add: %+v %v", p, err)
			}
		})
	}
}

// Review changes lists one version; a release published before Apply sends the user back to
// preview instead of installing a version nobody saw.
func TestOMPNpmApplyRefusesAReleaseItDidNotPreview(t *testing.T) {
	s, root, registry := ompNpmFixture(t, false)
	r := Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"omp"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	registry.publish("omp-tool", "1.1.0", ompNpmPackage(t, "omp-tool", "1.1.0"))
	if _, err := s.Apply(context.Background(), r, p.Revision); err == nil || !strings.Contains(err.Error(), "preview again") {
		t.Fatalf("apply after a new release: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "node_modules", "omp-tool")); !os.IsNotExist(err) {
		t.Fatalf("installed a version nobody previewed: %v", err)
	}
}

func TestOMPNpmPackageUpdateFollowsNpmReleases(t *testing.T) {
	s, root, registry := ompNpmFixture(t, false)
	applyPluginRequest(t, s, Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"omp"}})
	if p, err := s.Preview(context.Background(), Request{Action: "check", Name: "omp-tool"}); err != nil || p.Changes[0].Action != "noop" {
		t.Fatalf("check at the latest version: %+v %v", p, err)
	}
	registry.publish("omp-tool", "1.1.0", ompNpmPackage(t, "omp-tool", "1.1.0"))
	if p, err := s.Preview(context.Background(), Request{Action: "check", Name: "omp-tool"}); err != nil || p.Changes[0].Action != "update-available" {
		t.Fatalf("check after a release: %+v %v", p, err)
	}
	applyPluginRequest(t, s, Request{Action: "update", Name: "omp-tool"})
	if got := npmPackageVersion(filepath.Join(root, "node_modules", "omp-tool")); got != "1.1.0" {
		t.Fatalf("installed %s after update, want 1.1.0", got)
	}
	if b := hostPackages(t, s)["omp-tool"].Bindings["omp"]; b.Commit != "1.1.0" {
		t.Fatalf("binding after update: %+v", b)
	}
}

// An exact version is pinned: neither check nor update moves it.
func TestOMPPinnedNpmPackageStaysOnItsVersion(t *testing.T) {
	s, _, registry := ompNpmFixture(t, false)
	applyPluginRequest(t, s, Request{Action: "add", Source: "npm:omp-tool@1.0.0", Targets: []string{"omp"}})
	registry.publish("omp-tool", "1.1.0", ompNpmPackage(t, "omp-tool", "1.1.0"))
	if p, err := s.Preview(context.Background(), Request{Action: "check", Name: "omp-tool"}); err != nil || p.Changes[0].Action != "noop" {
		t.Fatalf("check of a pinned package: %+v %v", p, err)
	}
}

func TestOMPRefusesAnNpmRange(t *testing.T) {
	s, _, _ := ompNpmFixture(t, false)
	if _, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:omp-tool@^1.0.0", Targets: []string{"omp"}}); err == nil || !strings.Contains(err.Error(), "exact version") {
		t.Fatalf("range for OMP: %v", err)
	}
}

// Pi downloads the package itself; OMP installs Skillshare's copy. Both stay one package.
func TestNpmPackageForPiAndOMPIsOnePackage(t *testing.T) {
	s, _, _ := ompNpmFixture(t, false)
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"pi", "omp"}})
	if err != nil {
		t.Fatal(err)
	}
	byTarget := map[string]Change{}
	for _, c := range p.Changes {
		if c.Name != "omp-tool" {
			t.Fatalf("change under another package: %+v", c)
		}
		byTarget[c.Target] = c
	}
	if c := byTarget["pi"]; c.ID != "npm:omp-tool" || c.Binding.Source != "" {
		t.Fatalf("pi change: %+v", c)
	}
	if c := byTarget["omp"]; c.Action != "install" || c.Binding.Source != "npm:omp-tool" {
		t.Fatalf("omp change: %+v", c)
	}
}

// What add writes must load again: a declaration load rejects breaks the whole config.
func TestOMPNpmDeclarationLoadsAgain(t *testing.T) {
	s, _, _ := ompNpmFixture(t, false)
	applyPluginRequest(t, s, Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"omp"}})
	d := readState(t, s)
	if decl := d.intent["omp-tool"].Bindings["omp"]; decl.Source != "npm:omp-tool" || decl.Plugin != "omp-tool" {
		t.Fatalf("declaration: %+v", decl)
	}
}

// Issue #1152's own config: an OMP binding names only the npm source. Its plugin is the one the
// package's tarball provides, which add would have recorded.
func TestOMPNpmBindingWithoutPluginSyncs(t *testing.T) {
	s, root, registry := ompNpmFixture(t, false)
	registry.publish("@scope/omp-tool", "1.0.0", ompNpmPackage(t, "@scope/omp-tool", "1.0.0"))
	writeFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    omp-tool:\n      bindings:\n        omp:\n          source: npm:@scope/omp-tool\n")
	applyPluginRequest(t, s, Request{Action: "sync", Name: "omp-tool"})
	if b := hostPackages(t, s)["omp-tool"].Bindings["omp"]; b.Plugin != "scope-omp-tool" || b.Commit != "1.0.0" {
		t.Fatalf("binding: %+v", b)
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules", "@scope", "omp-tool", "index.js")); err != nil {
		t.Fatalf("OMP did not install the package: %v", err)
	}
}

// Pi's import of an npm package must not be managed with the recipe OMP recorded for the
// package: Pi would lose its package and get nothing back. npm packages offer no manage.
func TestNpmImportIsNotManagedWithTheOMPRecipe(t *testing.T) {
	d := &document{
		intent:   map[string]packageDeclaration{"foo": {Source: "npm:foo", Plugin: "foo", Bindings: map[string]declaration{"pi": {Imported: true}, "omp": {Source: "npm:foo", Plugin: "foo"}}}},
		packages: map[string]Package{"foo": {Bindings: map[string]Binding{"pi": {ID: "npm:foo", Imported: true}}}},
	}
	if _, ok := d.manageRecipe("foo", "pi"); ok {
		t.Fatal("Pi's npm import was offered OMP's recipe")
	}
}

// A Pi package without extensions has nothing OMP can load; the OMP row says so, and Pi's
// row is still previewed.
func TestOMPRowIsBlockedForAnNpmPackageWithoutExtensions(t *testing.T) {
	s, _, registry := ompNpmFixture(t, false)
	registry.publish("skills-only", "1.0.0", npmTarball(t, []tarEntry{{name: "package/package.json", body: `{"name":"skills-only","version":"1.0.0","pi":{"skills":["./skills"]}}`}}))
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:skills-only", Targets: []string{"pi", "omp"}})
	if err != nil {
		t.Fatal(err)
	}
	byTarget := map[string]Change{}
	for _, c := range p.Changes {
		byTarget[c.Target] = c
	}
	if c := byTarget["omp"]; c.Action != "blocked" || c.MessageKey != "plugins.error.ompNpmNoPlugin" || c.Name != "skills-only" {
		t.Fatalf("omp change: %+v", c)
	}
	if c := byTarget["pi"]; c.ID != "npm:skills-only" {
		t.Fatalf("pi change: %+v", c)
	}
}

func TestOMPRowIsBlockedForAnNpmPackageWithoutPlugins(t *testing.T) {
	s, _, registry := ompNpmFixture(t, false)
	registry.publish("plain-lib", "1.0.0", npmTarball(t, []tarEntry{{name: "package/package.json", body: `{"name":"plain-lib","version":"1.0.0"}`}}))
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:plain-lib", Targets: []string{"omp"}})
	if err != nil || len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.error.ompNpmNoPlugin" || !p.Blocked {
		t.Fatalf("plan: %+v %v", p, err)
	}
}

// A scoped npm package lands under its scope, and remove takes it away again.
func TestOMPScopedNpmPackageInstallsAndRemoves(t *testing.T) {
	s, root, registry := ompNpmFixture(t, false)
	registry.publish("@acme/omp-tool", "1.0.0", ompNpmPackage(t, "@acme/omp-tool", "1.0.0"))
	applyPluginRequest(t, s, Request{Action: "add", Source: "npm:@acme/omp-tool", Targets: []string{"omp"}})
	link := filepath.Join(root, "node_modules", "@acme", "omp-tool")
	if _, err := os.Stat(filepath.Join(link, "index.js")); err != nil {
		t.Fatalf("OMP did not install the scoped package: %v", err)
	}
	if b := hostPackages(t, s)["omp-tool"].Bindings["omp"]; b.Plugin != "acme-omp-tool" {
		t.Fatalf("binding: %+v", b)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "omp-tool"})
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("remove left the package: %v", err)
	}
	if _, ok := hostPackages(t, s)["omp-tool"]; ok {
		t.Fatal("remove kept the package")
	}
}

// One add for Pi and OMP: Pi installs from npm itself, OMP installs Skillshare's copy, and
// both are recorded under one package.
func TestNpmPackageAppliesToPiAndOMPTogether(t *testing.T) {
	s, root, _ := ompNpmFixture(t, false)
	run := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if bin == "pi" && args[0] == "install" && !slices.Contains(args, "--help") {
			// Pi records the package in its settings, where the inventory finds it.
			writeFile(t, filepath.Join(os.Getenv("HOME"), ".pi", "agent"), "settings.json", fmt.Sprintf(`{"packages":[%q]}`, args[1]))
			return nil, nil
		}
		return run(ctx, dir, env, bin, args...)
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: "npm:omp-tool", Targets: []string{"pi", "omp"}})
	pack := hostPackages(t, s)["omp-tool"]
	if pack.Bindings["pi"].ID != "npm:omp-tool" || pack.Bindings["omp"].Commit != "1.0.0" {
		t.Fatalf("bindings: %+v", pack.Bindings)
	}
	if _, err := os.Stat(filepath.Join(root, "node_modules", "omp-tool", "index.js")); err != nil {
		t.Fatalf("OMP did not install the package: %v", err)
	}
}

// The dashboard tells an Oh My Pi account from a Pi one by the Agent its definition names.
func TestAccountTargetDefinitionNamesItsAgent(t *testing.T) {
	s, _, _ := ompNpmFixture(t, false)
	s.Accounts = map[string]Account{"omp-work": {Agent: "omp", Dir: t.TempDir()}}
	for _, d := range s.TargetDefinitions() {
		if d.Target == "omp-work" && (d.Agent != "omp" || !d.Npm) {
			t.Fatalf("account definition: %+v", d)
		}
	}
}

// A package OMP can load but refuses for another reason keeps that reason.
func TestOMPNpmRowKeepsTheRealReasonItIsBlocked(t *testing.T) {
	s, _, registry := ompNpmFixture(t, false)
	registry.publish("my_ext", "1.0.0", ompNpmPackage(t, "my_ext", "1.0.0"))
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: "npm:my_ext", Targets: []string{"omp"}})
	if err != nil || len(p.Changes) != 1 {
		t.Fatalf("plan: %+v %v", p, err)
	}
	if c := p.Changes[0]; c.Action != "blocked" || c.MessageKey == "plugins.error.ompNpmNoPlugin" {
		t.Fatalf("change: %+v", c)
	}
}
