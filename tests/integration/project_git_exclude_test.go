//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// gitExcludeSandbox declares <home>/work/app as a project inside the Git
// repository <home>/work, so its lines carry the app/ prefix, with an
// AGENTS.md extra delivered into the project folder.
func gitExcludeSandbox(t *testing.T, project string) (*testutil.Sandbox, string, string) {
	t.Helper()
	sb := testutil.NewSandbox(t)
	sb.CreateSkill("team-lint", map[string]string{"SKILL.md": "---\nname: team-lint\n---\n# Lint"})
	sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "agents", "reviewer.md"), "# Reviewer")
	sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "extras", "instructions", "AGENTS.md"), "# Instructions")
	repo := filepath.Join(sb.Home, "work")
	root := filepath.Join(repo, "app")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, repo, "init", "-q")
	testutil.ConfigureGitUser(t, repo)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nprojects:\n  " + root + ":\n" + project +
		"extras:\n  - name: instructions\n    file: AGENTS.md\n    targets:\n      - path: " + root + "\n")
	return sb, repo, root
}

func gitStatus(t *testing.T, repo string) string {
	t.Helper()
	return testutil.RunGit(t, repo, "status", "--porcelain", "--untracked-files=all")
}

func excludeFile(t *testing.T, repo string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// Sync hides each skill, agent and extra it delivered, and nothing else: the
// user's own new skill in the same folder still shows. Removing the project
// takes its lines out again.
func TestProjectGitExclude_SyncHidesOnlyWhatItDelivered(t *testing.T) {
	sb, repo, root := gitExcludeSandbox(t, "    targets: [claude, codex]\n    skills: {}\n    agents: {}\n    git_exclude: true\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(root, ".claude", "skills", "my-new", "SKILL.md"), "---\nname: my-new\n---\n")

	sb.RunCLI("sync", "--all").AssertSuccess(t)

	if got, want := gitStatus(t, repo), "?? app/.claude/skills/my-new/SKILL.md"; got != want {
		t.Fatalf("git status after sync:\n%s\nwant:\n%s\ninfo/exclude:\n%s", got, want, excludeFile(t, repo))
	}

	sb.RunCLI("project", "remove", "app", "--yes").AssertSuccess(t)

	if strings.Contains(excludeFile(t, repo), "SKILLSHARE PROJECT") {
		t.Fatalf("project remove left its block:\n%s", excludeFile(t, repo))
	}
}

// Turning the setting off with project edit removes the lines at once, with
// no sync.
func TestProjectGitExclude_EditOffRemovesTheLines(t *testing.T) {
	sb, repo, _ := gitExcludeSandbox(t, "    targets: [claude]\n    skills: {}\n    git_exclude: true\n")
	defer sb.Cleanup()
	sb.RunCLI("sync", "--all").AssertSuccess(t)
	if !strings.Contains(excludeFile(t, repo), "/app/.claude/skills/team-lint") {
		t.Fatalf("sync did not exclude the skill:\n%s", excludeFile(t, repo))
	}

	sb.RunCLI("project", "edit", "app", "--no-git-exclude").AssertSuccess(t)

	if strings.Contains(excludeFile(t, repo), "SKILLSHARE PROJECT") {
		t.Fatalf("the block stayed after --no-git-exclude:\n%s", excludeFile(t, repo))
	}
}

// A delivered file the repository tracks is not excluded, and doctor says so.
func TestProjectGitExclude_TrackedFileIsLeftOutAndDoctorWarns(t *testing.T) {
	sb, repo, root := gitExcludeSandbox(t, "    targets: [claude]\n    skills: {}\n")
	defer sb.Cleanup()
	sb.WriteConfig(strings.Replace(sb.ReadFile(sb.ConfigPath), "targets: {}\n", "targets: {}\nprojects_git_exclude: true\n", 1))
	sb.WriteFile(filepath.Join(root, "AGENTS.md"), "# Team")
	testutil.RunGit(t, repo, "add", ".")
	testutil.RunGit(t, repo, "commit", "-q", "-m", "init")

	sb.RunCLI("sync", "--all").AssertSuccess(t)

	exclude := excludeFile(t, repo)
	if !strings.Contains(exclude, "/app/.claude/skills/team-lint") || strings.Contains(exclude, "AGENTS.md") {
		t.Fatalf("info/exclude:\n%s", exclude)
	}
	sb.RunCLI("doctor", "--json").AssertAnyOutputContains(t, "the repository tracks AGENTS.md")
}

// A project declared as ~/... keeps its block through sync, project sync and
// an edit that names it by another spelling.
func TestProjectGitExclude_TildeKey(t *testing.T) {
	sb, repo, root := gitExcludeSandbox(t, "    targets: [claude]\n    skills: {}\n    git_exclude: true\n")
	defer sb.Cleanup()
	sb.WriteConfig(strings.Replace(sb.ReadFile(sb.ConfigPath), root+":", "~/work/app:", 1))
	if !strings.Contains(sb.ReadFile(sb.ConfigPath), "~/work/app:") {
		t.Fatal("the project is not declared as ~/work/app")
	}
	has := func(step string) {
		t.Helper()
		if !strings.Contains(excludeFile(t, repo), "/app/.claude/skills/team-lint") {
			t.Fatalf("after %s the block is gone:\n%s", step, excludeFile(t, repo))
		}
	}

	sb.RunCLI("sync", "--all").AssertSuccess(t)
	has("sync")
	sb.RunCLI("project", "sync", root).AssertSuccess(t)
	has("project sync")
	sb.RunCLI("project", "edit", root, "--name", "shop").AssertSuccess(t)
	has("project edit")
}

// Two projects in one repository keep separate blocks: a dry run writes
// nothing, and removing one project leaves the other's block.
func TestProjectGitExclude_TwoProjectsInOneRepository(t *testing.T) {
	sb, repo, _ := gitExcludeSandbox(t, "    targets: [claude]\n    skills: {}\n    git_exclude: true\n")
	defer sb.Cleanup()
	lib := filepath.Join(repo, "lib")
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig(strings.Replace(sb.ReadFile(sb.ConfigPath), "projects:\n", "projects:\n  "+lib+":\n    targets: [claude]\n    skills: {}\n    git_exclude: true\n", 1))
	before := excludeFile(t, repo)

	sb.RunCLI("sync", "--all", "--dry-run").AssertSuccess(t)
	if got := excludeFile(t, repo); got != before {
		t.Fatalf("a dry run changed info/exclude:\n%s", got)
	}

	sb.RunCLI("sync", "--all").AssertSuccess(t)
	exclude := excludeFile(t, repo)
	if !strings.Contains(exclude, "/app/.claude/skills/team-lint") || !strings.Contains(exclude, "/lib/.claude/skills/team-lint") {
		t.Fatalf("info/exclude:\n%s", exclude)
	}

	sb.RunCLI("project", "remove", lib, "--yes").AssertSuccess(t)
	exclude = excludeFile(t, repo)
	if !strings.Contains(exclude, "/app/.claude/skills/team-lint") || strings.Contains(exclude, "/lib/") {
		t.Fatalf("after removing lib:\n%s", exclude)
	}
	// Removal turns lib's links into copies of its own; app stays hidden.
	if got := gitStatus(t, repo); got != "?? lib/.claude/skills/team-lint/SKILL.md" {
		t.Fatalf("git status:\n%s", got)
	}
}

// project show gives the value in effect, also when it comes from
// projects_git_exclude.
func TestProjectGitExclude_ShowInheritedDefault(t *testing.T) {
	sb, _, _ := gitExcludeSandbox(t, "    targets: [claude]\n    skills: {}\n")
	defer sb.Cleanup()
	sb.WriteConfig(strings.Replace(sb.ReadFile(sb.ConfigPath), "targets: {}\n", "targets: {}\nprojects_git_exclude: true\n", 1))

	sb.RunCLI("project", "show", "app").AssertAnyOutputContains(t, "on (projects_git_exclude)")
	r := sb.RunCLI("project", "show", "app", "--json")
	r.AssertSuccess(t)
	r.AssertOutputContains(t, `"gitExcludeOn": true`)
}

func TestProjectGitExclude_NestedProjectOptsOut(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("note", map[string]string{"SKILL.md": "---\nname: note\n---\n# Note"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	repo := filepath.Join(sb.Home, "suite")
	app := filepath.Join(repo, "app")
	if err := os.MkdirAll(app, 0755); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, repo, "init", "-q")
	sb.RunCLI("project", "add", repo, "--target", "claude", "--git-exclude").AssertSuccess(t)
	sb.RunCLI("project", "add", app, "--target", "claude", "--no-git-exclude").AssertSuccess(t)
	for _, name := range []string{"suite", "app"} {
		sb.RunCLI("extras", "init", name+"@rules", "--target", ".claude/rules", "--mode", "merge").AssertSuccess(t)
		sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "extras", "projects", name, "rules", "rule.md"), "rule")
	}

	const rule = "app/.claude/rules/rule.md"
	for _, name := range []string{"app", "suite"} {
		sb.RunCLI("project", "sync", name).AssertSuccess(t)
		if status := gitStatus(t, repo); !strings.Contains(status, rule) {
			t.Fatalf("missing rule after syncing %s:\n%s\ninfo/exclude:\n%s", name, status, excludeFile(t, repo))
		}
	}

	if exclude := excludeFile(t, repo); !strings.Contains(exclude, "\n/.claude/rules/rule.md\n") {
		t.Fatalf("missing suite's own rule:\n%s", exclude)
	}

	sb.RunCLI("project", "remove", "app", "--yes").AssertSuccess(t)
	sb.WriteFile(filepath.Join(repo, rule), "draft")
	if status := gitStatus(t, repo); !strings.Contains(status, rule) {
		t.Fatalf("missing draft after removing app:\n%s", status)
	}
}
