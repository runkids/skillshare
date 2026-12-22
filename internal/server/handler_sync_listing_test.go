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
	// The skills synced before the key failed, and the body says so.
	var resp struct {
		Results      []struct{ Target string } `json:"results"`
		ListingError string                    `json:"listing_error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 1 || resp.Results[0].Target != "claude" || !strings.Contains(resp.ListingError, "skill listing limit") {
		t.Fatalf("got %s", rr.Body.String())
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
	// 100 descriptions of 400 characters: over Claude Code's default of 1% of
	// a 1M window (30,000 characters).
	for i := 0; i < 100; i++ {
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
	if w := list[0]; w.Unit != "chars" || w.Limit != 30000 || w.Listing <= w.Limit || w.Setting != "skillListingBudgetFraction" {
		t.Fatalf("claude skill_listing = %+v", w)
	}
	if got["cursor"].SkillListing != nil {
		t.Fatalf("cursor has no known limit, got %+v", got["cursor"].SkillListing)
	}
}

func TestAttachListing_ShowsOneSharedLimitOnEveryTargetAndSkipsManualOnly(t *testing.T) {
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	// 100 skills of 400 characters, ~100 tokens: over Codex's 5,440 tokens and
	// Claude Code's 30,000 characters.
	skills := func(manualOnly int) []analyzeSkillResponse {
		list := make([]analyzeSkillResponse, 100)
		for i := range list {
			list[i] = analyzeSkillResponse{Name: fmt.Sprintf("s%02d", i), DescriptionChars: 400, DescriptionTokens: 100, manualOnly: i < manualOnly}
		}
		return list
	}
	dir := t.TempDir()
	targets := config.WithSharedSkillsTargets(map[string]config.TargetConfig{
		"codex":     {Skills: &config.ResourceTargetConfig{Path: dir}},
		"universal": {Skills: &config.ResourceTargetConfig{Path: dir}},
		"claude":    {},
	}, "merge")
	entries := []analyzeTargetResponse{
		{Name: "codex", Skills: skills(0)},
		{Name: "universal", Skills: skills(0)},
		// With 35 manual-only skills Claude Code lists 26,000 characters.
		{Name: "claude", Skills: skills(35)},
	}
	attachListing(entries, targets, false, nil)
	codex, universal := entries[0].SkillListing, entries[1].SkillListing
	if len(codex) != 1 || len(universal) != 1 || codex[0].Target != "codex" || universal[0].Target != "codex" {
		t.Fatalf("codex = %+v, universal = %+v", codex, universal)
	}
	if entries[2].SkillListing != nil {
		t.Fatalf("claude = %+v", entries[2].SkillListing)
	}
}

// A dashboard started in a project syncs the project only: the global
// target's listing_budget is not written to the Agent's user-wide settings.
func TestHandleSync_ProjectModeWritesNoListingSetting(t *testing.T) {
	s, claudeDir := newListingSyncServer(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".skillshare", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	pcfg := &config.ProjectConfig{Targets: []config.ProjectTargetEntry{{Name: "claude"}}}
	if err := pcfg.Save(root); err != nil {
		t.Fatal(err)
	}
	s = NewProject(s.cfg, pcfg, root, "127.0.0.1:0", "", "")

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/sync", strings.NewReader(`{"dryRun":false}`)))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "listing_settings") {
		t.Fatalf("project sync reported listing writes: %s", rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(claudeDir, "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("project sync wrote settings.json: %v", err)
	}
}
