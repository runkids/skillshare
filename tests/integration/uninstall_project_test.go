//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
	"skillshare/internal/trash"
)

func TestUninstallProject_RemovesSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "to-remove", map[string]string{
		"SKILL.md": "# Remove Me",
	})

	result := sb.RunCLIInDirWithInput(projectRoot, "y\n", "uninstall", "to-remove", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Uninstall to-remove")

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "to-remove")) {
		t.Error("skill directory should be removed")
	}
}

func TestUninstallProject_Force_SkipsConfirmation(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "bye", map[string]string{
		"SKILL.md": "# Bye",
	})

	result := sb.RunCLIInDir(projectRoot, "uninstall", "bye", "--force", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Uninstall bye")
}

func TestUninstallProject_NotFound_Error(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "uninstall", "nonexistent", "--force", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestUninstallProject_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "keep", map[string]string{
		"SKILL.md": "# Keep",
	})

	result := sb.RunCLIInDir(projectRoot, "uninstall", "keep", "--dry-run", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run — nothing was written")

	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "keep")) {
		t.Error("dry-run should not remove skill")
	}
}

func TestUninstallProject_MultipleSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sb.CreateProjectSkill(projectRoot, "skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateProjectSkill(projectRoot, "skill-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
`)
	os.WriteFile(filepath.Join(projectRoot, ".skillshare", "registry.yaml"), []byte(`skills:
  - name: skill-a
    source: local
  - name: skill-b
    source: local
`), 0644)

	result := sb.RunCLIInDir(projectRoot, "uninstall", "skill-a", "skill-b", "--force", "-p")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "skill-a")) {
		t.Error("skill-a should be removed")
	}
	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "skill-b")) {
		t.Error("skill-b should be removed")
	}

	store, err := install.LoadMetadata(filepath.Join(projectRoot, ".skillshare", "skills"))
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store.Has("skill-a") || store.Has("skill-b") {
		t.Error("metadata should not contain removed skills")
	}
}

func TestUninstallProject_Group(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sb.CreateProjectSkill(projectRoot, "frontend/hooks", map[string]string{"SKILL.md": "# Hooks"})
	sb.CreateProjectSkill(projectRoot, "frontend/styles", map[string]string{"SKILL.md": "# Styles"})
	sb.CreateProjectSkill(projectRoot, "backend/api", map[string]string{"SKILL.md": "# API"})

	result := sb.RunCLIInDir(projectRoot, "uninstall", "--group", "frontend", "--force", "-p")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "frontend", "hooks")) {
		t.Error("frontend/hooks should be removed")
	}
	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "frontend", "styles")) {
		t.Error("frontend/styles should be removed")
	}
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "backend", "api")) {
		t.Error("backend/api should NOT be removed")
	}
}

func TestUninstallProject_TrackedRepo_GitStatusErrorBlocksUninstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	repoDir := sb.CreateProjectSkill(projectRoot, "_broken-repo", map[string]string{
		"SKILL.md": "# Broken Repo",
	})

	// Mark as tracked for uninstall resolution, but keep it invalid so `git status` fails.
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0755); err != nil {
		t.Fatalf("failed to create fake .git dir: %v", err)
	}

	result := sb.RunCLIInDirWithInput(projectRoot, "y\n", "uninstall", "broken-repo", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "failed to check git status")

	if !sb.FileExists(repoDir) {
		t.Error("tracked repo must stay in place when git status cannot be read")
	}
}

// TestUninstallProject_GroupDir_RemovesConfigEntries verifies that uninstalling
// a group directory removes all member skills from the project config.yaml.
func TestUninstallProject_GroupDir_RemovesConfigEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sb.CreateProjectSkill(projectRoot, "mygroup/skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateProjectSkill(projectRoot, "mygroup/skill-b", map[string]string{"SKILL.md": "# B"})
	sb.CreateProjectSkill(projectRoot, "other/skill-c", map[string]string{"SKILL.md": "# C"})

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: skill-a
    source: github.com/org/repo/skill-a
    group: mygroup
  - name: skill-b
    source: github.com/org/repo/skill-b
    group: mygroup
  - name: skill-c
    source: github.com/org/repo/skill-c
    group: other
`)
	// Write metadata directly
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	store := install.NewMetadataStore()
	store.Set("skill-a", &install.MetadataEntry{Source: "github.com/org/repo/skill-a", Group: "mygroup"})
	store.Set("skill-b", &install.MetadataEntry{Source: "github.com/org/repo/skill-b", Group: "mygroup"})
	store.Set("skill-c", &install.MetadataEntry{Source: "github.com/org/repo/skill-c", Group: "other"})
	store.Save(skillsDir)

	result := sb.RunCLIInDir(projectRoot, "uninstall", "mygroup", "--force", "-p")
	result.AssertSuccess(t)

	// Group directory should be removed from disk
	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "mygroup")) {
		t.Error("mygroup directory should be removed")
	}

	// Metadata should no longer contain mygroup skills
	store2, err := install.LoadMetadata(skillsDir)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store2.Has("skill-a") {
		t.Error("metadata should not contain skill-a after group uninstall")
	}
	if store2.Has("skill-b") {
		t.Error("metadata should not contain skill-b after group uninstall")
	}
	if !store2.Has("skill-c") {
		t.Error("metadata should still contain skill-c from other group")
	}

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if strings.Contains(cfg, "skill-a") || strings.Contains(cfg, "skill-b") || !strings.Contains(cfg, "skill-c") {
		t.Errorf("config.yaml should keep only skill-c:\n%s", cfg)
	}
}

func TestUninstallProject_GroupDirWithTrailingSlash_RemovesConfigEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sb.CreateProjectSkill(projectRoot, "security/scan", map[string]string{"SKILL.md": "# Scan"})
	sb.CreateProjectSkill(projectRoot, "security/hardening", map[string]string{"SKILL.md": "# Hardening"})
	sb.CreateProjectSkill(projectRoot, "other/keep", map[string]string{"SKILL.md": "# Keep"})

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
`)
	// Write metadata directly to .metadata.json
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	store := install.NewMetadataStore()
	store.Set("scan", &install.MetadataEntry{Source: "github.com/org/repo/scan", Group: "security"})
	store.Set("hardening", &install.MetadataEntry{Source: "github.com/org/repo/hardening", Group: "security"})
	store.Set("keep", &install.MetadataEntry{Source: "github.com/org/repo/keep", Group: "other"})
	store.Save(skillsDir)

	result := sb.RunCLIInDir(projectRoot, "uninstall", "security/", "--force", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Uninstall security")

	store, err := install.LoadMetadata(filepath.Join(projectRoot, ".skillshare", "skills"))
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store.Has("scan") {
		t.Error("metadata should not contain scan after security/ uninstall")
	}
	if store.Has("hardening") {
		t.Error("metadata should not contain hardening after security/ uninstall")
	}
	if !store.Has("keep") {
		t.Error("metadata should still contain keep from other group")
	}
}

func TestUninstallProject_GroupInstalledFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	writeUninstallPack(t, root)
	sb.RunCLIInDir(root, "install", "./pack", "--into", "team", "-p").AssertSuccess(t)
	result := sb.RunCLIInDir(root, "uninstall", "--group", "team", "-p", "-f", "--json")
	result.AssertSuccess(t)
	var body struct{ Removed []string }
	if err := json.Unmarshal([]byte(result.Stdout), &body); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(body.Removed, []string{"team/pack"}) {
		t.Errorf("removed %v", body.Removed)
	}
	cfg := sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
	if strings.Contains(cfg, "pack") {
		t.Errorf("pack still declared: %s", cfg)
	}
	assertUninstallPackRecord(t, filepath.Join(root, ".skillshare", "skills"), false)
}

func TestUninstallProject_GroupInstalledFolderOverlap(t *testing.T) {
	for _, args := range [][]string{
		{"--group", "team", "--group", "team/pack/web"},
		{"--group", "team/pack/web", "--group", "team"},
		{"--group", "team", "--group", "team/pack"},
		{"team/pack/alpha", "--group", "team"},
		{"team/pack", "team/pack/alpha", "--group", "team"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			writeUninstallPack(t, root)
			writeSkill(t, root, filepath.Join("pack", "web", "gamma"), "gamma", "Original.")
			sb.RunCLIInDir(root, "install", "./pack", "--into", "team", "-p").AssertSuccess(t)

			result := sb.RunCLIInDir(root, append([]string{"uninstall", "-p", "-f", "--json"}, args...)...)
			result.AssertSuccess(t)
			var body struct{ Removed, Failed []string }
			if err := json.Unmarshal([]byte(result.Stdout), &body); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(body.Removed, []string{"team/pack"}) || len(body.Failed) != 0 {
				t.Errorf("removed %v, failed %v", body.Removed, body.Failed)
			}
			if entries := trash.List(trash.ProjectTrashDir(root)); len(entries) != 1 || entries[0].Name != "team/pack" {
				t.Errorf("trash: %v", entries)
			}
			logs, err := oplog.Read(config.ProjectConfigPath(root), oplog.OpsFile, 1)
			if err != nil || len(logs) != 1 || logs[0].Status != "ok" {
				t.Errorf("log: %v, %v", logs, err)
			}
		})
	}
}

func TestUninstallProject_GroupInstalledFolderOverlapLogsSkippedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	writeUninstallPack(t, root)
	for _, name := range []string{"gamma", "delta"} {
		writeSkill(t, root, filepath.Join("pack", "web", name), name, "Original.")
	}
	sb.RunCLIInDir(root, "install", "./pack", "--into", "team", "-p").AssertSuccess(t)
	repo := filepath.Join(root, ".skillshare", "skills", "_dirty")
	writeSkill(t, filepath.Dir(repo), "_dirty", "dirty", "Original.")
	initGitRepo(t, repo)
	sb.WriteFile(filepath.Join(repo, "uncommitted.txt"), "dirty")

	sb.RunCLIInDir(root, "uninstall", "_dirty", "--group", "team", "--group", "team/pack/web", "-p", "--json").AssertSuccess(t)
	logs, err := oplog.Read(config.ProjectConfigPath(root), oplog.OpsFile, 1)
	if err != nil || len(logs) != 1 || logs[0].Status != "partial" {
		t.Errorf("log: %v, %v", logs, err)
	}
}

func TestUninstallProject_GroupInstalledFolderKeepsLinkedSkillRefusal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	writeUninstallPack(t, root)
	sb.RunCLIInDir(root, "install", "./pack", "--into", "team", "-p").AssertSuccess(t)
	source := filepath.Join(root, ".skillshare", "skills")
	writeSkill(t, source, filepath.Join("shared", "x"), "x", "Original.")
	sb.CreateSymlink(filepath.Join(source, "shared"), filepath.Join(source, "team", "pack", "ext"))

	result := sb.RunCLIInDir(root, "uninstall", "team/pack/ext/x", "--group", "team", "-p", "-f", "--json")
	if strings.Contains(result.Stdout, `"failed": []`) && sb.FileExists(filepath.Join(source, "shared", "x", "SKILL.md")) {
		t.Errorf("reported success but x is still installed: %s", result.Stdout)
	}
}
