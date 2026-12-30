//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestPiRoamTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("init", "--no-copy", "--no-git", "--no-skill", "--targets", "pi-roam", "-g").AssertSuccess(t)
	skill := map[string]string{"SKILL.md": "---\nname: plain\ndescription: Example\n---\n# Plain"}
	sb.CreateSkill("plain", skill)
	sb.RunCLI("sync", "--dry-run", "-g").AssertSuccess(t)
	if sb.FileExists(filepath.Join(sb.Home, ".config", "pi", "skills", "plain")) {
		t.Fatal("preview wrote skill")
	}
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(sb.Home, ".config", "pi", "skills", "plain")) || sb.FileExists(filepath.Join(sb.Home, ".pi", "agent", "skills", "plain")) {
		t.Fatal("expected global skill only in Roam")
	}
	root := filepath.Join(sb.Root, "shop")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("project", "add", root, "--target", "pi,pi-roam").AssertSuccess(t)
	sb.RunCLI("project", "show", "shop", "--json").AssertOutputContains(t, "pi-roam")
	sb.RunCLI("project", "sync", "shop").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(root, ".pi", "skills", "plain")) || sb.FileExists(filepath.Join(root, ".skillshare", "config.yaml")) {
		t.Fatal("expected registered project delivery without project config")
	}
	sb.RunCLI("project", "edit", "shop", "--target", "pi-roam").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(root, ".pi", "skills", "plain")) {
		t.Fatal("removing Pi disconnected Roam")
	}
	team := filepath.Join(sb.Root, "team")
	if err := os.Mkdir(team, 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(team, "init", "-p", "--targets", "pi-roam").AssertSuccess(t)
	sb.CreateProjectSkill(team, "plain", skill)
	sb.RunCLIInDir(team, "sync", "-p").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(team, ".pi", "skills", "plain")) {
		t.Fatal("no project delivery")
	}
}

func TestPiRoamDiscover(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := t.TempDir()
	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	if err := os.Mkdir(filepath.Join(root, ".pi"), 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "init", "-p", "--discover", "--select", "pi-roam").AssertSuccess(t)
	cfg, err := config.LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Targets) != 2 || cfg.Targets[1].Name != "pi-roam" {
		t.Fatalf("wrong targets: %+v", cfg.Targets)
	}
}
