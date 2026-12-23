//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestLogProject_ShowsEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "log", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No operation")
}

func TestLogProject_AfterSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")

	// Create a skill so sync has something to do
	sb.CreateProjectSkill(projectRoot, "log-test-skill", map[string]string{
		"SKILL.md": "# Log Test Skill",
	})

	// Run sync first to generate a log entry
	syncResult := sb.RunCLIInDir(projectRoot, "sync", "-p")
	syncResult.AssertSuccess(t)

	// Check log shows the sync entry
	result := sb.RunCLIInDir(projectRoot, "log", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "sync")
}

func TestLogProject_InitCreatesMissingSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := t.TempDir()
	sb.WriteFile(filepath.Join(root, ".skillshare", ".gitignore"), "/config.yaml\n")

	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	result := sb.RunCLIInDir(root, "log", "-p", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, `"source_created":true`)
}

func TestLogProject_InitDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := t.TempDir()
	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	if err := os.Mkdir(filepath.Join(root, ".windsurf"), 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "init", "-p", "--discover", "--select", "windsurf", "--dry-run").AssertSuccess(t)
	sb.RunCLIInDir(root, "init", "-p", "--discover", "--select", "windsurf").AssertSuccess(t)
	sb.RunCLIInDir(root, "init", "-p", "--discover", "--select", "windsurf").AssertSuccess(t)

	result := sb.RunCLIInDir(root, "log", "-p", "--json")
	result.AssertSuccess(t)
	if strings.Count(result.Stdout, `"cmd":"init"`) != 2 || strings.Count(result.Stdout, `"targets_added":1`) != 2 {
		t.Fatalf("expected one init and one discovery adding a target each, got %s", result.Stdout)
	}
}

func TestLogProject_NewScopes(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig("source: " + sb.SourcePath + "\n")
	root := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(root, "new", "preview", "-p", "--pattern", "none", "--dry-run").AssertSuccess(t)
	sb.RunCLIInDir(root, "new", "plain", "-p", "--pattern", "none").AssertSuccess(t)
	sb.RunCLIInDir(root, "new", "plain", "-p", "--pattern", "none").AssertFailure(t)
	sb.RunCLIInDir(root, "new", "shared", "-g", "--pattern", "reviewer").AssertSuccess(t)

	for flag, name := range map[string]string{"-p": "plain", "-g": "shared"} {
		result := sb.RunCLIInDir(root, "log", flag, "--json")
		result.AssertSuccess(t)
		if strings.Count(result.Stdout, `"cmd":"new"`) != 1 {
			t.Fatalf("expected one new entry for %s, got %s", flag, result.Stdout)
		}
		result.AssertOutputContains(t, `"name":"`+name+`"`)
		result.AssertOutputContains(t, `"status":"ok"`)
	}
}
