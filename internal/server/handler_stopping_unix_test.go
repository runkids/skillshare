//go:build !windows

package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/install"
)

// Stopping the dashboard during a batch install finishes the current skill,
// saves every record and reports what is left, for skills and agents.
func TestHandleInstallBatch_ServerStops(t *testing.T) {
	for _, kind := range []string{"skill", "agent"} {
		t.Run(kind, func(t *testing.T) {
			s, dest := newTestServer(t)
			src := t.TempDir()
			// The second item's copy waits on the pipe.
			var paths []string
			pipe := filepath.Join(src, "two", "asset")
			if kind == "agent" {
				dest = filepath.Join(t.TempDir(), "agents")
				if err := os.MkdirAll(dest, 0755); err != nil {
					t.Fatal(err)
				}
				s.cfg.AgentsSource, s.agentsStore = dest, install.NewMetadataStore()
				paths = []string{"agents/one.md", "agents/two.md", "agents/three.md"}
				pipe = filepath.Join(src, "agents", "two.md")
				for _, p := range []string{paths[0], paths[2]} {
					writeStoppingFile(t, filepath.Join(src, p))
				}
			} else {
				paths = []string{"one", "two", "three"}
				for _, p := range paths {
					writeStoppingFile(t, filepath.Join(src, p, "SKILL.md"))
				}
			}
			var skills []map[string]string
			for i, name := range []string{"one", "two", "three"} {
				skills = append(skills, map[string]string{"name": name, "path": paths[i]})
			}
			payload, _ := json.Marshal(map[string]any{"source": src, "kind": kind, "skipAudit": true, "skills": skills})

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ready, stopped := make(chan struct{}), make(chan error, 1)
			s.SetOnReady(func() { close(ready) })
			go func() { stopped <- s.StartWithContext(ctx) }()
			<-ready
			if err := syscall.Mkfifo(pipe, 0600); err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				defer close(done)
				s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install/batch", strings.NewReader(string(payload))))
			}()
			var writer *os.File
			for deadline := time.Now().Add(10 * time.Second); writer == nil; time.Sleep(5 * time.Millisecond) {
				select {
				case <-done:
					t.Fatalf("the install ended before the server stopped: %s", rr.Body.String())
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("the second copy never started")
				}
				writer, _ = os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
			}
			cancel()
			if err := <-stopped; err != nil {
				t.Fatal(err)
			}
			writer.Close()
			<-done

			var body struct {
				Results []struct{ Name, Action, Error string }
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || len(body.Results) != 3 {
				t.Fatalf("response = %s, err = %v", rr.Body.String(), err)
			}
			for i, r := range body.Results {
				if left := strings.HasPrefix(r.Error, "not attempted: "); left != (i == 2) || !left && r.Error != "" {
					t.Errorf("%s: action %q, error %q", r.Name, r.Action, r.Error)
				}
			}
			if store := install.LoadMetadataOrNew(dest); !store.Has("one") || !store.Has("two") || store.Has("three") {
				t.Errorf("records = %v, want the two that were copied", store.List())
			}
		})
	}
}

func writeStoppingFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	name := strings.TrimSuffix(filepath.Base(path), ".md")
	if name == "SKILL" {
		name = filepath.Base(filepath.Dir(path))
	}
	if err := os.WriteFile(path, []byte("---\nname: "+name+"\ndescription: d\n---\n# "+name+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
}
