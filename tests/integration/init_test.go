//go:build !online

package integration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestInit_Fresh_CreatesConfigAndSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Remove config file to simulate fresh state
	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Config")

	// Verify config was created
	if !sb.FileExists(sb.ConfigPath) {
		t.Error("config file should be created")
	}

	// Verify source directory was created
	if !sb.FileExists(sb.SourcePath) {
		t.Error("source directory should be created")
	}

	cfg := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(cfg, "__pycache__/") {
		t.Errorf("config should include default __pycache__/ ignore, got:\n%s", cfg)
	}
}

// The agents folder appears with the first agent, not at init.
func TestInit_Fresh_NoAgentsFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-skill")
	result.AssertSuccess(t)

	if agents := filepath.Join(filepath.Dir(sb.SourcePath), "agents"); sb.FileExists(agents) {
		t.Errorf("init should not create %s", agents)
	}
}

func TestInit_WithSourceFlag_UsesCustomPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Remove config file
	os.Remove(sb.ConfigPath)

	customSource := filepath.Join(sb.Home, "my-skills")

	result := sb.RunCLI("init", "--source", customSource, "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "~/my-skills")

	// Verify custom source was created
	if !sb.FileExists(customSource) {
		t.Error("custom source directory should be created")
	}
}

func TestInit_DryRun_DoesNotWrite(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	os.RemoveAll(sb.SourcePath)

	result := sb.RunCLI("init", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	if sb.FileExists(sb.ConfigPath) {
		t.Error("dry-run should not create config")
	}

	if sb.FileExists(sb.SourcePath) {
		t.Error("dry-run should not create source directory")
	}

	defaultSkillPath := filepath.Join(sb.SourcePath, "skillshare", "SKILL.md")
	if sb.FileExists(defaultSkillPath) {
		t.Error("dry-run should not create default skill")
	}
}

func TestInit_AlreadyInitialized_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create config to simulate already initialized
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("init")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already initialized")
}

func TestInit_WithSkills_CopiesOnConfirm(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Remove config file
	os.Remove(sb.ConfigPath)

	// Create existing claude skills directory with a skill
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	testSkillPath := filepath.Join(claudeSkillsPath, "my-test-skill")
	os.MkdirAll(testSkillPath, 0755)
	os.WriteFile(filepath.Join(testSkillPath, "SKILL.md"), []byte("# My Test Skill"), 0644)

	result := sb.RunCLI("init", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "1 imported")

	// Check if skill was copied to source
	copiedSkillPath := filepath.Join(sb.SourcePath, "my-test-skill", "SKILL.md")
	if !sb.FileExists(copiedSkillPath) {
		t.Error("skill should be copied to source")
	}
}

func TestInit_AlreadyInitialized_RemoteFlag_AddsRemote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create config to simulate already initialized
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git in source directory
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	// Run init with --remote on already initialized setup
	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Remote", "origin → git@github.com:test/skills.git")

	// Verify remote was added
	cmd = exec.Command("git", "remote", "-v")
	cmd.Dir = sb.SourcePath
	output, err := cmd.Output()
	if err != nil {
		t.Errorf("failed to check git remote: %v", err)
	}
	if !strings.Contains(string(output), "git@github.com:test/skills.git") {
		t.Errorf("remote should be configured, got: %s", output)
	}
}

// init commits the source after adding a remote, so it must not publish conflict markers either.
func TestInit_RemoteFlag_RefusesUnresolvedConflict(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	ref := filepath.Join(sb.SourcePath, "notes", "ref.md")
	save := func(text string) {
		sb.WriteFile(ref, text)
		commitAll(t, sb.SourcePath, text)
	}
	save("base")
	branch := strings.TrimSpace(testutil.RunGit(t, sb.SourcePath, "rev-parse", "--abbrev-ref", "HEAD"))
	testutil.RunGit(t, sb.SourcePath, "checkout", "-b", "other")
	save("theirs")
	testutil.RunGit(t, sb.SourcePath, "checkout", branch)
	save("ours")
	head := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD")
	merge := exec.Command("git", "merge", "other")
	merge.Dir = sb.SourcePath
	_ = merge.Run() // expected to conflict

	bareRepo := filepath.Join(sb.Home, "remote.git")
	testutil.RunGit(t, "", "init", "--bare", bareRepo)
	sb.RunCLI("init", "--remote", bareRepo).AssertAnyOutputContains(t, "unresolved merge conflicts in notes/ref.md")
	if got := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved to %s", got)
	}
}

func TestInit_AlreadyInitialized_RemoteFlag_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git in source directory
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git", "--dry-run")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Remote", "would add origin → git@github.com:test/skills.git")
	result.AssertOutputContains(t, "Dry run")
	if _, err := os.Stat(filepath.Join(sb.SourcePath, ".gitignore")); err == nil {
		t.Error("dry run must not write .gitignore into the existing repo")
	}

	// Verify remote was NOT added
	cmd = exec.Command("git", "remote", "-v")
	cmd.Dir = sb.SourcePath
	output, _ := cmd.Output()
	if strings.Contains(string(output), "github.com") {
		t.Error("dry-run should not add remote")
	}
}

func TestInit_AlreadyInitialized_RemoteFlag_AlreadyExists(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git with existing remote
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	cmd = exec.Command("git", "remote", "add", "origin", "git@github.com:existing/repo.git")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	// Try to add different remote
	result := sb.RunCLI("init", "--remote", "git@github.com:new/repo.git")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Remote", "origin is already git@github.com:existing/repo.git")
	result.AssertOutputContains(t, "remote set-url origin git@github.com:new/repo.git")
}

func TestInit_AlreadyInitialized_RemoteFlag_SameRemote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git with existing remote
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	cmd = exec.Command("git", "remote", "add", "origin", "git@github.com:test/skills.git")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	// Try to add same remote
	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Remote", "already origin → git@github.com:test/skills.git")
	// The repo was created without an identity; init must still commit.
	result.AssertOutputNotContains(t, "Author identity unknown")
	// ...without writing an identity into the user's repo, which would
	// outrank one they set globally later.
	cmd = exec.Command("git", "config", "--local", "user.name")
	cmd.Dir = sb.SourcePath
	if out, err := cmd.Output(); err == nil {
		t.Errorf("expected no repo-local user.name, got %q", strings.TrimSpace(string(out)))
	}
}

func TestInit_AlreadyInitialized_RemoteFlag_NoRepo_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git", "--dry-run")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Git", "would initialize in")
	result.AssertRowContains(t, "Remote", "would add origin → git@github.com:test/skills.git")
	result.AssertOutputNotContains(t, "--no-git")
}

func TestInit_AlreadyInitialized_RemoteFlag_NoGit_AutoInitsGit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Config exists but git is NOT initialized (simulates second machine setup)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git")

	result.AssertSuccess(t)
	result.AssertRowContains(t, "Remote", "origin → git@github.com:test/skills.git")

	// Verify git was initialized
	gitDir := filepath.Join(sb.SourcePath, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		t.Error("git should have been auto-initialized")
	}

	// Verify remote was added
	cmd := exec.Command("git", "remote", "-v")
	cmd.Dir = sb.SourcePath
	output, err := cmd.Output()
	if err != nil {
		t.Errorf("failed to check git remote: %v", err)
	}
	if !strings.Contains(string(output), "git@github.com:test/skills.git") {
		t.Errorf("remote should be configured, got: %s", output)
	}
}

func TestInit_AlreadyInitialized_RemoteFlag_WithNoGit_DoesNotCreateCommit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Initialize git repo and create initial commit.
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}
	testutil.RunGit(t, sb.SourcePath, "config", "user.email", "test@example.com")
	testutil.RunGit(t, sb.SourcePath, "config", "user.name", "Test User")

	seedDir := filepath.Join(sb.SourcePath, "seed-skill")
	if err := os.MkdirAll(seedDir, 0o755); err != nil {
		t.Fatalf("failed to create seed skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(seedDir, "SKILL.md"), []byte("# Seed"), 0o644); err != nil {
		t.Fatalf("failed to write seed SKILL.md: %v", err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "-A")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "initial")
	beforeHead := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD")

	// Add dirty file that should remain uncommitted when --no-git is used.
	dirtyDir := filepath.Join(sb.SourcePath, "dirty-skill")
	if err := os.MkdirAll(dirtyDir, 0o755); err != nil {
		t.Fatalf("failed to create dirty skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dirtyDir, "SKILL.md"), []byte("# Dirty"), 0o644); err != nil {
		t.Fatalf("failed to write dirty SKILL.md: %v", err)
	}

	result := sb.RunCLI("init", "--remote", "git@github.com:test/skills.git", "--no-git")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-git")

	afterHead := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD")
	if beforeHead != afterHead {
		t.Fatalf("expected no new commit with --no-git, before=%s after=%s", beforeHead, afterHead)
	}

	status := testutil.RunGit(t, sb.SourcePath, "status", "--porcelain")
	if !strings.Contains(status, "dirty-skill") {
		t.Fatalf("expected dirty file to remain uncommitted, got status: %s", status)
	}
}

// ============================================
// Non-interactive flag tests
// ============================================

func TestInit_NoCopy_StartsEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create existing skills directory
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	testSkillPath := filepath.Join(claudeSkillsPath, "my-skill")
	os.MkdirAll(testSkillPath, 0755)
	os.WriteFile(filepath.Join(testSkillPath, "SKILL.md"), []byte("# Test"), 0644)

	// Run init with --no-copy and --no-targets to skip prompts
	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-copy")

	// Verify skill was NOT copied (only skillshare skill should exist)
	copiedSkillPath := filepath.Join(sb.SourcePath, "my-skill")
	if sb.FileExists(copiedSkillPath) {
		t.Error("skill should NOT be copied when using --no-copy")
	}
}

func TestInit_CopyFromByName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create existing claude skills directory with a skill
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	testSkillPath := filepath.Join(claudeSkillsPath, "copy-test-skill")
	os.MkdirAll(testSkillPath, 0755)
	os.WriteFile(filepath.Join(testSkillPath, "SKILL.md"), []byte("# Copy Test"), 0644)

	// Run init with --copy-from claude
	result := sb.RunCLI("init", "--copy-from", "claude", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "1 from claude")

	// Verify skill was copied
	copiedSkillPath := filepath.Join(sb.SourcePath, "copy-test-skill", "SKILL.md")
	if !sb.FileExists(copiedSkillPath) {
		t.Error("skill should be copied when using --copy-from claude")
	}
}

// Regression for #1988: a copy that failed halfway stayed in the source, and
// the sync --force that init then suggested used it in place of the real skill.
func TestInit_CopyFromLeavesNoPartialSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	claude := filepath.Join(sb.Home, ".claude", "skills")
	for _, name := range []string{"broken", "whole"} {
		sb.WriteFile(filepath.Join(claude, name, "SKILL.md"), "---\nname: "+name+"\ndescription: d\n---\n")
		sb.WriteFile(filepath.Join(claude, name, "z-notes.md"), "my notes")
	}
	if err := os.Symlink(filepath.Join(sb.Home, "gone"), filepath.Join(claude, "broken", "m-link")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	result := sb.RunCLI("init", "--copy-from", "claude", "--targets", "claude", "--mode", "merge", "--no-git", "--no-skill")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Failed to copy broken")
	sb.RunCLI("sync", "--force").AssertSuccess(t)

	entries, err := os.ReadDir(sb.SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "whole" && e.Name() != ".metadata.json" && e.Name() != ".gitignore" {
			t.Errorf("unexpected entry left in the source: %s", e.Name())
		}
	}
	for _, name := range []string{"broken", "whole"} {
		if got := sb.ReadFile(filepath.Join(claude, name, "z-notes.md")); got != "my notes" {
			t.Errorf("%s/z-notes.md = %q, want it still reachable", name, got)
		}
	}
}

func TestInit_CopyFromByPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create custom skills directory
	customPath := filepath.Join(sb.Home, "custom-skills")
	os.MkdirAll(customPath, 0755)
	testSkillPath := filepath.Join(customPath, "path-test-skill")
	os.MkdirAll(testSkillPath, 0755)
	os.WriteFile(filepath.Join(testSkillPath, "SKILL.md"), []byte("# Path Test"), 0644)

	// Run init with --copy-from as a path
	result := sb.RunCLI("init", "--copy-from", customPath, "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	// Verify skill was copied
	copiedSkillPath := filepath.Join(sb.SourcePath, "path-test-skill", "SKILL.md")
	if !sb.FileExists(copiedSkillPath) {
		t.Error("skill should be copied when using --copy-from with path")
	}
}

func TestInit_TargetsCSV(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create both claude and cursor directories
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	os.MkdirAll(cursorSkillsPath, 0755)

	// Run init with --targets specifying both
	result := sb.RunCLI("init", "--no-copy", "--targets", "claude,cursor", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Targets  claude, cursor")

	// Verify config has both targets
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "claude:") {
		t.Error("config should contain claude target")
	}
	if !strings.Contains(configContent, "cursor:") {
		t.Error("config should contain cursor target")
	}
}

func TestInit_AllTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create multiple CLI directories
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	os.MkdirAll(cursorSkillsPath, 0755)

	// Run init with --all-targets
	result := sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "universal")

	// Verify config has targets (including auto-detected universal)
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "claude:") || !strings.Contains(configContent, "cursor:") {
		t.Errorf("config should contain all detected targets, got: %s", configContent)
	}
	if !strings.Contains(configContent, "universal:") {
		t.Errorf("config should auto-include universal target when any CLI is detected, got: %s", configContent)
	}
}

func TestInit_UniversalAutoDetected(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create only a claude skills directory — universal path (~/.agents/) does
	// NOT exist on disk, yet init should auto-include it as a recommended target.
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	// Remove other sandbox defaults so only claude is detected
	os.RemoveAll(filepath.Join(sb.Home, ".codex"))
	os.RemoveAll(filepath.Join(sb.Home, ".cursor"))

	result := sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	// Verify config includes universal pointing to ~/.agents/skills
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "universal:") {
		t.Errorf("config should contain universal target, got:\n%s", configContent)
	}

	agentsPath := filepath.Join(sb.Home, ".agents", "skills")
	if !strings.Contains(configContent, agentsPath) {
		t.Errorf("universal target should point to %s, got:\n%s", agentsPath, configContent)
	}
}

func TestInit_Discover_UniversalAutoAdded(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Config has claude only, no universal
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	// Create a new agent directory so detectNewAgents finds something
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	os.MkdirAll(cursorSkillsPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + `
`)

	// Run discover with --select cursor — universal should also appear as candidate
	result := sb.RunCLI("init", "--discover", "--select", "cursor,universal")

	result.AssertSuccess(t)

	// Verify config now has both cursor and universal
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "cursor:") {
		t.Errorf("config should contain cursor target, got:\n%s", configContent)
	}
	if !strings.Contains(configContent, "universal:") {
		t.Errorf("config should contain universal target (auto-added candidate), got:\n%s", configContent)
	}
}

func TestInit_NoTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create a CLI directory
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	// Run init with --no-targets
	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-targets")

	// Verify config has empty targets
	configContent := sb.ReadFile(sb.ConfigPath)
	if strings.Contains(configContent, "claude:") {
		t.Error("config should NOT contain any targets when using --no-targets")
	}
}

func TestInit_NoGit_SkipsGitInit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with --no-git
	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-git")

	// Verify .git was NOT created
	gitDir := filepath.Join(sb.SourcePath, ".git")
	if sb.FileExists(gitDir) {
		t.Error(".git directory should NOT exist when using --no-git")
	}
}

func TestInit_GitFlag_InitializesGit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with --git
	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--git", "--no-skill")

	result.AssertSuccess(t)

	// Verify .git was created
	gitDir := filepath.Join(sb.SourcePath, ".git")
	if !sb.FileExists(gitDir) {
		t.Error(".git directory should exist when using --git")
	}
}

func TestInit_MutualExclusion_CopyFromAndNoCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with both --copy-from and --no-copy
	result := sb.RunCLI("init", "--copy-from", "claude", "--no-copy")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "mutually exclusive")
}

func TestInit_MutualExclusion_TargetsFlags(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with both --targets and --all-targets
	result := sb.RunCLI("init", "--no-copy", "--targets", "claude", "--all-targets", "--no-git")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "mutually exclusive")
}

func TestInit_MutualExclusion_GitFlags(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with both --git and --no-git
	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--git", "--no-git", "--no-skill")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "mutually exclusive")
}

func TestInit_FullNonInteractive(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create existing skills
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	testSkillPath := filepath.Join(claudeSkillsPath, "full-test")
	os.MkdirAll(testSkillPath, 0755)
	os.WriteFile(filepath.Join(testSkillPath, "SKILL.md"), []byte("# Full Test"), 0644)

	// Full non-interactive: copy from claude, all targets, with git, no skill
	result := sb.RunCLI("init", "--copy-from", "claude", "--all-targets", "--git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Config")

	// Verify skill was copied
	if !sb.FileExists(filepath.Join(sb.SourcePath, "full-test", "SKILL.md")) {
		t.Error("skill should be copied")
	}

	// Verify git was initialized
	if !sb.FileExists(filepath.Join(sb.SourcePath, ".git")) {
		t.Error(".git should exist")
	}

	// Verify config has target
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "claude:") {
		t.Error("config should contain claude target")
	}
}

// ============================================
// Discover mode tests
// ============================================

func TestInit_AlreadyInitialized_ErrorMentionsDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create config to simulate already initialized
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("init")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--discover")
}

func TestInit_Discover_NoNewAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Remove extra agent directories that sandbox creates by default
	os.RemoveAll(filepath.Join(sb.Home, ".codex"))
	os.RemoveAll(filepath.Join(sb.Home, ".cursor"))

	// Create config with claude target (the only agent)
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + `
`)

	// Keep a Gemini executable on the test machine out of discovery.
	sb.SetEnv("PATH", sb.Home)
	// Run discover - no new agents should be found since only claude exists and is already configured
	result := sb.RunCLI("init", "--discover")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No new AI tools found")
}

func TestInit_Discover_DoesNotExpandSharedDirectoryTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sharedParent := filepath.Join(sb.Home, ".agents")
	os.MkdirAll(sharedParent, 0755)

	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	codexSkillsPath := filepath.Join(sb.Home, ".codex", "skills")
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	copilotSkillsPath := filepath.Join(sb.Home, ".copilot", "skills")
	universalSkillsPath := filepath.Join(sharedParent, "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	os.MkdirAll(codexSkillsPath, 0755)
	os.MkdirAll(cursorSkillsPath, 0755)
	os.MkdirAll(copilotSkillsPath, 0755)
	sb.SetEnv("GEMINI_CLI_HOME", "")
	// Give Gemini CLI an install marker so discover has at least one new
	// agent to offer — codex resolves to the already-configured universal target.
	if err := os.MkdirAll(filepath.Join(sb.Home, ".gemini"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sb.Home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + `
  cursor:
    path: ` + cursorSkillsPath + `
  copilot:
    path: ` + copilotSkillsPath + `
  universal:
    path: ` + universalSkillsPath + `
`)

	result := sb.RunCLI("init", "--discover", "--select", "zed")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "zed was not found on this machine")
	result.AssertOutputNotContains(t, "✓ Targets")

	configContent := sb.ReadFile(sb.ConfigPath)
	if strings.Contains(configContent, "zed:") {
		t.Errorf("config should not contain zed target, got:\n%s", configContent)
	}
}

func TestInit_Discover_WithSelect_AddsNewAgent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create initial config with claude only
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + `
`)

	// Create cursor directory (new agent)
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	os.MkdirAll(cursorSkillsPath, 0755)

	// Run discover with --select
	result := sb.RunCLI("init", "--discover", "--select", "cursor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Targets  cursor")

	// Verify config now has cursor
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "cursor:") {
		t.Errorf("config should contain cursor target, got: %s", configContent)
	}
	// Should still have claude
	if !strings.Contains(configContent, "claude:") {
		t.Errorf("config should still contain claude target, got: %s", configContent)
	}
}

// Codex reads the universal skills folder, so it has no target of its own to
// offer: naming it sets up universal.
func TestInit_Discover_SelectToolThatReadsUniversalFolder(t *testing.T) {
	setup := func(t *testing.T, extraTargets string, dirs ...string) *testutil.Sandbox {
		sb := testutil.NewSandbox(t)
		t.Cleanup(sb.Cleanup)
		claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
		os.MkdirAll(claudeSkillsPath, 0755)
		for _, dir := range dirs {
			os.MkdirAll(filepath.Join(sb.Home, dir), 0755)
		}
		sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + extraTargets + `
`)
		return sb
	}

	t.Run("installed", func(t *testing.T) {
		sb := setup(t, "", ".codex")

		result := sb.RunCLI("init", "--discover", "--select", "codex")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "codex reads the universal skills folder")
		result.AssertOutputContains(t, "Targets  universal")
		configContent := sb.ReadFile(sb.ConfigPath)
		if !strings.Contains(configContent, "universal:") || strings.Contains(configContent, "codex:") {
			t.Errorf("config should gain universal and no codex entry, got:\n%s", configContent)
		}
	})

	t.Run("not installed", func(t *testing.T) {
		sb := setup(t, "", filepath.Join(".cursor", "skills"))
		// The sandbox home starts with ~/.codex.
		if err := os.RemoveAll(filepath.Join(sb.Home, ".codex")); err != nil {
			t.Fatal(err)
		}

		result := sb.RunCLI("init", "--discover", "--select", "codex")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "codex was not found on this machine")
		if strings.Contains(sb.ReadFile(sb.ConfigPath), "universal:") {
			t.Error("universal should not be added for a tool that is not installed")
		}
	})

	// Pi is also found through its install dir, but has a skills folder of its own.
	t.Run("tool with its own folder", func(t *testing.T) {
		sb := setup(t, "", filepath.Join(".pi", "agent"))

		result := sb.RunCLI("init", "--discover", "--select", "pi")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "Targets  pi")
		result.AssertOutputNotContains(t, "universal")
	})

	t.Run("config already names the tool", func(t *testing.T) {
		sb := setup(t, "\n  codex:\n    path: ~/.agents/skills", ".codex", filepath.Join(".cursor", "skills"))

		result := sb.RunCLI("init", "--discover", "--select", "codex")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "codex is already set up")
		if strings.Contains(sb.ReadFile(sb.ConfigPath), "universal:") {
			t.Error("universal should not be added beside the tool's own entry")
		}
	})

	t.Run("universal already set up", func(t *testing.T) {
		sb := setup(t, "\n  universal:\n    path: ~/.agents/skills", ".codex", filepath.Join(".cursor", "skills"))

		result := sb.RunCLI("init", "--discover", "--select", "codex")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "codex is set up as universal, which is already in your config")
		result.AssertOutputNotContains(t, "✓ Targets")
	})
}

func TestInit_Discover_WithMode_OnlyAppliesToNewTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	cursorSkillsPath := filepath.Join(sb.Home, ".cursor", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)
	os.MkdirAll(cursorSkillsPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    path: ` + claudeSkillsPath + `
    mode: symlink
`)

	result := sb.RunCLI("init", "--discover", "--select", "cursor", "--mode", "copy")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Targets  cursor")

	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "mode: symlink") {
		t.Errorf("existing target mode should remain unchanged, got:\n%s", configContent)
	}
	if !strings.Contains(configContent, "cursor:") || !strings.Contains(configContent, "mode: copy") {
		t.Errorf("new target should be added with mode copy, got:\n%s", configContent)
	}
}

func TestInit_Discover_WithSelect_MultipleAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create initial config with no targets
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create multiple agent directories
	os.MkdirAll(filepath.Join(sb.Home, ".claude", "skills"), 0755)
	os.MkdirAll(filepath.Join(sb.Home, ".cursor", "skills"), 0755)
	os.MkdirAll(filepath.Join(sb.Home, ".codex", "skills"), 0755)

	// Run discover with --select for multiple agents
	result := sb.RunCLI("init", "--discover", "--select", "claude,cursor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Targets  claude, cursor")

	// Verify config has both
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "claude:") {
		t.Error("config should contain claude target")
	}
	if !strings.Contains(configContent, "cursor:") {
		t.Error("config should contain cursor target")
	}
	// Should NOT have codex (not selected)
	if strings.Contains(configContent, "codex:") {
		t.Error("config should NOT contain codex target")
	}
}

func TestInit_Discover_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create initial config
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Create new agent directory
	os.MkdirAll(filepath.Join(sb.Home, ".cursor", "skills"), 0755)

	// Run discover with --dry-run
	result := sb.RunCLI("init", "--discover", "--select", "cursor", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	// Verify config was NOT modified
	configContent := sb.ReadFile(sb.ConfigPath)
	if strings.Contains(configContent, "cursor:") {
		t.Error("dry-run should NOT add cursor to config")
	}
}

func TestInit_Select_RequiresDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Run init with --select but without --discover
	result := sb.RunCLI("init", "--select", "cursor")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--select requires --discover")
}

func TestInit_Discover_SkipsAlreadyConfigured(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create config with claude already
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudeSkillsPath + `
`)

	// Try to add claude again via --select
	result := sb.RunCLI("init", "--discover", "--select", "claude")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude is already set up")
}

func TestInit_Discover_UnknownAgent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create initial config
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Try to add unknown agent
	result := sb.RunCLI("init", "--discover", "--select", "unknownagent")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Unknown AI tool: unknownagent")
}

func TestInit_ModeFlag_SetsDefaultMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--mode", "copy", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "mode: copy") {
		t.Errorf("config should contain mode: copy, got:\n%s", configContent)
	}
}

func TestInit_ModeFlag_Invalid(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--mode", "invalid", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid --mode value")
}

// ============================================
// Skill flag tests
// ============================================

func TestInit_NoSkill_SkipsInstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "--no-skill")

	// Verify skill was NOT installed
	skillPath := filepath.Join(sb.SourcePath, "skillshare", "SKILL.md")
	if sb.FileExists(skillPath) {
		t.Error("skill should NOT be installed when using --no-skill")
	}
}

func TestInit_SkillFlag_InstallsSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--skill")

	result.AssertSuccess(t)

	// Verify skill was installed (either downloaded or fallback)
	skillPath := filepath.Join(sb.SourcePath, "skillshare", "SKILL.md")
	if !sb.FileExists(skillPath) {
		t.Error("skill should be installed when using --skill")
	}
}

func TestInit_SuccessMessage_ShowsNextSteps(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skillshare install <repo>")
}

// ============================================
// --subdir flag tests (global mode only)
// ============================================

func TestInit_Subdir_SetsSourcePath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--subdir", "skills", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Config")

	// Verify config source ends with /skills (the subdir)
	configContent := sb.ReadFile(sb.ConfigPath)
	expectedSuffix := filepath.Join("skillshare", "skills", "skills")
	if !strings.Contains(configContent, expectedSuffix) {
		t.Errorf("config source should end with skills/skills (subdir appended), got:\n%s", configContent)
	}

	// Verify subdirectory was created
	subdirPath := filepath.Join(sb.SourcePath, "skills")
	if !sb.FileExists(subdirPath) {
		t.Error("subdir should be created inside source path")
	}
}

func TestInit_Subdir_ListFindsSkillsInSubdir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Init with --subdir
	result := sb.RunCLI("init", "--subdir", "skills", "--no-copy", "--no-targets", "--no-git", "--no-skill")
	result.AssertSuccess(t)

	// Create a skill inside the subdir
	subdirSkillPath := filepath.Join(sb.SourcePath, "skills", "subdir-skill")
	os.MkdirAll(subdirSkillPath, 0755)
	os.WriteFile(filepath.Join(subdirSkillPath, "SKILL.md"), []byte("---\nname: subdir-skill\ndescription: test\n---\n# Test"), 0644)

	// List should find the skill
	listResult := sb.RunCLI("list", "--no-tui")
	listResult.AssertSuccess(t)
	listResult.AssertOutputContains(t, "subdir-skill")
}

func TestInit_Subdir_SyncWorksWithSubdir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Create a claude target directory
	claudeSkillsPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(claudeSkillsPath, 0755)

	// Init with --subdir and a target
	result := sb.RunCLI("init", "--subdir", "myskills", "--no-copy", "--targets", "claude", "--no-git", "--no-skill")
	result.AssertSuccess(t)

	// Create a skill inside the subdir
	subdirSkillPath := filepath.Join(sb.SourcePath, "myskills", "sync-test")
	os.MkdirAll(subdirSkillPath, 0755)
	os.WriteFile(filepath.Join(subdirSkillPath, "SKILL.md"), []byte("---\nname: sync-test\ndescription: test\n---\n# Sync Test"), 0644)

	// Sync should work
	syncResult := sb.RunCLI("sync", "--no-tui")
	syncResult.AssertSuccess(t)
	syncResult.AssertOutputContains(t, "Synced 1 skill")

	// Verify symlink was created in target
	symlinkPath := filepath.Join(claudeSkillsPath, "sync-test")
	if _, err := os.Lstat(symlinkPath); os.IsNotExist(err) {
		t.Error("skill symlink should be created in target after sync")
	}
}

func TestInit_Subdir_ForcesGlobalModeInProjectDir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Simulate a project directory with .skillshare/config.yaml
	projectDir := filepath.Join(sb.Home, "myproject")
	os.MkdirAll(filepath.Join(projectDir, ".skillshare"), 0755)
	os.WriteFile(filepath.Join(projectDir, ".skillshare", "config.yaml"), []byte("skills: []\ntargets: {}\n"), 0644)

	// Remove global config so init can run fresh
	os.Remove(sb.ConfigPath)

	// Run init --subdir from inside the project directory
	// Without the fix, this would route to project mode and fail with "unknown option"
	result := sb.RunCLIInDir(projectDir, "init", "--subdir", "skills", "--no-copy", "--no-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Config")
}

func TestInit_Subdir_DryRunDoesNotCreate(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	os.RemoveAll(sb.SourcePath)

	result := sb.RunCLI("init", "--subdir", "skills", "--no-copy", "--no-targets", "--no-git", "--no-skill", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	// Config should not exist
	if sb.FileExists(sb.ConfigPath) {
		t.Error("dry-run should not create config")
	}
}

func TestInit_MutualExclusion_SkillFlags(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--skill", "--no-skill")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "mutually exclusive")
}

// ============================================
// Codex shares the universal ~/.agents/skills path
// ============================================

func TestInit_CodexOnly_AddsUniversalInsteadOfCodex(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Only ~/.codex exists (created by the sandbox); Codex reads ~/.agents/skills,
	// so it must be credited to the universal target, not a codex target.
	os.RemoveAll(filepath.Join(sb.Home, ".claude"))
	os.RemoveAll(filepath.Join(sb.Home, ".cursor"))

	result := sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "universal:") {
		t.Errorf("config should contain universal target, got:\n%s", configContent)
	}
	if strings.Contains(configContent, "codex:") {
		t.Errorf("config should not contain a separate codex target, got:\n%s", configContent)
	}
}

func TestInit_CodexAndClaude_AddsClaudeAndUniversal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	os.RemoveAll(filepath.Join(sb.Home, ".cursor"))
	os.MkdirAll(filepath.Join(sb.Home, ".claude", "skills"), 0755)

	result := sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	configContent := sb.ReadFile(sb.ConfigPath)
	for _, want := range []string{"claude:", "universal:"} {
		if !strings.Contains(configContent, want) {
			t.Errorf("config should contain %s, got:\n%s", want, configContent)
		}
	}
	if strings.Contains(configContent, "codex:") {
		t.Errorf("config should not contain a separate codex target, got:\n%s", configContent)
	}
}

func TestSync_CodexTarget_WritesToAgentsPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	sb.RunCLI("init", "--no-copy", "--targets", "codex", "--no-git", "--no-skill").AssertSuccess(t)
	sb.CreateSkill("codex-skill", map[string]string{"SKILL.md": "# Codex Skill"})

	sb.RunCLI("sync").AssertSuccess(t)

	if !sb.IsSymlink(filepath.Join(sb.Home, ".agents", "skills", "codex-skill")) {
		t.Error("skill should be linked into ~/.agents/skills")
	}
	if sb.FileExists(filepath.Join(sb.Home, ".codex", "skills", "codex-skill")) {
		t.Error("skill should not be written to the deprecated ~/.codex/skills")
	}
}

func TestInit_GooseOnly_AddsUniversalInsteadOfGoose(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	// Goose now reads ~/.agents/skills, so only ~/.config/goose identifies it
	// and the detection must be credited to the universal target.
	for _, dir := range []string{".claude", ".codex", ".cursor"} {
		os.RemoveAll(filepath.Join(sb.Home, dir))
	}
	os.MkdirAll(filepath.Join(sb.Home, ".config", "goose"), 0755)

	result := sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill")

	result.AssertSuccess(t)

	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "universal:") {
		t.Errorf("config should contain universal target, got:\n%s", configContent)
	}
	if strings.Contains(configContent, "goose:") {
		t.Errorf("config should not contain a separate goose target, got:\n%s", configContent)
	}
}

// ============================================
// Headless defaults (no terminal: every question takes its default)
// ============================================

func TestInit_Headless_NoFlags_AppliesDefaults(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	claudeSkill := filepath.Join(sb.Home, ".claude", "skills", "my-skill")
	os.MkdirAll(claudeSkill, 0755)
	os.WriteFile(filepath.Join(claudeSkill, "SKILL.md"), []byte("---\nname: my-skill\n---\n# Mine\n"), 0644)

	result := sb.RunCLI("init")
	result.AssertSuccess(t)

	cfg := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(cfg, "claude:") {
		t.Errorf("detected tools should become targets, got:\n%s", cfg)
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "my-skill", "SKILL.md")) {
		t.Error("existing skills should be imported")
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, ".git")) {
		t.Error("git should be initialized")
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "skillshare", "SKILL.md")) {
		t.Error("built-in skill should be installed")
	}
	if !sb.IsSymlink(claudeSkill) {
		t.Error("the tool's copy matches the source, so sync should replace it with a link")
	}
}

func TestInit_Headless_RemoteWithSameNameSkill_UsesRepoVersion(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	remote := createSkillsRemote(t, sb.Root, map[string]string{"pdf-tools": "repo version", "tdd": "repo tdd"})
	local := filepath.Join(sb.Home, ".claude", "skills", "pdf-tools")
	os.MkdirAll(local, 0755)
	os.WriteFile(filepath.Join(local, "SKILL.md"), []byte("local version"), 0644)

	result := sb.RunCLI("init", "--remote", remote, "--no-skill")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "repo version used for pdf-tools")

	if got := sb.ReadFile(filepath.Join(sb.SourcePath, "pdf-tools", "SKILL.md")); got != "repo version" {
		t.Errorf("same-name skill should keep the repo version, got %q", got)
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "tdd", "SKILL.md")) {
		t.Error("the repo's other skills should be pulled")
	}
}

// A pulled repo never holds config.yaml, and nothing asks before the first
// sync without a terminal, so the plan says so and names the flag that skips it.
func TestInit_Headless_RemotePull_SaysConfigIsNotPulled(t *testing.T) {
	const note = "config.yaml is not pulled"
	const flag = "--no-targets skips the first sync"

	for _, tc := range []struct {
		name     string
		skills   map[string]string
		args     []string
		wantNote bool
		wantFlag bool
	}{
		{"pull with targets", map[string]string{"tdd": "repo tdd"}, nil, true, true},
		{"pull without targets", map[string]string{"tdd": "repo tdd"}, []string{"--no-targets"}, true, false},
		{"empty remote", nil, nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			os.Remove(sb.ConfigPath)
			os.MkdirAll(filepath.Join(sb.Home, ".claude", "skills"), 0755)
			remote := "file://" + filepath.Join(sb.Root, "empty.git")
			if tc.skills != nil {
				remote = createSkillsRemote(t, sb.Root, tc.skills)
			} else if out, err := exec.Command("git", "init", "-q", "--bare", strings.TrimPrefix(remote, "file://")).CombinedOutput(); err != nil {
				t.Fatalf("git init --bare: %v (%s)", err, out)
			}

			result := sb.RunCLI(append([]string{"init", "--remote", remote, "--no-skill", "--no-copy"}, tc.args...)...)
			result.AssertSuccess(t)
			if got := strings.Contains(result.Output(), note); got != tc.wantNote {
				t.Errorf("config note shown = %v, want %v:\n%s", got, tc.wantNote, result.Output())
			}
			if got := strings.Contains(result.Output(), flag); got != tc.wantFlag {
				t.Errorf("--no-targets hint shown = %v, want %v:\n%s", got, tc.wantFlag, result.Output())
			}
		})
	}
}

// A skill already in the source also gives way to the repo's version, and git
// would replace its files without a copy (#1815).
func TestInit_Headless_RemoteKeepsReplacedSourceFiles(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	remote := createSkillsRemote(t, sb.Root, map[string]string{
		"notes": "repo notes", "same": "same text", "tdd": "repo tdd", "team/lint": "repo lint", "docs": "repo docs",
		"linked": "repo linked",
	})
	sb.CreateSkill("notes", map[string]string{"SKILL.md": "local notes", "extra.md": "local extra"})
	sb.CreateSkill("same", map[string]string{"SKILL.md": "same text"})
	sb.CreateSkill("team/lint", map[string]string{"SKILL.md": "local lint"})
	sb.CreateSkill("mine", map[string]string{"SKILL.md": "only here"})
	checkout := filepath.Join(sb.Root, "checkout")
	sb.WriteFile(filepath.Join(checkout, "SKILL.md"), "my checkout")
	if err := os.Symlink(checkout, filepath.Join(sb.SourcePath, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	result := sb.RunCLI("init", "--remote", remote, "--no-skill", "--no-copy")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "Skills", "7 in source")
	result.AssertRowContains(t, "Pulled", "6 skills from the repo")
	result.AssertOutputContains(t, "linked, notes, team/lint (repo version used; yours is in the trash: skillshare trash list)")

	for path, want := range map[string]string{
		"notes/SKILL.md": "repo notes", "team/lint/SKILL.md": "repo lint", "same/SKILL.md": "same text",
		"tdd/SKILL.md": "repo tdd", "mine/SKILL.md": "only here", "notes/extra.md": "local extra",
		"linked/SKILL.md": "repo linked",
	} {
		if got := sb.ReadFile(filepath.Join(sb.SourcePath, path)); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	trashDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash")
	for path, want := range map[string]string{
		"notes_*/SKILL.md": "local notes", "notes_*/extra.md": "local extra", "team/lint_*/SKILL.md": "local lint",
		"linked_*/SKILL.md": "my checkout",
	} {
		found, _ := filepath.Glob(filepath.Join(trashDir, path))
		if len(found) != 1 {
			t.Errorf("trash copies of %s = %v, want one", path, found)
		} else if got := sb.ReadFile(found[0]); got != want {
			t.Errorf("%s = %q, want %q", found[0], got, want)
		}
	}
	if got := sb.ReadFile(filepath.Join(checkout, "SKILL.md")); got != "my checkout" {
		t.Errorf("the linked checkout changed: %q", got)
	}
	if found, _ := filepath.Glob(filepath.Join(trashDir, "same_*")); len(found) > 0 {
		t.Errorf("an identical skill was reported as replaced: %v", found)
	}
}

// Files outside a skill go to the file history, and a local folder that cannot
// be saved stops the pull before anything is replaced.
func TestInit_Headless_RemoteKeepsReplacedAgents(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		t.Run(fmt.Sprintf("blocked=%v", blocked), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			os.Remove(sb.ConfigPath)
			work := filepath.Join(sb.Root, "remote-work")
			sb.WriteFile(filepath.Join(work, ".gitignore"), "/config.yaml\n")
			sb.WriteFile(filepath.Join(work, "agents", "helper.md"), "repo helper")
			remote := createSkillsRemote(t, sb.Root, map[string]string{"skills/tdd": "repo tdd"})
			base := filepath.Dir(sb.SourcePath)
			agent := filepath.Join(base, "agents", "helper.md")
			if blocked {
				agent = filepath.Join(agent, "mine.md")
			}
			sb.WriteFile(agent, "local helper")

			result := sb.RunCLI("init", "--remote", remote, "--git-root", "root", "--no-skill", "--no-copy")
			result.AssertSuccess(t)
			if blocked {
				result.AssertAnyOutputContains(t, "helper.md is in the way")
				if got := sb.ReadFile(agent); got != "local helper" {
					t.Errorf("the local file changed: %q", got)
				}
				return
			}
			result.AssertOutputContains(t, "agents/helper.md (repo version used; yours is saved: skillshare backup files)")
			if got := sb.ReadFile(agent); got != "repo helper" {
				t.Errorf("agent = %q, want the repo version", got)
			}
			shown := sb.RunCLI("backup", "files", "show", agent, "-g")
			shown.AssertSuccess(t)
			shown.AssertAnyOutputContains(t, ".pull")
		})
	}
}

func TestInit_DryRun_DoesNotCreateToolFolders(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	os.RemoveAll(filepath.Join(sb.Home, ".cursor"))
	os.MkdirAll(filepath.Join(sb.Home, ".cursor"), 0755)

	result := sb.RunCLI("init", "--dry-run")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(sb.Home, ".cursor", "skills")) {
		t.Error("detection must not create a tool's skills folder")
	}
}

// createSkillsRemote makes a bare repo whose top level holds the given
// skills (name → SKILL.md content) and returns its file:// URL.
func createSkillsRemote(t *testing.T, root string, skills map[string]string) string {
	t.Helper()
	work := filepath.Join(root, "remote-work")
	bare := filepath.Join(root, "remote.git")
	for name, content := range skills {
		os.MkdirAll(filepath.Join(work, name), 0755)
		os.WriteFile(filepath.Join(work, name, "SKILL.md"), []byte(content), 0644)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "skills"},
		{"clone", "-q", "--bare", ".", bare},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = work
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	return "file://" + bare
}

func TestInit_AllTargetsForgeCode(t *testing.T) {
	t.Setenv("FORGE_CONFIG", "")
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	os.MkdirAll(filepath.Join(sb.Home, ".forge"), 0755)

	sb.RunCLI("init", "--no-copy", "--all-targets", "--no-git", "--no-skill").AssertSuccess(t)
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "forgecode:") {
		t.Errorf("config should detect ForgeCode from ~/.forge, got: %s", configContent)
	}

	sb.CreateSkill("shared-skill", map[string]string{"SKILL.md": "# Shared Skill"})
	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(sb.Home, ".forge", "skills", "shared-skill")) {
		t.Error("sync should link the skill into ~/.forge/skills")
	}
	// ForgeCode ignores ~/.forge as soon as ~/forge exists.
	if sb.FileExists(filepath.Join(sb.Home, "forge")) {
		t.Error("sync should not create ~/forge")
	}
}

func TestInit_ForgeCodeLegacyHomeMoved(t *testing.T) {
	t.Setenv("FORGE_CONFIG", "")
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)
	legacy := filepath.Join(sb.Home, "forge")
	current := filepath.Join(sb.Home, ".forge")
	os.MkdirAll(legacy, 0755)

	sb.RunCLI("init", "--no-copy", "--targets", "forgecode", "--no-git", "--no-skill").AssertSuccess(t)
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "forgecode:") || strings.Contains(configContent, "forge/skills") {
		t.Fatalf("config should list forgecode without a path, got: %s", configContent)
	}

	sb.CreateSkill("shared-skill", map[string]string{"SKILL.md": "# Shared Skill"})
	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(legacy, "skills", "shared-skill")) {
		t.Fatal("sync should link the skill into the legacy ~/forge/skills")
	}

	// `forge config migrate` moves ~/forge to ~/.forge.
	if err := os.Rename(legacy, current); err != nil {
		t.Fatal(err)
	}
	sb.CreateSkill("later-skill", map[string]string{"SKILL.md": "# Later Skill"})
	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(current, "skills", "later-skill")) {
		t.Error("sync should follow the move to ~/.forge/skills")
	}
	if sb.FileExists(legacy) {
		t.Error("sync should not recreate ~/forge")
	}
}

// Regression for #1933: a relative source was saved as given, so every command
// used the skills folder below wherever it ran.
func TestInit_RelativeSourceStaysWhereItWasGiven(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	work, other := filepath.Join(sb.Root, "work"), filepath.Join(sb.Root, "other")
	sb.WriteFile(filepath.Join(work, "skills", "mine", "SKILL.md"), "---\nname: mine\n---\n# Mine")
	sb.WriteFile(filepath.Join(other, "skills", "theirs", "SKILL.md"), "---\nname: theirs\n---\n# Theirs")
	os.Remove(sb.ConfigPath)

	sb.RunCLIInDir(work, "init", "--source", "./skills", "--no-copy", "--no-targets", "--no-git", "--no-skill").AssertSuccess(t)
	result := sb.RunCLIInDir(other, "list", "-g", "--no-tui")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "mine")
	result.AssertOutputNotContains(t, "theirs")
}

// Up to v0.38.9 init saved a relative --source as typed.
func TestSync_RelativeSourceFromAnEarlierInit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target, other := sb.CreateTarget("claude"), filepath.Join(sb.Root, "other")
	sb.WriteFile(filepath.Join(other, "skills", "theirs", "SKILL.md"), "---\nname: theirs\n---\n# Theirs")
	sb.WriteConfig("sources:\n  skills: ./skills\nmode: copy\ntargets:\n  claude:\n    skills:\n      path: " + filepath.ToSlash(target) + "\n")

	sb.RunCLIInDir(other, "sync", "-g").AssertFailure(t)
	if sb.FileExists(filepath.Join(target, "theirs")) {
		t.Error("sync delivered the skills of the repository it ran in")
	}
}

// $PWD keeps the name of a link the user went through, and ".." of that name is
// another folder than the one the system means.
func TestInit_RelativeSourceFromALinkedFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo, link := filepath.Join(sb.Root, "dotfiles", "repo"), filepath.Join(sb.Root, "short")
	sb.WriteFile(filepath.Join(sb.Root, "dotfiles", "skills", "mine", "SKILL.md"), "---\nname: mine\n---\n# Mine")
	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(repo, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows resolves .. by name")
	}
	for _, source := range []string{"../skills", link + "/../skills"} { // the second is what "$PWD/../skills" gives
		os.Remove(sb.ConfigPath)
		sb.RunCLIInDir(link, "init", "--source", source, "--no-copy", "--no-targets", "--no-git", "--no-skill").AssertSuccess(t)
		result := sb.RunCLIInDir(sb.Root, "list", "-g", "--no-tui")
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "mine")
	}
}

func TestInit_SharedSourceKeepsCollidingFlatNames(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := sb.CreateTarget("claude")
	for _, name := range []string{"team/alpha", "team__alpha"} {
		sb.WriteFile(filepath.Join(dir, name, "SKILL.md"), "---\nname: alpha\n---\nsame")
	}
	sb.WriteFile(filepath.Join(dir, "team/alpha/.git"), "gitdir: ../repo/.git/worktrees/alpha\n")

	sb.RunCLI("init", "--source", dir, "--no-copy", "--targets", "claude", "--mode", "merge", "--no-git", "--no-skill").AssertSuccess(t)
	for _, name := range []string{"team/alpha", "team__alpha"} {
		sb.ReadFile(filepath.Join(dir, name, "SKILL.md"))
	}
}

func TestInitPreservesSkillLineEndingsAcrossMachines(t *testing.T) {
	for _, tc := range []struct{ scope, from, to, eol string }{
		{"skills", "false", "true", "\n"},
		{"root", "true", "false", "\r\n"},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			first, second := testutil.NewSandbox(t), testutil.NewSandbox(t)
			defer first.Cleanup()
			defer second.Cleanup()
			first.WriteFile(filepath.Join(first.Home, ".gitconfig"), "[core]\n autocrlf = "+tc.from+"\n")
			second.WriteFile(filepath.Join(second.Home, ".gitconfig"), "[core]\n autocrlf = "+tc.to+"\n")
			content := strings.ReplaceAll("---\nname: demo\ndescription: Example\n---\nRead me.\n", "\n", tc.eol)
			first.WriteFile(filepath.Join(first.SourcePath, "demo", "SKILL.md"), content)
			first.RunCLIEnv(first.MachineEnv(), "init", "--no-copy", "--no-targets", "--git-root", tc.scope, "--no-skill").AssertSuccess(t)
			dir := first.SourcePath
			if tc.scope == "root" {
				dir = filepath.Dir(first.ConfigPath)
			}
			remote := filepath.Join(first.Root, "shared.git")
			if out, err := exec.Command("git", "clone", "--bare", dir, remote).CombinedOutput(); err != nil {
				t.Fatalf("clone: %v %s", err, out)
			}
			second.RunCLIEnv(second.MachineEnv(), "init", "--remote", "file://"+filepath.ToSlash(remote), "--no-copy", "--no-targets", "--no-skill").AssertSuccess(t)
			if got := second.ReadFile(filepath.Join(second.SourcePath, "demo", "SKILL.md")); got != content {
				t.Fatalf("autocrlf %s to %s: got %q, want %q", tc.from, tc.to, got, content)
			}
		})
	}
}

func TestInitEmptyRepoThenConnectRemote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("init", "--no-copy", "--no-targets", "--git", "--no-skill").AssertSuccess(t)
	remote := createSkillsRemote(t, sb.Root, map[string]string{"demo": "from remote"})
	r := sb.RunCLI("init", "--remote", remote)
	r.AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "demo", "SKILL.md")) {
		t.Fatal(r.Output())
	}
}

func TestInitConnectAfterNoGitKeepsRemoteAttributes(t *testing.T) {
	for _, scope := range []string{"default", "skills"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill").AssertSuccess(t)
			sb.CreateSkill("local", map[string]string{"SKILL.md": "# Local"})
			remote := testutil.SetupBareRemoteRepo(t, sb.Home)
			const rules = "*.md text eol=lf\n"
			testutil.SeedRemoteBranch(t, sb.Home, remote, "main", map[string]string{"other/SKILL.md": "# Other", ".gitattributes": rules})
			args := []string{"init", "--remote", "file://" + filepath.ToSlash(remote)}
			if scope == "skills" {
				args = append(args, "--git-root", scope)
			}
			sb.RunCLI(args...).AssertSuccess(t)
			sb.RunCLI("pull").AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, ".gitattributes")); got != rules {
				t.Fatalf("remote attributes = %q", got)
			}
		})
	}
}

func TestInitRemoteWithRulesButNoSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	remote := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, remote, "main", map[string]string{".gitattributes": "*.md text eol=lf\n"})
	sb.RunCLI("init", "--remote", "file://"+filepath.ToSlash(remote), "--no-copy", "--no-targets", "--git-root", "skills", "--no-skill").AssertSuccess(t)
	if sb.FileExists(filepath.Join(sb.SourcePath, ".gitattributes")) {
		t.Fatal("created competing attributes before the first pull")
	}
}

func TestInitRemoteRootWithoutSkills(t *testing.T) {
	for _, name := range []string{"agents/helper.md", "extras/rules/guide.md", "README.md"} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			os.Remove(sb.ConfigPath)
			base := filepath.Dir(sb.SourcePath)
			work := filepath.Join(sb.Root, "remote-work")
			sb.WriteFile(filepath.Join(work, name), "remote")
			rules := "remote.cache\n"
			if name != "README.md" {
				rules += "/config.yaml\n"
			}
			sb.WriteFile(filepath.Join(work, ".gitignore"), rules)
			sb.WriteFile(filepath.Join(base, ".gitignore"), "local.cache\n")
			remote := createSkillsRemote(t, sb.Root, nil)
			args := []string{"init", "--remote", remote, "--no-copy", "--no-targets", "--no-skill"}
			preview := sb.RunCLI(append(args, "--dry-run")...)
			preview.AssertSuccess(t)
			preview.AssertOutputContains(t, "→ this machine")
			if sb.FileExists(filepath.Join(base, name)) {
				t.Fatal("dry run wrote remote content")
			}
			result := sb.RunCLI(args...)
			result.AssertSuccess(t)
			result.AssertOutputContains(t, "Pulled")
			if got := sb.ReadFile(filepath.Join(base, name)); got != "remote" {
				t.Fatalf("unexpected %s: %s", name, got)
			}
			ignore := sb.ReadFile(filepath.Join(base, ".gitignore"))
			for _, rule := range []string{"remote.cache", "local.cache", "/config.yaml"} {
				if !strings.Contains(ignore, rule) {
					t.Errorf("missing %s in %q", rule, ignore)
				}
			}
			sb.RunCLI("push").AssertSuccess(t)
			if files := testutil.RunGit(t, base, "ls-files", "config.yaml"); files != "" {
				t.Fatalf("tracked machine config: %s", files)
			}
		})
	}
}

func TestInitRemoteRootConfigStaysLocal(t *testing.T) {
	for _, tracked := range []bool{false, true} {
		t.Run(fmt.Sprintf("tracked=%v", tracked), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			os.Remove(sb.ConfigPath)
			work := filepath.Join(sb.Root, "remote-work")
			sb.WriteFile(filepath.Join(work, "agents", "helper.md"), "helper")
			if tracked {
				sb.WriteFile(filepath.Join(work, "config.yaml"), "from remote")
			}
			remote := createSkillsRemote(t, sb.Root, nil)
			result := sb.RunCLI("init", "--remote", remote, "--git-root", "root", "--no-copy", "--no-targets", "--no-skill")
			result.AssertSuccess(t)
			if tracked {
				result.AssertOutputContains(t, "remote tracks machine-specific config.yaml")
				result.AssertOutputNotContains(t, "skillshare push")
				result.AssertOutputNotContains(t, "Pulled")
			} else {
				result.AssertOutputContains(t, "1 agent")
				if !sb.FileExists(filepath.Join(filepath.Dir(sb.SourcePath), "agents", "helper.md")) {
					t.Fatal(result.Output())
				}
			}
			if files := testutil.RunGit(t, filepath.Dir(sb.SourcePath), "ls-files", "config.yaml"); files != "" {
				t.Fatalf("tracked machine config: %s", files)
			}
		})
	}
}

func TestInitExistingRootRemoteWithHistory(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("init", "--git-root", "root", "--no-copy", "--no-targets", "--no-skill").AssertSuccess(t)
	base := filepath.Dir(sb.SourcePath)
	before := testutil.RunGit(t, base, "rev-parse", "HEAD")
	sb.WriteFile(filepath.Join(sb.Root, "remote-work", "README.md"), "remote")
	remote := createSkillsRemote(t, sb.Root, nil)
	result := sb.RunCLI("init", "--remote", remote)
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skillshare pull")
	result.AssertOutputNotContains(t, "skillshare push")
	if after := testutil.RunGit(t, base, "rev-parse", "HEAD"); before != after {
		t.Fatalf("local history changed from %s to %s", before, after)
	}
}

func TestInitRemoteUnbornDefaultUsesFallbackBranch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	remote := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, remote, "develop", map[string]string{"pdf/SKILL.md": "# PDF"})
	testutil.RunGit(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	result := sb.RunCLI("init", "--remote", "file://"+filepath.ToSlash(remote), "--no-copy", "--no-targets", "--no-skill", "--git-root", "skills")
	result.AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "pdf", "SKILL.md")) {
		t.Fatal(result.Output())
	}
	if branch := testutil.RunGit(t, sb.SourcePath, "rev-parse", "--abbrev-ref", "@{upstream}"); branch != "origin/develop" {
		t.Fatalf("upstream = %q, want origin/develop", branch)
	}
}

func TestInitRemoteRootUsesInspectedBranch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	remote := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.SeedRemoteBranch(t, sb.Home, remote, "main", map[string]string{"README.md": "# Main"})
	testutil.SeedRemoteBranch(t, sb.Home, remote, "trunk", map[string]string{"agents/helper.md": "helper"})
	testutil.RunGit(t, remote, "tag", "trunk", "refs/heads/trunk")
	result := sb.RunCLI("init", "--remote", "file://"+filepath.ToSlash(remote), "--no-copy", "--no-targets", "--no-skill")
	result.AssertSuccess(t)
	base := filepath.Dir(sb.SourcePath)
	if branch := testutil.RunGit(t, base, "rev-parse", "--abbrev-ref", "@{upstream}"); branch != "origin/trunk" {
		t.Fatalf("upstream = %q, want origin/trunk", branch)
	}
	if !sb.FileExists(filepath.Join(base, "agents", "helper.md")) {
		t.Fatal(result.Output())
	}
}

func TestInitRemoteRootRefusesLinkedIgnore(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	base := filepath.Dir(sb.SourcePath)
	private := filepath.Join(sb.Home, "private")
	sb.WriteFile(private, "keep local")
	if err := os.Symlink(private, filepath.Join(base, ".gitignore")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	work := filepath.Join(sb.Root, "remote-work")
	sb.WriteFile(filepath.Join(work, "README.md"), "remote")
	sb.WriteFile(filepath.Join(work, ".gitignore"), "*.tmp\n")
	remote := createSkillsRemote(t, sb.Root, nil)
	result := sb.RunCLI("init", "--remote", remote, "--no-copy", "--no-targets", "--no-skill")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, ".gitignore")
	if got := sb.ReadFile(private); got != "keep local" {
		t.Fatalf("changed linked file: %q", got)
	}
}

func TestInitRemoteRootAlreadyLinked(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	base := filepath.Dir(sb.SourcePath)
	sb.WriteFile(filepath.Join(sb.Root, "remote-work", "agents", "helper.md"), "remote")
	remote := createSkillsRemote(t, sb.Root, nil)
	testutil.RunGit(t, base, "init")
	testutil.ConfigureGitUser(t, base)
	testutil.RunGit(t, base, "remote", "add", "origin", remote)
	result := sb.RunCLI("init", "--remote", remote, "--no-copy", "--no-targets", "--no-skill")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skillshare pull")
	result.AssertOutputNotContains(t, "skillshare push")
	result.AssertOutputNotContains(t, "Pulled")
}

func TestInit_ExistingSourceSkillsNotReportedEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)

	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha\n"})
	sb.CreateSkill("beta", map[string]string{"SKILL.md": "---\nname: beta\n---\n# Beta\n"})

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "2 existing")
	result.AssertOutputNotContains(t, "empty")
}

func TestInit_OnlyIgnoredSkillsNotReportedEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.Remove(sb.ConfigPath)
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.WriteFile(filepath.Join(sb.SourcePath, ".skillignore"), "alpha\n")

	result := sb.RunCLI("init", "--no-copy", "--no-targets", "--no-git", "--no-skill")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "Skills", "1 ignored")
}

// A target saved under Mux's name has no path of its own, and must outlive the rename to Xum.
func TestSync_MuxTargetWithoutPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	os.MkdirAll(filepath.Join(sb.Home, ".mux"), 0755)
	sb.CreateSkill("shared-skill", map[string]string{"SKILL.md": "# Shared Skill"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  mux: {}\n")
	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(sb.Home, ".mux", "skills", "shared-skill")) {
		t.Error("skill should be synced to ~/.mux/skills")
	}
	if _, err := os.Stat(filepath.Join(sb.Home, ".xum")); err == nil {
		t.Error("~/.xum should not be created before Xum moves ~/.mux there")
	}
}

func TestInitProjectDiscover_MuxTargetIsXum(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir()
	os.MkdirAll(filepath.Join(root, ".xum"), 0755)
	sb.WriteProjectConfig(root, "targets:\n  - mux\n")
	result := sb.RunCLIInDir(root, "init", "-p", "--discover", "--select", "xum")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No new AI tools found")
}
