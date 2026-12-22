package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

// A skill the source gains after an install is reported, with what install
// takes to add it; the plain check and the stream agree.
func TestHandleCheck_ReportsSkillsAddedUpstream(t *testing.T) {
	s, src := newTestServer(t)
	repo := t.TempDir()
	initGitRepo(t, repo)
	for _, name := range []string{"alpha", "beta"} {
		if err := os.MkdirAll(filepath.Join(repo, "skills", name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "skills", name, "SKILL.md"), []byte("---\nname: "+name+"\n---\n# "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "seed")
	source, err := install.ParseSource("file://" + repo + "//skills/alpha")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := install.Install(source, filepath.Join(src, "alpha"), install.InstallOptions{SourceDir: src, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	s.reloadSkillsStore()

	check := func() []newSkillResult {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/check", nil))
		return decodeCheckPayload(t, rr.Body.String()).NewSkills
	}
	if got := check(); got == nil || len(got) != 0 {
		t.Fatalf("new_skills with nothing added = %#v, want []", got)
	}

	if err := os.MkdirAll(filepath.Join(repo, "skills", "gamma"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "skills", "gamma", "SKILL.md"), []byte("---\nname: gamma\n---\n# gamma\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "add gamma")

	got := check()
	if len(got) != 1 || got[0].Name != "gamma" || got[0].Path != "skills/gamma" || !strings.HasSuffix(got[0].Source, repo) {
		t.Fatalf("new_skills = %+v, want gamma at skills/gamma from %s", got, repo)
	}

	rr := httptest.NewRecorder()
	s.handleCheckStream(rr, httptest.NewRequest(http.MethodGet, "/api/check/stream", nil))
	blocks := strings.Split(strings.TrimSpace(rr.Body.String()), "\n\n")
	_, done, ok := strings.Cut(blocks[len(blocks)-1], "event: done\ndata: ")
	if !ok {
		t.Fatalf("last event = %q, want done", blocks[len(blocks)-1])
	}
	if streamed := decodeCheckPayload(t, done, "agents").NewSkills; len(streamed) != 1 || streamed[0] != got[0] {
		t.Errorf("stream new_skills = %+v, want %+v", streamed, got)
	}
}
