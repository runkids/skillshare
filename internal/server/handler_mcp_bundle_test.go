package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unpackBundleWithMCP unpacks makeBundlePlugin with one portable MCP server into
// the server's scope and returns the repo, with probe-mcp owned by bundle probe.
func unpackBundleWithMCP(t *testing.T, s *Server) string {
	t.Helper()
	repo := makeBundlePlugin(t)
	if err := os.WriteFile(filepath.Join(repo, "mcp.json"), []byte(`{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{"probe-mcp":{"type":"stdio","command":"uvx","args":["probe-mcp==1.0.0"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "-c", "user.email=e@e", "-c", "user.name=e", "commit", "-qm", "mcp")
	raw, err := json.Marshal(map[string]any{
		"source": repo,
		"skills": map[string]any{"include": []string{}},
		"mcp":    map[string]any{"include": []string{"probe-mcp"}, "targets": []string{"claude"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := postBundle(t, s.handleBundleApply, "/api/bundles/apply", string(raw)); failure != "" {
		t.Fatalf("apply failed: %s", failure)
	}
	return repo
}

// The dashboard cannot remove an MCP server an unpacked plugin bundle owns: the
// preview and the save both refuse and name the bundle, and the config keeps the
// server. A server no bundle owns still removes through the same endpoints.
func TestMCPAPI_RefusesRemovingAServerAnUnpackedBundleOwns(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	unpackBundleWithMCP(t, s)
	before, err := os.ReadFile(s.configPath())
	if err != nil {
		t.Fatal(err)
	}

	body := `{"mutation":{"name":"probe-mcp","remove":true},"sync":true}`
	preview := httptest.NewRecorder()
	s.handleMCPPreview(preview, httptest.NewRequest(http.MethodPost, "/api/mcp/preview", strings.NewReader(body)))
	if preview.Code != http.StatusBadRequest || !strings.Contains(preview.Body.String(), `MCP server \"probe-mcp\" comes from unpacked plugin bundle \"probe\"`) {
		t.Fatalf("preview = %d %s, want 400 naming the bundle", preview.Code, preview.Body.String())
	}

	apply := httptest.NewRecorder()
	s.handleMCPConfigure(apply, httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(`{"mutation":{"name":"probe-mcp","remove":true},"sync":true,"revision":"x"}`)))
	if apply.Code == http.StatusOK || !strings.Contains(apply.Body.String(), "unpacked plugin bundle") {
		t.Fatalf("configure = %d %s, want a refusal naming the bundle", apply.Code, apply.Body.String())
	}
	after, _ := os.ReadFile(s.configPath())
	if string(after) != string(before) {
		t.Fatalf("a refused removal changed the config:\n%s", after)
	}

	// An ordinary server of the same scope is still removed through the API.
	applyOK := func(t *testing.T, mutation string) {
		t.Helper()
		preview := httptest.NewRecorder()
		s.handleMCPPreview(preview, httptest.NewRequest(http.MethodPost, "/api/mcp/preview", strings.NewReader(`{"mutation":`+mutation+`}`)))
		if preview.Code != http.StatusOK {
			t.Fatalf("preview %s: %d %s", mutation, preview.Code, preview.Body.String())
		}
		var p struct {
			Revision string `json:"revision"`
		}
		if err := json.Unmarshal(preview.Body.Bytes(), &p); err != nil || p.Revision == "" {
			t.Fatalf("preview revision: %v %s", err, preview.Body.String())
		}
		w := httptest.NewRecorder()
		s.handleMCPConfigure(w, httptest.NewRequest(http.MethodPost, "/api/mcp", strings.NewReader(`{"mutation":`+mutation+`,"revision":"`+p.Revision+`"}`)))
		if w.Code != http.StatusOK {
			t.Fatalf("apply %s: %d %s", mutation, w.Code, w.Body.String())
		}
	}
	applyOK(t, `{"name":"extra","server":{"command":"uvx","args":["extra"],"targets":["claude"]}}`)
	applyOK(t, `{"name":"extra","remove":true}`)
	cfg, _ := os.ReadFile(s.configPath())
	if strings.Contains(string(cfg), "extra") {
		t.Fatalf("the unowned server was not removed:\n%s", cfg)
	}
}
