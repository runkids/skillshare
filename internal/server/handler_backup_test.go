package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofrs/flock"

	"skillshare/internal/backup"
	"skillshare/internal/config"
)

func TestHandleCleanupBackups_Busy(t *testing.T) {
	s, _ := newTestServer(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	root := s.backupDir()
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	lock := flock.New(filepath.Join(root, ".backup.lock"))
	if err := lock.RLock(); err != nil {
		t.Fatal(err)
	}
	defer lock.Unlock() //nolint:errcheck

	rr := serveJSON(t, s, http.MethodPost, "/api/backup/cleanup", "")
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "cleanup skipped") {
		t.Fatalf("busy cleanup: %d %s", rr.Code, rr.Body.String())
	}
}

func TestHandleListBackups_Empty(t *testing.T) {
	s, _ := newTestServer(t)
	// Isolate backup directory via XDG_DATA_HOME to avoid reading real system backups
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	req := httptest.NewRequest(http.MethodGet, "/api/backups", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Backups []any `json:"backups"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if len(resp.Backups) != 0 {
		t.Errorf("expected 0 backups, got %d", len(resp.Backups))
	}
}

func TestHandleListBackups_TotalIsSumOfSizes(t *testing.T) {
	s, _ := newTestServer(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	seedSnapshot(t, s.backupDir(), "2026-01-01_00-00-00", "claude", "a.md", "12345")
	seedSnapshot(t, s.backupDir(), "2026-01-02_00-00-00", "claude", "b.md", "1234567")

	rr := serveJSON(t, s, http.MethodGet, "/api/backups", "")
	var resp struct {
		Backups []struct {
			SizeBytes int64 `json:"sizeBytes"`
		} `json:"backups"`
		TotalSizeBytes int64 `json:"totalSizeBytes"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v: %s", err, rr.Body.String())
	}
	if len(resp.Backups) != 2 || resp.TotalSizeBytes != 12 {
		t.Fatalf("want 2 backups totalling 12 bytes, got %d totalling %d", len(resp.Backups), resp.TotalSizeBytes)
	}
}

func TestHandleListBackups_EntriesReportFilesAndSize(t *testing.T) {
	s, _ := newTestServer(t)
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	seedSnapshot(t, s.backupDir(), "2026-01-01_00-00-00", "claude", "a.md", "12345")
	seedSnapshot(t, s.backupDir(), "2026-01-01_00-00-00", "claude", "b.md", "12")
	seedSnapshot(t, s.backupDir(), "2026-01-01_00-00-00", "claude-agents", "c.md", "1")

	rr := serveJSON(t, s, http.MethodGet, "/api/backups", "")
	var resp struct {
		Backups []struct {
			Entries []struct {
				Name      string `json:"name"`
				SizeBytes int64  `json:"sizeBytes"`
				Files     int    `json:"files"`
			} `json:"entries"`
		} `json:"backups"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v: %s", err, rr.Body.String())
	}
	got := map[string][2]int64{}
	for _, e := range resp.Backups[0].Entries {
		got[e.Name] = [2]int64{int64(e.Files), e.SizeBytes}
	}
	want := map[string][2]int64{"claude": {2, 7}, "claude-agents": {1, 1}}
	if len(got) != 2 || got["claude"] != want["claude"] || got["claude-agents"] != want["claude-agents"] {
		t.Fatalf("entries = %v, want %v", got, want)
	}
}

// seedSnapshot writes <backupDir>/<ts>/<entry>/<file> with content.
func seedSnapshot(t *testing.T, backupDir, ts, entry, file, content string) {
	t.Helper()
	dir := filepath.Join(backupDir, ts, entry)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func serveJSON(t *testing.T, s *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	return rr
}

// Regression: agents snapshots ("<target>-agents") were looked up as targets
// and failed with "target not found".
func TestHandleRestore_AgentsSnapshotRestoresAgentsDir(t *testing.T) {
	skillsPath := filepath.Join(t.TempDir(), "claude-skills")
	agentPath := filepath.Join(t.TempDir(), "claude-agents")
	s, sourceDir := newTestServerWithTargets(t, map[string]string{"claude": skillsPath})
	raw := "source: " + sourceDir + "\nmode: merge\ntargets:\n  claude:\n    skills:\n      path: " + skillsPath +
		"\n    agents:\n      path: " + agentPath + "\n"
	if err := os.WriteFile(os.Getenv("SKILLSHARE_CONFIG"), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	ts := "2024-01-15_14-30-45"
	seedSnapshot(t, backup.BackupDir(), ts, "claude-agents", "helper.md", "# helper")

	rr := serveJSON(t, s, http.MethodPost, "/api/restore/validate", `{"timestamp":"`+ts+`","target":"claude-agents"}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"valid":true`) {
		t.Fatalf("validate: %d %s", rr.Code, rr.Body.String())
	}
	rr = serveJSON(t, s, http.MethodPost, "/api/restore", `{"timestamp":"`+ts+`","target":"claude-agents","force":true}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body.String())
	}
	if data, err := os.ReadFile(filepath.Join(agentPath, "helper.md")); err != nil || string(data) != "# helper" {
		t.Fatalf("agent not restored into agents dir: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(skillsPath, "helper.md")); !os.IsNotExist(err) {
		t.Fatal("agents snapshot was restored into the skills dir")
	}
}

// Regression for #1451: the dashboard put the skills of a target named claude-agents
// into the agents folder of claude, and never said that a backup came from elsewhere.
func TestHandleRestore_SharedNameAndOtherFolder(t *testing.T) {
	root := t.TempDir()
	agents, skills, moved := filepath.Join(root, "agents"), filepath.Join(root, "skills"), filepath.Join(root, "moved")
	s, sourceDir := newTestServerWithTargets(t, map[string]string{"claude-agents": skills})
	useSkillsPath := func(path string) {
		raw := "source: " + sourceDir + "\nmode: merge\ntargets:\n  claude:\n    skills:\n      path: " + filepath.Join(root, "claude") +
			"\n    agents:\n      path: " + agents + "\n  claude-agents:\n    skills:\n      path: " + path + "\n"
		if err := os.WriteFile(os.Getenv("SKILLSHARE_CONFIG"), []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
	}
	useSkillsPath(skills)
	seedSnapshot(t, root, "agents", "", "writer.md", "agent")
	seedSnapshot(t, root, "skills", "mine", "SKILL.md", "skill")
	if rr := serveJSON(t, s, http.MethodPost, "/api/backup", `{"target":"claude-agents"}`); rr.Code != http.StatusOK {
		t.Fatalf("backup: %d %s", rr.Code, rr.Body.String())
	}
	backups, err := backup.List()
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %v, %v", backups, err)
	}
	if rr := serveJSON(t, s, http.MethodGet, "/api/backups", ""); !strings.Contains(rr.Body.String(), `"target":"claude-agents","kind":"skills"`) {
		t.Errorf("the list does not say the backup holds skills: %s", rr.Body.String())
	}
	body := func(extra string) string {
		return `{"timestamp":"` + backups[0].Timestamp + `","target":"claude-agents","force":true` + extra + `}`
	}

	if rr := serveJSON(t, s, http.MethodPost, "/api/restore/validate", body("")); !strings.Contains(rr.Body.String(), `"madeFrom":""`) || !strings.Contains(rr.Body.String(), `"conflicts":["mine"]`) {
		t.Errorf("validate: %s", rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", body("")); rr.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(agents, "writer.md")); err != nil {
		t.Errorf("the agents of claude were replaced: %v", err)
	}

	useSkillsPath(moved)
	var checked struct{ MadeFrom, Path string }
	rr := serveJSON(t, s, http.MethodPost, "/api/restore/validate", body(""))
	if err := json.Unmarshal(rr.Body.Bytes(), &checked); err != nil || checked.MadeFrom != skills || checked.Path != moved {
		t.Errorf("validate = %+v, %v; want both folders named", checked, err)
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", body("")); rr.Code != http.StatusConflict {
		t.Errorf("restore into another folder without consent: %d %s", rr.Code, rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", body(`,"otherFolder":true`)); rr.Code != http.StatusOK {
		t.Errorf("restore into another folder: %d %s", rr.Code, rr.Body.String())
	}

	// A backup of an older version does not say which of the two it holds.
	seedSnapshot(t, backup.BackupDir(), "2024-01-15_14-30-45", "claude-agents", "helper.md", "# helper")
	old := `{"timestamp":"2024-01-15_14-30-45","target":"claude-agents","force":true,"otherFolder":true}`
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore/validate", old); !strings.Contains(rr.Body.String(), `"valid":false`) || !strings.Contains(rr.Body.String(), `"mayHold":{"target":"claude-agents","kind":"skills"}`) {
		t.Errorf("validate: %s", rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", old); rr.Code != http.StatusConflict {
		t.Errorf("restore: %d %s", rr.Code, rr.Body.String())
	}

	// Without the target claude it can only be the skills of claude-agents, and the
	// list says so. A recorded backup still holds what it says.
	raw := "source: " + sourceDir + "\nmode: merge\ntargets:\n  claude-agents:\n    skills:\n      path: " + skills + "\n"
	if err := os.WriteFile(os.Getenv("SKILLSHARE_CONFIG"), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	if rr := serveJSON(t, s, http.MethodGet, "/api/backups", ""); strings.Contains(rr.Body.String(), `"kind":"agents"`) {
		t.Errorf("the list reads the older backup as agents: %s", rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", old); rr.Code != http.StatusOK {
		t.Errorf("restore of an older skills backup: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(skills, "helper.md")); err != nil {
		t.Errorf("the older backup did not go into the skills folder: %v", err)
	}
	writeRecord := filepath.Join(backup.BackupDir(), "2024-01-15_14-30-45", ".claude-agents.origin.json")
	if err := os.WriteFile(writeRecord, []byte(`{"kind":"agents"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", old); rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "target not found: claude") {
		t.Errorf("restore of agents whose target is gone: %d %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDeleteBackup(t *testing.T) {
	s, _ := newTestServer(t)
	ts := "2024-01-15_14-30-45"
	seedSnapshot(t, backup.BackupDir(), ts, "claude", "SKILL.md", "")

	if rr := serveJSON(t, s, http.MethodDelete, "/api/backups/"+ts, ""); rr.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(backup.BackupDir(), ts)); !os.IsNotExist(err) {
		t.Fatal("backup folder still exists")
	}
	if rr := serveJSON(t, s, http.MethodDelete, "/api/backups/"+ts, ""); rr.Code != http.StatusNotFound {
		t.Fatalf("second delete: %d, want 404", rr.Code)
	}
	if rr := serveJSON(t, s, http.MethodDelete, "/api/backups/..", ""); rr.Code == http.StatusOK {
		t.Fatal("a non-timestamp name must be refused")
	}
	if rr := serveJSON(t, s, http.MethodDelete, "/api/backups/2024-01-15_14-30-4x", ""); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid timestamp: %d, want 400", rr.Code)
	}
}

func TestHandleDeleteAllBackups(t *testing.T) {
	s, _ := newTestServer(t)
	for _, ts := range []string{"2024-01-15_14-30-45", "2024-01-16_09-00-00"} {
		seedSnapshot(t, backup.BackupDir(), ts, "claude", "SKILL.md", "")
	}

	rr := serveJSON(t, s, http.MethodDelete, "/api/backups", "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"removed":2`) {
		t.Fatalf("delete all: %d %s", rr.Code, rr.Body.String())
	}
	if left, _ := backup.ListInDir(backup.BackupDir()); len(left) != 0 {
		t.Fatalf("want no backups left, got %d", len(left))
	}
}

func TestHandleBackups_RetentionFollowsConfig(t *testing.T) {
	s, _ := newTestServer(t)
	now := time.Now()
	for i := range 3 {
		seedSnapshot(t, backup.BackupDir(), now.Add(-time.Duration(i)*time.Hour).Format("2006-01-02_15-04-05"), "claude", "SKILL.md", "")
	}

	if rr := serveJSON(t, s, http.MethodPatch, "/api/config", `{"backupMaxCount":-1}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("negative limit: %d, want 400", rr.Code)
	}
	if rr := serveJSON(t, s, http.MethodPatch, "/api/config", `{"backupMaxCount":1,"backupMaxSizeMB":0}`); rr.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", rr.Code, rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodGet, "/api/backups", ""); !strings.Contains(rr.Body.String(), `"retention":{"maxAgeDays":30,"maxCount":1,"maxSizeMB":0}`) {
		t.Fatalf("list: %s", rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodPost, "/api/backup/cleanup", ""); !strings.Contains(rr.Body.String(), `"removed":2`) {
		t.Fatalf("cleanup: %d %s", rr.Code, rr.Body.String())
	}
}

func TestHandleBackups_ProjectModeUsesProjectBackupDir(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	s, projectRoot := newTestProjectServerWithExtras(t, nil)
	projectCfg := &config.ProjectConfig{Targets: []config.ProjectTargetEntry{{
		Name:   "claude",
		Skills: &config.ResourceTargetConfig{Path: ".claude/skills"},
		Agents: &config.ResourceTargetConfig{Path: ".claude/agents"},
	}}}
	if err := projectCfg.Save(projectRoot); err != nil {
		t.Fatal(err)
	}
	agentPath := filepath.Join(projectRoot, ".claude", "agents")
	os.MkdirAll(agentPath, 0755)
	os.WriteFile(filepath.Join(agentPath, "helper.md"), []byte("# helper"), 0644)

	if rr := serveJSON(t, s, http.MethodPost, "/api/backup", `{}`); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "claude-agents") {
		t.Fatalf("create: %d %s", rr.Code, rr.Body.String())
	}
	rr := serveJSON(t, s, http.MethodGet, "/api/backups", "")
	var resp struct {
		Backups []struct {
			Timestamp string   `json:"timestamp"`
			Path      string   `json:"path"`
			Targets   []string `json:"targets"`
		} `json:"backups"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if len(resp.Backups) != 1 || !strings.HasPrefix(resp.Backups[0].Path, backup.ProjectBackupDir(projectRoot)) {
		t.Fatalf("backups = %+v", resp.Backups)
	}
	if entries, _ := os.ReadDir(backup.BackupDir()); len(entries) != 0 {
		t.Fatal("project backup was written to the global backup dir")
	}

	os.WriteFile(filepath.Join(agentPath, "helper.md"), []byte("changed"), 0644)
	body := `{"timestamp":"` + resp.Backups[0].Timestamp + `","target":"claude-agents","force":true}`
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", body); rr.Code != http.StatusOK {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body.String())
	}
	if data, _ := os.ReadFile(filepath.Join(agentPath, "helper.md")); string(data) != "# helper" {
		t.Fatalf("restored content = %q", data)
	}

	// Project backups hold agents only, so an older one without a record is not
	// mistaken for the skills of a target with the same name.
	projectCfg.Targets = append(projectCfg.Targets, config.ProjectTargetEntry{Name: "claude-agents", Skills: &config.ResourceTargetConfig{Path: "acct/skills"}})
	if err := projectCfg.Save(projectRoot); err != nil {
		t.Fatal(err)
	}
	seedSnapshot(t, backup.ProjectBackupDir(projectRoot), "2024-01-15_14-30-45", "claude-agents", "helper.md", "# older")
	if rr := serveJSON(t, s, http.MethodPost, "/api/restore", `{"timestamp":"2024-01-15_14-30-45","target":"claude-agents","force":true}`); rr.Code != http.StatusOK {
		t.Fatalf("restore of an older project backup: %d %s", rr.Code, rr.Body.String())
	}
	if rr := serveJSON(t, s, http.MethodDelete, "/api/backups/"+resp.Backups[0].Timestamp, ""); rr.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
}

// Retention counts snapshots, so one "Back up now" must stay in one snapshot
// also when it runs past the end of a second.
func TestHandleCreateBackup_BatchSharesOneSnapshot(t *testing.T) {
	targets := map[string]string{"claude": t.TempDir(), "codex": t.TempDir()}
	s, _ := newTestServerWithTargets(t, targets)
	for name, dir := range targets {
		if err := os.MkdirAll(filepath.Join(dir, "mine"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "mine", "SKILL.md"), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(s.backupDir(), 0755); err != nil {
		t.Fatal(err)
	}
	// Hold up the first target until the clock has reached the next second.
	lock := flock.New(filepath.Join(s.backupDir(), ".backup.lock"))
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(1100*time.Millisecond, func() { lock.Unlock() }) //nolint:errcheck

	if rr := serveJSON(t, s, http.MethodPost, "/api/backup", `{}`); rr.Code != http.StatusOK {
		t.Fatalf("backup: %d %s", rr.Code, rr.Body.String())
	}
	backups, err := backup.ListInDir(s.backupDir())
	if err != nil || len(backups) != 1 || len(backups[0].Targets) != 2 {
		t.Errorf("backups = %+v, %v; want one snapshot with both targets", backups, err)
	}
}

// The message names what is wrong in the config, for a backup of an older
// version whose folder name fits two targets.
func TestHandleValidateRestore_NamesTheProblem(t *testing.T) {
	for _, tc := range []struct{ target, agents, body, want string }{
		{"foo", "", `{"timestamp":"2025-01-01_00-00-00","target":"foo-agents"}`, "target foo has no agents folder"},
		{"Foo", "agents", `{"timestamp":"2025-01-01_00-00-00","target":"foo-agents"}`, `"mayHold":{"target":"foo","kind":"agents"}`},
	} {
		dirs := map[string]string{tc.target: t.TempDir()}
		if tc.agents != "" {
			dirs["foo-agents"] = t.TempDir()
		}
		s, _ := newTestServerWithTargets(t, dirs)
		if tc.agents != "" {
			target := s.cfg.Targets[tc.target]
			target.Agents = &config.ResourceTargetConfig{Path: t.TempDir()}
			s.cfg.Targets[tc.target] = target
			if err := s.cfg.Save(); err != nil {
				t.Fatal(err)
			}
		}
		seedSnapshot(t, s.backupDir(), "2025-01-01_00-00-00", "foo-agents", "a.md", "a")
		if rr := serveJSON(t, s, http.MethodPost, "/api/restore/validate", tc.body); !strings.Contains(rr.Body.String(), tc.want) {
			t.Errorf("%s: %d %s, want %s", tc.target, rr.Code, rr.Body.String(), tc.want)
		}
	}
}
