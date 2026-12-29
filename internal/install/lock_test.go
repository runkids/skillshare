package install

import (
	"fmt"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestLockCommitFor(t *testing.T) {
	const sha = "8f14e45fceea167a5a36dedd4bea2543ce848564"
	lock := &Lock{Skills: map[string]LockEntry{
		"ok":     {Source: "src", Commit: sha},
		"moved":  {Source: "old-src", Commit: sha},
		"short":  {Source: "src", Commit: sha[:12]},
		"option": {Source: "src", Commit: "--upload-pack=touch /tmp/pwned"},
	}}
	want := map[string]string{"ok": sha, "moved": "", "short": "", "option": "", "absent": ""}
	for name, commit := range want {
		if got := lock.CommitFor(name, "src"); got != commit {
			t.Errorf("CommitFor(%q) = %q, want %q", name, got, commit)
		}
	}
	lock.Skills["login"] = LockEntry{Source: "https://user:s3cret@example.com/o/r.git", Commit: sha}
	if got := lock.CommitFor("login", "https://example.com/o/r.git"); got != sha {
		t.Errorf("a pin that holds a login = %q, want it to match the source without one", got)
	}
	if got := (*Lock)(nil).CommitFor("ok", "src"); got != "" {
		t.Errorf("nil lock returned %q", got)
	}
}

func TestMoveLockPins_SwapAndChain(t *testing.T) {
	const shaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const shaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

	t.Run("swap", func(t *testing.T) {
		dir := t.TempDir()
		orig := &Lock{Skills: map[string]LockEntry{
			"a": {Source: "src-a", Commit: shaA},
			"b": {Source: "src-b", Commit: shaB},
		}}
		if err := orig.Save(dir); err != nil {
			t.Fatal(err)
		}
		if err := MoveLockPins(dir, map[string]string{"a": "b", "b": "a"}); err != nil {
			t.Fatal(err)
		}
		got, err := LoadLock(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got.Skills["a"].Commit != shaB || got.Skills["b"].Commit != shaA {
			t.Fatalf("after swap: a=%+v b=%+v, want a=%s b=%s", got.Skills["a"], got.Skills["b"], shaB, shaA)
		}
	})

	t.Run("chain", func(t *testing.T) {
		for range 50 {
			dir := t.TempDir()
			orig := &Lock{Skills: map[string]LockEntry{
				"a": {Source: "src-a", Commit: shaA},
				"b": {Source: "src-b", Commit: shaB},
			}}
			if err := orig.Save(dir); err != nil {
				t.Fatal(err)
			}
			if err := MoveLockPins(dir, map[string]string{"a": "b", "b": "c"}); err != nil {
				t.Fatal(err)
			}
			got, err := LoadLock(dir)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := got.Skills["a"]; ok {
				t.Fatal("stale pin remained at a")
			}
			if got.Skills["b"].Commit != shaA || got.Skills["c"].Commit != shaB {
				t.Fatalf("after chain: b=%+v c=%+v, want b=%s c=%s", got.Skills["b"], got.Skills["c"], shaA, shaB)
			}
		}
	})
}

// Only a locked commit fetched from origin is recorded as upstream's. One the
// checkout already has may be the user's, which update --force must keep. A
// partial clone, as from GitHub, fetches a missing commit without being asked.
func TestResetTrackedToCommit_RecordsOnlyFetchedCommits(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprintf("partial=%v", partial), func(t *testing.T) {
			base := t.TempDir()
			testutil.SetIsolatedXDG(t, base)
			remote := testutil.SetupBareRemoteRepo(t, base)
			testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"SKILL.md": "# demo\n"})
			seed, repo := filepath.Join(base, "seed-main"), filepath.Join(base, "repo")
			testutil.RunGit(t, seed, "commit", "--allow-empty", "-m", "removed later")
			testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
			removed := testutil.RunGit(t, seed, "rev-parse", "HEAD")
			testutil.RunGit(t, seed, "reset", "--hard", "HEAD~1")
			testutil.RunGit(t, seed, "push", "--force", "origin", "HEAD:main")
			clone := []string{"clone"}
			if partial {
				testutil.RunGit(t, remote, "config", "uploadpack.allowFilter", "true")
				clone = append(clone, "--filter=blob:none")
			}
			testutil.RunGit(t, "", append(clone, fileURL(remote), repo)...)
			testutil.ConfigureGitUser(t, repo)
			testutil.RunGit(t, repo, "commit", "--allow-empty", "-m", "own")
			own := testutil.RunGit(t, repo, "rev-parse", "HEAD")

			for _, sha := range []string{removed, own} {
				if err := resetTrackedToCommit(repo, sha, nil); err != nil {
					t.Fatal(err)
				}
				if head := testutil.RunGit(t, repo, "rev-parse", "HEAD"); head != sha {
					t.Fatalf("head = %s, want %s", head, sha)
				}
			}
			if got := testutil.RunGit(t, repo, "for-each-ref", "--format=%(refname)", LockedCommitRefs); got != LockedCommitRefs+removed {
				t.Errorf("recorded %q, want only %s", got, removed)
			}
		})
	}
}
