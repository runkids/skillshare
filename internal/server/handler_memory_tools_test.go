package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMemoryToolsAPI(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, _ := newTestProjectServerWithExtras(t, nil)
	call := func(method, path, body string, status int) string {
		t.Helper()
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(method, "/api/extras/memory/"+path, strings.NewReader(body)))
		if rr.Code != status {
			t.Fatalf("%s: %d %s", path, rr.Code, rr.Body)
		}
		return rr.Body.String()
	}
	call("POST", "init", "", 200)
	call("PUT", "notes/content", `{"path":"setup.md","content":"# Docker\nUse pnpm."}`, 200)
	call("PUT", "notes/content", `{"path":"old.md","content":"> Superseded by [current](setup.md)"}`, 200)
	if got := call("GET", "notes?search=old.md", "", 200); !strings.Contains(got, `"superseded_by":"setup.md"`) {
		t.Fatal(got)
	}
	for url, want := range map[string]string{"recall?query=pnpm+Docker": "setup.md", "doctor": "unindexed", "brief?query=pnpm": "Use pnpm."} {
		if got := call("GET", url, "", 200); !strings.Contains(got, want) {
			t.Errorf("%s missing %q: %s", url, want, got)
		}
	}
	for _, url := range []string{"recall", "recall?query=abc&limit=0", "brief?budget=20001", "brief?handoffs=invalid"} {
		call("GET", url, "", 400)
	}
	call("POST", "handoffs", `{"action":"preview","id":"build","content":"check logs"}`, 200)
	if got := call("GET", "handoffs", "", 200); strings.Contains(got, "check logs") {
		t.Fatal("preview persisted")
	}
	var h struct{ Version string }
	if err := json.Unmarshal([]byte(call("POST", "handoffs", `{"action":"create","id":"build","content":"check logs"}`, 200)), &h); err != nil || h.Version == "" {
		t.Fatalf("missing version %v", err)
	}
	claim := `{"action":"claim","id":"build","owner":"agent","version":"` + h.Version + `"}`
	call("POST", "handoffs", claim, 200)
	call("POST", "handoffs", claim, 409)
	s, _ = newTestServerWithExtras(t, nil, "")
	call("GET", "handoffs", "", 400)
	call("GET", "brief?handoffs=true", "", 400)
}
