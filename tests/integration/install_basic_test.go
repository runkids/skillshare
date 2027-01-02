//go:build !online

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestInstall_LocalPath_CopiesToSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create a local skill directory to install from
	localSkillPath := filepath.Join(sb.Root, "external-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# External Skill"), 0644)

	result := sb.RunCLI("install", localSkillPath)

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Install ")
	result.AssertOutputContains(t, "external-skill")

	// Verify skill was copied to source
	installedPath := filepath.Join(sb.SourcePath, "external-skill", "SKILL.md")
	if !sb.FileExists(installedPath) {
		t.Error("skill should be installed to source directory")
	}

	// Verify metadata was created in centralized .metadata.json
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("failed to load metadata: %v", err)
	}
	if !store.Has("external-skill") {
		t.Error("metadata entry should be created for external-skill")
	}
}

func TestInstall_DotDirectory(t *testing.T) {
	for _, arg := range []string{".", ".."} {
		t.Run(arg, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

			skill := filepath.Join(sb.Root, "demo-skill")
			sb.WriteFile(filepath.Join(skill, "SKILL.md"), "# Demo")
			dir := skill
			if arg == ".." {
				dir = filepath.Join(skill, "child")
				if err := os.Mkdir(dir, 0755); err != nil {
					t.Fatal(err)
				}
			}

			sb.RunCLIInDir(dir, "install", arg, "--into", "ci-check").AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, "ci-check", "demo-skill", "SKILL.md")); got != "# Demo" {
				t.Fatalf("installed SKILL.md = %q, want original content", got)
			}
		})
	}
}

func TestInstall_CustomName_UsesName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create a local skill directory
	localSkillPath := filepath.Join(sb.Root, "original-name")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Skill"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--name", "custom-name")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "custom-name")

	// Verify skill was installed with custom name
	installedPath := filepath.Join(sb.SourcePath, "custom-name", "SKILL.md")
	if !sb.FileExists(installedPath) {
		t.Error("skill should be installed with custom name")
	}

	// Original name should not exist
	originalPath := filepath.Join(sb.SourcePath, "original-name")
	if sb.FileExists(originalPath) {
		t.Error("skill should not be installed with original name")
	}
}

func TestInstall_Force_Overwrites(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("existing-skill", map[string]string{"SKILL.md": "# Old Version"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	localSkillPath := filepath.Join(sb.Root, "existing-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# New Version"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--force")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Install ")

	content := sb.ReadFile(filepath.Join(sb.SourcePath, "existing-skill", "SKILL.md"))
	if !strings.Contains(content, "New Version") {
		t.Error("skill content should be updated")
	}
}

func TestInstall_Force_ByName_UsesMetadata(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	localSkillPath := filepath.Join(sb.Root, "local-source")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Version 1"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--name", "reinstall-skill")
	result.AssertSuccess(t)

	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Version 2"), 0644)

	result = sb.RunCLI("install", "reinstall-skill", "--force")
	result.AssertSuccess(t)

	content := sb.ReadFile(filepath.Join(sb.SourcePath, "reinstall-skill", "SKILL.md"))
	if !strings.Contains(content, "Version 2") {
		t.Error("skill should be reinstalled from stored source")
	}
}

func TestInstall_Update_ByName_ReinstallsNonGit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	localSkillPath := filepath.Join(sb.Root, "update-source")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Version 1"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--name", "update-skill")
	result.AssertSuccess(t)

	// Update source content
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Version 2"), 0644)

	// --update should reinstall for non-git sources
	result = sb.RunCLI("install", "update-skill", "--update")
	result.AssertSuccess(t)

	// Verify updated content
	content := sb.ReadFile(filepath.Join(sb.SourcePath, "update-skill", "SKILL.md"))
	if !strings.Contains(content, "Version 2") {
		t.Error("skill should be reinstalled with updated content")
	}
}

func TestInstall_Update_ByName_GitPull(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	gitRepoPath := filepath.Join(sb.Root, "git-skill")
	os.MkdirAll(gitRepoPath, 0755)
	sb.WriteFile(filepath.Join(gitRepoPath, "SKILL.md"), "# Version 1")

	initGitRepo(t, gitRepoPath)

	source, err := install.ParseSource("file://" + gitRepoPath)
	if err != nil {
		t.Fatalf("failed to parse source: %v", err)
	}

	result, err := install.Install(source, filepath.Join(sb.SourcePath, "git-skill"), install.InstallOptions{Force: true})
	if err != nil {
		t.Fatalf("failed to install from git source: %v", err)
	}
	if result.Action != "cloned" {
		t.Fatalf("expected install action cloned, got %s", result.Action)
	}

	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("failed to load metadata: %v", err)
	}
	entry := store.Get("git-skill")
	if entry == nil {
		t.Fatalf("expected metadata entry for git-skill")
	}
	if !strings.Contains(entry.Source, "file://") {
		t.Fatalf("expected metadata source to use file:// clone URL, got %q", entry.Source)
	}

	content := sb.ReadFile(filepath.Join(sb.SourcePath, "git-skill", "SKILL.md"))
	if !strings.Contains(content, "Version 1") {
		t.Fatalf("expected installed skill to contain Version 1")
	}

	sb.WriteFile(filepath.Join(gitRepoPath, "SKILL.md"), "# Version 2")

	cmd := exec.Command("git", "add", ".")
	cmd.Dir = gitRepoPath
	cmd.Run()

	cmd = exec.Command("git", "commit", "-m", "Update skill")
	cmd.Dir = gitRepoPath
	cmd.Run()

	updateResult := sb.RunCLI("install", "git-skill", "--update")
	updateResult.AssertSuccess(t)
	updateResult.AssertAnyOutputContains(t, "✓ Install ")

	store, err = install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("failed to reload metadata: %v", err)
	}
	entry = store.Get("git-skill")
	if entry == nil || !strings.Contains(entry.Source, "file://") {
		t.Fatalf("expected metadata source to use file:// clone URL after update")
	}

	content = sb.ReadFile(filepath.Join(sb.SourcePath, "git-skill", "SKILL.md"))
	if !strings.Contains(content, "Version 2") {
		t.Fatalf("skill should be updated via git pull")
	}
}

func TestInstall_Update_ByName_NotInstalled_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("install", "missing-skill", "--update")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid source")
}

func TestInstall_DryRun_NoChanges(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create local skill to install
	localSkillPath := filepath.Join(sb.Root, "dry-run-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Dry Run"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--dry-run")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Install", "dry-run-skill")
	result.AssertOutputContains(t, "Dry run — nothing was written")

	// Verify skill was NOT installed
	installedPath := filepath.Join(sb.SourcePath, "dry-run-skill")
	if sb.FileExists(installedPath) {
		t.Error("skill should not be installed in dry-run mode")
	}
}

func TestInstall_DryRun_OmitsEmptyAuditSection(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	localSkillPath := filepath.Join(sb.Root, "dry-run-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Dry Run"), 0644)

	result := sb.RunCLI("install", localSkillPath, "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Audit Findings")
}

func TestInstall_InvalidName_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create local skill
	localSkillPath := filepath.Join(sb.Root, "valid-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Skill"), 0644)

	// Try to install with invalid name (starts with -)
	result := sb.RunCLI("install", localSkillPath, "--name", "-invalid")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid skill name")
}

func TestInstall_SourceNotExist_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("install", "/nonexistent/path/to/skill")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "does not exist")
}

// A mistyped local path must fail in both modes and leave nothing in the
// source, which the next push uploads (#1790).
func TestInstall_LocalFolderWithoutSkill_WritesNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := sb.SetupProjectDir("claude")

	notes := filepath.Join(t.TempDir(), "notes")
	sb.WriteFile(filepath.Join(notes, "diary.md"), "made up")

	for mode, source := range map[string]string{
		"-g": sb.SourcePath,
		"-p": filepath.Join(project, ".skillshare", "skills"),
	} {
		result := sb.RunCLIInDir(project, "install", notes, mode, "--json")
		result.AssertFailure(t)
		result.AssertOutputContains(t, "no skill found in ")
		if _, err := os.Stat(filepath.Join(source, "notes")); !os.IsNotExist(err) {
			t.Errorf("install %s left the folder in the source: %v", mode, err)
		}
	}
}

func TestInstall_Help_ShowsUsage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("install", "--help")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Usage  skillshare")
	result.AssertOutputContains(t, "--force")
	result.AssertOutputContains(t, "--dry-run")
	result.AssertOutputContains(t, "--name")
}

func TestInstallProject_RebuildsAMissingSkillsListFromMetadata(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source := filepath.Join(sb.Root, "team-skill")
	sb.WriteFile(filepath.Join(source, "SKILL.md"), "---\nname: sub\n---\n# sub")

	project := sb.SetupProjectDir("claude")
	skills := filepath.Join(project, ".skillshare", "skills")
	writeMetaEntry(t, filepath.Join(skills, "sub"), &install.MetadataEntry{
		Source: source,
		Type:   "local",
	})
	// An absolute path is this machine's folder, not a remote skill.
	plainLocal := sb.RunCLIInDir(project, "install", "-p")
	plainLocal.AssertSuccess(t)
	plainLocal.AssertAnyOutputContains(t, "No remote skills defined")

	repo := filepath.Join(sb.Root, "remote")
	sb.WriteFile(filepath.Join(repo, "sub", "SKILL.md"), "---\nname: sub\n---\n# sub")
	initGitRepo(t, repo)
	remote := "file://" + repo + "//sub"
	writeMetaEntry(t, filepath.Join(skills, "sub"), &install.MetadataEntry{
		Source: remote,
		Type:   "git",
		Group:  "team",
	})
	configPath := filepath.Join(project, ".skillshare", "config.yaml")
	before := sb.ReadFile(configPath)
	preview := sb.RunCLIInDir(project, "install", "-p", "--dry-run")
	preview.AssertSuccess(t)
	if sb.ReadFile(configPath) != before {
		t.Fatal("--dry-run changed config.yaml")
	}
	frozen := sb.RunCLIInDir(project, "install", "-p", "--frozen")
	frozen.AssertFailure(t)
	frozen.AssertAnyOutputContains(t, "config.yaml has no skills list, but .metadata.json names 1 remote skill")
	if sb.ReadFile(configPath) != before {
		t.Fatal("--frozen wrote the skills list into config.yaml")
	}

	plain := sb.RunCLIInDir(project, "install", "-p")
	plain.AssertSuccess(t)
	plain.AssertAnyOutputContains(t, "config.yaml has no skills list, but .metadata.json names 1 remote skill")
	if cfg := sb.ReadFile(configPath); !strings.Contains(cfg, remote) {
		t.Fatalf("config.yaml was not rebuilt:\n%s", cfg)
	}
	sb.ReadFile(filepath.Join(skills, "team", "sub", "SKILL.md"))
}

func TestInstall_NoArgs_InstallsFromConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("install")

	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No remote skills defined")
}

func TestInstall_RelativeLocalPath_RecordsAbsoluteSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	parent := filepath.Join(sb.Root, "apps")
	sb.WriteFile(filepath.Join(parent, "rel-skill", "SKILL.md"), "---\nname: rel-skill\n---\n# v1")
	sb.RunCLIInDir(parent, "install", "./rel-skill").AssertSuccess(t)

	sb.WriteFile(filepath.Join(parent, "rel-skill", "SKILL.md"), "---\nname: rel-skill\n---\n# v2")
	sb.RunCLIInDir(sb.Root, "update", "rel-skill").AssertSuccess(t)

	if got := sb.ReadFile(filepath.Join(sb.SourcePath, "rel-skill", "SKILL.md")); !strings.Contains(got, "# v2") {
		t.Errorf("update from another directory did not re-copy the source, got:\n%s", got)
	}
}

func TestInstall_LocalGitRepo_ClonesSuccessfully(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create a local git repository to test git clone
	gitRepoPath := filepath.Join(sb.Root, "git-skill-repo")
	os.MkdirAll(gitRepoPath, 0755)
	os.WriteFile(filepath.Join(gitRepoPath, "SKILL.md"), []byte("# Git Skill"), 0644)

	initGitRepo(t, gitRepoPath)

	// Install from local git repo path (should detect it's a local path, not git URL)
	result := sb.RunCLI("install", gitRepoPath)

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Install ")

	// Verify skill was installed (should have copied, not cloned since it's a local path)
	installedPath := filepath.Join(sb.SourcePath, "git-skill-repo", "SKILL.md")
	if !sb.FileExists(installedPath) {
		t.Error("skill should be installed from local git repo")
	}
}

func TestInstall_MetadataContainsSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create local skill to install
	localSkillPath := filepath.Join(sb.Root, "meta-test-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Meta Test"), 0644)

	result := sb.RunCLI("install", localSkillPath)
	result.AssertSuccess(t)

	// Read and verify metadata from centralized .metadata.json
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("failed to load metadata: %v", err)
	}
	entry := store.Get("meta-test-skill")
	if entry == nil {
		t.Fatal("metadata entry should exist for meta-test-skill")
	}
	if entry.Type != "local" {
		t.Errorf("metadata type should be 'local', got %q", entry.Type)
	}
	if !strings.Contains(entry.Source, "meta-test-skill") {
		t.Error("metadata should contain source path")
	}
	if entry.InstalledAt.IsZero() {
		t.Error("metadata should contain installed_at timestamp")
	}
}
