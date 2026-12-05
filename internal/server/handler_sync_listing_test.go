package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// newListingSyncServer is a server whose claude target sets
// skills.listing_budget, with Claude Code's settings in claudeDir.
func newListingSyncServer(t *testing.T) (s *Server, claudeDir string) {
	t.Helper()
	tmp := t.TempDir()
	sourceDir := filepath.Join(tmp, "skills")
	claudeDir = filepath.Join(tmp, "claude")
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(claudeDir, 0755)
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "data"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "xdg-config"))
	t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
	cfgPath := filepath.Join(tmp, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	os.MkdirAll(filepath.Dir(cfgPath), 0755)
	raw := "source: " + sourceDir + "\nmode: merge\ntargets:\n  claude:\n    skills:\n      path: " + filepath.Join(claudeDir, "skills") + "\n      listing_budget: 0.02\n"
	if err := os.WriteFile(cfgPath, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	s = New(cfg, "127.0.0.1:0", "", "")
	addSkill(t, sourceDir, "alpha")
	return s, claudeDir
}

func TestHandleSync_WritesTheSkillListingSetting(t *testing.T) {
	s, claudeDir := newListingSyncServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/sync", strings.NewReader(`{"dryRun":false}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		ListingSettings struct {
			Changes []struct {
				Action string `json:"action"`
				Value  string `json:"value"`
			} `json:"changes"`
		} `json:"listing_settings"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.ListingSettings.Changes) != 1 || resp.ListingSettings.Changes[0].Action != "add" {
		t.Fatalf("got %s", rr.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	if err != nil || !strings.Contains(string(data), `"skillListingBudgetFraction": 0.02`) {
		t.Fatalf("settings.json = %s, %v", data, err)
	}
}

// A settings file that cannot be read fails the dashboard's sync, as it fails
// the CLI's.
func TestHandleSync_FailsWhenTheListingSettingCannotBeRead(t *testing.T) {
	s, claudeDir := newListingSyncServer(t)
	if err := os.Mkdir(filepath.Join(claudeDir, "settings.json"), 0755); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/sync", strings.NewReader(`{"dryRun":false}`)))
	if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), "skill listing limit") {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
}

// The Context page reads the listing warning from analyze: only the target
// whose Agent has a known limit, and is over it, carries one.
func TestHandleAnalyze_ReportsTheSkillListingLimit(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	s, src := newTestServerWithTargets(t, map[string]string{
		"claude": filepath.Join(t.TempDir(), "claude"),
		"cursor": filepath.Join(t.TempDir(), "cursor"),
	})
	// 30 descriptions of 400 characters: ~3,000 tokens, over Claude Code's
	// default of 1% of a 200K window (2,000 tokens).
	for i := 0; i < 30; i++ {
		dir := filepath.Join(src, fmt.Sprintf("skill-%02d", i))
		os.MkdirAll(dir, 0755)
		md := fmt.Sprintf("---\nname: skill-%02d\ndescription: %s\n---\nbody", i, strings.Repeat("a", 400))
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(md), 0644)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/analyze", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Targets []analyzeTargetResponse `json:"targets"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	got := map[string]*analyzeTargetResponse{}
	for i := range resp.Targets {
		got[resp.Targets[i].Name] = &resp.Targets[i]
	}
	list := got["claude"].SkillListing
	if len(list) != 1 {
		t.Fatalf("claude skill_listing = %+v", list)
	}
	if w := list[0]; w.Unit != "tokens" || w.Limit != 2000 || w.Listing <= w.Limit || w.Setting != "skillListingBudgetFraction" {
		t.Fatalf("claude skill_listing = %+v", w)
	}
	if got["cursor"].SkillListing != nil {
		t.Fatalf("cursor has no known limit, got %+v", got["cursor"].SkillListing)
	}
}
