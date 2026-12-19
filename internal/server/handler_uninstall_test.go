package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/trackedsetup"
)

const trackedSetupHookManifest = `{"hooks":{"PreToolUse":[{"matcher":"^Bash$","hooks":[{"type":"command","command":"node \"${CLAUDE_PLUGIN_ROOT}/hooks/check.js\"","timeout":60,"statusMessage":"Check changes"}]}]}}`

func installTrackedHookSetup(t *testing.T, s *Server, source, name string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("tracked hook commands require POSIX")
	}
	s.cfg.Targets = map[string]config.TargetConfig{"claude": {}}
	root := filepath.Join(source, name)
	addTrackedRepo(t, source, name)
	if err := os.MkdirAll(filepath.Join(root, "hooks"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hooks", "hooks.json"), []byte(trackedSetupHookManifest), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hooks", "check.js"), []byte("console.log('check')"), 0644); err != nil {
		t.Fatal(err)
	}
	plan, err := trackedsetup.Discover(s.cfg, root, root, "hooks@claude")
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(s.cfg, root, plan.Revision); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestHandleUninstallRepo_TrackedSetupConflictPreservesCheckout(t *testing.T) {
	s, src := newTestServer(t)
	installTrackedHookSetup(t, s, src, "_team-skills")
	s.cfg.Extras = append(s.cfg.Extras, config.ExtraConfig{Name: config.SetupName("_team-skills") + "-changed"})

	req := httptest.NewRequest(http.MethodDelete, "/api/repos/_team-skills?force=true", nil)
	req.SetPathValue("name", "_team-skills")
	rr := httptest.NewRecorder()
	s.handleUninstallRepo(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(src, "_team-skills")); err != nil {
		t.Fatalf("tracked checkout was removed after ownership conflict: %v", err)
	}
	if _, ok := s.cfg.TrackedSetups["_team-skills"]; !ok {
		t.Fatal("tracked setup was removed after ownership conflict")
	}
}

func TestHandleUninstallRepo_DetachesTrackedSetup(t *testing.T) {
	s, src := newTestServer(t)
	installTrackedHookSetup(t, s, src, "_team-skills")

	req := httptest.NewRequest(http.MethodDelete, "/api/repos/_team-skills?force=true", nil)
	req.SetPathValue("name", "_team-skills")
	rr := httptest.NewRecorder()
	s.handleUninstallRepo(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, ok := s.cfg.TrackedSetups["_team-skills"]; ok {
		t.Fatal("tracked setup declaration remains in server config")
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.TrackedSetups["_team-skills"]; ok {
		t.Fatal("tracked setup declaration remains on disk")
	}
	if err := trackedsetup.CheckOwner(loaded, "_team-skills"); err != nil {
		t.Fatalf("orphaned setup definitions: %v", err)
	}
}

func TestHandleBatchUninstall_DetachesTrackedSetupsPersistently(t *testing.T) {
	s, src := newTestServer(t)
	installTrackedHookSetup(t, s, src, "_one")
	installTrackedHookSetup(t, s, src, "_two")

	body, err := json.Marshal(batchUninstallRequest{Names: []string{"_one", "_two"}, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct{ Summary batchUninstallSummary }
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Summary.Succeeded != 2 || resp.Summary.Failed != 0 {
		t.Fatalf("unexpected summary: %+v", resp.Summary)
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.TrackedSetups) != 0 {
		t.Fatalf("tracked setup declarations remain on disk: %+v", loaded.TrackedSetups)
	}
	if err := trackedsetup.CheckOwner(loaded, "_one"); err != nil {
		t.Fatalf("orphaned setup definitions: %v", err)
	}
	if err := trackedsetup.CheckOwner(loaded, "_two"); err != nil {
		t.Fatalf("orphaned setup definitions: %v", err)
	}
}

func TestHandleUninstallRepo_TrackedSetupDetachFailureIsVisible(t *testing.T) {
	s, src := newTestServer(t)
	installTrackedHookSetup(t, s, src, "_team-skills")
	t.Setenv("SKILLSHARE_CONFIG", t.TempDir()) // A directory cannot be overwritten by Save.

	req := httptest.NewRequest(http.MethodDelete, "/api/repos/_team-skills?force=true", nil)
	req.SetPathValue("name", "_team-skills")
	rr := httptest.NewRecorder()
	s.handleUninstallRepo(rr, req)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "failed to") {
		t.Fatalf("expected visible detach failure, got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(src, "_team-skills")); !os.IsNotExist(err) {
		t.Fatalf("expected repo moved despite cleanup failure, stat error=%v", err)
	}
}

func TestHandleUninstallRepo_RecordOnlyDetachesTrackedSetup(t *testing.T) {
	s, src := newTestServer(t)
	root := installTrackedHookSetup(t, s, src, "_team-skills")
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-skills", &install.MetadataEntry{Tracked: true, Source: "https://example.com/team.git"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, filepath.Join(t.TempDir(), "_team-skills")); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/repos/_team-skills?recordOnly=true", nil)
	req.SetPathValue("name", "_team-skills")
	rr := httptest.NewRecorder()
	s.handleUninstallRepo(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), `"movedToTrash":true`) {
		t.Fatal("record-only uninstall reported a disk move")
	}
	loaded, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.TrackedSetups) != 0 {
		t.Fatalf("tracked setup declarations remain after record-only removal: %+v", loaded.TrackedSetups)
	}
	if err := trackedsetup.CheckOwner(loaded, "_team-skills"); err != nil {
		t.Fatalf("orphaned setup definitions: %v", err)
	}
}

// Issue #190: a disabled skill (listed in .skillignore) must still be
// uninstallable via the UI. The list handler uses DiscoverSourceSkillsAll
// (includes disabled skills), so the uninstall handler must match it —
// otherwise the skill shows in the UI but uninstall reports "skill not found".
func TestHandleBatchUninstall_DisabledSkill(t *testing.T) {
	s, src := newTestServer(t)

	addSkill(t, src, "disabled-skill")
	// Disable it the way the toggle handler does: add to .skillignore.
	os.WriteFile(filepath.Join(src, ".skillignore"), []byte("disabled-skill\n"), 0644)

	s.skillsStore = install.NewMetadataStore()

	body := batchUninstallRequest{Names: []string{"disabled-skill"}, Force: true}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Results []batchUninstallItemResult `json:"results"`
		Summary batchUninstallSummary      `json:"summary"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Summary.Succeeded != 1 || resp.Summary.Failed != 0 {
		t.Fatalf("expected 1 succeeded / 0 failed, got %+v (results: %+v)", resp.Summary, resp.Results)
	}
	if _, err := os.Stat(filepath.Join(src, "disabled-skill")); !os.IsNotExist(err) {
		t.Fatal("expected disabled-skill directory to be removed from source")
	}
}

func TestHandleBatchUninstall_ProjectMode_GitignorePath(t *testing.T) {
	s, _ := newTestServer(t)

	// Simulate project mode
	projectRoot := t.TempDir()
	projectSkillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	os.MkdirAll(projectSkillsDir, 0755)
	s.projectRoot = projectRoot
	s.projectCfg = &config.ProjectConfig{}
	s.cfg.Source = projectSkillsDir

	// Create tracked repo
	addTrackedRepo(t, projectSkillsDir, "_team-skills")

	// Write gitignore the way project install does
	gitignoreDir := filepath.Join(projectRoot, ".skillshare")
	gitignorePath := filepath.Join(gitignoreDir, ".gitignore")
	os.WriteFile(gitignorePath, []byte(
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\nskills/_team-skills/\n# END SKILLSHARE MANAGED\n",
	), 0644)

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-skills", &install.MetadataEntry{Tracked: true})

	body := batchUninstallRequest{Names: []string{"_team-skills"}, Force: true}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	data, err := os.ReadFile(gitignorePath)
	if err != nil {
		t.Fatalf("failed to read gitignore: %v", err)
	}
	if strings.Contains(string(data), "skills/_team-skills/") {
		t.Fatal("expected skills/_team-skills/ to be removed from .skillshare/.gitignore")
	}
}

func TestHandleBatchUninstall_GlobalMode_GitignorePath(t *testing.T) {
	s, src := newTestServer(t)

	// Create tracked repo in global source
	addTrackedRepo(t, src, "_team-skills")

	// Write gitignore in source dir
	gitignorePath := filepath.Join(src, ".gitignore")
	os.WriteFile(gitignorePath, []byte(
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\n_team-skills/\n# END SKILLSHARE MANAGED\n",
	), 0644)

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-skills", &install.MetadataEntry{Tracked: true})

	body := batchUninstallRequest{Names: []string{"_team-skills"}, Force: true}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	data, err := os.ReadFile(gitignorePath)
	if err != nil {
		t.Fatalf("failed to read gitignore: %v", err)
	}
	if strings.Contains(string(data), "_team-skills/") {
		t.Fatal("expected _team-skills/ to be removed from global source .gitignore")
	}
}

func TestHandleBatchUninstall_DirtyCheckErrorBlocksRepo(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := addTrackedRepoWithBrokenIndex(t, src, "_team")

	b, _ := json.Marshal(batchUninstallRequest{Names: []string{"_team"}})
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)

	var resp struct {
		Summary batchUninstallSummary `json:"summary"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v (%s)", err, rr.Body.String())
	}
	if resp.Summary.Failed != 1 || resp.Summary.Succeeded != 0 {
		t.Fatalf("expected 1 failed / 0 succeeded, got %+v", resp.Summary)
	}
	if _, err := os.Stat(repoDir); err != nil {
		t.Fatalf("expected repo to stay in place: %v", err)
	}
}

// A skill an unpacked plugin bundle owns is refused with a code the dashboard
// translates, even forced; the other skills of a batch still go.
func TestUninstall_RefusesABundleSkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "owned")
	addSkill(t, src, "plain")
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("owned", &install.MetadataEntry{Source: "x", Bundle: "demo"})
	cfg := "bundles:\n  - name: demo\n    source: /nowhere\n"
	f, err := os.OpenFile(config.ConfigPath(), os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(cfg)
	f.Close()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/resources/owned?force=true", nil)
	req.SetPathValue("name", "owned")
	s.handleUninstallSkill(rr, req)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"error_code":"bundle_skill"`) {
		t.Fatalf("single: got %d %s; want 409 bundle_skill", rr.Code, rr.Body.String())
	}

	b, _ := json.Marshal(batchUninstallRequest{Names: []string{"owned", "plain"}, Force: true})
	rr = httptest.NewRecorder()
	s.handleBatchUninstall(rr, httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b)))
	var resp struct {
		Results []batchUninstallItemResult `json:"results"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 2 || resp.Results[0].Code != "bundle_skill" || resp.Results[0].Success || !resp.Results[1].Success {
		t.Fatalf("batch results = %+v; want owned refused with bundle_skill, plain removed", resp.Results)
	}
	if _, err := os.Stat(filepath.Join(src, "owned")); err != nil {
		t.Fatal("the bundle skill must stay in the source")
	}
}
