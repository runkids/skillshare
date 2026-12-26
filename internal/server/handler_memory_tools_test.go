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
	call("POST", "init", "", 200)
	call("GET", "handoffs", "", 200)
	call("GET", "brief?handoffs=true", "", 200)
}

func TestGlobalHandoffRouting(t *testing.T) {
	project, _ := newTestProjectServerWithExtras(t, nil)
	global, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	endpoint := "extras/memory/handoffs"
	post := func(s *Server, body string, code int) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(reviewCall(t, s, "POST", endpoint, body, code)), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	create := `{"action":"create","id":"same","content":"task"}`
	p := post(project, create, 200)
	selector, _ := json.Marshal(p["project"])
	if p["project"] == nil {
		t.Fatal(p)
	}
	for _, action := range []string{"preview", "create", "claim", "complete"} {
		body := `{"action":"` + action + `","id":"same","content":"task","project":` + string(selector) + `}`
		post(project, body, 400)
		if action == "create" || action == "preview" {
			post(global, body, 400)
		}
	}
	post(global, `{"action":"claim","project":"/not/a/registered/project","id":"same","owner":"dev","version":"bad"}`, 400)
	post(global, strings.Replace(create, "create", "preview", 1), 200)
	g := post(global, create, 200)
	if !strings.Contains(reviewCall(t, global, "POST", endpoint, `{"action":"delete","id":"same","version":"`+g["version"].(string)+`"}`, 409), "memory_handoff_active") {
		t.Fatal("wrong active conflict")
	}
	if g["project"] != nil || g["branch"] != nil || g["commit"] != nil {
		t.Fatal(g)
	}
	for _, tc := range []struct {
		server *Server
		count  int
	}{{project, 1}, {global, 2}} {
		var list struct{ Handoffs []any }
		if err := json.Unmarshal([]byte(reviewCall(t, tc.server, "GET", endpoint, "", 200)), &list); err != nil || len(list.Handoffs) != tc.count {
			t.Fatalf("%+v %v", list, err)
		}
	}
	for _, task := range []map[string]any{p, g} {
		body := map[string]any{"action": "claim", "owner": "dev", "id": "same", "version": task["version"]}
		if task["project"] != nil {
			body["project"] = task["project"]
		}
		data, _ := json.Marshal(body)
		claimed := post(global, string(data), 200)
		if claimed["project"] != task["project"] || claimed["status"] != "claimed" {
			t.Fatal(claimed)
		}
		delete(body, "owner")
		body["action"], body["version"] = "complete", claimed["version"]
		data, _ = json.Marshal(body)
		if got := post(global, string(data), 200); got["status"] != "completed" || got["project"] != task["project"] {
			t.Fatal(got)
		}
	}
}
