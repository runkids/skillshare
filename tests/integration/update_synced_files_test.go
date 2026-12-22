//go:build !online

package integration

import (
	"encoding/json"
	"os"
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
		current := sb.RunCLI("update", "--all", "--json")
		var counts struct {
			UpToDate int `json:"up_to_date"`
			Skipped  int `json:"skipped"`
		}
		if err := json.Unmarshal([]byte(current.Stdout), &counts); err != nil || counts.UpToDate != 1 || counts.Skipped != 1 {
			t.Fatalf("unexpected counts: %s", current.Stdout)
		}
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

func withoutGit(t *testing.T) (*testutil.Sandbox, string, string) {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	setupGlobalConfig(sb)
	work := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, work, "main", map[string]string{"my-skill/SKILL.md": "# Skill", ".gitignore": "ignored.txt\n", "README.md": "notes"})
	sb.RunCLI("install", "file://"+work, "--track", "--name", "_copy", "-g").AssertSuccess(t)
	repo := filepath.Join(sb.SourcePath, "_copy")
	if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
	return sb, repo, work
}

func TestInstallRestoreGit(t *testing.T) {
	sb, repo, work := withoutGit(t)
	for _, args := range [][]string{{"check", "_copy"}, {"update", "_copy"}, {"update", "--all"}} {
		sb.RunCLI(args...).AssertAnyOutputContains(t, "Git data (.git) is missing")
	}
	ignore := filepath.Join(sb.SourcePath, ".gitignore")
	sb.WriteFile(ignore, "local\n")
	file := filepath.Join(repo, "my-skill", "SKILL.md")
	before, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("install", "-g").AssertSuccess(t)
	if !strings.Contains(sb.ReadFile(ignore), "_copy/") {
		t.Fatal("restored repo missing from .gitignore")
	}
	after, err := os.Stat(file)
	if err != nil || !os.SameFile(before, after) || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("skill rewritten")
	}
	if testutil.RunGit(t, repo, "rev-parse", "HEAD") != testutil.RunGit(t, work, "rev-parse", "HEAD") || testutil.RunGit(t, repo, "status", "--porcelain") != "" {
		t.Fatal("checkout differs")
	}
}

func TestRestoreGitRefusesDifferences(t *testing.T) {
	sb, repo, _ := withoutGit(t)
	file := filepath.Join(repo, "my-skill", "SKILL.md")
	sb.WriteFile(file, "mine")
	sb.WriteFile(filepath.Join(repo, "ignored.txt"), "extra")
	sb.WriteFile(filepath.Join(repo, "new.txt"), "new")
	if err := os.Remove(filepath.Join(repo, "README.md")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"install", "-g"}, {"install", "-g", "--force"}} {
		r := sb.RunCLI(args...)
		for _, name := range []string{"my-skill/SKILL.md", "README.md", "new.txt"} {
			r.AssertAnyOutputContains(t, name)
		}
		if _, err := os.Stat(filepath.Join(repo, ".git")); !os.IsNotExist(err) || sb.ReadFile(file) != "mine" {
			t.Fatal("changed checkout")
		}
	}
	sb.WriteFile(file, "# Skill")
	sb.WriteFile(filepath.Join(repo, "README.md"), "notes")
	if err := os.Remove(filepath.Join(repo, "new.txt")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"my-skill/.DS_Store", ".skillignore.local"} {
		sb.WriteFile(filepath.Join(repo, name), "extra")
	}
	sb.RunCLI("install", "-g").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ignored.txt", "my-skill/.DS_Store", ".skillignore.local"} {
		if sb.ReadFile(filepath.Join(repo, name)) != "extra" {
			t.Fatalf("%s changed", name)
		}
	}
}

func TestRestoreGitWarnings(t *testing.T) {
	sb, _, _ := withoutGit(t)
	const reason = "Git data (.git) is missing"
	for _, args := range [][]string{{"check", "_copy"}, {"check", "_copy", "--diff"}, {"check", "--all"}, {"status", "--json"}, {"doctor", "--json"}, {"update", "copy"}, {"update", "--all"}} {
		r := sb.RunCLI(args...)
		r.AssertAnyOutputContains(t, reason)
		if args[len(args)-1] != "--diff" {
			r.AssertAnyOutputContains(t, "skillshare install -g")
		}
	}
	for _, name := range []string{"copy", "_co*"} {
		r := sb.RunCLI("update", name, "--json")
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, reason)
		r.AssertAnyOutputContains(t, "skipped")
	}
	healthy := setupCleanTrackedRepo(t, sb, "other")
	batch := sb.RunCLI("update", "--all")
	batch.AssertSuccess(t)
	batch.AssertAnyOutputContains(t, reason)
	testutil.RunGit(t, filepath.Join(sb.SourcePath, healthy), "remote", "set-url", "origin", filepath.Join(sb.Root, "gone"))
	batch = sb.RunCLI("update", "--all")
	batch.AssertAnyOutputContains(t, "_other: git pull failed")
}

func TestRestoreGitProjectGroup(t *testing.T) {
	sb, _, remote := withoutGit(t)
	root := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(root, "install", "file://"+remote, "--track", "--name", "_copy", "--into", "team", "-p").AssertSuccess(t)
	repo := filepath.Join(root, ".skillshare", "skills", "team", "_copy")
	if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(repo, "SKILL.md")
	sb.WriteFile(file, "mine")
	for _, args := range [][]string{{"team/_copy"}, {"team/_copy", "--json"}, {"--group", "team"}, {"--all"}} {
		r := sb.RunCLIInDir(root, append([]string{"update", "-p"}, args...)...)
		r.AssertAnyOutputContains(t, "Git data (.git) is missing")
		if sb.ReadFile(file) != "mine" {
			t.Fatal("reinstalled root skill")
		}
	}
	assertGroupedUpdate(t, sb.RunCLIInDir(root, "update", "-p", "--all", "--json"), "team/_copy")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "install", "-p").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
}

func TestRestoreGitTrackedIgnore(t *testing.T) {
	sb, repo, remote := withoutGit(t)
	testutil.SeedRemoteBranch(t, t.TempDir(), remote, "main", map[string]string{".skillignore.local": "upstream"})
	file := filepath.Join(repo, ".skillignore.local")
	sb.WriteFile(file, "mine")
	sb.RunCLI("install", "-g", "--force").AssertAnyOutputContains(t, ".skillignore.local")
	if _, err := os.Stat(filepath.Join(repo, ".git")); !os.IsNotExist(err) || sb.ReadFile(file) != "mine" {
		t.Fatal("changed checkout")
	}
}

func TestRestoreGitNameOrder(t *testing.T) {
	sb, _, remote := withoutGit(t)
	setupCleanTrackedRepo(t, sb, "up")
	sb.RunCLI("install", "file://"+remote, "--track", "--name", "_up", "--into", "team", "-g").AssertSuccess(t)
	if err := os.RemoveAll(filepath.Join(sb.SourcePath, "team", "_up", ".git")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("install", "file://"+remote+"//my-skill", "--name", "copy", "--into", "team", "-g").AssertSuccess(t)
	assertNameOrder(t, sb)
	assertGroupedUpdate(t, sb.RunCLI("update", "--all", "--json"), "team/_up")
}

func assertNameOrder(t *testing.T, sb *testutil.Sandbox) {
	t.Helper()
	for _, name := range []string{"up", "copy"} {
		r := sb.RunCLI("update", name, "--json")
		r.AssertSuccess(t)
		var result struct{ Updated, Skipped int }
		if err := json.Unmarshal([]byte(r.Stdout), &result); err != nil || result.Updated != 1 || result.Skipped != 0 {
			t.Fatalf("update %s: %s", name, r.Stdout)
		}
	}
}

func TestRestoreGitSubdir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"one/SKILL.md": "# One", "two/SKILL.md": "# Two"})
	sb.RunCLI("install", "file://"+remote+"//one", "--track", "--name", "_partial", "-g").AssertSuccess(t)
	repo := filepath.Join(sb.SourcePath, "_partial")
	if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
		t.Fatal(err)
	}
	assertPartialRefusal(t, sb)
	if _, err := os.Stat(filepath.Join(repo, ".git")); !os.IsNotExist(err) || sb.ReadFile(filepath.Join(repo, "one", "SKILL.md")) != "# One" {
		t.Fatal("changed partial checkout")
	}
}

func TestRegularUnderscore(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			root, source := sb.Root, sb.SourcePath
			if scope == "-p" {
				root = sb.SetupProjectDir("claude")
				source = filepath.Join(root, ".skillshare", "skills")
			}
			remote := testutil.SetupBareRemoteRepo(t, sb.Root)
			testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"_shared/SKILL.md": "# Shared"})
			sb.RunCLIInDir(root, "install", "file://"+remote+"//_shared", scope).AssertSuccess(t)
			for _, args := range [][]string{{"update", "_shared", "--json"}, {"install"}, {"uninstall", "_shared", "-f"}} {
				t.Run(args[0], func(t *testing.T) {
					r := sb.RunCLIInDir(root, append(args, scope)...)
					r.AssertSuccess(t)
					if args[0] == "update" {
						var result struct{ Updated int }
						if json.Unmarshal([]byte(r.Stdout), &result) != nil || result.Updated != 1 {
							t.Fatalf("update: %s", r.Stdout)
						}
					}
				})
			}
			if _, err := os.Stat(filepath.Join(source, "_shared")); !os.IsNotExist(err) {
				t.Fatal("_shared still present")
			}
		})
	}
}

func TestRestoreGitDryRun(t *testing.T) {
	sb, _, _ := withoutGit(t)
	sb.WriteFile(filepath.Join(sb.SourcePath, setupCleanTrackedRepo(t, sb, "dirty"), "notes"), "mine")
	sb.RunCLI("update", "--all", "--dry-run").AssertAnyOutputContains(t, "Would update 0 tracked repos")
}

func assertPartialRefusal(t *testing.T, sb *testutil.Sandbox) {
	t.Helper()
	r := sb.RunCLI("install", "-g")
	r.AssertAnyOutputContains(t, "two/SKILL.md")
	r.AssertOutputNotContains(t, "run install again")
	r.AssertAnyOutputContains(t, "nothing was changed")
}

func assertGroupedUpdate(t *testing.T, r *testutil.Result, name string) {
	t.Helper()
	var result struct {
		Items []struct{ Name, Status string }
	}
	if err := json.Unmarshal([]byte(r.Stdout), &result); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, item := range result.Items {
		if filepath.ToSlash(item.Name) == name && item.Status == "skipped" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected %s to be skipped once: %s", name, r.Stdout)
	}
}
