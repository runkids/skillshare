package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"skillshare/internal/plugin"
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

func TestRoamErrorCodesStoppedInstance(t *testing.T) {
	for _, tc := range []struct {
		err     error
		stopped bool
	}{
		{plugin.ErrRoamNotRunning, true},
		{errors.New("cannot read Pi Roam inventory"), false},
		// The change may have been made, so its own message must reach the user.
		{fmt.Errorf("Roam operation attempted; refresh failed: %w", plugin.ErrRoamNotRunning), false},
	} {
		w := httptest.NewRecorder()
		writeRoamError(w, 502, tc.err)
		var body struct {
			Code string `json:"error_code"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if w.Code != 502 || (body.Code == "plugins.roamNotRunning") != tc.stopped {
			t.Errorf("%v: %d %q", tc.err, w.Code, body.Code)
		}
	}
}
