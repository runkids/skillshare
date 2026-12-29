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
	"skillshare/internal/install"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

// projectWithAgent is a project that declares and pins one agent, or the
// tracked repo _team, both from old.
func projectWithAgent(t *testing.T, tracked bool, old string) (s *Server, root, agentsDir string) {
	t.Helper()
	s, root = newProjectTargetServer(t, nil)
	agentsDir = s.agentsSource()
	name, entry := "one", &install.MetadataEntry{Kind: install.MetadataKindAgent, Source: old, RepoURL: old}
	file := filepath.Join(agentsDir, "one.md")
	if tracked {
		name, entry.Tracked = "_team", true
		file = filepath.Join(agentsDir, "_team", "boss.md")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(file, []byte("---\nname: x\n---\n# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pin := install.AgentPin{Source: old, Tracked: tracked}
	if tracked {
		repo := filepath.Dir(file)
		testutil.RunGit(t, repo, "init", "-q")
		testutil.ConfigureGitUser(t, repo)
		testutil.RunGit(t, repo, "remote", "add", "origin", old)
		testutil.RunGit(t, repo, "add", ".")
		testutil.RunGit(t, repo, "commit", "-qm", "one")
		pin.Commit = testutil.RunGit(t, repo, "rev-parse", "HEAD")
	} else {
		hash, err := utils.FileHashFormatted(file)
		if err != nil {
			t.Fatal(err)
		}
		entry.FileHashes, pin.FileHash = map[string]string{"one.md": hash}, hash
	}
	s.agentsStore.Set(name, entry)
	if err := s.agentsStore.Save(agentsDir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Agents = []config.ResourceEntry{{Name: name, Source: old, Tracked: tracked}}
	if err := s.projectCfg.Save(root); err != nil {
		t.Fatal(err)
	}
	if err := (&install.AgentLock{Agents: map[string]install.AgentPin{name: pin}}).Save(config.ProjectDir(root)); err != nil {
		t.Fatal(err)
	}
	return s, root, agentsDir
}

func requestOK(t *testing.T, s *Server, method, url, body string) {
	t.Helper()
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(method, url, strings.NewReader(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("%s %s = %d: %s", method, url, rr.Code, rr.Body.String())
	}
}

func agentPin(t *testing.T, root, name string) install.AgentPin {
	t.Helper()
	lock, err := install.LoadAgentLock(config.ProjectDir(root))
	if err != nil {
		t.Fatal(err)
	}
	return lock.Agents[name]
}

// A source edited in the dashboard has to outlive the next command, which
// follows config.yaml.
func TestHandlePatchSkillSource_ProjectAgent(t *testing.T) {
	for _, tt := range []struct {
		name, agent, entry, old, new string
	}{
		{"single agent", "one.md", "one", "https://example.com/o/a.git", "https://example.com/o/b.git"},
		{"agent of a repo", "_team__boss.md", "_team", "https://example.com/o/a.git", "https://example.com/o/b.git"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, root, agentsDir := projectWithAgent(t, tt.entry == "_team", tt.old)
			body, _ := json.Marshal(patchSourceRequest{Source: tt.new})
			requestOK(t, s, http.MethodPatch, "/api/resources/"+tt.agent+"/source?kind=agent", string(body))

			cfg, err := config.LoadProject(root)
			if err != nil || len(cfg.Agents) != 1 || cfg.Agents[0].Source != tt.new {
				t.Errorf("config agents = %+v, %v, want one from %s", cfg.Agents, err, tt.new)
			}
			if got := agentPin(t, root, tt.entry).Source; got != tt.new {
				t.Errorf("pinned source = %q, want %q", got, tt.new)
			}
			_, store, err := config.OpenProjectAgents(root, cfg, install.ParseOptions{}, false)
			if err != nil {
				t.Fatal(err)
			}
			if names := store.List(); len(names) != 1 || store.GetExact(tt.entry).Source != tt.new {
				t.Errorf("records of the next command = %v, want %s from %s", names, tt.entry, tt.new)
			}
			if tt.entry == "_team" {
				if got := testutil.RunGit(t, filepath.Join(agentsDir, "_team"), "remote", "get-url", "origin"); got != tt.new {
					t.Errorf("origin = %q, want %q", got, tt.new)
				}
			}
		})
	}
}

// The repo has the record of its agents. Up to v0.38.10 an edited one got its own.
func TestHandlePatchSkillSource_GlobalRepoAgent(t *testing.T) {
	const old, moved = "https://example.com/o/a.git", "https://example.com/o/b.git"
	s, _ := newTestServer(t)
	repo := filepath.Join(s.agentsSource(), "grp", "_team")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "boss.md"), []byte("# Boss\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, repo, "init", "-q")
	testutil.RunGit(t, repo, "remote", "add", "origin", old)
	s.agentsStore.Set("grp/_team", &install.MetadataEntry{Kind: install.MetadataKindAgent, Source: old, Tracked: true, Group: "grp"})
	s.agentsStore.Set("grp/_team/boss", &install.MetadataEntry{Source: "https://example.com/o/older.git"})
	s.agentsStore.Set("grp/_team2", &install.MetadataEntry{Kind: install.MetadataKindAgent, Source: old, Tracked: true, Group: "grp"})
	if err := s.agentsStore.Save(s.agentsSource()); err != nil {
		t.Fatal(err)
	}
	requestOK(t, s, http.MethodPatch, "/api/resources/grp___team__boss.md/source?kind=agent", `{"source":"`+moved+`"}`)

	store, err := install.LoadMetadata(s.agentsSource())
	if err != nil {
		t.Fatal(err)
	}
	if names := store.List(); len(names) != 2 || store.GetExact("grp/_team").Source != moved || store.GetExact("grp/_team2").Source != old {
		t.Errorf("records = %v, want grp/_team from %s and grp/_team2 as it was", names, moved)
	}
}

// The source ends up in config.yaml, which is committed.
func TestHandlePatchSkillSource_ProjectRepoAgentKeepsTheLoginOut(t *testing.T) {
	s, root, _ := projectWithAgent(t, true, "https://example.com/o/a.git")
	requestOK(t, s, http.MethodPatch, "/api/resources/_team__boss.md/source?kind=agent", `{"source":"https://user:s3cret@example.com/o/b.git"}`)
	for _, file := range []string{"config.yaml", install.AgentLockFileName} {
		data, err := os.ReadFile(filepath.Join(config.ProjectDir(root), file))
		if err != nil || strings.Contains(string(data), "s3cret") || !strings.Contains(string(data), "example.com/o/b.git") {
			t.Errorf("%s = %s, %v, want the new source without its login", file, data, err)
		}
	}
	if got := s.agentsStore.GetExact("_team").Source; got != "https://example.com/o/b.git" {
		t.Errorf("recorded source = %q, want it as an install records it", got)
	}
}

// A lock that cannot be read stops the edit before it changes anything, and the
// dashboard goes on.
func TestProjectAgentEdits_BrokenLock(t *testing.T) {
	s, root, agentsDir := projectWithAgent(t, false, "https://example.com/o/a.git")
	file := filepath.Join(agentsDir, "one.md")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config.ProjectDir(root), install.AgentLockFileName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	for url, body := range map[string]string{
		"/api/resources/one.md/targets":           `{"target":"claude"}`,
		"/api/resources/one.md/source?kind=agent": `{"source":"https://example.com/o/b.git"}`,
	} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPatch, url, strings.NewReader(body)))
		if rr.Code < 400 || !strings.Contains(rr.Body.String(), install.AgentLockFileName) {
			t.Errorf("%s = %d %s, want a failure that names the lock", url, rr.Code, rr.Body.String())
		}
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != string(before) {
		t.Errorf("agent = %q, %v, want it unchanged", after, err)
	}
	if got := s.agentsStore.GetExact("one").Source; got != "https://example.com/o/a.git" {
		t.Errorf("source = %q, want the old one", got)
	}
}

// Teammates get the file through Git: with a stale pin it would read as edited.
func TestHandleSetSkillTargets_ProjectAgentMovesItsPin(t *testing.T) {
	s, root, agentsDir := projectWithAgent(t, false, "https://example.com/o/a.git")
	requestOK(t, s, http.MethodPatch, "/api/resources/one.md/targets", `{"target":"claude"}`)
	want, err := utils.FileHashFormatted(filepath.Join(agentsDir, "one.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got := agentPin(t, root, "one").FileHash; got != want {
		t.Errorf("pinned hash = %q, want the file's %q", got, want)
	}
}
