package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/memory"
	"skillshare/internal/oplog"
	syncpkg "skillshare/internal/sync"
)

// Whatever a request fails for, neither the answer nor any file repeats a
// credential in it: a stale version or a missing note fails before its text is
// looked at, and the operation log keeps what was asked for.
func TestMemoryAPI_NeverKeepsASecret(t *testing.T) {
	s, _ := newTestServerWithExtras(t, nil, "")
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	call := func(method, path string, body map[string]any) *httptest.ResponseRecorder {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(method, "/api/extras/memory/"+path, strings.NewReader(string(data))))
		return rr
	}
	call("POST", "init", nil)
	var note memory.Note
	if err := json.Unmarshal(call("PUT", "notes/content", map[string]any{"path": "a.md", "content": "# A\n"}).Body.Bytes(), &note); err != nil || note.Version == "" {
		t.Fatalf("note: %+v %v", note, err)
	}
	home := filepath.Dir(filepath.Dir(s.configPath()))
	name := token + ".md"
	for _, tc := range []struct {
		what, method, path string
		body               map[string]any
		code               string
	}{
		{"text", "PUT", "notes/content", map[string]any{"path": "a.md", "content": token, "version": note.Version}, "memory_secret"},
		{"a name", "PUT", "notes/content", map[string]any{"path": name, "content": "# B\n"}, "memory_secret"},
		{"a name, not there", "PUT", "notes/content", map[string]any{"path": name, "content": "# B\n", "version": "0"}, "memory_conflict"},
		{"a new name", "POST", "move", map[string]any{"path": "a.md", "new_path": name, "version": note.Version}, "memory_secret"},
		{"a move, not there", "POST", "move", map[string]any{"path": name, "new_path": "b.md", "version": "0"}, "memory_not_found"},
		{"a deletion, not there", "DELETE", "notes/content", map[string]any{"path": name, "version": "0"}, "memory_not_found"},
		{"a deletion, invalid", "DELETE", "notes/content", map[string]any{"path": "../" + name, "version": "0"}, "memory_invalid"},
		{"a reason", "POST", "archive", map[string]any{"path": "a.md", "reason": token, "version": note.Version}, "memory_secret"},
		{"an archive, not there", "POST", "archive", map[string]any{"path": name, "reason": "old", "version": "0"}, "memory_not_found"},
		{"a restore, not there", "POST", "restore", map[string]any{"path": name, "version": "0"}, "memory_not_found"},
		{"an index link, not there", "PUT", "index", map[string]any{"path": name, "version": "0"}, "memory_not_found"},
		{"a handoff", "POST", "handoffs", map[string]any{"action": "create", "id": "x", "content": token}, "memory_secret"},
		{"a handoff preview", "POST", "handoffs", map[string]any{"action": "preview", "id": "x", "content": token}, "memory_secret"},
		{"a handoff, not there", "POST", "handoffs", map[string]any{"action": "complete", "id": token, "version": "0"}, "memory_conflict"},
		{"a handoff, invalid", "POST", "handoffs", map[string]any{"action": "claim", "id": "../" + token, "owner": "me", "version": "0"}, "memory_invalid"},
	} {
		rr := call(tc.method, tc.path, tc.body)
		var answer struct {
			Code string `json:"error_code"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &answer); err != nil || rr.Code == http.StatusOK || answer.Code != tc.code {
			t.Errorf("%s: %d %q %v", tc.what, rr.Code, answer.Code, err)
		}
		if strings.Contains(rr.Body.String(), token) {
			t.Errorf("%s: the answer repeats the value", tc.what)
		}
	}
	// The history of single files is not about notes only, but it logs their paths too.
	data, err := json.Marshal(map[string]string{"path": filepath.Join(home, "nothing", name), "id": "20260101-000000"})
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/file-backups/restore", strings.NewReader(string(data))))
	if rr.Code != http.StatusNotFound {
		t.Errorf("a file backup, not there: %d %s", rr.Code, rr.Body)
	}
	logged := false
	err = filepath.WalkDir(home, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		logged = logged || strings.Contains(string(data), memory.Hidden)
		if strings.Contains(path, token) || strings.Contains(string(data), token) {
			rel, _ := filepath.Rel(home, path)
			t.Errorf("%s keeps the value", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !logged {
		t.Error("no operation was logged, so this test proves nothing")
	}

	// A note that has had such a name for long can still be put back.
	old := filepath.Join(home, name)
	if err := os.WriteFile(old, []byte("# Old\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := syncpkg.BackupFile(old, syncpkg.BackupReasonEdit); err != nil {
		t.Fatal(err)
	}
	versions, err := syncpkg.FileBackupVersions(old)
	if err != nil || len(versions) != 1 {
		t.Fatalf("%d versions, %v", len(versions), err)
	}
	data, _ = json.Marshal(map[string]string{"path": old, "id": versions[0].ID})
	rr = httptest.NewRecorder()
	s.mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/file-backups/restore", strings.NewReader(string(data))))
	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 1)
	if err != nil || rr.Code != http.StatusOK || len(entries) != 1 || entries[0].Args["path"] != memory.Hidden {
		t.Errorf("%d %s, logged %v, %v", rr.Code, rr.Body, entries, err)
	}
}

// A request can fail before anything has looked at its path or ID.
func TestFileBackups_ErrorsRepeatNoSecret(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	named := filepath.Join(root, token+".md")
	linked := filepath.Join(root, "linked.md")
	for _, file := range []string{named, linked} {
		if err := os.WriteFile(file, []byte("# A\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := syncpkg.BackupFile(file, syncpkg.BackupReasonEdit); err != nil {
			t.Fatal(err)
		}
	}
	versions, err := syncpkg.FileBackupVersions(linked)
	if err != nil || len(versions) != 1 {
		t.Fatalf("%d versions, %v", len(versions), err)
	}
	if err := os.Remove(linked); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(named, linked); err != nil {
		t.Skip(err)
	}
	for name, tt := range map[string]struct {
		method, path, id string
		status           int
	}{
		"unknown ID":      {"POST", named, token, http.StatusNotFound},
		"no such version": {"POST", named, "2026-01-01_00-00-00", http.StatusNotFound},
		"no backup":       {"GET", filepath.Join(root, "x", token+".md"), "", http.StatusNotFound},
		"outside":         {"GET", filepath.Join(filepath.Dir(root), token+".md"), "", http.StatusForbidden},
		"leads to it":     {"POST", linked, versions[0].ID, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			target, body := "/api/file-backups/restore", ""
			if tt.method == "GET" {
				target = "/api/file-backups/versions?path=" + url.QueryEscape(tt.path)
			} else {
				data, _ := json.Marshal(map[string]string{"path": tt.path, "id": tt.id})
				body = string(data)
			}
			rr := httptest.NewRecorder()
			s.mux.ServeHTTP(rr, httptest.NewRequest(tt.method, target, strings.NewReader(body)))
			if answer := rr.Body.String(); rr.Code != tt.status || strings.Contains(answer, token) {
				t.Errorf("%d %s", rr.Code, strings.ReplaceAll(answer, token, "<value>"))
			}
		})
	}
}

// Storage that is a link is refused before the ID is read, and that is logged.
func TestFileBackups_LogsNoSecretID(t *testing.T) {
	s, _ := newTestServer(t)
	store, err := memory.HandoffRoot("")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(store, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store, "a.md"), []byte("# A\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := syncpkg.BackupFile(filepath.Join(store, "a.md"), syncpkg.BackupReasonEdit); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(store, store+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store+"-moved", store); err != nil {
		t.Skip(err)
	}
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	data, _ := json.Marshal(map[string]string{"path": filepath.Join(store, "a.md"), "id": token})
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, httptest.NewRequest("POST", "/api/file-backups/restore", strings.NewReader(string(data))))
	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 1)
	if err != nil || rr.Code != http.StatusInternalServerError || len(entries) != 1 || entries[0].Args["id"] != memory.Hidden || strings.Contains(rr.Body.String(), token) {
		t.Errorf("%d, %d entries, %v", rr.Code, len(entries), err)
	}
}

// The block goes to a real file, whose path the answer needs and the log must not have.
func TestMemoryGuidance_LogsNoFolderNamedLikeASecret(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	s.projectCfg.Targets = []config.ProjectTargetEntry{{Name: "codex"}}
	if err := s.projectCfg.Save(root); err != nil {
		t.Fatal(err)
	}
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	file := filepath.Join(root, token, "AGENTS.md")
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("rules\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(root, "AGENTS.md")); err != nil {
		t.Skip(err)
	}
	plan := planGuidanceFor(t, s, `["codex"]`)
	if answer, err := json.Marshal(applyGuidance(t, s, `["codex"]`, plan.Token)["applied"]); err != nil || !strings.Contains(string(answer), token) {
		t.Errorf("the answer does not name the file: %s %v", answer, err)
	}
	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("%d entries, %v", len(entries), err)
	}
	if logged := fmt.Sprint(entries[0]); strings.Contains(logged, token) || !strings.Contains(logged, memory.Hidden) || !strings.Contains(logged, "codex") {
		t.Error("the log keeps the name, or leaves out more")
	}
}

func TestMemoryAPI_LabelsFoldersForCopiedTexts(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	get := func(path string) map[string]any {
		rr := instructionsRequest(t, s, http.MethodGet, path, "")
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", path, rr.Code, rr.Body)
		}
		return decodeBody[map[string]any](t, rr)
	}
	if got := get("/api/extras/memory/notes")["root_label"]; got != ".skillshare/extras/memory" {
		t.Errorf("notes folder: %v", got)
	}
	if got := get("/api/overview")["projectLabel"]; got != memory.ProjectLabel(root) || got == "" {
		t.Errorf("project: %v", got)
	}
	secret := filepath.Join(root, "gh"+"p_"+strings.Repeat("a1B2", 9))
	if err := s.projectCfg.Save(secret); err != nil {
		t.Fatal(err)
	}
	s.projectRoot = secret
	rr := instructionsRequest(t, s, http.MethodPost, "/api/extras/memory/handoffs", `{"action":"preview","id":"x","content":"y"}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"memory_secret_project"`) {
		t.Errorf("a handoff there: %d %s", rr.Code, rr.Body)
	}
}
