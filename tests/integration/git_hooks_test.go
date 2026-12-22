//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/hooks"
	"skillshare/internal/testutil"
)

func TestGitHooksCLILifecycle(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	gitConfigPath := filepath.Join(sb.Home, "custom.gitconfig")
	if runtime.GOOS != "windows" {
		aliasedHome := filepath.Join(sb.Root, "home-alias")
		sb.CreateSymlink(sb.Home, aliasedHome)
		gitConfigPath = filepath.Join(aliasedHome, "custom.gitconfig")
	}
	sb.SetEnv("GIT_CONFIG_GLOBAL", gitConfigPath)
	sb.SetEnv("GIT_CONFIG_SYSTEM", filepath.Join(sb.Home, "system.gitconfig"))
	sb.SetEnv("GIT_CONFIG_NOSYSTEM", "1")
	path := filepath.Join(sb.Root, "git-entry.yaml")
	sb.WriteFile(path, "bindings:\n  git:\n    commands:\n      check:\n        events: [pre-commit]\n        command: '{files}/check.sh'\n    files:\n      check.sh: |\n        #!/bin/sh\n        exit 0\n")
	file := filepath.Join(sb.Home, ".config", "git", "skillshare", "hooks.gitconfig")
	sb.RunCLI("hooks", "add", "guard", "--file", path, "-g").AssertSuccess(t)
	sb.RunCLI("hooks", "sync", "--dry-run", "-g").AssertSuccess(t)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("source-only add or preview published hooks")
	}
	sb.RunCLI("hooks", "sync", "-g").AssertSuccess(t)
	list := sb.RunCLI("hooks", "list", "--json", "-g")
	list.AssertSuccess(t)
	var inv hooks.Inventory
	if err := json.Unmarshal([]byte(list.Stdout), &inv); err != nil {
		t.Fatal(err)
	}
	// Destinations resolve existing parent aliases before reporting their target.
	resolvedHome, err := filepath.EvalSymlinks(sb.Home)
	if err != nil {
		t.Fatal(err)
	}
	if inv.Git == nil || !inv.Git.Include.Owned || inv.Git.Include.Target != filepath.Join(resolvedHome, "custom.gitconfig") {
		t.Fatalf("CLI inventory: %+v", inv.Git)
	}
	sb.RunCLI("hooks", "disable", "guard", "--sync", "-g").AssertSuccess(t)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("disable did not remove owned hooks file")
	}
	sb.RunCLI("hooks", "enable", "guard", "--sync", "-g").AssertSuccess(t)
	r := sb.RunCLI("hooks", "remove", "guard", "--keep-files", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "cannot keep files")
	r = sb.RunCLI("hooks", "import", "--from", "git", "-g")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "not supported yet")
	sb.RunCLI("hooks", "remove", "guard", "--sync", "-g").AssertSuccess(t)
	// Project mode publishes only in common-dir config. Repository initialization
	// runs before any hooks are present and never creates a commit.
	root := filepath.Join(sb.Root, "repo")
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets: []\n")
	cmd := exec.Command("git", "init", "--quiet", root)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+filepath.Join(sb.Home, "custom.gitconfig"), "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init: %v %s", err, out)
	}
	sb.RunCLIInDir(root, "hooks", "add", "guard", "--file", path, "--sync", "-p").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(filepath.Join(root, ".git", "config")), "skillshare/hooks.gitconfig") {
		t.Fatal("project include missing")
	}
	sb.RunCLIInDir(root, "hooks", "remove", "guard", "--sync", "-p").AssertSuccess(t)
}

func TestGitHooksCLIReportsRemovedWorktree(t *testing.T) {
	t.Run("replace", func(t *testing.T) { testGitHooksRemovedWorktree(t, false) })
	t.Run("delete then add", func(t *testing.T) { testGitHooksRemovedWorktree(t, true) })
}

func testGitHooksRemovedWorktree(t *testing.T, deleteFile bool) {
	t.Run("remove", func(t *testing.T) { testGitHooksTakeover(t, deleteFile, false) })
	t.Run("recreate", func(t *testing.T) { testGitHooksTakeover(t, deleteFile, true) })
}

func testGitHooksTakeover(t *testing.T, deleteFile, recreate bool) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	t.Setenv("HOME", sb.Home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := filepath.Join(sb.Root, "repo")
	linked := filepath.Join(sb.Root, "linked")
	testutil.RunGit(t, sb.Root, "init", root)
	testutil.ConfigureGitUser(t, root)
	testutil.RunGit(t, root, "commit", "--allow-empty", "-m", "init")
	testutil.RunGit(t, root, "worktree", "add", "-b", "linked", linked)
	owner := filepath.Join(linked, ".skillshare", "config.yaml")
	sb.WriteFile(owner, "targets: []\n")
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets: []\n")
	entry := filepath.Join(sb.Root, "entry.yaml")
	sb.WriteFile(entry, "bindings:\n  git:\n    commands:\n      demo:\n        events: [post-commit]\n        command: echo demo\n")
	sb.RunCLIInDir(linked, "hooks", "add", "demo", "-p", "--file", entry, "--sync").AssertSuccess(t)
	testutil.RunGit(t, root, "worktree", "remove", "--force", linked)

	file := filepath.Join(root, ".git", "skillshare", "hooks.gitconfig")
	config := filepath.Join(root, ".git", "config")
	before := map[string]string{file: sb.ReadFile(file), config: sb.ReadFile(config)}
	for _, command := range []string{"list", "sync"} {
		r := sb.RunCLIInDir(root, "hooks", command, "-p")
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, file)
		r.AssertAnyOutputContains(t, owner)
		r.AssertAnyOutputContains(t, "--replace")
		for path, content := range before {
			if sb.ReadFile(path) != content {
				t.Fatalf("%s modified %s", command, path)
			}
		}
	}
	args := []string{"hooks", "add", "demo", "-p", "--file", entry, "--sync"}
	if deleteFile {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	} else {
		args = append(args, "--replace")
	}
	sb.RunCLIInDir(root, args...).AssertSuccess(t)
	r := sb.RunCLIInDir(root, "hooks", "list", "-p")
	r.AssertSuccess(t)
	if strings.Contains(r.Stdout+r.Stderr, owner) {
		t.Fatal("still warned about the removed worktree after takeover")
	}
	if !strings.Contains(sb.ReadFile(config), "skillshare/hooks.gitconfig") {
		t.Fatal("project include missing after takeover")
	}
	if !recreate {
		sb.RunCLIInDir(root, "hooks", "remove", "demo", "--sync", "-p").AssertSuccess(t)
		if strings.Contains(sb.ReadFile(config), "skillshare/hooks.gitconfig") {
			t.Fatal("project include remained after removing the main checkout's hook")
		}
		return
	}

	testutil.RunGit(t, root, "worktree", "add", linked, "linked")
	sb.WriteFile(owner, "targets: []\n")
	before = map[string]string{file: sb.ReadFile(file), config: sb.ReadFile(config)}
	r = sb.RunCLIInDir(linked, "hooks", "sync", "-p")
	for path, content := range before {
		if sb.ReadFile(path) != content {
			t.Errorf("sync in recreated worktree modified %s", path)
		}
	}
	r.AssertSuccess(t)
}
