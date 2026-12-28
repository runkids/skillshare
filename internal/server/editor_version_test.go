package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestEditorVersion(t *testing.T) {
	check := func(t *testing.T, s *Server, get, put string) {
		t.Helper()
		version := func() string {
			r := instructionsRequest(t, s, http.MethodGet, get, "")
			if r.Code != 200 {
				t.Fatalf("GET %s: %s", get, r.Body.String())
			}
			return decodeBody[struct{ ContentVersion string }](t, r).ContentVersion
		}
		save := func(base, content string, want int) {
			t.Helper()
			b, _ := json.Marshal(map[string]string{"content": content, "expectedVersion": base})
			r := instructionsRequest(t, s, http.MethodPut, put, string(b))
			if r.Code != want {
				t.Fatalf("PUT %s: got %d, want %d: %s", put, r.Code, want, r.Body.String())
			}
		}
		first := version()
		save(first, "# Newer\n", 200)
		current := version()
		save(first, "# Stale\n", 409)
		if current == first || current != version() {
			t.Fatal("stale save changed the file or missing version")
		}
		save(current, "# Merged\n", 200)
	}
	t.Run("skill", func(t *testing.T) {
		s, src := newTestServer(t)
		addSkill(t, src, "demo")
		check(t, s, "/api/resources/demo", "/api/resources/demo/content")
	})
	t.Run("agent", func(t *testing.T) {
		s, _ := newTestServer(t)
		addAgent(t, s.agentsSource(), "reviewer.md")
		check(t, s, "/api/resources/reviewer.md?kind=agent", "/api/resources/reviewer.md/content?kind=agent")
	})
	t.Run("target", func(t *testing.T) {
		s, _ := newInstructionsServer(t, "codex")
		const url = "/api/targets/codex/instructions"
		check(t, s, url, url)
	})
	t.Run("file", func(t *testing.T) {
		s, home := newInstructionsServer(t, "pi")
		const url = "/api/targets/pi/files/content?path=APPEND_SYSTEM.md"
		path := writeHome(t, home, ".pi/agent/APPEND_SYSTEM.md", "")
		check(t, s, url, url)
		if readFile(t, path) != "# Merged\n" {
			t.Fatal("file not saved")
		}
	})
	t.Run("shared", func(t *testing.T) {
		s, _ := newProjectSharedServer(t)
		const url = "/api/instructions/team/content"
		check(t, s, url, url)
	})
	t.Run("project", func(t *testing.T) {
		s, root := newTestProjectServerWithExtras(t, nil)
		const url = "/api/instructions/project"
		check(t, s, url, url)
		path := filepath.Join(root, "AGENTS.md")
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		missing := decodeBody[struct{ ContentVersion string }](t, instructionsRequest(t, s, http.MethodGet, url, ""))
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(map[string]string{"expectedVersion": missing.ContentVersion, "content": "draft"})
		if r := instructionsRequest(t, s, http.MethodPut, url, string(b)); r.Code != 409 || readFile(t, path) != "" {
			t.Fatal("replaced newly created empty file")
		}
	})
}

func TestAgentSourceChecksMarkdownVersion(t *testing.T) {
	s, _ := newTestServer(t)
	addAgent(t, s.agentsSource(), "team/reviewer.md")
	const base = "/api/resources/team%2Freviewer.md"
	get := instructionsRequest(t, s, http.MethodGet, base+"?kind=agent", "")
	version := decodeBody[struct{ ContentVersion string }](t, get).ContentVersion
	if version == "" {
		t.Fatalf("missing agent version: %s", get.Body.String())
	}
	patch := func(want int) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"source": "https://github.com/new/repo", "expectedVersion": version})
		r := instructionsRequest(t, s, http.MethodPatch, base+"/source?kind=agent", string(body))
		if r.Code != want {
			t.Fatalf("patch: got %d, want %d: %s", r.Code, want, r.Body.String())
		}
	}
	patch(http.StatusOK)
	if err := os.WriteFile(filepath.Join(s.agentsSource(), "team", "reviewer.md"), []byte("# Changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	patch(http.StatusConflict)
}
