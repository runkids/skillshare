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

	"skillshare/internal/config"
	"skillshare/internal/install"
)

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

func TestHandleBatchUninstall_PruneByRelativePath(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "a/foo")
	addSkill(t, src, "b/foo")

	code, results := postBatchUninstall(t, s, true, "b/foo")
	if code != http.StatusOK || len(results) != 1 || !results[0].Success || !results[0].MovedToTrash || results[0].Name != "b/foo" {
		t.Fatalf("expected b/foo to move to trash, got %d: %+v", code, results)
	}
	if _, err := os.Stat(filepath.Join(src, "b/foo")); !os.IsNotExist(err) {
		t.Fatalf("expected b/foo to be gone, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "a/foo/SKILL.md")); err != nil {
		t.Fatalf("expected a/foo to remain: %v", err)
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

// Regression for #1921: the line left behind hid the user's own skill of the
// same name from Git.
func TestUninstall_ProjectSkillLeavesNoIgnoreLine(t *testing.T) {
	for _, tt := range []struct{ name, method, url, body string }{
		{"one", http.MethodDelete, "/api/resources/review", ""},
		{"batch", http.MethodPost, "/api/uninstall/batch", `{"names":["review"]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, root := newTestProjectServerWithExtras(t, nil)
			source := s.skillsSource()
			addSkill(t, source, "review")
			s.skillsStore = install.NewMetadataStore()
			ignore := filepath.Join(root, ".skillshare", ".gitignore")
			if err := install.UpdateGitIgnoreBatch(filepath.Dir(ignore), []string{"skills/review", "skills/other"}); err != nil {
				t.Fatal(err)
			}
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, httptest.NewRequest(tt.method, tt.url, strings.NewReader(tt.body)))
			if rr.Code != http.StatusOK {
				t.Fatalf("got %d %s", rr.Code, rr.Body.String())
			}
			data, err := os.ReadFile(ignore)
			if err != nil {
				t.Fatal(err)
			}
			if got := string(data); strings.Contains(got, "skills/review/") || !strings.Contains(got, "skills/other/") {
				t.Errorf(".gitignore after the uninstall:\n%s", got)
			}
		})
	}
}

// A tracked agent repo goes and comes back as a whole; one of its agents alone
// is refused, since that would leave the checkout with a deletion.
func TestHandleBatchUninstall_AgentRepo(t *testing.T) {
	s, _ := newTestServer(t)
	repo := filepath.Join(s.cfg.EffectiveAgentsSource(), "_org")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, repo)
	if err := os.WriteFile(filepath.Join(repo, "reviewer.md"), []byte("# Reviewer"), 0o644); err != nil {
		t.Fatal(err)
	}
	send := func(method, path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(method, path, bytes.NewReader(b)))
		return rr
	}
	uninstallAgent := func(name string, force bool) batchUninstallItemResult {
		var resp struct {
			Results []batchUninstallItemResult `json:"results"`
		}
		rr := send(http.MethodPost, "/api/uninstall/batch", batchUninstallRequest{Names: []string{name}, Kind: "agent", Force: force})
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || len(resp.Results) != 1 {
			t.Fatalf("unexpected response: %v (%s)", err, rr.Body)
		}
		return resp.Results[0]
	}

	if res := uninstallAgent("_org/reviewer", true); res.Success || !strings.Contains(res.Error, "uninstall the repo") {
		t.Errorf("one agent of the repo: %+v, want a refusal", res)
	}
	if rr := send(http.MethodDelete, "/api/resources/_org__reviewer.md?kind=agent", nil); rr.Code != http.StatusConflict {
		t.Errorf("single uninstall of an agent of the repo = %d %s, want 409", rr.Code, rr.Body)
	}
	if res := uninstallAgent("_org", false); res.Success || !strings.Contains(res.Error, "force") {
		t.Errorf("dirty repo: %+v, want a refusal that names force", res)
	}
	if res := uninstallAgent("_org", true); !res.Success {
		t.Fatalf("forced uninstall failed: %+v", res)
	}
	if _, err := os.Stat(repo); !os.IsNotExist(err) {
		t.Fatalf("the repo is still there: %v", err)
	}
	if rr := send(http.MethodPost, "/api/trash/_org/restore?kind=agent", nil); rr.Code != http.StatusOK {
		t.Fatalf("restore = %d %s", rr.Code, rr.Body)
	}
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		t.Errorf("restore did not bring the checkout back: %v", err)
	}
}
