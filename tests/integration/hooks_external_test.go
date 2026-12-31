//go:build !online

package integration

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

const moshiSettings = `{"hooks":{
	"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}],
	"PreToolUse":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}`

func newExternalSandbox(t *testing.T) *testutil.Sandbox {
	t.Helper()
	sb := newHooksSandbox(t)
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "settings.json"), moshiSettings)
	return sb
}

// Adding a rule shows the hooks it ignores and writes it; list shows the rule with
// them; removing it takes the rule out and the key with the last rule.
func TestHooksExternal_AddListRemove(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()

	add := sb.RunCLI("hooks", "external", "add", "--command", "*/moshi-hook *", "-g")
	add.AssertSuccess(t)
	add.AssertOutputContains(t, "settings.json: Stop")
	add.AssertOutputNotContains(t, "PreToolUse")
	if got := sb.ReadFile(sb.ConfigPath); !strings.Contains(got, "- command: '*/moshi-hook *'") {
		t.Fatalf("rule not written:\n%s", got)
	}

	list := sb.RunCLI("hooks", "external", "list", "--json", "-g")
	list.AssertSuccess(t)
	var listed struct {
		Rules []struct {
			Command string `json:"command"`
			Hooks   []struct {
				Target string   `json:"target"`
				Names  []string `json:"names"`
			} `json:"hooks"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(list.Stdout), &listed); err != nil {
		t.Fatalf("list --json: %v\n%s", err, list.Stdout)
	}
	if len(listed.Rules) != 1 || listed.Rules[0].Command != "*/moshi-hook *" ||
		len(listed.Rules[0].Hooks) != 1 || strings.Join(listed.Rules[0].Hooks[0].Names, ",") != "Stop" {
		t.Fatalf("listed %+v", listed.Rules)
	}

	remove := sb.RunCLI("hooks", "external", "remove", "--command", "*/moshi-hook *", "-g")
	remove.AssertSuccess(t)
	remove.AssertOutputContains(t, "settings.json: Stop")
	if got := sb.ReadFile(sb.ConfigPath); strings.Contains(got, "external") {
		t.Fatalf("rule kept:\n%s", got)
	}
}

// A dry run previews the hooks and writes nothing, for add and remove alike.
func TestHooksExternal_DryRunWritesNothing(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()
	before := sb.ReadFile(sb.ConfigPath)

	add := sb.RunCLI("hooks", "external", "add", "--command", "*/moshi-hook *", "--dry-run", "-g")
	add.AssertSuccess(t)
	add.AssertOutputContains(t, "settings.json: Stop")
	if sb.ReadFile(sb.ConfigPath) != before {
		t.Fatal("add --dry-run wrote the config")
	}

	sb.WriteConfig("targets: {}\nhooks:\n  external:\n    - file: moshi-hooks*\n")
	written := sb.ReadFile(sb.ConfigPath)
	sb.RunCLI("hooks", "external", "remove", "--file", "moshi-hooks*", "-n", "-g").AssertSuccess(t)
	if sb.ReadFile(sb.ConfigPath) != written {
		t.Fatal("remove --dry-run wrote the config")
	}
}

// In a project, the rule goes to the project's config, also one with no hooks section.
func TestHooksExternal_ProjectWritesProjectConfig(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, "project")
	project := filepath.Join(root, ".skillshare", "config.yaml")
	sb.WriteFile(project, "targets: []\n")
	global := sb.ReadFile(sb.ConfigPath)

	add := sb.RunCLIInDir(root, "hooks", "external", "add", "--file", "moshi-hooks*", "-p")
	add.AssertSuccess(t)
	if got := sb.ReadFile(project); !strings.Contains(got, "- file: moshi-hooks*") {
		t.Fatalf("project config:\n%s", got)
	}
	if sb.ReadFile(sb.ConfigPath) != global {
		t.Fatal("project add wrote the global config")
	}

	// Without -p, a folder with a project config is the project.
	list := sb.RunCLIInDir(root, "hooks", "external", "--json")
	list.AssertSuccess(t)
	list.AssertOutputContains(t, `"file": "moshi-hooks*"`)

	sb.RunCLIInDir(root, "hooks", "external", "remove", "--file", "moshi-hooks*", "-p").AssertSuccess(t)
	if got := sb.ReadFile(project); strings.Contains(got, "external") {
		t.Fatalf("project rule kept:\n%s", got)
	}
}

// A rule that is missing, doubled, unquoted, or not in the config is refused, as JSON too.
func TestHooksExternal_RefusesBadInput(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"add"}, "--command <pattern> or --file <name>"},
		{[]string{"add", "--command", "a", "--file", "b"}, "--command <pattern> or --file <name>"},
		// An unquoted * is expanded by the shell into several words.
		{[]string{"add", "--command", "*/moshi-hook", "x", "y"}, "quote the pattern"},
		{[]string{"add", "--file", "a/b.ts"}, "not a path"},
		{[]string{"remove", "--command", "*/other *"}, "not in hooks.external"},
		{[]string{"prune"}, "unknown hooks external command"},
		// A flag right after --command is not its value.
		{[]string{"add", "--command", "--json"}, "--command requires a value"},
		{[]string{"list", "--file", "moshi-hooks*"}, "accepts only --json"},
		{[]string{"--json", "add", "--command", "*/moshi-hook *"}, "right after 'external'"},
	} {
		r := sb.RunCLI(append(append([]string{"hooks", "external"}, c.args...), "-g")...)
		r.AssertFailure(t)
		r.AssertAnyOutputContains(t, c.want)
	}

	if got := sb.ReadFile(sb.ConfigPath); strings.Contains(got, "external") {
		t.Fatalf("a refused command wrote the config:\n%s", got)
	}

	// --json gives a JSON error wherever it stands, also after the bad argument.
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"remove", "--command", "*/other *", "--json"}, "not in hooks.external"},
		{[]string{"add", "--command", "--json"}, "--command requires a value"},
	} {
		r := sb.RunCLI(append(append([]string{"hooks", "external"}, c.args...), "-g")...)
		r.AssertFailure(t)
		var body struct{ Error string }
		if err := json.Unmarshal([]byte(r.Stdout), &body); err != nil || !strings.Contains(body.Error, c.want) {
			t.Fatalf("%v: --json error %q: %v", c.args, r.Stdout, err)
		}
	}
}

// Removing one of two rules that ignore the same hook lists it as still ignored, not
// as not managed again.
func TestHooksExternal_RemoveKeepsWhatAnotherRuleIgnores(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\nhooks:\n  external:\n    - command: '*/moshi-hook *'\n    - command: '*/moshi-hook stop'\n")

	r := sb.RunCLI("hooks", "external", "remove", "--command", "*/moshi-hook stop", "--json", "-g")
	r.AssertSuccess(t)
	var got struct {
		Hooks []json.RawMessage `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &got); err != nil || len(got.Hooks) != 0 {
		t.Fatalf("remove --json listed hooks another rule still ignores: %s (%v)", r.Stdout, err)
	}

	sb.WriteConfig("targets: {}\nhooks:\n  external:\n    - command: '*/moshi-hook *'\n    - command: '*/moshi-hook stop'\n")
	text := sb.RunCLI("hooks", "external", "remove", "--command", "*/moshi-hook stop", "-g")
	text.AssertSuccess(t)
	text.AssertOutputContains(t, "Another rule still ignores")
	text.AssertOutputNotContains(t, "settings.json: Stop")
}

// A scope flag may come before the subcommand. --json reports whether the config
// changed; only a change is logged.
func TestHooksExternal_JSONReportsChangeAndLogs(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()
	type result struct {
		Action  string `json:"action"`
		Changed bool   `json:"changed"`
		Hooks   []struct {
			Target string `json:"target"`
		} `json:"hooks"`
	}
	add := func() result {
		r := sb.RunCLI("hooks", "external", "-g", "add", "--command", "*/moshi-hook *", "--json")
		r.AssertSuccess(t)
		var got result
		if err := json.Unmarshal([]byte(r.Stdout), &got); err != nil {
			t.Fatalf("add --json: %v\n%s", err, r.Stdout)
		}
		return got
	}
	if got := add(); got.Action != "add" || !got.Changed || len(got.Hooks) != 1 || got.Hooks[0].Target != "claude" {
		t.Fatalf("first add: %+v", got)
	}
	if got := add(); got.Changed {
		t.Fatalf("second add changed the config: %+v", got)
	}

	entries, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 10)
	if err != nil {
		t.Fatal(err)
	}
	var logged []map[string]any
	for _, e := range entries {
		if e.Command == "hooks external" {
			logged = append(logged, e.Args)
		}
	}
	if len(logged) != 1 || logged[0]["action"] != "add" || logged[0]["command"] != "*/moshi-hook *" {
		t.Fatalf("logged %v", logged)
	}
}

// Blocking a tool's hooks saves a rule; only a sync takes them out, and a backup holds them.
func TestHooksBlocked_SyncRemovesWhatTheRuleMatches(t *testing.T) {
	sb := newExternalSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")

	add := sb.RunCLI("hooks", "blocked", "add", "--command", "*/moshi-hook *", "-g")
	add.AssertSuccess(t)
	add.AssertOutputContains(t, "settings.json: Stop")
	if sb.ReadFile(settings) != moshiSettings {
		t.Fatal("adding a rule changed the Agent's file")
	}
	preview := sb.RunCLI("hooks", "sync", "--dry-run", "-g")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "moshi-hook")
	if sb.ReadFile(settings) != moshiSettings {
		t.Fatal("a dry run changed the Agent's file")
	}
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	if got := sb.ReadFile(settings); strings.Contains(got, "moshi-hook") || !strings.Contains(got, "echo mine") {
		t.Fatalf("after sync:\n%s", got)
	}
	sb.RunCLI("hooks", "blocked", "remove", "--command", "*/moshi-hook *", "-g").AssertSuccess(t)
	if got := sb.ReadFile(sb.ConfigPath); strings.Contains(got, "blocked") {
		t.Fatalf("rule kept:\n%s", got)
	}
}
