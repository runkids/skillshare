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

func TestInstallBranch_TrackedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	// Create bare repo with two branches
	remoteRepo := filepath.Join(sb.Root, "remote-repo.git")
	gitInit(t, remoteRepo, true)

	// Clone, create content on main, push
	workDir := filepath.Join(sb.Root, "work")
	gitClone(t, remoteRepo, workDir)
	if err := os.MkdirAll(filepath.Join(workDir, "main-skill"), 0755); err != nil {
		t.Fatalf("mkdir main-skill: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "main-skill", "SKILL.md"), []byte("---\nname: main-skill\n---\n# Main branch skill"), 0644); err != nil {
		t.Fatalf("write main-skill: %v", err)
	}
	gitAddCommit(t, workDir, "add main-skill")
	gitPush(t, workDir)

	// Create 'dev' branch with different skill
	cmd := exec.Command("git", "checkout", "-b", "dev")
	cmd.Dir = workDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git checkout -b dev: %s %v", out, err)
	}
	if err := os.MkdirAll(filepath.Join(workDir, "dev-skill"), 0755); err != nil {
		t.Fatalf("mkdir dev-skill: %v", err)
	}
	if err := os.WriteFile(filepath.Join(workDir, "dev-skill", "SKILL.md"), []byte("---\nname: dev-skill\n---\n# Dev branch skill"), 0644); err != nil {
		t.Fatalf("write dev-skill: %v", err)
	}
	gitAddCommit(t, workDir, "add dev-skill")
	pushCmd := exec.Command("git", "push", "origin", "dev")
	pushCmd.Dir = workDir
	if out, err := pushCmd.CombinedOutput(); err != nil {
		t.Fatalf("git push origin dev: %s %v", out, err)
	}

	// Install tracked repo from dev branch with explicit name
	result := sb.RunCLI("install", "file://"+remoteRepo, "--track", "--branch", "dev", "--name", "test-repo", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "dev-skill")

	// Verify dev-skill exists
	devSkillPath := filepath.Join(sb.SourcePath, "_test-repo", "dev-skill", "SKILL.md")
	if _, err := os.Stat(devSkillPath); err != nil {
		t.Errorf("dev-skill should exist at %s: %v", devSkillPath, err)
	}

	// Verify main-skill also exists (it's on dev branch too since dev branched from main)
	mainSkillPath := filepath.Join(sb.SourcePath, "_test-repo", "main-skill", "SKILL.md")
	if _, err := os.Stat(mainSkillPath); err != nil {
		t.Errorf("main-skill should exist at %s: %v", mainSkillPath, err)
	}

	// Verify branch is written to .metadata.json
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	entry := store.Get("_test-repo")
	if entry == nil {
		t.Fatal("expected metadata entry for _test-repo")
	}
	if entry.Branch != "dev" {
		t.Errorf("metadata branch = %q, want %q", entry.Branch, "dev")
	}
}

func TestInstallBranch_FlagParsing(t *testing.T) {
	t.Run("rejects --branch without value", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

		result := sb.RunCLI("install", "github.com/owner/repo", "--branch")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "--branch requires a value")
	})

	t.Run("rejects --branch with local path", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

		localSkill := sb.CreateSkill("my-skill", map[string]string{
			"SKILL.md": "---\nname: my-skill\n---\n# Content",
		})

		result := sb.RunCLI("install", localSkill, "--branch", "dev")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "--branch can only be used with git")
	})

	t.Run("rejects empty --branch value", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

		result := sb.RunCLI("install", "github.com/owner/repo", "--branch", "  ")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "--branch requires a non-empty value")
	})
}

func TestInstallBranch_RegularInstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	// Create bare repo with two branches
	remoteRepo := filepath.Join(sb.Root, "regular-repo.git")
	gitInit(t, remoteRepo, true)

	workDir := filepath.Join(sb.Root, "work-regular")
	gitClone(t, remoteRepo, workDir)

	// main branch: one skill
	os.MkdirAll(filepath.Join(workDir, "alpha"), 0755)
	os.WriteFile(filepath.Join(workDir, "alpha", "SKILL.md"), []byte("---\nname: alpha\n---\n# Alpha"), 0644)
	gitAddCommit(t, workDir, "add alpha")
	gitPush(t, workDir)

	// feature branch: additional skill
	cmd := exec.Command("git", "checkout", "-b", "feature")
	cmd.Dir = workDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git checkout -b feature: %s %v", out, err)
	}
	os.MkdirAll(filepath.Join(workDir, "beta"), 0755)
	os.WriteFile(filepath.Join(workDir, "beta", "SKILL.md"), []byte("---\nname: beta\n---\n# Beta"), 0644)
	gitAddCommit(t, workDir, "add beta")
	pushCmd := exec.Command("git", "push", "origin", "feature")
	pushCmd.Dir = workDir
	if out, err := pushCmd.CombinedOutput(); err != nil {
		t.Fatalf("git push origin feature: %s %v", out, err)
	}

	// Install from feature branch with --all
	result := sb.RunCLI("install", "file://"+remoteRepo, "--branch", "feature", "--all", "--skip-audit")
	result.AssertSuccess(t)

	// Both alpha and beta should be installed (feature branch has both)
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "alpha", "SKILL.md")); err != nil {
		t.Error("alpha skill should be installed")
	}
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "beta", "SKILL.md")); err != nil {
		t.Error("beta skill should be installed")
	}
}

func TestInstallBranch_UpdatePreservesBranch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	// Create bare repo
	remoteRepo := filepath.Join(sb.Root, "update-repo.git")
	gitInit(t, remoteRepo, true)

	workDir := filepath.Join(sb.Root, "work-update")
	gitClone(t, remoteRepo, workDir)
	os.MkdirAll(filepath.Join(workDir, "updatable"), 0755)
	os.WriteFile(filepath.Join(workDir, "updatable", "SKILL.md"), []byte("---\nname: updatable\n---\n# V1"), 0644)
	gitAddCommit(t, workDir, "v1")
	gitPush(t, workDir)

	// Create dev branch
	cmd := exec.Command("git", "checkout", "-b", "dev")
	cmd.Dir = workDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("checkout -b dev: %s %v", out, err)
	}
	pushCmd := exec.Command("git", "push", "origin", "dev")
	pushCmd.Dir = workDir
	if out, err := pushCmd.CombinedOutput(); err != nil {
		t.Fatalf("push dev: %s %v", out, err)
	}

	// Install from dev branch using explicit subdir notation (file:///repo//updatable)
	// so meta.Source is a valid re-installable URL.
	result := sb.RunCLI("install", "file://"+remoteRepo+"//updatable", "--branch", "dev", "--skip-audit")
	result.AssertSuccess(t)

	// Verify branch is persisted in metadata
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	entry := store.Get("updatable")
	if entry == nil {
		t.Fatal("expected metadata entry for updatable")
	}
	if entry.Branch != "dev" {
		t.Errorf("entry.Branch = %q, want %q", entry.Branch, "dev")
	}

	// Push update on dev branch only
	os.WriteFile(filepath.Join(workDir, "updatable", "SKILL.md"), []byte("---\nname: updatable\n---\n# V2 dev"), 0644)
	gitAddCommit(t, workDir, "v2 on dev")
	pushCmd = exec.Command("git", "push", "origin", "dev")
	pushCmd.Dir = workDir
	if out, err := pushCmd.CombinedOutput(); err != nil {
		t.Fatalf("push dev v2: %s %v", out, err)
	}

	// Update should pull from dev branch (not main)
	updateResult := sb.RunCLI("update", "updatable", "--skip-audit")
	updateResult.AssertSuccess(t)

	// Verify content is V2 dev
	content, err := os.ReadFile(filepath.Join(sb.SourcePath, "updatable", "SKILL.md"))
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	if !strings.Contains(string(content), "V2 dev") {
		t.Errorf("expected V2 dev content, got: %s", content)
	}
}

func TestUpdate_TrackedBranchNoLongerOnOrigin(t *testing.T) {
	for _, clone := range []string{"single branch", "full"} {
		t.Run(clone, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			remote := testutil.SetupBareRemoteRepo(t, sb.Root)
			testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"guide/SKILL.md": "---\nname: guide\ndescription: Write notes\n---\n# Guide\n"})
			args := []string{"install", "file://" + remote, "--track", "--name", "team"}
			sb.RunCLI(args...).AssertSuccess(t)
			repo := filepath.Join(sb.SourcePath, "_team")
			rel, err := filepath.Rel(repo, remote)
			if err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, repo, "remote", "set-url", "origin", filepath.ToSlash(rel))
			if clone == "full" {
				testutil.RunGit(t, repo, "config", "--replace-all", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
			} else {
				testutil.RunGit(t, repo, "tag", "main") // rev-parse --abbrev-ref HEAD would report heads/main
			}
			fetch := testutil.RunGit(t, repo, "config", "--get-all", "remote.origin.fetch")
			testutil.RunGit(t, remote, "branch", "trunk", "refs/heads/main")
			testutil.RunGit(t, remote, "symbolic-ref", "HEAD", "refs/heads/trunk")
			// A changed default isn't an error if the tracked branch still exists.
			sb.RunCLI("update", "_team").AssertSuccess(t)
			if clone == "full" {
				sb.RunCLI("update", "_team", "--force").AssertSuccess(t)
			}
			testutil.RunGit(t, remote, "branch", "-D", "main")

			refused := func(flags ...string) {
				t.Helper()
				r := sb.RunCLI(append([]string{"update", "_team"}, flags...)...)
				r.AssertFailure(t)
				r.AssertAnyOutputContains(t, "origin no longer has tracked branch \"main\"")
				r.AssertAnyOutputContains(t, "default branch is \"trunk\"")
				r.AssertOutputNotContains(t, "try --force")
				r.AssertOutputNotContains(t, "discard them and update")
			}
			refused() // the reporter's clean checkout
			file := filepath.Join(repo, "guide", "SKILL.md")
			sb.WriteFile(file, "my local edit")
			refused()
			refused("--force")
			if got := sb.ReadFile(file); got != "my local edit" {
				t.Fatalf("failed update changed the local edit: %q", got)
			}
			if branch := testutil.RunGit(t, repo, "branch", "--show-current"); branch != "main" {
				t.Fatalf("checkout switched to %q", branch)
			}
			if got := testutil.RunGit(t, repo, "config", "--get-all", "remote.origin.fetch"); got != fetch {
				t.Fatalf("changed the checkout's fetch rules: %q, want %q", got, fetch)
			}
			sb.RunCLI(append(args, "--force")...).AssertSuccess(t)
			store, err := install.LoadMetadata(sb.SourcePath)
			if err != nil {
				t.Fatal(err)
			}
			if entry := store.Get("_team"); entry == nil || entry.Branch != "trunk" {
				t.Fatalf("stored branch after reinstall: %+v", entry)
			}
			sb.RunCLI("update", "_team").AssertSuccess(t)
		})
	}
}

// A tag at a different revision can pass the agent's update precheck after
// the branch it tracks is gone. Don't turn the failed pull into "up-to-date".
func TestUpdate_TrackedAgentBranchNoLongerOnOrigin(t *testing.T) {
	a := newAgentTeam(t)
	old := testutil.RunGit(t, a.org, "branch", "--show-current")
	testutil.RunGit(t, a.org, "branch", "-m", old, old+"-next")
	a.change(a.org, "reviewer.md", "# Revised upstream reviewer\n")
	testutil.RunGit(t, a.org, "tag", old)

	r := a.sb.RunCLIInDir(a.ann, "update", "agents", "_org/reviewer", "-p", "--json")
	r.AssertFailure(t)
	r.AssertOutputContains(t, `"status": "failed"`)
	r.AssertOutputContains(t, "origin no longer has tracked branch")
	r.AssertOutputNotContains(t, "up-to-date")
}
