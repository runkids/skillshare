package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"skillshare/internal/memory"
	"strings"
	"testing"

	"skillshare/internal/config"
	syncpkg "skillshare/internal/sync"
)

type restoreScopeRecorder struct {
	*httptest.ResponseRecorder
	server   *Server
	unlocked bool
}

func (w *restoreScopeRecorder) WriteHeader(code int) {
	// Scope rejection must be decided while restore owns the configuration lock.
	if w.server.mu.TryRLock() {
		w.unlocked = true
		w.server.mu.RUnlock()
	}
	w.ResponseRecorder.WriteHeader(code)
}

// seedFileHistory backs up path's current content with reason, then writes
// next as the file's new content.
func seedFileHistory(t *testing.T, path, content, reason, next string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0755)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := syncpkg.BackupFile(path, reason); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(next), 0644); err != nil {
		t.Fatal(err)
	}
}

// assertKeptVersion checks that the file history of path holds one version,
// with the content want.
func assertKeptVersion(t *testing.T, path, want string) syncpkg.FileBackupVersion {
	t.Helper()
	versions, err := syncpkg.FileBackupVersions(path)
	if err != nil || len(versions) != 1 {
		t.Fatalf("file history of %s = %+v, %v; want one version", path, versions, err)
	}
	got, _, err := syncpkg.ReadFileBackupVersion(path, versions[0].ID)
	if err != nil || string(got) != want {
		t.Fatalf("kept version of %s = %q, %v; want %q", path, got, err, want)
	}
	return versions[0]
}

func TestFileBackupsAPI_ListVersionsRestore(t *testing.T) {
	s, _ := newTestServer(t)
	path := filepath.Join(t.TempDir(), "CLAUDE.md")
	seedFileHistory(t, path, "# before edit\n", syncpkg.BackupReasonEdit, "# now\n")

	rr := serveJSON(t, s, http.MethodGet, "/api/file-backups", "")
	var list struct {
		Files []struct {
			Path     string `json:"path"`
			Versions int    `json:"versions"`
			Latest   string `json:"latest"`
		} `json:"files"`
	}
	json.Unmarshal(rr.Body.Bytes(), &list)
	if rr.Code != http.StatusOK || len(list.Files) != 1 || list.Files[0].Path != path || list.Files[0].Versions != 1 || list.Files[0].Latest == "" {
		t.Fatalf("list: %d %s", rr.Code, rr.Body.String())
	}

	q := "?path=" + url.QueryEscape(path)
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions"+q, "")
	var versions struct {
		Current  struct{ Exists bool } `json:"current"`
		Versions []struct {
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			Reason  string `json:"reason"`
			Preview string `json:"preview"`
		} `json:"versions"`
	}
	json.Unmarshal(rr.Body.Bytes(), &versions)
	if rr.Code != http.StatusOK || !versions.Current.Exists || len(versions.Versions) != 1 {
		t.Fatalf("versions: %d %s", rr.Code, rr.Body.String())
	}
	v := versions.Versions[0]
	if v.Kind != "history" || v.Reason != "edit" || v.Preview != "# before edit" {
		t.Fatalf("version = %+v", v)
	}

	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/version"+q+"&id="+url.QueryEscape(v.ID), "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"content":"# before edit\n"`) || !strings.Contains(rr.Body.String(), `"current":"# now\n"`) {
		t.Fatalf("version: %d %s", rr.Code, rr.Body.String())
	}

	body, _ := json.Marshal(map[string]string{"path": path, "id": v.ID})
	rr = serveJSON(t, s, http.MethodPost, "/api/file-backups/restore", string(body))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"backup_id"`) {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body.String())
	}
	if data, _ := os.ReadFile(path); string(data) != "# before edit\n" {
		t.Fatalf("content = %q", data)
	}
}

func TestFileBackupsAPI_Errors(t *testing.T) {
	s, _ := newTestServer(t)
	tmp := t.TempDir()
	path := filepath.Join(tmp, "CLAUDE.md")
	seedFileHistory(t, path, "old", syncpkg.BackupReasonEdit, "now")
	shared := filepath.Join(tmp, "AGENTS.md")
	os.WriteFile(shared, []byte("shared"), 0644)
	os.Remove(path)
	if err := os.Symlink(shared, path); err != nil {
		t.Fatal(err)
	}
	versions, _ := syncpkg.FileBackupVersions(path)

	body, _ := json.Marshal(map[string]string{"path": path, "id": versions[0].ID})
	rr := serveJSON(t, s, http.MethodPost, "/api/file-backups/restore", string(body))
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"file_backup_is_link"`) {
		t.Fatalf("link: %d %s", rr.Code, rr.Body.String())
	}

	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(filepath.Join(tmp, "other.md")), "")
	if rr.Code != http.StatusNotFound || !strings.Contains(rr.Body.String(), `"file_backup_not_found"`) {
		t.Fatalf("unknown path: %d %s", rr.Code, rr.Body.String())
	}
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/version?path="+url.QueryEscape(path)+"&id=../../etc", "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("bad id: %d %s", rr.Code, rr.Body.String())
	}
}

func TestFileBackupsAPI_ProjectModeHidesOutsideFiles(t *testing.T) {
	s, projectRoot := newTestProjectServerWithExtras(t, nil)
	inside := filepath.Join(projectRoot, "CLAUDE.md")
	outside := filepath.Join(t.TempDir(), "CLAUDE.md")
	seedFileHistory(t, inside, "in", syncpkg.BackupReasonShim, "in2")
	seedFileHistory(t, outside, "out", syncpkg.BackupReasonEdit, "out2")

	rr := serveJSON(t, s, http.MethodGet, "/api/file-backups", "")
	if !strings.Contains(rr.Body.String(), inside) || strings.Contains(rr.Body.String(), outside) {
		t.Fatalf("list: %s", rr.Body.String())
	}
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(outside), "")
	if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), `"file_backup_outside_project"`) {
		t.Fatalf("outside: %d %s", rr.Code, rr.Body.String())
	}
}

func TestFileBackupsAPI_ProjectExternalMemorySource(t *testing.T) {
	root := filepath.Join(t.TempDir(), "memory")
	s, _ := newTestProjectServerWithExtras(t, []config.ExtraConfig{{Name: "memory"}})
	s.projectCfg.Sources.Extras = filepath.Dir(root)
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "wiki", "note.md")
	outside := filepath.Join(filepath.Dir(root), "unrelated.md")
	seedFileHistory(t, path, "old memory", syncpkg.BackupReasonEdit, "current memory")
	seedFileHistory(t, outside, "old unrelated", syncpkg.BackupReasonEdit, "current unrelated")
	rr := serveJSON(t, s, http.MethodGet, "/api/file-backups", "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), path) || strings.Contains(rr.Body.String(), outside) {
		t.Fatalf("list: %d %s", rr.Code, rr.Body)
	}
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(path), "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "old memory") {
		t.Fatalf("versions: %d %s", rr.Code, rr.Body)
	}
	versions, err := syncpkg.FileBackupVersions(path)
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions: %+v, %v", versions, err)
	}
	body, _ := json.Marshal(map[string]string{"path": path, "id": versions[0].ID})
	rr = serveJSON(t, s, http.MethodPost, "/api/file-backups/restore", string(body))
	if rr.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "old memory" {
		t.Fatalf("content: %q, %v", data, err)
	}
	secretPath := filepath.Join(root, "private.md")
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	seedFileHistory(t, secretPath, token, syncpkg.BackupReasonEdit, "clean")
	versions, err = syncpkg.FileBackupVersions(secretPath)
	if err != nil || len(versions) != 1 {
		t.Fatal("missing version", err)
	}
	body, _ = json.Marshal(map[string]string{"path": secretPath, "id": versions[0].ID})
	rr = serveJSON(t, s, http.MethodPost, "/api/file-backups/restore", string(body))
	if rr.Code != http.StatusBadRequest || strings.Contains(rr.Body.String(), token) {
		t.Fatalf("unsafe restore response %d", rr.Code)
	}
	if data, err := os.ReadFile(secretPath); err != nil || string(data) != "clean" {
		t.Fatal("overwrote clean note")
	}
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(outside), "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("outside: %d %s", rr.Code, rr.Body)
	}
}

// A project's skills and agents sources may live outside the project; edits
// saved there keep history that the project's Files view lists and restores.
func TestFileBackupsAPI_ProjectExternalSkillAndAgentSources(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	skills, agents := filepath.Join(t.TempDir(), "skills"), filepath.Join(t.TempDir(), "agents")
	s.projectCfg.Sources.Skills, s.projectCfg.Sources.Agents = skills, agents
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	skillMD := filepath.Join(skills, "demo", "SKILL.md")
	agent := filepath.Join(agents, "reviewer.md")
	outside := filepath.Join(t.TempDir(), "unrelated.md")
	seedFileHistory(t, skillMD, "old skill", syncpkg.BackupReasonEdit, "current skill")
	seedFileHistory(t, agent, "old agent", syncpkg.BackupReasonEdit, "current agent")
	seedFileHistory(t, outside, "old unrelated", syncpkg.BackupReasonEdit, "current unrelated")

	rr := serveJSON(t, s, http.MethodGet, "/api/file-backups", "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), skillMD) || !strings.Contains(rr.Body.String(), agent) || strings.Contains(rr.Body.String(), outside) {
		t.Fatalf("list: %d %s", rr.Code, rr.Body)
	}
	for _, path := range []string{skillMD, agent} {
		rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(path), "")
		if rr.Code != http.StatusOK {
			t.Fatalf("versions of %s: %d %s", path, rr.Code, rr.Body)
		}
	}
	rr = serveJSON(t, s, http.MethodGet, "/api/file-backups/versions?path="+url.QueryEscape(outside), "")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("outside: %d %s", rr.Code, rr.Body)
	}
}

func TestFileBackupsAPI_ProjectUnconfiguredExternalMemorySource(t *testing.T) {
	s, projectRoot := newTestProjectServerWithExtras(t, nil)
	s.projectCfg.Sources.Extras = t.TempDir()
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(projectRoot, "AGENTS.md")
	path := filepath.Join(s.projectCfg.Sources.Extras, "memory", "wiki", "note.md")
	seedFileHistory(t, inside, "old rules", syncpkg.BackupReasonEdit, "current rules")
	seedFileHistory(t, path, "old external", syncpkg.BackupReasonEdit, "current external")
	versions, err := syncpkg.FileBackupVersions(path)
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions: %+v, %v", versions, err)
	}
	rr := serveJSON(t, s, http.MethodGet, "/api/file-backups", "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), inside) || strings.Contains(rr.Body.String(), path) {
		t.Fatalf("list: %d %s", rr.Code, rr.Body)
	}
	q := "?path=" + url.QueryEscape(path)
	for _, route := range []string{"/api/file-backups/versions" + q, "/api/file-backups/version" + q + "&id=" + url.QueryEscape(versions[0].ID)} {
		rr = serveJSON(t, s, http.MethodGet, route, "")
		if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), `"file_backup_outside_project"`) {
			t.Errorf("%s: %d %s", route, rr.Code, rr.Body)
		}
	}
	body, _ := json.Marshal(map[string]string{"path": path, "id": versions[0].ID})
	rr = serveJSON(t, s, http.MethodPost, "/api/file-backups/restore", string(body))
	if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), `"file_backup_outside_project"`) {
		t.Errorf("restore: %d %s", rr.Code, rr.Body)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "current external" {
		t.Fatalf("external content: %q, %v", data, err)
	}
}

func TestFileBackupsAPI_RestoreValidatesScopeUnderWriteLock(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, []config.ExtraConfig{{Name: "memory"}})
	s.projectCfg.Sources.Extras = t.TempDir()
	path := filepath.Join(s.projectCfg.Sources.Extras, "memory", "note.md")
	seedFileHistory(t, path, "old external", syncpkg.BackupReasonEdit, "current external")
	versions, err := syncpkg.FileBackupVersions(path)
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions: %+v, %v", versions, err)
	}
	// A preflight check must not authorize a later restore after configuration changes.
	preflight := httptest.NewRecorder()
	s.mu.RLock()
	_, allowed := s.fileBackupPath(preflight, path)
	s.mu.RUnlock()
	if !allowed {
		t.Fatalf("preflight: %d %s", preflight.Code, preflight.Body)
	}
	rr := serveJSON(t, s, http.MethodDelete, "/api/extras/memory", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("delete extra: %d %s", rr.Code, rr.Body)
	}
	body, _ := json.Marshal(map[string]string{"path": path, "id": versions[0].ID})
	w := &restoreScopeRecorder{ResponseRecorder: httptest.NewRecorder(), server: s}
	s.handleRestoreFileBackup(w, httptest.NewRequest(http.MethodPost, "/api/file-backups/restore", strings.NewReader(string(body))))
	if w.Code != http.StatusForbidden || w.unlocked {
		t.Fatalf("restore scope was not rejected under write lock: %d, unlocked=%v, %s", w.Code, w.unlocked, w.Body)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "current external" {
		t.Fatalf("external content: %q, %v", data, err)
	}
}

func TestFileBackupsHandoffScopes(t *testing.T) {
	project, _ := newTestProjectServerWithExtras(t, nil)
	global, _ := newTestServerWithExtras(t, nil, "")
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "local state"))
	missing := t.TempDir()
	var tasks []memory.Handoff
	for _, root := range []string{missing, project.projectRoot, ""} {
		h, err := memory.UpdateHandoff(root, memory.HandoffRequest{ID: "shared", Action: "create", Content: "work"})
		if err != nil {
			t.Fatal(err)
		}
		done, err := memory.UpdateHandoff(root, memory.HandoffRequest{Action: "complete", ID: h.ID, Version: h.Version})
		if err != nil {
			t.Fatal(err)
		}
		tasks = append(tasks, done)
	}
	if err := os.Rename(missing, filepath.Join(t.TempDir(), "moved")); err != nil {
		t.Fatal(err)
	}
	endpoint := "extras/memory/handoffs"
	list := func(want int) {
		t.Helper()
		var result memory.HandoffList
		if err := json.Unmarshal([]byte(reviewCall(t, global, "GET", endpoint, "", 200)), &result); err != nil || len(result.Completed) != want || len(result.Active) != 0 {
			t.Fatalf("%+v %v", result, err)
		}
		for _, h := range result.Completed {
			if h.Content != "work" || h.Version == "" || h.ProjectMissing != (h.Project == tasks[0].Project) {
				t.Fatal(h)
			}
		}
	}
	list(3)
	for i, h := range tasks {
		body := map[string]string{"id": h.ID, "action": "delete", "version": h.Version}
		if h.Project != "" {
			body["project"] = h.Project
		}
		data, _ := json.Marshal(body)
		if h.Project != "" {
			reviewCall(t, project, "POST", endpoint, string(data), 400)
		}
		stale := strings.Replace(string(data), h.Version, "bad", 1)
		if !strings.Contains(reviewCall(t, global, "POST", endpoint, stale, 409), "memory_conflict") {
			t.Fatal("wrong conflict")
		}
		var deleted memory.HandoffDeletion
		if err := json.Unmarshal([]byte(reviewCall(t, global, "POST", endpoint, string(data), 200)), &deleted); err != nil || deleted.BackupID == "" || deleted.Project != h.Project || deleted.Path != h.Path || deleted.ID != h.ID {
			t.Fatalf("%+v %v", deleted, err)
		}
		if h.Project != "" {
			for _, action := range []string{"delete", "complete"} {
				body["action"] = action
				retry, _ := json.Marshal(body)
				if got := reviewCall(t, global, "POST", endpoint, string(retry), 404); !strings.Contains(got, `"error_code":"memory_not_found"`) {
					t.Fatalf("%s after deletion: %s", action, got)
				}
			}
		}
		list(2 - i)
		for _, other := range tasks[i+1:] {
			if _, err := os.Stat(other.Path); err != nil {
				t.Fatal(err)
			}
		}
	}
	if result := reviewCall(t, global, "POST", "file-backups/cleanup", `{"action":"missing"}`, 200); !strings.Contains(result, `"items":[]`) {
		t.Fatal("missing selected handoffs", result)
	}
	files := reviewCall(t, project, "GET", "file-backups", "", 200)
	var history struct{ Files []fileBackupJSON }
	if err := json.Unmarshal([]byte(files), &history); err != nil || len(history.Files) != 1 || history.Files[0].Path != tasks[1].Path || history.Files[0].Project != tasks[1].Project {
		t.Fatal(files)
	}
	history.Files = nil
	all := reviewCall(t, global, "GET", "file-backups", "", 200)
	if err := json.Unmarshal([]byte(all), &history); err != nil || len(history.Files) != 3 || strings.Count(all, `"project":`) != 2 {
		t.Fatal(all)
	}
	projects := map[string]string{}
	for _, file := range history.Files {
		projects[file.Path] = file.Project
	}
	for _, h := range tasks {
		if projects[h.Path] != h.Project {
			t.Fatal(all)
		}
	}
	for i, h := range tasks {
		versions, err := syncpkg.FileBackupVersions(h.Path)
		if err != nil || len(versions) != 1 {
			t.Fatalf("%v %v", versions, err)
		}
		data, _ := json.Marshal(map[string]string{"path": h.Path, "id": versions[0].ID})
		code := 403
		if i == 1 {
			code = 200
		}
		reviewCall(t, project, "GET", "file-backups/versions?path="+url.QueryEscape(h.Path), "", code)
		reviewCall(t, project, "POST", "file-backups/restore", string(data), code)
		if code == 403 {
			if _, err := os.Stat(h.Path); !os.IsNotExist(err) {
				t.Fatal("restore escaped project")
			}
			reviewCall(t, global, "POST", "file-backups/restore", string(data), 200)
		}
	}
	list(3)
}
func TestFileCleanupAPI(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	inside, outside := filepath.Join(root, "note.md"), filepath.Join(t.TempDir(), "other.md")
	for _, p := range []string{inside, outside} {
		seedFileHistory(t, p, "old", "edit", "now")
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	const endpoint = "/api/file-backups/cleanup"
	preview := serveJSON(t, s, "POST", endpoint, `{"action":"missing"}`)
	var plan struct {
		Items []struct{ Path string }
		Token string
		Bytes int
	}
	if preview.Code != 200 || json.Unmarshal(preview.Body.Bytes(), &plan) != nil || len(plan.Items) != 1 || plan.Items[0].Path != inside || plan.Token == "" || plan.Bytes != 3 {
		t.Fatal(preview.Code, preview.Body)
	}
	assertKeptVersion(t, inside, "old")
	payload, _ := json.Marshal(map[string]string{"action": "purge", "path": outside})
	if rr := serveJSON(t, s, "POST", endpoint, string(payload)); rr.Code != 403 {
		t.Fatal(rr.Code, rr.Body)
	}
	payload, _ = json.Marshal(map[string]string{"action": "missing", "token": plan.Token})
	if rr := serveJSON(t, s, "POST", endpoint, string(payload)); rr.Code != 200 {
		t.Fatal(rr.Code, rr.Body)
	}
	assertKeptVersion(t, outside, "old")
	if rr := serveJSON(t, s, "POST", endpoint, string(payload)); rr.Code != 409 {
		t.Fatal(rr.Code, rr.Body)
	}
	const policy = "/api/file-backups/retention"
	if rr := serveJSON(t, s, "PUT", policy, `{"keep":1,"days":0,"max_mb":0}`); rr.Code != 403 {
		t.Fatal(rr.Code, rr.Body)
	}
	global, _ := newTestServer(t)
	for _, bad := range []string{`{}`, `{"keep":-1,"days":0,"max_mb":0}`, `{"keep":1,"days":1}`} {
		if rr := serveJSON(t, global, "PUT", policy, bad); rr.Code != 400 {
			t.Fatal(rr.Code, rr.Body)
		}
	}
	if rr := serveJSON(t, global, "PUT", policy, `{"keep":2,"days":10,"max_mb":100}`); rr.Code != 200 {
		t.Fatal(rr.Code, rr.Body)
	}
	if rr := serveJSON(t, global, "GET", policy, ""); rr.Code != 200 || !strings.Contains(rr.Body.String(), `"keep":2`) {
		t.Fatal(rr.Code, rr.Body)
	}
}
