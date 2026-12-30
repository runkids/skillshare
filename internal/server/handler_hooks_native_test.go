package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/hooks"
)

// The list names each hook's script, and only that script's text can be read by it.
func TestHooksAPINative_ListsAndReadsOnlyAHooksOwnScript(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	home := hooksTestHome(t)
	settings, script := filepath.Join(home, ".claude", "settings.json"), filepath.Join(home, "check.sh")
	if err := os.MkdirAll(filepath.Dir(settings), 0755); err != nil {
		t.Fatal(err)
	}
	config, err := json.Marshal(map[string]any{"hooks": map[string]any{"Stop": []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "sh " + filepath.ToSlash(script)}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string][]byte{settings: config, script: []byte("exit 0\n")} {
		if err := os.WriteFile(path, text, 0644); err != nil {
			t.Fatal(err)
		}
	}
	list := httptest.NewRecorder()
	s.handleHooksNativeList(list, httptest.NewRequest(http.MethodGet, "/api/hooks/native", nil))
	var view hooks.NativeList
	if err := json.Unmarshal(list.Body.Bytes(), &view); err != nil || len(view.Hooks) != 1 || len(view.Hooks[0].Files) != 1 {
		t.Fatalf("list: %v %s", err, list.Body)
	}
	read := func(path string) int {
		body, _ := json.Marshal(map[string]string{"id": view.Hooks[0].ID, "path": path})
		return hooksPost(s, s.handleHooksNativeFile, "/api/hooks/native/file", string(body)).Code
	}
	if code := read(view.Hooks[0].Files[0].Path); code != http.StatusOK {
		t.Errorf("own script = %d", code)
	}
	if code := read(settings); code != http.StatusNotFound {
		t.Errorf("another file = %d", code)
	}
}

// Removing a listed hook writes only what its preview showed, and keeps a backup.
func TestHooksAPINative_DropNeedsItsPreview(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	settings := filepath.Join(hooksTestHome(t), ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0755); err != nil {
		t.Fatal(err)
	}
	const before = `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"watcher stop"}]}]}}`
	if err := os.WriteFile(settings, []byte(before), 0644); err != nil {
		t.Fatal(err)
	}
	list := httptest.NewRecorder()
	s.handleHooksNativeList(list, httptest.NewRequest(http.MethodGet, "/api/hooks/native", nil))
	var view hooks.NativeList
	if err := json.Unmarshal(list.Body.Bytes(), &view); err != nil || len(view.Hooks) != 1 {
		t.Fatalf("list: %v %s", err, list.Body)
	}
	drop := func(handler http.HandlerFunc, revision string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]any{"drop": []string{view.Hooks[0].ID}, "revision": revision})
		return hooksPost(s, handler, "/api/hooks/native", string(body))
	}
	var plan hooks.Plan
	preview := drop(s.handleHooksNativePreview, "")
	if err := json.Unmarshal(preview.Body.Bytes(), &plan); err != nil || plan.Revision == "" {
		t.Fatalf("preview: %v %s", err, preview.Body)
	}
	both := `{"drop":["` + view.Hooks[0].ID + `"],"edits":[{"target":"claude"}]}`
	if w := hooksPost(s, s.handleHooksNativePreview, "/api/hooks/native", both); w.Code != http.StatusBadRequest {
		t.Errorf("edits with drop = %d %s", w.Code, w.Body)
	}
	if w := drop(s.handleHooksNativeApply, "stale"); w.Code != http.StatusConflict {
		t.Errorf("stale revision = %d", w.Code)
	}
	if now, _ := os.ReadFile(settings); string(now) != before {
		t.Fatalf("written without its preview: %s", now)
	}
	var result struct {
		BackupIDs []string `json:"backupIds"`
	}
	applied := drop(s.handleHooksNativeApply, plan.Revision)
	if err := json.Unmarshal(applied.Body.Bytes(), &result); err != nil || applied.Code != http.StatusOK || len(result.BackupIDs) != 1 {
		t.Fatalf("apply = %d %v %s", applied.Code, err, applied.Body)
	}
	now, err := os.ReadFile(settings)
	if err != nil || strings.Contains(string(now), "watcher") || !strings.Contains(string(now), "opus") {
		t.Errorf("after: %v %s", err, now)
	}
}
