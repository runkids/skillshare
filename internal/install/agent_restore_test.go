package install

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/testutil"
	"skillshare/internal/utils"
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

func trackAgents(t *testing.T, agentsDir, raw, branch string, opts InstallOptions) *Source {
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
	return source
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

// The record of a repo installed from a folder names it the way its clone does,
// or the next install takes the clone for another repository.
func TestRecordTrackedAgentRepo_FromALocalPath(t *testing.T) {
	dir, remote := t.TempDir(), agentRemote(t)
	local := filepath.Join(t.TempDir(), "my agents")
	testutil.RunGit(t, "", "clone", "-q", remote, local)
	source := trackAgents(t, dir, local, "", InstallOptions{Name: "up"})
	if err := RecordTrackedAgentRepo(dir, "_up", source, false); err != nil {
		t.Fatal(err)
	}
	declared := []SkillEntryDTO{{Name: "_up", Source: agentRecord(t, dir, "_up").Source, Tracked: true}}
	if _, failures, err := DeclaredAgents(NewMetadataStore(), dir, declared, &AgentLock{}, ParseOptions{}); err != nil || len(failures) != 0 {
		t.Errorf("source %q: failures = %+v, %v, want the repo accepted", declared[0].Source, failures, err)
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

// The clone keeps the login that its record leaves out.
func TestAdoptTrackedAgentRepos_FollowsAMovedRepoWithLogin(t *testing.T) {
	const clean, login = "https://example.com/org/r.git", "https://user:s3cret@example.com/org/r.git"
	dir := t.TempDir()
	trackAgents(t, dir, agentRemote(t), "", InstallOptions{Name: "up", Into: "team"})
	mustRunGit(t, filepath.Join(dir, "team", "_up"), "remote", "set-url", "origin", login)
	store := LoadMetadataOrNew(dir)
	store.Set("_up", trackedAgentEntry("_up", clean, ""))
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if old, moved := agentRecord(t, dir, "_up"), agentRecord(t, dir, "team/_up"); old != nil || moved == nil || moved.Source != clean {
		t.Errorf("records = %+v, %+v, want the record at team/_up only", old, moved)
	}

	fresh := NewMetadataStore()
	declared := []SkillEntryDTO{{Name: "_up", Group: "team", Tracked: true, Source: clean}}
	if !FollowDeclaredAgents(fresh, dir, declared, &AgentLock{}, nil, ParseOptions{}) || fresh.GetExact("team/_up") == nil {
		t.Error("the declared repo got no record")
	}
}

func TestRestoreAgents(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	store := LoadMetadataOrNew(dir)
	single := func(file string) *MetadataEntry {
		return &MetadataEntry{Kind: MetadataKindAgent, Source: remote + "//agents/" + file, Subdir: "agents/" + file}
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
	} else if got := result.Failures[0].Err.Error(); got != "its repository no longer has it" {
		t.Errorf("failure = %q", got)
	}
	if want := []string{"_dev: audit skipped (--skip-audit)", "two: audit skipped (--skip-audit)"}; !slices.Equal(result.Warnings, want) {
		t.Errorf("warnings = %q, want %q: the number of agents is not a warning", result.Warnings, want)
	}
	if result.Moved["one"] != "team/one" || !slices.Equal(result.Skipped, []string{"_mine", "kept"}) {
		t.Errorf("moved %v, skipped %v", result.Moved, result.Skipped)
	}
	for file, want := range map[string]string{"kept.md": "mine", "_mine/notes.txt": "mine", "two.md": "# Two\n", "_dev/agents/dev.md": "# Dev\n"} {
		if got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file))); err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != want {
			t.Errorf("%s = %q, %v, want %q", file, got, err, want)
		}
	}
	if branch, err := currentBranch(filepath.Join(dir, "_dev")); err != nil || branch != "dev" {
		t.Errorf("_dev is on %q, %v, want dev", branch, err)
	}
}

func TestAdoptTrackedAgentRepos_LeavesOtherRepos(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "kept"})
	trackAgents(t, dir, remote, "", InstallOptions{Name: "private"})
	trackAgents(t, dir, remote, "", InstallOptions{Name: "local"})
	trackAgents(t, dir, remote, "", InstallOptions{Name: "plain"})
	mustRunGit(t, filepath.Join(dir, "_private"), "remote", "set-url", "origin", "https://user:s3cr3t@example.com/org/private.git")
	mustRunGit(t, filepath.Join(dir, "_local"), "remote", "remove", "origin")
	store := LoadMetadataOrNew(dir)
	store.Set("_kept", trackedAgentEntry("_kept", "https://example.com/recorded", ""))
	// Gone from their paths: one has another name than _plain, one another source than _private.
	store.Set("old/_other", trackedAgentEntry("old/_other", remote, ""))
	store.Set("old/_private", trackedAgentEntry("old/_private", "https://example.com/another", ""))
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_kept"); got == nil || got.Source != "https://example.com/recorded" {
		t.Errorf("_kept = %+v, want its record unchanged", got)
	}
	if got := agentRecord(t, dir, "_private"); got == nil || got.Source != "https://example.com/org/private.git" {
		t.Errorf("_private = %+v, want its origin without the password", got)
	}
	if got := agentRecord(t, dir, "_local"); got != nil {
		t.Errorf("_local = %+v, want no record without an origin", got)
	}
	if agentRecord(t, dir, "old/_other") == nil || agentRecord(t, dir, "old/_private") == nil {
		t.Error("the record of another repo was moved")
	}
}

// An install that finds the repo already there leaves its branch, so it must not
// record the branch that was asked for: updates would then refuse the checkout.
func TestRecordTrackedAgentRepo_ExistingCheckoutKeepsItsBranch(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up"})
	source, _ := ParseSource(remote)
	source.Branch = "dev"
	if err := RecordTrackedAgentRepo(dir, "_up", source, true); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_up"); got == nil || got.Branch != "" {
		t.Errorf("record = %+v, want no branch", got)
	}
	// --update --branch pulls the branch that is checked out.
	if err := RecordTrackedAgentRepo(dir, "_up", source, false); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_up"); got.Branch != "" {
		t.Errorf("branch after --update = %q, want none", got.Branch)
	}
	// A fresh clone of a tag is detached; the tag has to be recorded.
	mustRunGit(t, filepath.Join(dir, "_up"), "checkout", "-q", "--detach")
	source.Branch = "v1"
	if err := RecordTrackedAgentRepo(dir, "_up", source, false); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_up"); got.Branch != "v1" {
		t.Errorf("branch of a tag = %q, want v1", got.Branch)
	}
}

// Only what is known to be gone may be installed again.
func TestRecordedAgents_UnreadableFolderIsNotGone(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("needs a folder it cannot read")
	}
	dir := t.TempDir()
	store := LoadMetadataOrNew(dir)
	store.Set("team/one", &MetadataEntry{Kind: MetadataKindAgent, Source: "https://example.com/org/up/agents/one.md", Group: "team"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	team := filepath.Join(dir, "team")
	if err := os.Mkdir(team, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(team, 0o755) }) //nolint:errcheck
	declared, err := RecordedAgents(dir)
	if err == nil && (len(declared) != 1 || !declared[0].Present) {
		t.Errorf("declared = %+v, want team/one not reported as gone", declared)
	}
}

func TestRecordedAgents(t *testing.T) {
	remote := agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up", Into: "a"})
	store := LoadMetadataOrNew(dir)
	single := func(name string) {
		store.Set(name, &MetadataEntry{Kind: MetadataKindAgent, Source: remote + "//agents/one.md", Group: GroupOf(name)})
	}
	single("upper") // on disk as upper.MD
	single("moved") // now in x/ and y/, neither recorded
	single("twin")  // a recorded agent of the same name is another agent
	single("z/twin")
	store.Set("no-underscore", trackedAgentEntry("no-underscore", remote, ""))
	store.Set("own", &MetadataEntry{Kind: MetadataKindAgent})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"upper.MD", "y/moved.md", "x/moved.md", "z/twin.md"} {
		file = filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("# A\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	declared, err := RecordedAgents(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range declared {
		state := "gone"
		if d.Present {
			state = "present"
		}
		got = append(got, d.Name+" "+state+" "+d.MovedTo)
	}
	slices.Sort(got)
	want := []string{"moved gone x/moved", "twin gone ", "upper present ", "z/twin present "}
	if !slices.Equal(got, want) {
		t.Errorf("declared = %q, want %q", got, want)
	}
}

// A detached checkout is on no branch that an update could follow.
func TestAdoptTrackedAgentRepos_DetachedHeadRecordsNoBranch(t *testing.T) {
	dir := t.TempDir()
	trackAgents(t, dir, agentRemote(t), "", InstallOptions{Name: "up"})
	mustRunGit(t, filepath.Join(dir, "_up"), "checkout", "-q", "--detach")
	if err := AdoptTrackedAgentRepos(dir); err != nil {
		t.Fatal(err)
	}
	if got := agentRecord(t, dir, "_up"); got == nil || got.Branch != "" {
		t.Errorf("record = %+v, want no branch", got)
	}
}

// Only the agent that was recorded takes the record along, not one that merely
// has its name.
func TestMovedAgentRecord(t *testing.T) {
	remote, other := agentRemote(t), agentRemote(t)
	dir := t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up", Into: "new"})
	trackAgents(t, dir, other, "", InstallOptions{Name: "up", Into: "other"})
	write := func(file, body string) string {
		file = filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return file
	}
	hash, err := utils.FileHashFormatted(write("new/one.md", "# One\n"))
	if err != nil {
		t.Fatal(err)
	}
	write("mine/one.md", "# Mine\n")
	write("new/two.md", "# One\n")
	write("still.md", "# One\n")
	write("own/one.md", "# One\n")
	write("new/still.md", "# One\n")
	store := NewMetadataStore()
	for _, name := range []string{"one", "still"} {
		store.Set(name, &MetadataEntry{Kind: MetadataKindAgent, Source: "https://example.com/" + name, FileHashes: map[string]string{"one.md": hash, "still.md": hash}})
	}
	store.Set("own/one", &MetadataEntry{Kind: MetadataKindAgent, Source: "https://example.com/own", Group: "own"})
	store.Set("_up", trackedAgentEntry("_up", remote, ""))
	store.AcceptFindings("one.md", []string{"x"})
	for _, tt := range []struct {
		name string
		repo bool
		want string
	}{
		{"mine/one", false, ""},
		{"new/two", false, ""},
		{"own/one", false, ""},
		{"new/still", false, ""},
		{"other/_up", true, ""},
		{"new/one", false, "one"},
		{"new/_up", true, "_up"},
		{"new/one", false, ""},
	} {
		got := store.MovedAgentRecord(dir, tt.name, tt.repo)
		if got != tt.want {
			t.Errorf("%s has the record of %q, want %q", tt.name, got, tt.want)
		} else if got != "" {
			store.MoveAgentRecord(got, tt.name)
		}
	}
	if got := store.List(); !slices.Equal(got, []string{"new/_up", "new/one", "own/one", "still"}) {
		t.Errorf("records = %v", got)
	}
	if store.Get("new/one").Group != "new" || len(store.AuditAccepted["new/one.md"]) != 1 || len(store.AuditAccepted) != 1 {
		t.Errorf("group %q, accepted %v, want both to follow", store.Get("new/one").Group, store.AuditAccepted)
	}
}
