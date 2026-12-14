package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtrasManifestDashboard(t *testing.T) {
	s, source := newTestServerWithExtras(t, nil, "")
	home := filepath.Dir(source)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s.cfg.GitRoot = "extras"
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.cfg.EffectiveGitRoot(), ".skillshare.json")
	call := func(method, route, body string) string {
		t.Helper()
		rr := serveExtras(s, method, route, body)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s %s: %s", method, route, rr.Body.String())
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	raw := call("POST", "/api/extras", `{"name":"docs","targets":[{"path":"~/docs","mode":"copy"}]}`)
	if !strings.Contains(raw, `"source": "docs"`) || strings.Contains(raw, home) {
		t.Fatal(raw)
	}
	if got := call("POST", "/api/extras", `{"name":"private","machine_local":true,"targets":[{"path":"~/own"}]}`); got != raw {
		t.Fatal("published local edit")
	}
	if got := call("PATCH", "/api/extras/docs", `{"name":"guides"}`); !strings.Contains(got, `"guides": {`) || strings.Contains(got, `"docs": {`) {
		t.Fatal(got)
	}
	if got := call("DELETE", "/api/extras/guides", ""); strings.Contains(got, "guides") {
		t.Fatal(got)
	}
	if got := call("POST", "/api/instructions", `{"name":"guide","content":"sample"}`); !strings.Contains(got, `"file": "AGENTS.md"`) {
		t.Fatal(got)
	}
}
