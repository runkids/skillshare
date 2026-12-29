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

func TestGitignoreProject_InstallAddsEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sourceSkill := filepath.Join(projectRoot, "vendor", "ext")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", "./vendor/ext", "-p").AssertSuccess(t)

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

	sourceSkill := filepath.Join(projectRoot, "vendor", "ext2")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext2\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", "./vendor/ext2", "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "*.tmp") {
		t.Error("user entries should be preserved")
	}
	if !strings.Contains(gitignore, "skills/ext2/") {
		t.Error("new entry should be added")
	}
}

// A teammate has neither the folder a skill was installed from nor, with a
// local config, the config that lists it, so its files must reach Git.
func TestGitignoreProject_TeammateGetsInstalledSkill(t *testing.T) {
	for name, extra := range map[string][]string{
		"folder of this machine": nil,
		"local config":           {"--config", "local"},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			project := filepath.Join(sb.Root, "project")
			sb.WriteFile(filepath.Join(sb.Root, "ext", "SKILL.md"), "---\nname: ext\n---\n# E")
			sb.WriteFile(filepath.Join(project, "README.md"), "# P")
			sb.RunCLIInDir(project, append([]string{"init", "-p", "--targets", "claude"}, extra...)...).AssertSuccess(t)

			result := sb.RunCLIInDir(project, "install", filepath.Join(sb.Root, "ext"), "-p")
			result.AssertSuccess(t)
			result.AssertOutputContains(t, "commit .skillshare/skills/ext")

			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
				cmd := exec.Command("git", args...)
				cmd.Dir = project
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			cmd := exec.Command("git", "ls-files", ".skillshare/skills")
			cmd.Dir = project
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(string(out)); got != ".skillshare/skills/ext/SKILL.md" {
				t.Errorf("files teammates get = %q", got)
			}
		})
	}
}
