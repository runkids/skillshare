package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// newTestServerWithProjectExtras declares <tmp>/work/app with one
// single-file extra and puts its AGENTS.md in the default project source.
func newTestServerWithProjectExtras(t *testing.T) (*Server, string) {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	cfgPath := filepath.Join(tmp, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	root := filepath.Join(tmp, "work", "app")
	extras := filepath.Join(tmp, "extras")
	for _, dir := range []string{filepath.Join(tmp, "skills"), root, filepath.Join(extras, "projects", "app"), filepath.Dir(cfgPath)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(extras, "projects", "app", "AGENTS.md"), []byte("# App\n"), 0644); err != nil {
		t.Fatal(err)
	}
	raw := "source: " + filepath.Join(tmp, "skills") + "\nextras_source: " + extras + "\ntargets: {}\nprojects:\n  " + root +
		":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n"
	if err := os.WriteFile(cfgPath, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return New(cfg, "127.0.0.1:0", "", ""), root
}

// The Extras page lists the extras declared in projects, marked with their
// project, and the diff covers them under the names sync reports.
func TestHandleExtras_ListsProjectExtras(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/extras", nil))

	var resp struct {
		Extras []extrasListEntry `json:"extras"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode %s: %v", rr.Body.String(), err)
	}
	if len(resp.Extras) != 1 || resp.Extras[0].Name != "app@instructions" || resp.Extras[0].Project != "app" {
		t.Fatalf("extras = %+v, want app@instructions marked with project app", resp.Extras)
	}
}

func TestHandleExtrasDiff_CoversProjectExtras(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/extras/diff", nil))

	var resp struct {
		Extras []extrasDiffEntry `json:"extras"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode %s: %v", rr.Body.String(), err)
	}
	if len(resp.Extras) != 1 || resp.Extras[0].Name != "app@instructions" || resp.Extras[0].Synced {
		t.Fatalf("diff = %+v, want app@instructions not yet synced", resp.Extras)
	}
}

// A project's sync syncs only that project's extras.
func TestHandleExtrasSync_ProjectFilter(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/extras/sync", strings.NewReader(`{"project":"`+root+`"}`)))

	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "app@instructions") {
		t.Fatalf("sync = %d %s, want app@instructions synced", rr.Code, rr.Body.String())
	}
	if _, err := os.Readlink(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatalf("AGENTS.md not linked: %v", err)
	}
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/extras/sync", strings.NewReader(`{"project":"`+filepath.Join(filepath.Dir(root), "other")+`"}`)))
	if strings.Contains(rr.Body.String(), "app@instructions") {
		t.Fatalf("project other synced app's extras: %s", rr.Body.String())
	}
}

// A name within a project filter syncs only that extra of the project.
func TestHandleExtrasSync_ProjectAndName(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/extras/sync", strings.NewReader(`{"project":"`+root+`","name":"app@other"}`)))

	if rr.Code != http.StatusNotFound {
		t.Fatalf("sync = %d %s, want 404 for an extra the project lacks", rr.Code, rr.Body.String())
	}
}
