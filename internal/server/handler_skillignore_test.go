package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandleGetSkillignore_IncludesLocalFile(t *testing.T) {
	s, src := newTestServer(t)
	if err := os.WriteFile(filepath.Join(src, ".skillignore.local"), []byte("!feature-radar\n"), 0644); err != nil {
		t.Fatalf("seed .skillignore.local: %v", err)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/skillignore", nil))

	var resp skillignoreResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, rr.Body.String())
	}
	if resp.Local == nil || resp.Local.Raw != "!feature-radar\n" {
		t.Fatalf("expected local file contents, got %+v", resp.Local)
	}
}

func TestHandleGetSkillignore_NoLocalFile(t *testing.T) {
	s, _ := newTestServer(t)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/skillignore", nil))

	var resp skillignoreResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, rr.Body.String())
	}
	if resp.Local != nil {
		t.Fatalf("expected no local file, got %+v", resp.Local)
	}
}

// In project mode the route serves the project skills source; the handler now
// reads it through skillsSource() like the other source-reading routes.
func TestHandleGetSkillignore_ProjectModeUsesProjectSource(t *testing.T) {
	s, projectRoot := newTestProjectServerWithExtras(t, nil)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/skillignore", nil))

	var resp skillignoreResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, rr.Body.String())
	}
	if !strings.HasPrefix(resp.Path, projectRoot+string(filepath.Separator)) {
		t.Fatalf("expected .skillignore under the project source %s, got %s", projectRoot, resp.Path)
	}
}

func TestHandlePutIgnoreFiles_RefuseAStaleRevision(t *testing.T) {
	for _, name := range []string{"skillignore", "agentignore"} {
		t.Run(name, func(t *testing.T) {
			s, src := newTestServer(t)
			dir := src
			if name == "agentignore" {
				dir = s.agentsSource()
			}
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "."+name)
			get := httptest.NewRecorder()
			s.handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/"+name, nil))
			var loaded struct{ Revision string }
			if err := json.Unmarshal(get.Body.Bytes(), &loaded); err != nil {
				t.Fatal(err)
			}
			save := func(raw string) int {
				rr := httptest.NewRecorder()
				body := fmt.Sprintf(`{"raw":%q,"revision":%q}`, raw, loaded.Revision)
				s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, "/api/"+name, strings.NewReader(body)))
				return rr.Code
			}

			if code := save("first\n"); code != http.StatusOK {
				t.Fatalf("save of an unchanged file = %d", code)
			}
			// The file now holds "first", so the revision loaded before is stale.
			if code := save("second\n"); code != http.StatusConflict {
				t.Errorf("stale save = %d, want 409", code)
			}
			if got, _ := os.ReadFile(path); string(got) != "first\n" {
				t.Errorf("file = %q, want the first save kept", got)
			}
			// Clients that send no revision save as before.
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, "/api/"+name, strings.NewReader(`{"raw":"third\n"}`)))
			if rr.Code != http.StatusOK {
				t.Errorf("save without a revision = %d, want 200", rr.Code)
			}
		})
	}
}
