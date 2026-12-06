package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func postTargetExclude(t *testing.T, s *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/targets/exclude", strings.NewReader(body)))
	return rr
}

func excludeOf(s *Server, name string) []string {
	tc := s.cfg.Targets[name]
	return tc.SkillsConfig().Exclude
}

func addSkills(t *testing.T, src string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte("---\nname: x\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Turning a group off on one target writes each of its flat names once to that target alone (#1201).
func TestHandleTargetExclude_AddsNamesToOneTarget(t *testing.T) {
	tmp := t.TempDir()
	s, _ := newTestServerWithTargets(t, map[string]string{
		"claude": filepath.Join(tmp, "claude"),
		"cursor": filepath.Join(tmp, "cursor"),
	})
	body := `{"targets":["cursor"],"names":["tdd","matt-pocock__tdd"],"exclude":true}`
	for range 2 {
		if rr := postTargetExclude(t, s, body); rr.Code != http.StatusOK {
			t.Fatalf("got %d %s", rr.Code, rr.Body.String())
		}
	}

	if got := excludeOf(s, "cursor"); !slices.Equal(got, []string{"tdd", "matt-pocock__tdd"}) {
		t.Errorf("cursor exclude = %v", got)
	}
	if got := excludeOf(s, "claude"); len(got) != 0 {
		t.Errorf("claude exclude = %v, want untouched", got)
	}
	if saved, _ := os.ReadFile(config.ConfigPath()); !strings.Contains(string(saved), "matt-pocock__tdd") {
		t.Errorf("exclude was not saved:\n%s", saved)
	}
}

// Turning it back on removes only the names the switch wrote; a pattern the user wrote stays,
// and the skills it still keeps out are counted so the dashboard can say why.
func TestHandleTargetExclude_RemovesOnlyItsOwnNames(t *testing.T) {
	tmp := t.TempDir()
	s, src := newTestServerWithTargets(t, map[string]string{"cursor": filepath.Join(tmp, "cursor")})
	addSkills(t, src, "tdd", "matt-pocock/tdd")
	tc := s.cfg.Targets["cursor"]
	tc.EnsureSkills().Exclude = []string{"matt-*", "tdd"}
	s.cfg.Targets["cursor"] = tc
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}

	rr := postTargetExclude(t, s, `{"targets":["cursor"],"names":["tdd","matt-pocock__tdd"],"exclude":false}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if got := excludeOf(s, "cursor"); !slices.Equal(got, []string{"matt-*"}) {
		t.Errorf("cursor exclude = %v, want the user's pattern alone", got)
	}
	var res struct {
		Kept map[string]int `json:"kept"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil || res.Kept["cursor"] != 1 {
		t.Errorf("kept = %v (%v), want cursor: 1", res.Kept, err)
	}
}

// Filters do not apply to a symlink-mode target, so an exclude there would change nothing.
func TestHandleTargetExclude_RejectsSymlinkTarget(t *testing.T) {
	tmp := t.TempDir()
	s, _ := newTestServerWithTargets(t, map[string]string{"cursor": filepath.Join(tmp, "cursor")})
	tc := s.cfg.Targets["cursor"]
	tc.EnsureSkills().Mode = "symlink"
	s.cfg.Targets["cursor"] = tc
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}

	if rr := postTargetExclude(t, s, `{"targets":["cursor"],"names":["tdd"],"exclude":true}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("got %d %s, want 400", rr.Code, rr.Body.String())
	}
	if got := excludeOf(s, "cursor"); len(got) != 0 {
		t.Errorf("cursor exclude = %v, want untouched", got)
	}
}

func TestHandleTargetExclude_ProjectModeWritesProjectConfig(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/targets", strings.NewReader(`{"name":"cursor"}`)))
	if rr.Code != http.StatusOK {
		t.Fatalf("add: got %d %s", rr.Code, rr.Body.String())
	}

	if rr := postTargetExclude(t, s, `{"targets":["cursor"],"names":["tdd"],"exclude":true}`); rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	saved, _ := os.ReadFile(config.ProjectConfigPath(root))
	if !strings.Contains(string(saved), "- tdd") {
		t.Errorf("project config lacks the exclude:\n%s", saved)
	}
}

// Like the switch on a skill's page, turning a group on adds the names an include list misses.
func TestHandleTargetExclude_TurningOnAddsToIncludeList(t *testing.T) {
	tmp := t.TempDir()
	s, _ := newTestServerWithTargets(t, map[string]string{"cursor": filepath.Join(tmp, "cursor")})
	tc := s.cfg.Targets["cursor"]
	tc.EnsureSkills().Include = []string{"t*"}
	s.cfg.Targets["cursor"] = tc
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}

	if rr := postTargetExclude(t, s, `{"targets":["cursor"],"names":["tdd","matt-pocock__tdd"],"exclude":false}`); rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	tc = s.cfg.Targets["cursor"]
	if got := tc.SkillsConfig().Include; !slices.Equal(got, []string{"t*", "matt-pocock__tdd"}) {
		t.Errorf("cursor include = %v", got)
	}
}

// A skill whose own targets field leaves the target out is not "kept out by another rule": the
// panel already counts it out and locks the switch, so a warning about it would be noise.
func TestHandleTargetExclude_KeptSkipsTargetsField(t *testing.T) {
	tmp := t.TempDir()
	s, src := newTestServerWithTargets(t, map[string]string{"cursor": filepath.Join(tmp, "cursor")})
	addSkills(t, src, "tdd")
	if err := os.MkdirAll(filepath.Join(src, "only-claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "only-claude", "SKILL.md"), []byte("---\nname: x\ntargets: [claude]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rr := postTargetExclude(t, s, `{"targets":["cursor"],"names":["tdd","only-claude"],"exclude":false}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	var res struct {
		Kept map[string]int `json:"kept"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil || res.Kept["cursor"] != 0 {
		t.Errorf("kept = %v (%v), want cursor: 0", res.Kept, err)
	}
}

// Targets writing one skills folder must keep the same filters, or each sync undoes the other's:
// switching one of them writes the others too.
func TestHandleTargetExclude_WritesTargetsSharingTheFolder(t *testing.T) {
	tmp := t.TempDir()
	shared := filepath.Join(tmp, "agents")
	s, _ := newTestServerWithTargets(t, map[string]string{
		"amp":       shared,
		"universal": shared,
		"claude":    filepath.Join(tmp, "claude"),
	})

	if rr := postTargetExclude(t, s, `{"targets":["amp"],"names":["tdd"],"exclude":true}`); rr.Code != http.StatusOK {
		t.Fatalf("got %d %s", rr.Code, rr.Body.String())
	}
	if got := excludeOf(s, "universal"); !slices.Equal(got, []string{"tdd"}) {
		t.Errorf("universal exclude = %v, want [tdd] like amp", got)
	}
	if got := excludeOf(s, "claude"); len(got) != 0 {
		t.Errorf("claude exclude = %v, want untouched", got)
	}
}

// Every target is checked before any is written: one refused target leaves the others as they were.
func TestHandleTargetExclude_RefusesWithoutWriting(t *testing.T) {
	tmp := t.TempDir()
	s, _ := newTestServerWithTargets(t, map[string]string{
		"claude": filepath.Join(tmp, "claude"),
		"cursor": filepath.Join(tmp, "cursor"),
	})
	off := s.cfg.Targets["cursor"]
	off.EnsureSkills().SetEnabled(false)
	s.cfg.Targets["cursor"] = off
	if err := s.saveAndReloadConfig(); err != nil {
		t.Fatal(err)
	}

	for _, body := range []string{
		`{"targets":["claude","nope"],"names":["tdd"],"exclude":true}`,
		`{"targets":["claude","cursor"],"names":["tdd"],"exclude":true}`,
	} {
		if rr := postTargetExclude(t, s, body); rr.Code < 400 {
			t.Errorf("%s: got %d, want refused", body, rr.Code)
		}
	}
	if got := excludeOf(s, "claude"); len(got) != 0 {
		t.Errorf("claude exclude = %v, want untouched", got)
	}
}
