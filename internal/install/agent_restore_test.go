package install

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/testutil"
)

// agentRemote returns a file URL whose main branch holds agents/one.md and
// agents/two.md; dev adds agents/dev.md.
func agentRemote(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	files := map[string]string{"agents/one.md": "# One\n", "agents/two.md": "# Two\n", "docs/x.md": "# X\n"}
	testutil.SeedRemoteBranch(t, base, remote, "main", files)
	testutil.SeedRemoteBranch(t, base, remote, "dev", map[string]string{"agents/dev.md": "# Dev\n"})
	testutil.RunGit(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	return fileURL(remote)
}

func trackAgents(t *testing.T, agentsDir, raw, branch string, opts InstallOptions) {
	t.Helper()
	source, err := ParseSource(raw)
	if err != nil {
		t.Fatal(err)
	}
	source.Branch = branch
	opts.Kind, opts.SkipAudit = MetadataKindAgent, true
	if _, err := InstallTrackedRepo(source, agentsDir, opts); err != nil {
		t.Fatal(err)
	}
}

func agentRecord(t *testing.T, agentsDir, name string) *MetadataEntry {
	t.Helper()
	store, err := LoadMetadata(agentsDir)
	if err != nil {
		t.Fatal(err)
	}
	return store.Get(name)
}

func TestRecordTrackedAgentRepo(t *testing.T) {
	dir := t.TempDir()
	source, err := ParseSource("https://user:s3cr3t@example.com/org/up.git")
	if err != nil {
		t.Fatal(err)
	}
	source.Branch = "dev"
	if err := RecordTrackedAgentRepo(dir, "team/_up", source, false); err != nil {
		t.Fatal(err)
	}
	got := agentRecord(t, dir, "team/_up")
	if got == nil || got.Source != "https://example.com/org/up.git" || got.Kind != MetadataKindAgent || !got.Tracked || got.Group != "team" || got.Branch != "dev" {
		t.Fatalf("record = %+v, want the repo without its password", got)
	}

	source.Branch = ""
	if err := RecordTrackedAgentRepo(dir, "team/_up", source, true); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "team/_up"); got.Branch != "dev" {
		t.Errorf("branch = %q, want the record of a repo that was already there kept", got.Branch)
	}
}

func TestAdoptTrackedAgentRepos(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "main"})
	trackAgents(t, dir, remote, "dev", InstallOptions{Name: "dev", Into: "team"})
	trackAgents(t, dir, remote+"//agents", "", InstallOptions{Name: "part"})

	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_main"); got == nil || got.Source != remote || got.Branch != "" {
		t.Errorf("_main = %+v, want its origin and no branch, which would stop updates on another one", got)
	}
	if got := agentRecord(t, dir, "team/_dev"); got == nil || got.Branch != "dev" || got.Group != "team" {
		t.Errorf("team/_dev = %+v, want branch dev", got)
	}
	if got := agentRecord(t, dir, "_part"); got != nil {
		t.Errorf("_part = %+v, want no record: it would clone the whole repository", got)
	}
}

func TestAdoptTrackedAgentRepos_FollowsAMovedRepo(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up"})
	source, _ := ParseSource(remote)
	if err := RecordTrackedAgentRepo(dir, "_up", source, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "team"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "_up"), filepath.Join(dir, "team", "_up")); err != nil {
		t.Fatal(err)
	}
	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if old, moved := agentRecord(t, dir, "_up"), agentRecord(t, dir, "team/_up"); old != nil || moved == nil || moved.Group != "team" {
		t.Errorf("records = %+v, %+v, want the record at team/_up only", old, moved)
	}
	if ignored, err := GitignoreContains(filepath.Join(dir, ".gitignore"), "team/_up"); err != nil || !ignored {
		t.Errorf("team/_up ignored = %v, %v, want the entry to follow", ignored, err)
	}
	// A copy whose record is still in place is another repo, not a move.
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up"})
	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if agentRecord(t, dir, "_up") == nil || agentRecord(t, dir, "team/_up") == nil {
		t.Error("want a record for each of the two repos")
	}
}

func TestRestoreAgents(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	store := LoadMetadataOrNew(dir)
	single := func(file string) *MetadataEntry {
		return &MetadataEntry{Kind: MetadataKindAgent, Source: remote + "//agents/" + file}
	}
	repo := func(branch string) *MetadataEntry {
		return &MetadataEntry{Kind: MetadataKindAgent, Tracked: true, Source: remote, Branch: branch}
	}
	store.Set("one", single("one.md"))
	store.Set("two", single("two.md"))
	store.Set("kept", single("one.md"))
	store.Set("gone", single("gone.md"))
	store.Set("_dev", repo("dev"))
	store.Set("_mine", repo(""))
	store.Set("local", &MetadataEntry{Kind: MetadataKindAgent})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	// What the user has under a recorded name, and one.md in a folder.
	for file, body := range map[string]string{"kept.md": "mine", "_mine/notes.txt": "mine", "team/one.md": "moved"} {
		path := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	declared, err := RecordedAgents(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Force must not reach the installs: nothing here replaces a file.
	result := RestoreAgents(dir, declared, InstallOptions{Force: true, Update: true, SkipAudit: true, Quiet: true})

	if !slices.Equal(result.Installed(), []string{"_dev", "two"}) {
		t.Errorf("installed %v, want _dev and two", result.Installed())
	}
	if len(result.Failures) != 1 || result.Failures[0].Name != "gone" {
		t.Errorf("failures = %+v, want gone only", result.Failures)
	}
	if result.Moved["one"] != "team/one" || !slices.Equal(result.Skipped, []string{"_mine", "kept"}) {
		t.Errorf("moved %v, skipped %v", result.Moved, result.Skipped)
	}
	for file, want := range map[string]string{"kept.md": "mine", "_mine/notes.txt": "mine", "two.md": "# Two\n", "_dev/agents/dev.md": "# Dev\n"} {
		if got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file))); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", file, got, err, want)
		}
	}
	if branch, err := currentBranch(filepath.Join(dir, "_dev")); err != nil || branch != "dev" {
		t.Errorf("_dev is on %q, %v, want dev", branch, err)
	}
}
