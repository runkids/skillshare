package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func writeMCPSource(t *testing.T, s *Server, mcp string) {
	t.Helper()
	f, err := os.OpenFile(s.configPath(), os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(mcp); err != nil {
		t.Fatal(err)
	}
}

func TestMCPCheckReportsFindingsWithOK(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("SKILLSHARE_TEST_UNSET_TOKEN", "")
	writeMCPSource(t, s, "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://mcp.skillshare.invalid/mcp\n      bearerToken: {fromEnv: SKILLSHARE_TEST_UNSET_TOKEN}\n")
	w := httptest.NewRecorder()
	s.handleMCPCheck(w, httptest.NewRequest(http.MethodGet, "/api/mcp/check?dns=0", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
	var report struct {
		Servers []struct {
			Name     string `json:"name"`
			OK       bool   `json:"ok"`
			Findings []struct {
				Level   string `json:"level"`
				Check   string `json:"check"`
				Subject string `json:"subject"`
			} `json:"findings"`
		} `json:"servers"`
		Summary struct {
			Errors int `json:"errors"`
		} `json:"summary"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Servers) != 1 || report.Servers[0].OK || report.Summary.Errors != 1 {
		t.Fatalf("the unset token must be one error: %s", w.Body.String())
	}
	for _, f := range report.Servers[0].Findings {
		if f.Check == "dns" {
			t.Fatalf("dns=0 must skip host lookups: %s", w.Body.String())
		}
		if f.Check == "env" && f.Subject != "SKILLSHARE_TEST_UNSET_TOKEN" {
			t.Fatalf("env subject = %q", f.Subject)
		}
	}
}

func TestMCPCheckFailsWhenCheckCannotRun(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	writeMCPSource(t, s, "mcp:\n  servers: [not, a, map]\n")
	w := httptest.NewRecorder()
	s.handleMCPCheck(w, httptest.NewRequest(http.MethodGet, "/api/mcp/check", nil))
	if w.Code < 400 || !strings.Contains(w.Body.String(), "error") {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
}

func probeDraft(t *testing.T, s *Server, server string) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	s.handleMCPProbe(w, httptest.NewRequest(http.MethodPost, "/api/mcp/probe", strings.NewReader(`{"mutation":{"name":"docs","server":`+server+`}}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestMCPProbeListsToolsOfAnUnsavedServer(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	mcpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		result := map[string]any{"tools": []any{map[string]string{"name": "search"}, map[string]string{"name": "fetch"}}}
		if req.Method == "server/discover" {
			result = map[string]any{"supportedVersions": []string{"2026-07-28"}, "capabilities": map[string]any{"tools": map[string]any{}}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
	}))
	defer mcpServer.Close()
	before, err := os.ReadFile(s.configPath())
	if err != nil {
		t.Fatal(err)
	}
	result := probeDraft(t, s, `{"url":"`+mcpServer.URL+`/mcp","tools":{"allow":["half typed"]}}`)
	live, _ := result["live"].(map[string]any)
	if live == nil || live["tools"] != float64(2) || result["errorKind"] != nil {
		t.Fatalf("result = %v", result)
	}
	if after, _ := os.ReadFile(s.configPath()); string(after) != string(before) {
		t.Fatal("a probe must not save the server")
	}
}

func TestMCPProbeClassifiesARefusedConnection(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	result := probeDraft(t, s, `{"url":"`+closed.URL+`/mcp"}`)
	if result["errorKind"] != "connect" || !strings.Contains(result["error"].(string), "refused") {
		t.Fatalf("result = %v", result)
	}
}

// A live probe of a slow server must not hold the config lock, or every other API
// request waits for it.
func TestMCPCheckLiveDoesNotHoldTheConfigLock(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	command := filepath.Join(t.TempDir(), "slow-mcp")
	started, release := writeBlockingCommand(t, command, "")
	writeMCPSource(t, s, "mcp:\n  targets: [claude]\n  servers:\n    slow:\n      command: "+command+"\n")
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.handleMCPCheck(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/mcp/check?dns=0&live=1", nil))
	}()
	defer func() { release(); <-done }()
	started()
	if !s.mu.TryLock() {
		t.Fatal("a live probe holds the config lock")
	}
	s.mu.Unlock()
}

func TestMCPCostsListsEachTargetWithBudget(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	writeMCPSource(t, s, "mcp:\n  targets: [claude, cursor]\n  servers:\n    docs:\n      url: https://mcp.skillshare.invalid/mcp\n")
	w := httptest.NewRecorder()
	s.handleMCPCosts(w, httptest.NewRequest(http.MethodGet, "/api/mcp/costs", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", w.Code, w.Body.String())
	}
	var body struct {
		Budget int `json:"budget"`
		Groups []struct {
			Target   string `json:"target"`
			Measured int    `json:"measured"`
			Servers  []struct {
				Name    string  `json:"name"`
				Checked *string `json:"checked"`
			} `json:"servers"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Budget != 30000 || len(body.Groups) != 2 || body.Groups[0].Target != "claude" || body.Groups[1].Target != "cursor" {
		t.Fatalf("body = %s", w.Body.String())
	}
	if g := body.Groups[0]; g.Measured != 0 || len(g.Servers) != 1 || g.Servers[0].Name != "docs" || g.Servers[0].Checked != nil {
		t.Fatalf("an unprobed server must be listed without a count: %s", w.Body.String())
	}
}

func TestMCPCheckAcceptRejectsBadRequest(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	for _, body := range []string{`{}`, `{"name":"docs"}`, `invalid`} {
		w := httptest.NewRecorder()
		s.handleMCPCheckAccept(w, httptest.NewRequest(http.MethodPost, "/api/mcp/check/accept", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}
}

func TestMCPCheckAcceptReview(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	s, _ := newTestServerWithExtras(t, nil, "")
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		result := `{"tools":[{"name":"search","description":"find"}]}`
		if req.Method == "server/discover" {
			result = `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
	}))
	defer endpoint.Close()
	writeMCPSource(t, s, "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: "+endpoint.URL+"\n")
	w := httptest.NewRecorder()
	s.handleMCPCheck(w, httptest.NewRequest(http.MethodGet, "/api/mcp/check?live=1&project=", nil))
	if w.Code != 200 {
		t.Fatalf("check: %d %s", w.Code, w.Body.String())
	}
	var report struct {
		Servers []struct {
			Live struct {
				Review struct {
					Revision string `json:"revision"`
				} `json:"review"`
			} `json:"live"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil || len(report.Servers) != 1 || report.Servers[0].Live.Review.Revision == "" {
		t.Fatalf("review: %s %v", w.Body.String(), err)
	}
	path := filepath.Join(s.mcpService().StateDir, "mcp", "tool-pins.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("check wrote pins: %v", err)
	}
	accept := func(revision string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		body := `{"name":"docs","project":"","revision":"` + revision + `"}`
		s.handleMCPCheckAccept(w, httptest.NewRequest(http.MethodPost, "/api/mcp/check/accept", strings.NewReader(body)))
		return w
	}
	if w := accept("wrong"); w.Code != http.StatusConflict {
		t.Fatalf("wrong revision: %d %s", w.Code, w.Body.String())
	}
	if w := accept(report.Servers[0].Live.Review.Revision); w.Code != http.StatusOK {
		t.Fatalf("accept: %d %s", w.Code, w.Body.String())
	}
}

func TestMCPCheckAcceptStoreFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, _ := newTestServerWithExtras(t, nil, "")
	pinPath := filepath.Join(s.mcpService().StateDir, "mcp", "tool-pins.json")
	var obstruct atomic.Bool
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		result := `{"tools":[{"name":"read"}]}`
		if req.Method == "server/discover" {
			result = `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
		}
		if req.Method == "tools/list" && obstruct.Load() {
			_ = os.Mkdir(pinPath, 0700)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
	}))
	defer endpoint.Close()
	writeMCPSource(t, s, "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: "+endpoint.URL+"\n")
	w := httptest.NewRecorder()
	s.handleMCPCheck(w, httptest.NewRequest(http.MethodGet, "/api/mcp/check?live=1&project=", nil))
	var report struct {
		Servers []struct {
			Live struct {
				Review struct {
					Revision string `json:"revision"`
				} `json:"review"`
			} `json:"live"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil || len(report.Servers) != 1 || report.Servers[0].Live.Review.Revision == "" {
		t.Fatalf("review: %s %v", w.Body.String(), err)
	}
	obstruct.Store(true)
	body := `{"name":"docs","project":"","revision":"` + report.Servers[0].Live.Review.Revision + `"}`
	w = httptest.NewRecorder()
	s.handleMCPCheckAccept(w, httptest.NewRequest(http.MethodPost, "/api/mcp/check/accept", strings.NewReader(body)))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d: %s", w.Code, w.Body.String())
	}
}

func TestMCPCheckScopedLiveRequests(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, _ := newTestServerWithExtras(t, nil, "")
	var global, project atomic.Int32
	endpoint := func(count *atomic.Int32) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			count.Add(1)
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			result := `{"tools":[{"name":"read"}]}`
			if req.Method == "server/discover" {
				result = `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
			}
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, result)
		}))
	}
	one, two := endpoint(&global), endpoint(&project)
	defer one.Close()
	defer two.Close()
	root := t.TempDir()
	writeMCPSource(t, s, fmt.Sprintf("mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: %s\n  projects:\n    %q:\n      servers:\n        docs:\n          url: %s\n", one.URL, root, two.URL))
	check := func(project string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/api/mcp/check?live=1&project="+url.QueryEscape(project), nil)
		s.handleMCPCheck(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("check: %d %s", w.Code, w.Body.String())
		}
		var report struct {
			Servers []struct {
				Live struct {
					Review struct {
						Revision string `json:"revision"`
					} `json:"review"`
				} `json:"live"`
			} `json:"servers"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil || len(report.Servers) != 1 {
			t.Fatalf("report: %s %v", w.Body.String(), err)
		}
		return report.Servers[0].Live.Review.Revision
	}
	revision := check("")
	if global.Load() == 0 || project.Load() != 0 || revision == "" {
		t.Fatalf("global=%d project=%d", global.Load(), project.Load())
	}
	w := httptest.NewRecorder()
	body := `{"name":"docs","project":"","revision":"` + revision + `"}`
	s.handleMCPCheckAccept(w, httptest.NewRequest(http.MethodPost, "/api/mcp/check/accept", strings.NewReader(body)))
	if w.Code != http.StatusOK || project.Load() != 0 {
		t.Fatalf("accept: %d %s project=%d", w.Code, w.Body.String(), project.Load())
	}
	global.Store(0)
	check(root)
	if global.Load() != 0 || project.Load() == 0 {
		t.Fatalf("global=%d project=%d", global.Load(), project.Load())
	}
}
