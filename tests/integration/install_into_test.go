//go:build !online

package integration

import (
	"os"
	"path/filepath"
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

func TestInstall_Into_SourceLink(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		t.Run(mode, func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			root := sb.SetupProjectDir("claude")
			diary := writeDiary(t, sb)
			sb.RunCLIInDir(root, "link", checkout, "--enable", mode).AssertSuccess(t)

			for _, dest := range []string{"_missing", "_dev-skills/_invalid"} {
				sb.RunCLIInDir(root, "install", diary, "--into", dest, mode).AssertFailure(t)
			}
			sb.RunCLIInDir(root, "install", diary, "--into", "_dev-skills", mode).AssertSuccess(t)
			if !sb.FileExists(filepath.Join(checkout, "diary", "SKILL.md")) {
				t.Fatal("missing diary in linked folder")
			}
		})
	}
}

func TestInstall_Into_CustomSourceLink(t *testing.T) {
	sb, checkout := linkSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	diary := writeDiary(t, sb)
	sb.RunCLI("link", checkout, "--name", " team.notes", "--enable").AssertSuccess(t)
	sb.RunCLI("install", diary, "--into", " team.notes/archive").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(checkout, "archive", "diary", "SKILL.md")) {
		t.Fatal("missing diary under custom link")
	}
}

func writeDiary(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	writeSkill(t, sb.Root, "diary", "diary", "Notes")
	return filepath.Join(sb.Root, "diary")
}

func TestInstallProject_Into_InvalidBeforeInit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, "fresh")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "install", writeDiary(t, sb), "--into", "_missing", "-p").AssertFailure(t)
	if sb.FileExists(filepath.Join(root, ".skillshare")) {
		t.Fatal("invalid --into initialized the project")
	}
}

func TestInstall_Into_SkillsLinkRejectsAgents(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		t.Run(mode, func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			root := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(root, "link", checkout, "--enable", mode).AssertSuccess(t)
			for _, name := range []string{"agents-only", "mixed", "tracked"} {
				repo := filepath.Join(sb.Home, name)
				cmd := []string{"install", "file://" + repo, "--into", "_dev-skills", mode}
				if name == "mixed" {
					writeSkill(t, repo, "skills/notes", "notes", "Notes")
					writeSkill(t, repo, "skills/other", "other", "Other")
				} else {
					cmd = append(cmd, "--kind", "agent")
				}
				sb.WriteFile(filepath.Join(repo, "agents", "tutor.md"), "# Tutor")
				if name == "tracked" {
					cmd = append(cmd, "--track")
				} else {
					cmd = append(cmd, "--yes")
				}
				initGitRepo(t, repo)
				if name == "mixed" {
					t.Run("optional", func(t *testing.T) {
						result := sb.RunCLIInDir(root, "install", "file://"+repo, "--into", "_dev-skills", "--dry-run", mode)
						result.AssertSuccess(t)
						result.AssertAnyOutputContains(t, "Would ask which skills")
					})
				}
				result := sb.RunCLIInDir(root, cmd...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "--into path segment")
				if sb.FileExists(filepath.Join(checkout, "notes")) {
					t.Fatal("skill installed before agent destination was refused")
				}
			}
		})
	}
}
