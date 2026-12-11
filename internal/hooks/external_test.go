package hooks

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const moshiRules = `hooks:
  external:
    - command: '*/moshi-hook *'
    - file: moshi-hooks*
`

func withExternal(t *testing.T, e *env) {
	t.Helper()
	write(t, e.config, "targets: {}\n"+moshiRules)
}

func listed(list []Unmanaged, target string) map[string][]string {
	out := map[string][]string{}
	for _, u := range list {
		if u.Target == target {
			out[filepath.Base(u.Path)] = u.Names
		}
	}
	return out
}

// Hooks another tool installed are listed apart and never counted as unmanaged.
func TestExternal_ListsOtherToolsHooksApart(t *testing.T) {
	e := newEnv(t)
	withExternal(t, e)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{
		"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook stop"}]}],
		"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook pre"}]},
		              {"matcher":"Bash","hooks":[{"type":"command","command":"echo mine"}]}],
		"Notification":[{"hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook n"},{"type":"prompt","prompt":"x"}]}]
	}}`)
	write(t, filepath.Join(e.home, ".omp", "agent", "extensions", "moshi-hooks.ts"), ompCode)
	write(t, filepath.Join(e.home, ".omp", "agent", "extensions", "mine.ts"), ompCode)
	inv, err := e.service.List()
	must(t, err)
	// A group mixing a prompt with the tool's command is not only the tool's.
	if got := strings.Join(listed(inv.Unmanaged, "claude")["settings.json"], ","); got != "Notification,PreToolUse" {
		t.Fatalf("claude unmanaged = %q", got)
	}
	if got := strings.Join(listed(inv.External, "claude")["settings.json"], ","); got != "PreToolUse,Stop" {
		t.Fatalf("claude external = %q", got)
	}
	if got := listed(inv.Unmanaged, "omp")["extensions"]; strings.Join(got, ",") != "mine.ts" {
		t.Fatalf("omp unmanaged = %v", got)
	}
	if got := listed(inv.External, "omp")["extensions"]; strings.Join(got, ",") != "moshi-hooks.ts" {
		t.Fatalf("omp external = %v", got)
	}
}

// Import leaves the tool's hooks out unless a file is named.
func TestExternal_ImportSkipsThemUnlessNamed(t *testing.T) {
	e := newEnv(t)
	withExternal(t, e)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{
		"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook stop"}]},
		        {"hooks":[{"type":"command","command":"echo mine"}]}],
		"SessionStart":[{"hooks":[{"type":"command","command":"/opt/moshi/bin/moshi-hook start"}]}]
	}}`)
	ext := filepath.Join(e.home, ".omp", "agent", "extensions")
	write(t, filepath.Join(ext, "moshi-hooks.ts"), ompCode)
	write(t, filepath.Join(ext, "mine.ts"), ompCode)

	claude, err := e.service.Import(ImportRequest{From: "claude"})
	must(t, err)
	if len(claude) != 1 {
		t.Fatalf("claude candidates = %+v", claude)
	}
	if stop := claude[0].Entry.Bindings["claude"].Events["Stop"].([]any); len(stop) != 1 || strings.Contains(strings.Join(commands(stop), " "), "moshi") {
		t.Fatalf("Stop candidate kept the tool's hook: %+v", stop)
	}
	omp, err := e.service.Import(ImportRequest{From: "omp"})
	must(t, err)
	if len(omp) != 1 || omp[0].Name != "mine" {
		t.Fatalf("omp candidates = %+v", omp)
	}
	named, err := e.service.Import(ImportRequest{From: "omp", Name: "moshi-hooks"})
	must(t, err)
	if len(named) != 1 || named[0].Source != "moshi-hooks.ts" {
		t.Fatalf("named import = %+v", named)
	}
	// Saving the offered Stop candidate names it; that must not take the tool's hook.
	mixed, err := e.service.Import(ImportRequest{From: "claude", Name: "claude-stop"})
	must(t, err)
	if len(mixed) != 1 || len(mixed[0].Entry.Bindings["claude"].Events["Stop"].([]any)) != 1 {
		t.Fatalf("named mixed event = %+v", mixed)
	}
	event, err := e.service.Import(ImportRequest{From: "claude", Name: "claude-sessionstart"})
	must(t, err)
	if len(event) != 1 || len(event[0].Entry.Bindings["claude"].Events["SessionStart"].([]any)) != 1 {
		t.Fatalf("named event import = %+v", event)
	}
}

// The global rules also sort the hooks in hooks.projects roots, and a file rule
// matches an OpenCode v2 package folder.
func TestExternal_ProjectsRootsAndPackageFolders(t *testing.T) {
	e := newEnv(t)
	e.service.OpenCodeVersion = func(string) (string, error) { return "2.3.0", nil }
	root := filepath.Join(t.TempDir(), "app")
	write(t, e.config, "targets: {}\n"+moshiRules+"  projects:\n    "+root+":\n      entries: {}\n")
	write(t, filepath.Join(root, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}]}}`)
	write(t, filepath.Join(e.home, ".config", "opencode", "plugins", "moshi-hooks-tui", "package.json"), `{"name":"moshi"}`)
	write(t, filepath.Join(e.home, ".config", "opencode", "plugins", "moshi-hooks-tui", "index.js"), "export default {}\n")
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Unmanaged) != 0 {
		t.Fatalf("unmanaged %+v", inv.Unmanaged)
	}
	projects := 0
	for _, u := range inv.External {
		if u.Project == root {
			projects++
		}
	}
	if projects != 1 || strings.Join(listed(inv.External, "opencode")["plugins"], ",") != "moshi-hooks-tui" {
		t.Fatalf("external %+v", inv.External)
	}
	if c, err := e.service.Import(ImportRequest{From: "opencode"}); err != nil || len(c) != 0 {
		t.Fatalf("opencode import = %+v, %v", c, err)
	}
}

// An OpenCode v2 package names its folder, so the dashboard can make a file rule
// from it without the import adopting the folder.
func TestExternal_OpenCodePackageNamesItsFolder(t *testing.T) {
	e := newEnv(t)
	e.service.OpenCodeVersion = func(string) (string, error) { return "2.3.0", nil }
	write(t, filepath.Join(e.home, ".config", "opencode", "plugins", "moshi-hooks-tui", "index.js"), "export default {}\n")
	c, err := e.service.Import(ImportRequest{From: "opencode"})
	must(t, err)
	if len(c) != 1 || c[0].Package != "moshi-hooks-tui" || c[0].Source != "" {
		t.Fatalf("candidates = %+v", c)
	}
}

func commands(items []any) []string {
	var out []string
	for _, item := range items {
		for _, h := range hookHandlers(item) {
			s, _ := h["command"].(string)
			out = append(out, s)
		}
	}
	return out
}

// A rule only sorts hooks Skillshare does not manage, and saving keeps the rules.
func TestExternal_ManagedHooksStayManaged(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {}\nhooks:\n  external:\n    - command: echo *\n")
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	inv, err := e.service.List()
	must(t, err)
	if len(inv.External) != 0 || len(inv.Unmanaged) != 0 {
		t.Fatalf("managed hook listed: external %+v, unmanaged %+v", inv.External, inv.Unmanaged)
	}
	if !strings.Contains(read(t, e.config), "command: echo *") {
		t.Fatalf("saving dropped hooks.external:\n%s", read(t, e.config))
	}
}

// Each shape an Agent writes handlers in is matched by its commands.
func TestExternal_ElementShapes(t *testing.T) {
	rules := externalRules{{Command: "*moshi-hook*"}}
	for _, tc := range []struct {
		name string
		item any
		want bool
	}{
		{"matcher group", map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "moshi-hook a"}}}, true},
		{"cursor handler", map[string]any{"command": "moshi-hook a"}, true},
		{"copilot both shells", map[string]any{"type": "command", "bash": "moshi-hook a", "powershell": "moshi-hook.ps1 a"}, true},
		{"copilot one shell is not", map[string]any{"type": "command", "bash": "moshi-hook a", "powershell": "other"}, false},
		{"exec with args", map[string]any{"type": "command", "exec": "/bin/moshi-hook", "args": []any{"stop"}}, true},
		{"antigravity block", map[string]any{"Stop": []any{map[string]any{"command": "moshi-hook a"}}}, true},
		{"http handler", map[string]any{"hooks": []any{map[string]any{"type": "http", "url": "moshi-hook"}}}, false},
		{"another command", map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "echo x"}}}, false},
		{"no handlers", map[string]any{"hooks": []any{}}, false},
	} {
		if got := rules.element(tc.item); got != tc.want {
			t.Errorf("%s: external = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestExternal_RejectsRulesThatCannotWork(t *testing.T) {
	for _, tc := range []struct{ rules, want string }{
		{"{command: x}", "must be a list"},
		{"[x]", "must be a mapping"},
		{"[{command: '*'}]", "matches every hook"},
		{"[{command: a, file: b}]", "exactly one of"},
		{"[{name: a}]", `unknown field "name"`},
		{"[{file: hooks/moshi.ts}]", "not a path"},
	} {
		_, err := parseSource("config.yaml", []byte("hooks:\n  external: "+tc.rules+"\n"), nil, false)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.rules, err, tc.want)
		}
	}
}

// A project config's own list sorts that project's hooks.
func TestExternal_ProjectConfig(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(t.TempDir(), "app")
	s := e.project(root)
	write(t, s.ConfigPath, "targets: []\n"+moshiRules)
	write(t, filepath.Join(root, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}]}}`)
	inv, err := s.List()
	must(t, err)
	if len(inv.Unmanaged) != 0 || len(listed(inv.External, "claude")["settings.json"]) != 1 {
		t.Fatalf("unmanaged %+v, external %+v", inv.Unmanaged, inv.External)
	}
}

func TestExternal_Wildcard(t *testing.T) {
	for _, tc := range []struct {
		pattern, s string
		want       bool
	}{
		{"*/moshi-hook *", "/opt/moshi/bin/moshi-hook stop", true},
		{"*/moshi-hook *", "moshi-hook stop", false},
		{"moshi-hooks*", "moshi-hooks-tui", true},
		{"moshi-hooks*.ts", "moshi-hooks-tui", false},
		{"a*b*a", "aba", true},
		{"a*a", "a", false},
		{"exact", "exact", true},
		{"exact", "exactly", false},
		{"*moshi-hook*", "set -e\n/opt/moshi-hook stop", true},
	} {
		if got := wildcard(tc.pattern, tc.s); got != tc.want {
			t.Errorf("wildcard(%q, %q) = %v, want %v", tc.pattern, tc.s, got, tc.want)
		}
	}
}

// A Copilot hooks file whose every hook runs only the tool's commands, in both shells,
// is the tool's; a file with one other command stays unmanaged. Naming it imports it.
func TestExternal_CopilotFilesByCommand(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {}\nhooks:\n  external:\n    - command: '*moshi-hook*'\n")
	dir := filepath.Join(e.home, ".copilot", "hooks")
	tool := `{"version":1,"hooks":{"sessionStart":[{"type":"command","bash":"moshi-hook start","powershell":"moshi-hook.ps1 start"}]}}`
	write(t, filepath.Join(dir, "moshi.json"), tool)
	write(t, filepath.Join(dir, "mixed.json"), `{"version":1,"hooks":{"sessionStart":[{"type":"command","bash":"moshi-hook start","powershell":"moshi-hook.ps1 start"}],"sessionEnd":[{"type":"command","bash":"echo mine"}]}}`)
	inv, err := e.service.List()
	must(t, err)
	if got := strings.Join(listed(inv.Unmanaged, "copilot")["hooks"], ","); got != "mixed.json" {
		t.Fatalf("copilot unmanaged = %q", got)
	}
	if got := strings.Join(listed(inv.External, "copilot")["hooks"], ","); got != "moshi.json" {
		t.Fatalf("copilot external = %q", got)
	}
	found, err := e.service.Import(ImportRequest{From: "copilot"})
	must(t, err)
	if len(found) != 1 || found[0].Source != "mixed.json" {
		t.Fatalf("import offered %+v", found)
	}
	named, err := e.service.Import(ImportRequest{From: "copilot", Name: "moshi"})
	must(t, err)
	if len(named) != 1 || named[0].Source != "moshi.json" {
		t.Fatalf("named import = %+v", named)
	}
}

// Adding a rule keeps the rest of the config, hand-written rules and comments included,
// and adds a rule already there only once; removing the last rule drops the key.
func TestExternal_AddAndRemoveKeepTheRest(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {}\nhooks:\n  external:\n    # mine\n    - file: mine.ts\n")
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}]}}`)
	rule := External{Command: "*/moshi-hook *"}
	must(t, e.service.AddExternal(rule))
	must(t, e.service.AddExternal(rule))
	inv, err := e.service.List()
	must(t, err)
	if len(inv.Unmanaged) != 0 || len(listed(inv.External, "claude")["settings.json"]) != 1 {
		t.Fatalf("unmanaged %+v, external %+v", inv.Unmanaged, inv.External)
	}
	if got := read(t, e.config); !strings.Contains(got, "# mine") || strings.Count(got, "moshi-hook") != 1 {
		t.Fatalf("config after adding:\n%s", got)
	}
	must(t, e.service.RemoveExternal(External{File: "mine.ts"}))
	must(t, e.service.RemoveExternal(rule))
	if got := read(t, e.config); strings.Contains(got, "external") {
		t.Fatalf("no rules left, key kept:\n%s", got)
	}
}

// Each ignored event names the commands a rule matched, so the dashboard can show
// what is ignored; the user's own hook in the same event stays out of it.
func TestExternal_MatchNamesTheCommands(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[
		{"hooks":[{"type":"command","command":"~/bin/guard.sh"}]},
		{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook pre"}]}
	]}}`)
	got, err := e.service.MatchExternal([]External{{Command: "*/moshi-hook *"}})
	must(t, err)
	if len(got[0]) != 1 || strings.Join(got[0][0].Commands["PreToolUse"], ",") != "/opt/moshi/moshi-hook pre" {
		t.Fatalf("matches = %+v", got)
	}
}

// Removing the last rule leaves `hooks: {}`; the next rule is written as a block
// all the same.
func TestExternal_AddAfterEmptyHooksWritesBlock(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, "targets: {}\nhooks: {}\n")
	must(t, e.service.AddExternal(External{Command: "*/moshi-hook *"}))
	if got := read(t, e.config); !strings.Contains(got, "hooks:\n  external:\n") {
		t.Fatalf("config =\n%s", got)
	}
}

// A rule the config could not load is refused before anything is written.
func TestExternal_AddRefusesBadRule(t *testing.T) {
	e := newEnv(t)
	before := read(t, e.config)
	if err := e.service.AddExternal(External{File: "a/b.ts"}); err == nil || !strings.Contains(err.Error(), "not a path") {
		t.Fatalf("err = %v", err)
	}
	if read(t, e.config) != before {
		t.Fatal("a refused rule was written")
	}
}

// Each rule is matched on its own, against the hooks no config owns.
func TestExternal_MatchListsEachRulesHooks(t *testing.T) {
	e := newEnv(t)
	write(t, filepath.Join(e.home, ".claude", "settings.json"), `{"hooks":{
		"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}],
		"PreToolUse":[{"hooks":[{"type":"command","command":"echo mine"}]}]
	}}`)
	write(t, filepath.Join(e.home, ".omp", "agent", "extensions", "moshi-hooks.ts"), ompCode)
	got, err := e.service.MatchExternal([]External{{Command: "*/moshi-hook *"}, {File: "moshi-hooks*"}, {Command: "nothing *"}})
	must(t, err)
	if len(got) != 3 || strings.Join(listed(got[0], "claude")["settings.json"], ",") != "Stop" ||
		strings.Join(listed(got[1], "omp")["extensions"], ",") != "moshi-hooks.ts" || len(got[2]) != 0 {
		t.Fatalf("matches = %+v", got)
	}
}

// In a project config without a hooks section, adding a rule creates hooks.external in
// that config, and matching reads the project's own files.
func TestExternal_ProjectAddAndMatch(t *testing.T) {
	e := newEnv(t)
	root := filepath.Join(t.TempDir(), "app")
	s := e.project(root)
	write(t, s.ConfigPath, "targets: []\n")
	write(t, filepath.Join(root, ".claude", "settings.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}]}}`)
	rule := External{Command: "*/moshi-hook *"}
	got, err := s.MatchExternal([]External{rule})
	must(t, err)
	if strings.Join(listed(got[0], "claude")["settings.json"], ",") != "Stop" {
		t.Fatalf("matches = %+v", got)
	}
	must(t, s.AddExternal(rule))
	if !strings.Contains(read(t, s.ConfigPath), "moshi-hook") || strings.Contains(read(t, e.config), "moshi-hook") {
		t.Fatalf("project config:\n%s\nglobal config:\n%s", read(t, s.ConfigPath), read(t, e.config))
	}
	inv, err := s.List()
	must(t, err)
	if len(inv.Unmanaged) != 0 || len(inv.Source.External) != 1 {
		t.Fatalf("unmanaged %+v, rules %+v", inv.Unmanaged, inv.Source.External)
	}
}

func TestHookHandlersWalksAnAntigravityBlockInEventOrder(t *testing.T) {
	block := map[string]any{}
	var want []string
	for _, event := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		block[event] = []any{map[string]any{"type": "command", "command": "echo " + event}}
		want = append(want, "echo "+event)
	}
	for range 5 {
		var got []string
		for _, h := range hookHandlers(block) {
			got = append(got, handlerCommands(h)...)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("commands = %v, want %v", got, want)
		}
	}
}

// A Muse handler runs commandWindows on Windows and its onFailure handler when it
// fails, so a rule must match those commands too.
func TestHandlerCommandsIncludesWindowsAndOnFailure(t *testing.T) {
	h := map[string]any{"type": "command", "command": "moshi-hook stop", "command_windows": "moshi-hook.exe stop",
		"onFailure": map[string]any{"type": "command", "commandWindows": "echo cleanup"}}
	want := []string{"moshi-hook stop", "moshi-hook.exe stop", "echo cleanup"}
	if got := handlerCommands(h); !slices.Equal(got, want) {
		t.Fatalf("commands = %v, want %v", got, want)
	}
}
