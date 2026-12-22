package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"skillshare/internal/config"
	"strings"
	"testing"
)

func listTargetListing(t *testing.T, s *Server, name string) *targetSkillListing {
	t.Helper()
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/targets", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Targets []targetItem `json:"targets"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	for _, it := range resp.Targets {
		if it.Name == name {
			return it.SkillListing
		}
	}
	t.Fatalf("no target %s in %s", name, rr.Body.String())
	return nil
}

// A budget the Agent's setting does not hold yet is written by the next sync.
func TestListTargets_SkillListingBudgetPendingUntilSync(t *testing.T) {
	s, _ := newListingSyncServer(t)
	l := listTargetListing(t, s, "claude")
	if l == nil || l.BudgetState != budgetPending || l.LimitSource != "listing_budget" || l.Limit != 60000 || l.LimitUnit != "chars" || l.Unit != "fraction" || l.Max != 1 {
		t.Fatalf("got %+v", l)
	}
	s.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/sync", strings.NewReader(`{}`)))
	if l := listTargetListing(t, s, "claude"); l.BudgetState != budgetApplied {
		t.Fatalf("after sync: %+v", l)
	}
}

// A value set outside skillshare is not replaced, so the budget is a conflict
// and the limit in use is the setting's.
func TestListTargets_SkillListingBudgetConflictsWithAValueSetOutside(t *testing.T) {
	s, claudeDir := newListingSyncServer(t)
	if err := os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(`{"skillListingBudgetFraction": 0.05}`), 0o644); err != nil {
		t.Fatal(err)
	}
	l := listTargetListing(t, s, "claude")
	if l.BudgetState != budgetConflict || l.LimitSource != "agent setting" || l.AgentValue == nil || *l.AgentValue != 0.05 {
		t.Fatalf("got %+v", l)
	}
}

func TestUpdateTarget_SetsAndClearsTheListingBudget(t *testing.T) {
	s, _ := newListingSyncServer(t)
	if rr := patchTarget(t, s, `{"listing_budget":0.03}`); rr.Code != http.StatusOK {
		t.Fatalf("set: %d %s", rr.Code, rr.Body.String())
	}
	if b := s.cfg.Targets["claude"].Skills.ListingBudget; b == nil || *b != 0.03 {
		t.Fatalf("budget = %v", b)
	}
	if rr := patchTarget(t, s, `{"listing_budget":0}`); rr.Code != http.StatusOK {
		t.Fatalf("clear: %d %s", rr.Code, rr.Body.String())
	}
	if b := s.cfg.Targets["claude"].Skills.ListingBudget; b != nil {
		t.Fatalf("budget = %v after clearing", *b)
	}
	if l := listTargetListing(t, s, "claude"); l.Budget != nil || l.LimitSource != "default" {
		t.Fatalf("got %+v", l)
	}
}

func TestUpdateTarget_RejectsAListingBudgetOutOfRange(t *testing.T) {
	s, _ := newListingSyncServer(t)
	rr := patchTarget(t, s, `{"listing_budget":2}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "at most 1") {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if b := s.cfg.Targets["claude"].Skills.ListingBudget; b == nil || *b != 0.02 {
		t.Fatalf("budget changed to %v", b)
	}
}

// codex and universal write one Codex setting: different budgets on both are
// a disagreement sync writes neither of, not a value set outside skillshare.
func TestListTargets_SkillListingBudgetsDisagreeOnASharedSetting(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	s, _ := newListingSyncServer(t)
	codex, universal := 8000.0, 6000.0
	s.cfg.Targets["codex"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "codex"), ListingBudget: &codex}}
	s.cfg.Targets["universal"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "agents"), ListingBudget: &universal}}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"codex", "universal"} {
		if l := listTargetListing(t, s, name); l.BudgetState != budgetDisagree {
			t.Fatalf("%s: got %+v", name, l)
		}
	}
}

func TestUpdateTarget_RejectsAListingBudgetForAnAgentWithoutALimit(t *testing.T) {
	s, _ := newListingSyncServer(t)
	s.cfg.Targets["cursor"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "cursor")}}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/targets/cursor", strings.NewReader(`{"listing_budget":3}`)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if s.cfg.Targets["cursor"].Skills.ListingBudget != nil {
		t.Fatal("budget saved for an Agent without a limit")
	}
}

// In a project the budget is saved in the project's config and only changes
// the comparison.
func TestUpdateTarget_SavesAProjectListingBudget(t *testing.T) {
	s, _ := newListingSyncServer(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".skillshare", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	pcfg := &config.ProjectConfig{Targets: []config.ProjectTargetEntry{{Name: "claude"}}}
	if err := pcfg.Save(root); err != nil {
		t.Fatal(err)
	}
	s = NewProject(s.cfg, pcfg, root, "127.0.0.1:0", "", "")
	if rr := patchTarget(t, s, `{"listing_budget":0.01}`); rr.Code != http.StatusOK {
		t.Fatalf("set: %d %s", rr.Code, rr.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
	if err != nil || !strings.Contains(string(data), "listing_budget: 0.01") {
		t.Fatalf("project config = %s, %v", data, err)
	}
	if l := listTargetListing(t, s, "claude"); l.BudgetState != budgetCompare || l.LimitSource != "listing_budget" {
		t.Fatalf("got %+v", l)
	}
}

// A budget the next sync has yet to write is the target's own: a target that
// shares the setting still shows what the Agent reads now, as analyze does.
func TestListTargets_APendingSharedBudgetIsNotTheAgentsSettingYet(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	s, _ := newListingSyncServer(t)
	codex := 3000.0
	s.cfg.Targets["codex"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "codex"), ListingBudget: &codex}}
	s.cfg.Targets["universal"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "agents")}}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if l := listTargetListing(t, s, "codex"); l.BudgetState != budgetPending || l.Limit != 3000 {
		t.Fatalf("codex: %+v", l)
	}
	if l := listTargetListing(t, s, "universal"); l.LimitSource != "default" || l.Limit != 5440 {
		t.Fatalf("universal: %+v", l)
	}
}

// A managed project's tools that share one skills folder are one target, read
// by several Agents; its limit is the one of the Agent it names.
func TestAttachSkillListing_ASharedProjectFolderKeepsItsAgentsLimit(t *testing.T) {
	_, sourceDir := newTestServerWithTargets(t, nil)
	root := t.TempDir()
	data := "source: " + sourceDir + "\ntargets: {}\nprojects:\n  " + root + ":\n    targets: [antigravity, codex]\n    skills: {}\n"
	if err := os.WriteFile(os.Getenv("SKILLSHARE_CONFIG"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	var items []targetItem
	for name := range cfg.Targets {
		items = append(items, targetItem{Name: name})
	}
	attachSkillListing(items, cfg.Targets, false)
	limits := map[string]int{"antigravity": 20000, "codex": 5440}
	found := 0
	for _, it := range items {
		if l := it.SkillListing; l != nil {
			found++
			if l.Limit != limits[l.Agent] {
				t.Errorf("%s: agent %s with limit %v", it.Name, l.Agent, l.Limit)
			}
		}
	}
	if found == 0 {
		t.Fatalf("no target with a listing limit in %+v", items)
	}
}
