package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var expandedClients = []string{"amp", "claude-desktop", "cline", "copilot", "factory", "gemini", "goose", "junie", "kiro", "lmstudio", "muse", "openclaw", "warp", "windsurf"}

func TestExpandedScopeProtection(t *testing.T) {
	s := testService(t)
	s.Platform = "linux"
	if s.ClientPaths()["claude-desktop"] != "" {
		t.Fatal("unsupported Desktop platform exposed")
	}
	s.Platform = "windows"
	s.ConfigDirs = map[string]string{"appdata": filepath.Join(s.Home, "roaming"), "copilot": filepath.Join(s.Home, "copilot-custom")}
	for target, relative := range map[string]string{"claude-desktop": "roaming/Claude/claude_desktop_config.json", "goose": "roaming/Block/goose/config/config.yaml", "copilot": "copilot-custom/mcp-config.json"} {
		path, err := s.nativePath(target)
		if err != nil || path != filepath.Join(s.Home, relative) {
			t.Fatalf("%s: %s %v", target, path, err)
		}
	}
	s.ProjectRoot = t.TempDir()
	config := "mcp:\n  targets: [claude, copilot]\n  servers:\n    docs:\n      url: https://example.com/mcp\n"
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Preview(); err == nil {
		t.Fatal("overlapping precedence should fail before either client writes")
	}
	if err := os.WriteFile(filepath.Join(s.ProjectRoot, ".mcp.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.nativePath("copilot"); err == nil {
		t.Fatal("shadowed Copilot file accepted")
	}
}

func TestExpandedNativeDialects(t *testing.T) {
	for _, tc := range []struct{ target, key, kind string }{
		{"amp", "url", ""}, {"cline", "url", "streamableHttp"}, {"copilot", "url", "http"},
		{"factory", "url", "http"}, {"gemini", "httpUrl", ""}, {"goose", "uri", "streamable_http"},
		{"junie", "url", ""}, {"kiro", "url", ""}, {"lmstudio", "url", ""}, {"warp", "url", ""}, {"windsurf", "serverUrl", ""},
	} {
		entry, err := Render(tc.target, Server{URL: "https://example.com/mcp"})
		if err != nil || entry[tc.key] != "https://example.com/mcp" {
			t.Fatalf("%s: %v %v", tc.target, entry, err)
		}
		if tc.kind == "" && entry["type"] != nil || tc.kind != "" && entry["type"] != tc.kind {
			t.Errorf("%s type: %v", tc.target, entry)
		}
		if tc.target == "amp" && nativeKey(tc.target) != "amp.mcpServers" {
			t.Fatal("Amp must use a literal dotted key")
		}
	}
	for _, target := range []string{"claude-desktop", "goose", "junie", "lmstudio", "warp"} {
		if _, err := Render(target, Server{Command: "tool", Env: map[string]Value{"KEY": {FromEnv: "KEY"}}}); err == nil {
			t.Errorf("unverified interpolation: %s", target)
		}
	}
	for target, reference := range map[string]string{"amp": "${KEY}", "cline": "${env:KEY}", "copilot": "${KEY}", "factory": "${KEY}", "gemini": "${KEY}", "kiro": "${KEY}", "windsurf": "${env:KEY}"} {
		entry, err := Render(target, Server{URL: "https://example.com/mcp", BearerToken: &Value{FromEnv: "KEY"}})
		if err != nil || entry["headers"].(map[string]string)["Authorization"] != "Bearer "+reference {
			t.Errorf("%s: %v %v", target, entry, err)
		}
	}
	items, err := Import("gemini", []byte(`{"mcpServers":{"sse":{"url":"https://example.com/sse"}}}`), "")
	if err != nil || len(items[0].Problems) == 0 {
		t.Fatal("Gemini SSE imported as HTTP")
	}
	items, err = Import("", []byte(`{"httpUrl":"https://example.com/mcp"}`), "docs")
	if err != nil || len(items[0].Problems) != 0 || items[0].Server.URL == "" {
		t.Fatalf("Gemini paste: %+v %v", items, err)
	}
}

func TestGeminiImportHTTP(t *testing.T) {
	items, err := Import("gemini", []byte(`{"mcpServers":{"docs":{"url":"https://docs.example.com/mcp","type":"http","timeout":60}}}`), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Problems) != 0 {
		t.Fatalf("Gemini type=http rejected: %+v", items)
	}
	if items[0].Server.URL != "https://docs.example.com/mcp" || items[0].Server.Transport != "streamable-http" {
		t.Fatalf("unexpected server: %+v", items[0].Server)
	}
	if items[0].Server.Options["gemini"]["timeout"] != float64(60) {
		t.Fatalf("gemini option not preserved: %+v", items[0].Server.Options)
	}

	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"sse explicit", `{"mcpServers":{"sse":{"url":"https://example.com/sse","type":"sse"}}}`, "Gemini url uses SSE"},
		{"sse implicit", `{"mcpServers":{"sse":{"url":"https://example.com/sse"}}}`, "Gemini url uses SSE"},
		{"both url and httpUrl", `{"mcpServers":{"both":{"url":"https://a.example/mcp","httpUrl":"https://b.example/mcp","type":"http"}}}`, "Multiple native URL fields are not supported"},
		{"non-gemini http type", `{"mcpServers":{"bad":{"url":"https://docs.example.com/mcp","type":"streamable-http"}}}`, "Gemini url uses SSE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Import("gemini", []byte(tc.input), "")
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || len(got[0].Problems) != 1 || !strings.Contains(got[0].Problems[0], tc.want) {
				t.Fatalf("expected single problem containing %q, got %+v", tc.want, got)
			}
		})
	}

	s := testService(t)
	geminiPath := filepath.Join(s.Home, ".gemini", "settings.json")
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(geminiPath, []byte(`{"mcpServers":{"gemini-docs":{"url":"https://docs.example.com/mcp","type":"http"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	candidates, err := s.ImportClient("gemini")
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || len(candidates[0].Problems) != 0 || candidates[0].Server.URL != "https://docs.example.com/mcp" || candidates[0].Server.Transport != "streamable-http" {
		t.Fatalf("ImportClient gemini type=http: %+v", candidates)
	}
	c := candidates[0]
	c.Server.Targets = []string{"gemini"}
	m := Mutation{Name: c.Name, Server: &c.Server, Resolutions: []Resolution{{Target: "gemini", Name: c.Name, Action: "adopt"}}}
	if _, err := s.Mutate(m, "", false); err != nil {
		t.Fatal(err)
	}
	if plan, err := s.Preview(); err != nil || plan.Blocked {
		t.Fatalf("sync blocked after adoption: %+v, %v", plan, err)
	}
	if _, err := s.Apply(""); err != nil {
		t.Fatal(err)
	}
}

func TestGeminiOwnershipRequiresExplicitHTTP(t *testing.T) {
	url := "https://example.org/mcp"
	want := entryHash(managedEntry("gemini", map[string]any{"httpUrl": url}))
	for _, entry := range []map[string]any{
		{"url": url},
		{"url": url, "type": "sse"},
		{"url": url, "type": "http", "httpUrl": url},
		{"url": url, "type": "http", "command": "other"},
	} {
		if entryHash(managedEntry("gemini", entry)) == want {
			t.Fatalf("ambiguous or SSE entry matches HTTP: %v", entry)
		}
	}
}

func TestExpandedClientRoundTrip(t *testing.T) {
	for _, target := range expandedClients {
		t.Run(target, func(t *testing.T) {
			for _, server := range []Server{{Command: "npx", Args: []string{"-y", "@playwright/mcp@latest"}}, {URL: "https://example.com/mcp"}} {
				entry, err := Render(target, server)
				if target == "claude-desktop" && server.URL != "" {
					if err == nil {
						t.Fatal("Desktop remote file config accepted")
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				n, err := ParseNative(target, nil)
				if err != nil {
					t.Fatal(err)
				}
				data, err := n.Edit(map[string]map[string]any{"browser": entry})
				if err != nil {
					t.Fatal(err)
				}
				items, err := Import(target, data, "")
				if err != nil || len(items) != 1 || len(items[0].Problems) != 0 || items[0].Server.Command != server.Command || items[0].Server.URL != server.URL {
					t.Fatalf("roundtrip %s: %+v %v", data, items, err)
				}
				if len(managedEntry(target, entry)) == 0 {
					t.Fatal("missing ownership fields")
				}
			}
		})
	}
}

func TestExpandedClientLifecycle(t *testing.T) {
	for _, target := range expandedClients {
		t.Run(target, func(t *testing.T) {
			s := testService(t)
			s.Platform = "darwin"
			config := "mcp:\n  targets: [" + target + "]\n  servers:\n    browser:\n      command: npx\n      args: [-y, '@playwright/mcp@latest']\n"
			if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			p, err := s.Preview()
			if err != nil || p.Blocked {
				t.Fatalf("preview %+v %v", p, err)
			}
			r, err := s.Apply(p.Revision)
			if err != nil {
				t.Fatal(err)
			}
			p, err = s.Preview()
			if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "unchanged" {
				t.Fatalf("idempotence %+v %v", p, err)
			}
			path, err := s.nativePath(target)
			if err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if target == "goose" && !strings.Contains(string(before), "name: browser") {
				t.Fatalf("Goose name: %s", before)
			}
			if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(before), "npx", "changed")), 0600); err != nil {
				t.Fatal(err)
			}
			p, err = s.Preview()
			if err != nil || !p.Blocked {
				t.Fatalf("drift %+v %v", p, err)
			}
			if err := os.WriteFile(path, before, 0600); err != nil {
				t.Fatal(err)
			}
			p, err = s.PreviewRestore(r.BackupIDs[0])
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.Restore(r.BackupIDs[0], p.Revision); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			n, err := ParseNative(target, data)
			if err != nil || len(n.Entries) != 0 {
				t.Fatalf("restore %+v %v", n, err)
			}
		})
	}
}

func TestExpandedClientPaths(t *testing.T) {
	s := testService(t)
	s.Platform = "darwin"
	want := map[string]string{
		"amp": ".config/amp/settings.json", "claude-desktop": "Library/Application Support/Claude/claude_desktop_config.json",
		"cline":   ".cline/data/settings/cline_mcp_settings.json",
		"copilot": ".copilot/mcp-config.json", "factory": ".factory/mcp.json", "gemini": ".gemini/settings.json",
		"goose": ".config/goose/config.yaml", "junie": ".junie/mcp/mcp.json", "kiro": ".kiro/settings/mcp.json",
		"lmstudio": ".lmstudio/mcp.json", "muse": ".config/muse/settings.json", "warp": ".warp/.mcp.json", "windsurf": ".codeium/windsurf/mcp_config.json",
	}
	for target, relative := range want {
		path, err := s.nativePath(target)
		if err != nil || path != filepath.Join(s.Home, relative) {
			t.Errorf("%s: %s %v", target, path, err)
		}
	}
	s.ProjectRoot = t.TempDir()
	for _, target := range []string{"claude-desktop", "cline", "goose", "lmstudio", "muse", "windsurf"} {
		if _, err := s.nativePath(target); err == nil {
			t.Errorf("unsupported project path: %s", target)
		}
		if s.ClientPaths()[target] != "" {
			t.Errorf("unavailable client shown: %s", target)
		}
	}
	for target, relative := range map[string]string{"amp": ".amp/settings.json", "copilot": ".github/mcp.json", "factory": ".factory/mcp.json", "gemini": ".gemini/settings.json", "junie": ".junie/mcp/mcp.json", "kiro": ".kiro/settings/mcp.json", "warp": ".warp/.mcp.json"} {
		path, err := s.nativePath(target)
		if err != nil || path != filepath.Join(s.ProjectRoot, relative) {
			t.Errorf("project %s: %s %v", target, path, err)
		}
	}
}

func TestGoosePreservesUnrelatedYAML(t *testing.T) {
	data := []byte("# user settings\nGOOSE_MODEL: test\nextensions:\n  developer:\n    type: builtin\n    name: developer\n    enabled: true\n")
	n, err := ParseNative("goose", data)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := Render("goose", Server{Command: "npx"})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := n.Edit(map[string]map[string]any{"browser": entry})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "# user settings") || !strings.Contains(string(updated), "GOOSE_MODEL: test") {
		t.Fatalf("lost user config: %s", updated)
	}
	n, err = ParseNative("goose", updated)
	if err != nil || n.Entries["developer"]["type"] != "builtin" {
		t.Fatalf("lost builtin: %s %v", updated, err)
	}
	for _, bad := range []string{"extensions: {}\nextensions: {}", "extensions: {}\n---\nother: true", "extensions: []"} {
		if _, err := ParseNative("goose", []byte(bad)); err == nil {
			t.Errorf("invalid YAML accepted: %s", bad)
		}
	}
}

// Cline's IDE extension, CLI and SDK share ~/.cline/data/settings. The extension migrates
// its old VS Code storage there once and never reads it again, so the old file is only
// right for an install that has not migrated yet.
func TestClinePath(t *testing.T) {
	s := testService(t)
	s.Platform = "darwin"
	shared := filepath.Join(s.Home, ".cline", "data", "settings", "cline_mcp_settings.json")
	legacy := filepath.Join(s.Home, "Library", "Application Support", "Code", "User", "globalStorage", "saoudrizwan.claude-dev", "settings", "cline_mcp_settings.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.nativePath("cline"); err != nil || got != legacy {
		t.Fatalf("not migrated yet %q: %v", got, err)
	}
	if err := os.MkdirAll(filepath.Join(s.Home, ".cline", "data"), 0700); err != nil {
		t.Fatal(err)
	}
	if got, err := s.nativePath("cline"); err != nil || got != shared {
		t.Fatalf("migrated %q: %v", got, err)
	}
	// A slash-form path has no volume, so it is not absolute on Windows.
	abs := func(p string) string { return filepath.VolumeName(os.TempDir()) + filepath.FromSlash(p) }
	for dirs, want := range map[*map[string]string]string{
		{"cline": "/c"}:                                      "/c/data/settings/cline_mcp_settings.json",
		{"cline": "/c", "cline-data": "/d"}:                  "/d/settings/cline_mcp_settings.json",
		{"cline-data": "/d", "cline-mcp": "/x/servers.json"}: "/x/servers.json",
	} {
		s.ConfigDirs = map[string]string{}
		for k, v := range *dirs {
			s.ConfigDirs[k] = abs(v)
		}
		if got, err := s.nativePath("cline"); err != nil || got != abs(want) {
			t.Fatalf("override %v: %q %v", *dirs, got, err)
		}
	}
}

// Muse's canonical entries name the transport in "type", and Muse fails every command on a
// settings file without schema_version, which also holds its other settings.
func TestMuseSettings(t *testing.T) {
	entry, err := Render("muse", Server{URL: "https://example.com/mcp"})
	if err != nil || entry["type"] != "streamable-http" || entry["transport"] != nil {
		t.Fatalf("remote: %v %v", entry, err)
	}
	n, err := ParseNative("muse", nil)
	if err != nil {
		t.Fatal(err)
	}
	created, err := n.Edit(map[string]map[string]any{"docs": entry})
	if err != nil || !strings.HasPrefix(string(created), "{\n  \"schema_version\": 1,\n  \"mcpServers\": {\n    \"docs\": {\n") {
		t.Fatalf("new file: %s %v", created, err)
	}
	n, err = ParseNative("muse", []byte(`{"schema_version": 1, "telemetry": {"enabled": false}}`))
	if err != nil {
		t.Fatal(err)
	}
	local, _ := Render("muse", Server{Command: "tool"})
	updated, err := n.Edit(map[string]map[string]any{"tool": local})
	if err != nil || strings.Count(string(updated), "schema_version") != 1 || !strings.Contains(string(updated), `"telemetry"`) || !strings.Contains(string(updated), `"type": "stdio"`) {
		t.Fatalf("existing file: %s %v", updated, err)
	}
	n, err = ParseNative("muse", []byte(`{"telemetry": {"enabled": false}}`))
	if err != nil {
		t.Fatal(err)
	}
	if repaired, err := n.Edit(map[string]map[string]any{"tool": local}); err != nil || !strings.Contains(string(repaired), `"schema_version":1`) {
		t.Fatalf("file without schema_version: %s %v", repaired, err)
	}
	items, err := Import("", updated, "")
	if err != nil || len(items) != 1 || len(items[0].Problems) != 0 || items[0].Server.Command != "tool" {
		t.Fatalf("pasted settings: %+v %v", items, err)
	}
}

// Muse expands ${NAME} only in a stdio server's env; a header would carry the text ${NAME}.
func TestMuseReferencesOnlyInEnv(t *testing.T) {
	if entry, err := Render("muse", Server{Command: "tool", Env: map[string]Value{"TOKEN": {FromEnv: "KEY"}}}); err != nil || entry["env"].(map[string]string)["TOKEN"] != "${KEY}" {
		t.Fatalf("env: %v %v", entry, err)
	}
	for _, server := range []Server{
		{URL: "https://example.com/mcp", BearerToken: &Value{FromEnv: "KEY"}},
		{URL: "https://example.com/mcp", Headers: map[string]Value{"X-Key": {FromEnv: "KEY"}}},
	} {
		if _, err := Render("muse", server); err == nil {
			t.Errorf("%+v: rendered a reference Muse sends as text", server)
		}
	}
}

// Muse's settings.json has schema_version; its manual shows mcp_servers without it, and entries
// there name their transport.
func TestMuseDetectsPastedJSON(t *testing.T) {
	for paste, want := range map[string]string{
		`{"mcp_servers": {"my-tools": {"transport": "stdio", "command": "my-mcp-server", "args": []}}}`: "muse",
		`{"schema_version": 1, "mcpServers": {"tools": {"type": "stdio", "command": "tool"}}}`:          "muse",
		`{"transport": "streamable_http", "url": "https://example.com/mcp"}`:                            "muse",
		`{"transport": "stdio", "command": "tool", "mode": "optional"}`:                                 "muse",
		`{"transport": "stdio", "command": "tool"}`:                                                     "pi",
	} {
		if got := detectJSONFormat([]byte(paste)); got != want {
			t.Errorf("%s: %s, want %s", paste, got, want)
		}
	}
}

// An absolute GOOSE_PATH_ROOT moves Goose's config.yaml to <root>/config on every platform;
// Goose ignores a relative one.
func TestGoosePathRoot(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOOSE_PATH_ROOT", root)
	s := testService(t)
	s.ConfigDirs = ConfigDirsFromEnv()
	s.ConfigDirs["xdg"], s.ConfigDirs["appdata"] = filepath.Join(s.Home, "xdg"), filepath.Join(s.Home, "roaming")
	for _, platform := range []string{"linux", "windows"} {
		s.Platform = platform
		if path, err := s.nativePath("goose"); err != nil || path != filepath.Join(root, "config", "config.yaml") {
			t.Errorf("%s: %s %v", platform, path, err)
		}
	}
	t.Setenv("GOOSE_PATH_ROOT", "relative")
	t.Setenv("XDG_CONFIG_HOME", "")
	s.ConfigDirs = ConfigDirsFromEnv()
	s.Platform = "linux"
	if path, err := s.nativePath("goose"); err != nil || path != filepath.Join(s.Home, ".config", "goose", "config.yaml") {
		t.Errorf("relative: %s %v", path, err)
	}
}
