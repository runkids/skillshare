package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
)

func projectLockRequest(s *Server, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host, r.RemoteAddr = "127.0.0.1:19420", "127.0.0.1:1234"
	r.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, r)
	return rr
}

func holdProjectLock(t *testing.T, root string) (release func()) {
	t.Helper()
	release, err := projects.LockConfig(context.Background(), config.ProjectConfigPath(root))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(release)
	return release
}

// Every request that changes install records refuses while a command changes
// the project; reads and previews answer.
func TestProjectLock_RequestsThatChangeRecords(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 20 * time.Millisecond
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, root := newProjectTargetServer(t, nil)
	holdProjectLock(t, root)
	const busy = "still changing this project"
	const code = `"error_code":"project_busy"`

	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/api/config", `{"raw":"targets: []"}`},
		{"PATCH", "/api/resources/alpha/source", `{"source":"acme/repo"}`},
		{"PATCH", "/api/resources/alpha/targets", `{}`},
		{"DELETE", "/api/resources/alpha", ""},
		{"POST", "/api/resources/batch/move", `{"names":["alpha"],"dest":"grp"}`},
		{"POST", "/api/install", `{}`},
		{"POST", "/api/install/batch", `{}`},
		{"POST", "/api/install/from-config", ""},
		{"POST", "/api/uninstall/batch", `{}`},
		{"POST", "/api/source-links", `{}`},
		{"DELETE", "/api/source-links/box", ""},
		{"POST", "/api/update", `{"all":true}`},
		{"DELETE", "/api/repos/_team", ""},
		{"POST", "/api/trash/alpha/restore", ""},
		{"POST", "/api/audit/accept", `{}`},
		{"POST", "/api/bundles/apply", `{}`},
		{"POST", "/api/bundles/kit/update", `{}`},
		{"POST", "/api/bundles/kit/remove", `{}`},
	} {
		if rr := projectLockRequest(s, tc.method, tc.path, tc.body); rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), busy) || !strings.Contains(rr.Body.String(), code) {
			t.Errorf("%s %s = %d %s, want 409", tc.method, tc.path, rr.Code, rr.Body)
		}
	}
	// A browser reads the reason only from an event.
	if rr := projectLockRequest(s, "GET", "/api/update/stream", ""); !strings.Contains(rr.Body.String(), "event: error") || !strings.Contains(rr.Body.String(), busy) {
		t.Errorf("update stream = %s, want an error event", rr.Body)
	}

	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/resources", ""},
		{"POST", "/api/resources/batch/move", `{"names":["alpha"],"dest":"grp","dryRun":true}`},
		{"POST", "/api/bundles/kit/remove", `{"dryRun":true}`},
	} {
		if rr := projectLockRequest(s, tc.method, tc.path, tc.body); strings.Contains(rr.Body.String(), busy) {
			t.Errorf("%s %s %s took the lock", tc.method, tc.path, tc.body)
		}
	}
}

// What another command saved while the request waited is not written over.
func TestProjectLock_ReloadsAfterWaiting(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, root := newProjectTargetServer(t, nil)
	source := filepath.Join(root, ".skillshare", "skills")
	addSkill(t, source, "alpha")
	path := config.ProjectConfigPath(root)
	writeConfig := func(names ...string) {
		t.Helper()
		raw := "targets: []\nskills:\n"
		for _, name := range names {
			raw += "  - name: " + name + "\n    source: acme/" + name + "\n"
		}
		if err := os.WriteFile(path, []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeConfig("alpha")
	release := holdProjectLock(t, root)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- projectLockRequest(s, "DELETE", "/api/resources/alpha", "") }()
	select {
	case rr := <-done:
		t.Fatalf("did not wait: %d %s", rr.Code, rr.Body)
	case <-time.After(200 * time.Millisecond):
	}
	addSkill(t, source, "beta")
	writeConfig("alpha", "beta")
	release()

	if rr := <-done; rr.Code != http.StatusOK {
		t.Fatalf("uninstall = %d %s", rr.Code, rr.Body)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg := string(raw); !strings.Contains(cfg, "beta") || strings.Contains(cfg, "alpha") {
		t.Errorf("config = %s, want beta only", cfg)
	}
}

// A config broken while the request waited is not reported as busy.
func TestProjectLock_BrokenConfigIsNotBusy(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, root := newProjectTargetServer(t, nil)
	if err := os.WriteFile(config.ProjectConfigPath(root), []byte("targets: ["), 0644); err != nil {
		t.Fatal(err)
	}

	if rr := projectLockRequest(s, "POST", "/api/uninstall/batch", `{}`); rr.Code != http.StatusInternalServerError {
		t.Errorf("status = %d %s, want 500", rr.Code, rr.Body)
	}
}

// A long update in the dashboard does not refuse the next change made there,
// and keeps other processes out until both are done.
func TestProjectLock_IsSharedByTheDashboard(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 20 * time.Millisecond
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	s, root := newProjectTargetServer(t, nil)
	addSkill(t, filepath.Join(root, ".skillshare", "skills"), "alpha")
	update, err := s.lockProject(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if rr := projectLockRequest(s, "DELETE", "/api/resources/alpha", ""); rr.Code != http.StatusOK {
		t.Errorf("uninstall during the update = %d %s, want 200", rr.Code, rr.Body)
	}

	free := func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		release, err := projects.LockConfig(ctx, config.ProjectConfigPath(root))
		if err != nil {
			return false
		}
		release()
		return true
	}
	if free() {
		t.Error("another process could change the project during the update")
	}
	update()
	if !free() {
		t.Error("the project stayed locked after the update")
	}
}
