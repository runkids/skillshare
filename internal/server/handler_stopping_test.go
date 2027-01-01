package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

// Every kind of item an update of everything left out while the dashboard
// stops is reported, and none is touched.
func TestUpdate_StoppingLeavesEveryItem(t *testing.T) {
	setup := func(t *testing.T) *Server {
		s, src := newTestServer(t)
		addTrackedRepo(t, src, "_team")
		repo := filepath.Join(t.TempDir(), "gone") // a fetch would fail
		writeSizedSkill(t, src, "fromrepo", 10)
		writeSizedSkill(t, src, "fromfolder", 10)
		s.skillsStore.Set("fromrepo", &install.MetadataEntry{Source: "file://" + repo, RepoURL: "file://" + repo, Type: "git", Subdir: "fromrepo"})
		s.skillsStore.Set("fromfolder", &install.MetadataEntry{Source: t.TempDir(), Type: "local"})
		if err := s.skillsStore.Save(src); err != nil {
			t.Fatal(err)
		}
		s.stopping.Store(true)
		return s
	}
	check := func(t *testing.T, results []updateResultItem) {
		t.Helper()
		if len(results) != 3 {
			t.Fatalf("results = %+v, want one per item", results)
		}
		for _, item := range results {
			if item.Action != "error" || !strings.HasPrefix(item.Message, "not attempted: ") {
				t.Errorf("%s: %s %q, want not attempted", item.Name, item.Action, item.Message)
			}
		}
	}
	t.Run("update", func(t *testing.T) { check(t, setup(t).updateAll(true, true, false)) })
	t.Run("stream", func(t *testing.T) {
		s := setup(t)
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/update/stream?force=true&skipAudit=true", nil))
		_, data, ok := strings.Cut(rr.Body.String(), "event: done\ndata: ")
		var done struct {
			Results []updateResultItem `json:"results"`
		}
		if !ok || json.Unmarshal([]byte(strings.TrimSpace(data)), &done) != nil {
			t.Fatalf("no result in the stream: %s", rr.Body.String())
		}
		check(t, done.Results)
	})
	t.Run("agent stream", func(t *testing.T) {
		s := setup(t)
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/update/stream?kind=agent&names=helper", nil))
		if body := rr.Body.String(); !strings.Contains(body, `"message":"not attempted: `) || !strings.Contains(body, `"kind":"agent"`) {
			t.Errorf("stream = %s, want the agent not attempted", body)
		}
	})
}

// The server can start to stop while the shared fetch runs.
func TestSkillBatch_StopsAfterTheFetch(t *testing.T) {
	s, src := newTestServer(t)
	_, source := gitSkillRepo(t)
	writeSizedSkill(t, src, "demo", 10)
	before, err := os.ReadFile(filepath.Join(src, "demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	s.skillsStore.Set("demo", &install.MetadataEntry{Source: source, RepoURL: source, Type: "git", Subdir: "demo"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	batch := s.newSkillBatch([]string{"demo"}, true, true, false, nil)
	s.stopping.Store(true)

	batch.updateRepo(source, "")

	if got := batch.done["demo"]; got.Action != "error" || !strings.HasPrefix(got.Message, "not attempted: ") {
		t.Errorf("result = %+v, want not attempted", got)
	}
	if after, _ := os.ReadFile(filepath.Join(src, "demo", "SKILL.md")); string(after) != string(before) {
		t.Error("the skill was replaced while the server was stopping")
	}
}
