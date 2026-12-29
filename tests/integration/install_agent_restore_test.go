//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// recordedAgentSetup installs the agent repo _org and the agent solo.
func recordedAgentSetup(t *testing.T) (sb *testutil.Sandbox, agentsDir, org, solo string) {
	t.Helper()
	sb = testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	agentsDir = filepath.Join(filepath.Dir(sb.SourcePath), "agents")
	org, solo = filepath.Join(sb.Home, "org"), filepath.Join(sb.Home, "solo-repo")
	sb.WriteFile(filepath.Join(org, "reviewer.md"), "# Reviewer")
	sb.WriteFile(filepath.Join(solo, "agents", "solo.md"), "# Solo")
	initGitRepo(t, org)
	initGitRepo(t, solo)
	sb.RunCLI("install", "file://"+org, "-g", "--track", "--kind", "agent").AssertSuccess(t)
	sb.RunCLI("install", "file://"+solo, "-g", "--kind", "agent", "--all").AssertSuccess(t)
	return sb, agentsDir, org, solo
}

func removeAll(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if err := os.RemoveAll(path); err != nil {
			t.Fatal(err)
		}
	}
}

// install -g brings back the agents and tracked agent repos that are recorded (#1743).
func TestInstall_GlobalRestoresRecordedAgents(t *testing.T) {
	sb, agentsDir, _, _ := recordedAgentSetup(t)
	repo, file := filepath.Join(agentsDir, "_org"), filepath.Join(agentsDir, "solo.md")
	removeAll(t, repo, file)

	res := sb.RunCLI("install", "-g", "--dry-run")
	res.AssertSuccess(t)
	res.AssertAnyOutputContains(t, "would install agent")
	if sb.FileExists(repo) || sb.FileExists(file) {
		t.Fatal("a dry run installed something")
	}

	res = sb.RunCLI("install", "-g", "--json")
	res.AssertSuccess(t)
	if got := parseJSON(t, res.Stdout)["skills"].([]any); len(got) != 2 || got[0] != "_org" || got[1] != "solo" {
		t.Errorf("skills = %v, want _org and solo", got)
	}
	if !sb.FileExists(filepath.Join(repo, ".git")) || !sb.FileExists(file) {
		t.Error("want the repo with its .git folder and the agent back")
	}
	sb.RunCLI("install", "-g").AssertOutputContains(t, "Installed 0 agents, 2 skipped")
}

// An uninstalled agent stays uninstalled, also when its files were deleted by hand.
func TestInstall_GlobalLeavesUninstalledAgents(t *testing.T) {
	for _, gone := range []bool{false, true} {
		sb, agentsDir, _, _ := recordedAgentSetup(t)
		if gone {
			removeAll(t, filepath.Join(agentsDir, "_org"), filepath.Join(agentsDir, "solo.md"))
		}
		res := sb.RunCLI("uninstall", "agents", "org", "solo", "-g", "--force")
		res.AssertSuccess(t)
		if gone {
			res.AssertOutputContains(t, "already gone, record removed")
			res.AssertOutputNotContains(t, "trash")
		}
		sb.RunCLI("install", "-g").AssertOutputContains(t, "No remote skills defined")
		if store := install.LoadMetadataOrNew(agentsDir); len(store.List()) != 0 {
			t.Errorf("gone=%v: records = %v, want none", gone, store.List())
		}
	}
}

// Agents that cannot be installed are listed. The exit code is 1 only when
// nothing recorded is in place, as for skills.
func TestInstall_GlobalReportsAgentsItCannotRestore(t *testing.T) {
	sb, agentsDir, org, solo := recordedAgentSetup(t)
	removeAll(t, filepath.Join(agentsDir, "_org"), org)
	res := sb.RunCLI("install", "-g", "--json")
	res.AssertSuccess(t)
	if got := parseJSON(t, res.Stdout)["failed"].([]any); !slices.Equal(got, []any{"_org"}) {
		t.Errorf("failed = %v, want _org", got)
	}

	removeAll(t, filepath.Join(agentsDir, "solo.md"), solo)
	res = sb.RunCLI("install", "-g")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "2 agents failed to install")
}

// A repo from an older release has no record until the next agent update.
func TestUpdate_AgentsRecordsTrackedRepos(t *testing.T) {
	sb, agentsDir, _, _ := recordedAgentSetup(t)
	store := install.LoadMetadataOrNew(agentsDir)
	store.Remove("_org")
	if err := store.Save(agentsDir); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("update", "agents", "--all", "-g", "--dry-run").AssertSuccess(t)
	if install.LoadMetadataOrNew(agentsDir).Has("_org") {
		t.Fatal("a dry run wrote the record")
	}
	sb.RunCLI("update", "agents", "--all", "-g").AssertSuccess(t)
	if !install.LoadMetadataOrNew(agentsDir).Has("_org") {
		t.Error("want _org recorded")
	}
}

// A project does not record tracked agent repos: its teammates would not get them.
func TestInstall_ProjectRecordsNoTrackedAgentRepo(t *testing.T) {
	sb, _, org, _ := recordedAgentSetup(t)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", "file://"+org, "-p", "--track", "--kind", "agent").AssertSuccess(t)
	if names := install.LoadMetadataOrNew(filepath.Join(project, ".skillshare", "agents")).List(); len(names) != 0 {
		t.Errorf("records = %v, want none", names)
	}
}

// Unreadable agent records do not keep the skills from being installed.
func TestInstall_GlobalInstallsSkillsDespiteUnreadableAgentRecords(t *testing.T) {
	sb, agentsDir, _, _ := recordedAgentSetup(t)
	repo := filepath.Join(sb.Home, "skills-repo")
	sb.WriteFile(filepath.Join(repo, "pdf", "SKILL.md"), "---\nname: pdf\ndescription: d\n---\n")
	initGitRepo(t, repo)
	sb.RunCLI("install", "file://"+repo, "-g", "--all").AssertSuccess(t)
	skill := filepath.Join(sb.SourcePath, "pdf")
	removeAll(t, skill)
	sb.WriteFile(filepath.Join(agentsDir, ".metadata.json"), "{")

	res := sb.RunCLI("install", "-g")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "failed to load agent metadata")
	if !sb.FileExists(skill) {
		t.Error("the skill was not installed")
	}
}
