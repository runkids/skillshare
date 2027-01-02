package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/mcp"
)

// A project switch leaves the global server in place. The text preview must say
// which project turns the server off or back on, instead of showing "add" or "remove".
func TestCLI_SyncMCP_PreviewDescribesProjectSwitches(t *testing.T) {
	setupReplaceEntry(t)
	home := os.Getenv("HOME")
	cfgPath := os.Getenv("SKILLSHARE_CONFIG")
	project := filepath.Join(home, "project")
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project, 0700); err != nil {
		t.Fatal(err)
	}
	global := "source: " + filepath.Join(home, ".config", "skillshare", "skills") +
		"\ntargets: {}\nmcp:\n  servers:\n    base:\n      command: tool\n      targets: [claude]\n"
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := captureCmdStdout(t, func() error { return cmdSyncMCP(args) })
		if err != nil {
			t.Fatalf("sync mcp %v: %v\n%s", args, err, out)
		}
		return out
	}
	check := func(label, action, projectAction string) {
		t.Helper()
		out := run("-g", "-n")
		jsonOut := run("-g", "-n", "--json")
		var plan mcp.Plan
		if err := json.Unmarshal([]byte(jsonOut), &plan); err != nil {
			t.Fatalf("%s: invalid JSON: %v\n%s", label, err, jsonOut)
		}
		found := false
		for _, c := range plan.Changes {
			if c.Name == "base" && c.Switch {
				found = true
				if c.Action != projectAction || c.Root != project {
					t.Errorf("%s: unexpected JSON switch: %+v", label, c)
				}
			}
		}
		if !found {
			t.Fatalf("%s: no project switch in JSON:\n%s", label, jsonOut)
		}
		matched := false
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, "base") && strings.Contains(line, action) && strings.Contains(line, project) {
				matched = true
			}
		}
		if !matched {
			t.Errorf("%s: expected a row saying %q and naming project %s; output:\n%s", label, action, project, out)
		}
	}

	write(global + "  projects:\n    " + project + ":\n      targets: [claude]\n      servers:\n        base:\n          disabled: true\n")
	initial := run("-g", "-n")
	globalAdd := false
	for _, line := range strings.Split(initial, "\n") {
		if strings.Contains(line, "base") && strings.Contains(line, "add") && strings.Contains(line, filepath.Join(home, ".claude.json")) && !strings.Contains(line, project) {
			globalAdd = true
		}
	}
	if !globalAdd {
		t.Errorf("global server should still be shown as add; output:\n%s", initial)
	}
	check("disable", "turn off", "add")
	run("-g", "--json")
	write(global)
	check("enable", "turn on", "remove")
}
