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
