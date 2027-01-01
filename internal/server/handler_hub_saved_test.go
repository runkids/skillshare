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

func TestHandleGetHubSaved_Default(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/hub/saved", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Hubs []any `json:"hubs"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	// Default config has no custom hubs
}

func TestHandlePostHubSaved_AddHub(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"label":"test-hub","url":"https://example.com/index.json"}`
	req := httptest.NewRequest(http.MethodPost, "/api/hub/saved", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if !resp.Success {
		t.Error("expected success true")
	}
}

func TestHandlePostHubSaved_InvalidJSON(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/hub/saved", strings.NewReader("not json"))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rr.Code)
	}
}

func TestHandleDeleteHubSaved_NotFound(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/hub/saved/nonexistent", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutHubSaved_ReplaceAll(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"hubs":[{"label":"new-hub","url":"https://example.com"}],"default":"new-hub"}`
	req := httptest.NewRequest(http.MethodPut, "/api/hub/saved", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Success bool `json:"success"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if !resp.Success {
		t.Error("expected success true")
	}
}

// A relative path is read from the folder the reader runs in, so saving one for
// every folder has to fix it. A project hub stays as typed, as in `hub add`.
func TestHandlePostHubSaved_RelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	global, _ := newTestServer(t)
	project, _ := newTestProjectServerWithExtras(t, nil)
	post := func(s *Server, label string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/hub/saved",
			strings.NewReader(`{"label":"`+label+`","url":" ./hub.json "}`)))
		return rr
	}
	for _, tt := range []struct {
		mode string
		s    *Server
		want string
	}{{"global", global, filepath.Join(cwd, "hub.json")}, {"project", project, "./hub.json"}} {
		t.Run(tt.mode, func(t *testing.T) {
			rr := post(tt.s, "local")
			var resp struct {
				Hub hubEntryJSON `json:"hub"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || rr.Code != http.StatusOK {
				t.Fatalf("%d %s: %v", rr.Code, rr.Body.String(), err)
			}
			saved := tt.s.hubConfig().Hubs
			if len(saved) != 1 || saved[0].URL != tt.want || resp.Hub.URL != tt.want {
				t.Errorf("saved %+v, returned %+v, want %s", saved, resp.Hub, tt.want)
			}

			rr = post(tt.s, "again")
			if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"error_code":"hub_url_exists"`) {
				t.Errorf("the same hub again: %d %s", rr.Code, rr.Body.String())
			}
		})
	}
}
