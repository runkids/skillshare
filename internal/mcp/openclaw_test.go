package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// OpenClaw keeps servers under mcp.servers, one level deeper than other Agents.
func TestOpenClawNestedSection(t *testing.T) {
	entry := map[string]any{"command": "docs-mcp", "args": []any{"--stdio"}}
	for _, tc := range []struct{ name, file, want string }{
		{"empty file", "", "{\n  \"mcp\": {\n    \"servers\": {\n      \"docs\": {\n        \"args\": [\n          \"--stdio\"\n        ],\n        \"command\": \"docs-mcp\"\n      }\n    }\n  }\n}\n"},
		{"no mcp section", "{\n  // personal\n  \"gateway\": {\"port\": 18789}\n}\n", ""},
		{"mcp without servers", "{\n  \"mcp\": {\"sessionIdleTtlMs\": 600000}\n}\n", ""},
		{"unmanaged server", "{\n  \"mcp\": {\n    // kept\n    \"servers\": {\n      \"mine\": {\"url\": \"https://example.com/mcp\"}\n    }\n  }\n}\n", ""},
	} {
		n, err := ParseNative("openclaw", []byte(tc.file))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		data, err := n.Edit(map[string]map[string]any{"docs": entry})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if tc.want != "" && string(data) != tc.want {
			t.Fatalf("%s: laid out as\n%s", tc.name, data)
		}
		for _, kept := range []string{"// personal", `"port": 18789`, `"sessionIdleTtlMs": 600000`, "// kept", `"mine": {"url": "https://example.com/mcp"}`} {
			if strings.Contains(tc.file, kept) && !strings.Contains(string(data), kept) {
				t.Fatalf("%s: lost %s:\n%s", tc.name, kept, data)
			}
		}
		again, err := ParseNative("openclaw", data)
		if err != nil || again.Entries["docs"]["command"] != "docs-mcp" {
			t.Fatalf("%s: reread %v, %v", tc.name, again, err)
		}
		if strings.Contains(tc.file, "mine") && again.Entries["mine"] == nil {
			t.Fatalf("%s: unmanaged server lost", tc.name)
		}
		removed, err := again.Edit(map[string]map[string]any{"docs": nil})
		if err != nil || strings.Contains(string(removed), "docs-mcp") {
			t.Fatalf("%s: remove %s, %v", tc.name, removed, err)
		}
	}
	for _, data := range []string{`{"mcp": []}`, `{"mcp": {"servers": []}}`, `{"mcp": {"servers": {"docs": "tool"}}}`} {
		if _, err := ParseNative("openclaw", []byte(data)); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
}

// OpenCode keeps servers directly under mcp; OpenClaw nests them under mcp.servers.
func TestOpenClawDetectedApartFromOpenCode(t *testing.T) {
	for data, want := range map[string]string{
		`{"mcp": {"servers": {"docs": {"command": "tool"}}}}`:                      "openclaw",
		`{"mcp": {"docs": {"type": "local", "command": ["tool"]}}}`:                "opencode",
		`{"mcp": {"servers": {"type": "remote", "url": "https://example.com/m"}}}`: "opencode",
		`{"mcp": {"servers": {"docs": {"type": "local", "command": ["tool"]}}}}`:   "opencode",
	} {
		if got := DetectImportFormat([]byte(data)); got != want {
			t.Fatalf("%s: detected %s, want %s", data, got, want)
		}
	}
}

func TestOpenClawRender(t *testing.T) {
	for _, tc := range []struct {
		server Server
		want   string
	}{
		{Server{Command: "npx", Args: []string{"-y", "docs-mcp"}, Env: map[string]Value{"API_KEY": {FromEnv: "DOCS_KEY"}}},
			`{"args":["-y","docs-mcp"],"command":"npx","env":{"API_KEY":"${DOCS_KEY}"}}`},
		// Without transport, OpenClaw connects to a url with SSE.
		{Server{URL: "https://example.com/mcp", BearerToken: &Value{FromEnv: "API_TOKEN"}},
			`{"headers":{"Authorization":"Bearer ${API_TOKEN}"},"transport":"streamable-http","url":"https://example.com/mcp"}`},
		{Server{URL: "https://example.com/mcp", Tools: ToolPolicy{Allow: []string{"read_*", "search"}, Deny: []string{"read_secret"}}},
			`{"toolFilter":{"exclude":["read_secret"],"include":["read_*","search"]},"transport":"streamable-http","url":"https://example.com/mcp"}`},
		{Server{URL: "https://example.com/mcp", Tools: ToolPolicy{Allow: []string{"*"}, Deny: []string{"delete_*"}}, Options: map[string]map[string]any{"openclaw": {"requestTimeoutMs": 120000}}},
			`{"requestTimeoutMs":120000,"toolFilter":{"exclude":["delete_*"]},"transport":"streamable-http","url":"https://example.com/mcp"}`},
	} {
		entry, err := Render("openclaw", tc.server)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(mustJSON(t, entry)); got != tc.want {
			t.Fatalf("rendered %s, want %s", got, tc.want)
		}
		if gaps := toolPolicyGaps("openclaw", tc.server.Tools); gaps != nil {
			t.Fatalf("OpenClaw holds the whole tool policy, reported gaps %v", gaps)
		}
	}
	// OpenClaw substitutes only upper-case names; a lower-case one would reach the server as text.
	if _, err := Render("openclaw", Server{Command: "tool", Env: map[string]Value{"KEY": {FromEnv: "docs_key"}}}); err == nil {
		t.Fatal("lower-case environment reference accepted")
	}
	for _, key := range []string{"timeout", "workingDirectory", "disabled", "toolFilter", "transport"} {
		s := Server{URL: "https://example.com/mcp", Options: map[string]map[string]any{"openclaw": {key: 1}}}
		if _, err := Render("openclaw", s); err == nil && s.Validate("docs") == nil {
			t.Fatalf("options.openclaw.%s accepted; OpenClaw refuses it or Skillshare writes it", key)
		}
	}
}

func TestOpenClawImport(t *testing.T) {
	data := []byte(`{
  "gateway": {"port": 18789},
  "mcp": {"servers": {
    "local": {"command": "npx", "args": ["-y", "docs-mcp"], "env": {"API_KEY": "${DOCS_KEY}"}, "cwd": "/srv/docs"},
    "remote": {"url": "https://example.com/mcp", "transport": "streamable-http", "headers": {"Authorization": "Bearer ${API_TOKEN}"},
      "toolFilter": {"include": ["read_*"], "exclude": ["read_secret"]}, "auth": "oauth", "oauth": {"scope": "read"}, "requestTimeoutMs": 120000}
  }}
}`)
	if DetectImportFormat(data) != "openclaw" {
		t.Fatal("OpenClaw config not detected")
	}
	items, err := Import("openclaw", data, "")
	if err != nil || len(items) != 2 {
		t.Fatalf("import: %+v, %v", items, err)
	}
	for _, c := range items {
		if len(c.Problems) != 0 {
			t.Fatalf("%s: %v", c.Name, c.Problems)
		}
		entry, err := Render("openclaw", c.Server)
		if err != nil {
			t.Fatal(err)
		}
		n, _ := ParseNative("openclaw", data)
		if want := n.Entries[c.Name]; string(mustJSON(t, entry)) != string(mustJSON(t, want)) {
			t.Fatalf("%s round trip:\n%s\n%s", c.Name, mustJSON(t, entry), mustJSON(t, want))
		}
	}
	for _, tc := range []struct {
		entry string
		bad   bool
	}{
		{`"command": "tool", "transport": "stdio"`, false},
		{`"url": "https://example.com/mcp"`, true}, // SSE, which Skillshare does not write
		{`"url": "https://example.com/sse", "transport": "sse"`, true},
		{`"url": "https://example.com/mcp", "transport": "streamable-http", "enabled": false`, true},
		{`"url": "https://example.com/mcp", "transport": "streamable-http", "toolFilter": {"include": ["a?"]}`, true},
	} {
		items, err := Import("openclaw", []byte(`{"mcp": {"servers": {"docs": {`+tc.entry+`}}}}`), "")
		if err != nil || len(items) != 1 || (len(items[0].Problems) > 0) != tc.bad {
			t.Fatalf("%s: %+v, %v", tc.entry, items, err)
		}
	}
}

// OpenClaw's own writes refuse a split file, and Skillshare would edit the wrong one.
func TestOpenClawRefusesInclude(t *testing.T) {
	for _, data := range []string{
		`{"$include": "./base.json5"}`,
		`{"mcp": {"$include": "./mcp.json5"}}`,
		`{"mcp": {"servers": {"$include": "./servers.json5"}}}`,
	} {
		if _, err := ParseNative("openclaw", []byte(data)); err == nil || !strings.Contains(err.Error(), "$include") {
			t.Fatalf("%s: %v", data, err)
		}
	}
}

func TestOpenClawPaths(t *testing.T) {
	s := testService(t)
	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{nil, filepath.Join(s.Home, ".openclaw", "openclaw.json")},
		{map[string]string{"OPENCLAW_HOME": filepath.Join(s.Home, "oc")}, filepath.Join(s.Home, "oc", ".openclaw", "openclaw.json")},
		{map[string]string{"OPENCLAW_PROFILE": "work"}, filepath.Join(s.Home, ".openclaw-work", "openclaw.json")},
		{map[string]string{"OPENCLAW_PROFILE": "default"}, filepath.Join(s.Home, ".openclaw", "openclaw.json")},
		{map[string]string{"OPENCLAW_PROFILE": "work", "OPENCLAW_STATE_DIR": filepath.Join(s.Home, "state")}, filepath.Join(s.Home, "state", "openclaw.json")},
		{map[string]string{"OPENCLAW_STATE_DIR": filepath.Join(s.Home, "state"), "OPENCLAW_CONFIG_PATH": filepath.Join(s.Home, "alt.json5")}, filepath.Join(s.Home, "alt.json5")},
	} {
		for _, key := range []string{"OPENCLAW_HOME", "OPENCLAW_PROFILE", "OPENCLAW_STATE_DIR", "OPENCLAW_CONFIG_PATH"} {
			t.Setenv(key, tc.env[key])
		}
		s.ConfigDirs = ConfigDirsFromEnv()
		if path, err := s.nativePath("openclaw"); err != nil || path != tc.want {
			t.Fatalf("%v: %s, %v", tc.env, path, err)
		}
	}
	for _, key := range []string{"OPENCLAW_CONFIG_PATH", "OPENCLAW_STATE_DIR", "OPENCLAW_HOME"} {
		t.Setenv(key, "relative")
		s.ConfigDirs = ConfigDirsFromEnv()
		if _, err := s.nativePath("openclaw"); err == nil || !strings.Contains(err.Error(), key) {
			t.Fatalf("relative %s: %v", key, err)
		}
		t.Setenv(key, "")
	}
	s.ConfigDirs = nil
	s.ProjectRoot = t.TempDir()
	if _, err := s.nativePath("openclaw"); err == nil {
		t.Fatal("project scope accepted")
	}
}

func TestOpenClawSyncKeepsItsSettings(t *testing.T) {
	s := testService(t)
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [openclaw]\n  servers:\n    docs:\n      url: https://example.com/mcp\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Home, ".openclaw", "openclaw.json")
	os.MkdirAll(filepath.Dir(path), 0755)
	before := "{\n  // keep me\n  \"gateway\": {\"port\": 18789},\n  \"mcp\": {\n    \"servers\": {\n      \"mine\": {\"command\": \"mine\"}\n    }\n  }\n}\n"
	if err := os.WriteFile(path, []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if err != nil || plan.Blocked {
		t.Fatalf("preview: %+v, %v", plan, err)
	}
	if _, err := s.Apply(plan.Revision); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	for _, kept := range []string{"// keep me", `"port": 18789`, `"mine": {"command": "mine"}`, `"transport": "streamable-http"`} {
		if !strings.Contains(string(data), kept) {
			t.Fatalf("missing %s:\n%s", kept, data)
		}
	}
	plan, err = s.Preview()
	if err != nil || len(plan.Changes) != 1 || plan.Changes[0].Action != "unchanged" {
		t.Fatalf("idempotence: %+v, %v", plan, err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
