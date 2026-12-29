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

	ssync "skillshare/internal/sync"
)

// The dashboard shows display_name when set: a claude.ai skill in a Claude target
// reads "skill-creator (claude.ai)", while name keeps the full identity.
func TestHandleAnalyze_LabelsClaudeAISkills(t *testing.T) {
	claudeDir := filepath.Join(t.TempDir(), "claude")
	s, src := newTestServerWithTargets(t, map[string]string{"claude": claudeDir})
	addSkill(t, src, "skill-creator")
	synced := filepath.Join(claudeDir, "synced", "org_user", "skill-creator")
	os.MkdirAll(synced, 0755)
	os.WriteFile(filepath.Join(synced, "SKILL.md"), []byte("---\nname: skill-creator\ndescription: d\n---\nbody"), 0644)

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
	got := map[string]string{}
	for _, tgt := range resp.Targets {
		for _, sk := range tgt.Skills {
			got[sk.Name] = sk.DisplayName
		}
	}
	want := map[string]string{"synced__org_user__skill-creator": "skill-creator (claude.ai)", "skill-creator": ""}
	for name, label := range want {
		if l, ok := got[name]; !ok || l != label {
			t.Errorf("skill %q: display_name = %q (present %v), want %q; all: %v", name, l, ok, label, got)
		}
	}
}

// Usage is read from the agent's own session logs: a Claude target reports how often
// each skill was loaded, and a target whose tool keeps no such log reports nothing.
func TestHandleAnalyze_ReportsSkillUsage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	claudeDir := filepath.Join(home, ".claude", "skills")
	s, src := newTestServerWithTargets(t, map[string]string{"claude": claudeDir, "cursor": filepath.Join(home, ".cursor", "skills")})
	addSkill(t, src, "used")
	addSkill(t, src, "idle")
	log := filepath.Join(home, ".claude", "projects", "p", "session.jsonl")
	os.MkdirAll(filepath.Dir(log), 0755)
	os.WriteFile(log, []byte(`{"type":"user","isMeta":true,"uuid":"a","sourceToolUseID":"toolu_1","timestamp":"`+
		time.Now().UTC().Format(time.RFC3339)+`","message":{"content":[{"type":"text","text":"Base directory for this skill: `+
		filepath.Join(claudeDir, "used")+`\n\nSteps."}]}}`+"\n"), 0644)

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
	for _, tgt := range resp.Targets {
		if tgt.Name == "cursor" {
			if tgt.Usage != nil || tgt.Skills[0].Usage != nil {
				t.Errorf("cursor carries usage: %+v", tgt.Usage)
			}
			continue
		}
		if tgt.Usage == nil || tgt.Usage.UnusedSkills != 1 || !tgt.Usage.Who {
			t.Fatalf("claude usage = %+v", tgt.Usage)
		}
		for _, sk := range tgt.Skills {
			want := map[string]int{"used": 1, "idle": 0}[sk.Name]
			if sk.Usage == nil || sk.Usage.Count != want || sk.Usage.ByAgent != want {
				t.Errorf("%s usage = %+v, want count %d", sk.Name, sk.Usage, want)
			}
		}
	}
	if len(resp.Targets) != 2 {
		t.Fatalf("targets = %d, want 2", len(resp.Targets))
	}
}

// The Sync page's budget warning names the unused skills the last analyze counted,
// and reads no session log itself.
func TestComputeContextCost_NamesUnusedSkillsFromTheLastAnalyze(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	claudeDir := filepath.Join(home, ".claude", "skills")
	s, src := newTestServerWithTargets(t, map[string]string{"claude": claudeDir})
	addSkill(t, src, "used")
	addSkill(t, src, "idle")
	log := filepath.Join(home, ".claude", "projects", "p", "session.jsonl")
	os.MkdirAll(filepath.Dir(log), 0755)
	os.WriteFile(log, []byte(`{"type":"user","isMeta":true,"uuid":"a","timestamp":"`+
		time.Now().UTC().Format(time.RFC3339)+`","message":{"content":[{"type":"text","text":"Base directory for this skill: `+
		filepath.Join(claudeDir, "used")+`"}]}}`+"\n"), 0644)
	discovered, err := ssync.DiscoverSourceSkillsForAnalyze(s.cfg.EffectiveSkillsSource(), nil, s.skillsWalk())
	if err != nil {
		t.Fatal(err)
	}
	unused := func() string {
		// Set each time: a request reloads the config from disk.
		budget := 1
		s.cfg.ContextBudget.WarnAlwaysLoadedTokens = &budget
		data, _ := json.Marshal(s.computeContextCost(discovered))
		return string(data)
	}

	if before := unused(); !strings.Contains(before, "always_loaded") || strings.Contains(before, "unused") {
		t.Fatalf("read the session logs before analyze did: %s", before)
	}
	s.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/analyze", nil))
	if after := unused(); !strings.Contains(after, `"unused_skills":1`) {
		t.Fatalf("no unused summary after analyze: %s", after)
	}
}

// The dashboard shows the skills before the session logs are read, then with the counts
// the last full answer left.
func TestHandleAnalyze_CachedUsageReadsNoLog(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	claudeDir := filepath.Join(home, ".claude", "skills")
	s, src := newTestServerWithTargets(t, map[string]string{"claude": claudeDir})
	addSkill(t, src, "used")
	log := filepath.Join(home, ".claude", "projects", "p", "session.jsonl")
	os.MkdirAll(filepath.Dir(log), 0755)
	os.WriteFile(log, []byte(`{"type":"user","isMeta":true,"uuid":"a","timestamp":"`+
		time.Now().UTC().Format(time.RFC3339)+`","message":{"content":[{"type":"text","text":"Base directory for this skill: `+
		filepath.Join(claudeDir, "used")+`"}]}}`+"\n"), 0644)
	skill := func(query string) analyzeSkillResponse {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/analyze"+query, nil))
		var resp struct {
			Targets []analyzeTargetResponse `json:"targets"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Targets) != 1 || len(resp.Targets[0].Skills) != 1 {
			t.Fatalf("%q: %s", query, rr.Body.String())
		}
		return resp.Targets[0].Skills[0]
	}

	if got := skill("?usage=cached"); got.Name != "used" || got.Usage != nil {
		t.Fatalf("before any count: %+v", got)
	}
	skill("")
	if got := skill("?usage=cached"); got.Usage == nil || got.Usage.Count != 1 {
		t.Fatalf("after a count: usage = %+v", got.Usage)
	}
}

// The dashboard shows the first target, and asks twice: targets that cost the same must
// not trade places between the answers.
func TestHandleAnalyze_OrdersEqualTargetsByName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	s, src := newTestServerWithTargets(t, map[string]string{
		"cursor": filepath.Join(home, "cursor"), "claude": filepath.Join(home, "claude"), "windsurf": filepath.Join(home, "windsurf"),
	})
	addSkill(t, src, "review")

	for range 20 {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/analyze?usage=cached", nil))
		var resp struct {
			Targets []analyzeTargetResponse `json:"targets"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, tgt := range resp.Targets {
			names = append(names, tgt.Name)
		}
		if got := strings.Join(names, " "); got != "claude cursor windsurf" {
			t.Fatalf("targets = %s", got)
		}
	}
}

// A listing within its limit is not a warning, but the target page still
// shows how much of the limit it uses.
func TestHandleAnalyze_ReportsListingUsageWithinTheLimit(t *testing.T) {
	s, _ := newListingSyncServer(t)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/analyze", nil))
	var resp struct {
		Targets []analyzeTargetResponse `json:"targets"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	for _, tgt := range resp.Targets {
		if tgt.Name != "claude" {
			continue
		}
		if len(tgt.SkillListing) != 0 || len(tgt.ListingUsage) != 1 || tgt.ListingUsage[0].Limit == 0 || tgt.ListingUsage[0].Listing > tgt.ListingUsage[0].Limit {
			t.Fatalf("skill_listing %+v, listing_usage %+v", tgt.SkillListing, tgt.ListingUsage)
		}
		return
	}
	t.Fatalf("no claude in %s", rr.Body.String())
}
