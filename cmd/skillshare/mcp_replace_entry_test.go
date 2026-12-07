package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/mcp"
)

// setupReplaceEntry writes a global config whose servers target Antigravity and an
// Antigravity file that already holds unmanaged entries with the given names.
func setupReplaceEntry(t *testing.T, unmanaged ...string) (agyPath string) {
	t.Helper()
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config", "skillshare")
	skillsDir := filepath.Join(cfgDir, "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	agyPath = filepath.Join(home, ".gemini", "config", "mcp_config.json")
	if err := os.MkdirAll(filepath.Dir(agyPath), 0755); err != nil {
		t.Fatal(err)
	}
	var entries []string
	for _, name := range unmanaged {
		entries = append(entries, `"`+name+`":{"command":"uvx","args":["old-pin"]}`)
	}
	if err := os.WriteFile(agyPath, []byte(`{"mcpServers":{`+strings.Join(entries, ",")+`}}`), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := "source: " + skillsDir + "\ntargets: {}\nmcp:\n  servers:\n"
	for _, name := range []string{"aws-mcp", "docs"} {
		cfg += "    " + name + ":\n      transport: stdio\n      command: uvx\n      args:\n        - " + name + "==2.0.0\n      targets:\n        - antigravity\n"
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("SKILLSHARE_STATE_DIR", filepath.Join(home, ".local", "state", "skillshare"))
	return agyPath
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCLI_SyncMCP_ReplaceEntry(t *testing.T) {
	agyPath := setupReplaceEntry(t, "aws-mcp")

	if err := cmdSyncMCP([]string{"-g", "--dry-run"}); err == nil {
		t.Fatal("expected a conflict without --replace-entry")
	}
	before := readFileString(t, agyPath)
	if err := cmdSyncMCP([]string{"-g", "--dry-run", "--replace-entry", "antigravity:aws-mcp"}); err != nil {
		t.Fatalf("dry run with --replace-entry should preview a clean plan: %v", err)
	}
	if got := readFileString(t, agyPath); got != before {
		t.Fatalf("dry run changed the Agent file:\n%s", got)
	}

	if err := cmdSyncMCP([]string{"-g", "--replace-entry", "antigravity:aws-mcp"}); err != nil {
		t.Fatalf("sync mcp --replace-entry: %v", err)
	}
	if got := readFileString(t, agyPath); !strings.Contains(got, "aws-mcp==2.0.0") {
		t.Fatalf("aws-mcp was not replaced with the source definition:\n%s", got)
	}
	if err := cmdSyncMCP([]string{"-g", "--dry-run"}); err != nil {
		t.Fatalf("the next sync should be clean: %v", err)
	}
}

func TestCLI_SyncMCP_ReplaceEntryLeavesOtherConflictsBlocking(t *testing.T) {
	agyPath := setupReplaceEntry(t, "aws-mcp", "docs")
	before := readFileString(t, agyPath)

	if err := cmdSyncMCP([]string{"-g", "--replace-entry", "antigravity:aws-mcp"}); err == nil {
		t.Fatal("expected the unnamed docs conflict to block the sync")
	}
	if got := readFileString(t, agyPath); got != before {
		t.Fatalf("a blocked sync changed the Agent file:\n%s", got)
	}
}

func TestCLI_SyncMCP_ReplaceEntryRejectsUnknownEntry(t *testing.T) {
	setupReplaceEntry(t, "aws-mcp")

	err := cmdSyncMCP([]string{"-g", "--dry-run", "--replace-entry", "antigravity:missing"})
	if err == nil || !strings.Contains(err.Error(), "does not refer to a selected MCP entry") {
		t.Fatalf("expected an unknown entry to be rejected, got %v", err)
	}
}

func TestCLI_MCP_ReplaceEntryOnlyForSync(t *testing.T) {
	for _, args := range [][]string{
		{"list", "-g", "--replace-entry", "antigravity:aws-mcp"},
		{"remove", "aws-mcp", "-g", "--replace-entry", "antigravity:aws-mcp"},
	} {
		err := cmdMCP(args)
		if err == nil || !strings.Contains(err.Error(), "--replace-entry only applies to skillshare sync mcp") {
			t.Fatalf("mcp %s: expected --replace-entry to be rejected, got %v", args[0], err)
		}
	}
}

func TestReplaceEntryCommand(t *testing.T) {
	unmanaged := mcp.Change{Target: "antigravity", Name: "aws-mcp", Action: "conflict", Message: "existing entry is not managed"}
	inRoot := unmanaged
	inRoot.Root = "/work/api"
	liveOwner := mcp.Change{Target: "claude", Name: "docs", Action: "conflict", Message: "managed by another Skillshare config: /other/config.yaml"}
	create := mcp.Change{Target: "claude", Name: "notes", Action: "create"}
	named := []mcp.Resolution{{Target: "cursor", Name: "search", Action: "replace"}}

	for _, tc := range []struct {
		name    string
		changes []mcp.Change
		named   []mcp.Resolution
		project bool
		want    string
	}{
		{"one flag per target and name, global scope kept", []mcp.Change{unmanaged, inRoot, create}, nil, false,
			"skillshare sync mcp -g --replace-entry antigravity:aws-mcp"},
		{"project scope kept", []mcp.Change{unmanaged}, nil, true,
			"skillshare sync mcp -p --replace-entry antigravity:aws-mcp"},
		{"entries already named come first", []mcp.Change{unmanaged}, named, false,
			"skillshare sync mcp -g --replace-entry cursor:search --replace-entry antigravity:aws-mcp"},
		{"nothing new to settle", []mcp.Change{create}, named, false, ""},
		// A live owner keeps its entry whatever the flags say, so no command settles the sync.
		{"a live-owner conflict suppresses the hint", []mcp.Change{unmanaged, liveOwner}, nil, false, ""},
		{"a named live-owner entry suppresses the hint", []mcp.Change{unmanaged, liveOwner},
			[]mcp.Resolution{{Target: "claude", Name: "docs", Action: "replace"}}, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &mcp.Service{}
			if tc.project {
				service.ProjectRoot = "/work/api"
			}
			if got := replaceEntryCommand(service, &mcp.Plan{Changes: tc.changes}, tc.named); got != tc.want {
				t.Fatalf("replaceEntryCommand = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSyncCompletionsIncludeReplaceEntry(t *testing.T) {
	want := map[string]string{
		"bash":       "local sync_flags=\"--all --plugins --dry-run -n --force -f --json --quiet -q --replace-entry",
		"zsh":        "'*--replace-entry[mcp: back up and overwrite an unmanaged Agent entry (target:server)]:entry:'",
		"fish":       "complete -c skillshare -n '__fish_skillshare_using_command sync' -l replace-entry -r",
		"powershell": "'sync' = '--all', '--plugins', '--dry-run', '-n', '--force', '-f', '--json', '--quiet', '-q', '--replace-entry'",
		"nushell":    "--replace-entry: string",
	}
	for shell, snippet := range want {
		if !strings.Contains(shells[shell].script, snippet) {
			t.Errorf("%s completion does not offer sync --replace-entry", shell)
		}
	}
}
