package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

func createShared(t *testing.T, s *Server, name string) {
	t.Helper()
	if rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions", `{"name":"`+name+`","content":"`+name+`\n"}`); rr.Code != http.StatusOK {
		t.Fatalf("create %s: %d %s", name, rr.Code, rr.Body.String())
	}
}

func addLocation(t *testing.T, s *Server, name, body string) {
	t.Helper()
	if rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/"+name+"/locations", body); rr.Code != http.StatusOK {
		t.Fatalf("add location: %d %s", rr.Code, rr.Body.String())
	}
}

func listShared(t *testing.T, s *Server) []sharedInstructionsFile {
	t.Helper()
	return decodeBody[struct {
		Files []sharedInstructionsFile `json:"files"`
	}](t, instructionsRequest(t, s, http.MethodGet, "/api/instructions", "")).Files
}

func TestSharedInstructionsLocations_ListExcludesToolFiles(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	attachShared(t, s, "claude")
	addLocation(t, s, "team", `{"path":"~/notes","as":"NOTES.md"}`)

	files := listShared(t, s)
	want := sharedInstructionsLocation{Path: filepath.Join(home, "notes"), File: filepath.Join(home, "notes", "NOTES.md"), As: "NOTES.md", Mode: "symlink", Status: "synced"}
	if len(files) != 1 || len(files[0].Locations) != 1 || files[0].Locations[0] != want {
		t.Errorf("files = %+v, want only the notes location", files)
	}
}

func TestSharedInstructionsLocations_AddSyncsRightAway(t *testing.T) {
	for _, mode := range []string{"symlink", "copy"} {
		t.Run(mode, func(t *testing.T) {
			s, home := newInstructionsServer(t)
			createShared(t, s, "team")
			addLocation(t, s, "team", `{"path":"~/notes","as":"NOTES.md","mode":"`+mode+`"}`)

			file := filepath.Join(home, "notes", "NOTES.md")
			info, err := os.Lstat(file)
			if err != nil || readFile(t, file) != "team\n" || (info.Mode()&os.ModeSymlink != 0) != (mode == "symlink") {
				t.Errorf("%s: info = %v, err = %v", file, info, err)
			}
		})
	}
}

// gitExcludeLocation declares ~/app, a Git checkout, as a project with
// git_exclude on, in the config file only, and adds a shared instructions
// location there, which lists /AGENTS.md in its info/exclude.
func gitExcludeLocation(t *testing.T) (s *Server, cfgPath, exclude string) {
	t.Helper()
	s, home := newInstructionsServer(t)
	app := filepath.Join(home, "app")
	if out, err := exec.Command("git", "init", "-q", app).CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	cfgPath = os.Getenv("SKILLSHARE_CONFIG")
	raw := readFile(t, cfgPath) + "projects:\n  " + app + ":\n    targets: [claude]\n    git_exclude: true\n"
	if err := os.WriteFile(cfgPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	exclude = filepath.Join(app, ".git", "info", "exclude")

	createShared(t, s, "team")
	addLocation(t, s, "team", `{"path":"~/app","as":"AGENTS.md"}`)
	if got := readFile(t, exclude); !strings.Contains(got, "\n/AGENTS.md\n") {
		t.Fatalf("after add, info/exclude = %q, want /AGENTS.md listed", got)
	}
	return s, cfgPath, exclude
}

// Removing the project in the config editor deletes its block, also when no
// other project in that repository is left to visit the file.
func TestSharedInstructionsLocations_GitExcludeProjectRemovedInEditor(t *testing.T) {
	s, cfgPath, exclude := gitExcludeLocation(t)
	raw := readFile(t, cfgPath)
	raw = raw[:strings.Index(raw, "projects:")]
	body, _ := json.Marshal(map[string]string{"raw": raw})
	if rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body)); rr.Code != http.StatusOK {
		t.Fatalf("config edit: %d %s", rr.Code, rr.Body.String())
	}
	if got := readFile(t, exclude); strings.Contains(got, "SKILLSHARE PROJECT") {
		t.Errorf("info/exclude = %q, want the block gone", got)
	}
}

// A location added into a project with git_exclude on is listed in the
// checkout's info/exclude at once, and dropped when the location is removed or
// the setting is turned off in the config editor. The project is only on disk,
// as when the CLI adds it while the server runs.
func TestSharedInstructionsLocations_GitExclude(t *testing.T) {
	s, cfgPath, exclude := gitExcludeLocation(t)
	raw := ""

	raw = strings.Replace(readFile(t, cfgPath), "git_exclude: true", "git_exclude: false", 1)
	body, _ := json.Marshal(map[string]string{"raw": raw})
	if rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body)); rr.Code != http.StatusOK {
		t.Fatalf("config edit: %d %s", rr.Code, rr.Body.String())
	}
	if got := readFile(t, exclude); strings.Contains(got, "/AGENTS.md") {
		t.Fatalf("after turning it off, info/exclude = %q, want /AGENTS.md gone", got)
	}
	raw = strings.Replace(raw, "git_exclude: false", "git_exclude: true", 1)
	body, _ = json.Marshal(map[string]string{"raw": raw})
	if rr := instructionsRequest(t, s, http.MethodPut, "/api/config", string(body)); rr.Code != http.StatusOK {
		t.Fatalf("config edit: %d %s", rr.Code, rr.Body.String())
	}

	q := url.Values{"path": {"~/app"}}
	if rr := instructionsRequest(t, s, http.MethodDelete, "/api/instructions/team/locations?"+q.Encode(), ""); rr.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rr.Code, rr.Body.String())
	}
	if got := readFile(t, exclude); strings.Contains(got, "/AGENTS.md") {
		t.Errorf("after delete, info/exclude = %q, want /AGENTS.md gone", got)
	}
}

func TestSharedInstructionsLocations_AddRejects(t *testing.T) {
	cases := []struct {
		name, code string
		setup      func(t *testing.T, s *Server, home string)
		body       string
	}{
		{"existing", "instructions_location_exists", func(t *testing.T, s *Server, home string) {
			addLocation(t, s, "team", `{"path":"~/notes"}`)
		}, `{"path":"~/notes","as":"OTHER.md"}`},
		{"tool file", "instructions_location_is_target", nil, `{"path":"~/.claude","as":"CLAUDE.md"}`},
		{"connected tool file", "instructions_location_is_target", func(t *testing.T, s *Server, home string) {
			if rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/assign", `{"targets":["claude"],"extras":["team"]}`); rr.Code != http.StatusOK {
				t.Fatalf("assign: %d %s", rr.Code, rr.Body.String())
			}
		}, `{"path":"~/.claude","as":"CLAUDE.md"}`},
		{"held by other shared", "instructions_target_held", func(t *testing.T, s *Server, home string) {
			createShared(t, s, "other")
			addLocation(t, s, "other", `{"path":"~/notes"}`)
		}, `{"path":"~/notes"}`},
		{"directory in the way", "instructions_location_directory", func(t *testing.T, s *Server, home string) {
			os.MkdirAll(filepath.Join(home, "notes", "AGENTS.md"), 0755)
		}, `{"path":"~/notes"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, home := newInstructionsServer(t, "claude")
			createShared(t, s, "team")
			if tc.setup != nil {
				tc.setup(t, s, home)
			}
			before := len(s.cfg.Extras[0].Targets)

			rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/team/locations", tc.body)
			got := decodeBody[map[string]any](t, rr)
			if rr.Code != http.StatusConflict || got["error_code"] != tc.code || len(s.cfg.Extras[0].Targets) != before {
				t.Errorf("status %d, body %v, targets %d; want 409 %s and nothing saved", rr.Code, got, len(s.cfg.Extras[0].Targets), tc.code)
			}
		})
	}
}

func TestSharedInstructionsLocations_ModeChange(t *testing.T) {
	s, home := newInstructionsServer(t)
	createShared(t, s, "team")
	addLocation(t, s, "team", `{"path":"~/notes"}`)

	rr := instructionsRequest(t, s, http.MethodPut, "/api/instructions/team/locations/mode", `{"path":"`+filepath.Join(home, "notes")+`","mode":"copy"}`)
	file := filepath.Join(home, "notes", "AGENTS.md")
	info, err := os.Lstat(file)
	if rr.Code != http.StatusOK || err != nil || info.Mode()&os.ModeSymlink != 0 || readFile(t, file) != "team\n" {
		t.Errorf("mode: %d %s; want a copy at %s", rr.Code, rr.Body.String(), file)
	}
}

// Codex does not read @import lines, and a config saved with one there stops every sync.
func TestExtraModeRoutes_RefuseImportTheToolCannotRead(t *testing.T) {
	for _, tc := range []struct{ method, path, field string }{
		{http.MethodPut, "/api/instructions/team/locations/mode", "path"},
		{http.MethodPatch, "/api/extras/team/mode", "target"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s, home := newInstructionsServer(t)
			createShared(t, s, "team")
			dir := filepath.Join(home, ".codex")
			addLocation(t, s, "team", `{"path":"`+dir+`","mode":"copy"}`)

			rr := instructionsRequest(t, s, tc.method, tc.path, `{"`+tc.field+`":"`+dir+`","mode":"import"}`)
			got := s.cfg.Extras[0].Targets[0].Mode
			if rr.Code != http.StatusBadRequest || got != "copy" {
				t.Errorf("status %d %s, mode %q; want 400 and copy kept", rr.Code, rr.Body.String(), got)
			}
		})
	}
}

func TestSharedInstructionsLocations_DeleteRestoresFile(t *testing.T) {
	s, home := newInstructionsServer(t)
	file := writeHome(t, home, "notes/AGENTS.md", "mine\n")
	createShared(t, s, "team")
	addLocation(t, s, "team", `{"path":"~/notes"}`)

	rr := instructionsRequest(t, s, http.MethodDelete, "/api/instructions/team/locations?path="+url.QueryEscape(filepath.Join(home, "notes")), "")
	if rr.Code != http.StatusOK || readFile(t, file) != "mine\n" || len(listShared(t, s)[0].Locations) != 0 {
		t.Errorf("delete: %d %s; file = %q", rr.Code, rr.Body.String(), readFile(t, file))
	}
}

func TestSharedInstructionsLocations_DeleteUnknownPath(t *testing.T) {
	s, _ := newInstructionsServer(t)
	createShared(t, s, "team")

	rr := instructionsRequest(t, s, http.MethodDelete, "/api/instructions/team/locations?path=/nowhere", "")
	if got := decodeBody[map[string]any](t, rr); rr.Code != http.StatusNotFound || got["error_code"] != "instructions_location_not_found" {
		t.Errorf("status %d, body %v", rr.Code, got)
	}
}

func TestSharedInstructionsLocations_RestorePreview(t *testing.T) {
	s, home := newInstructionsServer(t)
	writeHome(t, home, "notes/AGENTS.md", "mine\n")
	createShared(t, s, "team")
	addLocation(t, s, "team", `{"path":"~/notes"}`)

	got := decodeBody[sharedRestorePreview](t, instructionsRequest(t, s, http.MethodGet, "/api/instructions/team/locations/restore-preview?path="+url.QueryEscape(filepath.Join(home, "notes")), ""))
	if got.Kind != ssync.RestoreKindContent || got.Content != "mine\n" || got.Current != "team\n" {
		t.Errorf("preview = %+v, want the replaced file", got)
	}
}

func TestExtrasAddTarget_StoresAs(t *testing.T) {
	s, home := newInstructionsServer(t)
	createShared(t, s, "team")

	rr := instructionsRequest(t, s, http.MethodPost, "/api/extras/team/targets", `{"path":"`+filepath.Join(home, "notes")+`","as":"NOTES.md"}`)
	if rr.Code != http.StatusOK || len(s.cfg.Extras[0].Targets) != 1 || s.cfg.Extras[0].Targets[0].As != "NOTES.md" {
		t.Errorf("add target: %d %s; targets = %+v", rr.Code, rr.Body.String(), s.cfg.Extras[0].Targets)
	}
}

func TestExtrasAddTarget_RefusesFileHeldByOtherShared(t *testing.T) {
	s, home := newInstructionsServer(t)
	createShared(t, s, "team")
	createShared(t, s, "other")
	dir := filepath.Join(home, "notes")
	if rr := instructionsRequest(t, s, http.MethodPost, "/api/extras/team/targets", `{"path":"`+dir+`","mode":"symlink"}`); rr.Code != http.StatusOK {
		t.Fatalf("first target: %d %s", rr.Code, rr.Body.String())
	}

	rr := instructionsRequest(t, s, http.MethodPost, "/api/extras/other/targets", `{"path":"`+dir+`","mode":"symlink"}`)
	if rr.Code != http.StatusConflict || len(s.cfg.Extras[1].Targets) != 0 {
		t.Errorf("status %d, body %s, other targets = %+v; want 409 and nothing saved", rr.Code, rr.Body.String(), s.cfg.Extras[1].Targets)
	}
}

func TestSharedInstructionsLocations_AddRestoresFileWhenSaveFails(t *testing.T) {
	s, home := newInstructionsServer(t)
	file := writeHome(t, home, "notes/AGENTS.md", "mine\n")
	createShared(t, s, "team")
	// A folder at the config path makes the save fail after the file is written.
	cfgPath := os.Getenv("SKILLSHARE_CONFIG")
	os.Remove(cfgPath)
	os.Mkdir(cfgPath, 0755)

	rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/team/locations", `{"path":"~/notes"}`)
	info, err := os.Lstat(file)
	if rr.Code != http.StatusInternalServerError || err != nil || info.Mode()&os.ModeSymlink != 0 || readFile(t, file) != "mine\n" || len(s.cfg.Extras[0].Targets) != 0 {
		t.Errorf("status %d %s; want 500 with %s restored and no target", rr.Code, rr.Body.String(), file)
	}
}

func TestSharedInstructionsLocations_ResolveCollect(t *testing.T) {
	s, home := newInstructionsServer(t)
	createShared(t, s, "team")
	addLocation(t, s, "team", `{"path":"~/notes"}`)
	// A tool replaced the link with its own edited copy.
	file := filepath.Join(home, "notes", "AGENTS.md")
	os.Remove(file)
	writeHome(t, home, "notes/AGENTS.md", "edited\n")

	rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/team/resolve", `{"path":"~/notes","action":"collect"}`)
	if rr.Code != http.StatusOK || readFile(t, listShared(t, s)[0].Path) != "edited\n" {
		t.Errorf("resolve: %d %s; want the edit collected into the shared file", rr.Code, rr.Body.String())
	}
}

// PI_CODING_AGENT_DIR gives Pi and OMP one AGENTS.md. Pi does not read @import lines, so
// connecting OMP must not write one there once both are used.
func TestAssignSharedInstructions_FileOfPiAndOMP(t *testing.T) {
	for _, tc := range []struct {
		name    string
		targets []string
		mode    string
	}{
		{"both", []string{"omp", "pi"}, "symlink"},
		{"only OMP", []string{"omp"}, "import"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newInstructionsServer(t, tc.targets...)
			t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
			createShared(t, s, "team")
			if rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/assign", `{"targets":["omp"],"extras":["team"]}`); rr.Code != http.StatusOK {
				t.Fatalf("connect: %d %s", rr.Code, rr.Body.String())
			}
			if got := s.cfg.Extras[0].Targets[0].Mode; got != tc.mode {
				t.Errorf("mode = %q, want %q", got, tc.mode)
			}
		})
	}
}

func TestSharedInstructions_ImportRefusalNamesTheToolThatCannotRead(t *testing.T) {
	for _, tc := range []struct{ name, method, path, body string }{
		{"connect", http.MethodPost, "/api/instructions/assign", `{"targets":["omp"],"extras":["team"],"mode":"import"}`},
		{"switch", http.MethodPut, "/api/instructions/team/targets/omp/mode", `{"mode":"import"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newInstructionsServer(t, "omp", "pi")
			t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
			createShared(t, s, "team")
			instructionsRequest(t, s, http.MethodPost, "/api/instructions/assign", `{"targets":["omp"],"extras":["team"],"mode":"copy"}`)
			rr := instructionsRequest(t, s, tc.method, tc.path, tc.body)
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"target":"pi"`) {
				t.Errorf("import: %d %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestListSharedInstructions_ImportsOfPiAndOMP(t *testing.T) {
	for _, tc := range []struct {
		name, dir, blocked string
	}{
		{"one file", t.TempDir(), "pi"},
		{"own files", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newInstructionsServer(t, "omp", "pi")
			t.Setenv("PI_CODING_AGENT_DIR", tc.dir)
			got := decodeBody[struct {
				Targets []sharedInstructionsTarget `json:"targets"`
			}](t, instructionsRequest(t, s, http.MethodGet, "/api/instructions", "")).Targets
			if len(got) != 2 || got[0].Name != "omp" || got[0].NoImport != tc.blocked || got[0].Import != (tc.blocked == "") {
				t.Errorf("targets = %+v, want omp's imports blocked by %q", got, tc.blocked)
			}
		})
	}
}

// A project's files are not the global ones, so what reads those does not limit a target here.
func TestTargetInstructions_ProjectKeepsImports(t *testing.T) {
	s, _ := newProjectSharedServer(t)
	s.cfg.Targets = map[string]config.TargetConfig{
		"claude": {Instructions: &config.TargetInstructionsConfig{Path: "NOTES.md", Import: true}},
		"custom": {Instructions: &config.TargetInstructionsConfig{Path: "NOTES.md"}},
	}
	if it, _, ok := s.targetInstructions("claude"); !ok || !it.Import {
		t.Errorf("claude = %+v, want its imports kept", it)
	}
}

// The setup dialog offers what OMP itself reads, so it must tell that apart from Pi's limit.
func TestGetTargetInstructions_NamesTheToolThatBlocksImports(t *testing.T) {
	s, _ := newInstructionsServer(t, "omp", "pi")
	t.Setenv("PI_CODING_AGENT_DIR", t.TempDir())
	got := decodeBody[instructionsFileResponse](t, instructionsRequest(t, s, http.MethodGet, "/api/targets/omp/instructions", ""))
	if got.Import || got.NoImport != "pi" {
		t.Errorf("import = %v, blocked by %q; want false, pi", got.Import, got.NoImport)
	}
}
