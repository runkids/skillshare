//go:build !online

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// --- update agents ---

func TestUpdate_Agents_NoAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, nil)
	_ = agentsDir

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("update", "agents", "--all")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No agents found")
}

func TestUpdate_Agents_LocalOnly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("update", "agents", "--all")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "local")
}

func TestUpdate_Agents_NamedAgentInIgnoredFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"archive/reviewer.md": "# Reviewer agent",
		".agentignore":        "archive/\n",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	// list shows archive/reviewer as disabled, so naming it must resolve.
	result := sb.RunCLI("update", "agents", "archive/reviewer.md")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "local")
}

func TestUpdate_Agents_GroupInvalidDir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("update", "agents", "--group", "nonexistent")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestUpdate_Agents_RequiresNameOrAll(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("update", "agents")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "specify agent name")
}

func TestUpdate_Agents_HighFindingBlockedByThreshold(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	repoDir := filepath.Join(sb.Home, "agent-audit-repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatalf("mkdir repo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "reviewer.md"), []byte("# Reviewer v1\n"), 0o644); err != nil {
		t.Fatalf("write initial agent: %v", err)
	}
	initGitRepo(t, repoDir)

	installResult := sb.RunCLI("install", "file://"+repoDir, "--kind", "agent", "--skip-audit")
	installResult.AssertSuccess(t)

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	installedAgent := filepath.Join(agentsDir, "reviewer.md")

	if err := os.WriteFile(filepath.Join(repoDir, "reviewer.md"), []byte("# Reviewer v2\nsudo apt-get install -y jq\n"), 0o644); err != nil {
		t.Fatalf("write updated agent: %v", err)
	}
	for _, args := range [][]string{
		{"add", "reviewer.md"},
		{"commit", "-m", "introduce high finding"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s %v", args, out, err)
		}
	}

	result := sb.RunCLI("update", "agents", "--all", "-T", "h")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "security audit")

	content, err := os.ReadFile(installedAgent)
	if err != nil {
		t.Fatalf("read installed agent: %v", err)
	}
	if string(content) != "# Reviewer v1\n" {
		t.Fatalf("expected blocked update to preserve original content, got %q", string(content))
	}
}

// Regression for #777: an update must keep the agent's recorded source, so
// the next upstream change is still found and pulled.
func TestUpdate_Agents_RepeatedUpdatesKeepSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	repoDir := filepath.Join(sb.Home, "agent-repeat-repo")
	agentFile := filepath.Join(repoDir, "agents", "demo.md")
	sb.WriteFile(agentFile, "# Demo v1\n")
	initGitRepo(t, repoDir)

	sb.RunCLI("install", "file://"+repoDir, "--kind", "agent", "--all", "--skip-audit").AssertSuccess(t)

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	readSource := func() string {
		store, err := install.LoadMetadata(agentsDir)
		if err != nil {
			t.Fatalf("load agent metadata: %v", err)
		}
		entry := store.GetByPath("demo")
		if entry == nil {
			t.Fatal("no metadata entry for demo")
		}
		return entry.Source
	}
	installedSource := readSource()

	for _, version := range []string{"v2", "v3"} {
		sb.WriteFile(agentFile, "# Demo "+version+"\n")
		run(t, repoDir, "git", "commit", "-am", "demo "+version)
		sb.RunCLI("update", "agents", "--all", "--skip-audit").AssertSuccess(t)
	}

	if got := sb.ReadFile(filepath.Join(agentsDir, "demo.md")); got != "# Demo v3\n" {
		t.Errorf("second update did not arrive, got %q", got)
	}
	if got := readSource(); got != installedSource {
		t.Errorf("source changed from %q to %q", installedSource, got)
	}
}

// Regression for #1570: agents kept in folders are updated where they were
// installed, each from its own file even when two folders use the same name.
func TestUpdate_Agents_InFolders(t *testing.T) {
	for _, into := range []string{"", "team"} {
		for _, args := range [][]string{{"--all"}, {"core/helper", "docs/helper", "top"}} {
			t.Run(into+"/"+args[0], func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
				repoDir := filepath.Join(sb.Home, "agent-folders")
				files := []string{"core/helper", "docs/helper", "top"}
				write := func(version string) {
					for _, name := range files {
						sb.WriteFile(filepath.Join(repoDir, "agents", filepath.FromSlash(name)+".md"), "# "+name+" "+version+"\n")
					}
				}
				write("v1")
				initGitRepo(t, repoDir)
				install := []string{"install", "file://" + repoDir, "--kind", "agent", "--all", "--skip-audit"}
				update := []string{"update", "agents", "--skip-audit"}
				if into != "" {
					install = append(install, "--into", into)
				}
				for _, arg := range args {
					if arg != "--all" && into != "" {
						arg = into + "/" + arg
					}
					update = append(update, arg)
				}
				sb.RunCLI(install...).AssertSuccess(t)
				write("v2")
				run(t, repoDir, "git", "commit", "-am", "v2")

				sb.RunCLI(update...).AssertSuccess(t)

				agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
				installed := 0
				_ = filepath.WalkDir(agentsDir, func(path string, _ os.DirEntry, _ error) error {
					if strings.HasSuffix(path, ".md") {
						installed++
					}
					return nil
				})
				if installed != len(files) {
					t.Errorf("%d agent files after the update, want %d", installed, len(files))
				}
				for _, name := range files {
					if got := sb.ReadFile(filepath.Join(agentsDir, into, filepath.FromSlash(name)+".md")); got != "# "+name+" v2\n" {
						t.Errorf("%s = %q, want its own v2", name, got)
					}
				}
				if out := sb.RunCLI("check", "agents"); strings.Contains(out.Stdout, "update available") {
					t.Errorf("check still offers the update:\n%s", out.Stdout)
				}
			})
		}
	}
}

// An agent whose file left the repository keeps its text: the file of another
// installed agent with the same name is not its new version.
func TestUpdate_Agents_RemovedNextToNamesake(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	repoDir := filepath.Join(sb.Home, "namesakes")
	sb.WriteFile(filepath.Join(repoDir, "agents", "a", "helper.md"), "# a v1\n")
	sb.WriteFile(filepath.Join(repoDir, "agents", "b", "helper.md"), "# b v1\n")
	initGitRepo(t, repoDir)
	sb.RunCLI("install", "file://"+repoDir, "--kind", "agent", "--all", "--skip-audit").AssertSuccess(t)
	run(t, repoDir, "git", "rm", "-q", "agents/b/helper.md")
	sb.WriteFile(filepath.Join(repoDir, "agents", "a", "helper.md"), "# a v2\n")
	run(t, repoDir, "git", "commit", "-am", "v2")

	sb.RunCLI("update", "agents", "--all", "--skip-audit").AssertAnyOutputContains(t, "not found in repository")

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	for name, want := range map[string]string{"a": "# a v2\n", "b": "# b v1\n"} {
		if got := sb.ReadFile(filepath.Join(agentsDir, name, "helper.md")); got != want {
			t.Errorf("%s/helper = %q, want %q", name, got, want)
		}
	}
}

// Regression for #1013: a source naming one agent file installs only that
// agent, and update reads the next version back from its recorded source.
func TestInstall_AgentFileSource_InstallsAndUpdates(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	repoDir := filepath.Join(sb.Home, "agent-file-repo")
	agentFile := filepath.Join(repoDir, "agents", "demo.md")
	sb.WriteFile(agentFile, "# Demo v1\n")
	sb.WriteFile(filepath.Join(repoDir, "agents", "other.md"), "# Other\n")
	initGitRepo(t, repoDir)

	sb.RunCLI("install", "file://"+repoDir+"//agents/demo.md", "--kind", "agent", "--skip-audit").AssertSuccess(t)

	agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	if sb.FileExists(filepath.Join(agentsDir, "other.md")) {
		t.Error("only the named agent file should be installed")
	}

	sb.WriteFile(agentFile, "# Demo v2\n")
	run(t, repoDir, "git", "commit", "-am", "demo v2")
	sb.RunCLI("update", "agents", "demo", "--skip-audit").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(agentsDir, "demo.md")); got != "# Demo v2\n" {
		t.Errorf("update did not arrive, got %q", got)
	}
}

// An agent the #777 bug broke, next to one with an update: the update still
// lands, the broken agent is listed with a reinstall hint, and the command
// fails, in each mode and output format.
func TestUpdate_Agents_LostSourceDoesNotBlockOthers(t *testing.T) {
	for _, tc := range []struct {
		name          string
		project, json bool
		dryRun        bool
	}{
		{name: "global"},
		{name: "global json", json: true},
		{name: "global dry run", dryRun: true},
		{name: "project", project: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

			repoDir := filepath.Join(sb.Home, "repo")
			sb.WriteFile(filepath.Join(repoDir, "agents", "good.md"), "# Good v1\n")
			sb.WriteFile(filepath.Join(repoDir, "agents", "lost.md"), "# Lost v1\n")
			initGitRepo(t, repoDir)

			dir, mode := sb.Home, "-g"
			agentsDir := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
			if tc.project {
				dir, mode = setupProjectWithAgents(t, sb), "-p"
				agentsDir = filepath.Join(dir, ".skillshare", "agents")
			}
			sb.RunCLIInDir(dir, "install", "file://"+repoDir, "--kind", "agent", "--all", "--skip-audit", mode).AssertSuccess(t)

			store, err := install.LoadMetadata(agentsDir)
			if err != nil {
				t.Fatalf("load metadata: %v", err)
			}
			lost := store.GetByPath("lost")
			lost.Source, lost.Type, lost.RepoURL = "/agents/lost.md", "unknown-subdir", ""
			if err := store.Save(agentsDir); err != nil {
				t.Fatalf("save metadata: %v", err)
			}
			if tc.project { // from a release that wrote neither; they would know the source
				sb.WriteProjectConfig(dir, "targets:\n  - claude\n")
				removeAll(t, filepath.Join(dir, ".skillshare", install.AgentLockFileName))
			}
			sb.WriteFile(filepath.Join(repoDir, "agents", "good.md"), "# Good v2\n")
			run(t, repoDir, "git", "commit", "-am", "good v2")

			args := []string{"update", "agents", "--all", "--skip-audit", mode}
			if tc.json {
				args = append(args, "--json")
			}
			if tc.dryRun {
				args = append(args, "--dry-run")
			}
			result := sb.RunCLIInDir(dir, args...)
			result.AssertFailure(t)
			if tc.json {
				assertPureJSON(t, strings.TrimSpace(result.Stdout))
			}
			result.AssertAnyOutputContains(t, install.ErrAgentSourceLost.Error())

			want := "# Good v2\n"
			if tc.dryRun {
				want = "# Good v1\n"
			}
			if got := sb.ReadFile(filepath.Join(agentsDir, "good.md")); got != want {
				t.Errorf("good agent: got %q, want %q", got, want)
			}
		})
	}
}

func TestUpdate_Agents_InvalidMetadataFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{"demo.md": "# Demo\n"})
	sb.WriteFile(filepath.Join(agentsDir, install.MetadataFileName), "{invalid")
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("update", "agents", "--all")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid metadata")
}

// --- uninstall agents ---

func TestUninstall_Agents_RemovesToTrash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "tutor", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Uninstalled 1 agent")
	result.AssertAnyOutputContains(t, "skillshare sync agents -g")
	result.AssertAnyOutputContains(t, "tutor")

	// Verify agent file was removed from source
	if _, err := os.Stat(filepath.Join(agentsDir, "tutor.md")); !os.IsNotExist(err) {
		t.Error("agent file should be removed from source")
	}
}

func TestUninstall_Agents_ExactPathBeforeFlatName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := createAgentSource(t, sb, map[string]string{
		"team/guide.md":  "# Nested",
		"team__guide.md": "# Literal",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("uninstall", "-g", "agents", "team__guide.md", "--force").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(dir, "team__guide.md")); !os.IsNotExist(err) {
		t.Fatalf("literal file not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "team", "guide.md")); err != nil {
		t.Fatalf("nested file not preserved: %v", err)
	}
}

func TestUninstall_Agents_NotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, nil)
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "nonexistent", "--force")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

// init no longer creates the agents folder, so a missing one has no agents.
func TestUninstall_Agents_All_NoAgentsFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "--all", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No agents found")
}

func TestUninstall_Agents_Project_NoAgentsFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)
	sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude").AssertSuccess(t)

	result := sb.RunCLIInDir(projectRoot, "uninstall", "-p", "agents", "--all", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No agents found")
}

func TestUninstall_Agents_All(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"tutor.md":    "# Tutor agent",
		"reviewer.md": "# Reviewer agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "--all", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Uninstalled 2 agents")

	// Verify both files removed
	if _, err := os.Stat(filepath.Join(agentsDir, "tutor.md")); !os.IsNotExist(err) {
		t.Error("tutor.md should be removed")
	}
	if _, err := os.Stat(filepath.Join(agentsDir, "reviewer.md")); !os.IsNotExist(err) {
		t.Error("reviewer.md should be removed")
	}
}

func TestUninstall_Agents_All_LeavesIgnoredAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"active.md":      "# Active agent",
		"solo.md":        "# Ignored by a file rule",
		"archive/old.md": "# Ignored by a directory rule",
		".agentignore":   "archive/\nsolo.md\n",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "--all", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Uninstalled 1 agent")

	if _, err := os.Stat(filepath.Join(agentsDir, "active.md")); !os.IsNotExist(err) {
		t.Error("active.md should be removed")
	}
	for _, kept := range []string{"solo.md", "archive/old.md"} {
		if _, err := os.Stat(filepath.Join(agentsDir, kept)); err != nil {
			t.Errorf("%s is disabled by .agentignore and should be kept: %v", kept, err)
		}
	}
}

func TestUninstall_Agents_NameAndGroupReachIgnoredFolders(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"archive/old.md":  "# Ignored by a folder rule",
		"drafts/draft.md": "# Ignored by a folder rule",
		".agentignore":    "archive/\ndrafts/\n",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("uninstall", "-g", "agents", "archive/old", "--force").AssertSuccess(t)
	sb.RunCLI("uninstall", "-g", "agents", "--group", "drafts", "--force").AssertSuccess(t)

	for _, removed := range []string{"archive/old.md", "drafts/draft.md"} {
		if _, err := os.Stat(filepath.Join(agentsDir, removed)); !os.IsNotExist(err) {
			t.Errorf("%s was named explicitly and should be removed", removed)
		}
	}
}

// A tracked agent repo is removed and restored as a whole, whichever way it is selected.
func TestUninstall_Agents_TrackedRepo(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		kept []string // agent files left in the source
	}{
		{"folder name", []string{"_org"}, []string{"solo.md", "team/_two/two.md", "team/mate.md"}},
		{"without the underscore", []string{"org"}, []string{"solo.md", "team/_two/two.md", "team/mate.md"}},
		{"nested path", []string{"team/_two"}, []string{"_org/reviewer.md", "solo.md", "team/mate.md"}},
		{"group that is a repo", []string{"-G", "_org"}, []string{"solo.md", "team/_two/two.md", "team/mate.md"}},
		{"group with a repo", []string{"-G", "team"}, []string{"_org/reviewer.md", "solo.md"}},
		{"all", []string{"--all"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			agentsDir := trackedAgentRepos(t, sb)

			sb.RunCLI(append([]string{"uninstall", "agents", "-g", "--force"}, tt.args...)...).AssertSuccess(t)

			for _, file := range []string{"_org/reviewer.md", "solo.md", "team/_two/two.md", "team/mate.md"} {
				if got, want := sb.FileExists(filepath.Join(agentsDir, filepath.FromSlash(file))), slices.Contains(tt.kept, file); got != want {
					t.Errorf("%s exists = %v, want %v", file, got, want)
				}
			}
			for _, repo := range []string{"_org", "team/_two"} {
				if dir := filepath.Join(agentsDir, filepath.FromSlash(repo)); sb.FileExists(dir) {
					if out, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output(); err != nil || len(out) > 0 {
						t.Errorf("%s was left with changes: %s %v", repo, out, err)
					}
				}
			}
		})
	}
}

func TestUninstall_Agents_LeavesDisabledTrackedRepoWithAll(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	sb.WriteFile(filepath.Join(agentsDir, ".agentignore"), "_org\n")

	sb.RunCLI("uninstall", "agents", "-g", "--all", "--force").AssertSuccess(t)

	if !sb.FileExists(filepath.Join(agentsDir, "_org", "reviewer.md")) {
		t.Error("--all removed a repo whose agents are all disabled")
	}
}

func TestUninstall_Agents_RefusesPartOfTrackedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	file := filepath.Join(agentsDir, "_org", "reviewer.md")

	res := sb.RunCLI("uninstall", "agents", "-g", "--force", "reviewer")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "skillshare uninstall agents _org -g")

	// --json skips the confirmation, not the check for uncommitted changes.
	sb.WriteFile(file, "# edited")
	res = sb.RunCLI("uninstall", "agents", "-g", "--json", "_org")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "uncommitted changes; use --force")

	if !sb.FileExists(file) {
		t.Error("a refused uninstall moved files")
	}
}

// --all follows what list shows: a repo with an active agent goes whole, one
// without stays.
func TestUninstall_Agents_AllTakesReposWithAnActiveAgent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	sb.WriteFile(filepath.Join(agentsDir, "_org", "off.md"), "# Off")
	sb.WriteFile(filepath.Join(agentsDir, ".agentignore"), "_org/off.md\n")
	for _, repo := range []string{".keep/_old", "_empty"} {
		dir := filepath.Join(agentsDir, filepath.FromSlash(repo))
		sb.WriteFile(filepath.Join(dir, "README.md"), "# Read me")
		initGitRepo(t, dir)
	}

	sb.RunCLI("uninstall", "agents", "-g", "--all", "--force").AssertSuccess(t)

	for repo, want := range map[string]bool{"_org": false, "team/_two": false, ".keep/_old": true, "_empty": true} {
		if got := sb.FileExists(filepath.Join(agentsDir, filepath.FromSlash(repo))); got != want {
			t.Errorf("%s exists = %v, want %v", repo, got, want)
		}
	}
}

// A worktree, submodule or --separate-git-dir checkout keeps .git as a file.
// list calls its agents local, so they are removed one at a time.
func TestUninstall_Agents_CheckoutWithGitFileIsLocal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	repo := filepath.Join(agentsDir, "_org")
	if out, err := exec.Command("git", "-C", repo, "init", "--separate-git-dir", filepath.Join(sb.Home, "org.git")).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	sb.RunCLI("uninstall", "agents", "-g", "--force", "_org").AssertFailure(t)
	sb.RunCLI("uninstall", "agents", "-g", "--force", "reviewer").AssertSuccess(t)

	if !sb.FileExists(filepath.Join(repo, ".git")) || sb.FileExists(filepath.Join(repo, "reviewer.md")) {
		t.Error("want only the agent file gone")
	}
}

func TestUninstall_Agents_IgnoresUnreadableFolder(t *testing.T) {
	if os.Getuid() <= 0 {
		t.Skip("needs a user that permissions apply to")
	}
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	locked := filepath.Join(agentsDir, "locked")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	sb.RunCLI("uninstall", "agents", "-g", "--force", "solo").AssertSuccess(t)
	sb.RunCLI("uninstall", "agents", "-g", "--force", "_org").AssertSuccess(t)
}

func TestUninstall_Agents_RefusalNamesAWorkingCommand(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	if err := os.Rename(filepath.Join(agentsDir, "team"), filepath.Join(agentsDir, "my team")); err != nil {
		t.Fatal(err)
	}

	res := sb.RunCLI("uninstall", "agents", "-g", "--force", "two")

	res.AssertFailure(t)
	quoted := "'my team/_two'"
	if runtime.GOOS == "windows" {
		quoted = `"my team/_two"`
	}
	res.AssertAnyOutputContains(t, "skillshare uninstall agents "+quoted+" -g")
}

func TestUninstall_Agents_RefusesASubfolderGroupOfARepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	file := filepath.Join(agentsDir, "_org", "sub", "deep.md")
	sb.WriteFile(file, "# Deep")

	res := sb.RunCLI("uninstall", "agents", "-g", "--force", "-G", "_org/sub")

	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "inside a tracked repo")
	if !sb.FileExists(file) {
		t.Error("a refused uninstall moved the agent")
	}
}

// --json skips the confirmation in a project too, not the dirty check.
func TestUninstall_Agents_ProjectJSONRefusesADirtyRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := filepath.Join(sb.Root, "project")
	sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets:\n  - claude\n")
	repo := filepath.Join(project, ".skillshare", "agents", "_org")
	sb.WriteFile(filepath.Join(repo, "reviewer.md"), "# Agent")
	initGitRepo(t, repo)
	sb.WriteFile(filepath.Join(repo, "reviewer.md"), "# edited")

	res := sb.RunCLIInDir(project, "uninstall", "agents", "-p", "--json", "_org")

	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "uncommitted changes")
	if !sb.FileExists(repo) {
		t.Error("a refused uninstall moved the repo")
	}

	res = sb.RunCLIInDir(project, "uninstall", "agents", "-p", "reviewer")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "skillshare uninstall agents _org -p")
}

// A refused item is named and left out of what the prompt asks about.
func TestUninstall_Agents_AsksOnlyAboutWhatItCanRemove(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	sb.WriteFile(filepath.Join(agentsDir, "_org", "reviewer.md"), "# edited")

	res := sb.RunCLIWithInput("y\n", "uninstall", "agents", "-g", "_org", "solo")
	res.AssertAnyOutputContains(t, "Skipping _org")
	res.AssertAnyOutputContains(t, "Uninstall solo?")

	sb.WriteFile(filepath.Join(agentsDir, "team", "_two", "two.md"), "# edited")
	res = sb.RunCLIWithInput("y\n", "uninstall", "agents", "-g", "_org", "team/_two")
	res.AssertFailure(t)
	res.AssertOutputNotContains(t, "Uninstall ")
}

func TestUninstall_Agents_AmbiguousRepoName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)
	other := filepath.Join(agentsDir, "other", "_two")
	sb.WriteFile(filepath.Join(other, "README.md"), "# Read me")
	initGitRepo(t, other)

	res := sb.RunCLI("uninstall", "agents", "-g", "--force", "_two")

	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "matches several tracked repos: other/_two, team/_two")
}

func TestUninstall_Agents_DryRunDoesNotAsk(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	agentsDir := trackedAgentRepos(t, sb)

	// Like skills, a dry run reports no git state.
	sb.WriteFile(filepath.Join(agentsDir, "_org", "reviewer.md"), "# edited")

	res := sb.RunCLI("uninstall", "agents", "-g", "--dry-run", "_org")

	res.AssertSuccess(t)
	res.AssertAnyOutputContains(t, "would move to trash")
	if !sb.FileExists(filepath.Join(agentsDir, "_org", ".git")) {
		t.Error("a dry run moved the repo")
	}
}

// trackedAgentRepos installs the agent repos _org and team/_two beside two local agents.
func trackedAgentRepos(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	agentsDir := createAgentSource(t, sb, map[string]string{"solo.md": "# Solo", "team/mate.md": "# Mate"})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	for _, repo := range []struct{ file, name, into string }{{"reviewer.md", "org", ""}, {"two.md", "two", "team"}} {
		dir := filepath.Join(sb.Home, repo.name)
		sb.WriteFile(filepath.Join(dir, repo.file), "# Agent")
		initGitRepo(t, dir)
		args := []string{"install", "file://" + dir, "-g", "--track", "--kind", "agent", "--name", repo.name}
		if repo.into != "" {
			args = append(args, "--into", repo.into)
		}
		sb.RunCLI(args...).AssertSuccess(t)
	}
	return agentsDir
}

func TestUninstall_Agents_DeduplicatesAliases(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"team/reviewer.md": "# Reviewer",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	args := []string{"uninstall", "-g", "agents", "team/reviewer", "team__reviewer.md", "reviewer", "team/reviewer.md", "--json"}
	for _, flags := range [][]string{append(args, "--dry-run"), args} {
		result := sb.RunCLI(flags...)
		result.AssertSuccess(t)
		removed, _ := parseJSON(t, result.Stdout)["removed"].([]any)
		if len(removed) != 1 || removed[0] != "team/reviewer" {
			t.Fatalf("%v: expected team/reviewer once, got %v", flags, removed)
		}
	}
	if _, err := os.Stat(filepath.Join(agentsDir, "team", "reviewer.md")); !os.IsNotExist(err) {
		t.Error("team/reviewer.md should be removed")
	}
}

func TestUninstall_Agents_BareNamePrefersActiveAgent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"archive/reviewer.md": "# Old reviewer",
		"team/reviewer.md":    "# Reviewer",
		".agentignore":        "archive/reviewer.md\n",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "-g", "agents", "reviewer", "--force")
	result.AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(agentsDir, "team", "reviewer.md")); !os.IsNotExist(err) {
		t.Error("the active team/reviewer.md should be removed")
	}
	if _, err := os.Stat(filepath.Join(agentsDir, "archive", "reviewer.md")); err != nil {
		t.Errorf("the disabled archive/reviewer.md should be kept: %v", err)
	}
}

// --- collect agents ---

func TestCollect_Agents_NoLocalAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	// Sync agents first (creates symlinks)
	sb.RunCLI("sync", "agents")

	// Collect should find no local (non-symlinked) agents
	result := sb.RunCLI("collect", "agents")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No local agents")
}

func TestCollect_Agents_CollectsLocalFiles(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, nil)
	claudeAgents := createAgentTarget(t, sb, "claude")

	// Create a local (non-symlinked) agent in the target
	os.WriteFile(filepath.Join(claudeAgents, "local-agent.md"), []byte("# Local agent"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	agentsSource := filepath.Join(filepath.Dir(sb.SourcePath), "agents")

	result := sb.RunCLI("collect", "agents", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Collected 1 agent")

	// Verify the file was copied to agent source
	if _, err := os.Stat(filepath.Join(agentsSource, "local-agent.md")); err != nil {
		t.Error("local-agent.md should be collected to agent source")
	}
}

func TestCollect_Agents_SpecificTargetOnly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, nil)
	claudeAgents := createAgentTarget(t, sb, "claude")
	cursorAgents := createAgentTarget(t, sb, "cursor")

	os.WriteFile(filepath.Join(claudeAgents, "claude-agent.md"), []byte("# Claude"), 0644)
	os.WriteFile(filepath.Join(cursorAgents, "cursor-agent.md"), []byte("# Cursor"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
  cursor:
    skills:
      path: ` + sb.CreateTarget("cursor") + `
    agents:
      path: ` + cursorAgents + `
`)

	result := sb.RunCLI("collect", "agents", "claude", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "claude-agent.md")
	result.AssertOutputNotContains(t, "cursor-agent.md")

	if _, err := os.Stat(filepath.Join(agentsSource, "claude-agent.md")); err != nil {
		t.Error("claude-agent.md should be collected")
	}
	if _, err := os.Stat(filepath.Join(agentsSource, "cursor-agent.md")); !os.IsNotExist(err) {
		t.Error("cursor-agent.md should not be collected")
	}
}

func TestCollect_Agents_MultipleTargets_RequiresAllOrName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, nil)
	claudeAgents := createAgentTarget(t, sb, "claude")
	cursorAgents := createAgentTarget(t, sb, "cursor")

	os.WriteFile(filepath.Join(claudeAgents, "claude-agent.md"), []byte("# Claude"), 0644)
	os.WriteFile(filepath.Join(cursorAgents, "cursor-agent.md"), []byte("# Cursor"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
  cursor:
    skills:
      path: ` + sb.CreateTarget("cursor") + `
    agents:
      path: ` + cursorAgents + `
`)

	result := sb.RunCLI("collect", "agents")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Specify a target")

	if _, err := os.Stat(filepath.Join(agentsSource, "claude-agent.md")); !os.IsNotExist(err) {
		t.Error("claude-agent.md should not be collected without target selection")
	}
	if _, err := os.Stat(filepath.Join(agentsSource, "cursor-agent.md")); !os.IsNotExist(err) {
		t.Error("cursor-agent.md should not be collected without target selection")
	}
}

func TestCollect_Agents_DryRun_DoesNotWrite(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, nil)
	claudeAgents := createAgentTarget(t, sb, "claude")

	os.WriteFile(filepath.Join(claudeAgents, "local-agent.md"), []byte("# Local agent"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	result := sb.RunCLI("collect", "agents", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run")

	if _, err := os.Stat(filepath.Join(agentsSource, "local-agent.md")); !os.IsNotExist(err) {
		t.Error("dry-run should not collect local-agent.md")
	}
}

func TestCollect_Agents_ExistingSource_SkipsWithoutForce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, map[string]string{
		"local-agent.md": "# Source version",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	os.WriteFile(filepath.Join(claudeAgents, "local-agent.md"), []byte("# Target version"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	result := sb.RunCLIWithInput("y\n", "collect", "agents", "claude")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "skipped")

	content, err := os.ReadFile(filepath.Join(agentsSource, "local-agent.md"))
	if err != nil {
		t.Fatalf("failed to read source agent: %v", err)
	}
	if string(content) != "# Source version" {
		t.Errorf("source agent should not be overwritten, got %q", string(content))
	}
}

func TestCollect_Agents_Force_OverwritesSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, map[string]string{
		"local-agent.md": "# Source version",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	os.WriteFile(filepath.Join(claudeAgents, "local-agent.md"), []byte("# Target version"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	result := sb.RunCLI("collect", "agents", "claude", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "copied to source")

	content, err := os.ReadFile(filepath.Join(agentsSource, "local-agent.md"))
	if err != nil {
		t.Fatalf("failed to read source agent: %v", err)
	}
	if string(content) != "# Target version" {
		t.Errorf("source agent should be overwritten, got %q", string(content))
	}
}

func TestCollect_Agents_Force_KeepsDisabledSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsSource := createAgentSource(t, sb, map[string]string{"tutor.md": "# Source version"})
	claudeAgents := createAgentTarget(t, sb, "claude")
	sb.WriteFile(filepath.Join(claudeAgents, "tutor.md"), "# Target version")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)
	sb.RunCLI("disable", "tutor", "--kind", "agent", "-g").AssertSuccess(t)

	diff := sb.RunCLI("diff", "agents", "-g", "--no-tui")
	diff.AssertSuccess(t)
	diff.AssertOutputNotContains(t, "tutor.md")

	sb.RunCLI("collect", "agents", "--all", "--force", "-g").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(agentsSource, "tutor.md")); got != "# Source version" {
		t.Errorf("disabled source agent = %q, want it unchanged", got)
	}
}

// --- trash agents ---

func TestTrash_Agents_Restore(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	// Uninstall
	sb.RunCLI("uninstall", "-g", "agents", "tutor", "--force")

	// Verify removed
	if _, err := os.Stat(filepath.Join(agentsDir, "tutor.md")); !os.IsNotExist(err) {
		t.Fatal("should be removed after uninstall")
	}

	// Restore
	result := sb.RunCLI("trash", "agents", "restore", "tutor")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Restore")

	// Verify restored to agent source
	if _, err := os.Stat(filepath.Join(agentsDir, "tutor.md")); err != nil {
		t.Error("tutor.md should be restored to agent source")
	}
}

func TestTrash_Agents_Restore_Nested_DoesNotGoToSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsDir := createAgentSource(t, sb, map[string]string{
		"demo/code-archaeologist.md": "# Code Archaeologist",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("uninstall", "-g", "agents", "demo/code-archaeologist", "--force")

	result := sb.RunCLI("trash", "agents", "restore", "demo/code-archaeologist")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Restore")

	if _, err := os.Stat(filepath.Join(agentsDir, "demo", "code-archaeologist.md")); err != nil {
		t.Fatalf("nested agent should be restored to agents source: %v", err)
	}

	wrongSkillsPath := filepath.Join(sb.SourcePath, "agents", "demo", "code-archaeologist", "code-archaeologist.md")
	if _, err := os.Stat(wrongSkillsPath); err == nil {
		t.Fatalf("nested agent should not be restored into skills tree: %s", wrongSkillsPath)
	}
}

// --- default behavior unchanged ---

func TestTrash_Default_SkillsOnly_IgnoresAgentTrash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"demo/tutor.md": "# Tutor agent",
	})
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLI("uninstall", "-g", "agents", "demo/tutor", "--force")

	result := sb.RunCLI("trash", "list", "--no-tui")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "empty")

	restore := sb.RunCLI("trash", "restore", "demo/tutor")
	restore.AssertFailure(t)
	restore.AssertAnyOutputContains(t, "not found in trash")
}

// Regression for #1583: --force left a local edit in place and said that
// everything is up to date, because only agents that changed upstream counted.
func TestUpdate_Agents_ForceDiscardsLocalEdits(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	repoDir := filepath.Join(sb.Home, "agent-force-repo")
	upstream := filepath.Join(repoDir, "agents", "demo.md")
	sb.WriteFile(upstream, "# Demo v1\n")
	initGitRepo(t, repoDir)
	sb.RunCLI("install", "file://"+repoDir, "--kind", "agent", "--all", "--skip-audit").AssertSuccess(t)
	installed := filepath.Join(filepath.Dir(sb.SourcePath), "agents", "demo.md")

	sb.WriteFile(installed, "# My edit\n")
	result := sb.RunCLI("update", "agents", "demo", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "modified locally")
	if got := sb.ReadFile(installed); got != "# My edit\n" {
		t.Errorf("update without --force changed the edit: %q", got)
	}
	sb.RunCLI("update", "agents", "demo", "--force", "--skip-audit").AssertSuccess(t)
	if got := sb.ReadFile(installed); got != "# Demo v1\n" {
		t.Errorf("--force kept the edit: %q", got)
	}

	// Upstream moved as well: --force still replaces, and does not merge.
	sb.WriteFile(installed, "# Demo v1\n\nMy line\n")
	sb.WriteFile(upstream, "# Demo v2\n")
	run(t, repoDir, "git", "commit", "-am", "v2")
	sb.RunCLI("update", "agents", "--all", "--force", "--skip-audit").AssertSuccess(t)
	if got := sb.ReadFile(installed); got != "# Demo v2\n" {
		t.Errorf("--force with an upstream change gave %q", got)
	}
}

// One edited file makes the whole tracked repo dirty, and with nothing new
// upstream the update did not count what --force put back.
func TestUpdate_Agents_ForceDiscardsEditsInATrackedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	repoDir := filepath.Join(sb.Home, "team")
	sb.WriteFile(filepath.Join(repoDir, "agents", "one.MD"), "# One\n")
	sb.WriteFile(filepath.Join(repoDir, "agents", "two.md"), "# Two\n")
	initGitRepo(t, repoDir)
	sb.RunCLI("install", "file://"+repoDir, "--kind", "agent", "--track", "--skip-audit").AssertSuccess(t)
	installed := filepath.Join(filepath.Dir(sb.SourcePath), "agents", "_team", "agents", "one.MD")

	sb.WriteFile(installed, "# My edit\n")
	result := sb.RunCLI("update", "agents", "--all", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "1 tracked repo skipped due to uncommitted changes")
	// Git resets the whole checkout. Selecting two must not discard one's edit.
	for _, flags := range [][]string{{"--dry-run", "--json"}, {}} {
		args := []string{"update", "agents", "two", "--force", "--skip-audit"}
		blocked := sb.RunCLI(append(args, flags...)...)
		blocked.AssertFailure(t)
		blocked.AssertAnyOutputContains(t, "outside the selected agents")
		if got := sb.ReadFile(installed); got != "# My edit\n" {
			t.Fatalf("updating two changed one: %q", got)
		}
	}

	notes := filepath.Join(filepath.Dir(installed), "notes.txt")
	sb.WriteFile(notes, "keep")
	preview := sb.RunCLI("update", "agents", "--all", "--force", "--dry-run", "--json", "--skip-audit")
	preview.AssertSuccess(t)
	if strings.Count(preview.Stdout, "would discard local changes") != 1 {
		t.Errorf("only one agent was edited: %s", preview.Stdout)
	}
	result = sb.RunCLI("update", "agents", "--all", "--force", "--dry-run", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "would discard local changes")
	result = sb.RunCLI("update", "agents", "--all", "--force", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Updated 2 agents")
	if got := sb.ReadFile(notes); got != "keep" {
		t.Fatalf("untracked file changed: %q", got)
	}
	if got := sb.ReadFile(installed); got != "# One\n" {
		t.Errorf("--force kept the edit: %q", got)
	}
	// Only an untracked note remains. A reset would not discard anything.
	result = sb.RunCLI("update", "agents", "--all", "--force", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Updated 2 agents")

	// A new upstream file must not replace the local note on a forced reset.
	sb.WriteFile(installed, "# My edit\n")
	sb.WriteFile(filepath.Join(repoDir, "agents", "notes.txt"), "upstream")
	run(t, repoDir, "git", "add", "agents/notes.txt")
	run(t, repoDir, "git", "commit", "-m", "add notes")
	result = sb.RunCLI("update", "agents", "one", "--force", "--skip-audit")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "notes.txt")
	if sb.ReadFile(notes) != "keep" || sb.ReadFile(installed) != "# My edit\n" {
		t.Error("refused update changed the checkout")
	}
}
