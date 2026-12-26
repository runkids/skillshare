package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Issue 1478: the list ran the same Git commands for every skill and agent of a
// tracked repo.
func TestHandleListSkills_ReadsEachTrackedRepoOnce(t *testing.T) {
	s, source := newTestServer(t)
	heads := map[string]string{}
	for kind, root := range map[string]string{"skill": source, "agent": s.agentsSource()} {
		repo := filepath.Join(root, "_team")
		for _, name := range []string{"a", "b", "c"} {
			file := filepath.Join(repo, name, "SKILL.md")
			if kind == "agent" {
				file = filepath.Join(repo, name+".md")
			}
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("---\nname: "+name+"\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		testutil.RunGit(t, repo, "init")
		testutil.ConfigureGitUser(t, repo)
		testutil.RunGit(t, repo, "checkout", "-b", "work")
		testutil.RunGit(t, repo, "remote", "add", "origin", "https://example.com/"+kind+".git")
		testutil.RunGit(t, repo, "add", "-A")
		testutil.RunGit(t, repo, "commit", "-m", kind)
		heads[kind] = strings.TrimSpace(testutil.RunGit(t, repo, "rev-parse", "HEAD"))
	}

	trace := filepath.Join(t.TempDir(), "trace")
	t.Setenv("GIT_TRACE", trace)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/resources", nil))
	t.Setenv("GIT_TRACE", "")

	var body struct{ Resources []skillItem }
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || len(body.Resources) != 6 {
		t.Fatalf("%d resources (%v): %s", len(body.Resources), err, rr.Body)
	}
	for _, item := range body.Resources {
		if item.Branch != "work" {
			t.Errorf("%s %s: branch = %q, want work", item.Kind, item.RelPath, item.Branch)
		}
		if item.Kind == "agent" && (item.RepoURL != "https://example.com/agent.git" || item.Version != heads["agent"]) {
			t.Errorf("agent %s: url %q, version %q", item.RelPath, item.RepoURL, item.Version)
		}
	}
	data, _ := os.ReadFile(trace)
	for command, want := range map[string]int{"rev-parse --abbrev-ref HEAD": 2, "remote get-url origin": 1, "git rev-parse HEAD": 1} {
		if got := strings.Count(string(data), command); got != want {
			t.Errorf("%q ran %d times, want %d", command, got, want)
		}
	}
}
