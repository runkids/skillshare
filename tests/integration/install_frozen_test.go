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
