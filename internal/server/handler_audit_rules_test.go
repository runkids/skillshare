package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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

// postBuiltinRules posts to the switch handler and decodes the state it
// returns. It calls the handler directly, as other project-mode tests do,
// because the router reloads a project config the temporary root lacks.
func postBuiltinRules(t *testing.T, s *Server, body string) (int, audit.BuiltinRulesState) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/audit/rules/builtin", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handleSetBuiltinRules(rr, req)
	var resp struct {
		Builtin audit.BuiltinRulesState `json:"builtin"`
	}
	if rr.Code == http.StatusOK {
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Logf("%d: %s", rr.Code, rr.Body.String())
	}
	return rr.Code, resp.Builtin
}

// The rule semantics are tested in internal/audit; this covers the request,
// the mode it applies to and the state the dashboard reads back.
func TestHandleSetBuiltinRules(t *testing.T) {
	s, _ := newTestServer(t)
	t.Cleanup(audit.ResetGlobalCache)

	if code, _ := postBuiltinRules(t, s, `{}`); code != http.StatusBadRequest {
		t.Fatalf("missing enabled: expected 400, got %d", code)
	}

	code, state := postBuiltinRules(t, s, `{"enabled":false}`)
	if code != http.StatusOK || state.Enabled || state.Source != audit.BuiltinSourceGlobal {
		t.Fatalf("turn off: %d, %+v", code, state)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/rules/compiled", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	var compiled struct {
		Builtin audit.BuiltinRulesState `json:"builtin"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &compiled); err != nil || compiled.Builtin != state {
		t.Fatalf("compiled builtin = %+v, %v; want %+v", compiled.Builtin, err, state)
	}

	s.projectRoot = t.TempDir()
	code, state = postBuiltinRules(t, s, `{"enabled":true}`)
	if code != http.StatusOK || !state.Enabled || state.Source != audit.BuiltinSourceProject {
		t.Fatalf("project on: %d, %+v", code, state)
	}
}

func TestHandleToggleRule_RefusesWhatHasNoEffect(t *testing.T) {
	s, _ := newTestServer(t)
	toggle := func(body string) int {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/audit/rules/toggle", strings.NewReader(body)))
		return rr.Code
	}
	for body, want := range map[string]int{
		`{"id":"no-such-rule","enabled":false}`:                                            http.StatusBadRequest,
		`{"id":"tier-interpreter","severity":"HIGH"}`:                                      http.StatusBadRequest,
		`{"pattern":"no-such-pattern","enabled":false}`:                                    http.StatusBadRequest,
		`{"pattern":"no-such-pattern","severity":"HIGH"}`:                                  http.StatusBadRequest,
		`{"id":"prompt-injection-0","severity":"HIGH"}`:                                    http.StatusOK,
		`{"id":"destructive-commands-0","pattern":"destructive-commands","enabled":false}`: http.StatusOK,
		// "Ignore rule" on a finding of a built-in check sends its name as the pattern too.
		`{"id":"python-bytecode","pattern":"python-bytecode","enabled":false}`:   http.StatusOK,
		`{"id":"dataflow-taint-var","pattern":"dataflow-taint","enabled":false}`: http.StatusOK,
	} {
		if got := toggle(body); got != want {
			t.Errorf("%s = %d, want %d", body, got, want)
		}
	}
	data, err := os.ReadFile(audit.GlobalAuditRulesPath())
	if err != nil {
		t.Fatal(err)
	}
	// An entry for a pattern that no rule has now can still be taken out.
	if err := os.WriteFile(audit.GlobalAuditRulesPath(), []byte("rules:\n  - pattern: old-group\n    enabled: false\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := toggle(`{"pattern":"old-group","enabled":true}`); got != http.StatusOK {
		t.Errorf("enabling old-group = %d, want 200", got)
	}
	for _, id := range []string{"id: python-bytecode", "id: dataflow-taint\n"} {
		if !strings.Contains(string(data), id) {
			t.Errorf("the rules file has no %q:\n%s", id, data)
		}
	}
}
