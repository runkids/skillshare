//go:build !online

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestInitProject_Fresh_CreatesStructure(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude,cursor")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Config")

	// Verify structure
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "config.yaml")) {
		t.Error(".skillshare/config.yaml should exist")
	}
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills")) {
		t.Error(".skillshare/skills/ should exist")
	}
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", ".gitignore")) {
		t.Error(".skillshare/.gitignore should exist")
	}
	// Target dirs created
	if !sb.FileExists(filepath.Join(projectRoot, ".claude", "skills")) {
		t.Error(".claude/skills/ should exist")
	}
	if !sb.FileExists(filepath.Join(projectRoot, ".agents", "skills")) {
		t.Error(".agents/skills/ should exist (cursor project path)")
	}

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "__pycache__/") {
		t.Errorf("project config should include default __pycache__/ ignore, got:\n%s", cfg)
	}
}

func TestInitProject_AlreadyInitialized_Error(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already initialized")
}

// git_root is global-only; project init must reject --git-root with guidance
// to use global mode, not a bare "unknown option".
func TestInitProject_GitRootFlag_RejectedAsGlobalOnly(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--git-root", "root")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "global-only")
}

func TestInitProject_DryRun_NoFiles(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run")

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "config.yaml")) {
		t.Error("dry-run should not create config")
	}
}

func TestInitProject_ConfigContainsTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude,cursor")
	result.AssertSuccess(t)

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "claude") {
		t.Error("config should contain claude target")
	}
	if !strings.Contains(cfg, "cursor") {
		t.Error("config should contain cursor target")
	}
}

func TestInitProject_ModeFlag_SetsTargetsMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude,cursor", "--mode", "symlink")
	result.AssertSuccess(t)

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "mode: symlink") {
		t.Errorf("project config should include symlink mode override, got:\n%s", cfg)
	}
}

func TestInitProject_ModeFlag_Invalid(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude", "--mode", "invalid")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid --mode value")
}

func TestInitProject_Discover_WithMode_AddsTargetMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	os.MkdirAll(filepath.Join(projectRoot, ".windsurf"), 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--discover", "--select", "windsurf", "--mode", "copy")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Targets  windsurf")

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "mode: copy") {
		t.Errorf("newly discovered target should use copy mode, got:\n%s", cfg)
	}
	if !strings.Contains(cfg, "- claude") {
		t.Errorf("existing target should remain unchanged, got:\n%s", cfg)
	}
}

// The project .gitignore names its own config.yaml, logs, trash and backups,
// not same-named files a skill ships (such as a template config.yaml).
func TestInitProject_ConfigLocalIgnoresOnlyProjectFiles(t *testing.T) {
	requireWorkingGit(t)
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)
	testutil.RunGit(t, projectRoot, "init")
	sb.RunCLIInDir(projectRoot, "init", "-p", "--config", "local", "--targets", "claude").AssertSuccess(t)

	ignored := func(path string) bool {
		return exec.Command("git", "-C", projectRoot, "check-ignore", "-q", "--no-index", "--", path).Run() == nil
	}
	for _, path := range []string{".skillshare/config.yaml", ".skillshare/logs/a.log", ".skillshare/trash/x", ".skillshare/backups/x"} {
		if !ignored(path) {
			t.Errorf("%s must be ignored", path)
		}
	}
	for _, path := range []string{".skillshare/skills/svc/templates/config.yaml", ".skillshare/skills/svc/logs/a.log"} {
		if ignored(path) {
			t.Errorf("%s must stay trackable", path)
		}
	}
}

func TestInitProject_ConfigLocal(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--config", "local", "--targets", "claude")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Config")

	// .gitignore should contain config.yaml (without trailing slash)
	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "config.yaml") {
		t.Errorf(".gitignore should contain config.yaml, got:\n%s", gitignore)
	}
	// config.yaml should NOT be listed as config.yaml/ (directory form)
	if strings.Contains(gitignore, "config.yaml/") {
		t.Errorf(".gitignore should not add trailing slash to config.yaml, got:\n%s", gitignore)
	}

	// config.yaml should still be generated
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "config.yaml")) {
		t.Error(".skillshare/config.yaml should exist")
	}

	// Output should mention config gitignored
	result.AssertAnyOutputContains(t, "gitignored: each developer manages own targets")
}

func TestInitProject_SharedRepoClone(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")

	// Simulate a git clone: .skillshare/skills/ exists + .gitignore has config.yaml, but no config.yaml
	skillshareDir := filepath.Join(projectRoot, ".skillshare")
	os.MkdirAll(filepath.Join(skillshareDir, "skills", "my-skill"), 0755)
	os.WriteFile(filepath.Join(skillshareDir, "skills", "my-skill", "SKILL.md"), []byte("# test"), 0644)
	os.WriteFile(filepath.Join(skillshareDir, ".gitignore"), []byte(
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\nlogs/\ntrash/\nconfig.yaml\n# END SKILLSHARE MANAGED\n",
	), 0644)

	// Run init -p WITHOUT --config local (simulating teammate clone)
	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "shared skills directory")

	// config.yaml should be generated with empty targets
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if strings.Contains(cfg, "claude") {
		t.Errorf("shared repo clone should have empty targets, got:\n%s", cfg)
	}
}

func TestInitProject_PartialRepair_WithTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")

	// Setup partial init: .skillshare/skills/ exists + .gitignore WITHOUT config.yaml
	skillshareDir := filepath.Join(projectRoot, ".skillshare")
	os.MkdirAll(filepath.Join(skillshareDir, "skills"), 0755)
	os.WriteFile(filepath.Join(skillshareDir, ".gitignore"), []byte(
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\nlogs/\ntrash/\n# END SKILLSHARE MANAGED\n",
	), 0644)

	// Run init -p --targets claude (non-interactive partial repair)
	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "repairing missing config")

	// config.yaml should contain claude target
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "claude") {
		t.Errorf("repaired config should contain claude target, got:\n%s", cfg)
	}
}

func TestInitProject_ConfigFlag_InvalidValue(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--config", "remote")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--config only supports 'local'")
}

func TestInitProject_ConfigFlag_MissingValue(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--config")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--config requires a value")
}

func TestInitProject_GitignoreIncludesLogsDirectory(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude")
	result.AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "logs/") {
		t.Errorf("project .gitignore should include logs/, got:\n%s", gitignore)
	}
}

func TestInitProject_Headless_AddsDetectedTools(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(filepath.Join(projectRoot, ".claude"), 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p")
	result.AssertSuccess(t)

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "claude") {
		t.Errorf("headless init -p should add detected tools, got:\n%s", cfg)
	}
}

// The agents folder appears with the first agent, not at init.
func TestInitProject_NoAgentsFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)

	result := sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "agents")) {
		t.Error("init -p should not create .skillshare/agents")
	}
}

// With no agents folder after init, the first agent install creates it.
func TestInitProject_FirstAgentInstallCreatesFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)
	sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude").AssertSuccess(t)

	repoDir := filepath.Join(sb.Home, "agent-repo")
	os.MkdirAll(filepath.Join(repoDir, "agents"), 0755)
	os.WriteFile(filepath.Join(repoDir, "agents", "my-agent.md"), []byte("# My Agent"), 0644)
	initGitRepo(t, repoDir)

	result := sb.RunCLIInDir(projectRoot, "install", "file://"+repoDir, "-p", "--yes")
	result.AssertSuccess(t)

	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "agents", "my-agent.md")) {
		t.Error("agent install should create .skillshare/agents/my-agent.md")
	}
}
