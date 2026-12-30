package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoamActionRejectsUnreviewedChanges(t *testing.T) {
	s, _ := newTestServer(t)
	for _, tc := range []struct {
		body string
		code int
	}{
		{`{"action":"install","previewID":"unknown"}`, 409},
		{`{"action":"install","ticket":"provided-by-browser"}`, 400},
		{`{"action":"remove","source":"npm:demo"}`, 400},
	} {
		w := httptest.NewRecorder()
		s.handleRoamAction(w, httptest.NewRequest("POST", "/api/plugins/pi-roam", strings.NewReader(tc.body)))
		if w.Code != tc.code {
			t.Fatalf("%s: %d", tc.body, w.Code)
		}
	}
	s.projectRoot = t.TempDir()
	w := httptest.NewRecorder()
	s.handleRoamAction(w, httptest.NewRequest("POST", "/api/plugins/pi-roam", strings.NewReader(`{"action":"check"}`)))
	if w.Code != 400 {
		t.Fatal("project used global instance")
	}
}
