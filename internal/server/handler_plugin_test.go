package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/plugin"
)

func TestPluginAPIRequiresPreviewAndLocalOrigin(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	for _, body := range []string{`{"request":{"action":"sync"}}`, `{"request":{"action":"sync"},"unknown":true}`} {
		w := httptest.NewRecorder()
		s.handlePluginApply(w, httptest.NewRequest(http.MethodPost, "/api/plugins/apply", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
	}
	r := httptest.NewRequest(http.MethodPost, "http://attacker.example/api/plugins/apply", strings.NewReader(`{}`))
	r.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	s.requireLocalPlugin(s.handlePluginApply)(w, r)
	if w.Code != 403 {
		t.Fatalf("rebind accepted: %d", w.Code)
	}
}

// The Plugins page links to the config file that holds plugins:, as MCP and Hooks do.
func TestPluginListNamesItsConfigFile(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginList(w, httptest.NewRequest(http.MethodGet, "/api/plugins?hosts=false", nil))
	var inventory struct {
		ConfigPath string `json:"configPath"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &inventory) != nil {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if inventory.ConfigPath != s.configPath() {
		t.Fatalf("configPath = %q, want %q", inventory.ConfigPath, s.configPath())
	}
}

// The Plugins page draws its Agents from targetDefinitions, so a target that is another
// config directory of an Agent has to be one of them.
func TestPluginListIncludesAnAccountOfAnAgent(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	s.cfg.Targets = map[string]config.TargetConfig{"claude-work": {Agent: "claude", ConfigDir: t.TempDir()}}
	w := httptest.NewRecorder()
	s.handlePluginList(w, httptest.NewRequest(http.MethodGet, "/api/plugins?hosts=false", nil))
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	type definition struct {
		Target string `json:"target"`
		Label  string `json:"label"`
	}
	var inventory struct {
		TargetDefinitions []definition `json:"targetDefinitions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &inventory); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(inventory.TargetDefinitions, func(d definition) bool { return d.Target == "claude-work" }) {
		t.Fatalf("the account is missing: %+v", inventory.TargetDefinitions)
	}
}

// A source that cannot be reached answers with a key the dashboard translates, not git's output.
func TestPluginDiscoverNamesANetworkFailure(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginDiscover(w, httptest.NewRequest(http.MethodPost, "/api/plugins/discover", strings.NewReader(`{"name":"demo","source":"https://127.0.0.1:1/demo.git"}`)))
	var body struct {
		Code string `json:"error_code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 400 || body.Code != "plugins.error.network" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

// A slow source must not hold the config lock: every other API request reloads config
// under it, so the dashboard would hang until the check finished.
func TestPluginDiscoverDoesNotHoldTheConfigLock(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		body := `{"source":"https://` + listener.Addr().String() + `/demo.git"}`
		r := httptest.NewRequest(http.MethodPost, "/api/plugins/discover", strings.NewReader(body)).WithContext(ctx)
		s.handlePluginDiscover(httptest.NewRecorder(), r)
	}()
	defer func() { cancel(); <-done }()
	select {
	case conn := <-accepted:
		defer conn.Close()
	case <-time.After(10 * time.Second):
		t.Fatal("discover never reached the source")
	}
	if !s.mu.TryLock() {
		t.Fatal("a discover still reaching its source holds the config lock")
	}
	s.mu.Unlock()
}

// Only one plugin change runs at a time; a batch update that cannot start says so before streaming.
func TestPluginUpdateStreamRefusesWhilePluginsAreLocked(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	unlock, err := s.pluginService().Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	w := httptest.NewRecorder()
	s.handlePluginUpdateStream(w, httptest.NewRequest(http.MethodPost, "/api/plugins/update/stream", strings.NewReader(`{"items":[{"name":"demo","targets":["claude"]}]}`)))
	if w.Code != http.StatusConflict {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

// Each plugin ends with its own result, so one that fails leaves the others to run.
func TestPluginUpdateStreamReportsEachPluginThenDone(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginUpdateStream(w, httptest.NewRequest(http.MethodPost, "/api/plugins/update/stream", strings.NewReader(`{"items":[{"name":"gone","targets":[]},{"name":"other","targets":[]}]}`)))
	body := w.Body.String()
	if strings.Count(body, "event: result") != 2 || !strings.Contains(body, `not found`) || !strings.HasSuffix(strings.TrimSpace(body), `data: {"failure":""}`) {
		t.Fatalf("stream:\n%s", body)
	}
}

// hosts=false returns declarations even before any machine-local native binding
// exists; it never claims that another host's imported plugin is installed here.
func TestPluginListIncludesUnboundNativeImport(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	service := s.pluginService()
	if err := os.WriteFile(service.ConfigPath, []byte("plugins:\n  version: 2\n  packages:\n    router:\n      bindings:\n        omp: {imported: true}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handlePluginList(w, httptest.NewRequest(http.MethodGet, "/api/plugins?hosts=false", nil))
	var result plugin.Inventory
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	b := result.Packages["router"].Bindings["omp"]
	if !b.Imported || b.ID != "" || len(result.Hosts) != 0 {
		t.Fatalf("foreign native binding: %+v", result)
	}
}

// The check stream sends each plugin's plan on its own, then says it is done.
func TestPluginCheckStreamSendsEachPlugin(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	service := s.pluginService()
	if err := os.WriteFile(service.ConfigPath, []byte("plugins:\n  version: 2\n  packages:\n    one:\n      bindings:\n        omp: {imported: true}\n    two:\n      bindings:\n        omp: {imported: true}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handlePluginCheckStream(w, httptest.NewRequest(http.MethodGet, "/api/plugins/check/stream", nil))
	var names []string
	for block := range strings.SplitSeq(w.Body.String(), "\n\n") {
		event, data, ok := strings.Cut(strings.TrimPrefix(block, "event: "), "\ndata: ")
		if !ok || event != "plan" {
			continue
		}
		var got struct {
			Name string       `json:"name"`
			Plan *plugin.Plan `json:"plan"`
		}
		if err := json.Unmarshal([]byte(data), &got); err != nil || got.Plan == nil || len(got.Plan.Changes) != 1 {
			t.Fatalf("plan event %q: %v", data, err)
		}
		names = append(names, got.Name)
	}
	if slices.Sort(names); !slices.Equal(names, []string{"one", "two"}) || !strings.HasSuffix(w.Body.String(), "event: done\ndata: {\"failure\":\"\"}\n\n") {
		t.Fatalf("stream %v: %s", names, w.Body.String())
	}
}

// The hosts stream sends each Agent on its own, then the whole inventory.
// The streamed inventory replaces the listed one on the page, so it links the same config file.
func TestPluginHostsStreamInventoryNamesTheConfigFile(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginHostsStream(w, httptest.NewRequest(http.MethodGet, "/api/plugins/hosts/stream", nil))
	_, last, _ := strings.Cut(w.Body.String(), "event: done\ndata: ")
	var done struct {
		Inventory struct {
			ConfigPath string `json:"configPath"`
		} `json:"inventory"`
	}
	if err := json.Unmarshal([]byte(last), &done); err != nil || done.Inventory.ConfigPath != s.configPath() {
		t.Fatalf("configPath = %q, want %q (%v)", done.Inventory.ConfigPath, s.configPath(), err)
	}
}

func TestPluginHostsStreamSendsEachAgentThenTheInventory(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginHostsStream(w, httptest.NewRequest(http.MethodGet, "/api/plugins/hosts/stream", nil))
	hosts := strings.Count(w.Body.String(), "event: host\n")
	_, last, _ := strings.Cut(w.Body.String(), "event: done\ndata: ")
	var done struct {
		Inventory plugin.Inventory `json:"inventory"`
	}
	if err := json.Unmarshal([]byte(last), &done); err != nil || hosts == 0 || hosts != len(done.Inventory.Hosts) {
		t.Fatalf("%d host events, done %q: %v", hosts, last, err)
	}
}

func TestPluginPreviewPreservesLocalizedError(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	w := httptest.NewRecorder()
	s.handlePluginPreview(w, httptest.NewRequest(http.MethodPost, "/api/plugins/preview", strings.NewReader(`{"request":{"action":"import","from":"omp","plugin":"npm-package"}}`)))
	var body struct {
		Code string `json:"error_code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 400 || body.Code != "plugins.error.ompPackageImport" {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
}

func TestPluginReleaseRequestBoundary(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	for _, tc := range []struct {
		handler    http.HandlerFunc
		body, want string
	}{
		{s.handlePluginDiscover, `{"source":"owner/repo","track":"release","tagPrefix":"","sourceRef":"main"}`, "--source-ref"},
		{s.handlePluginDiscover, `{"source":"owner/repo","tagPrefix":""}`, "--tag-prefix"},
		{s.handlePluginDiscover, `{"source":"owner/repo","releaseTag":"v1.0.0"}`, "invalid plugin request"},
		{s.handlePluginPreview, `{"request":{"action":"add","source":"owner/repo","track":"release","tagPrefix":"codex-v","sourceRef":"main"}}`, "--source-ref"},
		{s.handlePluginPreview, `{"request":{"action":"add","source":"owner/repo","releaseTag":"v1.0.0"}}`, "invalid plugin request"},
		{s.handlePluginApply, `{"request":{"action":"update","name":"demo","track":"release","tagPrefix":""}}`, "preview before applying"},
		{s.handlePluginApply, `{"request":{"action":"update","name":"demo","releaseTag":"v1.0.0"}}`, "invalid plugin request"},
	} {
		w := httptest.NewRecorder()
		tc.handler(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body)))
		if w.Code != 400 || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%s: %d %s", tc.body, w.Code, w.Body.String())
		}
	}
}

func TestPluginReleaseInventoryPreservesBarePrefix(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	const cfg = `plugins:
  version: 2
  packages:
    demo:
      bindings:
        codex:
          source: owner/repo
          plugin: demo
          track: release
          tag_prefix: ""
`
	if err := os.WriteFile(s.configPath(), []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handlePluginList(w, httptest.NewRequest(http.MethodGet, "/api/plugins?hosts=false", nil))
	var inventory plugin.Inventory
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &inventory) != nil {
		t.Fatalf("%d: %s", w.Code, w.Body.String())
	}
	b := inventory.Packages["demo"].Bindings["codex"]
	if b.Track != "release" || b.TagPrefix == nil || *b.TagPrefix != "" || b.ReleaseTag != "" {
		t.Fatal(w.Body.String())
	}
}
