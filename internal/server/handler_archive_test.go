package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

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

func TestArchiveSourceEdits(t *testing.T) {
	payload := testutil.ZIP(t, map[string]string{"brief/SKILL.md": "# brief", "other/SKILL.md": "# other"})
	url := testutil.ServeZIP(t, &payload)
	archive := url + "/pack.zip#skill=brief"
	repo := t.TempDir()
	initGitRepo(t, repo)
	addSkill(t, repo, "brief")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "fixture")
	gitSource := "file://" + repo + "//brief"
	for _, tc := range []struct {
		name, from, to string
		project        bool
	}{
		{"same", archive, archive, false},
		{"zip-url", archive, url + "/new.zip#skill=brief", false},
		{"zip-member", archive, url + "/pack.zip#skill=other", true},
		{"zip-git", archive, gitSource, false},
		{"zip-local", archive, repo + "/brief", false},
		{"git-zip", gitSource, archive, false},
		{"local-zip", repo + "/brief", archive, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, src := newUpdateFollowServer(t, tc.project, false)
			addSkill(t, src, "pack")
			dir := filepath.Join(src, "pack")
			parsed, err := install.ParseSource(tc.from)
			if err != nil {
				t.Fatal(err)
			}
			e := s.skillsStore.SetFromSource("pack", parsed)
			e.InstalledAt = time.Unix(100, 0).UTC()
			if parsed.IsGit() {
				e.Version, e.Commit, e.TreeHash, e.Branch = "abcdef0", "abcdef0123456789abcdef0123456789abcdef0123", "old-tree", "main"
			}
			if parsed.Type == install.SourceTypeLocalPath {
				e.Layout = install.LayoutDirectory
			}
			if parsed.Type == install.SourceTypeArchive {
				if e.ArchiveSHA256, err = install.ArchiveHash(archive); err != nil {
					t.Fatal(err)
				}
			}
			if err := e.ComputeEntryHashes(dir); err != nil {
				t.Fatal(err)
			}
			before := *e
			if err := s.skillsStore.Save(src); err != nil {
				t.Fatal(err)
			}
			if tc.name == "zip-local" {
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Mine"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			beforeContent, _ := os.ReadFile(filepath.Join(dir, "SKILL.md"))
			body, _ := json.Marshal(patchSourceRequest{Source: tc.to})
			rr := httptest.NewRecorder()
			s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/pack/source", bytes.NewReader(body)))
			entry := install.LoadMetadataOrNew(src).Get("pack")
			if tc.name == "zip-local" {
				afterContent, _ := os.ReadFile(filepath.Join(dir, "SKILL.md"))
				if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "new folder outside this installation") || !strings.Contains(rr.Body.String(), "same --name, --into if grouped, and --force") {
					t.Fatalf("ZIP-to-local refusal/guidance: %d %s", rr.Code, rr.Body)
				}
				if !bytes.Equal(beforeContent, afterContent) || !reflect.DeepEqual(entry, &before) {
					t.Fatal("refused source edit changed installed state")
				}
				return
			}
			if rr.Code != http.StatusOK {
				t.Fatalf("patch: %d %s", rr.Code, rr.Body)
			}
			if tc.name == "same" {
				if !reflect.DeepEqual(entry, &before) {
					t.Fatalf("identical edit changed provenance: %+v", entry)
				}
				return
			}
			target, err := install.ParseSource(tc.to)
			if err != nil {
				t.Fatal(err)
			}
			wantRepo := ""
			if target.IsGit() {
				wantRepo = target.CloneURL
			}
			if entry.Source != tc.to || entry.Type != target.MetaType() || entry.RepoURL != wantRepo || entry.Subdir != target.Subdir || entry.ArchiveSHA256 != "" || entry.Version != "" || entry.TreeHash != "" || entry.Commit != target.Commit || entry.Branch != target.Branch || entry.Layout != "" {
				t.Fatalf("source edit retained incompatible provenance: %+v", entry)
			}
			if !entry.InstalledAt.Equal(before.InstalledAt) || !reflect.DeepEqual(entry.FileHashes, before.FileHashes) {
				t.Fatal("source edit reset installed baseline")
			}
		})
	}
}

func TestArchiveSourceEditRejectsAgent(t *testing.T) {
	s, _ := newTestServer(t)
	src := s.agentsSource()
	addAgent(t, src, "helper.md")
	addAgentMeta(t, src, "helper.md", "https://github.com/team/repo/helper.md")
	s.agentsStore = install.LoadMetadataOrNew(src)
	before, err := os.ReadFile(filepath.Join(src, install.MetadataFileName))
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/helper/source?kind=agent", strings.NewReader(`{"source":"https://host/pack.zip"}`)))
	if after, _ := os.ReadFile(filepath.Join(src, install.MetadataFileName)); rr.Code != http.StatusBadRequest || !bytes.Equal(before, after) {
		t.Fatalf("agent ZIP source: %d %s; metadata changed: %v", rr.Code, rr.Body, !bytes.Equal(before, after))
	}
}
