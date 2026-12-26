package plugin

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// manageFixture imports a native install into a package whose shared recipe is a local source.
func manageFixture(t *testing.T, target, nativeID string, source string) (*fakeAgents, *Service) {
	t.Helper()
	native := &fakeAgents{installed: map[string][]Installed{target: {{ID: nativeID, PluginID: nativeID, Scope: "user", Installed: true, Enabled: true}}}}
	s := native.service(t)
	if target == "codex" {
		// Codex lists only plugins of the marketplaces it knows.
		native.market(target)[marketOf(nativeID)] = "/native"
	}
	recipe := ""
	if source != "" {
		recipe = "      source: " + source + "\n      plugin: demo\n"
	}
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n"+recipe+"      bindings:\n        "+target+": {imported: true, sync: true}\n")
	applyPluginRequest(t, s, Request{Action: "import", From: target, Plugin: nativeID, Name: "review"})
	native.commands = nil
	return native, s
}

func TestManageReplacesAnImportWithTheSharedSourceInOnePlan(t *testing.T) {
	for _, target := range []string{"claude", "codex"} {
		t.Run(target, func(t *testing.T) {
			source := fixture(t)
			native, s := manageFixture(t, target, "demo@team", source)
			r := Request{Action: "manage", Name: "review", Targets: []string{target}}
			p, err := s.Preview(context.Background(), r)
			if err != nil || p.Blocked || len(p.Changes) != 2 {
				t.Fatalf("plan = %+v, %v", p, err)
			}
			if c := p.Changes[0]; c.Action != "remove" || c.ID != "demo@team" || c.MessageKey != "plugins.note.replaceLocal" {
				t.Fatalf("removal first: %+v", c)
			}
			if c := p.Changes[1]; c.Action != "install" || c.Binding.Source != source || !strings.HasPrefix(c.ID, "demo@skillshare-demo-") {
				t.Fatalf("then install: %+v", c)
			}
			if len(native.commands) != 0 {
				t.Fatalf("preview ran %v", native.commands)
			}
			result, err := s.Apply(context.Background(), r, p.Revision)
			if err != nil || len(result.Results) != 2 || result.Results[0].Status != "removed" || result.Results[1].Status != "installed" {
				t.Fatalf("apply = %+v, %v", result, err)
			}
			if got := native.installed[target]; len(got) != 1 || got[0].ID != p.Changes[1].ID {
				t.Fatalf("native installs = %+v", got)
			}
			if len(native.commands) < 2 || !strings.Contains(native.commands[0], "remove demo@team") && !strings.Contains(native.commands[0], "uninstall demo@team") {
				t.Fatalf("removal did not come first: %v", native.commands)
			}
			d := readState(t, s)
			decl := d.intent["review"].Bindings[target]
			if decl.Source != source || decl.Plugin != "demo" || decl.Imported || decl.Sync == nil || !*decl.Sync {
				t.Fatalf("intent = %+v", decl)
			}
			if b := d.packages["review"].Bindings[target]; b.ID != p.Changes[1].ID || b.Imported || b.Cleanup || b.ImportRetained {
				t.Fatalf("binding = %+v", b)
			}
			if sync := previewChanges(t, s, Request{Action: "sync"}); len(sync) != 1 || sync[0].Action != "noop" {
				t.Fatalf("sync after manage = %+v", sync)
			}
		})
	}
}

func TestManageRequiresASharedSourceRecipe(t *testing.T) {
	_, s := manageFixture(t, "claude", "demo@team", "")
	same := unchanged(t, s.ConfigPath)
	_, err := s.Preview(context.Background(), Request{Action: "manage", Name: "review", Targets: []string{"claude"}})
	if key, args := ErrorKey(err); key != "plugins.error.manageSourceRequired" || args["name"] != "review" || args["target"] != "claude" {
		t.Fatalf("error = %v (key %q %v)", err, key, args)
	}
	if _, err := s.Preview(context.Background(), Request{Action: "manage", Name: "review"}); err == nil {
		t.Fatal("manage without a target accepted")
	} else if key, _ := ErrorKey(err); key != "plugins.error.manageTargetRequired" {
		t.Fatalf("missing target: %v (key %q)", err, key)
	}
	same()
}

func TestManageKeepsTheImportWhenTheSourceCannotReplaceIt(t *testing.T) {
	source := fixture(t)
	if err := os.Remove(filepath.Join(source, ".claude-plugin", "plugin.json")); err != nil {
		t.Fatal(err)
	}
	native, s := manageFixture(t, "claude", "demo@team", source)
	same := unchanged(t, s.ConfigPath)
	r := Request{Action: "manage", Name: "review", Targets: []string{"claude"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil || !p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "blocked" || !strings.Contains(p.Changes[0].Message, "No native manifest") {
		t.Fatalf("plan = %+v, %v", p, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err == nil {
		t.Fatal("blocked plan applied")
	}
	if len(native.commands) != 0 || len(native.installed["claude"]) != 1 {
		t.Fatalf("native install touched: %v %+v", native.commands, native.installed)
	}
	same()
}

func TestManageBlocksAnImportOfAnotherPlugin(t *testing.T) {
	native, s := manageFixture(t, "claude", "unrelated@team", fixture(t))
	p, err := s.Preview(context.Background(), Request{Action: "manage", Name: "review", Targets: []string{"claude"}})
	if err != nil || !p.Blocked || len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.error.importRecipeMismatch" {
		t.Fatalf("plan = %+v, %v", p, err)
	}
	if len(native.commands) != 0 {
		t.Fatalf("native install touched: %v", native.commands)
	}
}

// Codex installed the plugin from the source's own marketplace; the replacement is a fresh install,
// not an adoption of the import that is about to be removed.
func TestManageInstallsFreshWhenTheImportCameFromTheSourceMarketplace(t *testing.T) {
	source := fixture(t)
	writePluginFile(t, source, ".agents/plugins/marketplace.json", `{"name":"team","plugins":[{"name":"demo","source":"./"}]}`)
	native, s := manageFixture(t, "codex", "demo@team", source)
	r := Request{Action: "manage", Name: "review", Targets: []string{"codex"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked || len(p.Changes) != 2 || p.Changes[0].Action != "remove" || p.Changes[1].Action != "install" {
		t.Fatalf("plan = %+v, %v", p, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	if got := native.installed["codex"]; len(got) != 1 || got[0].ID == "demo@team" {
		t.Fatalf("native installs = %+v", got)
	}
}

// A manage whose removal failed leaves the recipe declared over the retained import; running it again finishes the switch.
func TestManageAcceptsAnImportRetainedUnderTheRecipe(t *testing.T) {
	source := fixture(t)
	native, s := manageFixture(t, "claude", "demo@team", source)
	raw, _ := os.ReadFile(s.ConfigPath)
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), strings.Replace(string(raw), "{imported: true, sync: true}", "{}", 1))
	if b := readState(t, s).packages["review"].Bindings["claude"]; !b.ImportRetained {
		t.Fatalf("setup: %+v", b)
	}
	applyPluginRequest(t, s, Request{Action: "manage", Name: "review", Targets: []string{"claude"}})
	if got := native.installed["claude"]; len(got) != 1 || got[0].ID == "demo@team" {
		t.Fatalf("native installs = %+v", got)
	}
}

func TestManageReplacesAProjectImport(t *testing.T) {
	native := &fakeAgents{installed: map[string][]Installed{"claude": {{ID: "demo@team", PluginID: "demo@team", Installed: true, Enabled: true}}}}
	s := native.service(t)
	s.ProjectRoot = t.TempDir()
	s.ConfigPath = filepath.Join(s.ProjectRoot, ".skillshare", "config.yaml")
	native.installed["claude"][0].Scope = "project"
	native.installed["claude"][0].ProjectPath = s.ProjectRoot
	source := fixture(t)
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      source: "+source+"\n      plugin: demo\n      bindings:\n        claude: {imported: true}\n")
	applyPluginRequest(t, s, Request{Action: "import", From: "claude", Plugin: "demo@team", Name: "review"})
	r := Request{Action: "manage", Name: "review", Targets: []string{"claude"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil || p.Blocked || len(p.Changes) != 2 {
		t.Fatalf("plan = %+v, %v", p, err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatal(err)
	}
	if got := native.installed["claude"]; len(got) != 1 || got[0].ID != p.Changes[1].ID || got[0].Scope != "project" {
		t.Fatalf("native installs = %+v", got)
	}
	if decl := readState(t, s).intent["review"].Bindings["claude"]; decl.Source != source || decl.Imported {
		t.Fatalf("intent = %+v", decl)
	}
}
