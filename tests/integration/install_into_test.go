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

func TestInstall_Into_DryRun(t *testing.T) {
	for _, scope := range []string{"-p", "-g"} {
		for _, format := range []string{"text", "json"} {
			t.Run(scope+"/"+format, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				setupGlobalConfig(sb)
				project := sb.SetupProjectDir("claude")
				source := sb.SourcePath
				if scope == "-p" {
					source = filepath.Join(project, ".skillshare", "skills")
				}
				for _, name := range []string{"notes", "draft"} {
					writeSkill(t, project, name, name, name)
				}
				args := []string{"install", "./notes", "--into", "draft/group", scope, "--dry-run"}
				if format == "json" {
					args = append(args, "--json")
				}
				sb.RunCLIInDir(project, args...).AssertSuccess(t)
				if _, err := os.Stat(filepath.Join(source, "draft")); !os.IsNotExist(err) {
					t.Errorf("expected draft to remain absent after preview, stat error = %v", err)
				}
				sb.RunCLIInDir(project, "install", "./draft", scope).AssertSuccess(t)

				refused := sb.RunCLIInDir(project, args...)
				refused.AssertFailure(t)
				refused.AssertAnyOutputContains(t, "dest_is_skill")
			})
		}
	}
}

func TestInstall_Into_DryRunTrackedAndConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	config := "targets:\n  - claude\nskills:\n  - name: demo\n    source: " + repo + "\n    group: configured/group\n"
	sb.WriteProjectConfig(project, config)

	sb.RunCLIInDir(project, "install", repo, "--track", "--into", "tracked/group", "-p", "--dry-run").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", "-p", "--dry-run").AssertSuccess(t)
	// A second skill from the same repo takes the grouped clone's path.
	sb.WriteProjectConfig(project, config+"  - name: other\n    source: "+strings.TrimSuffix(repo, "demo")+"other\n    group: configured/group\n")
	sb.RunCLIInDir(project, "install", "-p", "--dry-run").AssertSuccess(t)
	for _, group := range []string{"tracked", "configured"} {
		if _, err := os.Stat(filepath.Join(project, ".skillshare", "skills", group)); !os.IsNotExist(err) {
			t.Errorf("expected %s to remain absent after preview, stat error = %v", group, err)
		}
	}
}

func TestInstall_Into_DryRunLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	repo := "file://" + createMultiSkillGitRepo(t, sb, "batch", []string{"one", "two", "three"})
	sb.CreateSymlink(t.TempDir(), filepath.Join(sb.SourcePath, "alias"))
	for _, all := range [][]string{{"--all"}, nil} {
		refused := sb.RunCLI(append([]string{"install", repo, "--into", "alias/new", "-g", "--dry-run"}, all...)...)
		refused.AssertFailure(t)
		refused.AssertAnyOutputContains(t, "is a link")
	}

	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")
	writeSkill(t, sb.Root, "notes", "notes", "notes")
	sb.RunCLI("install", filepath.Join(sb.Root, "notes"), "--into", "alias", "-g", "--dry-run").AssertSuccess(t)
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
		"tracked": {repo("tracked", "one/SKILL.md"), "--track", "--kind", "agent"},
		"one":     {repo("one", "agents/a.md")},
		"many":    {repo("many", "agents/a.md", "agents/b.md")},
		"mixed":   {repo("mixed", "skills/x/SKILL.md", "skills/y/SKILL.md", "agents/a.md"), "--all"},
	} {
		t.Run(name, func(t *testing.T) {
			result := sb.RunCLI(append([]string{"install", "--into", "team", "-g", "--dry-run"}, args...)...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "not a directory")
		})
	}
}
