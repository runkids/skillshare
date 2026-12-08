package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func projectExtraRequest(t *testing.T, s *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.ContentLength = int64(len(body))
	s.handler.ServeHTTP(rr, req)
	return rr
}

func projectExtraConfig(t *testing.T, s *Server) string {
	t.Helper()
	b, err := os.ReadFile(s.configPath())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// syncedProjectExtra syncs app@instructions so AGENTS.md in the project is a link.
func syncedProjectExtra(t *testing.T, s *Server, root string) string {
	t.Helper()
	if rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras/sync", `{"name":"app@instructions"}`); rr.Code != http.StatusOK {
		t.Fatalf("sync = %d %s", rr.Code, rr.Body.String())
	}
	link := filepath.Join(root, "AGENTS.md")
	if _, err := os.Readlink(link); err != nil {
		t.Fatalf("AGENTS.md not linked: %v", err)
	}
	return link
}

// Each target of a project extra lists its path relative to the project folder.
func TestProjectExtras_ListGivesRelPath(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)

	rr := projectExtraRequest(t, s, http.MethodGet, "/api/extras", "")

	var resp struct {
		Extras []extrasListEntry `json:"extras"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	got := resp.Extras[0].Targets[0]
	if got.Path != root || got.RelPath != "." {
		t.Fatalf("target = %+v, want path %s and rel_path \".\"", got, root)
	}
}

// A directory extra created without a source gets its own folder and a
// source written into the project's entry.
func TestProjectExtras_CreateDirectoryExtra(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras", `{"name":"app@rules","targets":[{"path":".claude/rules"}]}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	if got := projectExtraConfig(t, s); !strings.Contains(got, "source: projects/app/rules") || !strings.Contains(got, "path: .claude/rules") {
		t.Fatalf("config.yaml:\n%s", got)
	}
	if info, err := os.Stat(filepath.Join(s.cfg.EffectiveExtrasSource(), "projects", "app", "rules")); err != nil || !info.IsDir() {
		t.Fatalf("source folder not created: %v", err)
	}
	if len(s.cfg.EffectiveExtras()) != 2 {
		t.Fatalf("server did not reload: %+v", s.cfg.EffectiveExtras())
	}
}

// A target that leaves the project folder is a 400 naming the folder; an
// absolute path inside it is stored relative.
func TestProjectExtras_TargetPathsAreRelativeToTheFolder(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)

	for _, path := range []string{"../x", filepath.Join(filepath.Dir(root), "elsewhere")} {
		rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras/app@instructions/targets", `{"path":"`+path+`"}`)
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), root) {
			t.Fatalf("target %s = %d %s, want 400 naming the folder", path, rr.Code, rr.Body.String())
		}
	}
	rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras/app@instructions/targets", `{"path":"`+filepath.Join(root, "docs")+`"}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"target":"docs"`) {
		t.Fatalf("add target = %d %s", rr.Code, rr.Body.String())
	}
}

// The mode of the folder target an extra has by default is changed by its
// relative or its absolute path.
func TestProjectExtras_ModeFindsTargetByRelOrAbsolutePath(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)

	for _, target := range []string{".", root} {
		rr := projectExtraRequest(t, s, http.MethodPatch, "/api/extras/app@instructions/mode", `{"target":"`+target+`","mode":"copy"}`)
		if rr.Code != http.StatusOK {
			t.Fatalf("mode by %s = %d %s", target, rr.Code, rr.Body.String())
		}
	}
	if got := projectExtraConfig(t, s); !strings.Contains(got, "mode: copy") {
		t.Fatalf("mode not saved:\n%s", got)
	}
}

// The mode checks a top-level extra gets apply: flatten cannot go with symlink.
func TestProjectExtras_ModeKeepsValidation(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)
	if rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras", `{"name":"app@rules","targets":[{"path":"out"}]}`); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}

	rr := projectExtraRequest(t, s, http.MethodPatch, "/api/extras/app@rules/mode", `{"target":"out","mode":"symlink","flatten":true}`)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("flatten with symlink = %d %s, want 400", rr.Code, rr.Body.String())
	}
}

func TestProjectExtras_RemoveLastTargetRefused(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	rr := projectExtraRequest(t, s, http.MethodDelete, "/api/extras/app@instructions/targets", `{"path":"."}`)

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "remove the extra") {
		t.Fatalf("remove last target = %d %s", rr.Code, rr.Body.String())
	}
}

// Deleting a project extra drops its declaration and leaves the delivered
// file unless the body asks to prune.
func TestProjectExtras_DeleteKeepsFilesUnlessPruned(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		wantLink   bool
	}{{"no body", "", true}, {"prune false", `{"prune":false}`, true}, {"prune", `{"prune":true}`, false}} {
		t.Run(tc.name, func(t *testing.T) {
			s, root := newTestServerWithProjectExtras(t)
			link := syncedProjectExtra(t, s, root)

			rr := projectExtraRequest(t, s, http.MethodDelete, "/api/extras/app@instructions", tc.body)

			if rr.Code != http.StatusOK {
				t.Fatalf("delete = %d %s", rr.Code, rr.Body.String())
			}
			if strings.Contains(projectExtraConfig(t, s), "instructions") {
				t.Fatal("extra still declared")
			}
			if _, err := os.Lstat(link); (err == nil) != tc.wantLink {
				t.Fatalf("link present = %v, want %v", err == nil, tc.wantLink)
			}
		})
	}
}

// Editing a target to a new folder clears the old place and syncs the new one.
func TestProjectExtras_EditTargetMovesTheFile(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)
	link := syncedProjectExtra(t, s, root)

	rr := projectExtraRequest(t, s, http.MethodPut, "/api/extras/app@instructions/targets", `{"path":".","target":{"path":"docs"}}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("edit = %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(link); err == nil {
		t.Fatal("old place not cleared")
	}
	if _, err := os.Readlink(filepath.Join(root, "docs", "AGENTS.md")); err != nil {
		t.Fatalf("new place not synced: %v", err)
	}
}

// A directory extra whose target moves loses the files sync placed in the old
// folder and gets them in the new one.
func TestProjectExtras_EditTargetMovesADirectoryExtra(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)
	if rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras", `{"name":"app@rules","targets":[{"path":".claude/rules"}]}`); rr.Code != http.StatusOK {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	if err := os.WriteFile(filepath.Join(s.cfg.EffectiveExtrasSource(), "projects", "app", "rules", "lint.md"), []byte("# Lint\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras/sync", `{"name":"app@rules"}`); rr.Code != http.StatusOK {
		t.Fatalf("sync = %d %s", rr.Code, rr.Body.String())
	}

	rr := projectExtraRequest(t, s, http.MethodPut, "/api/extras/app@rules/targets", `{"path":".claude/rules","target":{"path":".cursor/rules","mode":"merge"}}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("edit = %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(root, ".claude", "rules", "lint.md")); err == nil {
		t.Fatal("old folder still has the synced file")
	}
	if _, err := os.Readlink(filepath.Join(root, ".cursor", "rules", "lint.md")); err != nil {
		t.Fatalf("new folder not synced: %v", err)
	}
}

func TestProjectExtras_Rename(t *testing.T) {
	for _, newName := range []string{"guide", "app@guide"} {
		t.Run(newName, func(t *testing.T) {
			s, _ := newTestServerWithProjectExtras(t)

			rr := projectExtraRequest(t, s, http.MethodPatch, "/api/extras/app@instructions", `{"name":"`+newName+`"}`)

			if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"name":"app@guide"`) {
				t.Fatalf("rename = %d %s", rr.Code, rr.Body.String())
			}
			if got := projectExtraConfig(t, s); !strings.Contains(got, "name: guide") || strings.Contains(got, "name: instructions") {
				t.Fatalf("config.yaml:\n%s", got)
			}
		})
	}
}

func TestProjectExtras_RenameRefusals(t *testing.T) {
	for name, body := range map[string]string{
		"other project": `{"name":"other@x"}`,
		"source":        `{"source":"elsewhere"}`,
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := newTestServerWithProjectExtras(t)

			rr := projectExtraRequest(t, s, http.MethodPatch, "/api/extras/app@instructions", body)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("rename = %d %s, want 400", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestProjectExtras_UnknownProjectAndExtra(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	if rr := projectExtraRequest(t, s, http.MethodDelete, "/api/extras/nope@x", ""); rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "project not found") {
		t.Fatalf("unknown project = %d %s", rr.Code, rr.Body.String())
	}
	if rr := projectExtraRequest(t, s, http.MethodDelete, "/api/extras/app@nope", ""); rr.Code != http.StatusNotFound {
		t.Fatalf("unknown extra = %d %s", rr.Code, rr.Body.String())
	}
}

// A server in project mode refuses to edit project extras.
func TestProjectExtras_ProjectModeServerRefuses(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)

	for method, path := range map[string]string{
		http.MethodPost:   "/api/extras",
		http.MethodDelete: "/api/extras/app@instructions",
		http.MethodPatch:  "/api/extras/app@instructions",
	} {
		rr := projectExtraRequest(t, s, method, path, `{"name":"app@x","targets":[{"path":"."}]}`)
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "global config") {
			t.Fatalf("%s %s = %d %s, want the global-config refusal", method, path, rr.Code, rr.Body.String())
		}
	}
}

// A project in this machine's registry is edited there; config.yaml is untouched.
func TestProjectExtras_MachineLocalProjectKeepsConfigYAML(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)
	if _, err := s.projectService().Localize(root, false); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadProjectsReadOnly(); err != nil {
		t.Fatal(err)
	}
	before := projectExtraConfig(t, s)

	rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras", `{"name":"app@rules","targets":[{"path":"out"}]}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	if projectExtraConfig(t, s) != before {
		t.Fatal("editing a machine-local project rewrote config.yaml")
	}
}

// The filter preview works on a project extra's source.
func TestProjectExtras_Preview(t *testing.T) {
	s, _ := newTestServerWithProjectExtras(t)

	rr := projectExtraRequest(t, s, http.MethodPost, "/api/extras/app@instructions/preview", `{"include":["AGENTS.md"]}`)

	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "AGENTS.md") {
		t.Fatalf("preview = %d %s", rr.Code, rr.Body.String())
	}
}

// Syncing one project extra by name logs its project.
func TestProjectExtras_SyncByNameLogsProject(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)
	syncedProjectExtra(t, s, root)

	if e := latestOpsEntry(t, s); e.Command != "extras-sync" || e.Args["project"] != "app" {
		t.Fatalf("latest oplog entry = %s %v, want extras-sync with project app", e.Command, e.Args)
	}
}

func TestProjectExtras_EditTargetDefersWhenSharedUnavailable(t *testing.T) {
	s, root := newTestServerWithProjectExtras(t)
	link := syncedProjectExtra(t, s, root)
	f, err := os.OpenFile(s.configPath(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\nshared: {path: missing.yaml}\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	rr := projectExtraRequest(t, s, http.MethodPut, "/api/extras/app@instructions/targets", `{"path":".","target":{"path":"docs"}}`)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "shared_unavailable") {
		t.Fatalf("edit = %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("old target remains: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "docs", "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("new target changed: %v", err)
	}
}
