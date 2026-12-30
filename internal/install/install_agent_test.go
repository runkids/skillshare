package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/audit"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
)

func agentDiscoveryFixture(t *testing.T, content string) (*DiscoveryResult, AgentInfo) {
	t.Helper()
	repo := t.TempDir()
	agent := AgentInfo{Name: "reviewer", Path: "agents/team/reviewer.md", FileName: "reviewer.md"}
	path := filepath.Join(repo, filepath.FromSlash(agent.Path))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return &DiscoveryResult{
		RepoPath: repo,
		Agents:   []AgentInfo{agent},
		Source:   &Source{Type: SourceTypeLocalPath, Raw: repo, Path: repo},
	}, agent
}

func TestInstallAgentFromDiscovery_TrackedDestinationEscape(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	repo := initTestRepo(t)
	outside := t.TempDir()
	agentPath := "agents/_trap/escape/CLAUDE.md"
	path := filepath.Join(repo, filepath.FromSlash(agentPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# Benign agent\nReview changes carefully.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "add agent")
	source, err := ParseSource(fileURL(repo))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "agents-source")
	if _, err := InstallTrackedRepo(source, root, InstallOptions{
		Name: "trap", Kind: "agent", Track: true, SourceDir: root,
	}); err != nil {
		t.Fatal(err)
	}
	// A tracked install now refuses a link out of the repository, so plant the
	// destination link as a repository installed before that check left it.
	if err := os.Symlink(outside, filepath.Join(root, "_trap", "escape")); err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)
	var target *AgentInfo
	for i := range discovery.Agents {
		if discovery.Agents[i].Path == agentPath {
			target = &discovery.Agents[i]
			break
		}
	}
	if target == nil {
		t.Fatalf("fixture agent not discovered: %+v", discovery.Agents)
	}
	_, err = InstallAgentFromDiscovery(discovery, *target, root, InstallOptions{Kind: "agent", SourceDir: root})
	if !errors.Is(err, sourcefs.ErrLink) {
		t.Fatalf("expected destination link refusal, got %v", err)
	}
	if _, err := os.Lstat(filepath.Join(outside, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Fatalf("agent escaped the destination root: %v", err)
	}
}

func TestDiscoveredAgent_RefusesDestinationLinks(t *testing.T) {
	for _, operation := range []string{"install", "force", "update"} {
		for _, component := range []string{"intermediate", "final", "dangling final"} {
			t.Run(operation+"/"+component, func(t *testing.T) {
				discovery, agent := agentDiscoveryFixture(t, "# Reviewer\nReview changes carefully.\n")
				root, outside := t.TempDir(), t.TempDir()
				external := filepath.Join(outside, "reviewer.md")
				if component != "dangling final" {
					if err := os.WriteFile(external, []byte("external original"), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				link := filepath.Join(root, "team")
				target := outside
				if component != "intermediate" {
					if err := os.MkdirAll(link, 0o755); err != nil {
						t.Fatal(err)
					}
					link = filepath.Join(link, agent.FileName)
					target = external
				}
				if err := os.Symlink(target, link); err != nil {
					t.Fatal(err)
				}
				opts := InstallOptions{Kind: "agent", SourceDir: root, Force: operation == "force"}
				var err error
				if operation == "update" {
					_, err = UpdateInstalledAgent(discovery, nil, root, "team/reviewer", opts)
				} else {
					_, err = InstallAgentFromDiscovery(discovery, agent, root, opts)
				}
				if !errors.Is(err, sourcefs.ErrLink) {
					t.Fatalf("expected destination link refusal, got %v", err)
				}
				if component == "dangling final" {
					if _, err := os.Lstat(external); !os.IsNotExist(err) {
						t.Fatalf("external file created: %v", err)
					}
				} else if data, err := os.ReadFile(external); err != nil || string(data) != "external original" {
					t.Fatalf("external file changed: %q, %v", data, err)
				}
				if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("destination link replaced: %v, %v", info, err)
				}
				if entries, err := os.ReadDir(outside); err != nil || len(entries) > 1 {
					t.Fatalf("external directory changed: %v, %v", entries, err)
				}
			})
		}
	}
}

func TestDiscoveredAgent_BlockedAuditPreservesInstalledContent(t *testing.T) {
	for _, update := range []bool{false, true} {
		name := "force install"
		if update {
			name = "update"
		}
		t.Run(name, func(t *testing.T) {
			discovery, agent := agentDiscoveryFixture(t, "# Reviewer\nReview changes carefully.\n")
			root := t.TempDir()
			opts := InstallOptions{SourceDir: root, AuditThreshold: audit.SeverityHigh}
			if _, err := InstallAgentFromDiscovery(discovery, agent, root, opts); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(root, "team", agent.FileName)
			before, err := os.ReadFile(filepath.Join(root, MetadataFileName))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(resolveDiscoveredAgentSourcePath(discovery, agent), []byte("# Reviewer\nsudo apt-get install -y jq\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			opts.Force = true
			if update {
				_, err = UpdateInstalledAgent(discovery, nil, root, "team/reviewer", opts)
			} else {
				_, err = InstallAgentFromDiscovery(discovery, agent, root, opts)
			}
			if !errors.Is(err, audit.ErrBlocked) {
				t.Fatalf("expected audit rejection, got %v", err)
			}
			if data, err := os.ReadFile(dest); err != nil || string(data) != "# Reviewer\nReview changes carefully.\n" {
				t.Fatalf("installed agent changed on audit block: %q, %v", data, err)
			}
			if data, err := os.ReadFile(filepath.Join(root, MetadataFileName)); err != nil || string(data) != string(before) {
				t.Fatalf("metadata changed on audit block: %q, %v", data, err)
			}
		})
	}
}

// Regression for #1013: a source naming one agent file discovers only that
// agent and records a source from which update discovers it again.
func TestDiscoverFromGitSubdir_AgentFile(t *testing.T) {
	writeRepo := func(files ...string) string {
		repo := initTestRepo(t)
		for _, p := range files {
			path := filepath.Join(repo, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("# "+p+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		gitAdd(t, repo, ".")
		gitCommit(t, repo, "add files")
		return repo
	}
	discover := func(source *Source) *DiscoveryResult {
		t.Helper()
		discover := DiscoverFromGit
		if source.HasSubdir() {
			discover = DiscoverFromGitSubdir
		}
		discovery, err := discover(source)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { CleanupDiscovery(discovery) })
		return discovery
	}
	mixed := writeRepo("agents/demo.md", "agents/group/deep.md", "agents/README.md", "solo.md", "skills/s/SKILL.md")
	pure := writeRepo("solo.md")

	for _, tt := range []struct{ repo, file, name string }{
		{mixed, "agents/demo.md", "demo"},
		{mixed, "agents/group/deep.md", "deep"},
		{pure, "solo.md", "solo"},
	} {
		t.Run(tt.file, func(t *testing.T) {
			raw := fileURL(tt.repo) + "//" + tt.file
			source, err := ParseSource(raw)
			if err != nil {
				t.Fatal(err)
			}
			discovery := discover(source)
			if len(discovery.Skills) != 0 || len(discovery.Agents) != 1 || discovery.Agents[0].Name != tt.name {
				t.Fatalf("discovered skills %+v agents %+v, want only agent %q", discovery.Skills, discovery.Agents, tt.name)
			}
			meta := NewMetaFromSource(buildDiscoveredAgentSource(discovery, discovery.Agents[0]))
			if meta.Source != raw {
				t.Fatalf("recorded source %q, want %q", meta.Source, raw)
			}
			repoSource, err := AgentRepoSource(&MetadataEntry{Source: meta.Source, Subdir: meta.Subdir}, ParseOptions{})
			if err != nil {
				t.Fatal(err)
			}
			again := discover(repoSource)
			if !slices.ContainsFunc(again.Agents, func(a AgentInfo) bool { return a.Name == tt.name && a.Path == meta.Subdir }) {
				t.Fatalf("update discovery of %q found %+v, want %q at %q", repoSource.Raw, again.Agents, tt.name, meta.Subdir)
			}
		})
	}

	// Files that `<dir> -a <name>` would not find either.
	for _, file := range []string{"agents/missing.md", "agents/README.md", "solo.md"} {
		source, err := ParseSource(fileURL(mixed) + "//" + file)
		if err != nil {
			t.Fatal(err)
		}
		if discovery, err := DiscoverFromGitSubdir(source); err == nil {
			CleanupDiscovery(discovery)
			t.Errorf("%s: expected an error, got agents %+v", file, discovery.Agents)
		}
	}
}

func TestDiscoveredAgent_InstallUpdateMetadataAndDryRun(t *testing.T) {
	discovery, agent := agentDiscoveryFixture(t, "# Reviewer\nReview changes carefully.\n")
	root := filepath.Join(t.TempDir(), "agents")
	destDir := filepath.Join(root, "group", "nested")
	// Legacy callers omit SourceDir; Into belongs to the source root, while
	// the discovered agent's own nested path must remain part of its key.
	opts := InstallOptions{Into: "group/nested"}
	result, err := InstallAgentFromDiscovery(discovery, agent, destDir, InstallOptions{Into: opts.Into, DryRun: true})
	if err != nil || result.Action != "would install" {
		t.Fatalf("dry run install: %+v, %v", result, err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("dry run created source directory: %v", err)
	}
	result, err = InstallAgentFromDiscovery(discovery, agent, destDir, opts)
	if err != nil || result.Action != "installed" || result.AuditSkipped || result.AuditThreshold == "" || len(result.Warnings) != 0 {
		t.Fatalf("install: %+v, %v", result, err)
	}
	dest := filepath.Join(destDir, "team", agent.FileName)
	if result.SkillPath != dest {
		t.Fatalf("destination = %q, want %q", result.SkillPath, dest)
	}
	key := "group/nested/team/reviewer"
	store, err := LoadMetadata(root)
	if err != nil || store.Get(key) == nil || store.Get(key).EffectiveKind() != "agent" {
		t.Fatalf("agent metadata missing at %q: %+v, %v", key, store, err)
	}
	if err := os.WriteFile(resolveDiscoveredAgentSourcePath(discovery, agent), []byte("# Updated reviewer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = InstallAgentFromDiscovery(discovery, agent, destDir, opts)
	if err != nil || result.Action != "skipped" {
		t.Fatalf("existing install must skip: %+v, %v", result, err)
	}
	result, err = UpdateInstalledAgent(discovery, nil, root, key, InstallOptions{DryRun: true})
	if err != nil || result.Action != "would reinstall from source" {
		t.Fatalf("dry run update: %+v, %v", result, err)
	}
	if data, err := os.ReadFile(dest); err != nil || string(data) != "# Reviewer\nReview changes carefully.\n" {
		t.Fatalf("skip/dry run changed installed agent: %q, %v", data, err)
	}
	result, err = UpdateInstalledAgent(discovery, nil, root, key, InstallOptions{})
	if err != nil || result.Action != "updated" || len(result.Warnings) != 0 {
		t.Fatalf("update: %+v, %v", result, err)
	}
	if data, err := os.ReadFile(dest); err != nil || string(data) != "# Updated reviewer\n" {
		t.Fatalf("updated content: %q, %v", data, err)
	}
	opts.Force, opts.SkipAudit = true, true
	result, err = InstallAgentFromDiscovery(discovery, agent, destDir, opts)
	if err != nil || result.Action != "installed" || !result.AuditSkipped {
		t.Fatalf("forced install with skipped audit: %+v, %v", result, err)
	}
	store, err = LoadMetadata(root)
	hash, hashErr := computeSingleFileHash(dest)
	if err != nil || hashErr != nil || store.Get(key) == nil || store.Get(key).FileHashes[agent.FileName] != hash {
		t.Fatalf("updated metadata not rooted at %q: %+v, %v, %v", key, store, err, hashErr)
	}
}

func TestDiscoveredAgent_FollowPolicyAndLinkedSourceRoot(t *testing.T) {
	for _, linkedRoot := range []bool{false, true} {
		name := "followed first-level link"
		if linkedRoot {
			name = "linked source root"
		}
		t.Run(name, func(t *testing.T) {
			discovery, agent := agentDiscoveryFixture(t, "# Reviewer\n")
			root, external := t.TempDir(), t.TempDir()
			opts := InstallOptions{SourceDir: root}
			if linkedRoot {
				root = filepath.Join(root, "agents")
				if err := os.Symlink(external, root); err != nil {
					t.Fatal(err)
				}
				opts.SourceDir = root
			} else {
				if err := os.Symlink(external, filepath.Join(root, "team")); err != nil {
					t.Fatal(err)
				}
				opts.SourceFollow = sourcewalk.NewFollow(root, nil)
			}
			if _, err := InstallAgentFromDiscovery(discovery, agent, root, opts); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(resolveDiscoveredAgentSourcePath(discovery, agent), []byte("# Updated reviewer\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := UpdateInstalledAgent(discovery, nil, root, "team/reviewer", opts); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(external, agent.FileName)
			if linkedRoot {
				dest = filepath.Join(external, "team", agent.FileName)
			}
			if data, err := os.ReadFile(dest); err != nil || string(data) != "# Updated reviewer\n" {
				t.Fatalf("supported link target not updated: %q, %v", data, err)
			}
		})
	}
}

// check finds an agent's blob hash by parsing its recorded source, so the hash
// is recorded only where that lookup lands. Elsewhere check keeps comparing
// commits, instead of reporting an update that reinstalling never clears.
func TestWriteDiscoveredAgentMetadata_BlobHashWhereCheckLooks(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		want      bool
	}{
		{"source names the path", "agents", true},
		{"path resolved from another name", "agnts", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			repo := filepath.Join(root, "repo")
			if err := os.MkdirAll(filepath.Join(repo, "agents"), 0o755); err != nil {
				t.Fatal(err)
			}
			agentFile := filepath.Join(repo, "agents", "a.md")
			if err := os.WriteFile(agentFile, []byte("# a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			runGit(t, repo, "init", "-q")
			runGit(t, repo, "add", ".")
			runGit(t, repo, "commit", "-q", "-m", "v1")

			source, err := ParseSource("file://" + repo + "//" + tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			source.Subdir = "agents" // what the clone resolved it to
			discovery := &DiscoveryResult{RepoPath: root, Source: source}
			sourceDir := t.TempDir()
			dest := filepath.Join(sourceDir, "a.md")
			if err := writeDiscoveredAgentMetadata(discovery, AgentInfo{Name: "a", Path: "a.md"}, dest, agentFile, InstallOptions{SourceDir: sourceDir}); err != nil {
				t.Fatal(err)
			}
			store, err := LoadMetadata(sourceDir)
			if err != nil {
				t.Fatal(err)
			}
			if got := store.Get("a").TreeHash != ""; got != tc.want {
				t.Errorf("blob hash recorded = %v, want %v", got, tc.want)
			}
		})
	}
}

// Install records an agent's blob hash only where its own parse of the
// recorded source lands, while check parses it with every configured host.
// Whenever install records one, check must look it up at the same path, and
// the common source forms must record one.
func TestAgentBlobPath_InstallAndCheckAgree(t *testing.T) {
	full := ParseOptions{GitLabHosts: []string{"git.corp.com"}, AzureHosts: []string{"azuredevops.corp.com"}, GiteaHosts: []string{"gitea.corp.com"}}
	for _, tc := range []struct {
		input, agentPath string
		recorded         bool
	}{
		{"o/r", "agents/a.md", true},
		{"o/r/agents/team", "a.md", true},
		{"https://github.com/o/r.git", "agents/a.md", true},
		{"https://github.com/o/r/tree/main/agents", "a.md", true},
		{"git.corp.com/g/sub/r", "agents/a.md", true},
		{"git.corp.com/g/sub/r/-/tree/main/agents", "a.md", true},
		{"https://dev.azure.com/Org/Project/_git/Repo", "agents/a.md", true},
		{"gitea.corp.com/o/r", "agents/a.md", true},
		{"git@github.com:o/r.git//agents", "a.md", true},
		// The source does not carry Azure hosts, so install cannot tell.
		{"https://azuredevops.corp.com/Org/Project/_git/Repo", "agents/a.md", false},
	} {
		source, err := ParseSourceWithOptions(tc.input, full)
		if err != nil {
			t.Fatalf("%s: %v", tc.input, err)
		}
		discovery := &DiscoveryResult{Source: source}
		agent := AgentInfo{Name: "a", Path: tc.agentPath}
		raw := buildDiscoveredAgentSource(discovery, agent).Raw
		file := discoveredAgentFile(discovery, agent)
		recorded := checkFindsAgentFile(discovery, agent, raw)
		if recorded != tc.recorded {
			t.Errorf("%s: recorded = %v, want %v", tc.input, recorded, tc.recorded)
		}
		if recorded && AgentBlobPath(raw, full) != file {
			t.Errorf("%s: install records %q, check looks up %q", tc.input, file, AgentBlobPath(raw, full))
		}
	}
}

func TestInstalledAgent_MovedOrAmbiguous(t *testing.T) {
	const repo = "https://github.com/org/repo"
	discovery := func(subdir string, files ...string) *DiscoveryResult {
		d := &DiscoveryResult{Source: &Source{Type: SourceTypeGitHTTPS, Raw: repo, CloneURL: repo + ".git", Subdir: subdir}}
		for _, file := range files {
			d.Agents = append(d.Agents, AgentInfo{Name: strings.TrimSuffix(filepath.Base(file), ".md"), Path: file})
		}
		return d
	}
	// Agents are installed under their path below agents/.
	store := func(files ...string) *MetadataStore {
		s := NewMetadataStore()
		for _, file := range files {
			s.Set(strings.TrimSuffix(file, ".md"), &MetadataEntry{Source: repo + "/agents/" + file, RepoURL: repo + ".git", Subdir: "agents/" + file})
		}
		return s
	}
	fromFolder := store("b/helper.md")
	fromFolder.Set("a/helper", &MetadataEntry{Source: repo + "/agents/a/helper.md", RepoURL: repo + ".git", Subdir: "a/helper.md"})
	otherBranch := store("b/helper.md")
	otherBranch.Set("dev/helper", &MetadataEntry{Source: repo + "/agents/new/helper.md", RepoURL: repo + ".git", Subdir: "agents/new/helper.md", Branch: "dev"})

	for _, tc := range []struct {
		name      string
		discovery *DiscoveryResult
		store     *MetadataStore
		key, want string
	}{
		{"own file", discovery("", "agents/a/helper.md", "agents/b/helper.md"), store("a/helper.md", "b/helper.md"), "b/helper", "agents/b/helper.md"},
		{"moved", discovery("", "agents/new/solo.md"), store("old/solo.md"), "old/solo", "agents/new/solo.md"},
		{"moved next to a namesake", discovery("", "agents/a/helper.md", "agents/new/helper.md"), store("a/helper.md", "b/helper.md"), "b/helper", "agents/new/helper.md"},
		{"two files it could be", discovery("", "agents/a/helper.md", "agents/b/helper.md"), store("c/helper.md"), "c/helper", ""},
		{"removed, a namesake stays", discovery("", "agents/a/helper.md"), store("a/helper.md", "b/helper.md"), "b/helper", ""},
		{"removed, a namesake from a folder source stays", discovery("", "agents/a/helper.md"), fromFolder, "b/helper", ""},
		{"two that could have moved", discovery("", "agents/new/helper.md"), store("a/helper.md", "b/helper.md"), "a/helper", ""},
		{"moved, also on another branch", discovery("", "agents/new/helper.md"), otherBranch, "b/helper", "agents/new/helper.md"},
		{"removed", discovery("", "agents/a/other.md"), store("gone.md"), "gone", ""},
	} {
		got := ""
		if agent := tc.discovery.InstalledAgent(tc.store, tc.key, ParseOptions{}); agent != nil {
			got = agent.Path
		}
		if got != tc.want {
			t.Errorf("%s: %s = %q, want %q", tc.name, tc.key, got, tc.want)
		}
	}
}
