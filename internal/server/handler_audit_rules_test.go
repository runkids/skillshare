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

// init writes block_threshold: CRITICAL, which outranks a profile, so choosing
// Strict must also save its threshold. Choosing a profile never loosens one.
func TestHandleAuditPolicy_ProfileOnlyTightensThreshold(t *testing.T) {
	const unset = ""
	tests := []struct {
		name            string
		project         bool
		global, own     string // thresholds saved before the request
		body            string
		saved, response string // threshold in the edited config, and the one that applies
	}{
		{"strict raises what init wrote", false, "CRITICAL", unset, `{"profile":"strict"}`, "HIGH", "HIGH"},
		{"strict keeps HIGH", false, "HIGH", unset, `{"profile":"strict"}`, "HIGH", "HIGH"},
		{"strict keeps a stricter one", false, "MEDIUM", unset, `{"profile":"strict"}`, "MEDIUM", "MEDIUM"},
		{"strict needs no saved threshold", false, unset, unset, `{"profile":"strict"}`, unset, "HIGH"},
		{"default does not loosen", false, "HIGH", unset, `{"profile":"default"}`, "HIGH", "HIGH"},
		{"permissive does not loosen", false, "MEDIUM", unset, `{"profile":"permissive"}`, "MEDIUM", "MEDIUM"},
		{"a threshold sent along wins", false, "CRITICAL", unset, `{"profile":"strict","blockThreshold":"critical"}`, "CRITICAL", "CRITICAL"},
		{"project raises its own", true, unset, "CRITICAL", `{"profile":"strict"}`, "HIGH", "HIGH"},
		{"project raises an inherited one", true, "CRITICAL", unset, `{"profile":"strict"}`, "HIGH", "HIGH"},
		{"project keeps inheriting a stricter one", true, "MEDIUM", unset, `{"profile":"strict"}`, unset, "MEDIUM"},
		{"project default keeps inheriting", true, "HIGH", unset, `{"profile":"default"}`, unset, "HIGH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newTestServer(t)
			s.cfg.Audit.BlockThreshold = tt.global
			if tt.project {
				s.projectRoot = t.TempDir()
				s.projectCfg = &config.ProjectConfig{Audit: config.AuditConfig{BlockThreshold: tt.own}}
			}
			// Called directly: the router reloads the config from disk first.
			rr := httptest.NewRecorder()
			s.handleAuditPolicy(rr, httptest.NewRequest(http.MethodPatch, "/api/audit/policy", strings.NewReader(tt.body)))
			var resp struct{ Threshold, Profile string }
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || rr.Code != http.StatusOK {
				t.Fatalf("%d %s: %v", rr.Code, rr.Body.String(), err)
			}

			var saved config.AuditConfig
			if tt.project {
				cfg, err := config.LoadProject(s.projectRoot)
				if err != nil {
					t.Fatal(err)
				}
				saved = cfg.Audit
				if s.cfg.Audit.BlockThreshold != tt.global {
					t.Errorf("the global threshold changed to %q", s.cfg.Audit.BlockThreshold)
				}
			} else {
				cfg, err := config.Load()
				if err != nil {
					t.Fatal(err)
				}
				saved = cfg.Audit
			}
			compiled := httptest.NewRecorder()
			s.handleGetCompiledRules(compiled, httptest.NewRequest(http.MethodGet, "/api/audit/rules/compiled", nil))
			var shown struct{ Threshold string }
			if err := json.Unmarshal(compiled.Body.Bytes(), &shown); err != nil || shown.Threshold != tt.response {
				t.Errorf("rules page shows threshold %q, want %q: %v", shown.Threshold, tt.response, err)
			}
			if saved.BlockThreshold != tt.saved || resp.Threshold != tt.response || !strings.Contains(tt.body, `"`+saved.Profile+`"`) || resp.Profile != saved.Profile {
				t.Fatalf("saved %+v, response %+v; want threshold %q saved and %q in force", saved, resp, tt.saved, tt.response)
			}
		})
	}
}

// The log names the threshold a profile raised, and the response the profile in
// force, also when the request sent neither.
func TestHandleAuditPolicy_ReportsWhatTheRequestLeftOut(t *testing.T) {
	s, _ := newTestServer(t)
	patch := func(body string) string {
		rr := httptest.NewRecorder()
		s.handleAuditPolicy(rr, httptest.NewRequest(http.MethodPatch, "/api/audit/policy", strings.NewReader(body)))
		return strings.TrimSpace(rr.Body.String())
	}
	if got := patch(`{"blockThreshold":"CRITICAL"}`); got != `{"profile":"default","threshold":"CRITICAL"}` {
		t.Fatalf("threshold only: %s", got)
	}
	patch(`{"profile":"strict"}`)
	if args := latestOpsEntry(t, s).Args; args["block_threshold"] != "HIGH" || args["profile"] != "strict" {
		t.Fatalf("log entry: %v", args)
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
