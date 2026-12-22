//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestGitignoreProject_InstallAddsEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sourceSkill := filepath.Join(sb.Root, "ext")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", sourceSkill, "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "skills/ext/") {
		t.Errorf("gitignore should contain skills/ext/, got:\n%s", gitignore)
	}
	if !strings.Contains(gitignore, "BEGIN SKILLSHARE MANAGED") {
		t.Error("gitignore should contain marker block")
	}
}

func TestGitignoreProject_UninstallRemovesEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create remote skill with meta in centralized store
	sb.CreateProjectSkill(projectRoot, "removable", map[string]string{
		"SKILL.md": "# Removable",
	})
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	metaStore := `{"version":1,"entries":{"removable":{"source":"org/removable","type":"github"}}}`
	os.WriteFile(filepath.Join(skillsDir, install.MetadataFileName), []byte(metaStore), 0644)

	// Write gitignore with the entry
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"),
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\nskills/removable/\n# END SKILLSHARE MANAGED\n")

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: removable
    source: org/removable
`)

	sb.RunCLIInDir(projectRoot, "uninstall", "removable", "--force", "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if strings.Contains(gitignore, "skills/removable/") {
		t.Errorf("gitignore should not contain removed entry, got:\n%s", gitignore)
	}
}

func TestGitignoreProject_PreservesUserEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Write gitignore with user entries
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"),
		"# my custom rule\n*.tmp\n")

	sourceSkill := filepath.Join(sb.Root, "ext2")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext2\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", sourceSkill, "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "*.tmp") {
		t.Error("user entries should be preserved")
	}
	if !strings.Contains(gitignore, "skills/ext2/") {
		t.Error("new entry should be added")
	}
}

func TestGitignoreProject_PluginInstallOrder(t *testing.T) {
	for _, order := range []string{"unpack-first", "diary-first"} {
		t.Run(order, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			testutil.RunGit(t, root, "init", "-q")
			sb.WriteFile(filepath.Join(root, "pack/plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"papers","version":"1.0.0","description":"Write notes"}`)
			for _, dir := range []string{"pack/skills/notes", "diary"} {
				sb.WriteFile(filepath.Join(root, dir, "SKILL.md"), "---\nname: "+filepath.Base(dir)+"\ndescription: Notes\n---\nOriginal\n")
			}
			run := func(args ...string) {
				t.Helper()
				sb.RunCLIInDir(root, append(args, "-p", "--json")...).AssertSuccess(t)
			}
			check := func(want string) {
				t.Helper()
				if got := testutil.RunGit(t, root, "status", "--porcelain", "--untracked-files=all", "--", ".skillshare/skills"); got != want {
					t.Errorf("git status = %q, want %q", got, want)
				}
			}
			if order == "diary-first" {
				run("install", "./diary")
				run("sync")
			}
			run("plugin", "unpack", "./pack", "--all-skills", "--no-mcp", "--into", "tools")
			check("")
			run("sync")
			if order == "unpack-first" {
				run("install", "./diary")
				run("sync")
			}
			check("")
			const notes = ".skillshare/skills/tools/notes/SKILL.md"
			sb.WriteFile(filepath.Join(root, notes), "---\nname: notes\ndescription: Notes\n---\nMine\n")
			run("plugin", "remove", "papers")
			check("?? " + notes)
			run("install", "./diary", "--force")
			check("?? " + notes)
			cfg, err := config.LoadProject(root)
			if err != nil {
				t.Fatal(err)
			}
			for _, skill := range cfg.Skills {
				if skill.FullName() == "tools/notes" {
					t.Errorf("released skill still declared: %+v", skill)
				}
			}
		})
	}
}
