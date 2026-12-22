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
	dir := filepath.Join(root, ".skillshare")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	const managed = "# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\n/logs/\n/trash/\n/backups/\n/config.yaml\n# END SKILLSHARE MANAGED\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(managed), 0644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	result := sb.RunCLIInDir(root, "log", "-p", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, `"source_created":true`)
}

func TestLogProject_InitDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := t.TempDir()
	run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, args...) }
	run("init", "-p", "--targets", "claude").AssertSuccess(t)
	if err := os.Mkdir(filepath.Join(root, ".windsurf"), 0755); err != nil {
		t.Fatal(err)
	}
	run("init", "-p", "--discover", "--select", "windsurf", "--dry-run").AssertSuccess(t)
	run("init", "-p", "--discover", "--select", "windsurf").AssertSuccess(t)
	run("init", "-p", "--discover", "--select", "windsurf").AssertSuccess(t)

	result := run("log", "-p", "--json")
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
	run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, args...) }
	run("new", "preview", "-p", "--pattern", "none", "--dry-run").AssertSuccess(t)
	run("new", "plain", "-p", "--pattern", "none").AssertSuccess(t)
	run("new", "plain", "-p", "--pattern", "none").AssertFailure(t)
	run("new", "shared", "-g", "--pattern", "reviewer").AssertSuccess(t)

	for flag, name := range map[string]string{"-p": "plain", "-g": "shared"} {
		result := run("log", flag, "--json")
		result.AssertSuccess(t)
		if strings.Count(result.Stdout, `"cmd":"new"`) != 1 {
			t.Fatalf("expected one new entry for %s, got %s", flag, result.Stdout)
		}
		result.AssertOutputContains(t, `"name":"`+name+`"`)
		result.AssertOutputContains(t, `"status":"ok"`)
	}
}
