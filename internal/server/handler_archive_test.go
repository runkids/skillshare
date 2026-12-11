package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestArchiveDashboardRoundTrip(t *testing.T) {
	payload := testutil.ZIP(t, map[string]string{"brief/SKILL.md": "# Brief"})
	body, _ := json.Marshal(map[string]string{"source": testutil.ServeZIP(t, &payload) + "/pack.zip"})
	s, _ := newUpdateFollowServer(t, false, false)
	for _, endpoint := range []string{"discover", "install"} {
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/"+endpoint, bytes.NewReader(body)))
		var response struct{ Skills []struct{ Name, Path string } }
		_ = json.Unmarshal(rr.Body.Bytes(), &response)
		if rr.Code != http.StatusOK || endpoint == "discover" && (len(response.Skills) != 1 || response.Skills[0].Path != "brief") {
			t.Fatalf("%s: %d %s", endpoint, rr.Code, rr.Body)
		}
	}
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/update", strings.NewReader(`{"name":"pack"}`)))
	if results := updateResults(t, rr, false); len(results) != 1 || results[0].Name != "pack" || results[0].Action != "up-to-date" {
		t.Fatalf("no-op response = %+v (%s)", results, rr.Body)
	}
}

// PATCH sends ZIP source changes in either direction through
// MetadataEntry.SetSource, which TestMetadataEntry_SetSource covers field by field.
func TestArchiveSourceEdits(t *testing.T) {
	const zip, git = "https://host/pack.zip#skill=brief", "https://github.com/team/repo/brief"
	for _, tc := range []struct{ from, to string }{{zip, git}, {git, zip}} {
		s, src := newTestServer(t)
		addSkill(t, src, "pack")
		from, err := install.ParseSource(tc.from)
		if err != nil {
			t.Fatal(err)
		}
		s.skillsStore = install.NewMetadataStore()
		e := s.skillsStore.SetFromSource("pack", from)
		e.Version, e.ArchiveSHA256 = "abcdef0", "old-digest"
		if err := s.skillsStore.Save(src); err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(patchSourceRequest{Source: tc.to})
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/pack/source", bytes.NewReader(body)))
		to, _ := install.ParseSource(tc.to)
		entry := install.LoadMetadataOrNew(src).Get("pack")
		if rr.Code != http.StatusOK || entry.Source != tc.to || entry.Type != to.MetaType() || entry.Version != "" || entry.ArchiveSHA256 != "" {
			t.Errorf("%s -> %s: %d %s; entry %+v", tc.from, tc.to, rr.Code, rr.Body, entry)
		}
	}
}

// A refused source edit answers 400 before any metadata changes.
func TestArchiveSourceEditRefusals(t *testing.T) {
	const zip = "https://host/pack.zip#skill=brief"
	s, src := newTestServer(t)
	agents := s.agentsSource()
	addSkill(t, src, "pack")
	addSkill(t, src, "_team-repo/skill-a")
	initGitRepo(t, filepath.Join(src, "_team-repo"))
	addAgent(t, agents, "helper.md")
	addAgentMeta(t, agents, "helper.md", "https://github.com/team/repo/helper.md")
	s.agentsStore = install.LoadMetadataOrNew(agents)
	s.skillsStore = install.NewMetadataStore()
	archive, err := install.ParseSource(zip)
	if err != nil {
		t.Fatal(err)
	}
	s.skillsStore.SetFromSource("pack", archive)
	s.skillsStore.Set("_team-repo/skill-a", &install.MetadataEntry{Source: "https://github.com/old/repo/skill-a", RepoURL: "https://github.com/old/repo.git", Tracked: true})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	metadata := func() []byte {
		skills, _ := os.ReadFile(filepath.Join(src, install.MetadataFileName))
		agentMeta, _ := os.ReadFile(filepath.Join(agents, install.MetadataFileName))
		return append(skills, agentMeta...)
	}
	before := metadata()
	for _, tc := range []struct{ name, path, to, want string }{
		{"ZIP to local", "/api/resources/pack/source", t.TempDir(), "new folder outside this installation"},
		{"agent", "/api/resources/helper/source?kind=agent", zip, "skills only"},
		{"tracked checkout", "/api/resources/_team-repo__skill-a/source", zip, "without Git tracking"},
		{"query URL", "/api/resources/pack/source", "https://host/pack.zip?token=secret#skill=brief", "query"},
	} {
		body, _ := json.Marshal(patchSourceRequest{Source: tc.to})
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, tc.path, bytes.NewReader(body)))
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), tc.want) || !bytes.Equal(metadata(), before) {
			t.Errorf("%s: %d %s; metadata changed: %v", tc.name, rr.Code, rr.Body, !bytes.Equal(metadata(), before))
		}
	}
}
