//go:build !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// A file sync brings a tracked repo's new files to this machine without its
// .git, so git reports them as local edits (#1350).
func TestUpdate_TrackedRepoFilesAlreadySynced(t *testing.T) {
	for _, args := range [][]string{{"_synced"}, {"--all"}} {
		t.Run(args[0], func(t *testing.T) {
			sb, repo, work := syncedRepo(t)

			sb.RunCLI(append([]string{"update"}, args...)...).AssertSuccess(t)
			if got, want := testutil.RunGit(t, repo, "rev-parse", "HEAD"), testutil.RunGit(t, work, "rev-parse", "HEAD"); got != want {
				t.Errorf("head = %s, want upstream %s", got, want)
			}
			if status := testutil.RunGit(t, repo, "status", "--porcelain"); status != "" {
				t.Errorf("still dirty: %s", status)
			}
		})
	}
}

func TestUpdate_TrackedRepoSeparatesRealEdits(t *testing.T) {
	sb, repo, _ := syncedRepo(t)
	before := testutil.RunGit(t, repo, "rev-parse", "HEAD")
	sb.WriteFile(filepath.Join(repo, "notes.md"), "mine")

	check := sb.RunCLI("check", "_synced")
	check.AssertOutputContains(t, "uncommitted changes · 1 commit behind")
	check.AssertOutputContains(t, "skillshare update _synced")

	result := sb.RunCLI("update", "_synced")
	result.AssertFailure(t)
	result.AssertOutputContains(t, "?? notes.md\n")
	result.AssertOutputContains(t, "M my-skill/SKILL.md (already matches upstream)")
	if testutil.RunGit(t, repo, "rev-parse", "HEAD") != before || sb.ReadFile(filepath.Join(repo, "notes.md")) != "mine" {
		t.Error("a refused update changed the checkout")
	}

	dry := sb.RunCLI("update", "_synced", "--dry-run")
	dry.AssertOutputContains(t, "a dry run does not compare them with upstream")

	// A batch skips the repo, and must say so instead of only counting it.
	const reason = "uncommitted changes in repository; 1 of 2 already match upstream"
	sb.RunCLI("update", "_synced", "--json").AssertOutputContains(t, reason)
	setupCleanTrackedRepo(t, sb, "other")
	for _, args := range [][]string{{"--all"}, {"--all", "--json"}} {
		batch := sb.RunCLI(append([]string{"update"}, args...)...)
		batch.AssertSuccess(t)
		batch.AssertAnyOutputContains(t, reason)
	}
	if out := sb.RunCLI("update", "--all", "--dry-run").Stdout; strings.Count(out, "would run git pull") != 1 {
		t.Errorf("the dry run promises to update the edited repo:\n%s", out)
	}
}

// syncedRepo is a tracked repo one commit behind, holding upstream's files.
func syncedRepo(t *testing.T) (sb *testutil.Sandbox, repo, work string) {
	t.Helper()
	sb = testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	setupGlobalConfig(sb)
	repo = filepath.Join(sb.SourcePath, setupCleanTrackedRepo(t, sb, "synced"))
	work = filepath.Join(sb.Root, "synced-work")
	sb.WriteFile(filepath.Join(repo, "my-skill", "SKILL.md"), sb.ReadFile(filepath.Join(work, "my-skill", "SKILL.md")))
	return sb, repo, work
}
