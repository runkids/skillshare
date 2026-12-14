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
		{`{"version":2}`, http.StatusBadRequest, "unsupported"},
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
