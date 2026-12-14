package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtrasManifestDashboard(t *testing.T) {
	s, home, request := extrasManifestServer(t)
	path := filepath.Join(s.cfg.EffectiveGitRoot(), ".skillshare.json")
	call := func(method, route, body string) string {
		t.Helper()
		request(method, route, body)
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

func extrasManifestServer(t *testing.T) (*Server, string, func(string, string, string)) {
	t.Helper()
	s, source := newTestServerWithExtras(t, nil, "")
	home := filepath.Dir(source)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s.cfg.GitRoot = "extras"
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	return s, home, func(method, path, body string) {
		t.Helper()
		rr := serveExtras(s, method, path, body)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s %s: %s", method, path, rr.Body.String())
		}
	}
}

func TestExtrasManifestRepointOwnedLinks(t *testing.T) {
	s, home, call := extrasManifestServer(t)
	for _, name := range []string{"old", "new"} {
		src := filepath.Join(s.cfg.EffectiveGitRoot(), name)
		if err := os.MkdirAll(src, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "item"), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	call("POST", "/api/extras", `{"name":"single","file":"item","source":"~/extras/old","targets":[{"path":"~/single"}]}`)
	call("POST", "/api/extras", `{"name":"whole","source":"~/extras/old","targets":[{"path":"~/whole","mode":"symlink"}]}`)
	call("POST", "/api/extras/sync", `{}`)
	for _, name := range []string{"single", "whole"} {
		target := filepath.Join(home, name, "item")
		if b, err := os.ReadFile(target); err != nil || string(b) != "old" {
			t.Fatalf("before %s: %s %v", target, b, err)
		}
		call("PATCH", "/api/extras/"+name, `{"source":"~/extras/new"}`)
		if b, err := os.ReadFile(target); err != nil || string(b) != "new" {
			t.Fatalf("after %s: %s %v", target, b, err)
		}
	}
}

func TestExtrasManifestInstructionCopies(t *testing.T) {
	s, home, call := extrasManifestServer(t)
	call("POST", "/api/instructions", `{"name":"guide","content":"first"}`)
	call("POST", "/api/instructions/guide/locations", `{"path":"~/docs","mode":"copy"}`)
	call("POST", "/api/instructions/guide/locations", `{"path":"~/other","mode":"symlink"}`)
	call("POST", "/api/extras/sync", `{}`)
	call("PUT", "/api/instructions/guide/locations/mode", `{"path":"~/other","mode":"copy"}`)
	call("PUT", "/api/instructions/guide/content", `{"content":"second"}`)
	call("POST", "/api/instructions/guide/locations", `{"path":"~/last","mode":"copy"}`)
	names := []string{"docs", "other", "last"}
	for _, name := range names {
		path := filepath.Join(home, name, "AGENTS.md")
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("expected regular copy at %s: %v", path, err)
		}
		if b, err := os.ReadFile(path); err != nil || string(b) != "second" {
			t.Fatalf("edited copy at %s: %q %v", path, b, err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.cfg.EffectiveGitRoot(), ".skillshare.json"), []byte(`{"version":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	call("POST", "/api/extras/sync", `{}`)
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(home, name, "AGENTS.md")); !os.IsNotExist(err) {
			t.Errorf("stale instruction copy in %s", name)
		}
	}
}
