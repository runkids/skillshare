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
	if l == nil || l.BudgetState != budgetPending || l.LimitSource != "listing_budget" || l.Limit != 4000 || l.Unit != "fraction" || l.Max != 1 {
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
