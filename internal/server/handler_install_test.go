package server

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/install"
)

func entryNames(entries []os.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// Cloning a slow repository must not hold the config lock, or every other
// dashboard request waits for the clone and is dropped after 30 seconds.
func TestHandleInstallBatch_CloneDoesNotHoldTheConfigLock(t *testing.T) {
	s, _ := newTestServer(t)
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		http.NotFound(w, r)
	}))
	defer remote.Close()
	payload := `{"source":"` + remote.URL + `/demo.git","skills":[{"name":"demo","path":"demo"}]}`
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/batch", strings.NewReader(payload)))
	}()
	defer func() { close(release); <-done }()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the install never asked the remote for the repository")
	}
	if !s.mu.TryLock() {
		t.Fatal("a batch install holds the config lock while cloning")
	}
	s.mu.Unlock()
}

func TestHandleInstallBatch_AgentInstallWritesMetadataToAgentsSource(t *testing.T) {
	s, skillsDir := newTestServer(t)

	agentsDir := filepath.Join(t.TempDir(), "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatalf("failed to create agents dir: %v", err)
	}
	s.cfg.AgentsSource = agentsDir
	s.agentsStore = install.NewMetadataStore()

	repoDir := t.TempDir()
	initGitRepo(t, repoDir)

	agentPath := filepath.Join(repoDir, "reviewer.md")
	if err := os.WriteFile(agentPath, []byte("# Reviewer agent"), 0644); err != nil {
		t.Fatalf("failed to write agent file: %v", err)
	}
	for _, args := range [][]string{
		{"add", "reviewer.md"},
		{"commit", "-m", "add reviewer agent"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s %v", args, out, err)
		}
	}

	payload, err := json.Marshal(map[string]any{
		"source": "file://" + repoDir,
		"skills": []map[string]string{
			{"name": "reviewer", "path": "reviewer.md"},
		},
		"kind": "agent",
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/install/batch", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}

	if _, err := os.Stat(filepath.Join(agentsDir, "reviewer.md")); err != nil {
		t.Fatalf("expected installed agent in agents source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(agentsDir, install.MetadataFileName)); err != nil {
		t.Fatalf("expected metadata written to agents source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, install.MetadataFileName)); !os.IsNotExist(err) {
		t.Fatalf("expected no agent metadata written to skills source, got err=%v", err)
	}
}

// A second batch install keeps what the first one installed: the result says
// skipped, and the log names it as skipped, not installed or failed.
func TestHandleInstallBatch_KeptItemsAreSkipped(t *testing.T) {
	for _, tc := range []struct{ kind, into string }{{"skill", ""}, {"skill", "grp"}, {"agent", ""}} {
		kind := tc.kind
		t.Run(kind+"/"+tc.into, func(t *testing.T) {
			s, _ := newTestServer(t)
			s.cfg.AgentsSource = filepath.Join(t.TempDir(), "agents")
			s.agentsStore = install.NewMetadataStore()
			repoDir := t.TempDir()
			pick := map[string]string{"name": "demo", "path": "skills/demo"}
			if kind == "agent" {
				pick["path"] = "agents/demo.md"
				if err := os.MkdirAll(filepath.Join(repoDir, "agents"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(repoDir, "agents", "demo.md"), []byte("# Demo agent"), 0o644); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.MkdirAll(filepath.Join(repoDir, "skills", "demo"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(repoDir, "skills", "demo", "SKILL.md"), []byte("# Demo"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			initGitRepo(t, repoDir)
			payload, err := json.Marshal(map[string]any{"source": "file://" + repoDir, "skills": []map[string]string{pick}, "kind": kind, "into": tc.into})
			if err != nil {
				t.Fatal(err)
			}
			post := func() *httptest.ResponseRecorder {
				rr := httptest.NewRecorder()
				s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install/batch", bytes.NewReader(payload)))
				if rr.Code != http.StatusOK {
					t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
				}
				return rr
			}
			post()

			rr := post()
			var resp struct {
				Results []struct {
					Action string `json:"action"`
					Error  string `json:"error"`
				} `json:"results"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
				t.Fatal(err)
			}
			if len(resp.Results) != 1 || resp.Results[0].Action != "skipped" || resp.Results[0].Error != "" {
				t.Errorf("second install should be skipped: %s", rr.Body.String())
			}
			args := latestOpsEntry(t, s).Args
			if fmt.Sprint(args["skipped_skills"]) != "[demo]" || args["installed_skills"] != nil || args["failed_skills"] != nil {
				t.Errorf("log should name demo as skipped only: %+v", args)
			}
		})
	}
}

// Two skills of one source can share a name; the second must not replace the first.
func TestHandleInstallBatch_SharedNameKeepsTheFirst(t *testing.T) {
	s, _ := newTestServer(t)
	repoDir := t.TempDir()
	for _, dir := range []string{"a", "b"} {
		if err := os.MkdirAll(filepath.Join(repoDir, dir, "demo"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repoDir, dir, "demo", "SKILL.md"), []byte("# "+dir), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	initGitRepo(t, repoDir)
	for _, force := range []bool{false, false, true} { // new, kept, replaced
		payload, err := json.Marshal(map[string]any{"source": "file://" + repoDir, "force": force, "skills": []map[string]string{
			{"name": "demo", "path": "a/demo"}, {"name": "demo", "path": "b/demo"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install/batch", bytes.NewReader(payload)))
		if !strings.Contains(rr.Body.String(), "a/demo is installed. To add b/demo too") {
			t.Errorf("force=%v: %d %s", force, rr.Code, rr.Body.String())
		}
		got, err := os.ReadFile(filepath.Join(s.cfg.EffectiveSkillsSource(), "demo", "SKILL.md"))
		if err != nil || string(got) != "# a" {
			t.Errorf("force=%v: installed %q, %v, want the first", force, got, err)
		}
	}
}

func TestHandleDiscover_LocalSourceReturnsAgents(t *testing.T) {
	s, _ := newTestServer(t)

	sourceDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceDir, "reviewer.md"), []byte("# Reviewer agent"), 0o644); err != nil {
		t.Fatalf("failed to write local agent: %v", err)
	}

	payload, err := json.Marshal(map[string]any{
		"source": sourceDir,
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/discover", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}

	var resp struct {
		NeedsSelection bool `json:"needsSelection"`
		Skills         []struct {
			Name string `json:"name"`
		} `json:"skills"`
		Agents []struct {
			Name string `json:"name"`
			Path string `json:"path"`
			Kind string `json:"kind"`
		} `json:"agents"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !resp.NeedsSelection {
		t.Fatal("expected local agent discovery to require selection UI")
	}
	if len(resp.Skills) != 0 {
		t.Fatalf("expected no skills, got %d", len(resp.Skills))
	}
	if len(resp.Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(resp.Agents))
	}
	if resp.Agents[0].Name != "reviewer" || resp.Agents[0].Path != "reviewer.md" || resp.Agents[0].Kind != "agent" {
		t.Fatalf("unexpected agent payload: %+v", resp.Agents[0])
	}
}

func TestHandleInstallBatch_LocalAgentInstallPreservesNestedPath(t *testing.T) {
	s, _ := newTestServer(t)

	agentsDir := filepath.Join(t.TempDir(), "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("failed to create agents dir: %v", err)
	}
	s.cfg.AgentsSource = agentsDir
	s.agentsStore = install.NewMetadataStore()

	sourceDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(sourceDir, "demo"), 0o755); err != nil {
		t.Fatalf("failed to create nested agent dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "demo", "reviewer.md"), []byte("# Reviewer agent"), 0o644); err != nil {
		t.Fatalf("failed to write nested agent: %v", err)
	}

	payload, err := json.Marshal(map[string]any{
		"source": sourceDir,
		"skills": []map[string]string{
			{"name": "reviewer", "path": "demo/reviewer.md"},
		},
		"kind": "agent",
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/install/batch", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}

	if _, err := os.Stat(filepath.Join(agentsDir, "demo", "reviewer.md")); err != nil {
		t.Fatalf("expected installed nested agent in agents source: %v", err)
	}
	if got := s.agentsStore.GetByPath("demo/reviewer"); got == nil {
		t.Fatal("expected nested agent metadata loaded into agentsStore")
	}
}

func TestHandleInstall_GlobalRelativeLocalPathRecordsAbsoluteSource(t *testing.T) {
	s, _ := newTestServer(t)

	parent := t.TempDir()
	if err := os.MkdirAll(filepath.Join(parent, "rel-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "rel-skill", "SKILL.md"), []byte("---\nname: rel-skill\n---\n# Rel"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(parent)

	payload, _ := json.Marshal(map[string]any{"source": "./rel-skill", "skipAudit": true})
	req := httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}

	entry := s.skillsStore.GetByPath("rel-skill")
	if entry == nil {
		t.Fatal("expected metadata for rel-skill")
	}
	if want := filepath.Join(parent, "rel-skill"); entry.Source != want {
		t.Errorf("Source = %q, want %q", entry.Source, want)
	}
}

func TestHandleInstall_ProjectRootRejected(t *testing.T) {
	s, projectRoot := newProjectTargetServer(t, nil)

	for _, tc := range []struct {
		name     string
		endpoint string
		payload  map[string]any
	}{
		{
			name:     "single",
			endpoint: "/api/install",
			payload:  map[string]any{"source": projectRoot, "name": "project-root"},
		},
		{
			name:     "batch",
			endpoint: "/api/install/batch",
			payload: map[string]any{
				"source": projectRoot,
				"skills": []map[string]string{{"name": "project-root", "path": "."}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := json.Marshal(tc.payload)
			if err != nil {
				t.Fatalf("failed to marshal payload: %v", err)
			}

			req := httptest.NewRequest(http.MethodPost, tc.endpoint, bytes.NewReader(payload))
			rr := httptest.NewRecorder()
			s.mux.ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
			}
			if !strings.Contains(rr.Body.String(), "cannot install the project root into itself") {
				t.Fatalf("expected rejection message, got %s", rr.Body.String())
			}
			if _, err := os.Stat(filepath.Join(projectRoot, ".skillshare", "skills", "project-root")); !os.IsNotExist(err) {
				t.Fatalf("project root install should not create a skill, got err=%v", err)
			}
		})
	}
}

// Issue #858: the dashboard's project config must follow a skill installed
// again from another source.
func TestHandleInstall_ProjectNewSourceReplacesConfigSource(t *testing.T) {
	s, project := newProjectTargetServer(t, nil)
	t.Chdir(project)

	var sources []string
	for _, dir := range []string{"old", "new"} {
		src := "./" + dir + "/demo"
		if err := os.MkdirAll(src, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: demo\ndescription: "+dir+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		sources = append(sources, src)

		payload, _ := json.Marshal(map[string]any{"source": src, "name": "demo", "force": true})
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload)))
		if rr.Code != http.StatusOK {
			t.Fatalf("install from %s: %d body=%s", dir, rr.Code, rr.Body.String())
		}
	}

	if len(s.projectCfg.Skills) != 1 || s.projectCfg.Skills[0].Source != sources[1] {
		t.Errorf("config skills = %+v, want one entry from %s", s.projectCfg.Skills, sources[1])
	}
}

func TestHandleInstall_TrackPureAgentRepoInstallsIntoAgentsSource(t *testing.T) {
	s, skillsDir := newTestServer(t)

	agentsDir := filepath.Join(t.TempDir(), "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("failed to create agents dir: %v", err)
	}
	s.cfg.AgentsSource = agentsDir
	s.agentsStore = install.NewMetadataStore()

	repoDir := t.TempDir()
	initGitRepo(t, repoDir)

	agentPath := filepath.Join(repoDir, "reviewer.md")
	if err := os.WriteFile(agentPath, []byte("# Reviewer v1"), 0o644); err != nil {
		t.Fatalf("failed to write agent file: %v", err)
	}
	for _, args := range [][]string{
		{"add", "reviewer.md"},
		{"commit", "-m", "add reviewer agent"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s %v", args, out, err)
		}
	}

	payload, err := json.Marshal(map[string]any{
		"source": "file://" + repoDir,
		"track":  true,
	})
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}

	var resp struct {
		RepoName string `json:"repoName"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	trackedRepoName := resp.RepoName
	if _, err := os.Stat(filepath.Join(agentsDir, trackedRepoName, ".git")); err != nil {
		agentEntries, _ := os.ReadDir(agentsDir)
		skillEntries, _ := os.ReadDir(skillsDir)
		t.Fatalf("expected tracked agent repo in agents source: %v (agents=%v skills=%v body=%s)", err, entryNames(agentEntries), entryNames(skillEntries), rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(agentsDir, trackedRepoName, "reviewer.md")); err != nil {
		t.Fatalf("expected tracked agent file in agents source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, trackedRepoName)); !os.IsNotExist(err) {
		t.Fatalf("expected no tracked agent repo in skills source, got err=%v", err)
	}
}

// TestReloadSkillsStore_PicksUpNewEntry guards the "installed skill shows as
// Local with empty source" regression: install writes metadata to disk via its
// own store instance, so the server's cached skillsStore must be reloaded or a
// freshly installed skill renders with an empty source/type in the UI.
func TestReloadSkillsStore_PicksUpNewEntry(t *testing.T) {
	s, sourceDir := newTestServer(t)

	if got := s.skillsStore.GetByPath("frontend/react-best-practices"); got != nil {
		t.Fatalf("expected empty store at startup, got %+v", got)
	}

	// Simulate an install persisting metadata through a separate store instance.
	disk := install.NewMetadataStore()
	disk.Set("frontend/react-best-practices", &install.MetadataEntry{
		Source: "https://github.com/vercel-labs/agent-skills/tree/main/skills/react-best-practices",
		Type:   "github-subdir",
		Group:  "frontend",
	})
	if err := disk.Save(sourceDir); err != nil {
		t.Fatalf("failed to save metadata: %v", err)
	}

	s.reloadSkillsStore()

	got := s.skillsStore.GetByPath("frontend/react-best-practices")
	if got == nil {
		t.Fatal("reloadSkillsStore did not pick up the on-disk entry (skill would show as Local)")
	}
	if got.Type != "github-subdir" {
		t.Errorf("Type = %q, want github-subdir", got.Type)
	}
}

func TestHandleInstall_TrackAcceptsLocalGitPath(t *testing.T) {
	s, skillsDir := newTestServer(t)

	repoDir := t.TempDir()
	initGitRepo(t, repoDir)
	if err := os.WriteFile(filepath.Join(repoDir, "SKILL.md"), []byte("---\nname: local-tracked\n---\n# s"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "SKILL.md"}, {"commit", "-m", "add skill"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s %v", args, out, err)
		}
	}

	payload, _ := json.Marshal(map[string]any{"source": repoDir, "track": true, "skipAudit": true})
	req := httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload))
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		RepoName string `json:"repoName"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, resp.RepoName, "SKILL.md")); err != nil {
		t.Fatalf("expected tracked repo %q in skills source: %v", resp.RepoName, err)
	}
}

// Installing the same tracked repo again keeps it: the request is refused as
// a conflict, and the log names the repo as skipped, not failed.
func TestHandleInstall_TrackSameRepoIsSkipped(t *testing.T) {
	s, _ := newTestServer(t)
	repoDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(repoDir, "SKILL.md"), []byte("---\nname: kept\n---\n# s"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, repoDir)
	payload, _ := json.Marshal(map[string]any{"source": repoDir, "track": true, "skipAudit": true})
	post := func() *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload)))
		return rr
	}
	if rr := post(); rr.Code != http.StatusOK {
		t.Fatalf("first install: %d %s", rr.Code, rr.Body.String())
	}

	rr := post()
	if rr.Code != http.StatusConflict {
		t.Errorf("second install: got %d, want 409: %s", rr.Code, rr.Body.String())
	}
	e := latestOpsEntry(t, s)
	if e.Status != "ok" || fmt.Sprint(e.Args["skipped_skills"]) != "[_"+filepath.Base(repoDir)+"]" || e.Args["failed_skills"] != nil {
		t.Errorf("log should name the repo as skipped: %+v", e)
	}
}

// Tracking another subdirectory of a repo whose sparse checkout holds only one
// is refused with a code and parameters the dashboard words itself (#1262).
func TestHandleInstall_TrackOtherSubdirIsCoded(t *testing.T) {
	s, _ := newTestServer(t)
	repoDir := t.TempDir()
	for _, name := range []string{"a", "b"} {
		dir := filepath.Join(repoDir, "skills", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+name+"\n---\n# s"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	initGitRepo(t, repoDir)
	repoURL := "file:///" + strings.TrimPrefix(filepath.ToSlash(repoDir), "/") // file:///C:/... on Windows
	post := func(subdir string, force bool) *httptest.ResponseRecorder {
		payload, _ := json.Marshal(map[string]any{"source": repoURL + "//skills/" + subdir, "track": true, "name": "repo", "skipAudit": true, "force": force})
		rr := httptest.NewRecorder()
		s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(payload)))
		return rr
	}
	if rr := post("a", false); rr.Code != http.StatusOK {
		t.Fatalf("first install: %d %s", rr.Code, rr.Body.String())
	}

	rr := post("b", false)
	var body struct {
		Code   string            `json:"error_code"`
		Params map[string]string `json:"error_params"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &body)
	want := map[string]string{"repo": "_repo", "held": "skills/a", "want": "skills/b", "dropped": "skills/a"}
	if rr.Code != http.StatusConflict || body.Code != "install.tracked_part_missing" || fmt.Sprint(body.Params) != fmt.Sprint(want) {
		t.Fatalf("second install: %d %s, want 409 install.tracked_part_missing %v", rr.Code, rr.Body.String(), want)
	}

	// Forced, it replaces the checkout and says what that removed.
	rr = post("b", true)
	var forced struct {
		Warnings []string `json:"warnings"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &forced)
	if rr.Code != http.StatusOK || !strings.Contains(strings.Join(forced.Warnings, "\n"), "removes skills/a") {
		t.Fatalf("forced install: %d %s, want 200 with a warning that skills/a is removed", rr.Code, rr.Body.String())
	}
}

// An into folder inside a skill, inside a tracked checkout or malformed is
// refused with move's codes before anything is created, on both endpoints.
func TestHandleInstall_RefusesUnsafeInto(t *testing.T) {
	s, src := newTestServer(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(src, "_g-dev")); err != nil {
		t.Fatal(err)
	}
	addSkill(t, src, "holder")
	addTrackedRepo(t, src, "_team")

	for _, endpoint := range []string{"/api/install", "/api/install/batch"} {
		for _, tc := range []struct {
			into   string
			status int
			code   string
		}{
			{"holder/sub", http.StatusConflict, "dest_is_skill"},
			{"_team/sub", http.StatusConflict, "dest_inside_tracked_repo"},
			{" _g-dev", http.StatusBadRequest, "invalid_dest"},
			{"../out", http.StatusBadRequest, "invalid_dest"},
		} {
			t.Run(endpoint+" "+tc.into, func(t *testing.T) {
				payload, _ := json.Marshal(map[string]any{
					"source": "./not-read", "into": tc.into,
					"skills": []map[string]string{{"name": "x", "path": "x"}},
				})
				rr := httptest.NewRecorder()
				s.mux.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload)))

				var got struct {
					ErrorCode string `json:"error_code"`
				}
				_ = json.Unmarshal(rr.Body.Bytes(), &got)
				if rr.Code != tc.status || got.ErrorCode != tc.code {
					t.Fatalf("status = %d, code = %q; want %d %s (%s)", rr.Code, got.ErrorCode, tc.status, tc.code, rr.Body.String())
				}
			})
		}
	}
	for _, rel := range []string{"holder/sub", "_team/sub", " _g-dev"} {
		if _, err := os.Stat(filepath.Join(src, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s was created by a refused install", rel)
		}
	}
}

// A skill that the project config no longer lists stays out of it until the user
// installs it again.
// The same repository can be tracked for its skills and for its agents.
func TestHandleInstall_TrackedAgentsDoNotDeclareTheSkills(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
	repo := filepath.Join(t.TempDir(), "team")
	for _, file := range []string{"skills/demo/SKILL.md", "agents/helper.md"} {
		path := filepath.Join(repo, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("---\nname: demo\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	initGitRepo(t, repo)
	post := func(kind string, want int) *httptest.ResponseRecorder {
		t.Helper()
		body := fmt.Sprintf(`{"source":"file://%s","track":true,"kind":%q,"skipAudit":true}`, repo, kind)
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install", strings.NewReader(body)))
		if rr.Code != want {
			t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
		}
		return rr
	}
	if rr := post("skill", http.StatusOK); !strings.Contains(rr.Body.String(), "at a path of this machine") {
		t.Errorf("does not say that teammates cannot install it: %s", rr.Body.String())
	}
	post("agent", http.StatusOK)
	s.projectCfg.Skills = nil // as a teammate left it
	if err := s.projectCfg.Save(s.projectRoot); err != nil {
		t.Fatal(err)
	}

	post("agent", http.StatusConflict)

	if len(s.projectCfg.Skills) != 0 {
		t.Errorf("declared: %+v", s.projectCfg.Skills)
	}
}

// Tracking a repository for a kind it does not hold is the request's fault.
func TestHandleInstall_TrackedKindMissingIsRefused(t *testing.T) {
	s, _ := newTestServer(t)
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "helper.md"), []byte("# Helper\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, repo)

	body := fmt.Sprintf(`{"source":"file://%s","track":true,"kind":"skill"}`, repo)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install", strings.NewReader(body)))

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "no skills to track") {
		t.Errorf("status %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleInstall_DeclaresAgainWhatIsInstalledAgain(t *testing.T) {
	for name, tc := range map[string]struct {
		url, body string
		again     int // status of the second install, 200 when 0
	}{
		"single, kept": {"/api/install", `{"source":"%s//demo","skipAudit":true}`, http.StatusInternalServerError},
		"track, kept":  {"/api/install", `{"source":"%s","track":true,"into":"tools","skipAudit":true}`, http.StatusConflict},
		"single":       {"/api/install", `{"source":"%s//demo","force":true,"skipAudit":true}`, 0},
		"batch":        {"/api/install/batch", `{"source":"%s","skills":[{"name":"demo","path":"demo"}],"into":"tools","force":true,"skipAudit":true}`, 0},
		"kept":         {"/api/install/batch", `{"source":"%s","skills":[{"name":"demo","path":"demo"}],"skipAudit":true}`, 0},
		"track":        {"/api/install", `{"source":"%s","track":true,"into":"tools","force":true,"skipAudit":true}`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := newTestProjectServerWithExtras(t, nil)
			s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
			repo := filepath.Join(t.TempDir(), "team")
			if err := os.MkdirAll(filepath.Join(repo, "demo"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, "demo", "SKILL.md"), []byte("---\nname: demo\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			initGitRepo(t, repo)
			post := func(url, body string, want int) {
				t.Helper()
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
				if rr.Code != cmp.Or(want, http.StatusOK) {
					t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
				}
			}
			install := fmt.Sprintf(tc.body, "file://"+repo)
			post(tc.url, install, 0)
			if len(s.projectCfg.Skills) != 1 {
				t.Fatalf("declared after the install: %+v", s.projectCfg.Skills)
			}
			s.projectCfg.Skills = nil // as a teammate left it
			if err := s.projectCfg.Save(s.projectRoot); err != nil {
				t.Fatal(err)
			}
			post(tc.url, install, tc.again)
			if len(s.projectCfg.Skills) != 1 {
				t.Errorf("declared after installing it again: %+v", s.projectCfg.Skills)
			}
		})
	}
}

// The dashboard says how teammates get a skill that config.yaml does not bring.
func TestHandleInstall_ProjectSaysWhatToCommit(t *testing.T) {
	s, _ := newProjectTargetServer(t, nil)
	src := filepath.Join(t.TempDir(), "demo")
	addSkill(t, filepath.Dir(src), "demo")
	for path, body := range map[string]map[string]any{
		"/api/install":       {"source": src},
		"/api/install/batch": {"source": filepath.Dir(src), "name": "other", "skills": []map[string]string{{"name": "demo", "path": "demo"}}},
	} {
		b, _ := json.Marshal(body)
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b)))
		if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "commit .skillshare/skills/") {
			t.Errorf("%s = %d %s, want the folder to commit", path, rr.Code, rr.Body)
		}
	}
}

// The record of a skill in a folder belongs to the source, where the next
// install looks for it.
func TestHandleInstall_IntoRecordsAtTheSource(t *testing.T) {
	s, src := newTestServer(t)
	for i, want := range []int{http.StatusOK, http.StatusInternalServerError} {
		from := filepath.Join(t.TempDir(), "one")
		writeSizedSkill(t, filepath.Dir(from), "one", 10)
		body, _ := json.Marshal(map[string]any{"source": from, "into": "team"})
		rr := httptest.NewRecorder()
		s.handleInstall(rr, httptest.NewRequest(http.MethodPost, "/api/install", bytes.NewReader(body)))
		if rr.Code != want {
			t.Errorf("install %d = %d: %s, want %d", i+1, rr.Code, rr.Body.String(), want)
		}
	}
	if !install.LoadMetadataOrNew(src).Has("team/one") {
		t.Error("no record in the source")
	}
	if _, err := os.Stat(filepath.Join(src, "team", install.MetadataFileName)); !os.IsNotExist(err) {
		t.Errorf("records inside the folder: %v", err)
	}
}
