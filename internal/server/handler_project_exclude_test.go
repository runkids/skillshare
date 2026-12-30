package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
)

// excludeProjectServer declares projects next to the source, each with the
// given skills settings (JSON, or "null" for skills off) for claude and codex.
func excludeProjectServer(t *testing.T, skills map[string]string, local ...string) (*Server, string, func(string) string) {
	t.Helper()
	s, src := newTestServer(t)
	rootOf := func(name string) string { return filepath.ToSlash(filepath.Join(filepath.Dir(src), name)) }
	for name, settings := range skills {
		if err := os.MkdirAll(rootOf(name), 0o755); err != nil {
			t.Fatal(err)
		}
		storage := "shared"
		if slices.Contains(local, name) {
			storage = "local"
		}
		body := `{"create":true,"storage":"` + storage + `","root":"` + rootOf(name) + `","targets":["claude","codex"],"skills":` + settings + `,"agents":{}}`
		if rr := projectRequest(t, s, http.MethodPut, "/api/projects", body); rr.Code != http.StatusOK {
			t.Fatalf("add %s: %d %s", name, rr.Code, rr.Body)
		}
	}
	return s, src, rootOf
}

func excludeInProjects(t *testing.T, s *Server, exclude bool, names []string, roots ...string) (int, map[string]int, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"projects": roots, "names": names, "exclude": exclude})
	rr := projectRequest(t, s, http.MethodPost, "/api/projects/exclude", string(body))
	var out struct{ Kept map[string]int }
	json.Unmarshal(rr.Body.Bytes(), &out)
	return rr.Code, out.Kept, rr.Body.String()
}

func projectSkills(t *testing.T, s *Server, root string) config.ResourceTargetConfig {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if skills := cfg.Projects[root].Skills; skills != nil {
		return *skills
	}
	return config.ResourceTargetConfig{}
}

// One switch changes the skills of several projects at once, each in the file
// that declares it, and leaves the other settings and projects alone (#2199).
func TestHandleProjectExclude_WritesEachProjectInItsOwnFile(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{
		"web": `{"mode":"copy","exclude":["legacy-*"]}`, "api": `{}`, "docs": `{}`,
	}, "api")

	for range 2 {
		if code, _, body := excludeInProjects(t, s, true, []string{"tdd", "b[2]"}, root("web"), root("api")); code != http.StatusOK {
			t.Fatalf("got %d %s", code, body)
		}
	}

	if got := projectSkills(t, s, root("web")); got.Mode != "copy" || !slices.Equal(got.Exclude, []string{"legacy-*", "tdd", "b[[]2]"}) {
		t.Errorf("web skills = %+v", got)
	}
	if got := projectSkills(t, s, root("docs")); len(got.Exclude) != 0 {
		t.Errorf("docs exclude = %v, want untouched", got.Exclude)
	}
	if s.cfg.Projects[root("web")].Agents == nil {
		t.Error("web lost its agents settings")
	}
	shared, _ := os.ReadFile(config.ConfigPath())
	localPath, _ := config.LocalProjectsPath(config.ConfigPath())
	local, _ := os.ReadFile(localPath)
	if strings.Count(string(shared), "- tdd") != 1 || strings.Contains(string(shared), "/api:") {
		t.Errorf("config.yaml:\n%s", shared)
	}
	if strings.Count(string(local), "- tdd") != 1 || strings.Contains(string(local), "/web:") {
		t.Errorf("local projects:\n%s", local)
	}
}

// Turning on takes off only the exact names and widens an include list that misses them.
func TestHandleProjectExclude_TurnsOn(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{"web": `{"include":["docs"],"exclude":["legacy-*","b[2]","tdd"]}`})

	// b[2] as the user wrote it is a pattern for b2, not the skill named b[2].
	if code, _, body := excludeInProjects(t, s, false, []string{"tdd", "docs", "b[2]"}, root("web")); code != http.StatusOK {
		t.Fatalf("got %d %s", code, body)
	}

	got := projectSkills(t, s, root("web"))
	if !slices.Equal(got.Exclude, []string{"legacy-*", "b[2]"}) || !slices.Equal(got.Include, []string{"docs", "tdd", "b[[]2]"}) {
		t.Errorf("skills = %+v", got)
	}
}

// Turning off leaves the include list alone and reports nothing as kept out;
// the server's own config follows the file.
func TestHandleProjectExclude_TurnsOff(t *testing.T) {
	s, src, root := excludeProjectServer(t, map[string]string{"web": `{"include":["docs"]}`})
	addSkills(t, src, "tdd")

	code, kept, body := excludeInProjects(t, s, true, []string{"tdd"}, root("web"))

	if code != http.StatusOK || kept != nil {
		t.Fatalf("got %d %s", code, body)
	}
	if got := projectSkills(t, s, root("web")); !slices.Equal(got.Include, []string{"docs"}) {
		t.Errorf("include = %v, want untouched", got.Include)
	}
	claude := s.cfg.Targets["web@claude"]
	if got := claude.SkillsConfig().Exclude; !slices.Equal(got, []string{"tdd"}) {
		t.Errorf("web@claude exclude in memory = %v", got)
	}
}

// Projects belong to the global config.
func TestHandleProjectExclude_RefusesProjectMode(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)

	if code, _, body := excludeInProjects(t, s, true, []string{"tdd"}, "/any"); code != http.StatusBadRequest {
		t.Errorf("got %d %s, want 400", code, body)
	}
}

// A request that names nothing is an error, not an empty success.
func TestHandleProjectExclude_NeedsProjectsAndNames(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{"web": `{}`})

	if code, _, body := excludeInProjects(t, s, true, nil, root("web")); code != http.StatusBadRequest {
		t.Errorf("no names: got %d %s, want 400", code, body)
	}
	if code, _, body := excludeInProjects(t, s, true, []string{"tdd"}); code != http.StatusBadRequest {
		t.Errorf("no projects: got %d %s, want 400", code, body)
	}
}

// It waits for a command that is changing the projects, and keeps what that wrote.
func TestHandleProjectExclude_WaitsForAnotherWriter(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{"web": `{}`})
	release, err := projects.LockConfig(t.Context(), config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	done := make(chan int, 1)
	go func() {
		code, _, _ := excludeInProjects(t, s, true, []string{"tdd"}, root("api"))
		done <- code
	}()

	select {
	case code := <-done:
		t.Fatalf("answered %d while the config was locked", code)
	case <-time.After(150 * time.Millisecond):
	}
	// The other command adds the project this request is about.
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root("api"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg.Projects[root("api")] = cfg.Projects[root("web")]
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	release()

	if code := <-done; code != http.StatusOK {
		t.Fatalf("got %d", code)
	}
	if got := projectSkills(t, s, root("api")); !slices.Equal(got.Exclude, []string{"tdd"}) {
		t.Errorf("api exclude = %v", got.Exclude)
	}
}

// Nothing is written when one of the projects cannot take the change.
func TestHandleProjectExclude_RefusesTheWholeRequest(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{"web": `{}`, "off": `null`, "linked": `{"mode":"symlink"}`})
	before, _ := os.ReadFile(config.ConfigPath())

	for other, want := range map[string]int{
		root("off"): http.StatusBadRequest, root("linked"): http.StatusBadRequest, root("gone"): http.StatusNotFound,
	} {
		if code, _, body := excludeInProjects(t, s, true, []string{"tdd"}, root("web"), other); code != want {
			t.Errorf("%s: got %d %s, want %d", other, code, body, want)
		}
	}

	if after, _ := os.ReadFile(config.ConfigPath()); string(after) != string(before) {
		t.Errorf("config changed:\n%s\nwas:\n%s", after, before)
	}
}

// A project without a mode of its own follows the global one.
func TestHandleProjectExclude_RefusesInheritedSymlinkMode(t *testing.T) {
	s, _, root := excludeProjectServer(t, map[string]string{"web": `{}`})
	s.cfg.Mode = "symlink"
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}

	if code, _, body := excludeInProjects(t, s, true, []string{"tdd"}, root("web")); code != http.StatusBadRequest || !strings.Contains(body, "symlink") {
		t.Errorf("got %d %s", code, body)
	}
}

// kept counts each skill a pattern still keeps out once per project, however
// many tools the project has, and a skill's own targets field does not hide it.
func TestHandleProjectExclude_CountsWhatAPatternKeepsOut(t *testing.T) {
	s, src, root := excludeProjectServer(t, map[string]string{"web": `{"exclude":["x-*"]}`, "api": `{}`})
	addSkills(t, src, "x-both", "plain", "x-not-asked")
	for name, targets := range map[string]string{"x-claude": "claude", "x-codex": "codex"} {
		if err := os.MkdirAll(filepath.Join(src, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name, "SKILL.md"), []byte("---\nname: x\nmetadata:\n  targets: ["+targets+"]\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	code, kept, body := excludeInProjects(t, s, false, []string{"x-both", "x-claude", "x-codex", "plain"}, root("web"), root("api"))

	if code != http.StatusOK || len(kept) != 1 || kept[root("web")] != 3 {
		t.Errorf("got %d %s, want kept 3 for web alone", code, body)
	}
}
