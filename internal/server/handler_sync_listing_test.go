package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestHandleSync_WritesTheSkillListingSetting(t *testing.T) {
	tmp := t.TempDir()
	sourceDir := filepath.Join(tmp, "skills")
	claudeDir := filepath.Join(tmp, "claude")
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
	s := New(cfg, "127.0.0.1:0", "", "")
	addSkill(t, sourceDir, "alpha")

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
