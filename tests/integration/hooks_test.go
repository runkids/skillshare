//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

const hooksEntryYAML = `description: Log Bash calls
bindings:
  claude:
    events:
      PreToolUse:
        - matcher: Bash
          hooks:
            - type: command
              command: echo skillshare-hooks-test
`

func newHooksSandbox(t *testing.T) *testutil.Sandbox {
	t.Helper()
	sb := testutil.NewSandbox(t)
	sb.SetEnv("CLAUDE_CONFIG_DIR", "")
	sb.WriteConfig("targets: {}\n")
	return sb
}

func writeHooksEntry(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	path := filepath.Join(sb.Root, "entry.yaml")
	sb.WriteFile(path, hooksEntryYAML)
	return path
}

func TestHooksLifecycle_Claude(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.WriteFile(settings, `{"theme":"dark"}`)
	entry := writeHooksEntry(t, sb)

	sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "-g").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("add without --sync must only save the source")
	}
	sb.RunCLI("hooks", "sync", "--dry-run", "-g").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("dry-run wrote native configuration")
	}

	r := sb.RunCLI("hooks", "sync", "--json", "-g")
	r.AssertSuccess(t)
	var synced struct {
		BackupIDs []string `json:"backupIds"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &synced); err != nil {
		t.Fatalf("sync --json is not JSON: %v\n%s", err, r.Stdout)
	}
	written := sb.ReadFile(settings)
	if !strings.Contains(written, "skillshare-hooks-test") || !strings.Contains(written, `"theme"`) {
		t.Fatalf("sync did not merge the hook into settings.json:\n%s", written)
	}
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	if sb.ReadFile(settings) != written {
		t.Fatal("repeated sync changed settings.json")
	}
	if len(synced.BackupIDs) == 0 {
		t.Fatal("sync of an existing settings.json made no backup")
	}
	restore := sb.RunCLI("hooks", "restore", synced.BackupIDs[0], "--dry-run", "-g")
	restore.AssertSuccess(t)
	restore.AssertOutputContains(t, "Hooks source")
	if sb.ReadFile(settings) != written {
		t.Fatal("restore --dry-run changed settings.json")
	}

	sb.RunCLI("hooks", "disable", "bash-log", "--sync", "-g").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("disable --sync kept the native hook")
	}
	list := sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertOutputContains(t, "disabled")

	sb.RunCLI("hooks", "enable", "bash-log", "--sync", "-g").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("enable --sync did not republish the hook")
	}

	sb.RunCLI("hooks", "remove", "bash-log", "--sync", "-g").AssertSuccess(t)
	after := sb.ReadFile(settings)
	if strings.Contains(after, "skillshare-hooks-test") || !strings.Contains(after, `"theme"`) {
		t.Fatalf("remove --sync did not prune only the owned hook:\n%s", after)
	}
}

func TestHooksAddAndEditGuardExistence(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	entry := writeHooksEntry(t, sb)

	sb.RunCLI("hooks", "edit", "bash-log", "--file", entry, "-g").AssertFailure(t)
	sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "-g").AssertSuccess(t)
	again := sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "-g")
	again.AssertFailure(t)
	again.AssertAnyOutputContains(t, "already exists")
	sb.RunCLI("hooks", "edit", "bash-log", "--file", entry, "-g").AssertSuccess(t)
	sb.RunCLI("hooks", "enable", "missing", "-g").AssertFailure(t)
}

func TestHooksJSONOutputIsMachineReadable(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	entry := writeHooksEntry(t, sb)

	preview := sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "--dry-run", "--json", "-g")
	preview.AssertSuccess(t)
	var plan struct {
		Revision string `json:"revision"`
	}
	if err := json.Unmarshal([]byte(preview.Stdout), &plan); err != nil || plan.Revision == "" {
		t.Fatalf("dry-run JSON has no revision: %v\n%s", err, preview.Stdout)
	}
	if strings.Contains(sb.ReadFile(sb.ConfigPath), "bash-log") {
		t.Fatal("dry-run saved the source")
	}

	sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "-g").AssertSuccess(t)
	list := sb.RunCLI("hooks", "--json", "-g")
	list.AssertSuccess(t)
	var inventory struct {
		Source struct {
			Entries map[string]json.RawMessage `json:"entries"`
		} `json:"source"`
	}
	if err := json.Unmarshal([]byte(list.Stdout), &inventory); err != nil {
		t.Fatalf("list --json is not JSON: %v\n%s", err, list.Stdout)
	}
	if _, ok := inventory.Source.Entries["bash-log"]; !ok {
		t.Fatalf("list --json omitted the entry:\n%s", list.Stdout)
	}

	failed := sb.RunCLI("hooks", "enable", "missing", "--json", "-g")
	failed.AssertFailure(t)
	var errOut struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(failed.Stdout), &errOut); err != nil || errOut.Error == "" {
		t.Fatalf("JSON failure is not a JSON error: %v\n%s", err, failed.Stdout)
	}
}

func TestHooksRevisionMustMatchPreview(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	entry := writeHooksEntry(t, sb)
	sb.RunCLI("hooks", "add", "bash-log", "--file", entry, "-g").AssertSuccess(t)

	r := sb.RunCLI("hooks", "sync", "--revision", "stale", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "changed since preview")
	if _, err := os.Stat(filepath.Join(sb.Home, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Fatal("stale revision wrote native configuration")
	}
}

func TestHooksRemoveKeepFilesStopsManaging(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "--sync", "-g").AssertSuccess(t)
	written := sb.ReadFile(settings)

	sb.RunCLI("hooks", "remove", "bash-log", "--keep-files", "--sync", "-g").AssertFailure(t)
	dry := sb.RunCLI("hooks", "remove", "bash-log", "--keep-files", "--dry-run", "--json", "-g")
	dry.AssertSuccess(t)
	var plan struct {
		Changes []any `json:"changes"`
	}
	if err := json.Unmarshal([]byte(dry.Stdout), &plan); err != nil || len(plan.Changes) != 0 {
		t.Fatalf("dry-run plans changes (%v):\n%s", err, dry.Stdout)
	}

	sb.RunCLI("hooks", "remove", "bash-log", "--keep-files", "-g").AssertSuccess(t)
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	if sb.ReadFile(settings) != written {
		t.Fatalf("sync touched the hook it no longer manages:\n%s", sb.ReadFile(settings))
	}
	sb.RunCLI("hooks", "import", "--from", "claude", "-g").AssertOutputContains(t, "claude-pretooluse")
}

func TestHooksRejectsInapplicableArguments(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	for _, args := range [][]string{
		{"hooks", "list", "--sync"},
		{"hooks", "sync", "bash-log"},
		{"hooks", "sync", "--replace"},
		{"hooks", "restore", "id", "--replace"},
		{"hooks", "add", "bash-log"},
		{"hooks", "import"},
		{"hooks", "restore"},
		{"hooks", "bogus"},
		{"hooks", "list", "--unknown"},
		{"hooks", "edit", "bash-log", "--keep-files"},
		{"hooks", "list", "--trust"},
		{"sync", "hooks", "--trust"},
		{"hooks", "sync", "--yes"},
	} {
		sb.RunCLI(append(args, "-g")...).AssertFailure(t)
	}
	// Only hooks sync takes several names.
	r := sb.RunCLI("hooks", "enable", "bash-log", "stop-log", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, `unknown hooks argument "stop-log"`)
}

func TestHooksSyncReplaceTakesOverSeveralHooks(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)
	stop := filepath.Join(sb.Root, "stop.yaml")
	sb.WriteFile(stop, "bindings:\n  claude:\n    events:\n      Stop:\n        - hooks:\n            - type: command\n              command: echo skillshare-stop-test\n")
	sb.RunCLI("hooks", "add", "stop-log", "--file", stop, "-g").AssertSuccess(t)
	// Both definitions already exist, unowned, as after restoring config on a new machine.
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	native := `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo skillshare-hooks-test"}]}],"Stop":[{"hooks":[{"type":"command","command":"echo skillshare-stop-test"}]}]}}`
	sb.WriteFile(settings, native)

	r := sb.RunCLI("hooks", "sync", "bash-log", "--replace", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "skillshare hooks sync bash-log stop-log --replace")
	dry := sb.RunCLI("hooks", "sync", "bash-log", "stop-log", "--replace", "--dry-run", "-g")
	dry.AssertSuccess(t)
	if strings.Count(dry.Stdout, "adopt") != 2 || strings.Contains(dry.Stdout, "conflict") {
		t.Fatalf("dry-run did not list both takeovers:\n%s", dry.Stdout)
	}
	if sb.ReadFile(settings) != native {
		t.Fatal("dry-run wrote settings.json")
	}
	sb.RunCLI("hooks", "sync", "bash-log", "stop-log", "--replace", "-g").AssertSuccess(t)
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
}

func TestHooksImportDoesNotExecute(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	marker := filepath.Join(sb.Root, "executed")
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.WriteFile(settings, `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"touch `+marker+`"}]}]}}`)

	r := sb.RunCLI("hooks", "import", "--from", "claude", "--json", "-g")
	r.AssertSuccess(t)
	var candidates []struct {
		Name     string   `json:"name"`
		Problems []string `json:"problems"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &candidates); err != nil || len(candidates) == 0 {
		t.Fatalf("import produced no candidates: %v\n%s", err, r.Stdout)
	}
	name := candidates[0].Name
	sb.RunCLI("hooks", "import", "--from", "claude", name, "--dry-run", "-g").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(sb.ConfigPath), "touch") {
		t.Fatal("import --dry-run saved the source")
	}
	sb.RunCLI("hooks", "import", "--from", "claude", name, "-g").AssertSuccess(t)
	sb.RunCLI("hooks", "list", "-g").AssertOutputContains(t, name)
	// Importing takes the registration over, so sync needs no --replace.
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	if n := strings.Count(sb.ReadFile(settings), "touch "); n != 1 {
		t.Fatalf("taking over the imported hook left %d registrations, want 1", n)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("import executed a hook command")
	}
}

func TestHooksProjectModeWritesProjectFiles(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir()
	entry := writeHooksEntry(t, sb)

	sb.RunCLIInDir(project, "hooks", "add", "bash-log", "--file", entry, "--sync", "-p").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(filepath.Join(project, ".claude", "settings.json")), "skillshare-hooks-test") {
		t.Fatal("project sync did not write .claude/settings.json in the project")
	}
	if _, err := os.Stat(filepath.Join(sb.Home, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Fatal("project sync wrote the global Claude settings")
	}
	if strings.Contains(sb.ReadFile(sb.ConfigPath), "bash-log") {
		t.Fatal("project add saved to the global config")
	}
}

func TestSyncHooksAlias(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)

	sb.RunCLI("sync", "hooks", "--dry-run", "-g").AssertSuccess(t)
	if sb.FileExists(settings) {
		t.Fatal("sync hooks --dry-run wrote settings.json")
	}
	sb.RunCLI("sync", "hooks", "bash-log", "--replace", "-g").AssertFailure(t)
	sb.RunCLI("sync", "-g", "hooks").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("sync hooks did not write settings.json")
	}
}

func TestSyncWithoutAllLeavesHooks(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)

	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if sb.FileExists(filepath.Join(sb.Home, ".claude", "settings.json")) {
		t.Fatal("plain sync applied hooks")
	}
}

func TestSyncAllIncludesHooks(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)

	preview := sb.RunCLI("sync", "--all", "--dry-run", "--json", "-g")
	preview.AssertSuccess(t)
	var output struct {
		Hooks struct {
			Plan struct {
				Changes []struct {
					Name string `json:"name"`
				} `json:"changes"`
			} `json:"plan"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(preview.Stdout), &output); err != nil || len(output.Hooks.Plan.Changes) == 0 {
		t.Fatalf("sync --all --dry-run omitted hooks: %v\n%s", err, preview.Stdout)
	}
	if sb.FileExists(settings) {
		t.Fatal("sync --all --dry-run wrote settings.json")
	}
	sb.RunCLI("sync", "--all", "-g").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(settings), "skillshare-hooks-test") {
		t.Fatal("sync --all did not apply hooks")
	}
}

func TestSyncAllHooksConflictStopsEveryResource(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\nmcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n")
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo skillshare-hooks-test"}]}]}}`)

	r := sb.RunCLI("sync", "--all", "--json", "-g")
	r.AssertFailure(t)
	var output struct {
		Error string `json:"error"`
		Hooks struct {
			Plan struct {
				Blocked bool `json:"blocked"`
			} `json:"plan"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &output); err != nil || !strings.Contains(output.Error, "hooks conflicts") || !output.Hooks.Plan.Blocked {
		t.Fatalf("conflict not reported as JSON: %v\n%s", err, r.Stdout)
	}
	if sb.FileExists(filepath.Join(sb.Home, ".claude.json")) {
		t.Fatal("a hooks conflict still let MCP sync")
	}
}

func TestHooksImportRejectsUnknownNativeName(t *testing.T) {
	for _, events := range []string{
		`"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}]`,
		`"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo other"}]}]`,
	} {
		sb := newHooksSandbox(t)
		defer sb.Cleanup()
		settings := filepath.Join(sb.Home, ".claude", "settings.json")
		sb.WriteFile(settings, `{"hooks":{`+events+`}}`)
		r := sb.RunCLI("hooks", "import", "stop", "--from", "claude", "-g")
		r.AssertFailure(t)
		r.AssertAnyOutputContains(t, `hook "stop" not found in claude`)
		sb.RunCLI("hooks", "import", "--from", "claude", "-g").AssertOutputContains(t, "claude-stop")
	}
}

func TestHooksImport_TakesOverAndPlansShowEventDetail(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	settings := filepath.Join(sb.Home, ".claude", "settings.json")
	sb.WriteFile(settings, `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo stop","timeout":5}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo guard"}]}]}}`)

	r := sb.RunCLI("hooks", "import", "--from", "claude", "-g")
	r.AssertSuccess(t)
	if n := strings.Count(r.Stdout, "takes over the existing registrations"); n != 1 {
		t.Fatalf("the shared import explanation must be printed once, got %d:\n%s", n, r.Stdout)
	}
	sb.RunCLI("hooks", "import", "--from", "claude", "claude-stop", "-g").AssertSuccess(t)
	r = sb.RunCLI("hooks", "sync", "--dry-run", "-g")
	r.AssertSuccess(t)
	r.AssertOutputContains(t, "adopt")
	r.AssertOutputNotContains(t, "conflict")

	both := filepath.Join(sb.Root, "both.yaml")
	sb.WriteFile(both, "bindings:\n  claude:\n    events:\n      Stop: [{hooks: [{type: command, command: echo stop, timeout: 5}]}]\n      Stopp: [{hooks: [{type: command, command: echo typo}]}]\n")
	sb.RunCLI("hooks", "edit", "claude-stop", "--file", both, "--sync", "-g").AssertSuccess(t)
	narrowed := filepath.Join(sb.Root, "narrowed.yaml")
	sb.WriteFile(narrowed, "bindings:\n  claude:\n    events:\n      Stop: [{hooks: [{type: command, command: echo stop, timeout: 5}]}]\n")
	r = sb.RunCLI("hooks", "edit", "claude-stop", "--file", both, "--dry-run", "-g")
	r.AssertSuccess(t)
	r.AssertOutputContains(t, `does not document the event "Stopp"`)
	r = sb.RunCLI("hooks", "edit", "claude-stop", "--file", narrowed, "--dry-run", "-g")
	r.AssertSuccess(t)
	r.AssertOutputContains(t, "~/.claude/settings.json  − Stopp")
	r.AssertOutputNotContains(t, "remove")
}

func TestHooksAccountTargets_Codex(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.SetEnv("CODEX_HOME", "")
	sb.SetEnv("PI_CODING_AGENT_DIR", "")
	sb.WriteConfig("targets:\n  codex-2: {agent: codex, config_dir: ~/.codex-2, skills: {enabled: false}}\n  codex-3: {agent: codex, config_dir: ~/.codex-3, skills: {enabled: false}}\n")
	if err := os.MkdirAll(filepath.Join(sb.Home, ".codex-2"), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(sb.Root, "entry.yaml")
	sb.WriteFile(file, "bindings:\n  codex: &codex\n    events: {SessionStart: [{hooks: [{type: command, command: echo account}]}]}\n  codex-2: *codex\n  codex-3: *codex\n")
	sb.RunCLI("hooks", "add", "k", "--file", file, "-g", "--sync").AssertSuccess(t)
	path := filepath.Join(sb.Home, ".codex-2", "hooks.json")
	if !strings.Contains(sb.ReadFile(path), "echo account") {
		t.Fatal("account hook missing")
	}
	if _, err := os.Stat(filepath.Join(sb.Home, ".codex-3")); !os.IsNotExist(err) {
		t.Fatal("missing home created")
	}
	sb.SetEnv("CODEX_HOME", filepath.Join(sb.Home, ".codex-2"))
	r := sb.RunCLI("hooks", "sync", "-g", "--dry-run", "--json")
	r.AssertSuccess(t)
	var p struct {
		Changes  []struct{ Action string }
		Warnings []string
	}
	if err := json.Unmarshal([]byte(r.Stdout), &p); err != nil {
		t.Fatal(err)
	}
	for _, c := range p.Changes {
		if c.Action != "unchanged" {
			t.Fatal(r.Stdout)
		}
	}
	if !strings.Contains(strings.Join(p.Warnings, "\n"), "CODEX_HOME") {
		t.Fatal(r.Stdout)
	}
	// sync --all still resolves every hooks home identically (MCP is empty here).
	sb.RunCLI("sync", "--all", "-g", "--dry-run", "--json").AssertSuccess(t)
	sb.RunCLI("hooks", "import", "--from", "codex-2", "-g", "--json").AssertSuccess(t)
	sb.RunCLI("target", "remove", "codex-2", "-g").AssertOutputContains(t, "hooks.entries.k still names codex-2")
}

func TestHooksAccountBindingInProjectRefused(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.SetEnv("CODEX_HOME", "")
	root := filepath.Join(sb.Root, "project")
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets: []\n")
	file := filepath.Join(sb.Root, "entry.yaml")
	sb.WriteFile(file, "bindings:\n  codex-2:\n    events: {Stop: [{hooks: [{type: command, command: x}]}]}\n")
	r := sb.RunCLIInDir(root, "hooks", "add", "k", "--file", file, "-p")
	r.AssertFailure(t)
	r.AssertOutputContains(t, `unsupported Agent "codex-2"`)
}

func TestHooksAccountTargets_ReportsConfigLoadError(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("audit:\n  block_threshold: BOGUS\ntargets:\n  codex-2: {agent: codex, config_dir: ~/.codex-2, skills: {enabled: false}}\nhooks:\n  entries:\n    k:\n      bindings:\n        codex-2:\n          events: {Stop: [{hooks: [{type: command, command: x}]}]}\n")
	r := sb.RunCLI("hooks", "sync", "-g", "--dry-run")
	r.AssertFailure(t)
	r.AssertOutputContains(t, "invalid audit.block_threshold")
	r.AssertOutputNotContains(t, `unsupported Agent "codex-2"`)
}

// fakeCodexAppServer answers initialize, hooks/list (one untrusted handler at
// SessionStart group 0) and config/batchWrite, logging each batch to batch.log and
// the CODEX_HOME it was started with to env.log. Like Codex, it falls back to ~/.codex.
const fakeCodexAppServer = `#!/bin/sh
[ "$1" = app-server ] || exit 2
env="${CODEX_HOME:-unset}"
CODEX_HOME="${CODEX_HOME:-$HOME/.codex}"
echo "$env" >> "$CODEX_HOME/env.log"
while IFS= read -r line; do
  case "$line" in
    *'"method":"initialize"'*) echo '{"id":1,"result":{}}' ;;
    *'"method":"hooks/list"'*) printf '{"id":2,"result":{"data":[{"hooks":[{"key":"%s/hooks.json:session_start:0:0","sourcePath":"%s/hooks.json","enabled":true,"currentHash":"sha256:fake","trustStatus":"untrusted"}]}]}}\n' "$CODEX_HOME" "$CODEX_HOME" ;;
    *'"method":"config/batchWrite"'*) printf '%s\n' "$line" >> "$CODEX_HOME/batch.log"; echo '{"id":3,"result":{}}' ;;
  esac
done
`

func TestHooksSyncTrustRecordsCodexTrust(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake codex is a shell script")
	}
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.SetEnv("CODEX_HOME", "")
	entry := filepath.Join(sb.Root, "entry.yaml")
	sb.WriteFile(entry, "bindings:\n  codex:\n    events:\n      SessionStart:\n        - hooks:\n            - type: command\n              command: echo trust-test\n")
	sb.RunCLI("hooks", "add", "start", "--file", entry, "-g").AssertSuccess(t)
	codexHome := filepath.Join(sb.Home, ".codex")

	// Without codex on PATH the files are still written, and the failure says so.
	path := os.Getenv("PATH")
	sb.SetEnv("PATH", t.TempDir())
	r := sb.RunCLI("hooks", "sync", "--trust", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "Codex trust was not recorded")
	if !strings.Contains(sb.ReadFile(filepath.Join(codexHome, "hooks.json")), "trust-test") {
		t.Fatal("hooks.json not written")
	}

	bin := t.TempDir()
	sb.WriteFile(filepath.Join(bin, "codex"), fakeCodexAppServer)
	if err := os.Chmod(filepath.Join(bin, "codex"), 0755); err != nil {
		t.Fatal(err)
	}
	os.Setenv("PATH", bin+string(os.PathListSeparator)+path) // Cleanup restores the original PATH.
	// Without a terminal nobody saw the command: it is listed, and nothing is trusted.
	r = sb.RunCLI("hooks", "sync", "--trust", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "echo trust-test")
	r.AssertAnyOutputContains(t, "--yes")
	if _, err := os.Stat(filepath.Join(codexHome, "batch.log")); !os.IsNotExist(err) {
		t.Fatal("trust was recorded without --yes")
	}

	r = sb.RunCLI("hooks", "sync", "--trust", "--yes", "--json", "-g")
	r.AssertSuccess(t)
	var result struct {
		CodexTrust []struct{ Target, Entry, Key, Command, Action string } `json:"codexTrust"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &result); err != nil || len(result.CodexTrust) != 1 {
		t.Fatalf("result: %v\n%s", err, r.Stdout)
	}
	if got := result.CodexTrust[0]; got.Target != "codex" || got.Entry != "start" || got.Action != "trusted" || got.Command != "echo trust-test" {
		t.Fatalf("trust = %+v", got)
	}
	// The default home is found the way the user's Codex finds it: without CODEX_HOME.
	if env := sb.ReadFile(filepath.Join(codexHome, "env.log")); strings.Contains(env, codexHome) || !strings.Contains(env, "unset") {
		t.Fatalf("default home was started with CODEX_HOME set: %s", env)
	}
	batch := sb.ReadFile(filepath.Join(codexHome, "batch.log"))
	want := `"keyPath":"hooks.state.\"` + codexHome + `/hooks.json:session_start:0:0\".trusted_hash","mergeStrategy":"replace","value":"sha256:fake"`
	if !strings.Contains(batch, want) {
		t.Fatalf("batchWrite = %s\nwant %s", batch, want)
	}

	// Trust is opt-in: a plain sync never starts Codex.
	if err := os.Remove(filepath.Join(codexHome, "batch.log")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(codexHome, "batch.log")); !os.IsNotExist(err) {
		t.Fatal("sync without --trust wrote Codex trust")
	}
}

// A hook sync refuses stays listed with its fix, and only writes stop.
func TestHooksListShowsBrokenHookWhileSyncWaits(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`targets: {}
hooks:
  entries:
    shared-memory:
      bindings:
        antigravity:
          events:
            SessionStart:
              - hooks:
                  - command: echo memory
`)
	list := sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertRowContains(t, "shared-memory", "needs a fix")
	list.AssertOutputContains(t, `"SessionStart": [`)
	sb.RunCLI("hooks", "sync", "-g").AssertFailure(t)
}

// Global hooks.projects entries are rows of their own, with the folder they belong to,
// also when a global hook has the same name.
func TestHooksList_ShowsProjectEntriesWithFolder(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	if err := os.Mkdir(filepath.Join(sb.Home, "checkout"), 0755); err != nil {
		t.Fatal(err)
	}
	projects := `  projects:
    ~/checkout:
      entries:
        guard:
          bindings:
            claude:
              events:
                PreToolUse:
                  - hooks:
                      - type: command
                        command: echo project
        a-long-project-hook-name:
          enabled: false
          bindings:
            claude:
              events:
                Stop:
                  - hooks:
                      - type: command
                        command: echo off
`
	sb.WriteConfig("targets: {}\nhooks:\n" + projects)
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	list := sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertOutputContains(t, "✓ guard                     claude (~/checkout)\n")
	list.AssertRowContains(t, "a-long-project-hook-name", "disabled · claude (~/checkout)")
	list.AssertOutputNotContains(t, "No hooks configured")

	sb.WriteConfig(`targets: {}
hooks:
  entries:
    guard:
      bindings:
        cursor:
          events:
            stop:
              - command: echo global
` + projects)
	list = sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertRowContains(t, "guard", "cursor\n")
	list.AssertRowContains(t, "guard", "claude (~/checkout)")

	sb.WriteConfig("targets: {}\nhooks:\n  projects:\n    ~/checkout:\n      entries: {}\n")
	sb.RunCLI("hooks", "list", "-g").AssertOutputContains(t, "No hooks configured")
}

// A broken hooks.projects entry marks only its own row. hooks edit cannot reach it, so
// the command is not suggested.
func TestHooksListShowsBrokenProjectHook(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`targets: {}
hooks:
  entries:
    shared-memory:
      bindings:
        cursor:
          events:
            stop:
              - command: echo global
  projects:
    ~/checkout:
      entries:
        shared-memory:
          bindings:
            antigravity:
              events:
                SessionStart:
                  - hooks:
                      - command: echo memory
`)
	list := sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertRowContains(t, "shared-memory", "cursor\n")
	list.AssertRowContains(t, "shared-memory", "needs a fix · antigravity (~/checkout)")
	list.AssertOutputContains(t, `"SessionStart": [`)
	list.AssertOutputNotContains(t, "skillshare hooks edit")
}

// Hooks another tool installs, named in hooks.external, are listed apart from the
// hooks Skillshare could manage and are not offered for import.
func TestHooksList_ShowsExternalHooksApart(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("targets: {}\nhooks:\n  external:\n    - command: '*/moshi-hook *'\n")
	sb.WriteFile(filepath.Join(sb.Home, ".claude", "settings.json"), `{"hooks":{
		"Stop":[{"hooks":[{"type":"command","command":"/opt/moshi/moshi-hook stop"}]}],
		"PreToolUse":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}`)

	list := sb.RunCLI("hooks", "list", "-g")
	list.AssertSuccess(t)
	list.AssertRowContains(t, "claude", "not managed")
	list.AssertRowContains(t, "claude", "external")
	list.AssertOutputContains(t, "settings.json: Stop")

	asJSON := sb.RunCLI("hooks", "list", "--json", "-g")
	asJSON.AssertSuccess(t)
	var inv struct {
		Unmanaged []struct{ Names []string } `json:"unmanaged"`
		External  []struct{ Names []string } `json:"external"`
	}
	if err := json.Unmarshal([]byte(asJSON.Stdout), &inv); err != nil {
		t.Fatal(err)
	}
	if len(inv.Unmanaged) != 1 || strings.Join(inv.Unmanaged[0].Names, ",") != "PreToolUse" ||
		len(inv.External) != 1 || strings.Join(inv.External[0].Names, ",") != "Stop" {
		t.Fatalf("unmanaged %+v, external %+v", inv.Unmanaged, inv.External)
	}

	imported := sb.RunCLI("hooks", "import", "--from", "claude", "--json", "-g")
	imported.AssertSuccess(t)
	imported.AssertOutputNotContains(t, "moshi-hook")
}

func TestSyncAllSkipsMissingProjectRoots(t *testing.T) {
	for _, state := range []string{"absent", "renamed"} {
		t.Run(state, func(t *testing.T) {
			sb := newHooksSandbox(t)
			defer sb.Cleanup()
			root := filepath.Join(sb.Home, "checkout")
			config := `targets: {}
mcp:
  projects:
    ~/checkout:
      servers:
        shop:
          command: echo
          targets: [cursor]
hooks:
  projects:
    ~/checkout:
      entries:
        guard:
          bindings:
            claude:
              events:
                PreToolUse:
                  - hooks:
                      - type: command
                        command: echo project
`
			sb.WriteConfig(config)
			if state == "renamed" {
				if err := os.Mkdir(root, 0755); err != nil {
					t.Fatal(err)
				}
				sb.RunCLI("sync", "--all", "-g").AssertSuccess(t)
				for _, path := range []string{".cursor/mcp.json", ".claude/settings.json"} {
					if !sb.FileExists(filepath.Join(root, path)) {
						t.Fatalf("missing initial %s", path)
					}
				}
				if err := os.Rename(root, root+"-moved"); err != nil {
					t.Fatal(err)
				}
			}
			for _, scope := range []string{"--all", "mcp", "hooks"} {
				preview := sb.RunCLI("sync", scope, "-g", "--dry-run")
				preview.AssertSuccess(t)
				preview.AssertAnyOutputContains(t, "checkout")
				if scope != "hooks" {
					preview.AssertAnyOutputContains(t, "mcp.projects")
				}
				if scope != "mcp" {
					preview.AssertAnyOutputContains(t, "hooks.projects")
				}
				preview.AssertOutputNotContains(t, "No MCP servers configured")
			}
			config = strings.Replace(config, "mcp:\n", "mcp:\n  servers:\n    global-note: {command: echo, targets: [cursor]}\n", 1)
			sb.WriteConfig(config)
			r := sb.RunCLI("sync", "--all", "-g", "--json")
			r.AssertSuccess(t)
			if _, err := os.Stat(root); !os.IsNotExist(err) {
				t.Fatal("sync recreated the missing checkout")
			}
			if !strings.Contains(sb.ReadFile(filepath.Join(sb.Home, ".cursor", "mcp.json")), "global-note") {
				t.Fatal("global sync was skipped")
			}
			r.AssertOutputContains(t, "mcp.projects")
			r.AssertOutputContains(t, "hooks.projects")
			r.AssertOutputContains(t, "checkout")
			if state == "renamed" {
				if err := os.Rename(root+"-moved", root); err != nil {
					t.Fatal(err)
				}
				sb.WriteConfig(strings.ReplaceAll(strings.Replace(config, "echo project", "echo restored", 1), "command: echo\n", "command: restored\n"))
				sb.RunCLI("sync", "--all", "-g").AssertSuccess(t)
				for _, path := range []string{".cursor/mcp.json", ".claude/settings.json"} {
					if !strings.Contains(sb.ReadFile(filepath.Join(root, path)), "restored") {
						t.Fatalf("did not resume managing %s", path)
					}
				}
			}
		})
	}
}
