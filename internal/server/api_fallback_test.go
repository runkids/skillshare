package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestUnknownAPIPathReturnsJSON404 covers the report that an unmatched /api/
// path fell through to the SPA fallback and answered 200 with the dashboard
// HTML, so scripts and API clients mistook a missing endpoint for success.
func TestUnknownAPIPathReturnsJSON404(t *testing.T) {
	s := newTestServerWithBasePath(t, "")
	paths := []string{"/api", "/api/skills", "/api/skills/templates", "/api/does-not-exist"}
	for _, p := range paths {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, p, nil))
		if rr.Code != http.StatusNotFound {
			t.Errorf("GET %s: expected 404, got %d (body %q)", p, rr.Code, rr.Body.String())
		}
		if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("GET %s: expected JSON Content-Type, got %q", p, ct)
		}
		if !strings.Contains(rr.Body.String(), `"error_code":"not_found"`) {
			t.Errorf("GET %s: expected not_found error code, got %q", p, rr.Body.String())
		}
	}
}

// TestKnownAPIPathStillWorks ensures the fallback does not shadow real routes.
func TestKnownAPIPathStillWorks(t *testing.T) {
	s := newTestServerWithBasePath(t, "")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rr.Code != http.StatusOK {
		t.Errorf("GET /api/health: expected 200, got %d", rr.Code)
	}
}

// TestSPARouteStillServesShell ensures non-API client-side routes still get the
// SPA shell rather than a JSON error.
func TestSPARouteStillServesShell(t *testing.T) {
	s := newTestServerWithBasePath(t, "")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/skills/my-skill", nil))
	if rr.Code != http.StatusOK {
		t.Errorf("GET /skills/my-skill: expected 200, got %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("GET /skills/my-skill: expected HTML Content-Type, got %q", ct)
	}
}

func TestUnknownAPIPathWithBasePath(t *testing.T) {
	s := newTestServerWithBasePath(t, "/app")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/app/api/missing", nil))
	if rr.Code != http.StatusNotFound || !strings.Contains(rr.Body.String(), `"error_code":"not_found"`) {
		t.Fatalf("expected a JSON 404 under /app, got %d %s", rr.Code, rr.Body.String())
	}
}
