package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/resource"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// addSkillWithTargets creates a skill with an existing targets field in frontmatter.
func addSkillWithTargets(t *testing.T, sourceDir, name string, targets []string) {
	t.Helper()
	skillDir := filepath.Join(sourceDir, name)
	os.MkdirAll(skillDir, 0755)
	targetYAML := ""
	if len(targets) > 0 {
		targetYAML = "\nmetadata:\n  targets:\n"
		for _, tgt := range targets {
			targetYAML += "    - " + tgt + "\n"
		}
	}
	content := "---\nname: " + name + targetYAML + "\n---\n# " + name
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0644)
}

// addSkillNested creates a skill in a subdirectory (e.g. "folder/skill-name").
func addSkillNested(t *testing.T, sourceDir, relPath string) {
	t.Helper()
	skillDir := filepath.Join(sourceDir, filepath.FromSlash(relPath))
	os.MkdirAll(skillDir, 0755)
	name := filepath.Base(relPath)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: "+name+"\n---\n# "+name), 0644)
}

// A target edit rewrites SKILL.md. The skill's recorded hashes must follow
// that edit, so skillshare's own change is not reported as modified, but must
// not absorb an edit the user made before, or update would overwrite it.
func TestSetTargets_KeepsLocalChangeStateOfRemoteSkill(t *testing.T) {
	for _, edited := range []bool{false, true} {
		t.Run(fmt.Sprintf("edited=%t", edited), func(t *testing.T) {
			s, src := newTestServer(t)
			addSkillNested(t, src, "frontend/skill-a")
			dir := filepath.Join(src, "frontend", "skill-a")
			hashes, err := install.ComputeFileHashes(dir)
			if err != nil {
				t.Fatal(err)
			}
			s.skillsStore = install.NewMetadataStore()
			s.skillsStore.Set("frontend/skill-a", &install.MetadataEntry{Source: "org/repo/skill-a", RepoURL: "https://github.com/org/repo.git", FileHashes: hashes})
			if err := s.skillsStore.Save(src); err != nil {
				t.Fatal(err)
			}
			if edited {
				if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("mine\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}

			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/api/resources/skill-a/targets", bytes.NewBufferString(`{"target":"claude"}`))
			req.SetPathValue("name", "skill-a")
			s.handleSetSkillTargets(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
			}
			if got := s.skillsStore.GetByPath("frontend/skill-a").LocallyModified(dir); got != edited {
				t.Errorf("LocallyModified = %t, want %t", got, edited)
			}
		})
	}
}

func TestHandleSetSkillTargets_KeepsLocalChangeStateOfRemoteAgent(t *testing.T) {
	for _, edited := range []bool{false, true} {
		t.Run(fmt.Sprintf("edited=%t", edited), func(t *testing.T) {
			s, _ := newTestServer(t)
			agentsDir := s.agentsSource()
			if err := os.MkdirAll(agentsDir, 0755); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(agentsDir, "tutor.md")
			if err := os.WriteFile(file, []byte("---\nname: tutor\n---\n# Tutor\n"), 0644); err != nil {
				t.Fatal(err)
			}
			hash, err := utils.FileHashFormatted(file)
			if err != nil {
				t.Fatal(err)
			}
			s.agentsStore = install.NewMetadataStore()
			s.agentsStore.Set("tutor", &install.MetadataEntry{Source: "org/repo/agents/tutor.md", Kind: "agent", RepoURL: "https://github.com/org/repo.git", FileHashes: map[string]string{"tutor.md": hash}})
			if err := s.agentsStore.Save(agentsDir); err != nil {
				t.Fatal(err)
			}
			if edited {
				if err := os.WriteFile(file, []byte("---\nname: tutor\n---\n# Mine\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}

			rr := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, "/api/resources/tutor.md/targets", bytes.NewBufferString(`{"target":"claude"}`))
			req.SetPathValue("name", "tutor.md")
			s.handleSetSkillTargets(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
			}
			if got := s.agentsStore.GetByPath("tutor").AgentLocallyModified(file); got != edited {
				t.Errorf("AgentLocallyModified = %t, want %t", got, edited)
			}
		})
	}
}

// --- Single skill endpoint tests ---

func TestHandleSetSkillTargets_SetTarget(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")

	body := `{"target":"claude"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/my-skill/targets", bytes.NewBufferString(body))
	req.SetPathValue("name", "my-skill")
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("expected success=true, got %v", resp["success"])
	}

	// Verify SKILL.md was updated
	skillMD := filepath.Join(src, "my-skill", "SKILL.md")
	targets := utils.ParseFrontmatterList(skillMD, "targets")
	if len(targets) != 1 || targets[0] != "claude" {
		t.Errorf("expected targets=[claude], got %v", targets)
	}
}

// Setting a target rewrites SKILL.md; the version it replaced stays in the file history.
func TestHandleSetSkillTargets_KeepsTheReplacedVersion(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")
	skillMD := filepath.Join(src, "my-skill", "SKILL.md")
	before, err := os.ReadFile(skillMD)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/api/resources/my-skill/targets", bytes.NewBufferString(`{"target":"claude"}`))
	req.SetPathValue("name", "my-skill")
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	assertKeptVersion(t, skillMD, string(before))

	// Setting the same target again changes nothing and keeps no new version.
	req = httptest.NewRequest(http.MethodPatch, "/api/resources/my-skill/targets", bytes.NewBufferString(`{"target":"claude"}`))
	req.SetPathValue("name", "my-skill")
	rr = httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	assertKeptVersion(t, skillMD, string(before))
}

func TestHandleSetSkillTargets_RemoveTarget(t *testing.T) {
	s, src := newTestServer(t)
	addSkillWithTargets(t, src, "my-skill", []string{"claude", "cursor"})

	body := `{"target":""}`
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/my-skill/targets", bytes.NewBufferString(body))
	req.SetPathValue("name", "my-skill")
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	// Verify targets field was removed
	skillMD := filepath.Join(src, "my-skill", "SKILL.md")
	targets := utils.ParseFrontmatterList(skillMD, "targets")
	if len(targets) != 0 {
		t.Errorf("expected no targets after removal, got %v", targets)
	}
}

func TestHandleSetSkillTargets_NotFound(t *testing.T) {
	s, _ := newTestServer(t)

	body := `{"target":"claude"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/nonexistent/targets", bytes.NewBufferString(body))
	req.SetPathValue("name", "nonexistent")
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d: %s", rr.Code, rr.Body.String())
	}
}

// --- Tracked-repo skills ---

const trackedSkillRel = "_caveman/plugins/caveman/skills/cavecrew"

// addTrackedRepoSkill creates a committed git repo "_caveman" holding one skill
// whose frontmatter targets cursor.
func addTrackedRepoSkill(t *testing.T, sourceDir string) string {
	t.Helper()
	repoDir := filepath.Join(sourceDir, "_caveman")
	skillDir := filepath.Join(sourceDir, filepath.FromSlash(trackedSkillRel))
	os.MkdirAll(skillDir, 0755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: cavecrew\nmetadata:\n  targets:\n    - cursor\n---\n# cavecrew"), 0644)
	initGitRepo(t, repoDir)
	return repoDir
}

// effectiveTargets returns the targets discovery reports for relPath.
func effectiveTargets(t *testing.T, sourceDir, relPath string) []string {
	t.Helper()
	skills, err := ssync.DiscoverSourceSkillsAll(sourceDir)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	for _, d := range skills {
		if d.RelPath == relPath {
			return d.Targets
		}
	}
	t.Fatalf("skill %s not discovered", relPath)
	return nil
}

func setSkillTarget(t *testing.T, s *Server, name, target string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/"+name+"/targets", bytes.NewBufferString(`{"target":"`+target+`"}`))
	req.SetPathValue("name", name)
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleSetSkillTargets_TrackedRepoSkill_OverridesWithoutDirtyingRepo(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := addTrackedRepoSkill(t, src)

	setSkillTarget(t, s, "cavecrew", "claude")

	if got := effectiveTargets(t, src, trackedSkillRel); len(got) != 1 || got[0] != "claude" {
		t.Errorf("expected effective targets [claude], got %v", got)
	}
	if out := runGit(t, repoDir, "status", "--porcelain"); len(out) != 0 {
		t.Errorf("expected clean tracked repo, got:\n%s", out)
	}
}

func TestHandleSetSkillTargets_TrackedRepoSkill_EmptyTargetMeansAll(t *testing.T) {
	s, src := newTestServer(t)
	addTrackedRepoSkill(t, src)

	setSkillTarget(t, s, "cavecrew", "")

	// Must not fall back to the repo's frontmatter [cursor].
	if got := effectiveTargets(t, src, trackedSkillRel); got != nil {
		t.Errorf("expected all targets (nil), got %v", got)
	}
}

func TestHandleSetSkillTargets_InstalledSkill_OverridesSurviveUpdate(t *testing.T) {
	s, src := newTestServer(t)
	addSkillWithTargets(t, src, "notes", []string{"claude"})
	skillDir := filepath.Join(src, "notes")
	skillMD := filepath.Join(skillDir, "SKILL.md")
	original, err := os.ReadFile(skillMD)
	if err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(skillDir)
	if err != nil {
		t.Fatal(err)
	}
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("notes", &install.MetadataEntry{
		Source:     "org/repo/notes",
		RepoURL:    "https://github.com/org/repo.git",
		FileHashes: hashes,
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	// Remove the targets limit via dashboard.
	setSkillTarget(t, s, "notes", "")

	// SKILL.md must remain untouched so upstream stays clean.
	after, err := os.ReadFile(skillMD)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(original) {
		t.Fatalf("installed skill SKILL.md was modified:\ngot:\n%s\nwant:\n%s", after, original)
	}
	if got := effectiveTargets(t, src, "notes"); got != nil {
		t.Fatalf("after removing limit: effective targets = %v, want nil (all targets)", got)
	}

	// Simulate an upstream update replacing SKILL.md (still declaring targets: [claude])
	// and updating the skill's metadata entry.
	updatedContent := "---\nname: notes\nmetadata:\n  targets:\n    - claude\n---\n# notes v2\n"
	if err := os.WriteFile(skillMD, []byte(updatedContent), 0644); err != nil {
		t.Fatal(err)
	}
	newHashes, err := install.ComputeFileHashes(skillDir)
	if err != nil {
		t.Fatal(err)
	}
	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetByPath("notes")
	entry.FileHashes = newHashes
	entry.Version = "v2"
	store.Set("notes", entry)
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	s.skillsStore = store

	// The override must survive the update instead of reverting to [claude].
	if got := effectiveTargets(t, src, "notes"); got != nil {
		t.Fatalf("after update: effective targets = %v, want nil (all targets)", got)
	}

	// Setting an explicit target override also leaves SKILL.md untouched.
	setSkillTarget(t, s, "notes", "cursor")
	if got := effectiveTargets(t, src, "notes"); len(got) != 1 || got[0] != "cursor" {
		t.Fatalf("after setting cursor override: effective targets = %v, want [cursor]", got)
	}
	if cur, err := os.ReadFile(skillMD); err != nil || string(cur) != updatedContent {
		t.Fatalf("SKILL.md changed when setting target override: %v", err)
	}
}

func TestHandleUninstallRepo_RemovesTargetOverrides(t *testing.T) {
	s, src := newTestServer(t)
	addTrackedRepoSkill(t, src)
	setSkillTarget(t, s, "cavecrew", "claude")
	s.skillsStore.SetTargetOverride("_other/skill", []string{"cursor"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/repos/_caveman", nil)
	req.SetPathValue("name", "_caveman")
	rr := httptest.NewRecorder()
	s.handleUninstallRepo(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	overrides := install.LoadMetadataOrNew(src).TargetOverrides
	if _, ok := overrides[trackedSkillRel]; ok {
		t.Errorf("expected override for %s to be removed, got %v", trackedSkillRel, overrides)
	}
	if _, ok := overrides["_other/skill"]; !ok {
		t.Errorf("expected override of another repo to survive, got %v", overrides)
	}
}

func TestHandleBatchUninstall_RemovesTargetOverrides(t *testing.T) {
	s, src := newTestServer(t)
	addTrackedRepoSkill(t, src)
	setSkillTarget(t, s, "cavecrew", "claude")

	b, _ := json.Marshal(batchUninstallRequest{Names: []string{"_caveman"}, Force: true})
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	if overrides := install.LoadMetadataOrNew(src).TargetOverrides; len(overrides) != 0 {
		t.Errorf("expected no target overrides after uninstall, got %v", overrides)
	}
}

func TestHandleSetSkillTargets_TrackedRepoSaveFailureReported(t *testing.T) {
	s, src := newTestServer(t)
	addTrackedRepoSkill(t, src)
	// A directory at the metadata path makes the atomic rename in Save fail.
	if err := os.MkdirAll(filepath.Join(src, install.MetadataFileName), 0755); err != nil {
		t.Fatalf("block metadata file: %v", err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/api/resources/cavecrew/targets", bytes.NewBufferString(`{"target":"claude"}`))
	req.SetPathValue("name", "cavecrew")
	rr := httptest.NewRecorder()
	s.handleSetSkillTargets(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
}

// Exercise the HTTP write boundary; the writer's YAML cases live in utils.
func TestPatchTargetsPreservesCRLFHeader(t *testing.T) {
	s, src := newTestServer(t)
	addSkillWithTargets(t, src, "demo", nil)
	path := filepath.Join(src, "demo", "SKILL.md")
	input := "---\r\nname: demo\r\nusage_count: 012\r\n---\r\nbody\r\n"
	if err := os.WriteFile(path, []byte(input), 0644); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/demo/targets", strings.NewReader(`{"target":"claude"}`)))
	out, err := os.ReadFile(path)
	if err != nil || rr.Code != http.StatusOK || !strings.HasPrefix(string(out), "---\r\nname: demo\r\nusage_count: 012\r\n") ||
		!strings.HasSuffix(string(out), "---\r\nbody\r\n") || strings.Join(utils.ParseFrontmatterList(path, "targets"), ",") != "claude" {
		t.Fatalf("PATCH %d: %s; file %q (%v)", rr.Code, rr.Body.String(), out, err)
	}
}

// Writer preservation is tested in utils. Here the contract is what the dashboard sees.
func TestTargetEndpointsReportFrontmatterRefusal(t *testing.T) {
	for _, endpoint := range []string{"skill", "agent"} {
		t.Run(endpoint, func(t *testing.T) {
			s, src := newTestServer(t)
			name := "skill-a"
			path := filepath.Join(src, name, "SKILL.md")
			if endpoint == "agent" {
				name = "tutor.md"
				path = filepath.Join(s.agentsSource(), name)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			// The requested edit would also change another field.
			input := "---\nname: demo\ntargets: &t [old]\nother: *t\n---\nbody\n"
			if err := os.WriteFile(path, []byte(input), 0644); err != nil {
				t.Fatal(err)
			}
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/"+name+"/targets", strings.NewReader(`{"target":"claude"}`)))
			var res map[string]any
			if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil || rr.Code != http.StatusUnprocessableEntity || res["error_code"] != "target_frontmatter" || !strings.Contains(fmt.Sprint(res["error"]), "edit targets in the file") {
				t.Fatalf("PATCH response: %d %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestTargetWriteIOFailureIsServerError(t *testing.T) {
	rr := httptest.NewRecorder()
	writeTargetError(rr, "skill", &os.PathError{Op: "write", Path: "SKILL.md", Err: os.ErrPermission})
	if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), "permission denied") {
		t.Fatalf("ordinary I/O failure: %d %s", rr.Code, rr.Body.String())
	}
}

// A plugin's skill takes its targets from the plugin: a target written into its
// SKILL.md would make the plugin's next update put the file back.
func TestHandleSetSkillTargets_RefusesABundleSkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "owned")
	s.skillsStore.Set("owned", &install.MetadataEntry{Source: "/plugins/demo/skills/owned", Bundle: "demo"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(src, "owned", "SKILL.md"))

	req := httptest.NewRequest(http.MethodPatch, "/api/resources/owned/targets", bytes.NewBufferString(`{"target":"claude"}`))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	after, _ := os.ReadFile(filepath.Join(src, "owned", "SKILL.md"))
	if rr.Code != http.StatusConflict || string(after) != string(before) {
		t.Fatalf("got %d %s, SKILL.md changed: %v; want 409 and no change", rr.Code, rr.Body.String(), string(after) != string(before))
	}
}

func TestHandleSetSkillTargets_PlainUnderscore(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "_draft")
	addSkill(t, src, "_draft/nested")
	s.skillsStore.SetTargetOverride("_draft", []string{"claude"})
	s.skillsStore.SetTargetOverride("_draft/nested", []string{"cursor"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	setSkillTarget(t, s, "_draft", "")
	if got := effectiveTargets(t, src, "_draft"); len(got) != 0 {
		t.Errorf("expected all targets, got %v", got)
	}
	if got := install.LoadMetadataOrNew(src).TargetOverrides; len(got) != 1 || len(got["_draft/nested"]) != 1 {
		t.Errorf("expected only nested override, got %v", got)
	}
}

func TestHandleBatchUninstall_PlainUnderscore(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "_draft")
	b, _ := json.Marshal(batchUninstallRequest{Names: []string{"_draft"}, Force: true})
	req := httptest.NewRequest(http.MethodPost, "/api/uninstall", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	s.handleBatchUninstall(rr, req)
	if _, err := os.Stat(filepath.Join(src, "_draft")); !os.IsNotExist(err) || rr.Code != http.StatusOK {
		t.Fatalf("uninstall failed: %d %s, stat: %v", rr.Code, rr.Body.String(), err)
	}
}

// team/guide.md and team__guide.md share a flat name, so the dashboard names
// each by its path, nested slash included.
func TestAgentEndpoints_ActOnTheFileTheirRelPathNames(t *testing.T) {
	const nested, literal = "team/guide.md", "team__guide.md"
	contains := func(path, text string) bool {
		data, err := os.ReadFile(path)
		return err == nil && strings.Contains(string(data), text)
	}
	gone := func(dir, rel string) bool {
		_, err := os.Stat(filepath.Join(dir, rel))
		return os.IsNotExist(err)
	}
	disabled := func(dir, rel string) bool {
		agents, _ := resource.AgentKind{}.DiscoverAll(dir)
		for _, a := range agents {
			if a.RelPath == rel {
				return a.Disabled
			}
		}
		return false
	}
	actions := []struct {
		name, method, path, body string
		acted                    func(dir, rel string) bool
	}{
		{"delete", http.MethodDelete, "/api/resources/%s?kind=agent", "", gone},
		{"batch uninstall", http.MethodPost, "/api/uninstall/batch", `{"kind":"agent","names":[%q]}`, gone},
		{"disable", http.MethodPost, "/api/resources/%s/disable?kind=agent", "", disabled},
		{"content save", http.MethodPut, "/api/resources/%s/content?kind=agent", `{"content":"# saved"}`,
			func(dir, rel string) bool { return contains(filepath.Join(dir, rel), "# saved") }},
	}
	for _, action := range actions {
		for _, rel := range []string{nested, literal} {
			t.Run(action.name+" "+rel, func(t *testing.T) {
				s, _ := newTestServer(t)
				dir := s.agentsSource()
				addAgent(t, dir, nested)
				addAgent(t, dir, literal)

				path, body := action.path, action.body
				if strings.Contains(path, "%s") {
					path = fmt.Sprintf(path, url.PathEscape(rel))
				}
				if strings.Contains(body, "%q") {
					body = fmt.Sprintf(body, rel)
				}
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(action.method, path, strings.NewReader(body)))

				other := nested
				if rel == nested {
					other = literal
				}
				if rr.Code != http.StatusOK || !action.acted(dir, rel) || action.acted(dir, other) {
					t.Fatalf("want only %s changed, got %d: %s", rel, rr.Code, rr.Body.String())
				}
			})
		}
	}
}

func TestHandleSetSkillTargets_MissingSkillLeavesNestedAgentUnchanged(t *testing.T) {
	s, _ := newTestServer(t)
	dir := s.agentsSource()
	addAgent(t, dir, "team/guide.md")
	path := filepath.Join(dir, "team/guide.md")
	before := []byte("---\nname: guide\ntargets: [claude]\n---\n# agent")
	if err := os.WriteFile(path, before, 0644); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, "/api/resources/guide/targets", strings.NewReader(`{"target":""}`)))
	after, err := os.ReadFile(path)
	if err != nil || rr.Code != http.StatusNotFound || !bytes.Equal(before, after) {
		t.Fatalf("got %d %s, agent changed: %v, read error: %v", rr.Code, rr.Body.String(), !bytes.Equal(before, after), err)
	}
}
