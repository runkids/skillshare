//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// lockRemote seeds a bare repo with one skill in a subdirectory and returns
// its source string plus a function that pushes a new version of the skill.
func lockRemote(t *testing.T, sb *testutil.Sandbox) (source string, bump func(body string) string) {
	t.Helper()
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{
		"skills/demo/SKILL.md":  "---\nname: demo\n---\n# v1\n",
		"skills/other/SKILL.md": "---\nname: other\n---\n# other\n",
	})
	seed := filepath.Join(sb.Root, "seed-main")
	bump = func(body string) string {
		if err := os.WriteFile(filepath.Join(seed, "skills/demo/SKILL.md"), []byte("---\nname: demo\n---\n# "+body+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		testutil.RunGit(t, seed, "commit", "-am", body)
		testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
		return strings.TrimSpace(testutil.RunGit(t, seed, "rev-parse", "HEAD"))
	}
	return "file://" + remote + "//skills/demo", bump
}

func readLock(t *testing.T, project string) install.Lock {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	if err != nil {
		t.Fatalf("lockfile: %v", err)
	}
	var lock install.Lock
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatal(err)
	}
	return lock
}

// teammate copies what a clone of the project would carry: config and lock,
// not the gitignored skill folders.
func teammate(t *testing.T, sb *testutil.Sandbox, project string) string {
	t.Helper()
	other := filepath.Join(sb.Root, "teammate")
	if err := os.MkdirAll(filepath.Join(other, ".skillshare", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.yaml", install.LockFileName} {
		data, err := os.ReadFile(filepath.Join(project, ".skillshare", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(other, ".skillshare", name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return other
}

// replaceWithClone turns the installed skill at dir into a Git checkout.
func replaceWithClone(t *testing.T, dir, remote, branch string) {
	t.Helper()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, filepath.Dir(dir), "clone", "-b", branch, "file://"+remote, dir)
}

func skillBody(t *testing.T, project string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(project, ".skillshare", "skills", "demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestLock_InstallWritesFullCommit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	head := bump("v2")
	project := sb.SetupProjectDir("claude")

	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)

	if got := readLock(t, project).Skills["demo"].Commit; got != head {
		t.Fatalf("locked commit = %q, want %q", got, head)
	}
}

func TestLock_TeammateGetsLockedCommitAfterUpstreamMoves(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	bump("v2")

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	if body := skillBody(t, other); !strings.Contains(body, "# v1") {
		t.Fatalf("teammate got upstream head instead of the locked commit:\n%s", body)
	}
}

func TestLock_InstallFollowsALockThatMovedOn(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	// The first developer updates and commits the new lock; the teammate pulls it.
	bump("v2")
	sb.RunCLIInDir(project, "update", "demo", "-p").AssertSuccess(t)
	lock, err := os.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), lock, 0o644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	if body := skillBody(t, other); !strings.Contains(body, "# v2") {
		t.Fatalf("existing copy did not follow the lock:\n%s", body)
	}
}

// A lock pinned to a commit that left the skill's folder alone still moves
// the copy's record to that commit; otherwise every later install -p
// reinstalls it to follow the pin again (#1041).
func TestLock_InstallFollowsAPinThatOnlyMovedHead(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	// Upstream changes another skill; a fresh install locks that commit.
	seed := filepath.Join(sb.Root, "seed-main")
	if err := os.WriteFile(filepath.Join(seed, "skills/other/SKILL.md"), []byte("---\nname: other\n---\n# other v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, seed, "commit", "-am", "other v2")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	head := strings.TrimSpace(testutil.RunGit(t, seed, "rev-parse", "HEAD"))
	sb.RunCLIInDir(project, "uninstall", "demo", "-p", "--force").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	lock, err := os.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), lock, 0o644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	store, err := install.LoadMetadata(filepath.Join(other, ".skillshare", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Get("demo").Commit; got != head {
		t.Fatalf("recorded commit = %q, want the locked %q", got, head)
	}
}

func TestLock_JSONInstallRequiresOverwriteConsent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	bump("v2")
	sb.RunCLIInDir(project, "update", "demo", "-p").AssertSuccess(t)
	lockPath := filepath.Join(other, ".skillshare", install.LockFileName)
	lock := sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	sb.WriteFile(lockPath, lock)
	const edited = "---\nname: demo\n---\n# Local edit\n"
	sb.WriteFile(filepath.Join(other, ".skillshare", "skills", "demo", "SKILL.md"), edited)

	result := sb.RunCLIInDir(other, "install", "-p", "--json")
	if body := skillBody(t, other); body != edited {
		t.Fatalf("JSON install followed a changed lock without overwrite consent:\n%s", body)
	}
	result.AssertSuccess(t)
	out := parseJSON(t, result.Stdout)
	if skipped, ok := out["skipped"].([]any); !ok || len(skipped) != 1 || skipped[0] != "demo" {
		t.Fatalf("missing skipped locked skill: %s", result.Stdout)
	}
	if got := sb.ReadFile(lockPath); got != lock {
		t.Fatal("skipping an installed skill changed the teammate's lock")
	}

	forced := sb.RunCLIInDir(other, "install", "-p", "--json", "--force")
	forced.AssertSuccess(t)
	if body := skillBody(t, other); !strings.Contains(body, "# v2") {
		t.Fatalf("explicit force did not follow the new lock:\n%s", body)
	}
	out = parseJSON(t, forced.Stdout)
	if installed, ok := out["skills"].([]any); !ok || len(installed) != 1 || installed[0] != "demo" {
		t.Fatalf("forced relock not reported: %s", forced.Stdout)
	}
}

func TestLock_UninstallDropsThePin(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)

	sb.RunCLIInDir(project, "uninstall", "demo", "-p", "--force").AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(project, ".skillshare", install.LockFileName)); !os.IsNotExist(err) {
		t.Fatalf("lockfile should be gone once nothing is pinned, stat err = %v", err)
	}
}

func TestLock_TrackedRepoIsPinnedButStaysOnItsBranch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	repo := strings.TrimSuffix(source, "//skills/demo")
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", repo, "--track", "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	bump("v2")

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	clone := filepath.Join(other, ".skillshare", "skills", "_remote.git")
	data, err := os.ReadFile(filepath.Join(clone, "skills", "demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# v1") {
		t.Fatalf("tracked repo is not at the locked commit:\n%s", data)
	}
	if branch := strings.TrimSpace(testutil.RunGit(t, clone, "rev-parse", "--abbrev-ref", "HEAD")); branch != "main" {
		t.Fatalf("HEAD = %q, want main so update can still pull", branch)
	}
}

// A copy that is merely behind must not drag the pin back when some other
// command rewrites the lockfile.
func TestLock_BehindCopyKeepsTheNewerPin(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	v2 := bump("v2")
	sb.RunCLIInDir(project, "update", "demo", "-p").AssertSuccess(t)
	lock, err := os.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), lock, 0o644); err != nil {
		t.Fatal(err)
	}

	// The teammate pulled the lock but installs something else first.
	sb.RunCLIInDir(other, "install", strings.Replace(source, "skills/demo", "skills/other", 1), "-p").AssertSuccess(t)

	if got := readLock(t, other).Skills["demo"].Commit; got != v2 {
		t.Fatalf("pin went back to %q, want %q", got, v2)
	}
}

func trackedPair(t *testing.T, sb *testutil.Sandbox) (project, other string, bump func(string) string) {
	t.Helper()
	source, bump := lockRemote(t, sb)
	project = sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", strings.TrimSuffix(source, "//skills/demo"), "--track", "-p").AssertSuccess(t)
	return project, teammate(t, sb, project), bump
}

// Resetting a depth-1 clone to an older commit must not strand it: the next
// update still has to fast-forward.
func TestLock_PinnedTrackedRepoCanStillUpdate(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	_, other, bump := trackedPair(t, sb)
	bump("v2")
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	bump("v3")

	sb.RunCLIInDir(other, "update", "_remote.git", "-p").AssertSuccess(t)

	data, err := os.ReadFile(filepath.Join(other, ".skillshare", "skills", "_remote.git", "skills", "demo", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# v3") {
		t.Fatalf("tracked repo did not update past its pin:\n%s", data)
	}
}

func TestLock_RelockKeepsUncommittedEdits(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project, other, bump := trackedPair(t, sb)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	bump("v2")
	sb.RunCLIInDir(project, "update", "_remote.git", "-p").AssertSuccess(t)
	lock, err := os.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), lock, 0o644); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(other, ".skillshare", "skills", "_remote.git", "skills", "demo", "SKILL.md")
	if err := os.WriteFile(edited, []byte("---\nname: demo\n---\n# my edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(other, "install", "-p")

	data, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# my edit") {
		t.Fatalf("install -p discarded an uncommitted edit:\n%s", data)
	}
}

// Issue 1512: a lock that moved on replaced a skill the user had edited and
// dropped commits made in a tracked repo, without a word.
func TestLock_RelockKeepsLocalChangesUnlessForced(t *testing.T) {
	for name, tc := range map[string]struct {
		install []string // extra flags
		skill   string
		commit  bool
		want    string
	}{
		"edited skill":              {skill: "demo", want: "local changes since install"},
		"tracked repo with commits": {install: []string{"--track"}, skill: "_remote.git", commit: true, want: "local commits"},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			source, bump := lockRemote(t, sb)
			if tc.commit {
				source = strings.TrimSuffix(source, "//skills/demo")
			}
			project := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(project, append([]string{"install", source, "-p"}, tc.install...)...).AssertSuccess(t)
			other := teammate(t, sb, project)
			sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

			dir := filepath.Join(other, ".skillshare", "skills", tc.skill)
			mine := filepath.Join(dir, "mine.md")
			sb.WriteFile(mine, "my notes\n")
			if tc.commit {
				testutil.ConfigureGitUser(t, dir)
				testutil.RunGit(t, dir, "add", "-A")
				testutil.RunGit(t, dir, "commit", "-m", "mine")
			}
			bump("v2")
			sb.RunCLIInDir(project, "update", tc.skill, "-p").AssertSuccess(t)
			lockPath := filepath.Join(other, ".skillshare", install.LockFileName)
			lock := sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName))
			sb.WriteFile(lockPath, lock)

			refused := sb.RunCLIInDir(other, "install", "-p")
			refused.AssertAnyOutputContains(t, tc.want)
			if !sb.FileExists(mine) {
				t.Fatal("install -p removed the user's file")
			}
			if got := sb.ReadFile(lockPath); got != lock {
				t.Error("the refused install changed the lockfile")
			}

			sb.RunCLIInDir(other, "install", "-p", "--force").AssertSuccess(t)
			if sb.FileExists(mine) {
				t.Error("--force did not move to the locked commit")
			}
		})
	}
}

// A skill can be a Git checkout: one the user cloned, or one an earlier version
// left as a clone. --force does not move it over uncommitted edits, so the
// message must not suggest that.
func TestLock_RelockOfEditedRepoSkillAsksToCommit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"SKILL.md": "---\nname: solo\n---\n# v1\n"})
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", "file://"+remote, "--name", "solo", "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	dir := filepath.Join(other, ".skillshare", "skills", "solo")
	replaceWithClone(t, dir, remote, "main")
	mine := filepath.Join(dir, "mine.md")
	sb.WriteFile(mine, "my notes\n")

	seed := filepath.Join(sb.Root, "seed-main")
	testutil.RunGit(t, seed, "commit", "--allow-empty", "-m", "v2")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	sb.RunCLIInDir(project, "update", "solo", "-p").AssertSuccess(t)
	sb.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName)))

	for _, args := range [][]string{{"install", "-p"}, {"install", "-p", "--force"}} {
		refused := sb.RunCLIInDir(other, args...)
		refused.AssertAnyOutputContains(t, "commit or discard them")
		refused.AssertOutputNotContains(t, "use --force")
		if !sb.FileExists(mine) {
			t.Fatalf("%v removed the user's file", args)
		}
	}
	testutil.ConfigureGitUser(t, dir)
	testutil.RunGit(t, dir, "add", "-A")
	testutil.RunGit(t, dir, "commit", "-m", "mine")
	sb.RunCLIInDir(other, "install", "-p").AssertAnyOutputContains(t, "local commits")
	sb.RunCLIInDir(other, "install", "-p", "--force").AssertSuccess(t)
	if sb.FileExists(mine) {
		t.Error("--force did not move to the locked commit")
	}
}

// Commits the locked one contains are not lost, so they do not stop the move.
func TestLock_RelockFollowsAPinThatHoldsTheLocalCommits(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project, other, _ := trackedPair(t, sb)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	clone := filepath.Join(other, ".skillshare", "skills", "_remote.git")
	testutil.ConfigureGitUser(t, clone)
	sb.WriteFile(filepath.Join(clone, "mine.md"), "my notes\n")
	testutil.RunGit(t, clone, "add", "-A")
	testutil.RunGit(t, clone, "commit", "-m", "mine")
	// By URL, so the clone's own origin branch does not learn of the push.
	testutil.RunGit(t, clone, "push", testutil.RunGit(t, clone, "remote", "get-url", "origin"), "HEAD:main")
	seed := filepath.Join(sb.Root, "seed-main")
	testutil.RunGit(t, seed, "pull", "origin", "main")
	testutil.RunGit(t, seed, "commit", "--allow-empty", "-m", "later")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	sb.RunCLIInDir(project, "update", "_remote.git", "-p").AssertSuccess(t)
	sb.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName)))

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	if head, pin := testutil.RunGit(t, clone, "rev-parse", "HEAD"), readLock(t, other).Skills["_remote.git"].Commit; head != pin {
		t.Errorf("head = %s, want the pin %s", head, pin)
	}
}

// A copy installed at a pin on another branch has that commit checked out, with
// no branch that says it came from origin. It is not the user's work.
func TestLock_RelockMovesACleanCopyOfAnotherBranch(t *testing.T) {
	for name, extra := range map[string][]string{"whole repository": nil, "tracked": {"--track"}} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			remote := filepath.Join(sb.Root, "whole")
			sb.WriteFile(filepath.Join(remote, "README.md"), "# Whole\n")
			testutil.RunGit(t, remote, "init", "-b", "main")
			testutil.ConfigureGitUser(t, remote)
			testutil.RunGit(t, remote, "config", "uploadpack.allowAnySHA1InWant", "true")
			commit := func(body string) {
				sb.WriteFile(filepath.Join(remote, "SKILL.md"), "---\nname: whole\n---\n# "+body+"\n")
				testutil.RunGit(t, remote, "add", "-A")
				testutil.RunGit(t, remote, "commit", "-m", body)
			}
			// commitToDev leaves main checked out, which makes it the default branch.
			commitToDev := func(body string) {
				testutil.RunGit(t, remote, "checkout", "dev")
				commit(body)
				testutil.RunGit(t, remote, "checkout", "main")
			}
			commit("main v1")
			testutil.RunGit(t, remote, "branch", "dev")
			commitToDev("dev v1")
			project := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(project, append([]string{"install", "file://" + remote, "--branch", "dev", "-p"}, extra...)...).AssertSuccess(t)
			skill := "whole"
			if extra != nil {
				skill = "_whole"
			}
			lockPath := filepath.Join(project, ".skillshare", install.LockFileName)
			older := sb.ReadFile(lockPath)
			commitToDev("dev v2")
			sb.RunCLIInDir(project, "update", skill, "-p").AssertSuccess(t)
			newer := sb.ReadFile(lockPath)
			if older == newer {
				t.Fatal("the update did not move the lock")
			}
			other := teammate(t, sb, project)
			sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

			dir := filepath.Join(other, ".skillshare", "skills", skill)
			follow := func(lock, body string) {
				t.Helper()
				sb.WriteFile(filepath.Join(other, ".skillshare", install.LockFileName), lock)
				sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
				if got := sb.ReadFile(filepath.Join(dir, "SKILL.md")); !strings.Contains(got, "# "+body) {
					t.Fatalf("copy = %q, want %s", got, body)
				}
			}
			follow(older, "dev v1")
			follow(newer, "dev v2")

			// The first copy is on the branch, the teammate's on a bare commit.
			for _, root := range []string{project, other} {
				dir := filepath.Join(root, ".skillshare", "skills", skill)
				if extra == nil {
					replaceWithClone(t, dir, remote, "dev")
					if root == other {
						testutil.RunGit(t, dir, "checkout", "--detach")
					}
				}
				testutil.ConfigureGitUser(t, dir)
				sb.WriteFile(filepath.Join(dir, "mine.md"), "my notes\n")
				testutil.RunGit(t, dir, "add", "-A")
				testutil.RunGit(t, dir, "commit", "-m", "mine")
				staysPut := func(when string) {
					t.Helper()
					sb.WriteFile(filepath.Join(root, ".skillshare", install.LockFileName), older)
					sb.RunCLIInDir(root, "install", "-p").AssertAnyOutputContains(t, "local commits")
					if !sb.FileExists(filepath.Join(dir, "mine.md")) {
						t.Fatalf("%s: install -p removed the user's commit", when)
					}
				}
				staysPut("after the commit")
				// It must not put the user's commit on record as the installed one.
				sb.RunCLIInDir(root, "update", skill, "-p")
				staysPut("after an update")
			}
		})
	}
}

// Issue 1586: a teammate added a remote skill whose name a hand-written skill
// already had, and install -p replaced the hand-written one without a word.
func TestLock_InstallKeepsAFolderItHasNoRecordOf(t *testing.T) {
	for name, tc := range map[string]struct {
		remote, into, name string
		bump               bool
	}{
		"new name": {remote: "other", name: "other"},
		// The record of the root "demo" is not one of "team/demo".
		"nested namesake":                    {remote: "demo", into: "team", name: "demo", bump: true},
		"nested namesake at the same commit": {remote: "other", into: "team", name: "demo"},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			source, bump := lockRemote(t, sb)
			project := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
			other := teammate(t, sb, project)
			sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

			const mine = "---\nname: mine\n---\n# Mine\n"
			dir := filepath.Join(other, ".skillshare", "skills", tc.into, tc.name)
			skill, notes := filepath.Join(dir, "SKILL.md"), filepath.Join(dir, "mine.md")
			sb.WriteFile(skill, mine)
			sb.WriteFile(notes, "my notes\n")
			if tc.bump {
				bump("v2")
			}
			skills := strings.TrimSuffix(source, "demo")
			args := []string{"install", skills + tc.remote, "-p", "--force", "--name", tc.name}
			if tc.into != "" {
				args = append(args, "--into", tc.into)
			}
			sb.RunCLIInDir(project, args...).AssertSuccess(t)
			// A skill that does install makes install -p save the config and the lock.
			sb.RunCLIInDir(project, "install", skills+"other", "-p", "--force", "--name", "extra").AssertSuccess(t)
			teammate(t, sb, project)
			lockPath := filepath.Join(other, ".skillshare", install.LockFileName)
			lock := sb.ReadFile(lockPath)

			for _, args := range [][]string{{"install", "-p", "--dry-run"}, {"install", "-p"}, {"install", "-p", "--frozen"}} {
				sb.RunCLIInDir(other, args...).AssertAnyOutputContains(t, "no install record")
				if got := sb.ReadFile(skill); got != mine || !sb.FileExists(notes) {
					t.Fatalf("%v replaced the hand-written skill:\n%s", args, got)
				}
			}
			if !sb.FileExists(filepath.Join(other, ".skillshare", "skills", "extra", "SKILL.md")) {
				t.Error("the other new skill was not installed")
			}
			if got := sb.ReadFile(lockPath); got != lock {
				t.Errorf("the lockfile changed:\n%s\nwant:\n%s", got, lock)
			}

			sb.RunCLIInDir(other, "install", "-p", "--force").AssertSuccess(t)
			if got := sb.ReadFile(skill); got == mine {
				t.Error("--force did not install the locked skill")
			}
		})
	}
}

// A Git folder made by hand has no record either; its commits are the user's.
// --force replaces it whole, whatever its remote is.
func TestLock_InstallKeepsAHandMadeGitFolder(t *testing.T) {
	for _, cloned := range []bool{true, false} {
		t.Run(fmt.Sprintf("cloned=%v", cloned), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			remote := testutil.SetupBareRemoteRepo(t, sb.Root)
			testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"SKILL.md": "---\nname: solo\n---\n# v1\n"})
			project := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(project, "install", "file://"+remote, "--name", "solo", "-p").AssertSuccess(t)
			other := teammate(t, sb, project)
			dir := filepath.Join(other, ".skillshare", "skills", "solo")
			if cloned {
				testutil.RunGit(t, other, "clone", "--branch", "main", remote, dir)
			} else {
				testutil.RunGit(t, other, "init", dir)
			}
			testutil.ConfigureGitUser(t, dir)
			mine := filepath.Join(dir, "mine.md")
			sb.WriteFile(mine, "my notes\n")
			testutil.RunGit(t, dir, "add", "-A")
			testutil.RunGit(t, dir, "commit", "-m", "mine")
			head := testutil.RunGit(t, dir, "rev-parse", "HEAD")

			for _, args := range [][]string{{"install", "-p"}, {"install", "-p", "--frozen"}} {
				refused := sb.RunCLIInDir(other, args...)
				refused.AssertFailure(t)
				refused.AssertAnyOutputContains(t, "no install record")
				if got := testutil.RunGit(t, dir, "rev-parse", "HEAD"); got != head {
					t.Errorf("%v: HEAD = %s, want the user's commit %s", args, got, head)
				}
			}

			sb.RunCLIInDir(other, "install", "-p", "--force", "--dry-run").AssertAnyOutputContains(t, "would replace this folder")
			sb.RunCLIInDir(other, "install", "-p", "--force").AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(dir, "SKILL.md")); !strings.Contains(got, "# v1") || sb.FileExists(mine) {
				t.Errorf("--force did not replace the folder with the locked skill:\n%s", got)
			}
			sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
		})
	}
}

// --frozen only checks, so it does not add the record that a plain install adds.
func TestLock_FrozenRefusesTheSameFolderWithoutARecord(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	records := filepath.Join(project, ".skillshare", "skills", install.MetadataFileName)
	if err := os.Remove(records); err != nil {
		t.Fatal(err)
	}
	frozen := sb.RunCLIInDir(project, "install", "-p", "--frozen")
	frozen.AssertFailure(t)
	frozen.AssertAnyOutputContains(t, "no install record")
	sb.RunCLIInDir(project, "install", "-p").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", "-p", "--frozen").AssertSuccess(t)
}

// git pull leaves such a folder behind when it deletes a skill's files.
func TestLock_InstallFillsAnEmptyFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	other := teammate(t, sb, project)
	sb.WriteFile(filepath.Join(other, ".skillshare", "skills", "demo", ".DS_Store"), "")

	// Nothing in it can be the user's, and a plain install fills it.
	sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertOutputNotContains(t, "no install record")
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)

	if body := skillBody(t, other); !strings.Contains(body, "# v1") {
		t.Fatalf("the locked skill was not installed:\n%s", body)
	}
}

// A teammate may sync the files and lock but neither .git nor the local
// install record. Even --force must not replace their files during recovery.
func TestLock_RestoreGitWithoutInstallRecord(t *testing.T) {
	for _, flag := range []string{"", "--frozen", "--force"} {
		t.Run("install"+flag, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			source, bump := lockRemote(t, sb)
			project := sb.SetupProjectDir("claude")
			sb.RunCLIInDir(project, "install", strings.TrimSuffix(source, "//skills/demo"), "--track", "--name", "team", "-p").AssertSuccess(t)
			other := teammate(t, sb, project)
			dir := filepath.Join(other, ".skillshare", "skills", "_team")
			for _, path := range []string{"skills/demo/SKILL.md", "skills/other/SKILL.md"} {
				sb.WriteFile(filepath.Join(dir, path), sb.ReadFile(filepath.Join(project, ".skillshare", "skills", "_team", path)))
			}
			bump("newer than the lock")
			args := []string{"install", "-p"}
			if flag != "" {
				args = append(args, flag)
			}
			file := filepath.Join(dir, "skills/demo/SKILL.md")
			original := sb.ReadFile(file)
			mine := filepath.Join(dir, "mine.md")
			sb.WriteFile(mine, "my notes\n")
			sb.WriteFile(file, "my edit\n")
			refused := sb.RunCLIInDir(other, args...)
			refused.AssertFailure(t)
			refused.AssertAnyOutputContains(t, "files differ from upstream")
			if sb.FileExists(filepath.Join(dir, ".git")) || sb.ReadFile(mine) != "my notes\n" || sb.ReadFile(file) != "my edit\n" {
				t.Fatal("recovery changed the mismatched folder")
			}
			if err := os.Remove(mine); err != nil {
				t.Fatal(err)
			}
			sb.WriteFile(file, original)
			before, err := os.Stat(file)
			if err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(other, args...).AssertSuccess(t)
			after, err := os.Stat(file)
			if err != nil || !os.SameFile(before, after) || !sb.FileExists(filepath.Join(dir, ".git")) {
				t.Fatal("expected only .git to be restored")
			}
			sb.RunCLIInDir(other, "install", "-p", "--frozen").AssertSuccess(t)
		})
	}
}

// The record follows a skill moved by hand, so its old path has none; there is
// no folder to rename or replace either.
func TestLock_FrozenDoesNotCallAMovedSkillUnrecorded(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	skills := filepath.Join(project, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skills, "team"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(skills, "demo"), filepath.Join(skills, "team", "demo")); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(project, "install", "-p", "--frozen").AssertOutputNotContains(t, "no install record")
}

func TestLock_GroupUninstallDropsItsPins(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "--into", "frontend", "-p").AssertSuccess(t)
	if _, ok := readLock(t, project).Skills["frontend/demo"]; !ok {
		t.Fatalf("expected a pin for frontend/demo, got %v", readLock(t, project).Skills)
	}

	sb.RunCLIInDir(project, "uninstall", "--group", "frontend", "-p", "--force").AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(project, ".skillshare", install.LockFileName)); !os.IsNotExist(err) {
		t.Fatalf("pins of the removed group are still in the lockfile: %v", readLock(t, project).Skills)
	}
}

// The lock can pin a commit that upstream has since removed. Installing it does
// not make it the user's: --force still moves the repo to upstream (#1498).
func TestLock_ForceUpdateLeavesAPinUpstreamRemoved(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, bump := lockRemote(t, sb)
	// As on GitHub, where the clone is partial and fetches missing commits itself.
	testutil.RunGit(t, filepath.Join(sb.Root, "remote.git"), "config", "uploadpack.allowFilter", "true")
	bump("leaked")
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", strings.TrimSuffix(source, "//skills/demo"), "--track", "-p").AssertSuccess(t)
	pinned := readLock(t, project).Skills["_remote.git"].Commit
	other := teammate(t, sb, project)
	seed := filepath.Join(sb.Root, "seed-main")
	testutil.RunGit(t, seed, "reset", "--hard", "HEAD~1")
	testutil.RunGit(t, seed, "push", "--force", "origin", "HEAD:main")
	upstream := bump("rewritten")

	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	clone := filepath.Join(other, ".skillshare", "skills", "_remote.git")
	if head := testutil.RunGit(t, clone, "rev-parse", "HEAD"); head != pinned || head == upstream {
		t.Fatalf("head after install = %s, want the pin %s", head, pinned)
	}
	sb.RunCLIInDir(other, "update", "_remote.git", "--force", "-p").AssertSuccess(t)

	if head := testutil.RunGit(t, clone, "rev-parse", "HEAD"); head != upstream {
		t.Fatalf("head = %s, want upstream %s", head, upstream)
	}
}

func TestLock_DryRunChecksTrackedRepoForLocalWork(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project, other, bump := trackedPair(t, sb)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	bump("v2")
	sb.RunCLIInDir(project, "update", "_remote.git", "-p").AssertSuccess(t)
	sb.WriteFile(
		filepath.Join(other, ".skillshare", install.LockFileName),
		sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName)),
	)

	clone := filepath.Join(other, ".skillshare", "skills", "_remote.git")

	// Clean tracked repo preview succeeds and shows planned move.
	cleanDry := sb.RunCLIInDir(other, "install", "-p", "--dry-run")
	cleanDry.AssertSuccess(t)
	cleanDry.AssertAnyOutputContains(t, "would move to locked commit")

	// Uncommitted edits refuse even with --force, matching the real run.
	mine := filepath.Join(clone, "mine.md")
	sb.WriteFile(mine, "my notes\n")
	for _, args := range [][]string{{"install", "-p", "--dry-run"}, {"install", "-p", "--dry-run", "--force"}} {
		res := sb.RunCLIInDir(other, args...)
		res.AssertFailure(t)
		res.AssertAnyOutputContains(t, "uncommitted changes")
		res.AssertOutputNotContains(t, "would move to locked commit")
	}

	// Local commits: only the fetch of the real run tells whether they are lost,
	// so the preview warns, and it shows the move with --force.
	testutil.ConfigureGitUser(t, clone)
	testutil.RunGit(t, clone, "add", "-A")
	testutil.RunGit(t, clone, "commit", "-m", "mine")
	headBefore := testutil.RunGit(t, clone, "rev-parse", "HEAD")

	dryWarned := sb.RunCLIInDir(other, "install", "-p", "--dry-run")
	dryWarned.AssertSuccess(t)
	dryWarned.AssertAnyOutputContains(t, "has local commits")
	dryWarned.AssertAnyOutputContains(t, "may be refused")
	dryWarned.AssertOutputNotContains(t, "would move to locked commit")
	if got := testutil.RunGit(t, clone, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("dry-run changed HEAD: got %s, want %s", got, headBefore)
	}

	dryForced := sb.RunCLIInDir(other, "install", "-p", "--dry-run", "--force")
	dryForced.AssertSuccess(t)
	dryForced.AssertAnyOutputContains(t, "would move to locked commit")
	if got := testutil.RunGit(t, clone, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("forced dry-run changed HEAD: got %s, want %s", got, headBefore)
	}
}

// My commit was merged upstream and a teammate's lock holds it. The clone does
// not know that before a fetch, so the preview must not fail where the install works.
func TestLock_DryRunDoesNotFailOnCommitsMergedUpstream(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project, other, _ := trackedPair(t, sb)
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
	clone := filepath.Join(other, ".skillshare", "skills", "_remote.git")
	testutil.ConfigureGitUser(t, clone)
	sb.WriteFile(filepath.Join(clone, "mine.md"), "my notes\n")
	testutil.RunGit(t, clone, "add", "-A")
	testutil.RunGit(t, clone, "commit", "-m", "mine")
	testutil.RunGit(t, clone, "push", "origin", "HEAD:refs/heads/mine")

	seed := filepath.Join(sb.Root, "seed-main")
	testutil.RunGit(t, seed, "fetch", "origin", "mine")
	testutil.RunGit(t, seed, "merge", "--no-ff", "-m", "merge mine", "FETCH_HEAD")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	sb.RunCLIInDir(project, "update", "_remote.git", "-p").AssertSuccess(t)
	sb.WriteFile(
		filepath.Join(other, ".skillshare", install.LockFileName),
		sb.ReadFile(filepath.Join(project, ".skillshare", install.LockFileName)),
	)

	preview := sb.RunCLIInDir(other, "install", "-p", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "may be refused")
	sb.RunCLIInDir(other, "install", "-p").AssertSuccess(t)
}
