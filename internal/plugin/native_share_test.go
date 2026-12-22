package plugin

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

const officialID = "demo@claude-plugins-official"

func writeNativeConfig(t *testing.T, s *Service, binding string) {
	t.Helper()
	config := "plugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        " + binding + "\n"
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0644); err != nil {
		t.Fatal(err)
	}
}

func previewChange(t *testing.T, s *Service, r Request) Change {
	t.Helper()
	p, err := s.Preview(context.Background(), r)
	if err != nil || len(p.Changes) != 1 {
		t.Fatalf("preview %s: %+v %v", r.Action, p, err)
	}
	return p.Changes[0]
}

// A machine without the plugin installs a declared native ID only once it is
// approved, adding the marketplace it comes from first.
func TestNativeDeclarationInstallsFromTheAgentsMarketplace(t *testing.T) {
	for _, tc := range []struct{ agent, binding, id string }{
		{"claude", "claude: {native: " + officialID + ", marketplace: anthropics/claude-plugins-official}", officialID},
		{"codex", "codex: {native: demo@market, marketplace: acme/market}", "demo@market"},
	} {
		t.Run(tc.agent, func(t *testing.T) {
			agents := &fakeAgents{}
			s := agents.service(t)
			writeNativeConfig(t, s, tc.binding)

			if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "skip" || c.MessageKey != "plugins.note.nativeApproval" {
				t.Fatalf("sync without approval: %+v", c)
			}
			market := map[string]string{"claude": "anthropics/claude-plugins-official", "codex": "acme/market"}[tc.agent]
			// The review names the marketplace approval adds, since it fetches from there.
			if c := previewChange(t, s, Request{Action: "sync", AcceptNative: true}); c.MessageKey != "plugins.note.nativeInstallAdd" || c.MessageArgs["source"] != market {
				t.Fatalf("approved review hides the marketplace it adds: %+v", c)
			}
			applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})

			want := map[string][]string{
				"claude": {"claude plugin marketplace add anthropics/claude-plugins-official --scope user", "claude plugin install " + officialID + " --scope user --json"},
				"codex":  {"codex plugin marketplace add acme/market --json", "codex plugin add demo@market --json"},
			}[tc.agent]
			if !slices.Equal(agents.commands, want) {
				t.Fatalf("commands %q, want %q", agents.commands, want)
			}
			if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "noop" || c.Binding.ID != tc.id || c.Binding.ImportRetained {
				t.Fatalf("installed native binding is not settled: %+v", c)
			}
		})
	}
}

// A declared native ID already installed by hand is adopted, not installed again.
func TestNativeDeclarationAdoptsAnExistingInstall(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"claude": {{ID: officialID, PluginID: officialID, Installed: true, Enabled: true, Scope: "user"}}}}
	agents.markets = map[string]map[string]string{"claude": {"claude-plugins-official": "/m"}}
	s := agents.service(t)
	writeNativeConfig(t, s, "claude: {native: "+officialID+"}")

	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "import" {
		t.Fatalf("existing install not adopted: %+v", c)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	if len(agents.commands) != 0 {
		t.Fatalf("adoption ran native commands: %q", agents.commands)
	}
}

// Without the marketplace and nothing to add it from, the install is refused
// before anything runs.
func TestNativeDeclarationNeedsAMarketplaceToAdd(t *testing.T) {
	agents := &fakeAgents{}
	s := agents.service(t)
	writeNativeConfig(t, s, "claude: {native: "+officialID+"}")

	if c := previewChange(t, s, Request{Action: "sync", AcceptNative: true}); c.Action != "blocked" || c.MessageKey != "plugins.error.nativeMarketplaceMissing" {
		t.Fatalf("missing marketplace not reported: %+v", c)
	}
}

// A machine that installed the plugin from its source switches to the native
// install once the shared declaration does.
func TestNativeDeclarationReplacesASourceInstall(t *testing.T) {
	agents := &fakeAgents{version: "1.0.0"}
	s := agents.service(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"claude"}})
	writeNativeConfig(t, s, "claude: {native: "+officialID+", marketplace: anthropics/claude-plugins-official}")
	agents.commands = nil

	// Not approved yet: the source install stays.
	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "skip" {
		t.Fatalf("unapproved switch did not wait: %+v", c)
	}
	applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})
	if ids := agents.installed["claude"]; len(ids) != 1 || ids[0].ID != officialID {
		t.Fatalf("installed after the switch: %+v (commands %q)", ids, agents.commands)
	}
}

// A local import of another ID gives way to the declared native ID, as a source
// install does, once the switch is approved.
func TestNativeDeclarationReplacesAnotherLocalImport(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"claude": {{ID: "other@m1", PluginID: "other@m1", Installed: true, Enabled: true, Scope: "user"}}}}
	agents.markets = map[string]map[string]string{"claude": {"m1": "/m1"}}
	s := agents.service(t)
	applyPluginRequest(t, s, Request{Action: "import", From: "claude", Plugin: "other@m1", Name: "demo"})
	writeNativeConfig(t, s, "claude: {native: demo@m2, marketplace: acme/m2}")
	agents.commands = nil

	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "skip" {
		t.Fatalf("unapproved switch did not wait: %+v", c)
	}
	// The review shows the removal as its own row.
	p, err := s.Preview(context.Background(), Request{Action: "sync", AcceptNative: true})
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, c := range p.Changes {
		rows = append(rows, c.Action+" "+c.ID)
	}
	if !slices.Equal(rows, []string{"remove other@m1", "install demo@m2"}) {
		t.Fatalf("approved review rows %q", rows)
	}
	applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})
	if ids := agents.installed["claude"]; len(ids) != 1 || ids[0].ID != "demo@m2" {
		t.Fatalf("installed after the switch: %+v (commands %q)", ids, agents.commands)
	}
}

// A failed approved install is retried from the same declaration: the pending receipt
// still adds the declared marketplace, and still needs approval.
func TestNativeDeclarationRetriesAFailedInstall(t *testing.T) {
	agents := &fakeAgents{}
	s := agents.service(t)
	run, failed := s.Run, false
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if !failed && strings.Join(args, " ") == "plugin marketplace add anthropics/claude-plugins-official --scope user" {
			failed = true
			return nil, agentError{key: "plugins.error.commandFailed", message: "network down"}
		}
		return run(ctx, dir, env, bin, args...)
	}
	writeNativeConfig(t, s, "claude: {native: "+officialID+", marketplace: anthropics/claude-plugins-official}")
	p, err := s.Preview(context.Background(), Request{Action: "sync", AcceptNative: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(context.Background(), Request{Action: "sync", AcceptNative: true}, p.Revision); err == nil {
		t.Fatal("first install did not fail")
	}

	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "skip" || c.MessageKey != "plugins.note.nativeApproval" {
		t.Fatalf("unapproved retry: %+v", c)
	}
	agents.commands = nil
	applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})
	want := []string{"claude plugin marketplace add anthropics/claude-plugins-official --scope user", "claude plugin install " + officialID + " --scope user --json"}
	if !slices.Equal(agents.commands, want) {
		t.Fatalf("retry commands %q, want %q", agents.commands, want)
	}
	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "noop" {
		t.Fatalf("retried install is not settled: %+v", c)
	}
}

// An approved update installs a declared native ID this machine lacks, as sync does.
func TestNativeDeclarationInstallsOnAnApprovedUpdate(t *testing.T) {
	agents := &fakeAgents{}
	agents.markets = map[string]map[string]string{"claude": {"claude-plugins-official": "/m"}}
	s := agents.service(t)
	writeNativeConfig(t, s, "claude: {native: "+officialID+"}")

	if c := previewChange(t, s, Request{Action: "update", Name: "demo"}); c.Action != "skip" || c.MessageKey != "plugins.note.nativeApproval" {
		t.Fatalf("update without approval: %+v", c)
	}
	applyPluginRequest(t, s, Request{Action: "update", Name: "demo", AcceptNative: true})
	if want := []string{"claude plugin install " + officialID + " --scope user --json"}; !slices.Equal(agents.commands, want) {
		t.Fatalf("commands %q, want %q", agents.commands, want)
	}
}

// import --share records the native ID and where its marketplace comes from in
// place of the declared source, and leaves nothing for sync to do.
func TestImportShareDeclaresTheNativeID(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"claude": {{ID: officialID, PluginID: officialID, Installed: true, Enabled: true, Scope: "user"}}}}
	agents.markets = map[string]map[string]string{"claude": {"claude-plugins-official": "/m"}}
	agents.marketInfo = map[string]map[string]map[string]any{"claude": {"claude-plugins-official": {"source": "github", "repo": "anthropics/claude-plugins-official"}}}
	s := agents.service(t)
	source := fixture(t)
	writeNativeConfig(t, s, "claude: {source: "+source+", plugin: demo}")

	applyPluginRequest(t, s, Request{Action: "import", From: "claude", Plugin: officialID, Name: "demo", Share: true})

	raw, _ := os.ReadFile(s.ConfigPath)
	if !strings.Contains(string(raw), "native: "+officialID) || !strings.Contains(string(raw), "marketplace: anthropics/claude-plugins-official") || strings.Contains(string(raw), "source:") {
		t.Fatalf("shared declaration not written:\n%s", raw)
	}
	if c := previewChange(t, s, Request{Action: "sync"}); c.Action != "noop" {
		t.Fatalf("sync after a shared import: %+v", c)
	}
}

// A marketplace only this machine can reach is not shared.
func TestImportShareRefusesALocalMarketplace(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"claude": {{ID: "demo@mine", PluginID: "demo@mine", Installed: true, Enabled: true, Scope: "user"}}}}
	agents.markets = map[string]map[string]string{"claude": {"mine": "/m"}}
	agents.marketInfo = map[string]map[string]map[string]any{"claude": {"mine": {"source": "directory", "path": "/m"}}}
	s := agents.service(t)

	_, err := s.Preview(context.Background(), Request{Action: "import", From: "claude", Plugin: "demo@mine", Name: "demo", Share: true})
	if key, _ := ErrorKey(err); key != "plugins.error.shareMarketplaceLocal" {
		t.Fatalf("local marketplace shared: %v", err)
	}
}

// Codex lists a Git marketplace without the ref it was added at; its config.toml
// keeps it, and a pinned marketplace is not shared.
func TestImportShareReadsCodexMarketplaceRef(t *testing.T) {
	for ref, want := range map[string]string{"": "", "v1": "plugins.error.shareMarketplaceLocal"} {
		agents := &fakeAgents{installed: map[string][]Installed{"codex": {{ID: "demo@mk", PluginID: "demo@mk", Installed: true, Enabled: true}}}}
		agents.markets = map[string]map[string]string{"codex": {"mk": "/m"}}
		agents.marketInfo = map[string]map[string]map[string]any{"codex": {"mk": {"marketplaceSource": map[string]string{"sourceType": "git", "source": "https://github.com/acme/mk.git"}}}}
		s := agents.service(t)
		t.Setenv("CODEX_HOME", "")
		config := "[marketplaces.mk]\nsource_type = \"git\"\nsource = \"https://github.com/acme/mk.git\"\n"
		if ref != "" {
			config += "ref = \"" + ref + "\"\n"
		}
		writeFile(t, os.Getenv("HOME"), ".codex/config.toml", config)

		_, err := s.Preview(context.Background(), Request{Action: "import", From: "codex", Plugin: "demo@mk", Name: "demo", Share: true})
		if key, _ := ErrorKey(err); key != want {
			t.Errorf("ref %q: got %v, want key %q", ref, err, want)
		}
	}
}

// A Codex account keeps its marketplaces in its own directory, so the ref is read there.
func TestImportShareReadsACodexAccountsMarketplaceRef(t *testing.T) {
	agents := &fakeAgents{installed: map[string][]Installed{"codex": {{ID: "demo@mk", PluginID: "demo@mk", Installed: true, Enabled: true}}}}
	agents.markets = map[string]map[string]string{"codex": {"mk": "/m"}}
	agents.marketInfo = map[string]map[string]map[string]any{"codex": {"mk": {"marketplaceSource": map[string]string{"sourceType": "git", "source": "https://github.com/acme/mk.git"}}}}
	s := agents.service(t)
	work := t.TempDir()
	s.Accounts = map[string]Account{"codex-work": {Agent: "codex", Dir: work}}
	writeFile(t, work, "config.toml", "[marketplaces.mk]\nsource_type = \"git\"\nsource = \"https://github.com/acme/mk.git\"\nref = \"v1\"\n")

	_, err := s.Preview(context.Background(), Request{Action: "import", From: "codex-work", Plugin: "demo@mk", Name: "demo", Share: true})
	if key, _ := ErrorKey(err); key != "plugins.error.shareMarketplaceLocal" {
		t.Fatalf("pinned marketplace in the account was shared: %v", err)
	}
}

func TestNativeDeclarationValidation(t *testing.T) {
	for binding, ok := range map[string]bool{
		"claude: {native: " + officialID + "}":                               true,
		"claude: {native: " + officialID + ", marketplace: https://x/y.git}": true,
		"pi: {native: " + officialID + "}":                                   false,
		"claude: {native: demo}":                                             false,
		"claude: {native: " + officialID + ", source: https://x/y.git}":      false,
		"claude: {native: " + officialID + ", marketplace: ./local}":         false,
		"claude: {native: " + officialID + ", marketplace: --upload-pack=x}": false,
		"claude: {native: " + officialID + ", marketplace: acme/..}":         false,
		"claude: {marketplace: anthropics/claude-plugins-official}":          false,
	} {
		raw := "plugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        " + binding + "\n"
		if err := Validate([]byte(raw), nil); (err == nil) != ok {
			t.Errorf("%s: err %v, want ok %v", binding, err, ok)
		}
	}
}

// In project mode Claude adds the marketplace and installs at project scope; Codex has
// no project installation and blocks.
func TestNativeDeclarationInProjectMode(t *testing.T) {
	agents := &fakeAgents{}
	s := agents.service(t)
	s.ProjectRoot = t.TempDir()
	writeNativeConfig(t, s, "claude: {native: "+officialID+", marketplace: anthropics/claude-plugins-official}")
	applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})
	want := []string{"claude plugin marketplace add anthropics/claude-plugins-official --scope project", "claude plugin install " + officialID + " --scope project --json"}
	if !slices.Equal(agents.commands, want) {
		t.Fatalf("commands %q, want %q", agents.commands, want)
	}

	writeNativeConfig(t, s, "codex: {native: demo@market, marketplace: acme/market}")
	p, err := s.Preview(context.Background(), Request{Action: "sync", AcceptNative: true})
	if err != nil || !p.Blocked {
		t.Fatalf("Codex native binding in project mode: %+v %v", p, err)
	}
}

// sync: false keeps a declared native ID off this machine, even when approved, and a
// preview never runs anything that changes the Agent.
func TestNativeDeclarationRespectsSyncFalseAndDryRun(t *testing.T) {
	agents := &fakeAgents{}
	s := agents.service(t)
	writeNativeConfig(t, s, "claude: {native: "+officialID+", marketplace: anthropics/claude-plugins-official, sync: false}")
	applyPluginRequest(t, s, Request{Action: "sync", AcceptNative: true})
	if len(agents.commands) != 0 {
		t.Fatalf("sync: false ran %q", agents.commands)
	}

	writeNativeConfig(t, s, "claude: {native: "+officialID+", marketplace: anthropics/claude-plugins-official}")
	if c := previewChange(t, s, Request{Action: "sync", AcceptNative: true}); c.Action != "install" || len(agents.commands) != 0 {
		t.Fatalf("approved preview: %+v, ran %q", c, agents.commands)
	}
}
