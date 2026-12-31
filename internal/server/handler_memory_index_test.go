package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"skillshare/internal/memory"
)

func TestMemoryIndexAPI_Scopes(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			var s *Server
			if project {
				s, _ = newTestProjectServerWithExtras(t, nil)
			} else {
				s, _ = newTestServerWithExtras(t, nil, "")
			}
			root, err := s.memoryRoot()
			if err != nil {
				t.Fatal(err)
			}
			if err := memory.Init(root, false); err != nil {
				t.Fatal(err)
			}
			if _, err := memory.Write(root, "wiki/build.md", "# Build\n", ""); err != nil {
				t.Fatal(err)
			}
			index, _ := memory.Read(root, "index.md")
			for version, status := range map[string]int{"stale": http.StatusConflict, index.Version: http.StatusOK} {
				body, _ := json.Marshal(map[string]string{"path": "wiki/build.md", "version": version})
				rr := httptest.NewRecorder()
				s.mux.ServeHTTP(rr, httptest.NewRequest("PUT", "/api/extras/memory/index", strings.NewReader(string(body))))
				if rr.Code != status {
					t.Fatalf("index update: %d %s", rr.Code, rr.Body)
				}
			}
			updated, _ := memory.Read(root, "index.md")
			if !strings.Contains(updated.Content, "wiki/build.md") {
				t.Fatal("index link missing")
			}
		})
	}
}

func TestMemoryIndexAPI_ArchiveAfterPreview(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	root, err := s.memoryRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := memory.Init(root, false); err != nil {
		t.Fatal(err)
	}
	note, err := memory.Write(root, "build.md", "# Build\n", "")
	if err != nil {
		t.Fatal(err)
	}
	index, err := memory.Read(root, "index.md")
	if err != nil {
		t.Fatal(err)
	}
	request := func(preview bool, token string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{
			"path": note.Path, "version": index.Version, "dry_run": preview, "token": token,
		})
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest("PUT", "/api/extras/memory/index", strings.NewReader(string(body))))
		return rr
	}
	rr := request(true, "")
	var plan memory.IndexLink
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &plan) != nil || plan.Token == "" {
		t.Fatalf("preview: %d %s", rr.Code, rr.Body)
	}
	if rr := request(false, "wrong"); rr.Code != http.StatusConflict {
		t.Fatalf("invalid token: %d %s", rr.Code, rr.Body)
	}
	if _, err := memory.Archive(root, note.Path, "obsolete", note.Version, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, rr := range []*httptest.ResponseRecorder{request(true, ""), request(false, plan.Token), request(false, "")} {
		if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "memory_archive_state") {
			t.Errorf("archived target: %d %s", rr.Code, rr.Body)
		}
	}
	if after, err := memory.Read(root, index.Path); err != nil || after.Content != index.Content {
		t.Fatalf("index changed after archiving: %q, %v", after.Content, err)
	}
}
