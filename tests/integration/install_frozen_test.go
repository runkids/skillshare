//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

func frozenLockPath(project string) string {
	return filepath.Join(project, ".skillshare", install.LockFileName)
}

func frozenStatus(t *testing.T, stdout string) string {
	t.Helper()
	list, _ := parseJSON(t, stdout)["frozen"].([]any)
	if len(list) != 1 {
		t.Fatalf("want one frozen record, got %v", list)
	}
	return list[0].(map[string]any)["status"].(string)
}

// A fresh checkout gets the locked commit even after upstream moved, and the
// lockfile stays byte for byte as committed.
func TestInstallFrozen_InstallsAtLockedCommitAndKeepsLock(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	bump("v2")
	before := sb.ReadFile(frozenLockPath(other))

	first := sb.RunCLIInDir(other, "install", "-p", "--frozen")
	first.AssertSuccess(t)
	first.AssertRowContains(t, "demo", "installed at locked commit")
	if body := skillBody(t, other); !strings.Contains(body, "# v1") {
		t.Fatalf("frozen install did not use the locked commit:\n%s", body)
	}
	second := sb.RunCLIInDir(other, "install", "-p", "--frozen")
	second.AssertSuccess(t)
	second.AssertRowContains(t, "demo", "matches lock")
	if after := sb.ReadFile(frozenLockPath(other)); after != before {
		t.Fatalf("lockfile changed under --frozen:\n%s\nwas:\n%s", after, before)
	}
}

func TestInstallFrozen_EditedSkillFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
	sb.WriteFile(filepath.Join(other, ".skillshare", "skills", "demo", "SKILL.md"), "---\nname: demo\n---\n# edited\n")
	before := sb.ReadFile(frozenLockPath(other))

	result := sb.RunCLIInDir(other, "install", "-p", "--frozen", "--json")

	result.AssertExitCode(t, 1)
	if got := frozenStatus(t, result.Stdout); got != string(install.FrozenTreeDiffers) {
		t.Fatalf("status = %q, want tree_differs", got)
	}
	if after := sb.ReadFile(frozenLockPath(other)); after != before {
		t.Fatal("lockfile changed after a failed --frozen install")
	}

	sb.WriteProjectConfig(other, `targets:
  - claude
skills:
  - name: demo
    source: `+source+`
  - name: gone
    source: ./vendor/gone
`)

	result = sb.RunCLIInDir(other, "install", "-p", "--frozen", "--json")
	result.AssertExitCode(t, 1)
	msg := parseJSON(t, result.Stdout)["error"].(string)
	if !strings.Contains(msg, "gone: source path does not exist") || !strings.Contains(msg, "1 of 1 skill differ from .skillshare/skills.lock.json") {
		t.Fatalf("unexpected mixed failure: %s", msg)
	}

	text := sb.RunCLIInDir(other, "install", "-p", "--frozen")
	text.AssertExitCode(t, 1)
	out := text.Output()
	if !strings.Contains(out, "Local install failed: gone: source path does not exist") || !strings.Contains(out, "Lock mismatch · 1 of 1 skill") {
		t.Fatalf("unexpected mixed failure output: %s", out)
	}
	entries, err := oplog.Read(config.ProjectConfigPath(other), oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("oplog = %+v, %v", entries, err)
	}
	if got := entries[0].Args["frozen_mismatched"]; !reflect.DeepEqual(got, []any{"demo"}) {
		t.Errorf("frozen_mismatched = %v, want only demo", got)
	}
}

func TestInstallFrozen_SkillMissingFromLockFailsBeforeInstalling(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	if err := os.Remove(frozenLockPath(other)); err != nil {
		t.Fatal(err)
	}

	result := sb.RunCLIInDir(other, "install", "-p", "--frozen")

	result.AssertFailure(t)
	result.AssertRowContains(t, "demo", "not in .skillshare/skills.lock.json")
	if sb.FileExists(filepath.Join(other, ".skillshare", "skills", "demo")) || sb.FileExists(frozenLockPath(other)) {
		t.Fatal("a failed --frozen install must not install skills or write the lockfile")
	}
}

func TestInstallFrozen_RejectsSourceArgument(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(project, "install", "some/repo", "-p", "--frozen")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "cannot be used with a source argument")
}

func TestInstallFrozen_RejectsGlobalMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(project, "install", "-g", "--frozen")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "global mode has none")
}

// A copy behind the lock is a mismatch in text mode too: --frozen must not
// move it, which would overwrite local edits, and then report a pass.
func TestInstallFrozen_ExistingCopyAtOtherCommitFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	bump("v2")
	sb.RunCLIInDir(project, "update", "demo", "-p").AssertSuccess(t)
	sb.WriteFile(frozenLockPath(other), sb.ReadFile(frozenLockPath(project)))
	const edited = "---\nname: demo\n---\n# Local edit\n"
	skill := filepath.Join(other, ".skillshare", "skills", "demo", "SKILL.md")
	sb.WriteFile(skill, edited)

	result := sb.RunCLIInDir(other, "install", "-p", "--frozen")

	result.AssertFailure(t)
	result.AssertRowContains(t, "demo", "not at the locked commit")
	if got := sb.ReadFile(skill); got != edited {
		t.Fatalf("--frozen overwrote the local copy:\n%s", got)
	}
	entries, err := oplog.Read(config.ProjectConfigPath(other), oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("oplog = %+v, %v", entries, err)
	}
	if entries[0].Args["frozen"] != true || entries[0].Args["frozen_mismatched"] == nil {
		t.Errorf("oplog args = %v, want frozen and frozen_mismatched", entries[0].Args)
	}
}

func TestInstallFrozen_FailedLocalInstallFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	sb.WriteProjectConfig(project, `targets:
  - claude
skills:
  - name: gone
    source: `+filepath.Join(sb.Root, "does-not-exist")+`
`)

	result := sb.RunCLIInDir(project, "install", "-p", "--frozen", "--json")

	result.AssertExitCode(t, 1)
	if got := frozenStatus(t, result.Stdout); got != string(install.FrozenInstallFailed) {
		t.Fatalf("status = %q, want install_failed", got)
	}
	want := "gone: source path does not exist: " + filepath.Join(sb.Root, "does-not-exist")
	msg := parseJSON(t, result.Stdout)["error"].(string)
	if !strings.Contains(msg, want) || strings.Contains(strings.ToLower(strings.ReplaceAll(msg, sb.Root, "")), "lock") {
		t.Fatalf("unexpected local failure: %s", msg)
	}

	text := sb.RunCLIInDir(project, "install", "-p", "--frozen")
	text.AssertExitCode(t, 1)
	out := text.Output()
	if !strings.Contains(out, want) || strings.Contains(strings.ToLower(strings.ReplaceAll(out, sb.Root, "")), "lock") {
		t.Fatalf("unexpected local failure output: %s", out)
	}
}

func TestInstallFrozen_NeverInitializesProject(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := filepath.Join(sb.Root, "bare")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	result := sb.RunCLIInDir(dir, "install", "-p", "--frozen")

	result.AssertFailure(t)
	if sb.FileExists(filepath.Join(dir, ".skillshare", "config.yaml")) {
		t.Fatal("--frozen created a project config")
	}
}

// A tracked repo has no tree hash to compare, but local changes in its
// checkout still make it differ from what was locked.
func TestInstallFrozen_DirtyTrackedRepoFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	repo := strings.TrimSuffix(source, "//skills/demo")
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", repo, "--track", "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
	checkout, _ := filepath.Glob(filepath.Join(other, ".skillshare", "skills", "_*"))
	if len(checkout) != 1 {
		t.Fatalf("want one tracked checkout, got %v", checkout)
	}
	sb.WriteFile(filepath.Join(checkout[0], "skills", "demo", "SKILL.md"), "# edited\n")

	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertFailure(t)
}

// A tracked repo restored after upstream moved on sits at the pin, so a
// fresh checkout passes.
func TestInstallFrozen_TrackedRepoPassesAfterUpstreamMoves(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	repo := strings.TrimSuffix(source, "//skills/demo")
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", repo, "--track", "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	bump("v2")

	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
}

// A skill that is a whole repository has no tree hash in the lock; an edit to
// it still fails.
func TestInstallFrozen_EditedWholeRepoSkillFails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	remote := filepath.Join(sb.Root, "whole.git")
	testutil.RunGit(t, "", "init", "--bare", "--initial-branch=main", remote)
	seed := filepath.Join(sb.Root, "seed-whole")
	testutil.RunGit(t, "", "clone", remote, seed)
	testutil.ConfigureGitUser(t, seed)
	sb.WriteFile(filepath.Join(seed, "SKILL.md"), "---\nname: whole\n---\n# v1\n")
	testutil.RunGit(t, seed, "add", ".")
	testutil.RunGit(t, seed, "commit", "-m", "v1")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", "file://"+remote, "-p", "--name", "whole").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
	sb.WriteFile(filepath.Join(other, ".skillshare", "skills", "whole", "SKILL.md"), "---\nname: whole\n---\n# edited\n")

	result := sb.RunCLIInDir(other, "install", "-p", "--frozen", "--json")
	result.AssertFailure(t)
	if got := frozenStatus(t, result.Stdout); got != string(install.FrozenTreeDiffers) {
		t.Fatalf("status = %q, want %q", got, install.FrozenTreeDiffers)
	}
}

// Real projects are git repositories with uncommitted work; that is not a
// change to the skills. Project mode is also found without -p.
func TestInstallFrozen_ProjectGitRepoWithUncommittedFilesPasses(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	testutil.RunGit(t, other, "init", "--initial-branch=main")
	sb.WriteFile(filepath.Join(other, "notes.txt"), "work in progress\n")
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)

	result := sb.RunCLIInDir(other, "install", "--frozen")
	result.AssertSuccess(t)
	result.AssertRowContains(t, "demo", "matches lock")
}

// A teammate replaced one skill with another. This machine still has the old
// copy; --frozen installs the new one and must not declare the old one again,
// which would leave config.yaml out of step with the lock.
func TestInstallFrozen_KeepsConfigAsCommitted(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)

	sb.RunCLIInDir(project, "uninstall", "demo", "-p", "--force").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", strings.Replace(source, "skills/demo", "skills/other", 1), "-p").AssertSuccess(t)
	teammate(t, sb, project)
	cfg := filepath.Join(other, ".skillshare", "config.yaml")
	before := sb.ReadFile(cfg)

	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
	if after := sb.ReadFile(cfg); after != before {
		t.Fatalf("config.yaml changed under --frozen:\n%s\nwas:\n%s", after, before)
	}
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
}

// The initial install records the upstream folder, not the SKILL.md display
// name. Replaying that record must restore the very same path and bytes.
func TestInstallProject_ReplaysDottedSkillDirectory(t *testing.T) {
	const body = "---\nname: transformers-js\ndescription: Write notes\n---\n# Example\n"
	for _, tc := range []struct {
		name    string
		grouped bool
		frozen  bool
	}{
		{"single", false, false}, {"single frozen", false, true},
		{"grouped", true, false}, {"grouped frozen", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			remote := testutil.SetupBareRemoteRepo(t, sb.Root)
			testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{
				"skills/transformers.js/SKILL.md": body,
				"skills/plain/SKILL.md":           "# Plain\n",
			})
			project := sb.SetupProjectDir("claude")
			args := []string{"install", "-p", "file://" + remote}
			if tc.grouped {
				args = append(args, "--all") // two records sharing a repo and commit
			} else {
				args = append(args, "--skill", "transformers.js")
			}
			sb.RunCLIInDir(project, args...).AssertSuccess(t)
			skill := filepath.Join(".skillshare", "skills", "transformers.js", "SKILL.md")
			if got := sb.ReadFile(filepath.Join(project, skill)); got != body {
				t.Fatal("initial install did not preserve the skill directory and bytes")
			}
			other := teammate(t, sb, project)
			before := sb.ReadFile(frozenLockPath(other))
			args = []string{"install", "-p"}
			if tc.frozen {
				args = append(args, "--frozen")
			}
			sb.RunCLIInDir(other, args...).AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(other, skill)); got != body {
				t.Errorf("restored skill = %q; want the original bytes at the dotted path", got)
			}
			if after := sb.ReadFile(frozenLockPath(other)); after != before {
				t.Error("replay changed the committed lock")
			}
		})
	}
}
