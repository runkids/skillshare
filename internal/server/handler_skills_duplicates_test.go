package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/install"
)

func TestHandleListSkills_Duplicates(t *testing.T) {
	s, src := newTestServer(t)
	s.skillsStore = install.NewMetadataStore()
	for _, rel := range []string{"tdd", "matt-pocock/tdd"} {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		// The copies differ, so the dashboard marks them before the user picks one.
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte("# "+rel), 0o644); err != nil {
			t.Fatal(err)
		}
		s.skillsStore.Set(rel, &install.MetadataEntry{RepoURL: "https://github.com/mattpocock/skills.git", Subdir: "skills/tdd"})
	}
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/resources?kind=skill", nil))

	var res struct {
		Duplicates []struct {
			Repo   string `json:"repo"`
			Subdir string `json:"subdir"`
			Copies []struct {
				RelPath  string `json:"relPath"`
				FlatName string `json:"flatName"`
			} `json:"copies"`
			Differ bool `json:"differ"`
		} `json:"duplicates"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil || rr.Code != http.StatusOK {
		t.Fatalf("%d %v: %s", rr.Code, err, rr.Body.String())
	}
	if len(res.Duplicates) != 1 || res.Duplicates[0].Repo != "github.com/mattpocock/skills" ||
		len(res.Duplicates[0].Copies) != 2 || res.Duplicates[0].Copies[0].FlatName != "matt-pocock__tdd" ||
		!res.Duplicates[0].Differ {
		t.Errorf("duplicates = %+v, want one set of differing copies keeping matt-pocock__tdd first", res.Duplicates)
	}
}

func TestHandleGetSkillFile_PrefersExactFlatName(t *testing.T) {
	s, src := newTestServer(t)
	for rel, body := range map[string]string{"tdd": "top", "matt-pocock/tdd": "nested"} {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/resources/tdd/files/SKILL.md", nil))

	var res struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode %q: %v", rr.Body.String(), err)
	}
	if res.Content != "top" {
		t.Fatalf("content = %q, want the top-level copy's", res.Content)
	}
}

// A top-level skill and a copy of it in a folder share a name; the copy inside
// "matt-pocock" sorts first, so a lookup that takes the first base-name match
// edits the wrong one.
func TestSkillLookups_PreferExactFlatName(t *testing.T) {
	s, src := newTestServer(t)
	for _, rel := range []string{"tdd", "matt-pocock/tdd"} {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte("# tdd"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	editable, _, err := s.resolveEditableSkillPath(src, "", "tdd", "skill")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(src, "tdd", "SKILL.md"); editable != want {
		t.Errorf("editable path = %q, want %q", editable, want)
	}
	if got := s.findMetadataEntry("tdd", "skill", src, ""); got == nil || got.RelPath != "tdd" {
		t.Errorf("metadata lookup = %+v, want relPath tdd", got)
	}
}

// The Skills page groups loose installs by repository; an https and an ssh install of one repo share a key.
func TestHandleListSkills_RepoKeyJoinsCloneURLs(t *testing.T) {
	s, src := newTestServer(t)
	s.skillsStore = install.NewMetadataStore()
	urls := map[string]string{"tdd": "https://github.com/mattpocock/skills.git", "matt-pocock/tdd": "git@github.com:mattpocock/skills.git"}
	for rel, url := range urls {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte("# tdd"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.skillsStore.Set(rel, &install.MetadataEntry{RepoURL: url, Subdir: "skills/tdd"})
	}
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/resources?kind=skill", nil))
	var res struct {
		Resources []struct {
			RelPath string `json:"relPath"`
			RepoKey string `json:"repoKey"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Resources {
		if r.RepoKey != "github.com/mattpocock/skills" {
			t.Errorf("%s repoKey = %q", r.RelPath, r.RepoKey)
		}
	}
	if len(res.Resources) != 2 {
		t.Errorf("got %d resources, want 2", len(res.Resources))
	}
}
