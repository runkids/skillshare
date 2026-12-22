package update

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/git"
	"skillshare/internal/testutil"
)

// commit records file in the checkout as the user's own commit.
func (f *fixture) commit(t *testing.T, file, content string) string {
	t.Helper()
	testutil.ConfigureGitUser(t, f.repo)
	f.write(t, file, content)
	testutil.RunGit(t, f.repo, "add", file)
	testutil.RunGit(t, f.repo, "commit", "-m", "own "+file)
	return f.head(t)
}

func (f *fixture) force(t *testing.T) (*TrackedRepoResult, error) {
	t.Helper()
	opts := f.opts()
	opts.Force = true
	return TrackedRepo(f.repo, opts)
}

func (f *fixture) read(name string) string {
	data, _ := os.ReadFile(filepath.Join(f.repo, name))
	return string(data)
}

// Issue 1498: --force discards what is not committed, not the user's commits.
func TestTrackedRepo_ForceKeepsOwnCommits(t *testing.T) {
	f := newFixture(t, cleanSkill+"More help.\n")
	own := f.commit(t, "local.txt", "committed\n")
	f.write(t, "local.txt", "uncommitted\n")

	res, err := f.force(t)
	if err != nil || res.Status != StatusUpdated || !res.Discarded {
		t.Fatalf("forced update = %+v, %v", res, err)
	}
	testutil.RunGit(t, f.repo, "merge-base", "--is-ancestor", own, "HEAD")
	if f.read("local.txt") != "committed\n" || !strings.Contains(f.read("SKILL.md"), "More help.") {
		t.Errorf("local.txt = %q, SKILL.md = %q", f.read("local.txt"), f.read("SKILL.md"))
	}

	// Nothing new upstream: the commit and its merge stay as they are.
	head := f.head(t)
	if res, err := f.force(t); err != nil || res.Status != StatusUpToDate || f.head(t) != head {
		t.Errorf("second forced update = %+v, %v; head %s, want %s", res, err, f.head(t), head)
	}
}

// Files that were never committed give way to upstream, as without own commits.
func TestTrackedRepo_ForceWithOwnCommitsReplacesUntrackedFile(t *testing.T) {
	f := newFixture(t, cleanSkill+"More help.\n")
	f.commit(t, "local.txt", "committed\n")
	if err := os.WriteFile(filepath.Join(f.seed, "new.md"), []byte("upstream\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.push(t, cleanSkill+"Even more help.\n")
	f.write(t, "new.md", "untracked\n")
	f.write(t, "mine.md", "untracked\n")

	if res, err := f.force(t); err != nil || res.Status != StatusUpdated {
		t.Fatalf("forced update = %+v, %v", res, err)
	}
	if f.read("new.md") != "upstream\n" || f.read("local.txt") != "committed\n" || f.read("mine.md") != "untracked\n" {
		t.Errorf("new.md = %q, local.txt = %q, mine.md = %q", f.read("new.md"), f.read("local.txt"), f.read("mine.md"))
	}
}

func TestTrackedRepo_OwnCommitsConflict(t *testing.T) {
	f := newFixture(t, cleanSkill+"Upstream line.\n")
	own := f.commit(t, "SKILL.md", cleanSkill+"My line.\n")

	for _, force := range []bool{false, true} {
		if force {
			f.write(t, "SKILL.md", "uncommitted\n")
		}
		opts := f.opts()
		opts.Force = force
		_, err := TrackedRepo(f.repo, opts)
		var conflict *CommitsConflictError
		if !errors.As(err, &conflict) || !strings.Contains(err.Error(), "SKILL.md") || !strings.Contains(err.Error(), f.repo) {
			t.Fatalf("force %v: err = %v; want a conflict naming the file and the checkout", force, err)
		}
		if f.head(t) != own {
			t.Errorf("force %v: a conflict moved the branch", force)
		}
	}
	if f.read("SKILL.md") != "uncommitted\n" {
		t.Errorf("a conflict discarded the uncommitted edit: %q", f.read("SKILL.md"))
	}
}

// rewrite drops upstream's last commit and pushes another one in its place.
func (f *fixture) rewrite(t *testing.T) {
	t.Helper()
	testutil.RunGit(t, f.seed, "reset", "--hard", "HEAD~1")
	testutil.RunGit(t, f.seed, "push", "--force", "origin", "HEAD:main")
	if err := os.WriteFile(filepath.Join(f.seed, "good.txt"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, f.seed, "add", "-A")
	testutil.RunGit(t, f.seed, "commit", "-m", "rewritten")
	testutil.RunGit(t, f.seed, "push", "origin", "HEAD:main")
}

func (f *fixture) update(t *testing.T) {
	t.Helper()
	if res, err := TrackedRepo(f.repo, f.opts()); err != nil || res.Status != StatusUpdated {
		t.Fatalf("update = %+v, %v", res, err)
	}
}

// Upstream dropped a commit. The checkout still holds it, but it is not the
// user's, so --force follows upstream. How the checkout got the commit and what
// ran since decide what the reflog of origin's branch says about it.
func TestTrackedRepo_ForceFollowsRewrittenUpstream(t *testing.T) {
	fetch := func(t *testing.T, f *fixture) {
		t.Helper()
		if err := git.Fetch(f.repo); err != nil {
			t.Fatal(err)
		}
	}
	merge := func(t *testing.T, f *fixture) { t.Helper(); f.update(t) }
	for _, tc := range []struct {
		name   string
		cloned bool // the dropped commit came with the clone, not with an update
		then   func(*testing.T, *fixture)
	}{
		{"updated to it", false, nil},
		{"updated to it, then a check", false, fetch},
		{"updated to it, then a plain update", false, merge},
		{"cloned at it", true, nil},
		{"cloned at it, then a check", true, fetch},
		{"cloned at it, then a plain update", true, merge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, cleanSkill+"Leaked secret.\n")
			testutil.ConfigureGitUser(t, f.repo)
			if tc.cloned {
				remote := testutil.RunGit(t, f.repo, "remote", "get-url", "origin")
				if err := os.RemoveAll(f.repo); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, "", "clone", remote, f.repo)
				testutil.ConfigureGitUser(t, f.repo)
			} else {
				f.update(t)
			}
			f.rewrite(t)
			if tc.then != nil {
				tc.then(t, f)
			}

			if res, err := f.force(t); err != nil || res.Status != StatusUpdated {
				t.Fatalf("forced update = %+v, %v", res, err)
			}
			if want := testutil.RunGit(t, f.seed, "rev-parse", "HEAD"); f.head(t) != want {
				t.Errorf("head = %s, want upstream %s", f.head(t), want)
			}
		})
	}
}

// A merge the user changed by hand is their work, although every other commit
// in the checkout came from upstream.
func TestTrackedRepo_ForceKeepsHandEditedMerge(t *testing.T) {
	f := newFixture(t, cleanSkill+"Old line.\n")
	testutil.ConfigureGitUser(t, f.repo)
	f.update(t)
	f.rewrite(t)
	testutil.RunGit(t, f.repo, "pull", "--no-rebase", "--no-commit")
	f.write(t, "good.txt", "ok, and mine\n")
	testutil.RunGit(t, f.repo, "commit", "-am", "merge by hand")
	merge := f.head(t)

	if res, err := f.force(t); err != nil || res.Status != StatusUpToDate || f.head(t) != merge {
		t.Fatalf("forced update = %+v, %v; head %s, want the merge %s", res, err, f.head(t), merge)
	}
}
