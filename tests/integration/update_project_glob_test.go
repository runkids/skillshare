//go:build !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestUpdateProject_GlobLiteralSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	repo := filepath.Join(sb.Root, "repo")
	writeSkill(t, repo, "b[2]", "literal", "Original")
	writeSkill(t, repo, "b2", "other", "Original")
	testutil.RunGit(t, repo, "init", "-q")
	testutil.ConfigureGitUser(t, repo)
	testutil.RunGit(t, repo, "add", ".")
	testutil.RunGit(t, repo, "commit", "-qm", "initial")
	sb.RunCLIInDir(project, "install", "file://"+repo, "--all", "-p").AssertSuccess(t)

	for _, name := range []string{"b[2]", "b2"} {
		sb.WriteFile(filepath.Join(repo, name, "news"), "updated")
	}
	testutil.RunGit(t, repo, "add", ".")
	testutil.RunGit(t, repo, "commit", "-qm", "update both")
	skills := filepath.Join(project, ".skillshare", "skills")
	other := filepath.Join(skills, "b2", "SKILL.md")
	sb.WriteFile(other, "local edit")

	sb.RunCLIInDir(project, "update", "b[2]", "--force", "-p").AssertSuccess(t)
	if sb.ReadFile(other) != "local edit" || sb.FileExists(filepath.Join(skills, "b2", "news")) {
		t.Fatal("updating b[2] changed b2")
	}
	if got := sb.ReadFile(filepath.Join(skills, "b[2]", "news")); got != "updated" {
		t.Fatalf("literal skill did not update: %q", got)
	}
}

func TestUpdate_GlobLiteralSkillInFolder(t *testing.T) {
	for _, mode := range []string{"-p", "-g"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			dir, skills := sb.Root, sb.SourcePath
			if mode == "-p" {
				dir = sb.SetupProjectDir("claude")
				skills = filepath.Join(dir, ".skillshare", "skills")
			}
			repo := filepath.Join(sb.Root, "repo")
			writeSkill(t, repo, "b[2]", "literal", "Original")
			writeSkill(t, repo, "b2", "other", "Original")
			testutil.RunGit(t, repo, "init", "-q")
			testutil.ConfigureGitUser(t, repo)
			testutil.RunGit(t, repo, "add", ".")
			testutil.RunGit(t, repo, "commit", "-qm", "initial")
			sb.RunCLIInDir(dir, "install", "file://"+repo, "--all", "--into", "team", mode).AssertSuccess(t)

			sb.WriteFile(filepath.Join(repo, "b[2]", "news"), "updated")
			testutil.RunGit(t, repo, "add", ".")
			testutil.RunGit(t, repo, "commit", "-qm", "update")
			other := filepath.Join(skills, "team", "b2", "SKILL.md")
			sb.WriteFile(other, "local edit")

			sb.RunCLIInDir(dir, "update", "b[2]", "--force", mode).AssertSuccess(t)
			if got := sb.ReadFile(other); got != "local edit" {
				t.Errorf("updating b[2] replaced the edits of b2: %q", got)
			}
			if !sb.FileExists(filepath.Join(skills, "team", "b[2]", "news")) {
				t.Error("b[2] was not updated")
			}
		})
	}
}

func TestUpdateGlobal_GlobLiteralPluginSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	plugin := filepath.Join(sb.Root, "plugin")
	writeSkill(t, filepath.Join(plugin, "skills"), "core[1]", "core", "Original")
	sb.WriteFile(filepath.Join(plugin, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"demo","version":"1.0.0"}`)
	sb.RunCLI("plugin", "unpack", plugin, "--all-skills", "-g").AssertSuccess(t)

	result := sb.RunCLI("update", "core[1]", "-g")
	result.AssertExitCode(t, 1)
	result.AssertAnyOutputContains(t, "skillshare plugin update demo")
}

// A pattern that resolves to the source folder must not update everything in it.
func TestUpdateGlobal_GlobWithParentPathMatchesNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	origin := filepath.Join(sb.Root, "origin")
	writeSkill(t, origin, "demo", "demo", "Original")
	sb.RunCLI("install", filepath.Join(origin, "demo"), "-g").AssertSuccess(t)
	skill := filepath.Join(sb.SourcePath, "demo", "SKILL.md")
	sb.WriteFile(skill, "local edit")

	sb.RunCLI("update", "*/..", "--force", "-g").AssertExitCode(t, 1)
	if got := sb.ReadFile(skill); got != "local edit" {
		t.Errorf("update replaced the edits: %q", got)
	}
}

func TestUpdateProject_GlobWithParentPathMatchesNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	origin := filepath.Join(sb.Root, "origin")
	writeSkill(t, origin, "demo", "demo", "Original")
	sb.RunCLIInDir(project, "install", filepath.Join(origin, "demo"), "-p").AssertSuccess(t)
	skill := filepath.Join(project, ".skillshare", "skills", "demo", "SKILL.md")
	sb.WriteFile(skill, "local edit")

	result := sb.RunCLIInDir(project, "update", "*/..", "--force", "-p")
	result.AssertExitCode(t, 1)
	result.AssertAnyOutputContains(t, "no skills match pattern")
	if got := sb.ReadFile(skill); got != "local edit" {
		t.Errorf("update replaced the edits: %q", got)
	}
}

// A disabled skill still has its name.
func TestUpdateProject_GlobLiteralDisabledSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	origin := filepath.Join(sb.Root, "origin")
	writeSkill(t, origin, "b2", "b2", "Original")
	sb.RunCLIInDir(project, "install", filepath.Join(origin, "b2"), "-p").AssertSuccess(t)
	source := filepath.Join(project, ".skillshare", "skills")
	writeSkill(t, source, "x/b[2]", "b", "Local")
	sb.RunCLIInDir(project, "disable", "x", "-p").AssertSuccess(t)
	skill := filepath.Join(source, "b2", "SKILL.md")
	sb.WriteFile(skill, "local edit")

	sb.RunCLIInDir(project, "update", "b[2]", "--force", "-p").AssertExitCode(t, 1)
	if got := sb.ReadFile(skill); got != "local edit" {
		t.Errorf("update replaced the edits: %q", got)
	}
}

func TestUpdateProject_GlobLiteralRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	for _, name := range []string{"_b[2]", "_b2"} {
		testutil.RunGit(t, project, "init", "-q", filepath.Join(".skillshare", "skills", name))
	}
	result := sb.RunCLIInDir(project, "update", "_b[2]", "--dry-run", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "_b[2]")
	result.AssertOutputNotContains(t, "_b2")
}

func TestUpdateProject_GlobOverlap(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	writeSkill(t, sb.Root, "core-one", "core-one", "Original")
	src := filepath.Join(sb.Root, "core-one")
	sb.RunCLIInDir(project, "install", src, "-p").AssertSuccess(t)
	for _, selectors := range [][]string{
		{"core-one", "core-*", "*-one"},
		{"core-*", "*-one", "core-one"},
	} {
		args := append([]string{"update", "-p", "--dry-run"}, selectors...)
		result := sb.RunCLIInDir(project, args...)
		result.AssertSuccess(t)
		if got := strings.Count(result.Stdout, "would update"); got != 1 {
			t.Errorf("%v: expected one update, got %d: %s", selectors, got, result.Stdout)
		}
	}
}

func TestUpdateProject_GlobFollowedLink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	sb.WriteProjectConfig(project, "targets:\n  - claude\nfollow_source_links: true\n")
	checkout := filepath.Join(sb.Root, "checkout")
	testutil.RunGit(t, sb.Root, "init", "-q", checkout)
	sb.CreateSymlink(checkout, filepath.Join(project, ".skillshare", "skills", "_dev-tools"))
	result := sb.RunCLIInDir(project, "update", "_dev-*", "--dry-run", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "_dev-tools")
	result.AssertAnyOutputContains(t, "would run git pull")
}

func TestUpdateProject_GlobNoMatch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	result := sb.RunCLIInDir(project, "update", "missing-*", "-p", "--json")
	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, "missing-*: no skills match pattern")
}
