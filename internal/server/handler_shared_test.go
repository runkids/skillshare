package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestHandleSync_SharedManifest(t *testing.T) {
	s, src := newTestServerWithTargets(t, map[string]string{"claude": t.TempDir()})
	addSkill(t, src, "fixture")
	path := filepath.Join(src, ".skillshare.json")
	for _, tc := range []struct {
		body string
		code int
		want string
	}{
		{`{"version":2}`, http.StatusOK, "unsupported"},
		{`{"version":1,"mcp":{"demo":{"command":"fixture-command","targets":[]}}}`, http.StatusOK, "pending review"},
	} {
		if err := os.WriteFile(path, []byte(tc.body), 0644); err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/sync", strings.NewReader(`{"force":true}`)))
		if rr.Code != tc.code || !strings.Contains(rr.Body.String(), tc.want) {
			t.Fatalf("%d %s", rr.Code, rr.Body.String())
		}
		cfg, err := config.LoadReadOnly()
		if err != nil || cfg.MCP != nil || s.cfg.MCP != nil {
			t.Fatal("dashboard applied an unreviewed server")
		}
	}
}

func TestHandleSync_SharedExtrasSelection(t *testing.T) {
	s, home, call := extrasManifestServer(t)
	root := s.cfg.EffectiveGitRoot()
	for _, name := range []string{"first", "second"} {
		call("POST", "/api/extras", `{"name":"`+name+`","targets":[{"path":"~/`+name+`","mode":"copy"}]}`)
		if err := os.WriteFile(filepath.Join(root, name, "file"), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	call("POST", "/api/extras/sync", `{}`)
	if err := os.WriteFile(filepath.Join(root, ".skillshare.json"), []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	check := func(name string, exists bool) {
		t.Helper()
		_, err := os.Stat(filepath.Join(home, name, "file"))
		if (exists && err != nil) || (!exists && !os.IsNotExist(err)) {
			t.Fatalf("%s: want exists=%t, got %v", name, exists, err)
		}
	}
	call("POST", "/api/sync", `{}`)
	check("first", true)
	check("second", true)
	call("POST", "/api/extras/sync", `{"name":"first"}`)
	check("first", false)
	check("second", true)
	if rr := serveExtras(s, "POST", "/api/extras/sync", `{"name":"unknown"}`); rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for an unknown name, got %d", rr.Code)
	}
}
