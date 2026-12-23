//go:build !windows

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Reading the session logs can take a minute. A skill added meanwhile is in the answer,
// or the dashboard would go back from the list it already showed to an older one.
func TestHandleAnalyze_ListsSkillsAddedWhileCounting(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	s, src := newTestServerWithTargets(t, map[string]string{"claude": filepath.Join(home, ".claude", "skills")})
	addSkill(t, src, "first")
	log := filepath.Join(home, ".claude", "projects", "p", "session.jsonl")
	os.MkdirAll(filepath.Dir(log), 0755)
	if err := syscall.Mkfifo(log, 0600); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/analyze", nil))
	}()
	// Opens once the scan has the log open, and holds it there until closed.
	writer, err := os.OpenFile(log, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	addSkill(t, src, "added")
	writer.Close()
	<-done

	if !strings.Contains(rr.Body.String(), `"name":"added"`) {
		t.Fatalf("the added skill is missing: %s", rr.Body.String())
	}
}
