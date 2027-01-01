package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

// newDocsExtraServer serves a docs extra holding index.md and draft.md with
// one merge target, and returns the server, the extra's folder and the target.
func newDocsExtraServer(t *testing.T, target config.ExtraTargetConfig) (*Server, string, string) {
	t.Helper()
	if target.Path == "" {
		target.Path = t.TempDir()
	}
	s, skillsDir := newTestServerWithExtras(t, []config.ExtraConfig{{Name: "docs", Targets: []config.ExtraTargetConfig{target}}}, "")
	docs := filepath.Join(filepath.Dir(skillsDir), "extras", "docs")
	os.WriteFile(filepath.Join(docs, "index.md"), []byte("i"), 0644)
	os.WriteFile(filepath.Join(docs, "draft.md"), []byte("d"), 0644)
	return s, docs, target.Path
}

func serveExtras(s *Server, method, path, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rr
}

func TestHandleExtras_ListsTargetFilterAndFileCount(t *testing.T) {
	s, _, _ := newDocsExtraServer(t, config.ExtraTargetConfig{Exclude: []string{"draft*"}})

	rr := serveExtras(s, http.MethodGet, "/api/extras", "")

	var resp struct {
		Extras []extrasListEntry `json:"extras"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if ti := resp.Extras[0].Targets[0]; ti.FileCount != 1 || len(ti.Exclude) != 1 {
		t.Errorf("target = %+v, want file_count 1 and the exclude pattern", ti)
	}
}

func TestHandleExtrasPreview_NamesTheExcludePattern(t *testing.T) {
	s, _, _ := newDocsExtraServer(t, config.ExtraTargetConfig{})

	rr := serveExtras(s, http.MethodPost, "/api/extras/docs/preview", `{"exclude":["draft*"],"include":["*.md","nope.md"]}`)

	body := rr.Body.String()
	if !strings.Contains(body, `{"file":"draft.md","status":"excluded","reason":"draft*"}`) || !strings.Contains(body, `"unmatched":["nope.md"]`) {
		t.Errorf("unexpected preview: %s", body)
	}
}

func TestHandleExtrasEditTarget_NewPathRemovesOldLinksAndSyncs(t *testing.T) {
	s, _, oldTgt := newDocsExtraServer(t, config.ExtraTargetConfig{})
	serveExtras(s, http.MethodPost, "/api/extras/sync", `{"name":"docs"}`)
	newTgt := t.TempDir()

	rr := serveExtras(s, http.MethodPut, "/api/extras/docs/targets", `{"path":"`+oldTgt+`","target":{"path":"`+newTgt+`"}}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(oldTgt, "index.md")); !os.IsNotExist(err) {
		t.Errorf("old link should be gone, lstat err = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(newTgt, "index.md")); err != nil {
		t.Errorf("new target should be synced: %v", err)
	}
}

func TestHandleExtrasEditTarget_SymlinkDropsFilters(t *testing.T) {
	s, _, tgt := newDocsExtraServer(t, config.ExtraTargetConfig{Include: []string{"index.md"}})

	rr := serveExtras(s, http.MethodPut, "/api/extras/docs/targets", `{"path":"`+tgt+`","target":{"path":"`+tgt+`","mode":"symlink","include":["index.md"]}}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if got := s.cfg.Extras[0].Targets[0]; got.Mode != "symlink" || got.Include != nil {
		t.Errorf("target = %+v, want symlink with no include", got)
	}
}

func TestHandleExtrasEdit_RenameKeepsTheFolder(t *testing.T) {
	s, docs, _ := newDocsExtraServer(t, config.ExtraTargetConfig{})

	rr := serveExtras(s, http.MethodPatch, "/api/extras/docs", `{"name":"notes"}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if got := s.cfg.Extras[0]; got.Name != "notes" || got.Source != docs {
		t.Errorf("extra = %+v, want notes with source %s", got, docs)
	}
}

func TestHandleExtrasEdit_RenameFromAgentsRejected(t *testing.T) {
	s, _ := newTestServerWithExtras(t, []config.ExtraConfig{{Name: "agents", Targets: []config.ExtraTargetConfig{{Path: t.TempDir()}}}}, "")

	rr := serveExtras(s, http.MethodPatch, "/api/extras/agents", `{"name":"helpers"}`)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExtrasEdit_MissingSourceRejected(t *testing.T) {
	s, _, _ := newDocsExtraServer(t, config.ExtraTargetConfig{})

	rr := serveExtras(s, http.MethodPatch, "/api/extras/docs", `{"source":"`+filepath.Join(t.TempDir(), "nope")+`"}`)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExtrasEdit_NewSourceRelinksTargets(t *testing.T) {
	s, _, tgt := newDocsExtraServer(t, config.ExtraTargetConfig{})
	serveExtras(s, http.MethodPost, "/api/extras/sync", `{"name":"docs"}`)
	newSrc := t.TempDir()
	os.WriteFile(filepath.Join(newSrc, "guide.md"), []byte("g"), 0644)

	rr := serveExtras(s, http.MethodPatch, "/api/extras/docs", `{"source":"`+newSrc+`"}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(tgt, "index.md")); !os.IsNotExist(err) {
		t.Errorf("link into the old folder should be gone, lstat err = %v", err)
	}
	if dest, err := os.Readlink(filepath.Join(tgt, "guide.md")); err != nil || !strings.HasPrefix(dest, newSrc) {
		t.Errorf("guide.md should link into the new folder, got %q, %v", dest, err)
	}
}

func TestHandleExtrasEdit_RemovesCopiesMadeInPlaceOfLinks(t *testing.T) {
	t.Cleanup(ssync.SetFileLinksForTest(false))
	newSrc, newTgt := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(newSrc, "guide.md"), []byte("g"), 0644)
	for name, edit := range map[string]func(s *Server, tgt string) *httptest.ResponseRecorder{
		"new source": func(s *Server, _ string) *httptest.ResponseRecorder {
			return serveExtras(s, http.MethodPatch, "/api/extras/docs", `{"source":"`+newSrc+`"}`)
		},
		"new target": func(s *Server, tgt string) *httptest.ResponseRecorder {
			return serveExtras(s, http.MethodPut, "/api/extras/docs/targets", `{"path":"`+tgt+`","target":{"path":"`+newTgt+`"}}`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, _, tgt := newDocsExtraServer(t, config.ExtraTargetConfig{})
			serveExtras(s, http.MethodPost, "/api/extras/sync", `{"name":"docs"}`)
			if _, err := os.Stat(filepath.Join(tgt, "index.md")); err != nil {
				t.Fatal(err)
			}

			if rr := edit(s, tgt); rr.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
			}
			if _, err := os.Lstat(filepath.Join(tgt, "index.md")); !os.IsNotExist(err) {
				t.Errorf("the old copy should be gone, lstat err = %v", err)
			}
		})
	}
}

func TestHandleExtrasMode_SymlinkRejectedWhenTargetHasFilters(t *testing.T) {
	s, _, tgt := newDocsExtraServer(t, config.ExtraTargetConfig{Include: []string{"index.md"}})

	rr := serveExtras(s, http.MethodPatch, "/api/extras/docs/mode", `{"target":"`+tgt+`","mode":"symlink"}`)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExtrasEdit_NewSourceRelinksSymlinkWhoseOldFolderIsGone(t *testing.T) {
	link := filepath.Join(t.TempDir(), "docs")
	s, docs, _ := newDocsExtraServer(t, config.ExtraTargetConfig{Path: link, Mode: "symlink"})
	if err := os.Symlink(docs, link); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(docs)
	newSrc := t.TempDir()

	rr := serveExtras(s, http.MethodPatch, "/api/extras/docs", `{"source":"`+newSrc+`"}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if dest, err := os.Readlink(link); err != nil || dest != newSrc {
		t.Errorf("target should link to the new folder, got %q, %v", dest, err)
	}
}

func TestGlobalRelativePathsRejected(t *testing.T) {
	target := t.TempDir()
	s, _ := newTestServerWithExtras(t, []config.ExtraConfig{
		{Name: "docs", Targets: []config.ExtraTargetConfig{{Path: target}}},
		{Name: "legacy", Source: "src", Targets: []config.ExtraTargetConfig{{Path: "rules"}}},
	}, "")
	old, _ := json.Marshal(target)
	for _, tc := range []struct{ name, method, route, body string }{
		{"skills", "POST", "/api/targets", `{"name":"my-ide","path":"skills"}`},
		{"agents", "POST", "/api/targets", `{"name":"my-ide","path":"~/skills","agentPath":"agents"}`},
		{"create source", "POST", "/api/extras", `{"name":"notes","source":"src","targets":[{"path":"~/notes"}]}`},
		{"create target", "POST", "/api/extras", `{"name":"notes","targets":[{"path":"notes"}]}`},
		{"add target", "POST", "/api/extras/docs/targets", `{"path":"notes"}`},
		{"edit target", "PUT", "/api/extras/docs/targets", `{"path":` + string(old) + `,"target":{"path":"notes"}}`},
		{"edit source", "PATCH", "/api/extras/docs", `{"source":"src"}`},
		{"unchanged target", "PUT", "/api/extras/legacy/targets", `{"path":"rules","target":{"path":"rules","mode":"merge"}}`},
		{"unchanged source", "PATCH", "/api/extras/legacy", `{"source":"src"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := serveExtras(s, tc.method, tc.route, tc.body)
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "absolute") {
				t.Fatalf("got %d %s, want 400 for relative path", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestGlobalExtraCreatesExpandedSource(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(t.TempDir())
	s, _ := newTestServerWithExtras(t, nil, "")
	if rr := serveExtras(s, http.MethodPost, "/api/extras", `{"name":"notes","targets":[{"path":""}]}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("empty target: got %d %s", rr.Code, rr.Body.String())
	}
	rr := serveExtras(s, http.MethodPost, "/api/extras", `{"name":"notes","source":"~/prompts","targets":[{"path":"~/notes"}]}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if info, err := os.Stat(filepath.Join(home, "prompts")); err != nil || !info.IsDir() {
		t.Fatalf("missing source in home directory: %v", err)
	}
	if _, err := os.Stat("~"); !os.IsNotExist(err) {
		t.Fatalf("unexpected literal ~ directory: %v", err)
	}
}

func TestGlobalExtraSourceThroughSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows resolves parent components with filepath.Abs")
	}
	root := t.TempDir()
	dest := filepath.Join(root, "real", "work")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	s, _ := newTestServerWithExtras(t, nil, "")
	body, _ := json.Marshal(config.ExtraConfig{Name: "notes", Source: root + "/link/../notes", Targets: []config.ExtraTargetConfig{{Path: t.TempDir()}}})
	rr := serveExtras(s, http.MethodPost, "/api/extras", string(body))
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if info, err := os.Stat(filepath.Join(root, "real", "notes")); err != nil || !info.IsDir() {
		t.Fatalf("missing source under the physical parent: %v", err)
	}
}
