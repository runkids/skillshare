package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"skillshare/internal/audit"
	"skillshare/internal/config"
)

func TestHandleGetAuditRules_NotExist(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/audit/rules", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Exists bool   `json:"exists"`
		Raw    string `json:"raw"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp.Exists {
		t.Error("expected exists false for non-existent rules")
	}
}

func TestHandleInitAuditRules(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/audit/rules", nil)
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

	// Verify rules now exist
	req2 := httptest.NewRequest(http.MethodGet, "/api/audit/rules", nil)
	rr2 := httptest.NewRecorder()
	s.handler.ServeHTTP(rr2, req2)

	var resp2 struct {
		Exists bool `json:"exists"`
	}
	json.Unmarshal(rr2.Body.Bytes(), &resp2)
	if !resp2.Exists {
		t.Error("expected rules to exist after init")
	}
}

func TestHandleInitAuditRules_AlreadyExists(t *testing.T) {
	s, _ := newTestServer(t)
	// Init once
	req := httptest.NewRequest(http.MethodPost, "/api/audit/rules", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("first init failed: %d: %s", rr.Code, rr.Body.String())
	}

	// Init again — should conflict
	req2 := httptest.NewRequest(http.MethodPost, "/api/audit/rules", nil)
	rr2 := httptest.NewRecorder()
	s.handler.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusConflict {
		t.Errorf("expected 409 conflict, got %d: %s", rr2.Code, rr2.Body.String())
	}
}

func TestHandlePutAuditRules_InvalidYAML(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"raw":"not: [valid yaml rules"}`
	req := httptest.NewRequest(http.MethodPut, "/api/audit/rules", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleAuditPolicy_SavesBlockThreshold(t *testing.T) {
	s, _ := newTestServer(t)

	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/api/audit/policy", strings.NewReader(body))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		return rr
	}

	if rr := patch(`{"blockThreshold":"nonsense"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for an unknown severity, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{"blockThreshold":"medium"}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Audit.BlockThreshold != "MEDIUM" {
		t.Fatalf("expected the saved threshold to be MEDIUM, got %q", cfg.Audit.BlockThreshold)
	}
}

func TestHandleAuditPolicy_SavesProfile(t *testing.T) {
	s, _ := newTestServer(t)

	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/api/audit/policy", strings.NewReader(body))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		return rr
	}

	if rr := patch(`{"profile":"nonsense"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for an unknown profile, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when nothing is sent, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{"profile":"strict"}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Audit.Profile != "strict" {
		t.Fatalf("expected the saved profile to be strict, got %q", cfg.Audit.Profile)
	}
}

func postBuiltinRules(s *Server, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/audit/rules/builtin", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	return rr
}

func TestHandleSetBuiltinRules_TurnsOffAndBackOn(t *testing.T) {
	s, _ := newTestServer(t)
	t.Cleanup(audit.ResetGlobalCache)

	if rr := postBuiltinRules(s, `{}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("missing enabled: expected 400, got %d: %s", rr.Code, rr.Body.String())
	}

	rr := postBuiltinRules(s, `{"enabled":false}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("turn off: %d: %s", rr.Code, rr.Body.String())
	}

	compiled := func() (resp struct {
		Rules []audit.CompiledRule    `json:"rules"`
		State audit.BuiltinRulesState `json:"builtin"`
	}) {
		req := httptest.NewRequest(http.MethodGet, "/api/audit/rules/compiled", nil)
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("compiled rules: %d: %s", rr.Code, rr.Body.String())
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}

	off := compiled()
	if off.State.Enabled || off.State.Source != audit.BuiltinSourceGlobal {
		t.Fatalf("state = %+v, want off from the global file", off.State)
	}
	for _, r := range off.Rules {
		if r.Enabled || !r.BuiltinOff {
			t.Fatalf("rule %s should be switched off", r.ID)
		}
	}

	if rr := postBuiltinRules(s, `{"enabled":true}`); rr.Code != http.StatusOK {
		t.Fatalf("turn on: %d: %s", rr.Code, rr.Body.String())
	}
	on := compiled()
	if !on.State.Enabled || on.State.Source != audit.BuiltinSourceDefault {
		t.Fatalf("state = %+v, want the default", on.State)
	}
	for _, r := range on.Rules {
		if r.BuiltinOff {
			t.Fatalf("rule %s still marked as switched off", r.ID)
		}
	}
}

func TestHandleSetBuiltinRules_ProjectFollowsGlobal(t *testing.T) {
	s, _ := newTestServer(t)
	t.Cleanup(audit.ResetGlobalCache)
	if rr := postBuiltinRules(s, `{"enabled":false}`); rr.Code != http.StatusOK {
		t.Fatalf("global off: %d: %s", rr.Code, rr.Body.String())
	}

	s.projectRoot = t.TempDir()
	if rr := postBuiltinRules(s, `{"enabled":true}`); rr.Code != http.StatusOK {
		t.Fatalf("project on: %d: %s", rr.Code, rr.Body.String())
	}
	state, err := audit.BuiltinRulesForProject(s.projectRoot)
	if err != nil || !state.Enabled || state.Source != audit.BuiltinSourceProject {
		t.Fatalf("state = %+v, %v; want on from the project file", state, err)
	}

	// Matching the global choice again drops the project's own key.
	if rr := postBuiltinRules(s, `{"enabled":false}`); rr.Code != http.StatusOK {
		t.Fatalf("project off: %d: %s", rr.Code, rr.Body.String())
	}
	state, err = audit.BuiltinRulesForProject(s.projectRoot)
	if err != nil || state.Enabled || state.Source != audit.BuiltinSourceGlobal {
		t.Fatalf("state = %+v, %v; want off from the global file", state, err)
	}
}
