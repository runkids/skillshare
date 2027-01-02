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
	"skillshare/internal/skillpkg"
	syncpkg "skillshare/internal/sync"
)

func TestHandleGetConfig(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]any
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if resp["raw"] == nil || resp["raw"] == "" {
		t.Error("expected non-empty raw config")
	}
	if resp["revision"] != skillpkg.Digest([]byte(resp["raw"].(string))) {
		t.Error("revision does not match raw config")
	}
	if resp["config"] == nil {
		t.Error("expected config object in response")
	}
}

func TestHandleAvailableTargets(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/config/available-targets", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Targets []map[string]any `json:"targets"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if len(resp.Targets) == 0 {
		t.Error("expected at least 1 available target")
	}
}

func TestHandleAvailableTargets_CodexDetectedViaInstallDir(t *testing.T) {
	// codex writes to universal's ~/.agents/skills, so only ~/.codex tells the
	// dashboard whether Codex is installed.
	home := t.TempDir()
	t.Setenv("HOME", home) // newTestServer only sets HOME when it is unset
	os.MkdirAll(filepath.Join(home, ".agents"), 0755)

	t.Setenv("USERPROFILE", home)
	s, _ := newTestServer(t)
	if availableTargetDetected(t, s, "codex") {
		t.Error("codex detected = true with only ~/.agents present, want false")
	}

	os.MkdirAll(filepath.Join(home, ".codex"), 0755)
	if !availableTargetDetected(t, s, "codex") {
		t.Error("codex detected = false with ~/.codex present, want true")
	}
}

func TestHandleAvailableTargets_GeminiCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", home)
	t.Setenv("GEMINI_CLI_HOME", "")
	if err := os.MkdirAll(filepath.Join(home, ".gemini", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	s, _ := newTestServer(t)
	if availableTargetDetected(t, s, "gemini") {
		t.Error("shared skills alone should not identify Gemini CLI")
	}
	if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if !availableTargetDetected(t, s, "gemini") {
		t.Error("Gemini CLI installation marker was ignored")
	}

	t.Run("project mode ignores custom GEMINI_CLI_HOME", func(t *testing.T) {
		ps, projectRoot := newTestProjectServerWithExtras(t, nil)
		t.Chdir(projectRoot)
		t.Setenv("GEMINI_CLI_HOME", t.TempDir())
		if err := os.MkdirAll(filepath.Join(projectRoot, ".gemini"), 0755); err != nil {
			t.Fatal(err)
		}
		if !availableTargetDetected(t, ps, "gemini") {
			t.Error("project mode gemini with .gemini/ should stay detected even with custom GEMINI_CLI_HOME")
		}
	})
}

func availableTargetDetected(t *testing.T, s *Server, name string) bool {
	t.Helper()
	rr := serve(t, s, http.MethodGet, "/api/config/available-targets", "")
	var resp struct {
		Targets []struct {
			Name     string
			Detected bool
		}
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	for _, target := range resp.Targets {
		if target.Name == name {
			return target.Detected
		}
	}
	t.Fatalf("%s missing from available targets", name)
	return false
}

func TestHandlePutConfig_InvalidJSON(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader("not json"))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutConfig_InvalidYAML(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"raw":"invalid: [yaml: content"}`
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutConfig_Revision(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		stale, symlink, relative, omitRevision bool
	}{
		{name: "stale", stale: true},
		{name: "regular"},
		{name: "symlink", symlink: true},
		{name: "relative SKILLSHARE_CONFIG", relative: true},
		{name: "without revision", omitRevision: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newTestServer(t)
			if tc.relative {
				t.Chdir(filepath.Dir(s.configPath()))
				t.Setenv("SKILLSHARE_CONFIG", "config.yaml")
			}
			path := s.configPath()
			if tc.symlink {
				path = filepath.Join(t.TempDir(), "linked.yaml")
				if err := os.Rename(s.configPath(), path); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path, s.configPath()); err != nil {
					t.Fatal(err)
				}
				// The save resolves the whole path, and macOS links its temporary folder.
				resolved, err := filepath.EvalSymlinks(path)
				if err != nil {
					t.Fatal(err)
				}
				path = resolved
			}
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			edited := string(original) + "# edit\n"
			payload := map[string]string{"raw": edited}
			if tc.omitRevision {
				payload["raw"] = string(original)
			} else {
				payload["revision"] = skillpkg.Digest(original)
			}
			newer := string(original) + "# other writer\n"
			if tc.stale {
				if err := os.WriteFile(path, []byte(newer), 0644); err != nil {
					t.Fatal(err)
				}
			}
			body, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body))
			resp := decodeBody[struct {
				Success bool   `json:"success"`
				Code    string `json:"error_code"`
			}](t, rr)
			if tc.stale {
				if rr.Code != http.StatusConflict || resp.Code != "config_changed" {
					t.Fatalf("expected 409 config_changed, got %d: %s", rr.Code, rr.Body.String())
				}
				if got, err := os.ReadFile(path); err != nil || string(got) != newer {
					t.Fatalf("config changed: %q, %v", got, err)
				}
				return
			}
			if rr.Code != http.StatusOK || !resp.Success {
				t.Fatalf("expected 200 with success true, got %d: %s", rr.Code, rr.Body.String())
			}
			if tc.omitRevision {
				return
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != edited {
				t.Fatalf("saved config: %q, %v", got, err)
			}
			if v := assertKeptVersion(t, path, string(original)); v.Reason != syncpkg.BackupReasonEdit {
				t.Fatalf("unexpected backup reason: %q", v.Reason)
			}
		})
	}
}

// Without a copy of the current file, a save must not replace it.
// OpenCode does not read @import lines. A saved import must not stop an unrelated edit of
// the config text; one that the edit adds is refused.
func TestHandlePutConfig_ImportTheToolCannotRead(t *testing.T) {
	for _, tc := range []struct {
		name  string
		saved bool
		want  int
	}{{"saved before", true, http.StatusOK}, {"added", false, http.StatusBadRequest}} {
		t.Run(tc.name, func(t *testing.T) {
			s, home := newInstructionsServer(t)
			moved := filepath.Join(home, "moved")
			raw := readFile(t, s.configPath())
			extra := "extras:\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: " + moved + "\n        mode: import\n"
			if tc.saved {
				raw += extra
				if err := os.WriteFile(s.configPath(), []byte(raw), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("OPENCODE_CONFIG_DIR", moved)
			edited := raw + "target_naming: flat\n"
			if !tc.saved {
				edited += extra
			}
			body, _ := json.Marshal(map[string]string{"raw": edited})
			if rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body)); rr.Code != tc.want {
				t.Errorf("status %d %s, want %d", rr.Code, rr.Body.String(), tc.want)
			}
		})
	}
}

func TestHandlePutConfig_BackupFailureKeepsConfig(t *testing.T) {
	s, _ := newTestServer(t)
	original, err := os.ReadFile(s.configPath())
	if err != nil {
		t.Fatal(err)
	}
	// A file where the history folder goes makes every backup fail.
	if err := os.MkdirAll(config.StateDir(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config.StateDir(), "extras"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]string{"raw": string(original) + "# edit\n"})
	if err != nil {
		t.Fatal(err)
	}
	if rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body)); rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
	if got, err := os.ReadFile(s.configPath()); err != nil || string(got) != string(original) {
		t.Fatalf("config changed: %q, %v", got, err)
	}
}

func TestHandlePutConfig_InvalidSource_400(t *testing.T) {
	s, _ := newTestServer(t)
	body := `{"raw":"source: /nonexistent/path\nmode: merge\ntargets: {}\n"}`
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutConfig_InvalidMode_400(t *testing.T) {
	s, sourceDir := newTestServer(t)
	body := `{"raw":"source: ` + sourceDir + `\nmode: invalid\ntargets: {}\n"}`
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePatchConfig_SavesModeAndLogLimit(t *testing.T) {
	s, _ := newTestServer(t)

	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/api/config", strings.NewReader(body))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)
		return rr
	}

	if rr := patch(`{"mode":"nonsense"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for an unknown mode, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when nothing is sent, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := patch(`{"mode":"copy","logMaxEntries":500}`); rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != "copy" {
		t.Fatalf("expected the saved mode to be copy, got %q", cfg.Mode)
	}
	if cfg.Log.MaxEntries == nil || *cfg.Log.MaxEntries != 500 {
		t.Fatalf("expected the saved log limit to be 500, got %v", cfg.Log.MaxEntries)
	}
}

func TestHandlePatchConfig_ModeKeepsInheritedPrefixedNamingValid(t *testing.T) {
	s, _ := newTestServerWithTargets(t, map[string]string{"claude": filepath.Join(t.TempDir(), "skills")})
	patch := func(url, body string) int {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, url, strings.NewReader(body)))
		return rr.Code
	}

	if code := patch("/api/config", `{"mode":"copy"}`); code != http.StatusOK {
		t.Fatalf("set copy: got %d", code)
	}
	if code := patch("/api/targets/claude", `{"target_naming":"prefixed"}`); code != http.StatusOK {
		t.Fatalf("set prefixed on a target inheriting copy: got %d", code)
	}
	if code := patch("/api/config", `{"mode":"merge"}`); code != http.StatusBadRequest {
		t.Fatalf("global merge under an inheriting prefixed target: got %d, want 400", code)
	}
}

func TestHandlePutConfig_InvalidHooks_400(t *testing.T) {
	s, sourceDir := newTestServer(t)
	body := `{"raw":"source: ` + sourceDir + `\nmode: merge\ntargets: {}\nhooks:\n  entries:\n    guard:\n      bindings:\n        nosuchagent:\n          events: {}\n"}`
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutConfig_ProjectHooksProjects_400(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	body := `{"raw":"targets: [claude]\nhooks:\n  projects:\n    /work/app:\n      entries: {}\n"}`
	req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "hooks.projects") {
		t.Errorf("expected 400 naming hooks.projects, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleConfigSaveAcceptsAccountHooks(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprint(project), func(t *testing.T) {
			var s *Server
			if project {
				s, _ = newTestProjectServerWithExtras(t, nil)
			} else {
				s, _ = newTestServer(t)
			}
			home := hooksTestHome(t)
			if err := os.MkdirAll(filepath.Join(home, "skills"), 0755); err != nil {
				t.Fatal(err)
			}
			raw := "source: " + filepath.Join(home, "skills") + "\ntargets:\n  codex-2:\n    agent: codex\n    config_dir: " + filepath.Join(home, ".codex-2") + "\n    skills: {enabled: false}\nhooks:\n  entries:\n    x:\n      bindings:\n        codex-2:\n          events: {Stop: [{hooks: [{type: command, command: x}]}]}\n"
			if project {
				raw = "targets: []\nhooks:\n  entries:\n    x:\n      bindings:\n        codex-2:\n          events: {Stop: [{hooks: [{type: command, command: x}]}]}\n"
			}
			body, _ := json.Marshal(map[string]string{"raw": raw})
			w := httptest.NewRecorder()
			s.handlePutConfig(w, httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(string(body))))
			if project {
				if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "unsupported Agent") {
					t.Fatalf("%d %s", w.Code, w.Body)
				}
			} else if w.Code != http.StatusOK {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
		})
	}
}

func TestHandlePutConfig_ProjectLinkOutOfTheProject_400(t *testing.T) {
	s, projectRoot := newTestProjectServerWithExtras(t, nil)
	outside := filepath.Join(t.TempDir(), "elsewhere.yaml")
	os.WriteFile(outside, []byte("targets: []\n"), 0644)
	link := config.ProjectConfigPath(projectRoot)
	os.Remove(link)
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	body := `{"raw":"targets: [claude]\n"}`
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body)))

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "outside the project") {
		t.Errorf("expected 400 naming the link, got %d: %s", rr.Code, rr.Body.String())
	}
	if data, _ := os.ReadFile(outside); string(data) != "targets: []\n" {
		t.Errorf("file outside the project was written:\n%s", data)
	}
}

func TestHandlePatchConfig_ModeKeepsUnexpandedProjectPrefixedNamingValid(t *testing.T) {
	s, _ := newTestServer(t)
	// The project folder is missing, so the project expands into no target yet.
	s.cfg.Mode = "copy"
	s.cfg.Projects = map[string]config.ManagedProject{
		filepath.Join(t.TempDir(), "gone"): {Skills: &config.ResourceTargetConfig{TargetNaming: "prefixed"}},
	}
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/config", strings.NewReader(`{"mode":"merge"}`)))
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "requires copy mode") {
		t.Fatalf("global merge under a project inheriting prefixed: got %d %s, want 400", rr.Code, rr.Body.String())
	}
}

// Removing an unrelated project is refused, not failed, while a duplicate hides in config.yaml.
func TestHandleDeleteProject_HiddenSharedDuplicate(t *testing.T) {
	s, src := newTestServer(t)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := filepath.Join(filepath.Dir(src), "app")
	addProjectIn(t, s, root, "local")
	const entry = "    name: %s\n    targets: [claude]\n    skills: {}\n"
	raw := "source: " + src + "\nmode: merge\ntargets: {}\nprojects:\n  " + root + ":\n" + fmt.Sprintf(entry, "same") + "  " + root + "-two:\n" + fmt.Sprintf(entry, "same") + "  " + root + "-three:\n" + fmt.Sprintf(entry, "three")
	if err := os.WriteFile(s.configPath(), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadProjectsReadOnly(); err != nil {
		t.Fatal(err)
	}
	rr := projectRequest(t, s, http.MethodDelete, "/api/projects?root="+root+"-three", "")
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "both named") {
		t.Fatalf("got %d %s, want 400 naming the duplicate", rr.Code, rr.Body)
	}
}

// A local override must not hide that the new mode breaks config.yaml elsewhere.
func TestHandlePatchConfig_ModeChecksProjectHiddenByLocalOverride(t *testing.T) {
	s, src := newTestServer(t)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := filepath.Join(filepath.Dir(src), "app")
	addProjectIn(t, s, root, "local")
	raw := "source: " + src + "\nmode: copy\ntargets: {}\nprojects:\n  " + root + ":\n    targets: [claude]\n    skills:\n      target_naming: prefixed\n"
	if err := os.WriteFile(s.configPath(), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	rr := projectRequest(t, s, http.MethodPatch, "/api/config", `{"mode":"merge"}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "without this machine's local projects") {
		t.Fatalf("got %d %s, want 400 about config.yaml", rr.Code, rr.Body)
	}
	if got, _ := os.ReadFile(s.configPath()); string(got) != raw {
		t.Fatalf("a refused mode changed config.yaml:\n%s", got)
	}
}

// Raw shared edits must be valid together with registrations on this machine.
func TestHandlePutConfig_LocalProjectConflicts(t *testing.T) {
	for _, kind := range []string{"name", "hidden shared name", "mode"} {
		t.Run(kind, func(t *testing.T) {
			s, src := newTestServer(t)
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			root := filepath.Join(filepath.Dir(src), "app")
			addProjectIn(t, s, root, "local")
			raw := "source: " + src + "\nmode: merge\ntargets: {}\n"
			if kind == "hidden shared name" {
				raw += "projects:\n  " + root + ": &shared\n    name: shared-app\n    targets: [claude]\n    skills: {}\n  " + root + "-other: *shared\n"
			} else if kind == "name" {
				if err := os.MkdirAll(root+"-other", 0755); err != nil {
					t.Fatal(err)
				}
				raw += "projects:\n  " + root + "-other:\n    name: app\n    targets: [claude]\n    skills: {}\n"
			} else {
				if err := os.WriteFile(s.configPath(), []byte("source: "+src+"\nmode: copy\ntargets: {}\n"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := s.reloadProjectsReadOnly(); err != nil {
					t.Fatal(err)
				}
				p := s.cfg.Projects[root]
				p.Skills.TargetNaming = "prefixed"
				p.Skills.Mode = ""
				candidate, err := config.PrepareProjectLayers(s.configPath(), s.cfg, func(l *config.ProjectLayers) error { l.SetLocal(root, p); return nil })
				if err != nil {
					t.Fatal(err)
				}
				if err := candidate.Write(); err != nil {
					t.Fatal(err)
				}
				raw = "source: " + src + "\nmode: symlink\ntargets: {}\n"
			}
			before, err := os.ReadFile(s.configPath())
			if err != nil {
				t.Fatal(err)
			}
			body, _ := json.Marshal(map[string]string{"raw": raw})
			rr := projectRequest(t, s, http.MethodPut, "/api/config", string(body))
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("%d %s", rr.Code, rr.Body)
			}
			after, _ := os.ReadFile(s.configPath())
			if string(after) != string(before) {
				t.Fatal("invalid replacement was written")
			}
		})
	}
}

func TestHandlePutConfig_RepairsInvalidSharedFileWithLocalProjects(t *testing.T) {
	s, src := newTestServer(t)
	addProjectIn(t, s, filepath.Join(filepath.Dir(src), "app"), "local")
	if err := os.WriteFile(s.configPath(), []byte("targets: [invalid YAML\n"), 0644); err != nil {
		t.Fatal(err)
	}
	raw := "source: " + src + "\nmode: copy\ntargets: {}\n"
	body, _ := json.Marshal(map[string]string{"raw": raw})
	rr := projectRequest(t, s, http.MethodPut, "/api/config", string(body))
	if rr.Code != 200 {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if len(s.cfg.Projects) != 1 {
		t.Fatal("repair lost local registration")
	}
	got, _ := os.ReadFile(s.configPath())
	if string(got) != raw {
		t.Fatal("repair leaked local state or changed submitted bytes")
	}
}

func TestHandlePutConfig_RefusesAMisplacedSharedServer(t *testing.T) {
	t.Run("global use of a server every project loads", func(t *testing.T) {
		s, sourceDir := newTestServer(t)
		raw := "source: " + sourceDir + "\nmode: merge\ntargets: {}\nmcp:\n  servers:\n    docs: {url: https://example.com/mcp}\n  projects:\n    /work/app: {use: [docs]}\n"
		body, _ := json.Marshal(map[string]string{"raw": raw})
		w := httptest.NewRecorder()
		s.handler.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(string(body))))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "already loads in every project") {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	})
	t.Run("global: false in a project config", func(t *testing.T) {
		s, _ := newTestProjectServerWithExtras(t, nil)
		raw := "targets: [claude]\nmcp:\n  servers:\n    docs: {url: https://example.com/mcp, global: false}\n"
		body, _ := json.Marshal(map[string]string{"raw": raw})
		w := httptest.NewRecorder()
		s.handler.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(string(body))))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "global: false") {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	})
}

func TestHandlePutConfig_RelativeGlobalTarget(t *testing.T) {
	for _, tc := range []struct{ name, entry, yaml string }{
		{"skills", "my-ide", "targets: {my-ide: {skills: {path: ./rules}}}"},
		{"agents", "my-ide", "targets: {my-ide: {skills: {path: ~/skills}, agents: {path: ./rules}}}"},
		{"skills source", "sources.skills", "sources: {skills: ./skills}"},
		{"extra source", "prompts", "extras: [{name: prompts, source: ./src, targets: [{path: ~/rules}]}]"},
		{"extra", "prompts", "extras: [{name: prompts, targets: [{path: ./rules}]}]"},
		{"empty extra target", "prompts", "extras: [{name: prompts, targets: [{path: ''}]}]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, source := newTestServer(t)
			before, err := os.ReadFile(s.configPath())
			if err != nil {
				t.Fatal(err)
			}
			raw := "source: " + source + "\nmode: merge\n" + tc.yaml + "\n"
			body, _ := json.Marshal(map[string]string{"raw": raw})
			req := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(string(body)))
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, req)
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), tc.entry) || !strings.Contains(rr.Body.String(), "absolute") {
				t.Errorf("expected 400 naming %s and requiring an absolute path, got %d: %s", tc.entry, rr.Code, rr.Body.String())
			}
			if after, err := os.ReadFile(s.configPath()); err != nil || string(after) != string(before) {
				t.Errorf("expected unchanged config, got %s (err %v)", after, err)
			}
		})
	}
}

func TestHandleAvailableTargets_ProjectGeminiUsesProjectRoot(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	t.Setenv("GEMINI_CLI_HOME", t.TempDir())
	if err := os.Mkdir(filepath.Join(root, ".gemini"), 0755); err != nil {
		t.Fatal(err)
	}
	if !availableTargetDetected(t, s, "gemini") {
		t.Error("a custom global home should not hide the project's Gemini directory")
	}

	other, _ := newTestProjectServerWithExtras(t, nil)
	t.Setenv("GEMINI_CLI_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.Mkdir(filepath.Join(home, ".gemini"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if availableTargetDetected(t, other, "gemini") {
		t.Error("global installation should not mark an empty project as using Gemini")
	}
}

// In a project, the dashboard lists the tools project init finds: a Codex
// project (.codex/config.toml) offers universal, not xcode-codex, and a
// repository with only .github/workflows does not offer copilot.
func TestHandleAvailableTargets_ProjectInitMarkers(t *testing.T) {
	codex, codexRoot := newTestProjectServerWithExtras(t, nil)
	if err := os.MkdirAll(filepath.Join(codexRoot, ".codex"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codexRoot, ".codex", "config.toml"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if !availableTargetDetected(t, codex, "universal") {
		t.Error("universal not detected in a Codex project")
	}
	if availableTargetDetected(t, codex, "xcode-codex") {
		t.Error("xcode-codex detected in a Codex project")
	}

	for _, dir := range []string{".codex", ".claude"} {
		if err := os.MkdirAll(filepath.Join(codexRoot, dir, "skills"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"xcode-codex", "xcode-claude"} {
		if availableTargetDetected(t, codex, name) {
			t.Errorf("%s detected from a shared skills folder", name)
		}
	}

	instructions, root := newTestProjectServerWithExtras(t, nil)
	if err := os.MkdirAll(filepath.Join(root, ".github", "instructions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".github", "instructions", "go.instructions.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !availableTargetDetected(t, instructions, "copilot") {
		t.Error("copilot not detected through path-specific instructions")
	}

	github, githubRoot := newTestProjectServerWithExtras(t, nil)
	if err := os.MkdirAll(filepath.Join(githubRoot, ".github", "workflows"), 0755); err != nil {
		t.Fatal(err)
	}
	if availableTargetDetected(t, github, "copilot") {
		t.Error("copilot detected through .github/workflows")
	}
	if err := os.WriteFile(filepath.Join(githubRoot, ".github", "copilot-instructions.md"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if !availableTargetDetected(t, github, "copilot") {
		t.Error("copilot not detected through .github/copilot-instructions.md")
	}
}
