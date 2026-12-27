package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceSaveBlockFormatting(t *testing.T) {
	for _, initial := range []string{"# keep\nmode: merge\n", "# keep\nmcp: {servers: {}}\n"} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
			t.Fatal(err)
		}
		source, err := LoadSource(path)
		if err != nil {
			t.Fatal(err)
		}
		source.Servers, source.serversChanged = map[string]Server{"docs": {URL: "https://example.com/mcp"}}, true
		if err := source.save(""); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "mcp:\n  servers:\n    docs:\n") || !strings.Contains(string(data), "# keep") {
			t.Fatalf("unexpected formatting: %s", data)
		}
	}
}

func TestSourceSelection(t *testing.T) {
	for _, tc := range []struct {
		name, config, external string
		wantError              bool
	}{
		{"inline", "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n", "", false},
		{"external", "sources:\n  mcp: ./mcp.yaml\nmcp:\n  targets: [claude]\n", "servers:\n  docs:\n    url: https://example.com/mcp\n", false},
		{"both", "sources:\n  mcp: ./mcp.yaml\nmcp:\n  servers: {}\n", "servers: {}\n", true},
		{"missing", "sources:\n  mcp: ./missing.yaml\n", "", true},
		{"unknown", "mcp:\n  servers:\n    docs:\n      url: https://example.com/mcp\n      oauth: {}\n", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yaml")
			if err := os.WriteFile(path, []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			if tc.external != "" {
				if err := os.WriteFile(filepath.Join(dir, "mcp.yaml"), []byte(tc.external), 0600); err != nil {
					t.Fatal(err)
				}
			}
			source, err := LoadSource(path)
			if (err != nil) != tc.wantError {
				t.Fatalf("LoadSource error = %v", err)
			}
			if !tc.wantError && source.Servers["docs"].URL != "https://example.com/mcp" {
				t.Fatal("missing server")
			}
		})
	}
}

func TestRenderDoesNotResolveSecrets(t *testing.T) {
	t.Setenv("API_TOKEN", "never-write-this")
	server := Server{Command: "tool", Env: map[string]Value{"API_TOKEN": {FromEnv: "API_TOKEN"}}}
	for _, target := range []string{"claude", "codex", "cursor", "vscode"} {
		entry, err := Render(target, server)
		if err != nil {
			t.Fatal(err)
		}
		if entry["command"] != "tool" {
			t.Fatal("missing command")
		}
		if target == "codex" && entry["env"] != nil {
			t.Fatal("Codex must forward variables, not resolve them")
		}
	}
	server.Env = map[string]Value{"API_TOKEN": {FromEnv: "OTHER_TOKEN"}}
	if _, err := Render("codex", server); err == nil {
		t.Fatal("cannot silently rename Codex environment variables")
	}
}

// piExtension and piOptionsPrune were retired in 0.23.0. A config that still has them loads
// with one notice each, and the next save drops them, from a project it did not touch too.
func TestLegacyPiFieldsLoadAndDropOnSave(t *testing.T) {
	s, _ := projectsService(t, `mcp:
  targets: [opencode]
  servers:
    docs:
      command: docs
      piExtension: pi-mcp-adapter
      piOptionsPrune: true
  projects:
    $TMP/p1:
      servers:
        local:
          command: local
          piExtension: pi-mcp-extension
`)
	source, err := LoadSource(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Notices) != 2 || source.Notices[0] != "Pi now uses its built-in MCP; the next sync updates the config: docs, local (p1)" || !strings.Contains(source.Notices[1], "piOptionsPrune") {
		t.Fatalf("notices: %q", source.Notices)
	}
	if _, err := s.Mutate(Mutation{Name: "other", Server: &Server{Command: "other"}}, "", false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(s.ConfigPath)
	if strings.Contains(string(data), "piExtension") || strings.Contains(string(data), "piOptionsPrune") || !strings.Contains(string(data), "command: local") {
		t.Fatalf("saved config: %s", data)
	}
	if source, err = LoadSource(s.ConfigPath); err != nil || len(source.Notices) != 0 {
		t.Fatalf("%v %v", source.Notices, err)
	}
}

// The dashboard sent piExtension and piOptionsPrune before 0.23.0; they are accepted and ignored.
func TestServerJSONIgnoresLegacyPiFields(t *testing.T) {
	var server Server
	if err := json.Unmarshal([]byte(`{"command":"docs","piExtension":"pi-mcp-adapter","piOptionsPrune":true}`), &server); err != nil || server.Command != "docs" {
		t.Fatalf("%+v %v", server, err)
	}
	if err := json.Unmarshal([]byte(`{"command":"docs","unknown":true}`), &server); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestSourceKeepsTheServeSection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("mcp:\n  serve:\n    edit:\n      skills: [pdf]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source, err := LoadSource(path)
	if err != nil {
		t.Fatalf("mcp.serve belongs to mcp serve and must not stop MCP commands: %v", err)
	}
	source.Servers, source.serversChanged = map[string]Server{"docs": {URL: "https://example.com/mcp"}}, true
	if err := source.save(""); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "  serve:\n    edit:\n      skills:\n        - pdf\n") {
		t.Errorf("saving MCP servers dropped mcp.serve:\n%s", data)
	}
}

// Regression for #1842: adding a server re-encoded all of them, which removed
// every comment of the section and sorted it.
func TestSourceSaveKeepsCommentsOfOtherServers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const text = `mcp:
  servers:
    # Staging only, ask before use
    web:
      url: https://example.com/web # read-only key
    tools:
      command: npx
      # args: ["--debug"]
      args:
        - tools
`
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	save := func(edit func(map[string]Server)) string {
		t.Helper()
		source, err := LoadSource(path)
		if err != nil {
			t.Fatal(err)
		}
		edit(source.Servers)
		source.serversChanged = true
		if err := source.save(""); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got, want := save(func(s map[string]Server) { s["docs"] = Server{URL: "https://example.com/docs"} }), text+"    docs:\n      url: https://example.com/docs\n"; got != want {
		t.Errorf("added a server, got:\n%s\nwant:\n%s", got, want)
	}
	if got := save(func(s map[string]Server) { delete(s, "docs") }); got != text {
		t.Errorf("removed it again, got:\n%s\nwant:\n%s", got, text)
	}
}

// Changing or removing the server that holds an anchor left the others with an
// alias to nothing, and the saved file no longer parsed.
func TestSourceSaveKeepsServersThatShareAnAnchor(t *testing.T) {
	const servers = "servers:\n  base: &base\n    command: npx\n    args: [tools]\n  copy: *base\n"
	for name, files := range map[string][2]string{
		"inline":   {"mcp:\n  " + strings.ReplaceAll(strings.TrimSpace(servers), "\n", "\n  ") + "\n", ""},
		"external": {"sources:\n  mcp: ./mcp.yaml\n", servers},
	} {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s remove=%t", name, remove), func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "config.yaml")
				for file, text := range map[string]string{path: files[0], filepath.Join(dir, "mcp.yaml"): files[1]} {
					if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				source, err := LoadSource(path)
				if err != nil {
					t.Fatal(err)
				}
				if remove {
					delete(source.Servers, "base")
				} else {
					source.Servers["base"] = Server{URL: "https://example.com/mcp"}
				}
				source.serversChanged = true
				if err := source.save(""); err != nil {
					t.Fatal(err)
				}
				saved, err := LoadSource(path)
				if err != nil {
					t.Fatalf("the saved file does not load: %v", err)
				}
				if got := saved.Servers["copy"]; got.Command != "npx" || len(got.Args) != 1 {
					t.Errorf("the other server = %+v", got)
				}
			})
		}
	}
}

// A list or mapping on one line is written out in full, and its comment moved to
// the next server. It was lost when that one was removed.
func TestSourceSaveKeepsTheCommentOfAOneLineList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const text = `mcp:
  servers:
    a:
      command: npx
      args: [x, y] # pinned, do not upgrade
    b:
      url: https://example.com/b
      headers: {X-Team: core} # ask before use
    c:
      command: c
`
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []func(map[string]Server){
		func(s map[string]Server) { s["d"] = Server{Command: "d"} },
		func(s map[string]Server) { delete(s, "c") },
		func(s map[string]Server) { delete(s, "d") },
	} {
		source, err := LoadSource(path)
		if err != nil {
			t.Fatal(err)
		}
		edit(source.Servers)
		source.serversChanged = true
		if err := source.save(""); err != nil {
			t.Fatal(err)
		}
	}
	const want = `mcp:
  servers:
    a:
      command: npx
      args:
        # pinned, do not upgrade
        - x
        - y
    b:
      url: https://example.com/b
      headers:
        # ask before use
        X-Team: core
`
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("got (%v):\n%s\nwant:\n%s", err, got, want)
	}
}
