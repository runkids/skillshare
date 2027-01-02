package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	syncpkg "skillshare/internal/sync"
)

func TestHandlePutSkillContent_WritesFile(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")

	body := editorContentRequest{Content: "---\nname: my-skill\ndescription: edited\n---\n# Updated"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/resources/my-skill/content", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp skillContentResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response decode: %v", err)
	}
	if resp.BytesWritten != len(body.Content) {
		t.Errorf("expected %d bytes written, got %d", len(body.Content), resp.BytesWritten)
	}

	on := filepath.Join(src, "my-skill", "SKILL.md")
	got, err := os.ReadFile(on)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(got) != body.Content {
		t.Errorf("file content mismatch:\nwant: %q\ngot:  %q", body.Content, got)
	}
}

// A save keeps the file it replaced in the file history, so a bad edit can be undone.
func TestHandlePutSkillContent_KeepsTheReplacedVersion(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")
	addAgent(t, s.agentsSource(), "reviewer.md")
	for _, tc := range []struct{ url, path, content string }{
		{"/api/resources/my-skill/content", filepath.Join(src, "my-skill", "SKILL.md"), "---\nname: my-skill\n---\n# Edited"},
		{"/api/resources/reviewer.md/content?kind=agent", filepath.Join(s.agentsSource(), "reviewer.md"), "---\nname: reviewer\n---\n# Edited"},
	} {
		before, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(editorContentRequest{Content: tc.content})
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPut, tc.url, bytes.NewReader(raw)))
		if rr.Code != http.StatusOK {
			t.Fatalf("PUT %s: expected 200, got %d: %s", tc.url, rr.Code, rr.Body.String())
		}
		assertKeptVersion(t, tc.path, string(before))
	}
}

// A skill an unpacked plugin owns is changed from Plugins: an edited skill no
// longer updates with its plugin.
func TestHandlePutSkillContent_RefusesABundleSkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "owned")
	s.skillsStore.Set("owned", &install.MetadataEntry{Source: "/plugins/demo/skills/owned", Bundle: "demo"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(src, "owned", "SKILL.md"))

	raw, _ := json.Marshal(editorContentRequest{Content: "# edited"})
	req := httptest.NewRequest(http.MethodPut, "/api/resources/owned/content", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "skillshare plugin update demo") {
		t.Fatalf("got %d %s, want 409 naming plugin demo", rr.Code, rr.Body.String())
	}
	if after, _ := os.ReadFile(filepath.Join(src, "owned", "SKILL.md")); string(after) != string(before) {
		t.Fatalf("SKILL.md changed to %q", after)
	}
}

// A nested skill that only shares its folder name with a plugin's skill is the
// user's own and stays editable.
func TestHandlePutSkillContent_EditsANestedSkillNamedLikeABundleSkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "mygroup/pdf")
	s.skillsStore.Set("pdf", &install.MetadataEntry{Source: "/plugins/docs/skills/pdf", Bundle: "docs"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	raw, _ := json.Marshal(editorContentRequest{Content: "# edited"})
	req := httptest.NewRequest(http.MethodPut, "/api/resources/mygroup__pdf/content", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("got %d %s, want 200", rr.Code, rr.Body.String())
	}
}

func TestHandlePutSkillContent_NotFound(t *testing.T) {
	s, _ := newTestServer(t)

	body := editorContentRequest{Content: "foo"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/resources/nope/content", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutSkillContent_InvalidJSON(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")

	req := httptest.NewRequest(http.MethodPut, "/api/resources/my-skill/content", strings.NewReader("not-json"))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandlePutSkillContent_TooLarge(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")

	// Assemble a 3 MiB body — exceeds the 2 MiB ceiling.
	huge := make([]byte, 3*1024*1024)
	for i := range huge {
		huge[i] = 'x'
	}
	body := editorContentRequest{Content: string(huge)}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/resources/my-skill/content", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rr.Code)
	}
}

func TestHandlePutSkillContent_AtomicTempCleanup(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")

	body := editorContentRequest{Content: "new content"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/resources/my-skill/content", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected %d", rr.Code)
	}

	entries, err := os.ReadDir(filepath.Join(src, "my-skill"))
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".skillshare-") {
			t.Errorf("temp file left behind: %s", e.Name())
		}
	}
}

func TestHandlePutSkillContent_RefusesLinkedSkillFile(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "my-skill")
	shared := filepath.Join(t.TempDir(), "shared.md")
	if err := os.WriteFile(shared, []byte("---\nname: my-skill\n---\n# Shared"), 0o644); err != nil {
		t.Fatal(err)
	}
	skillFile := filepath.Join(src, "my-skill", "SKILL.md")
	if err := os.Remove(skillFile); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, skillFile); err != nil {
		t.Fatal(err)
	}

	raw, _ := json.Marshal(editorContentRequest{Content: "replaced"})
	req := httptest.NewRequest(http.MethodPut, "/api/resources/my-skill/content", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "is a link; edit its target directly") {
		t.Fatalf("expected 409 link refusal, got %d: %s", rr.Code, rr.Body.String())
	}
	if fi, err := os.Lstat(skillFile); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("SKILL.md is no longer a link: %v", err)
	}
	if got, _ := os.ReadFile(shared); !strings.Contains(string(got), "# Shared") {
		t.Fatalf("shared file was modified: %q", got)
	}
	// The refused file is not read through its link into the file history.
	if files, err := syncpkg.ListFileBackups(); err != nil || len(files) != 0 {
		t.Fatalf("file history = %+v, %v; want none", files, err)
	}
}

func TestHandlePutSkillContent_RejectsTraversal(t *testing.T) {
	// The route only exposes {name}; Go's mux rejects a literal "/" inside
	// {name}, but we still want to confirm `..` as a name doesn't escape.
	s, src := newTestServer(t)
	addSkill(t, src, "victim")

	body := editorContentRequest{Content: "boom"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/resources/..%2Fescape/content", bytes.NewReader(raw))
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	// Any of: 400 / 404 is acceptable — what matters is that the victim's file
	// is untouched.
	got, err := os.ReadFile(filepath.Join(src, "victim", "SKILL.md"))
	if err != nil {
		t.Fatalf("read victim: %v", err)
	}
	if !strings.Contains(string(got), "# victim") {
		t.Errorf("victim content was modified: %q", got)
	}
}

func TestHandlePatchSkillSource_RemoteUpdateFailureDoesNotPersistMetadata(t *testing.T) {
	s, src := newTestServer(t)

	repoDir := filepath.Join(src, "_team-repo")
	skillDir := filepath.Join(repoDir, "skill-a")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("create .git dir: %v", err)
	}
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("create skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: skill-a\n---\n# skill-a"), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-repo/skill-a", &install.MetadataEntry{
		Source:  "https://github.com/old/repo/skill-a",
		RepoURL: "https://github.com/old/repo.git",
		Tracked: true,
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	body := patchSourceRequest{Source: "https://github.com/new/repo/skill-a"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/_team-repo__skill-a/source", bytes.NewReader(raw))
	req.SetPathValue("name", "_team-repo__skill-a")
	rr := httptest.NewRecorder()
	s.handlePatchSkillSource(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "failed to update git remote URL") {
		t.Fatalf("response %q does not mention remote update failure", rr.Body.String())
	}

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	entry := store.Get("_team-repo/skill-a")
	if entry == nil {
		t.Fatal("metadata entry missing")
	}
	if entry.Source != "https://github.com/old/repo/skill-a" {
		t.Fatalf("metadata Source = %q, want old source", entry.Source)
	}
	if entry.RepoURL != "https://github.com/old/repo.git" {
		t.Fatalf("metadata RepoURL = %q, want old repo URL", entry.RepoURL)
	}
}

func TestHandlePatchSkillSource_UpdatesRemoteAndMetadata(t *testing.T) {
	s, src := newTestServer(t)

	repoDir := filepath.Join(src, "_team-repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatalf("create repo dir: %v", err)
	}
	initGitRepo(t, repoDir)
	cmd := exec.Command("git", "remote", "add", "origin", "https://github.com/old/repo.git")
	cmd.Dir = repoDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote add failed: %v\n%s", err, out)
	}

	skillDir := filepath.Join(repoDir, "skill-a")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("create skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: skill-a\n---\n# skill-a"), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-repo/skill-a", &install.MetadataEntry{
		Source:  "https://github.com/old/repo/skill-a",
		RepoURL: "https://github.com/old/repo.git",
		Tracked: true,
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	// A mixed source and content edit must reject a stale draft before changing origin.
	stale := instructionsRequest(t, s, http.MethodPatch, "/api/resources/_team-repo__skill-a/source", `{"source":"https://github.com/new/repo/skill-a","expectedVersion":"older"}`)
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale patch: %d %s", stale.Code, stale.Body.String())
	}
	remote := exec.Command("git", "remote", "get-url", "origin")
	remote.Dir = repoDir
	if out, err := remote.Output(); err != nil || strings.TrimSpace(string(out)) != "https://github.com/old/repo.git" {
		t.Fatalf("origin after stale save: %s (%v)", out, err)
	}

	body := patchSourceRequest{Source: "https://github.com/new/repo/skill-a"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/_team-repo__skill-a/source", bytes.NewReader(raw))
	req.SetPathValue("name", "_team-repo__skill-a")
	rr := httptest.NewRecorder()
	s.handlePatchSkillSource(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	cmd = exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = repoDir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git remote get-url failed: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "https://github.com/new/repo.git" {
		t.Fatalf("remote URL = %q, want %q", got, "https://github.com/new/repo.git")
	}

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	entry := store.Get("_team-repo/skill-a")
	if entry == nil {
		t.Fatal("metadata entry missing")
	}
	if entry.Source != "https://github.com/new/repo/skill-a" {
		t.Fatalf("metadata Source = %q, want new source", entry.Source)
	}
	if entry.RepoURL != "https://github.com/new/repo.git" {
		t.Fatalf("metadata RepoURL = %q, want new repo URL", entry.RepoURL)
	}
}

// TestFindRepoRoot_ExcludesSourceRoot guards the origin-hijack regression: when
// the skills source root is itself a git repo (e.g. GitSync-backed), a nested
// non-tracked skill must NOT resolve the source root as its tracked repo —
// otherwise editing that skill's source rewrites the source root repo's origin.
func TestFindRepoRoot_ExcludesSourceRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "frontend", "react", "react-doctor")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	// Nested skill with no .git of its own: source root must be ignored.
	if got := findRepoRoot(nested, root); got != "" {
		t.Fatalf("findRepoRoot resolved source root as tracked repo: %q", got)
	}

	// A real tracked repo (.git in a subdirectory) is still found.
	tracked := filepath.Join(root, "_repo")
	if err := os.MkdirAll(filepath.Join(tracked, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findRepoRoot(tracked, root); got != tracked {
		t.Fatalf("findRepoRoot(%q) = %q, want %q", tracked, got, tracked)
	}

	// Sibling dir sharing a name prefix must not be treated as inside root.
	sibling := root + "-extra"
	if err := os.MkdirAll(filepath.Join(sibling, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findRepoRoot(filepath.Join(sibling, "skill"), root); got != "" {
		t.Fatalf("findRepoRoot leaked into sibling dir: %q", got)
	}
}

func TestHandlePutSkillContent_FollowedSourceLink(t *testing.T) {
	for _, follow := range []bool{true, false} {
		s, src := newTestServer(t)
		checkout := filepath.Join(t.TempDir(), "checkout")
		if err := os.MkdirAll(filepath.Join(checkout, "foo"), 0o755); err != nil {
			t.Fatal(err)
		}
		original := "---\nname: foo\n---\n# Foo"
		if err := os.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), []byte(original), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(checkout, filepath.Join(src, "_dev-skills")); err != nil {
			t.Fatal(err)
		}
		if follow {
			cfgPath := os.Getenv("SKILLSHARE_CONFIG")
			raw, _ := os.ReadFile(cfgPath)
			if err := os.WriteFile(cfgPath, append(raw, "follow_source_links: true\n"...), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := s.reloadConfig(); err != nil {
				t.Fatal(err)
			}
		}

		edited := "---\nname: foo\ndescription: edited\n---\n# Foo"
		raw, _ := json.Marshal(editorContentRequest{Content: edited})
		req := httptest.NewRequest(http.MethodPut, "/api/resources/_dev-skills__foo/content", bytes.NewReader(raw))
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, req)

		got, _ := os.ReadFile(filepath.Join(checkout, "foo", "SKILL.md"))
		if follow {
			if rr.Code != http.StatusOK || string(got) != edited {
				t.Fatalf("follow on: %d %s, checkout = %q", rr.Code, rr.Body.String(), got)
			}
			// The history is kept under the path inside the source.
			assertKeptVersion(t, filepath.Join(src, "_dev-skills", "foo", "SKILL.md"), original)
		} else if rr.Code == http.StatusOK || string(got) != original {
			t.Fatalf("follow off must refuse: %d, checkout = %q", rr.Code, got)
		}
	}
}

func TestHandlePatchSkillSource_RefusesABundleSkill(t *testing.T) {
	s, src := newTestServer(t)
	if err := os.MkdirAll(filepath.Join(src, "owned"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "owned", "SKILL.md"), []byte("---\nname: owned\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("owned", &install.MetadataEntry{Source: "https://github.com/old/repo/owned", Bundle: "demo"})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	raw, _ := json.Marshal(patchSourceRequest{Source: "https://github.com/new/repo/owned"})
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/owned/source", bytes.NewReader(raw))
	req.SetPathValue("name", "owned")
	rr := httptest.NewRecorder()
	s.handlePatchSkillSource(rr, req)

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "skillshare plugin update demo") {
		t.Fatalf("got %d %s, want 400 naming bundle demo", rr.Code, rr.Body.String())
	}
	if got := install.LoadMetadataOrNew(src).Get("owned").Source; got != "https://github.com/old/repo/owned" {
		t.Errorf("source = %q, the refused patch rewrote it", got)
	}
}

func TestHandlePatchSkillSource_ProjectModeUpdatesConfigAndLockfile(t *testing.T) {
	s, projectRoot := newProjectTargetServer(t, nil)
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	addSkill(t, skillsDir, "one")
	addSkill(t, skillsDir, "two")

	oldSrcOne := "file:///tmp/old-repo//skills/one"
	newSrcOne := "file:///tmp/new-repo//skills/one"
	otherSrcTwo := "file:///tmp/other-repo//skills/two"
	commitOne := "1111111111111111111111111111111111111111"
	commitTwo := "2222222222222222222222222222222222222222"
	staleLocalCommitTwo := "3333333333333333333333333333333333333333"

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("one", &install.MetadataEntry{
		Source:   oldSrcOne,
		RepoURL:  "file:///tmp/old-repo",
		Subdir:   "skills/one",
		Commit:   commitOne,
		TreeHash: "tree-one",
	})
	s.skillsStore.Set("two", &install.MetadataEntry{
		Source:   otherSrcTwo,
		RepoURL:  "file:///tmp/other-repo",
		Subdir:   "skills/two",
		Commit:   staleLocalCommitTwo,
		TreeHash: "tree-two-local",
	})
	if err := s.skillsStore.Save(skillsDir); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	s.projectCfg.Skills = []config.SkillEntry{
		{Name: "one", Source: oldSrcOne},
		{Name: "two", Source: otherSrcTwo},
	}
	if err := s.projectCfg.Save(projectRoot); err != nil {
		t.Fatalf("save project config: %v", err)
	}
	lockDir := config.ProjectDir(projectRoot)
	initialLock := &install.Lock{
		Skills: map[string]install.LockEntry{
			"one": {Source: oldSrcOne, Commit: commitOne, TreeHash: "tree-one"},
			"two": {Source: otherSrcTwo, Commit: commitTwo, TreeHash: "tree-two-locked"},
		},
	}
	if err := initialLock.Save(lockDir); err != nil {
		t.Fatalf("save initial lock: %v", err)
	}

	raw, _ := json.Marshal(patchSourceRequest{Source: newSrcOne})
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/one/source", bytes.NewReader(raw))
	req.SetPathValue("name", "one")
	rr := httptest.NewRecorder()
	s.handlePatchSkillSource(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	// Verify metadata, config.yaml, and skills.lock.json all moved to newSrcOne,
	// while unrelated skill "two" kept its original config source and lock pin.
	loadedCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		t.Fatalf("load project config: %v", err)
	}
	cfgByName := map[string]string{}
	for _, sk := range loadedCfg.Skills {
		cfgByName[sk.FullName()] = sk.Source
	}
	if cfgByName["one"] != newSrcOne {
		t.Errorf("config.yaml source for one = %q, want %q", cfgByName["one"], newSrcOne)
	}
	if cfgByName["two"] != otherSrcTwo {
		t.Errorf("config.yaml source for two = %q, want %q", cfgByName["two"], otherSrcTwo)
	}

	loadedLock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatalf("load lock: %v", err)
	}
	if got := loadedLock.Skills["one"]; got.Source != newSrcOne || got.Commit != commitOne || got.TreeHash != "tree-one" {
		t.Errorf("lock entry for one = %+v, want source=%q commit=%q tree=tree-one", got, newSrcOne, commitOne)
	}
	if got := loadedLock.Skills["two"]; got.Source != otherSrcTwo || got.Commit != commitTwo || got.TreeHash != "tree-two-locked" {
		t.Errorf("lock entry for two changed unexpectedly = %+v", got)
	}
}

func TestHandlePatchSkillSource_ProjectModeUpdatesGroupedAndTrackedRepo(t *testing.T) {
	s, projectRoot := newProjectTargetServer(t, nil)
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")

	// 1) Grouped skill: frontend/one
	groupedDir := filepath.Join(skillsDir, "frontend", "one")
	if err := os.MkdirAll(groupedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(groupedDir, "SKILL.md"), []byte("---\nname: one\n---\n# one"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2) Tracked repo: _team-repo containing skill-a
	repoDir := filepath.Join(skillsDir, "_team-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, "skill-a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "skill-a", "SKILL.md"), []byte("---\nname: skill-a\n---\n# skill-a"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, repoDir)
	cmd := exec.Command("git", "remote", "add", "origin", "https://github.com/old/team.git")
	cmd.Dir = repoDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote add failed: %v\n%s", err, out)
	}
	headOut, err := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("git rev-parse HEAD: %v", err)
	}
	repoCommit := strings.TrimSpace(string(headOut))

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("frontend/one", &install.MetadataEntry{
		Source:  "https://github.com/old/fe/skills/one",
		RepoURL: "https://github.com/old/fe.git",
		Group:   "frontend",
		Commit:  "4444444444444444444444444444444444444444",
	})
	s.skillsStore.Set("_team-repo", &install.MetadataEntry{
		Source:  "https://github.com/old/team",
		RepoURL: "https://github.com/old/team.git",
		Tracked: true,
	})
	s.skillsStore.Set("_team-repo/skill-a", &install.MetadataEntry{
		Source:  "https://github.com/old/team/skill-a",
		RepoURL: "https://github.com/old/team.git",
		Tracked: true,
	})
	if err := s.skillsStore.Save(skillsDir); err != nil {
		t.Fatal(err)
	}

	s.projectCfg.Skills = []config.SkillEntry{
		{Name: "one", Group: "frontend", Source: "https://github.com/old/fe/skills/one"},
		{Name: "_team-repo", Source: "https://github.com/old/team", Tracked: true},
	}
	if err := s.projectCfg.Save(projectRoot); err != nil {
		t.Fatal(err)
	}
	lockDir := config.ProjectDir(projectRoot)
	if err := (&install.Lock{
		Skills: map[string]install.LockEntry{
			"frontend/one": {Source: "https://github.com/old/fe/skills/one", Commit: "4444444444444444444444444444444444444444"},
			"_team-repo":   {Source: "https://github.com/old/team", Commit: repoCommit},
		},
	}).Save(lockDir); err != nil {
		t.Fatal(err)
	}

	// Patch grouped skill
	raw1, _ := json.Marshal(patchSourceRequest{Source: "https://github.com/new/fe/skills/one"})
	req1 := httptest.NewRequest(http.MethodPatch, "/api/resources/frontend__one/source", bytes.NewReader(raw1))
	req1.SetPathValue("name", "frontend__one")
	rr1 := httptest.NewRecorder()
	s.handlePatchSkillSource(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("grouped patch failed: %d %s", rr1.Code, rr1.Body.String())
	}

	// Patch tracked repo via child skill
	raw2, _ := json.Marshal(patchSourceRequest{Source: "https://github.com/new/team/skill-a"})
	req2 := httptest.NewRequest(http.MethodPatch, "/api/resources/_team-repo__skill-a/source", bytes.NewReader(raw2))
	req2.SetPathValue("name", "_team-repo__skill-a")
	rr2 := httptest.NewRecorder()
	s.handlePatchSkillSource(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("tracked patch failed: %d %s", rr2.Code, rr2.Body.String())
	}

	loadedCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	cfgByName := map[string]string{}
	for _, sk := range loadedCfg.Skills {
		cfgByName[sk.FullName()] = sk.Source
	}
	if cfgByName["frontend/one"] != "https://github.com/new/fe/skills/one" {
		t.Errorf("config frontend/one = %q, want new source", cfgByName["frontend/one"])
	}
	if cfgByName["_team-repo"] != "https://github.com/new/team" {
		t.Errorf("config _team-repo = %q, want https://github.com/new/team", cfgByName["_team-repo"])
	}

	loadedLock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := loadedLock.Skills["frontend/one"]; got.Source != "https://github.com/new/fe/skills/one" || got.Commit != "4444444444444444444444444444444444444444" {
		t.Errorf("lock frontend/one = %+v", got)
	}
	if got := loadedLock.Skills["_team-repo"]; got.Source != "https://github.com/new/team" || got.Commit != repoCommit {
		t.Errorf("lock _team-repo = %+v", got)
	}
}

func TestHandlePatchSkillSource_ProjectModeTeammateInstallSucceedsAfterRepoMove(t *testing.T) {
	// Reproduce #1983 end-to-end: move a local git repo, patch the skill's Source URL
	// via project dashboard, then verify a teammate can install from the updated
	// config.yaml + skills.lock.json.
	tmp := t.TempDir()
	oldRepo := filepath.Join(tmp, "old-repo")
	skillSrc := filepath.Join(oldRepo, "skills", "one")
	if err := os.MkdirAll(skillSrc, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillSrc, "SKILL.md"), []byte("---\nname: one\n---\n# One"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, oldRepo)
	headOut, err := exec.Command("git", "-C", oldRepo, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("rev-parse HEAD: %v", err)
	}
	commitSHA := strings.TrimSpace(string(headOut))

	newRepo := filepath.Join(tmp, "new-repo")
	if err := os.Rename(oldRepo, newRepo); err != nil {
		t.Fatalf("rename repo: %v", err)
	}

	s, projectRoot := newProjectTargetServer(t, nil)
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	addSkill(t, skillsDir, "one")

	oldURL := "file://" + oldRepo + "//skills/one"
	newURL := "file://" + newRepo + "//skills/one"

	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("one", &install.MetadataEntry{
		Source:  oldURL,
		RepoURL: "file://" + oldRepo,
		Subdir:  "skills/one",
		Commit:  commitSHA,
	})
	if err := s.skillsStore.Save(skillsDir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Skills = []config.SkillEntry{{Name: "one", Source: oldURL}}
	if err := s.projectCfg.Save(projectRoot); err != nil {
		t.Fatal(err)
	}
	lockDir := config.ProjectDir(projectRoot)
	if err := (&install.Lock{
		Skills: map[string]install.LockEntry{
			"one": {Source: oldURL, Commit: commitSHA},
		},
	}).Save(lockDir); err != nil {
		t.Fatal(err)
	}

	raw, _ := json.Marshal(patchSourceRequest{Source: newURL})
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/one/source", bytes.NewReader(raw))
	req.SetPathValue("name", "one")
	rr := httptest.NewRecorder()
	s.handlePatchSkillSource(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch failed: %d %s", rr.Code, rr.Body.String())
	}

	// Simulate a teammate cloning only config.yaml and skills.lock.json (no installed skills).
	teammateRoot := t.TempDir()
	teammateCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		t.Fatalf("load updated config: %v", err)
	}
	teammateLock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatalf("load updated lock: %v", err)
	}
	if got := teammateLock.CommitFor("one", newURL); got != commitSHA {
		t.Fatalf("teammate lock CommitFor(one, %q) = %q, want %q", newURL, got, commitSHA)
	}
	teammateSkillsDir := filepath.Join(teammateRoot, ".skillshare", "skills")
	if err := os.MkdirAll(teammateSkillsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	teammateServer := NewProject(&config.Config{Source: teammateSkillsDir, Mode: "merge"}, teammateCfg, teammateRoot, "127.0.0.1:0", "", "")
	ctx := serverInstallContext{s: teammateServer}
	res, err := install.InstallFromConfig(ctx, install.InstallOptions{Lock: teammateLock, SkipAudit: true})
	if err != nil {
		t.Fatalf("teammate InstallFromConfig failed: %v", err)
	}
	if len(res.Failures) > 0 {
		t.Fatalf("teammate install had failures: %+v", res.Failures)
	}
	if _, err := os.Stat(filepath.Join(teammateSkillsDir, "one", "SKILL.md")); err != nil {
		t.Fatalf("teammate skill 'one' not installed: %v", err)
	}
}

// A source typed with a login: the record keeps it for updates, and the files
// that teammates get do not. The tracked repo has no record, so its entry is
// written from the clone URL.
func TestHandlePatchSkillSource_ProjectKeepsTheLoginOut(t *testing.T) {
	const old, oldLogin = "https://example.com/o/old.git", "https://user:before@example.com/o/old.git"
	const login, clean = "https://user:s3cret@example.com/o/new.git", "https://example.com/o/new.git"
	const sha = "8f14e45fceea167a5a36dedd4bea2543ce848564"
	s, projectRoot := newProjectTargetServer(t, nil)
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	addSkill(t, skillsDir, "one")
	repoDir := filepath.Join(skillsDir, "_team")
	addSkill(t, repoDir, "two")
	initGitRepo(t, repoDir)
	if out, err := exec.Command("git", "-C", repoDir, "remote", "add", "origin", oldLogin).CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("one", &install.MetadataEntry{Source: old, RepoURL: old, Commit: sha})
	if err := s.skillsStore.Save(skillsDir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Skills = []config.SkillEntry{{Name: "one", Source: old}, {Name: "_team", Source: strings.TrimSuffix(oldLogin, ".git"), Tracked: true}}
	if err := s.projectCfg.Save(projectRoot); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"one", "_team__two"} {
		requestOK(t, s, http.MethodPatch, "/api/resources/"+name+"/source?kind=skill", `{"source":"`+login+`"}`)
	}

	loaded, err := config.LoadProject(projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	want := []config.SkillEntry{{Name: "one", Source: clean}, {Name: "_team", Source: strings.TrimSuffix(clean, ".git"), Tracked: true}}
	if !reflect.DeepEqual(loaded.Skills, want) {
		t.Errorf("config skills = %+v, want %+v", loaded.Skills, want)
	}
	lock, err := install.LoadLock(config.ProjectDir(projectRoot))
	if err != nil {
		t.Fatal(err)
	}
	if got := lock.Skills["one"]; got.Source != clean || got.Commit != sha {
		t.Errorf("pin = %+v, want %q at %s", got, clean, sha)
	}
	if got := s.skillsStore.GetExact("one").Source; got != login {
		t.Errorf("recorded source = %q, want it as typed", got)
	}
}

// gitFileRepo commits files into a new local repository and returns its
// file:// URL, so an edit can be read back from it like from any remote.
func gitFileRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	initGitRepo(t, dir)
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-m", "files"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s %v", args, out, err)
		}
	}
	return "file://" + filepath.ToSlash(dir)
}

func patchSource(t *testing.T, s *Server, name, source string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(patchSourceRequest{Source: source})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/resources/"+name+"/source", bytes.NewReader(body))
	req.SetPathValue("name", name)
	s.handlePatchSkillSource(rr, req)
	return rr
}

// A skill installed from a folder of a repository keeps that folder when the
// source URL is edited to an address that names the repository alone (a fork
// copied from the browser), as long as the new repository still has that
// folder. Without it the record points at the repository root, and
// `update <name>` reports the skill as deleted upstream.
func TestHandlePatchSkillSource_KeepsTheFolderOfARepositorySkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "pdf")
	oldRepo := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# old"})
	fork := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# fork", "README.md": "fork"})
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("pdf", &install.MetadataEntry{
		Source:  oldRepo + "//skills/pdf",
		Type:    "git-https-subdir",
		RepoURL: oldRepo,
		Subdir:  "skills/pdf",
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	requestOK(t, s, http.MethodPatch, "/api/resources/pdf/source", `{"source":"`+fork+`"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetExact("pdf")
	if entry == nil {
		t.Fatal("metadata entry missing")
	}
	wantSource := fork + "//skills/pdf"
	if entry.Source != wantSource {
		t.Errorf("Source = %q, want %q", entry.Source, wantSource)
	}
	if entry.RepoURL != fork || entry.Subdir != "skills/pdf" {
		t.Errorf("record = %+v, want fork repo and subdir skills/pdf", entry)
	}
	source, err := install.RecordedSource(entry, install.ParseOptions{})
	if err != nil {
		t.Fatalf("recorded source no longer parses: %v", err)
	}
	if source.Subdir != "skills/pdf" {
		t.Errorf("RecordedSource subdir = %q, want skills/pdf", source.Subdir)
	}
}

// A skill that moved to the root of its repository keeps working: the edit
// drops the folder it no longer has, so `update` finds the root SKILL.md
// instead of reporting the skill as deleted upstream.
func TestHandlePatchSkillSource_SkillMovedToTheRepositoryRoot(t *testing.T) {
	s, src := newTestServer(t)
	oldRepo := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# old pdf"})
	fork := gitFileRepo(t, map[string]string{"SKILL.md": "---\nname: pdf\n---\n# fork root skill"})
	parsed, err := install.ParseSource(oldRepo + "//skills/pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := install.Install(parsed, filepath.Join(src, "pdf"), install.InstallOptions{SkipAudit: true}); err != nil {
		t.Fatalf("install: %v", err)
	}
	s.skillsStore = install.LoadMetadataOrNew(src)

	rr := patchSource(t, s, "pdf", fork)
	if rr.Code != http.StatusOK {
		t.Fatalf("PATCH = %d: %s", rr.Code, rr.Body.String())
	}
	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetExact("pdf")
	if entry == nil || entry.Source != fork || entry.RepoURL != fork || entry.Subdir != "" {
		t.Fatalf("record = %+v, want the fork at its root", entry)
	}
	s.skillsStore = store

	item := s.updateSingleByKind("pdf", "", false, true, false)
	if item.Action != "updated" {
		t.Fatalf("update = %+v, want updated", item)
	}
	got, err := os.ReadFile(filepath.Join(src, "pdf", "SKILL.md"))
	if err != nil || !strings.Contains(string(got), "fork root skill") {
		t.Errorf("SKILL.md after update = %q (%v), want the fork's root skill", got, err)
	}
}

// A link straight to a SKILL.md is a complete address and is saved as typed.
func TestHandlePatchSkillSource_AcceptsALinkToTheSkillFileAsTyped(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "pdf")
	oldRepo := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# old"})
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("pdf", &install.MetadataEntry{
		Source:  oldRepo + "//skills/pdf",
		Type:    "git-https-subdir",
		RepoURL: oldRepo,
		Subdir:  "skills/pdf",
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	const link = "https://github.com/fork/pdf/blob/main/SKILL.md"

	requestOK(t, s, http.MethodPatch, "/api/resources/pdf/source", `{"source":"`+link+`"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetExact("pdf")
	if entry == nil || entry.Source != link || entry.Subdir != "" {
		t.Errorf("record = %+v, want the link as typed, at the repository root", entry)
	}
}

// The new address names the repository alone, but the new repository has
// neither the recorded folder nor a root SKILL.md: the edit is refused and
// nothing is written, so update is not left looking in a folder that is not
// there.
func TestHandlePatchSkillSource_RefusesAFolderTheNewRepositoryLacks(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "pdf")
	oldRepo := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# old"})
	fork := gitFileRepo(t, map[string]string{"skills/other/SKILL.md": "---\nname: other\n---\n# other"})
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("pdf", &install.MetadataEntry{
		Source:  oldRepo + "//skills/pdf",
		Type:    "git-https-subdir",
		RepoURL: oldRepo,
		Subdir:  "skills/pdf",
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	rr := patchSource(t, s, "pdf", fork)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "neither the folder") {
		t.Fatalf("PATCH = %d: %s, want 400 naming the missing folder", rr.Code, rr.Body.String())
	}
	entry := install.LoadMetadataOrNew(src).GetExact("pdf")
	if entry.Source != oldRepo+"//skills/pdf" || entry.RepoURL != oldRepo || entry.Subdir != "skills/pdf" {
		t.Errorf("record = %+v, the refused edit changed it", entry)
	}
}

// A repository that cannot be read is refused before anything is written.
func TestHandlePatchSkillSource_RefusesAnUnreachableRepository(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "pdf")
	oldRepo := gitFileRepo(t, map[string]string{"skills/pdf/SKILL.md": "---\nname: pdf\n---\n# old"})
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("pdf", &install.MetadataEntry{
		Source:  oldRepo + "//skills/pdf",
		Type:    "git-https-subdir",
		RepoURL: oldRepo,
		Subdir:  "skills/pdf",
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	missing := "file://" + filepath.ToSlash(filepath.Join(t.TempDir(), "gone", "repo"))

	rr := patchSource(t, s, "pdf", missing)
	if rr.Code != http.StatusBadGateway || !strings.Contains(rr.Body.String(), "the source was not changed") {
		t.Fatalf("PATCH = %d: %s, want a refusal saying nothing changed", rr.Code, rr.Body.String())
	}
	entry := install.LoadMetadataOrNew(src).GetExact("pdf")
	if entry.Source != oldRepo+"//skills/pdf" || entry.RepoURL != oldRepo || entry.Subdir != "skills/pdf" {
		t.Errorf("record = %+v, the refused edit changed it", entry)
	}
}

// An agent installed from a folder of a repository: its Subdir is the place of
// its file in the repository, not part of its address. Editing the address to
// another repository keeps that place, so `update` installs the agent the
// repository keeps at agents/helper.md, not whatever file sits at the root.
func TestHandlePatchSkillSource_AgentKeepsItsPlaceInTheRepository(t *testing.T) {
	oldRepo := gitFileRepo(t, map[string]string{
		"pkg/agents/helper.md": "---\nname: helper\n---\n# old pkg helper",
		"pkg/SKILL.md":         "---\nname: pkg\n---\n# pkg",
	})
	fork := gitFileRepo(t, map[string]string{
		"pkg/agents/helper.md": "---\nname: helper\n---\n# fork pkg helper",
		"pkg/SKILL.md":         "---\nname: pkg\n---\n# fork pkg",
		"agents/helper.md":     "---\nname: helper\n---\n# fork root helper",
	})
	s, _ := newTestServer(t)
	agentsDir := s.agentsSource()
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source, err := install.ParseSource(oldRepo + "//pkg")
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := install.DiscoverFromGitSubdir(source)
	if err != nil {
		t.Fatal(err)
	}
	defer install.CleanupDiscovery(discovery)
	if len(discovery.Agents) != 1 {
		t.Fatalf("agents = %+v, want helper", discovery.Agents)
	}
	if _, err := install.InstallAgentFromDiscovery(discovery, discovery.Agents[0], agentsDir, install.InstallOptions{SourceDir: agentsDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	s.agentsStore = install.LoadMetadataOrNew(agentsDir)

	requestOK(t, s, http.MethodPatch, "/api/resources/helper.md/source?kind=agent", `{"source":"`+fork+`//pkg"}`)

	store, err := install.LoadMetadata(agentsDir)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetExact("helper")
	if entry == nil || entry.Source != fork+"//pkg" || entry.RepoURL != fork {
		t.Fatalf("record = %+v, want the fork's pkg folder", entry)
	}
	if entry.Subdir != "agents/helper.md" {
		t.Fatalf("Subdir = %q, want agents/helper.md, the place of the agent in the repository", entry.Subdir)
	}
	s.agentsStore = store

	item := s.updateSingleByKind("helper.md", "agent", false, true, false)
	if item.Action != "updated" {
		t.Fatalf("update = %+v, want updated", item)
	}
	got, err := os.ReadFile(filepath.Join(agentsDir, "helper.md"))
	if err != nil || !strings.Contains(string(got), "fork pkg helper") {
		t.Errorf("agent after update = %q (%v), want the fork's pkg/agents/helper.md", got, err)
	}
}

// An agent whose record came from a project's config.yaml names its file by
// its name alone. Editing its source to the fork's address saves that address
// as typed; the agent's place is not part of it, so nothing like
// "fork//helper.md" is written into the shared config.
func TestHandlePatchSkillSource_ProjectAgentSavesTheAddressAsTyped(t *testing.T) {
	oldRepo := gitFileRepo(t, map[string]string{"pkg/agents/helper.md": "---\nname: helper\n---\n# old pkg helper"})
	fork := gitFileRepo(t, map[string]string{"pkg/agents/helper.md": "---\nname: helper\n---\n# fork pkg helper"})
	s, root := newProjectTargetServer(t, nil)
	agentsDir := s.agentsSource()
	addAgent(t, agentsDir, "helper.md")
	declared := oldRepo + "//pkg/agents/helper.md"
	s.agentsStore = install.NewMetadataStore()
	s.agentsStore.Set("helper", &install.MetadataEntry{
		Kind:    install.MetadataKindAgent,
		Source:  declared,
		RepoURL: oldRepo,
		Subdir:  "helper.md", // as a record rebuilt from config.yaml has it: the file's name
	})
	if err := s.agentsStore.Save(agentsDir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Agents = []config.ResourceEntry{{Name: "helper", Kind: install.MetadataKindAgent, Source: declared}}
	if err := s.projectCfg.Save(root); err != nil {
		t.Fatal(err)
	}

	requestOK(t, s, http.MethodPatch, "/api/resources/helper.md/source?kind=agent", `{"source":"`+fork+`"}`)

	loaded, err := config.LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Agents) != 1 || loaded.Agents[0].Source != fork {
		t.Errorf("config agents = %+v, want one from %s as typed", loaded.Agents, fork)
	}
	if entry := install.LoadMetadataOrNew(agentsDir).GetExact("helper"); entry == nil || entry.Source != fork {
		t.Errorf("record = %+v, want the address as typed", entry)
	}
}

// A tracked repository whose skills have no records of their own: editing a
// skill's source URL updates the repository's record and its origin. It does
// not add a member record, which used to leave the repo on the old address,
// and it writes no RepoURL: the next update clears one.
func TestHandlePatchSkillSource_TrackedRepoWithoutMemberRecords(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := filepath.Join(src, "_team-repo")
	addSkill(t, repoDir, "skill-a")
	initGitRepo(t, repoDir)
	if out, err := exec.Command("git", "-C", repoDir, "remote", "add", "origin", "https://github.com/old/team").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team-repo", &install.MetadataEntry{
		Source:  "https://github.com/old/team",
		Tracked: true,
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	requestOK(t, s, http.MethodPatch, "/api/resources/_team-repo__skill-a/source", `{"source":"https://github.com/new/team"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	if member := store.GetExact("_team-repo/skill-a"); member != nil {
		t.Errorf("a member record was created: %+v", member)
	}
	repoEntry := store.GetExact("_team-repo")
	if repoEntry == nil || !repoEntry.Tracked {
		t.Fatalf("repository record missing: %+v", repoEntry)
	}
	if repoEntry.Source != "https://github.com/new/team" {
		t.Errorf("repository Source = %q, want the new address", repoEntry.Source)
	}
	if repoEntry.RepoURL != "" {
		t.Errorf("repository RepoURL = %q, want none: the next update clears it", repoEntry.RepoURL)
	}
	if out, err := exec.Command("git", "-C", repoDir, "remote", "get-url", "origin").Output(); err != nil || strings.TrimSpace(string(out)) != "https://github.com/new/team.git" {
		t.Errorf("origin = %q (%v), want https://github.com/new/team.git", out, err)
	}
}

// A tracked repository on a host without the fixed owner/repo depth keeps the
// ".git" ending it was given: "https://code.corp/g/s/repo" reads as the
// repository "g/s" with the folder "repo", so dropping it moves the repo.
func TestHandlePatchSkillSource_TrackedRepoKeepsTheGitEnding(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := filepath.Join(src, "_team")
	addSkill(t, repoDir, "skill-a")
	initGitRepo(t, repoDir)
	if out, err := exec.Command("git", "-C", repoDir, "remote", "add", "origin", "https://code.corp/g/s/old.git").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	s.skillsStore = install.NewMetadataStore()
	// The record and origin as an install of an address without ".git" writes them.
	s.skillsStore.Set("_team", &install.MetadataEntry{
		Source:  "https://code.corp/g/s/old",
		Tracked: true,
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	const wanted = "https://code.corp/g/s/repo.git"

	requestOK(t, s, http.MethodPatch, "/api/resources/_team__skill-a/source", `{"source":"`+wanted+`"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	repo := store.GetExact("_team")
	if repo == nil || repo.Source != wanted {
		t.Fatalf("tracked record = %+v, want source %q", repo, wanted)
	}
	parsed, err := install.ParseSource(repo.Source)
	if err != nil {
		t.Fatalf("recorded source does not parse: %v", err)
	}
	if parsed.CloneURL != wanted || parsed.Subdir != "" {
		t.Errorf("recorded source parses as repo %q folder %q, want %q alone", parsed.CloneURL, parsed.Subdir, wanted)
	}
}

// Editing a tracked repo's source URL leaves records that merely share the
// repository alone: a skill installed from the same repo by another URL
// spelling keeps its source, folder and RepoURL as they were.
func TestHandlePatchSkillSource_LeavesAnotherInstallOfTheRepoAlone(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := filepath.Join(src, "_team")
	addSkill(t, repoDir, "skill-a")
	initGitRepo(t, repoDir)
	if out, err := exec.Command("git", "-C", repoDir, "remote", "add", "origin", "https://github.com/old/team.git").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	addSkill(t, src, "pdf")
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team", &install.MetadataEntry{
		Source:  "https://github.com/old/team.git",
		Tracked: true,
	})
	other := &install.MetadataEntry{
		Source:  "github.com/old/team/skills/pdf",
		RepoURL: "github.com/old/team",
		Subdir:  "skills/pdf",
	}
	s.skillsStore.Set("pdf", other)
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}
	// Snapshot the record from disk: the server mutates the entry it holds.
	before, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	want := *before.GetExact("pdf")

	requestOK(t, s, http.MethodPatch, "/api/resources/_team__skill-a/source", `{"source":"https://github.com/new/team"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	got := store.GetExact("pdf")
	if got == nil || got.Source != want.Source || got.RepoURL != want.RepoURL || got.Subdir != want.Subdir {
		t.Errorf("unrelated record changed: got %+v, want %+v", got, &want)
	}
	if repo := store.GetExact("_team"); repo == nil || repo.Source != "https://github.com/new/team.git" {
		t.Errorf("tracked record = %+v, want the new address", repo)
	}
}

// Editing a tracked repo's skill again repairs the record the old bug split
// off: the extra member record a previous edit left under the repo's record
// is removed, so the next install does not fail trying to install it again.
func TestHandlePatchSkillSource_RemovesASplitOffMemberRecord(t *testing.T) {
	s, src := newTestServer(t)
	repoDir := filepath.Join(src, "_team")
	addSkill(t, repoDir, "skill-a")
	addSkill(t, repoDir, "skill-b")
	initGitRepo(t, repoDir)
	if out, err := exec.Command("git", "-C", repoDir, "remote", "add", "origin", "https://github.com/old/team.git").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	s.skillsStore = install.NewMetadataStore()
	s.skillsStore.Set("_team", &install.MetadataEntry{
		Source:  "https://github.com/old/team.git",
		Tracked: true,
	})
	// What the split bug wrote: a member record of its own, left behind while
	// the repository's record stayed on the old address.
	s.skillsStore.Set("_team/skill-a", &install.MetadataEntry{
		Source:  "https://github.com/new/team/skill-a",
		RepoURL: "https://github.com/new/team.git",
	})
	if err := s.skillsStore.Save(src); err != nil {
		t.Fatal(err)
	}

	requestOK(t, s, http.MethodPatch, "/api/resources/_team__skill-b/source", `{"source":"https://github.com/new/team"}`)

	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	if member := store.GetExact("_team/skill-a"); member != nil {
		t.Errorf("the record the old bug split off is still there: %+v", member)
	}
	if repo := store.GetExact("_team"); repo == nil || !repo.Tracked || repo.Source != "https://github.com/new/team.git" {
		t.Errorf("tracked record = %+v, want the new address", repo)
	}
}
