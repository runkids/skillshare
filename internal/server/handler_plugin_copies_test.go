package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// The dashboard moves a copy to the trash and puts it back in the state folder, never in the
// skills source.
func TestPluginCopiesPruneAndRestore(t *testing.T) {
	s, source := newTestServer(t)
	t.Setenv("HOME", t.TempDir())
	probe, err := filepath.Glob(filepath.Join(config.StateDir(), "plugins", "*"))
	if err != nil || len(probe) != 0 {
		t.Fatalf("state folder is not empty: %v %v", probe, err)
	}
	call := func(method, url, body string) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, "http://127.0.0.1"+url, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handler.ServeHTTP(w, r)
		out := map[string]any{}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 {
			t.Fatalf("%s %s: %d %s", method, url, w.Code, w.Body)
		}
		return out
	}
	name := "skillshare-demo-0123456789abcdef"
	dir := filepath.Join(s.pluginService().CopiesDir(), name)
	for file, text := range map[string]string{
		".skillshare-owner":  "https://example.test/demo\ndemo",
		".skillshare-digest": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	} {
		if err := os.MkdirAll(filepath.Join(dir, "content"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if preview := call("GET", "/api/plugins/copies", ""); len(preview["removed"].([]any)) != 1 {
		t.Fatalf("preview: %v", preview)
	}
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".pi"), 0755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(project, ".pi", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"packages":[{"source":"../`+name+`/content","autoload":false}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ConfigPath(), []byte("source: "+source+"\ntargets: {}\nprojects:\n  "+project+":\n    targets: [pi]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadConfig(); err != nil {
		t.Fatal(err)
	}
	if preview := call("GET", "/api/plugins/copies", ""); len(preview["removed"].([]any)) != 0 {
		t.Fatalf("a listed project uses the copy: %v", preview)
	}
	if err := os.Remove(settings); err != nil {
		t.Fatal(err)
	}
	// Without the names of a preview, nothing moves.
	for _, body := range []string{`{}`, `{"names":[]}`} {
		r := httptest.NewRequest("POST", "http://127.0.0.1/api/plugins/copies/prune", strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handler.ServeHTTP(w, r)
		if _, err := os.Stat(dir); err != nil || w.Code != 400 {
			t.Fatalf("prune with %s: %d %v", body, w.Code, err)
		}
	}
	call("POST", "/api/plugins/copies/prune", `{"names":["`+name+`"]}`)
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("copy stayed: %v", err)
	}
	items := call("GET", "/api/trash", "")["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["plugin"] != "demo" {
		t.Fatalf("trash: %v", items)
	}
	trashed := items[0].(map[string]any)["name"].(string)
	call("POST", "/api/trash/"+strings.ReplaceAll(trashed, "/", "%2F")+"/restore?kind=skill", "")
	if _, err := os.Stat(filepath.Join(dir, ".skillshare-owner")); err != nil {
		t.Fatal(err)
	}
	if list, _ := os.ReadDir(source); len(list) != 0 {
		t.Fatalf("restore wrote to the skills source: %v", list)
	}
}
