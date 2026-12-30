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
	call("PUT", "notes/content", `{"path":"guide.md","content":"# UI\n\n## Search\n> Watch: missing.md#Build\n\nCheck rendering."}`, 200)
	for _, url := range []string{"doctor", "recap"} {
		if got := call("GET", url, "", 200); !strings.Contains(got, `"code":"source_missing"`) || !strings.Contains(got, `"reason":"file_unavailable"`) {
			t.Errorf("%s: %s", url, got)
		}
	}
	if got := call("GET", "brief?query=UI+rendering&budget=210", "", 200); !strings.Contains(got, `"topic":"UI / Search"`) || !strings.Contains(got, `"budget":210`) || !strings.Contains(got, `"matched":`) {
		t.Fatal(got)
	}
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

func TestMemoryArchiveAndRecapAPI(t *testing.T) {
	for _, project := range []bool{false, true} {
		var s *Server
		if project {
			s, _ = newTestProjectServerWithExtras(t, nil)
		} else {
			s, _ = newTestServerWithExtras(t, nil, "")
		}
		call := func(method, path, body string, status int) map[string]any {
			t.Helper()
			rr := httptest.NewRecorder()
			s.mux.ServeHTTP(rr, httptest.NewRequest(method, "/api/extras/memory/"+path, strings.NewReader(body)))
			if rr.Code != status {
				t.Fatalf("%s %s: %d %s", method, path, rr.Code, rr.Body)
			}
			var out map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
				t.Fatalf("%s: %v %s", path, err, rr.Body)
			}
			return out
		}
		change := func(action, path, reason, version string, status int) map[string]any {
			t.Helper()
			body, _ := json.Marshal(map[string]string{"path": path, "reason": reason, "version": version})
			return call("POST", action, string(body), status)
		}
		call("POST", "init", "", 200)
		note := call("PUT", "notes/content", `{"path":"ci.md","content":"# CI\nRetry the upload job.\n"}`, 200)
		version := note["version"].(string)
		index := call("GET", "notes/content?path=INDEX.md", "", 200)["version"].(string)
		for want, got := range map[string]map[string]any{
			"memory_conflict":      change("archive", "ci.md", "Fixed upstream", "stale", 409),
			"memory_invalid":       change("archive", "ci.md", " ", version, 400),
			"memory_archive_kept":  change("archive", "INDEX.md", "Fixed upstream", index, 400),
			"memory_archive_state": change("restore", "ci.md", "", version, 409),
			"memory_not_found":     change("archive", "absent.md", "Fixed upstream", version, 404),
		} {
			if got["error_code"] != want {
				t.Errorf("want %s, got %v", want, got)
			}
		}
		archived := change("archive", "ci.md", "Fixed upstream", version, 200)
		if archived["archive_reason"] != "Fixed upstream" || archived["archived"] == "" {
			t.Fatalf("archived: %v", archived)
		}
		if got := change("archive", "ci.md", "Again", archived["version"].(string), 409); got["error_code"] != "memory_archive_state" {
			t.Fatalf("second archive: %v", got)
		}
		list, _ := json.Marshal(call("GET", "notes", "", 200))
		if !strings.Contains(string(list), `"archive_reason":"Fixed upstream"`) || !strings.Contains(string(list), `"archived_links":[]`) {
			t.Fatalf("list: %s", list)
		}
		for url, found := range map[string]bool{
			"recall?query=upload": false, "recall?query=upload&include_superseded=true": false,
			"recall?query=upload&include_archived=true": true,
		} {
			hits, _ := json.Marshal(call("GET", url, "", 200))
			if strings.Contains(string(hits), "ci.md") != found {
				t.Errorf("%s: %s", url, hits)
			}
		}
		call("GET", "recall?query=upload&include_archived=maybe", "", 400)
		restored := change("restore", "ci.md", "", archived["version"].(string), 200)
		if restored["version"] != version {
			t.Fatalf("restore changed the note: %v", restored)
		}
		recap := call("GET", "recap", "", 200)
		raw, _ := json.Marshal(recap)
		if recap["mode"] != "file_times" || recap["days"] != float64(7) || strings.Contains(string(raw), "Retry the upload job") {
			t.Fatalf("recap: %s", raw)
		}
		if got := call("GET", "recap?days=30", "", 200); got["days"] != float64(30) {
			t.Fatalf("days: %v", got)
		}
		for _, days := range []string{"0", "366", "week"} {
			call("GET", "recap?days="+days, "", 400)
		}
	}
}
