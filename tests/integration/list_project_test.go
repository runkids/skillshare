//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestListProject_ShowsLocalAndRemote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Local skill (no meta)
	sb.CreateProjectSkill(projectRoot, "local-skill", map[string]string{
		"SKILL.md": "# Local",
	})

	// Remote skill (with meta in centralized store)
	sb.CreateProjectSkill(projectRoot, "remote-skill", map[string]string{
		"SKILL.md": "# Remote",
	})
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	metaStore := `{"version":1,"entries":{"remote-skill":{"source":"someone/skills/remote-skill","type":"github"}}}`
	os.WriteFile(filepath.Join(skillsDir, install.MetadataFileName), []byte(metaStore), 0644)

	result := sb.RunCLIInDir(projectRoot, "list", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "local-skill")
	result.AssertOutputContains(t, "local")
	result.AssertOutputContains(t, "remote-skill")
	result.AssertOutputContains(t, "remote")
}

func TestListProject_Empty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "list", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No skills installed")
}

func TestListProject_TrackedRepo_ShowsSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Simulate a tracked repo with skills inside hidden directories (like openai/skills)
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	grMkdir(t, filepath.Join(skillsDir, "_openai-skills", ".git"))
	for _, skill := range []struct{ dir, content string }{
		{filepath.Join(skillsDir, "_openai-skills", "skills", ".curated", "pdf"), "# PDF"},
		{filepath.Join(skillsDir, "_openai-skills", "skills", ".curated", "figma"), "# Figma"},
	} {
		os.MkdirAll(skill.dir, 0755)
		os.WriteFile(filepath.Join(skill.dir, "SKILL.md"), []byte(skill.content), 0644)
	}

	result := sb.RunCLIInDir(projectRoot, "list", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "pdf")
	result.AssertOutputContains(t, "figma")
	result.AssertOutputContains(t, "tracked")
}

func TestListProject_LocalFilterExcludesTrackedMembers(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(root, "local-only", map[string]string{"SKILL.md": "# Local"})
	repo := createMultiSkillGitRepo(t, sb, "team", []string{"foo"})
	sb.RunCLIInDir(root, "install", "-p", "file://"+repo, "--track", "--name", "team").AssertSuccess(t)

	tracked := sb.RunCLIInDir(root, "list", "-p", "--type", "tracked", "--json")
	tracked.AssertSuccess(t)
	tracked.AssertOutputContains(t, "_team/foo")

	local := sb.RunCLIInDir(root, "list", "-p", "--type", "local", "--json")
	local.AssertSuccess(t)
	local.AssertOutputContains(t, "local-only")
	local.AssertOutputNotContains(t, "_team")
}

func TestListProject_AutoDetectsMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "skill", map[string]string{"SKILL.md": "# S"})

	result := sb.RunCLIInDir(projectRoot, "list")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Skills · project")
}

// list only reads, so it leaves a partial project alone and points to init,
// which repairs the missing config.
func TestListProject_PartialInit_InitRepairsMissingConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	if err := os.MkdirAll(filepath.Join(projectRoot, ".skillshare", "skills"), 0755); err != nil {
		t.Fatalf("mkdir partial project skills dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(projectRoot, ".claude", "skills"), 0755); err != nil {
		t.Fatalf("mkdir project target dir: %v", err)
	}

	cfgPath := filepath.Join(projectRoot, ".skillshare", "config.yaml")
	result := sb.RunCLIInDir(projectRoot, "list", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "project not initialized: run 'skillshare init -p' first")
	if sb.FileExists(cfgPath) {
		t.Fatal("list wrote a config into the partial project")
	}

	sb.RunCLIInDir(projectRoot, "init", "-p").AssertSuccess(t)
	if !sb.FileExists(cfgPath) {
		t.Fatalf("expected repaired config file at %s", cfgPath)
	}
	cfg := sb.ReadFile(cfgPath)
	if !strings.Contains(cfg, "claude") {
		t.Fatalf("expected repaired config to include detected claude target, got:\n%s", cfg)
	}
}

func TestListProject_FilterByStatus(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sb.CreateProjectSkill(projectRoot, "on-skill", map[string]string{"SKILL.md": "# On"})
	sb.CreateProjectSkill(projectRoot, "off-skill", map[string]string{"SKILL.md": "# Off"})
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	sb.WriteFile(filepath.Join(skillsDir, ".skillignore"), "off-skill\n")

	enabled := sb.RunCLIInDir(projectRoot, "list", "-p", "--no-tui", "--status", "enabled")
	enabled.AssertSuccess(t)
	enabled.AssertOutputContains(t, "on-skill")
	enabled.AssertOutputNotContains(t, "off-skill")
	enabled.AssertAnyOutputContains(t, "1 of 2 skills (status: enabled)")

	disabled := sb.RunCLIInDir(projectRoot, "list", "-p", "--no-tui", "--status", "disabled")
	disabled.AssertSuccess(t)
	disabled.AssertOutputContains(t, "off-skill")
	disabled.AssertOutputNotContains(t, "on-skill")
}

func TestListProject_UnderscoreLocal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	run := func(args ...string) string {
		t.Helper()
		result := sb.RunCLIInDir(root, args...)
		result.AssertSuccess(t)
		t.Log(args, result.Stdout)
		return result.Stdout
	}
	run("new", "_draft", "--pattern", "none", "-p")
	tracked := run("list", "-p", "--type", "tracked", "--json")
	list := run("list", "-p")
	status := run("status", "-p", "--json")
	local := run("list", "-p", "--type", "local", "--json")
	if strings.Contains(tracked, "_draft") || strings.Contains(list, "tracked: _draft") {
		t.Error("_draft classified as tracked")
	}
	if !strings.Contains(status, `"tracked_repos": []`) {
		t.Error("expected no tracked repositories")
	}
	if !strings.Contains(local, "_draft") || strings.Contains(local, "repoName") {
		t.Error("expected local _draft without repoName")
	}
}
