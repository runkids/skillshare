//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestInstall_Into_Local(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    path: ` + targetPath + `
`)

	// Create a local skill to install
	localSkill := filepath.Join(sb.Root, "pdf-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# PDF Skill"), 0644)

	// Install with --into frontend
	result := sb.RunCLI("install", localSkill, "--into", "frontend")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Into")
	result.AssertOutputContains(t, "frontend")

	// Verify skill was installed into subdirectory
	if !sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "pdf-skill", "SKILL.md")) {
		t.Error("skill should be installed to source/frontend/pdf-skill/")
	}

	// Sync and verify flat name
	syncResult := sb.RunCLI("sync")
	syncResult.AssertSuccess(t)

	expectedLink := filepath.Join(targetPath, "frontend__pdf-skill")
	if !sb.IsSymlink(expectedLink) {
		t.Errorf("expected symlink %s to exist", expectedLink)
	}
}

func TestInstall_Into_DryRunConfigGroups(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	for _, group := range []string{"single", "grouped"} {
		t.Run(group, func(t *testing.T) {
			config := "targets:\n  - claude\nskills:\n  - name: demo\n    source: " + repo + "\n    group: " + group + "/group\n"
			if group == "grouped" {
				config += "  - name: other\n    source: " + strings.TrimSuffix(repo, "demo") + "other\n    group: grouped/group\n"
			}
			sb.WriteProjectConfig(project, config)
			sb.RunCLIInDir(project, "install", "-p", "--dry-run").AssertSuccess(t)
			if _, err := os.Stat(filepath.Join(project, ".skillshare", "skills", group)); !os.IsNotExist(err) {
				t.Errorf("expected %s to remain absent after preview, stat error = %v", group, err)
			}
		})
	}
}

func TestInstall_Into_DryRunRefusesConfigLink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.CreateSymlink(t.TempDir(), filepath.Join(project, ".skillshare", "skills", "team"))
	config := "targets:\n  - claude\nskills:\n  - name: demo\n    source: " + repo + "\n    group: team\n"
	for _, mode := range []string{"single", "grouped"} {
		t.Run(mode, func(t *testing.T) {
			sb.WriteProjectConfig(project, config)
			result := sb.RunCLIInDir(project, "install", "-p", "--dry-run")
			result.AssertAnyOutputContains(t, "is a link")
		})
		config += "  - name: other\n    source: " + strings.TrimSuffix(repo, "demo") + "other\n"
	}
}

func TestInstall_Into_DryRunRefusesAgentFile(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "agents", "team"), "file")
	repo := func(name string, files ...string) string {
		dir := filepath.Join(sb.Root, name)
		for _, file := range files {
			sb.WriteFile(filepath.Join(dir, file), "# "+name)
		}
		initGitRepo(t, dir)
		return "file://" + dir
	}
	for name, args := range map[string][]string{
		"one":   {repo("one", "agents/a.md")},
		"many":  {repo("many", "agents/a.md", "agents/b.md")},
		"mixed": {repo("mixed", "skills/x/SKILL.md", "agents/a.md"), "--all"},
	} {
		t.Run(name, func(t *testing.T) {
			result := sb.RunCLI(append([]string{"install", "--into", "team", "-g", "--dry-run"}, args...)...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "not a directory")
		})
	}
}

func TestInstall_Into_MultiLevel(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create a local skill
	localSkill := filepath.Join(sb.Root, "ui-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# UI Skill"), 0644)

	// Install with multi-level --into
	result := sb.RunCLI("install", localSkill, "--into", "frontend/vue")
	result.AssertSuccess(t)

	// Verify nested directory was created
	if !sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "vue", "ui-skill", "SKILL.md")) {
		t.Error("skill should be installed to source/frontend/vue/ui-skill/")
	}
}

func TestInstall_Into_TrailingSlash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	localA := filepath.Join(sb.Root, "skill-a")
	os.MkdirAll(localA, 0755)
	os.WriteFile(filepath.Join(localA, "SKILL.md"), []byte("---\nname: skill-a\n---\n# Skill A"), 0644)

	result := sb.RunCLI("install", localA, "--into", "fe/")
	result.AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "fe", "skill-a", "SKILL.md")) {
		t.Error("skill should be installed to source/fe/skill-a/")
	}

	localB := filepath.Join(sb.Root, "skill-b")
	os.MkdirAll(localB, 0755)
	os.WriteFile(filepath.Join(localB, "SKILL.md"), []byte("---\nname: skill-b\n---\n# Skill B"), 0644)

	result = sb.RunCLI("install", localB, "--into", "fe/ui/")
	result.AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "fe", "ui", "skill-b", "SKILL.md")) {
		t.Error("skill should be installed to source/fe/ui/skill-b/")
	}

	// Root slash must still be rejected as absolute rather than stripped to empty.
	result = sb.RunCLI("install", localA, "--into", "/")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "must be relative")
}

func TestInstall_Into_Validation(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	localSkill := filepath.Join(sb.Root, "test-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# Test"), 0644)

	// Test absolute path rejection
	result := sb.RunCLI("install", localSkill, "--into", "/absolute/path")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "must be relative")

	// Test path traversal rejection
	result = sb.RunCLI("install", localSkill, "--into", "../escape")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid segment")

	// Test dot rejection
	result = sb.RunCLI("install", localSkill, "--into", ".")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid segment")

	// Test empty segment rejection (double slash)
	result = sb.RunCLI("install", localSkill, "--into", "a//b")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid segment")
}

func TestInstallProject_Into(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create a source skill to install
	sourceSkill := filepath.Join(sb.Root, "my-skill")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: my-skill\n---\n# My Skill"), 0644)

	// Install with --into in project mode
	result := sb.RunCLIInDir(projectRoot, "install", sourceSkill, "--into", "tools", "-p")
	result.AssertSuccess(t)

	// Verify skill was installed into the subdirectory
	skillPath := filepath.Join(projectRoot, ".skillshare", "skills", "tools", "my-skill", "SKILL.md")
	if !sb.FileExists(skillPath) {
		t.Error("skill should be installed to .skillshare/skills/tools/my-skill/")
	}

	// Verify .gitignore exists (created during init)
	gitignorePath := filepath.Join(projectRoot, ".skillshare", ".gitignore")
	if !sb.FileExists(gitignorePath) {
		t.Fatal(".skillshare/.gitignore should exist")
	}
}

func TestInstallProject_Into_NoSource_Rejected(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// --into without source should fail
	result := sb.RunCLIInDir(projectRoot, "install", "--into", "tools", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "require a source argument")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsSubstring(s, sub))
}

func containsSubstring(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestInstall_Into_ForceHint(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLIInDir(sb.Root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	team := filepath.Join(sb.Root, ".skillshare", "skills", "team")
	writeSkill(t, sb.Root, "notes", "notes", "incoming")
	writeSkill(t, team, "notes", "notes", "sibling")
	writeSkill(t, team, "drafts", "drafts", "old")
	notes := filepath.Join(team, "notes", "SKILL.md")
	sibling := sb.ReadFile(notes)
	incoming := sb.ReadFile(filepath.Join(sb.Root, "notes", "SKILL.md"))
	args := []string{"install", "./notes", "-p", "--name", "drafts", "--into", "team", "--json"}
	result := sb.RunCLIInDir(sb.Root, args...)
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already exists. To overwrite, run the same install again with --force")
	sb.RunCLIInDir(sb.Root, append(args, "--force")...).AssertSuccess(t)
	if sb.ReadFile(filepath.Join(team, "drafts", "SKILL.md")) != incoming || sb.ReadFile(notes) != sibling {
		t.Error("retry should replace only team/drafts")
	}
}

func TestInstall_TrackAgentForce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\n")
	repo := filepath.Join(sb.Home, "mixed")
	writeSkill(t, repo, "notes", "notes", "incoming")
	sb.WriteFile(filepath.Join(repo, "reviewer.md"), "# Reviewer")
	initGitRepo(t, repo)
	agent := filepath.Join(filepath.Dir(sb.SourcePath), "agents", "_drafts", "reviewer.md")
	sb.WriteFile(agent, "old")
	writeSkill(t, sb.SourcePath, "_drafts", "drafts", "sibling")
	skill := filepath.Join(sb.SourcePath, "_drafts", "SKILL.md")
	sibling := sb.ReadFile(skill)
	args := []string{"install", "file://" + repo, "--track", "--kind", "agent", "--name", "drafts"}
	result := sb.RunCLI(args...)
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "tracked repo '_drafts' already exists. To overwrite, run the same install again with --force")
	result.AssertOutputNotContains(t, "-s <name>")
	sb.RunCLI(append(args, "--force")...).AssertSuccess(t)
	if sb.ReadFile(agent) != "# Reviewer" || sb.ReadFile(skill) != sibling {
		t.Error("retry should replace only the tracked agent repo")
	}

	other := filepath.Join(sb.Home, "other")
	sb.WriteFile(filepath.Join(other, "reviewer.md"), "# Other")
	initGitRepo(t, other)
	args[1] = "file://" + other
	result = sb.RunCLI(args...)
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already exists (installed from")
	result.AssertAnyOutputContains(t, "run the same install again with --force")
}

func TestInstall_Into_DryRunDoesNotCreateGroup(t *testing.T) {
	for _, scope := range []string{"-p", "-g"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SourcePath
			if scope == "-p" {
				sb.RunCLIInDir(sb.Root, "init", "-p", "--targets", "claude").AssertSuccess(t)
				root = filepath.Join(sb.Root, ".skillshare", "skills")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}
			writeSkill(t, sb.Root, "notes", "notes", "incoming")
			writeSkill(t, sb.Root, "draft", "draft", "draft")
			args := []string{"install", "./notes", scope, "--into", "draft/group", "--dry-run"}
			for _, preview := range [][]string{args, append(args, "--json")} {
				sb.RunCLIInDir(sb.Root, preview...).AssertSuccess(t)
				if _, err := os.Lstat(filepath.Join(root, "draft")); !os.IsNotExist(err) {
					t.Fatalf("preview %v left a group or could not check it: %v", preview, err)
				}
			}
			sb.RunCLIInDir(sb.Root, "install", "./draft", scope).AssertSuccess(t)
			result := sb.RunCLIInDir(sb.Root, args...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "dest_is_skill")
		})
	}
}

func TestInstall_Into_DryRunRespectsSourceLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	cfg := "source: " + sb.SourcePath + "\ntargets: {}\n"
	sb.WriteConfig(cfg)
	writeSkill(t, sb.Root, "notes", "notes", "incoming")
	linked := t.TempDir()
	if err := os.Symlink(linked, filepath.Join(sb.SourcePath, "team")); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	args := []string{"install", "./notes", "-g", "--into", "team", "--dry-run"}
	sb.RunCLIInDir(sb.Root, args...).AssertFailure(t)
	sb.WriteConfig(cfg + "follow_source_links: true\n")
	sb.RunCLIInDir(sb.Root, args...).AssertSuccess(t)
	sb.RunCLIInDir(sb.Root, "install", "./notes", "-g", "--into", "team/new", "--dry-run").AssertSuccess(t)
	if entries, err := os.ReadDir(linked); err != nil || len(entries) != 0 {
		t.Fatalf("preview should leave linked folder empty, got %v, %v", entries, err)
	}
}

func TestInstall_Into_TrackedDryRunDoesNotCreateGroup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	repo := filepath.Join(sb.Root, "repo")
	writeSkill(t, repo, "notes", "notes", "incoming")
	initGitRepo(t, repo)
	sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "agents", "LICENSE"), "local")
	sb.RunCLI("install", repo, "--track", "--kind", "agent", "--into", "LICENSE", "--dry-run").AssertFailure(t)
	sb.RunCLI("install", repo, "--track", "--into", "draft/group", "--dry-run").AssertSuccess(t)
	if _, err := os.Lstat(filepath.Join(sb.SourcePath, "draft")); !os.IsNotExist(err) {
		t.Fatalf("tracked preview left a group or could not check it: %v", err)
	}
}
