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
	"skillshare/internal/oplog"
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

func TestHandleAuditRules_WritesOpsLog(t *testing.T) {
	s, _ := newTestServer(t)

	do := func(method, target, body string) int {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(method, target, strings.NewReader(body))
		s.handler.ServeHTTP(rr, req)
		return rr.Code
	}

	steps := []struct {
		name   string
		method string
		target string
		body   string
		want   int
		action string
		key    string
		val    string
	}{
		{"init", http.MethodPost, "/api/audit/rules", "", http.StatusOK, "init", "", ""},
		{"save", http.MethodPut, "/api/audit/rules", `{"raw":"rules:\n  - id: prompt-injection-0\n    enabled: false\n"}`, http.StatusOK, "save", "", ""},
		{"enable-id", http.MethodPost, "/api/audit/rules/toggle", `{"id":"prompt-injection-0","enabled":true}`, http.StatusOK, "enable", "ids", "prompt-injection-0"},
		{"disable-pattern", http.MethodPost, "/api/audit/rules/toggle", `{"pattern":"destructive-commands","enabled":false}`, http.StatusOK, "disable", "pattern", "destructive-commands"},
		{"severity-id", http.MethodPost, "/api/audit/rules/toggle", `{"id":"prompt-injection-0","severity":"HIGH"}`, http.StatusOK, "severity", "severity", "HIGH"},
		{"reset", http.MethodPost, "/api/audit/rules/reset", "", http.StatusOK, "reset", "", ""},
	}

	for _, step := range steps {
		if got := do(step.method, step.target, step.body); got != step.want {
			t.Fatalf("%s: got status %d, want %d", step.name, got, step.want)
		}
	}

	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read failed: %v", err)
	}
	if len(entries) != len(steps) {
		t.Fatalf("got %d opslog entries, want %d: %+v", len(entries), len(steps), entries)
	}
	// oplog.Read returns newest-first.
	for i, step := range steps {
		e := entries[len(entries)-1-i]
		if e.Command != "audit-rules" || e.Status != "ok" {
			t.Errorf("%s: got cmd=%q status=%q, want audit-rules/ok", step.name, e.Command, e.Status)
		}
		if e.Args["action"] != step.action || e.Args["scope"] != "ui" {
			t.Errorf("%s: got args=%+v, want action=%q scope=ui", step.name, e.Args, step.action)
		}
		if step.key == "ids" {
			ids, ok := e.Args["ids"].([]any)
			if !ok || len(ids) != 1 || ids[0] != step.val {
				t.Errorf("%s: got ids=%v, want [%s]", step.name, e.Args["ids"], step.val)
			}
		} else if step.key != "" && e.Args[step.key] != step.val {
			t.Errorf("%s: got %s=%v, want %q", step.name, step.key, e.Args[step.key], step.val)
		}
	}
}
