package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/projects"
	ssync "skillshare/internal/sync"
	"skillshare/internal/testutil"
)

func projectRequest(t *testing.T, s *Server, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(method, url, strings.NewReader(body)))
	return rr
}

func addProject(t *testing.T, s *Server, root string) {
	t.Helper()
	addProjectIn(t, s, root, "")
}

func addProjectIn(t *testing.T, s *Server, root, storage string) {
	t.Helper()
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	body := `{"create":true,"storage":"` + storage + `","root":"` + root + `","targets":["claude","codex"],"skills":{"mode":"copy","include":["team-*"],"exclude":[]}}`
	if rr := projectRequest(t, s, http.MethodPut, "/api/projects", body); rr.Code != http.StatusOK {
		t.Fatalf("add project: %d %s", rr.Code, rr.Body)
	}
}

func TestListProjects_DetectsVisibleProjectConfig(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)
	if err := os.MkdirAll(filepath.Join(root, "skillshare"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skillshare", "config.yaml"), []byte("targets:\n  - claude\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var listed struct {
		Projects []projectItem `json:"projects"`
	}
	json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/projects", "").Body.Bytes(), &listed)
	if len(listed.Projects) != 1 || !listed.Projects[0].HasOwnConfig {
		t.Fatalf("projects %+v, want hasOwnConfig for the visible project dir", listed.Projects)
	}
}

func TestSaveProject_AddsTargetsThatOnlyTheProjectScopeLists(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)

	var listed struct {
		Targets []targetItem `json:"targets"`
	}
	json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/targets?scope=projects", "").Body.Bytes(), &listed)
	if len(listed.Targets) != 2 || listed.Targets[0].Project != root {
		t.Fatalf("project targets %+v", listed.Targets)
	}
	json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/targets", "").Body.Bytes(), &listed)
	if len(listed.Targets) != 0 {
		t.Fatalf("own targets %+v", listed.Targets)
	}
}

func TestPiRoamProjectTools(t *testing.T) {
	s, _ := newTestServer(t)
	root := t.TempDir()
	body, err := json.Marshal(projectBody{Create: true, Root: root, Targets: []string{"pi", "pi-roam"}})
	if err != nil {
		t.Fatal(err)
	}
	if rr := projectRequest(t, s, http.MethodPut, "/api/projects", string(body)); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	var list struct {
		Projects []projects.Item
		Tools    []struct{ Name, SkillsPath, AgentsPath string }
	}
	if err := json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/projects", "").Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Projects) != 1 || strings.Join(list.Projects[0].Targets, ",") != "pi,pi-roam" || len(list.Projects[0].Groups) != 1 {
		t.Fatalf("expected two tools with one folder: %+v", list.Projects)
	}
	for _, tool := range list.Tools {
		if tool.Name == "pi-roam" && filepath.ToSlash(tool.SkillsPath) == ".pi/skills" && tool.AgentsPath == "" {
			return
		}
	}
	t.Fatal("missing Roam skills-only option")
}

func TestSaveProject_Rejected(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)
	for name, body := range map[string]string{
		"already declared": `{"create":true,"root":"` + root + `","targets":["claude"]}`,
		"folder not found": `{"create":true,"root":"` + root + `-gone","targets":["claude"]}`,
		"unknown target":   `{"root":"` + root + `","targets":["nope"]}`,
		"invalid mode":     `{"root":"` + root + `","targets":["claude"],"skills":{"mode":"mirror"}}`,
	} {
		if rr := projectRequest(t, s, http.MethodPut, "/api/projects", body); rr.Code == http.StatusOK {
			t.Errorf("%s: saved", name)
		}
	}
}

func TestProjectTargets_CannotBeEditedAsTargets(t *testing.T) {
	s, src := newTestServer(t)
	addProject(t, s, filepath.Join(filepath.Dir(src), "app"))

	for _, method := range []string{http.MethodPatch, http.MethodDelete} {
		if rr := projectRequest(t, s, method, "/api/targets/app@claude", `{"mode":"merge"}`); rr.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", method, rr.Code, rr.Body)
		}
	}
}

func TestRemoveProject_DropsItsTargets(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)

	if rr := projectRequest(t, s, http.MethodDelete, "/api/projects?root="+root, ""); rr.Code != http.StatusOK {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if len(s.cfg.Projects) != 0 || len(s.cfg.Targets) != 0 {
		t.Fatalf("projects %v, targets %v", s.cfg.Projects, s.cfg.Targets)
	}
}

func TestConvertProject_MovesTargetsUnderProjectsWithTheSameFolders(t *testing.T) {
	root := filepath.Join(t.TempDir(), "legacy")
	skills := filepath.Join(root, ".claude", "skills")
	s, _ := newTestServerWithTargets(t, map[string]string{"old-claude": skills})

	if rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", `{"root":"`+root+`"}`); rr.Code != http.StatusOK {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if _, kept := s.cfg.Targets["old-claude"]; kept {
		t.Error("old-claude is still a target")
	}
	converted := s.cfg.Targets[config.ProjectTargetName("legacy", "claude")]
	if got := converted.SkillsConfig().Path; got != skills {
		t.Errorf("skills path %q, want %q", got, skills)
	}
}

func TestProjectReplacementParity(t *testing.T) {
	for _, tc := range []struct {
		name, replacement string
		skills, agents    bool
	}{
		{"clear name and skills", `"agents":{"mode":"symlink","include":["team-*"],"exclude":["private"]}`, false, true},
		{"clear agents", `"skills":{}`, true, false},
		{"MCP hooks only", `"skills":null,"agents":null`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, src := newTestServer(t)
			root := filepath.Join(filepath.Dir(src), "app")
			addProject(t, s, root)
			rr := projectRequest(t, s, http.MethodPut, "/api/projects", `{"root":"`+root+`","name":"custom","targets":["claude"],"skills":{},"agents":{}}`)
			if rr.Code != 200 {
				t.Fatalf("seed: %d %s", rr.Code, rr.Body)
			}
			rr = projectRequest(t, s, http.MethodPut, "/api/projects", `{"root":"`+root+`","targets":["claude"],`+tc.replacement+`}`)
			var response struct {
				Success    bool   `json:"success"`
				Root       string `json:"root"`
				Origin     string `json:"origin"`
				OriginPath string `json:"originPath"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if rr.Code != 200 || !response.Success || response.Root != root || response.Origin != "shared" || response.OriginPath != s.configPath() {
				t.Fatalf("replacement: %d %s", rr.Code, rr.Body)
			}
			p := s.cfg.Projects[root]
			if p.Name != "" || (p.Skills != nil) != tc.skills || (p.Agents != nil) != tc.agents {
				t.Fatalf("replacement not full value: %+v", p)
			}
			if tc.agents && (len(p.Agents.Include) != 1 || p.Agents.Include[0] != "team-*" || len(p.Agents.Exclude) != 1) {
				t.Fatalf("agent filters lost: %+v", p.Agents)
			}
			listed := projectRequest(t, s, http.MethodGet, "/api/projects", "")
			var envelope map[string]json.RawMessage
			if err := json.Unmarshal(listed.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if len(envelope) != 6 || envelope["projects"] == nil || envelope["convertible"] == nil || envelope["tools"] == nil || string(envelope["storage"]) != `"shared"` || string(envelope["gitExclude"]) != "false" {
				t.Fatalf("list envelope: %s", listed.Body)
			}
			var paths map[string]string
			if err := json.Unmarshal(envelope["storagePaths"], &paths); err != nil || paths["shared"] != s.configPath() || !strings.HasSuffix(paths["local"], ".yaml") {
				t.Fatalf("storagePaths: %s", envelope["storagePaths"])
			}
		})
	}
}

func TestSaveProject_EffectiveCandidateRejectedWithoutMutation(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	other := filepath.Join(filepath.Dir(src), "other")
	for _, dir := range []string{root, other} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	raw := []byte("source: " + src + "\ntargets: {}\nprojects:\n  " + root + ": &shared\n    targets: [claude]\n    skills: {}\n  " + other + ": *shared\n")
	if err := os.WriteFile(config.ConfigPath(), raw, 0644); err != nil {
		t.Fatal(err)
	}
	rr := projectRequest(t, s, http.MethodPut, "/api/projects", `{"root":"`+root+`","name":"other","targets":["claude"],"skills":{}}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "both named") {
		t.Fatalf("effective validation: %d %s", rr.Code, rr.Body)
	}
	if got, _ := os.ReadFile(config.ConfigPath()); !bytes.Equal(got, raw) {
		t.Fatal("rejected candidate changed disk")
	}
	if s.cfg.Projects[root].Name != "" || s.cfg.Projects[other].Name != "" {
		t.Fatal("rejected candidate changed in-memory declarations")
	}
}

func TestRemoveProject_DetachFailureKeepsRegistration(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)
	original := detachSkillsTarget
	t.Cleanup(func() { detachSkillsTarget = original })
	calls := 0
	detachSkillsTarget = func(path string, opts ssync.DetachOptions) (ssync.DetachReport, error) {
		calls++
		if opts.Source != src || opts.DryRun {
			t.Fatalf("detach inputs: %+v", opts)
		}
		if calls == 2 {
			return ssync.DetachReport{}, errors.New("later detach denied")
		}
		return ssync.DetachReport{Removed: []string{path}}, nil
	}
	rr := projectRequest(t, s, http.MethodDelete, "/api/projects?root="+root, "")
	if rr.Code != 500 || !strings.Contains(rr.Body.String(), "later detach denied") {
		t.Fatalf("detach response: %d %s", rr.Code, rr.Body)
	}
	if _, ok := s.cfg.Projects[root]; !ok {
		t.Fatal("detach failure changed memory")
	}
	disk, err := config.LoadReadOnly()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := disk.Projects[root]; !ok {
		t.Fatal("detach failure changed disk")
	}
}

func TestProjectsHTTP_RootOnlyLookupAndStatusParity(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)
	for _, tc := range []struct {
		method, url, body string
		status            int
	}{
		{http.MethodPut, "/api/projects", `{"create":true,"root":"` + root + `","targets":["claude"]}`, 409},
		{http.MethodPut, "/api/projects", `{"root":"app","targets":["claude"],"skills":{}}`, 404},
		{http.MethodDelete, "/api/projects?root=app", "", 404},
		{http.MethodPut, "/api/projects", `{"create":true,"root":"` + root + `-gone","targets":["claude"]}`, 400},
		{http.MethodPut, "/api/projects", `{"root":"` + root + `","targets":["claude"],"agents":{"include":["["]}}`, 400},
	} {
		rr := projectRequest(t, s, tc.method, tc.url, tc.body)
		if rr.Code != tc.status {
			t.Fatalf("%s %s: %d %s, want %d", tc.method, tc.url, rr.Code, rr.Body, tc.status)
		}
	}
}

func TestProjectsHTTP_NormalizedSharedRootIsOverriddenLocally(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	addProjectIn(t, s, root, "local")
	alias := root + string(filepath.Separator) + "."
	raw := "source: " + src + "\ntargets: {}\nprojects:\n  " + alias + ": {name: shared, targets: [codex], skills: {}}\n"
	if err := os.WriteFile(s.configPath(), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	rr := projectRequest(t, s, http.MethodGet, "/api/projects", "")
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"origin":"local"`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if len(s.cfg.Projects) != 1 {
		t.Fatal(s.cfg.Projects)
	}
}

func TestConvertProject_ExcludedRootKeepsOrdinaryTargets(t *testing.T) {
	root := filepath.Join(t.TempDir(), "app")
	s, _ := newTestServerWithTargets(t, map[string]string{"old-claude": filepath.Join(root, ".claude", "skills")})
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	local, err := config.LocalProjectsPath(s.configPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte("version: 1\nexcluded:\n  - "+root+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(s.configPath())
	rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", `{"root":"`+root+`"}`)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	after, _ := os.ReadFile(s.configPath())
	if !bytes.Equal(before, after) {
		t.Fatal("conversion wrote hidden replacement")
	}
}

func TestProjectMutationResponsesIncludeOrigin(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		url := "/api/projects"
		body := `{"create":true,"root":"` + root + `","targets":["claude"],"skills":{}}`
		if method == http.MethodDelete {
			url += "?root=" + root
			body = ""
		}
		rr := projectRequest(t, s, method, url, body)
		var response struct{ Origin, OriginPath string }
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if rr.Code != 200 || response.Origin != "shared" || response.OriginPath == "" {
			t.Fatalf("%s: %d %s", method, rr.Code, rr.Body)
		}
	}
}

// Removing a project this machine overrides keeps config.yaml's copy unless
// shared=true asks to remove it there too.
func TestRemoveProject_LocalOverrideKeepsSharedCopy(t *testing.T) {
	for _, shared := range []bool{false, true} {
		s, src := newTestServer(t)
		root := filepath.Join(filepath.Dir(src), "app")
		addProjectIn(t, s, root, "local")
		raw := "source: " + src + "\ntargets: {}\nprojects:\n  " + root + ": {targets: [codex], skills: {}}\n"
		if err := os.WriteFile(s.configPath(), []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
		url := "/api/projects?root=" + root
		if shared {
			url += "&shared=true"
		}
		rr := projectRequest(t, s, http.MethodDelete, url, "")
		var response struct{ Remaining bool }
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil || rr.Code != http.StatusOK {
			t.Fatalf("shared=%v: %d %s", shared, rr.Code, rr.Body)
		}
		after, _ := os.ReadFile(s.configPath())
		if kept := strings.Contains(string(after), root); response.Remaining == shared || kept == shared {
			t.Fatalf("shared=%v: remaining %v, config.yaml keeps project %v", shared, response.Remaining, kept)
		}
	}
}

func TestSaveProject_StorageFollowsSettingByDefault(t *testing.T) {
	s, src := newTestServer(t)
	if err := os.WriteFile(s.configPath(), []byte("source: "+src+"\ntargets: {}\nprojects_storage: machine-local\n"), 0644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(filepath.Dir(src), "app")
	addProjectIn(t, s, root, "")
	if after, _ := os.ReadFile(s.configPath()); strings.Contains(string(after), root) {
		t.Fatal("projects_storage: machine-local still saved the project in config.yaml")
	}
	if rr := projectRequest(t, s, http.MethodGet, "/api/projects", ""); !strings.Contains(rr.Body.String(), `"origin":"local"`) {
		t.Fatalf("project is not machine-local: %s", rr.Body)
	}
}

func TestScanProjects_PreviewThenAdd(t *testing.T) {
	s, src := newTestServer(t)
	suite := filepath.Join(filepath.Dir(src), "suite")
	for _, dir := range []string{"app-a/.git", ".worktrees/app-a", "docs"} {
		if err := os.MkdirAll(filepath.Join(suite, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(suite, ".worktrees", "app-a", ".git"), []byte("gitdir: /elsewhere\n"), 0644); err != nil {
		t.Fatal(err)
	}
	body := func(dryRun bool) string {
		return `{"root":"` + suite + `","scan":[".",".worktrees","later"],"targets":["claude"],"skills":{"mode":"","include":[],"exclude":[]},"dryRun":` + map[bool]string{true: "true", false: "false"}[dryRun] + `}`
	}
	type scanReply struct {
		Applied  bool                   `json:"applied"`
		Rows     []map[string]string    `json:"rows"`
		Warnings []projects.ScanWarning `json:"warnings"`
	}
	listed := func() int {
		var list struct {
			Projects []projectItem `json:"projects"`
		}
		json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/projects", "").Body.Bytes(), &list)
		return len(list.Projects)
	}

	rr := projectRequest(t, s, http.MethodPost, "/api/projects/scan", body(true))
	var preview scanReply
	if err := json.Unmarshal(rr.Body.Bytes(), &preview); err != nil || rr.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", rr.Code, rr.Body)
	}
	if preview.Applied || len(preview.Rows) != 3 || listed() != 0 {
		t.Fatalf("preview wrote or missed rows: %+v, %d listed", preview, listed())
	}
	if len(preview.Warnings) != 1 || preview.Warnings[0].Kind != projects.ScanMissing || preview.Warnings[0].Folder != "later" {
		t.Fatalf("warnings %+v", preview.Warnings)
	}

	rr = projectRequest(t, s, http.MethodPost, "/api/projects/scan", body(false))
	var added scanReply
	json.Unmarshal(rr.Body.Bytes(), &added)
	if !added.Applied || listed() != 3 {
		t.Fatalf("apply: %s, %d listed", rr.Body, listed())
	}
	paths := map[string]string{}
	for _, row := range added.Rows {
		paths[row["path"]] = row["name"]
	}
	if paths["."] != "suite" || paths["app-a"] != "app-a" || paths[".worktrees/app-a"] != "worktrees-app-a" {
		t.Fatalf("rows %+v", added.Rows)
	}

	// A rescan, with the root given with a trailing separator, only keeps.
	rr = projectRequest(t, s, http.MethodPost, "/api/projects/scan", strings.Replace(body(false), `"root":"`+suite, `"root":"`+suite+`/`, 1))
	var again scanReply
	json.Unmarshal(rr.Body.Bytes(), &again)
	for _, row := range again.Rows {
		if row["result"] != projects.ScanKept {
			t.Fatalf("rescan: %s", rr.Body)
		}
	}
	if again.Applied || listed() != 3 {
		t.Fatalf("rescan: %s, %d listed", rr.Body, listed())
	}
}

func TestScanProjects_RejectsBadRequests(t *testing.T) {
	s, src := newTestServer(t)
	suite := filepath.Join(filepath.Dir(src), "suite")
	if err := os.MkdirAll(suite, 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"no scan folder":      `{"root":"` + suite + `","scan":[],"targets":["claude"]}`,
		"folder outside root": `{"root":"` + suite + `","scan":["../other"],"targets":["claude"]}`,
		"bad filter":          `{"root":"` + suite + `","scan":["."],"targets":["claude"],"skills":{"mode":"","include":["["],"exclude":[]}}`,
	} {
		if rr := projectRequest(t, s, http.MethodPost, "/api/projects/scan", body); rr.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d %s", name, rr.Code, rr.Body)
		}
	}
}

// The dashboard does not edit a project's extras, so saving its other
// settings keeps them.
func TestSaveProject_KeepsExtras(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	raw := "source: " + src + "\ntargets: {}\nprojects:\n  " + root + ":\n    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n"
	if err := os.WriteFile(s.configPath(), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	body := `{"create":false,"root":"` + root + `","targets":["codex"],"skills":{"mode":"merge","include":[],"exclude":[]},"gitExclude":null}`
	if rr := projectRequest(t, s, http.MethodPut, "/api/projects", body); rr.Code != http.StatusOK {
		t.Fatalf("save project: %d %s", rr.Code, rr.Body)
	}
	var out struct {
		Projects []projects.Item `json:"projects"`
	}
	json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/projects", "").Body.Bytes(), &out)
	if len(out.Projects) != 1 || len(out.Projects[0].Extras) != 1 || out.Projects[0].Extras[0].Name != "instructions" {
		t.Fatalf("extras after a save = %+v, want instructions kept", out.Projects)
	}
}

// The dashboard sends back the gitExclude it listed, so an edit keeps it.
func TestSaveProject_KeepsGitExclude(t *testing.T) {
	s, src := newTestServer(t)
	root := filepath.Join(filepath.Dir(src), "app")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	save := func(create, exclude string) {
		t.Helper()
		body := `{"create":` + create + `,"root":"` + root + `","targets":["claude"],"skills":{"mode":"merge","include":[],"exclude":[]},"gitExclude":` + exclude + `}`
		if rr := projectRequest(t, s, http.MethodPut, "/api/projects", body); rr.Code != http.StatusOK {
			t.Fatalf("save project: %d %s", rr.Code, rr.Body)
		}
	}
	listed := func() projects.Item {
		t.Helper()
		var out struct {
			Projects []projects.Item `json:"projects"`
		}
		json.Unmarshal(projectRequest(t, s, http.MethodGet, "/api/projects", "").Body.Bytes(), &out)
		if len(out.Projects) != 1 {
			t.Fatalf("projects %+v", out.Projects)
		}
		return out.Projects[0]
	}
	save("true", "true")
	if got := listed(); got.GitExclude == nil || !*got.GitExclude || !got.GitExcludeOn {
		t.Fatalf("gitExclude = %v, on = %v, want true", got.GitExclude, got.GitExcludeOn)
	}
	save("false", "true")
	if got := listed(); got.GitExclude == nil || !*got.GitExclude {
		t.Fatalf("after an edit gitExclude = %v, want true", got.GitExclude)
	}
	save("false", "null")
	if got := listed(); got.GitExclude != nil || got.GitExcludeOn {
		t.Fatalf("gitExclude set = %v, on = %v, want unset and off (projects_git_exclude)", got.GitExclude != nil, got.GitExcludeOn)
	}
}

// Regression for #1924: a converted target has a new name, so skills limited to
// the old one left the project and one limited to the tool's own target came in.
func TestConvertProject_RefusesToSwapSkills(t *testing.T) {
	root := filepath.Join(t.TempDir(), "shop")
	s, src := newTestServerWithTargets(t, map[string]string{"shop-claude": filepath.Join(root, ".claude", "skills")})
	skill := func(name, targets string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(src, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: d\n"+targets+"---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	convert := func() *httptest.ResponseRecorder {
		return projectRequest(t, s, http.MethodPost, "/api/projects/convert", `{"root":"`+root+`"}`)
	}
	skill("everywhere", "")
	skill("own", "targets: [shop-claude]\n")
	skill("private", "targets: [claude]\n")

	before, _ := os.ReadFile(s.configPath())
	rr := convert()
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "would lose own") || !strings.Contains(rr.Body.String(), "would also get private") {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if after, _ := os.ReadFile(s.configPath()); !bytes.Equal(before, after) {
		t.Error("the refused conversion wrote config.yaml")
	}

	// As the message says: name the new target too, and keep the other one out.
	skill("own", "targets: [shop-claude, shop@claude]\n")
	target := s.cfg.Targets["shop-claude"]
	target.EnsureSkills().Exclude = []string{"private"}
	s.cfg.Targets["shop-claude"] = target
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if rr := convert(); rr.Code != http.StatusOK {
		t.Errorf("%d %s", rr.Code, rr.Body)
	}
}

// The new target is named after one of the tools that share a folder, and a
// folder in symlink mode holds the whole source whatever its target is called.
func TestConvertProject_ComparesWhatEachFolderGets(t *testing.T) {
	for name, tc := range map[string]struct {
		targets map[string]string // target -> folder in the project
		mode    string
		skills  map[string]string // path in the source -> its targets
		want    int
		says    []string
	}{
		"shared folder": {
			targets: map[string]string{"cursor": ".agents/skills", "codex": ".agents/skills"},
			skills:  map[string]string{"plain": ""},
			want:    http.StatusOK,
		},
		"shared folder, both names": {
			targets: map[string]string{"cursor": ".agents/skills", "codex": ".agents/skills"},
			skills:  map[string]string{"own": "targets: [cursor, codex, shop@codex]\n"},
			want:    http.StatusOK,
		},
		"symlink mode": {
			targets: map[string]string{"shop-claude": ".claude/skills"},
			mode:    "symlink",
			skills:  map[string]string{"own": "targets: [shop-claude]\n", "private": "targets: [claude]\n"},
			want:    http.StatusOK,
		},
		"two folders and a nested skill": {
			targets: map[string]string{"shop-claude": ".claude/skills", "shop-codex": ".agents/skills"},
			skills:  map[string]string{"team/private[1]": "targets: [claude]\n"},
			want:    http.StatusConflict,
			says:    []string{"team__private[[]1]", "exclude of shop-claude, shop-codex"},
		},
		"skill only one of two folders gets": {
			targets: map[string]string{"shop-claude": ".claude/skills", "shop-codex": ".agents/skills"},
			skills:  map[string]string{"own": "targets: [shop-claude, shop@claude, universal]\n"},
			want:    http.StatusConflict,
			says:    []string{"shop-codex would also get own, which another target"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "shop")
			targets := map[string]string{}
			for target, dir := range tc.targets {
				targets[target] = filepath.Join(root, filepath.FromSlash(dir))
			}
			s, src := newTestServerWithTargets(t, targets)
			s.cfg.Mode = tc.mode
			if err := s.cfg.Save(); err != nil {
				t.Fatal(err)
			}
			for path, limit := range tc.skills {
				dir := filepath.Join(src, filepath.FromSlash(path))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+filepath.Base(dir)+"\ndescription: d\n"+limit+"---\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			body, _ := json.Marshal(map[string]string{"root": root})
			rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", string(body))
			if rr.Code != tc.want {
				t.Fatalf("%d %s, want %d", rr.Code, rr.Body, tc.want)
			}
			for _, text := range tc.says {
				if !strings.Contains(rr.Body.String(), text) {
					t.Errorf("%s does not say %q", rr.Body, text)
				}
			}
		})
	}
}

// Agents go by the target's name too.
func TestConvertProject_RefusesToSwapAgents(t *testing.T) {
	root := filepath.Join(t.TempDir(), "shop")
	s, _ := newTestServerWithTargets(t, map[string]string{"shop-claude": filepath.Join(root, ".claude", "skills")})
	target := s.cfg.Targets["shop-claude"]
	target.Agents = &config.ResourceTargetConfig{Path: filepath.Join(root, ".claude", "agents")}
	s.cfg.Targets["shop-claude"] = target
	s.cfg.AgentsSource = t.TempDir()
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	agent := func(name, targets string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(s.cfg.AgentsSource, name+".md"), []byte("---\nname: "+name+"\ndescription: d\n"+targets+"---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	agent("everywhere", "")
	agent("own", "targets: [shop-claude]\n")
	agent("private", "targets: [claude]\n")
	body, _ := json.Marshal(map[string]string{"root": root})
	convert := func() *httptest.ResponseRecorder {
		return projectRequest(t, s, http.MethodPost, "/api/projects/convert", string(body))
	}
	if rr := convert(); rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "would lose own.md") || !strings.Contains(rr.Body.String(), "private: first add them to the agents exclude of shop-claude") {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}

	agent("own", "targets: [shop-claude, shop@claude]\n")
	target = s.cfg.Targets["shop-claude"]
	target.Agents.Exclude = []string{"private"}
	s.cfg.Targets["shop-claude"] = target
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if rr := convert(); rr.Code != http.StatusOK {
		t.Errorf("%d %s", rr.Code, rr.Body)
	}
}

// A variant follows the tool, so no targets: entry keeps it: adding one would
// turn the routing off instead.
func TestConvertProject_RefusesAnotherToolsVariant(t *testing.T) {
	root := filepath.Join(t.TempDir(), "shop")
	s, src := newTestServerWithTargets(t, map[string]string{"work": filepath.Join(root, ".claude", "skills")})
	target := s.cfg.Targets["work"]
	target.Agent, target.ConfigDir = "codex", t.TempDir()
	s.cfg.Targets["work"] = target
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	addSkill(t, src, "_team/skills/claude/review")
	addSkill(t, src, "_team/skills/codex/review")
	testutil.RunGit(t, filepath.Join(src, "_team"), "init")
	body, _ := json.Marshal(map[string]string{"root": root})

	rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", string(body))

	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "would lose _team/skills/codex/review, the variant for another tool") {
		t.Errorf("%d %s", rr.Code, rr.Body)
	}
}

// A project writes one agents folder per shared skills folder, none outside the
// project, and one for every tool that has one.
func TestConvertProject_KeepsEveryAgentsFolder(t *testing.T) {
	for name, tc := range map[string]struct {
		targets map[string][2]string // target -> its skills and agents folder in the project
		mode    string
		want    string // "" when it converts
	}{
		"one folder each":        {map[string][2]string{"shop-claude": {".claude/skills", ".claude/agents"}}, "", ""},
		"linked folder":          {map[string][2]string{"shop-claude": {".claude/skills", ".claude/agents"}}, "symlink", ""},
		"two on one skills":      {map[string][2]string{"cursor": {".agents/skills", ".cursor/agents"}, "muse": {".agents/skills", ".agents/agents"}}, "", ".agents/agents would no longer get agents"},
		"built-in global folder": {map[string][2]string{"claude": {".claude/skills", ""}}, "", ".claude/agents would no longer get agents"},
		"linked for one tool":    {map[string][2]string{"shop-claude": {".claude/skills", ".claude/agents"}, "shop-opencode": {".opencode/skills", ""}}, "symlink", ".opencode/agents would start to get agents"},
	} {
		t.Run(name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "shop")
			paths := map[string]string{}
			for target, dirs := range tc.targets {
				paths[target] = filepath.Join(root, filepath.FromSlash(dirs[0]))
			}
			s, _ := newTestServerWithTargets(t, paths)
			for name, dirs := range tc.targets {
				if dirs[1] != "" {
					target := s.cfg.Targets[name]
					target.Agents = &config.ResourceTargetConfig{Path: filepath.Join(root, filepath.FromSlash(dirs[1])), Mode: tc.mode}
					s.cfg.Targets[name] = target
				}
			}
			s.cfg.AgentsSource = t.TempDir()
			if err := os.WriteFile(filepath.Join(s.cfg.AgentsSource, "a.md"), []byte("---\nname: a\ndescription: d\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := s.cfg.Save(); err != nil {
				t.Fatal(err)
			}
			body, _ := json.Marshal(map[string]string{"root": root})

			rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", string(body))

			if tc.want == "" && rr.Code != http.StatusOK || tc.want != "" && (rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), filepath.FromSlash(tc.want))) {
				t.Errorf("%d %s, want %q", rr.Code, rr.Body, tc.want)
			}
		})
	}
}

// A target that stays may write the same folder; no project target replaces the
// converted one there, so there is no name to add.
func TestConvertProject_NamesTheFolderAnotherTargetKeeps(t *testing.T) {
	root := filepath.Join(t.TempDir(), "shop")
	s, _ := newTestServerWithTargets(t, map[string]string{
		"claude": filepath.Join(root, ".claude", "skills"),
		"keep":   filepath.Join(t.TempDir(), "skills"),
	})
	keep := s.cfg.Targets["keep"]
	keep.Agents = &config.ResourceTargetConfig{Path: config.DefaultAgentTargets()["claude"].Path}
	s.cfg.Targets["keep"] = keep
	s.cfg.AgentsSource = t.TempDir()
	if err := os.WriteFile(filepath.Join(s.cfg.AgentsSource, "own.md"), []byte("---\nname: own\ndescription: d\ntargets: [claude]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"root": root})

	rr := projectRequest(t, s, http.MethodPost, "/api/projects/convert", string(body))

	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "would no longer get own.md") || !strings.Contains(rr.Body.String(), "so claude cannot") {
		t.Errorf("%d %s", rr.Code, rr.Body)
	}
}

func TestRemoveProject_SourceNotAvailable(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "alpha")
	root := filepath.Join(filepath.Dir(src), "app")
	addProject(t, s, root)
	link := filepath.Join(root, ".claude", "skills", "alpha")
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(src, "alpha"), link); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(src, src+"-unmounted"); err != nil {
		t.Fatal(err)
	}

	rr := projectRequest(t, s, http.MethodDelete, "/api/projects?root="+root, "")
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), `"source_unavailable"`) {
		t.Fatalf("want 409 source_unavailable, got %d %s", rr.Code, rr.Body)
	}
	if _, ok := s.cfg.Projects[root]; !ok {
		t.Fatal("a refused removal dropped the project")
	}
	if rr := projectRequest(t, s, http.MethodDelete, "/api/projects?force=true&root="+root, ""); rr.Code != http.StatusOK {
		t.Fatalf("with force: %d %s", rr.Code, rr.Body)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Errorf("force left the link: %v", err)
	}
}
