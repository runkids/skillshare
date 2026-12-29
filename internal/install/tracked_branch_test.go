package install

import (
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

// OffTrackedBranch decides whether update and check skip a tracked repo
// because a pull would merge upstream into another branch (#1172).
func TestOffTrackedBranch(t *testing.T) {
	source := t.TempDir()
	repo := filepath.Join(source, "org", "_team")
	testutil.RunGit(t, "", "init", "-q", "-b", "main", repo)
	testutil.RunGit(t, repo, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "v1")
	record := func(branch string) {
		t.Helper()
		store := NewMetadataStore()
		store.Set("org/_team", &MetadataEntry{Source: "local", Tracked: true, Group: "org", Branch: branch})
		if err := store.Save(source); err != nil {
			t.Fatal(err)
		}
	}

	cases := []struct {
		name, recorded string
		setup          func()
		branch         string
		off            bool
	}{
		{name: "no branch recorded follows the checkout", recorded: "", setup: func() {}, off: false},
		{name: "on the recorded branch, beside a tag of the same name", recorded: "main", setup: func() { testutil.RunGit(t, repo, "tag", "main") }, off: false},
		{name: "a record of heads/main that the same-name tag made reconcile write", recorded: "heads/main", setup: func() {}, off: false},
		{name: "reconcile's HEAD for a detached checkout is no record", recorded: "HEAD", setup: func() { testutil.RunGit(t, repo, "switch", "-q", "-c", "feature") }, off: false},
		{name: "another branch", recorded: "main", setup: func() {}, branch: "feature", off: true},
		{name: "detached", recorded: "main", setup: func() { testutil.RunGit(t, repo, "switch", "-q", "--detach") }, branch: "HEAD", off: true},
		{name: "a real branch named heads/main", recorded: "heads/main", setup: func() {
			testutil.RunGit(t, repo, "switch", "-q", "main")
			testutil.RunGit(t, repo, "update-ref", "refs/heads/heads/main", "HEAD")
		}, branch: "main", off: true},
	}
	for _, c := range cases {
		record(c.recorded)
		c.setup()
		branch, tracked, off := OffTrackedBranch(source, repo)
		if off != c.off || off && (branch != c.branch || tracked != c.recorded) {
			t.Errorf("%s: got %q, %q, %v; want off=%v on %q", c.name, branch, tracked, off, c.off, c.branch)
		}
	}
	if got := OffBranchReason("HEAD", "main"); got != "detached HEAD, tracking main" {
		t.Errorf("detached reason = %q", got)
	}
}

// A replaced skills repo is recorded with its new source at once. An agent repo
// is recorded by RecordTrackedAgentRepo, which leaves out the default branch. An
// insteadOf alias stays on this machine.
func TestInstallTrackedRepo_ReplacedRecord(t *testing.T) {
	repo := initTestRepo(t)
	writeRepoFile(t, repo, "x/SKILL.md", "---\nname: x\n---\n# x\n")
	writeRepoFile(t, repo, "agents/a.md", "---\nname: a\n---\n# a\n")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "seed")
	source, err := ParseSource(localFileURL(repo))
	if err != nil {
		t.Fatal(err)
	}
	real := source.CloneURL
	source.CloneURL = "https://alias.example/r.git"
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+real+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", source.CloneURL)
	for kind, want := range map[string]string{"skill": real, "agent": "old"} {
		root := t.TempDir()
		opts := InstallOptions{Name: "team", Kind: kind, SkipAudit: true}
		if _, err := InstallTrackedRepo(source, root, opts); err != nil {
			t.Fatal(err)
		}
		store := NewMetadataStore()
		store.Set("_team", &MetadataEntry{Source: "old", Tracked: true, Kind: kind})
		if err := store.Save(root); err != nil {
			t.Fatal(err)
		}
		opts.Force = true
		if _, err := InstallTrackedRepo(source, root, opts); err != nil {
			t.Fatal(err)
		}
		if got := LoadMetadataOrNew(root).GetByPath("_team"); got == nil || got.Source != want {
			t.Errorf("%s: record = %+v, want source %q", kind, got, want)
		}
	}
}

// A login that an insteadOf rule adds is this machine's; the record of a global
// source is pushed.
func TestOriginToRecord(t *testing.T) {
	for _, tc := range []struct{ name, origin, rule, from, want string }{
		{"no rule", "https://user:s3cret@host.example/r.git", "", "", "https://user:s3cret@host.example/r.git"},
		{"adds a login", "https://host.example/r.git", "https://user:s3cret@host.example/", "https://host.example/", "https://host.example/r.git"},
		{"alias", "work:r.git", "https://user:s3cret@host.example/", "work:", "https://user:s3cret@host.example/r.git"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			repo := filepath.Join(root, "_r")
			runGit(t, root, "init", "-q", repo)
			runGit(t, repo, "remote", "add", "origin", tc.origin)
			if tc.rule != "" {
				runGit(t, repo, "config", "url."+tc.rule+".insteadOf", tc.from)
			}
			store := NewMetadataStore()
			store.Set("_r", &MetadataEntry{Source: "old", Tracked: true})
			if err := store.Save(root); err != nil {
				t.Fatal(err)
			}
			if err := recordTrackedSource(root, "_r"); err != nil {
				t.Fatal(err)
			}
			if got := LoadMetadataOrNew(root).GetByPath("_r"); got == nil || got.Source != tc.want {
				t.Errorf("record = %+v, want source %q", got, tc.want)
			}
		})
	}
}
