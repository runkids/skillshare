package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var museEntry = `{"bindings":{"muse":` + adapterEntry["muse"] + `}}`

// Muse refuses every command on a settings file without schema_version, so a file
// Skillshare creates starts with it, and the file goes once the last hook does.
func TestMuseSyncCreatesSettingsWithSchemaVersion(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, museEntry)})
	path := filepath.Join(e.home, ".config", "muse", "settings.json")
	var doc map[string]any
	must(t, json.Unmarshal([]byte(read(t, path)), &doc))
	if doc["schema_version"] != float64(1) || len(events(t, path, true)["PreToolUse"]) != 1 {
		t.Fatalf("settings.json: %s", read(t, path))
	}
	save(t, e.service, Mutation{Name: "guard", Remove: true})
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("a settings file Skillshare created must go with its last hook: %v", err)
	}
}

// settings.json is shared with the MCP servers and with Muse's own hooks.state, which
// is not an event, so a sync and a remove leave both as they are.
func TestMuseSyncKeepsServersAndHookState(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".config", "muse", "settings.json")
	original := `{
  "schema_version": 1,
  "mcpServers": {
    "docs": {"type": "stdio", "command": "docs-mcp"}
  },
  "hooks": {
    "state": {"a1b2": {"enabled": false}},
    "Stop": [{"hooks": [{"type": "command", "command": "echo mine"}]}]
  }
}
`
	write(t, path, original)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, museEntry)})
	got := read(t, path)
	if !strings.Contains(got, `"state": {"a1b2": {"enabled": false}}`) || !strings.Contains(got, `"docs": {"type": "stdio", "command": "docs-mcp"}`) || len(events(t, path, true)["PreToolUse"]) != 1 {
		t.Fatalf("sync must add the hook and keep the rest:\n%s", got)
	}
	save(t, e.service, Mutation{Name: "guard", Remove: true})
	if got := read(t, path); got != original {
		t.Fatalf("remove must restore the file:\n%s", got)
	}
}

// A settings file that lacks schema_version gets it, as the MCP sync does.
func TestMuseSyncAddsSchemaVersionToExistingSettings(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".config", "muse", "settings.json")
	write(t, path, "{\n  \"model\": \"x\"\n}\n")
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, museEntry)})
	var doc map[string]any
	must(t, json.Unmarshal([]byte(read(t, path)), &doc))
	if doc["schema_version"] != float64(1) || doc["model"] != "x" {
		t.Fatalf("settings.json: %s", read(t, path))
	}
}

// Project hooks live in .muse/hooks.json, which needs no schema_version.
func TestMuseProjectWritesHooksJSON(t *testing.T) {
	e := newEnv(t)
	root := t.TempDir()
	s := e.project(root)
	save(t, s, Mutation{Name: "guard", Entry: entry(t, museEntry)})
	path := filepath.Join(root, ".muse", "hooks.json")
	if got := read(t, path); strings.Contains(got, "schema_version") || len(events(t, path, true)["PreToolUse"]) != 1 {
		t.Fatalf("hooks.json: %s", got)
	}
}

func TestMuseAccountSyncsIntoItsConfigDir(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.home, ".muse-work", "muse")
	must(t, os.MkdirAll(dir, 0755))
	e.service.Accounts = map[string]Account{"muse-work": {Agent: "muse", Dir: dir}}
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, strings.Replace(museEntry, `"muse"`, `"muse-work"`, 1))})
	if got := events(t, filepath.Join(dir, "settings.json"), true); len(got["PreToolUse"]) != 1 {
		t.Fatalf("account settings: %v", got)
	}
}

// Muse skips a handler with a field it does not list, and a field of the wrong type
// turns off every hook in the file, so both are refused before anything is written.
func TestMuseValidatesHandlers(t *testing.T) {
	group := func(event, handler string) string {
		return `{"bindings":{"muse":{"events":{"` + event + `":[{"hooks":[` + handler + `]}]}}}}`
	}
	valid := []string{
		group("PreToolUse", `{"type":"command","command":"echo","timeout":0,"statusMessage":"Checking","async":true,"commandWindows":"echo","if":"Bash(git *)"}`),
		group("UserPromptSubmit", `{"type":"command","command":"echo","outputCapabilities":["skills.v1"]}`),
		group("Stop", `{"type":"command","command_windows":"echo","onFailure":{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo"}}}`),
		`{"bindings":{"muse":{"events":{"Stop":[{"matcher":"*","hooks":[{"type":"command","command":"echo"}]}]}}}}`,
	}
	for _, doc := range valid {
		if _, err := ParseEntry([]byte(doc)); err != nil {
			t.Errorf("%s: %v", doc, err)
		}
	}
	invalid := map[string]string{
		"unknown field":          group("PreToolUse", `{"type":"command","command":"echo","once":true}`),
		"fractional timeout":     group("PreToolUse", `{"type":"command","command":"echo","timeout":1.5}`),
		"string timeout":         group("PreToolUse", `{"type":"command","command":"echo","timeout":"10"}`),
		"prompt type":            group("PreToolUse", `{"type":"prompt","command":"echo"}`),
		"no command":             group("PreToolUse", `{"type":"command"}`),
		"async string":           group("PreToolUse", `{"type":"command","command":"echo","async":"yes"}`),
		"capability event":       group("Stop", `{"type":"command","command":"echo","outputCapabilities":["skills.v1"]}`),
		"capability value":       group("PostToolUse", `{"type":"command","command":"echo","outputCapabilities":["x"]}`),
		"if outside tool events": group("Stop", `{"type":"command","command":"echo","if":"Bash"}`),
		"async onFailure":        group("PreToolUse", `{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo","async":true}}`),
		"onFailure too deep":     group("PreToolUse", `{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo","onFailure":{"type":"command","command":"echo"}}}}}`),
		"matcher on Stop":        `{"bindings":{"muse":{"events":{"Stop":[{"matcher":"Bash","hooks":[{"type":"command","command":"echo"}]}]}}}}`,
		"state event":            group("state", `{"type":"command","command":"echo"}`),
	}
	for name, doc := range invalid {
		if _, err := ParseEntry([]byte(doc)); err == nil {
			t.Errorf("%s: accepted %s", name, doc)
		}
	}
}

// Import offers Muse's events, never its hooks.state, and editing a hook in place
// keeps that state and the MCP servers.
func TestMuseImportAndNativeEditKeepHookState(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".config", "muse", "settings.json")
	write(t, path, `{"schema_version": 1, "mcpServers": {"docs": {"type": "stdio", "command": "docs-mcp"}}, "hooks": {"state": {"a1b2": {"enabled": false}}, "Stop": [{"hooks": [{"type": "command", "command": "echo mine"}]}]}}`+"\n")
	candidates, err := e.service.Import(ImportRequest{From: "muse"})
	must(t, err)
	if len(candidates) != 1 || candidates[0].Name != "muse-stop" || !candidates[0].Editable {
		t.Fatalf("candidates: %+v", candidates)
	}
	nativeEdit(t, e.service, NativeEdit{Target: "muse", Before: candidates[0].Entry.Bindings["muse"].Events})
	got := read(t, path)
	if strings.Contains(got, "echo mine") || !strings.Contains(got, `"state":{"a1b2":{"enabled":false}}`) || !strings.Contains(got, "docs-mcp") {
		t.Fatalf("only the Stop hook may go:\n%s", got)
	}
}

// Restoring the backup of a remove that deleted settings.json brings it back whole.
func TestMuseRestoreRecreatesDeletedSettings(t *testing.T) {
	e := newEnv(t)
	save(t, e.service, Mutation{Name: "guard", Entry: entry(t, museEntry)})
	path := filepath.Join(e.home, ".config", "muse", "settings.json")
	written := read(t, path)
	r := save(t, e.service, Mutation{Name: "guard", Remove: true})
	if len(r.BackupIDs) != 1 {
		t.Fatalf("backups: %v", r.BackupIDs)
	}
	p, err := e.service.PreviewRestore(r.BackupIDs[0])
	must(t, err)
	_, err = e.service.Restore(r.BackupIDs[0], p.Revision)
	must(t, err)
	if got := read(t, path); got != written {
		t.Fatalf("restored:\n%s\nwant:\n%s", got, written)
	}
}

// Muse also runs the managed hooks file its settings name, which Skillshare lists
// but never edits or imports.
func TestMuseListsManagedHooksFile(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.home, ".config", "muse")
	write(t, filepath.Join(dir, "settings.json"), `{"schema_version": 1, "managed_hooks_path": "managed-hooks.json"}`+"\n")
	managed := filepath.Join(dir, "managed-hooks.json")
	write(t, managed, `{"hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "policy-check"}]}]}}`+"\n")
	inv, err := e.service.List()
	must(t, err)
	for _, u := range inv.Unmanaged {
		if u.Path == managed {
			if u.Target != "muse" || u.Importable || strings.Join(u.Names, ",") != "SessionStart" {
				t.Fatalf("managed source: %+v", u)
			}
			return
		}
	}
	t.Fatalf("managed hooks file not listed: %+v", inv.Unmanaged)
}
