package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

const oldAgentHash = "sha256:old"

// writeAgent writes an agent file and returns its hash.
func writeAgent(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name+".md")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHashFormatted(path)
	if err != nil {
		t.Fatal(err)
	}
	return hash
}

func TestAgentLock_SaveKeepsAnUnchangedFileAndRemovesAnEmptyOne(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, AgentLockFileName)
	lock := &AgentLock{Agents: map[string]AgentPin{"one": {Source: "s", Commit: "c"}}}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	if err := lock.Save(dir); err != nil {
		t.Errorf("saving an unchanged lock wrote it again: %v", err)
	}
	got, err := LoadAgentLock(dir)
	if err != nil || got.Agents["one"].Commit != "c" {
		t.Fatalf("lock = %+v, %v", got, err)
	}
	delete(got.Agents, "one")
	if err := got.Save(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("an empty lock is still there: %v", err)
	}
}

func TestAgentLock_Frozen(t *testing.T) {
	commit := strings.Repeat("a", 40)
	lock := &AgentLock{Agents: map[string]AgentPin{
		"ok":    {Source: "s", Commit: commit},
		"short": {Source: "s", Commit: "abc"},
	}}
	for _, tt := range []struct {
		name, source, branch string
		want                 FrozenStatus
	}{
		{"ok", "s", "", FrozenMatch},
		{"ok", "other", "", FrozenSourceDiffers},
		{"ok", "s", "dev", FrozenSourceDiffers},
		{"none", "s", "", FrozenNotLocked},
		{"short", "s", "", FrozenNoCommit},
	} {
		if _, got := lock.Frozen(tt.name, tt.source, tt.branch); got != tt.want {
			t.Errorf("Frozen(%q, %q, %q) = %v, want %v", tt.name, tt.source, tt.branch, got, tt.want)
		}
	}
}

// config.yaml comes from Git, and the names in it become paths.
func TestDeclaredAgents_RefusesNamesOutsideTheFolder(t *testing.T) {
	declared := []SkillEntryDTO{
		{Name: "../../evil", Source: "github.com/o/r/evil.md"},
		{Name: "x", Group: "../..", Source: "github.com/o/r/x.md"},
		{Name: ".hidden", Source: "github.com/o/r/h.md"},
		{Name: "repo", Source: "github.com/o/r", Tracked: true},
		{Name: "fine", Group: "team", Source: "github.com/o/r/fine.md"},
	}
	agents, failures, err := DeclaredAgents(NewMetadataStore(), t.TempDir(), declared, &AgentLock{}, ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 4 || len(agents) != 1 || agents[0].Name != "team/fine" {
		t.Errorf("agents = %+v, failures = %+v, want only team/fine", agents, failures)
	}
}

func TestFollowDeclaredAgents(t *testing.T) {
	const source = "https://example.com/o/r.git/agents/one.md"
	declared := []SkillEntryDTO{{Name: "one", Source: source}}
	for _, tt := range []struct {
		name     string
		recorded string // hash in the record: "" none, "same" the file's
		pinned   string // hash in the lock, likewise
		known    bool
		want     string // hash in the record afterwards; "-" for no version
	}{
		{"no record, file as locked", "", "same", false, "same"},
		{"no record, file edited", "", oldAgentHash, false, oldAgentHash},
		{"no record and no pin", "", "", false, "-"},
		{"a teammate updated it", oldAgentHash, "same", false, "same"},
		{"edited here", oldAgentHash, oldAgentHash, false, oldAgentHash},
		{"edited here, no pin", oldAgentHash, "", false, oldAgentHash},
		{"file as recorded, lock behind", "same", oldAgentHash, false, "same"},
		{"this command wrote the record", oldAgentHash, "same", true, oldAgentHash},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			same := writeAgent(t, dir, "one", "# One\n")
			hash := func(s string) string { return strings.ReplaceAll(s, "same", same) }
			store, lock := NewMetadataStore(), &AgentLock{Agents: map[string]AgentPin{}}
			if tt.recorded != "" {
				store.Set("one", &MetadataEntry{Kind: MetadataKindAgent, Source: source, FileHashes: map[string]string{"one.md": hash(tt.recorded)}})
			}
			if tt.pinned != "" {
				lock.Agents["one"] = AgentPin{Source: source, FileHash: hash(tt.pinned)}
			}
			FollowDeclaredAgents(store, dir, declared, lock, map[string]bool{"one": tt.known}, ParseOptions{})
			got := store.GetExact("one")
			if got == nil {
				t.Fatal("no record")
			}
			want := hash(tt.want)
			if want == "-" {
				want = ""
			}
			if got.FileHashes["one.md"] != want {
				t.Errorf("recorded hash = %q, want %q", got.FileHashes["one.md"], want)
			}
		})
	}
}

// Git checks a teammate's agent out with other line endings than the pin has.
func TestFollowDeclaredAgents_OtherLineEndings(t *testing.T) {
	const source = "https://example.com/o/r.git/agents/one.md"
	for _, tt := range []struct {
		name, pinned, file string
		recorded, modified bool // recorded: installed here as pinned, before the checkout
	}{
		{"LF locked, CRLF here", "# One\nText\n", "# One\r\nText\r\n", false, false},
		{"CRLF locked, LF here", "# One\r\nText\r\n", "# One\nText\n", false, false},
		{"installed with LF, CRLF here", "# One\nText\n", "# One\r\nText\r\n", true, false},
		{"edited here with CRLF", "# One\nText\n", "# One\r\nMine\r\n", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			hash := writeAgent(t, dir, "one", tt.pinned)
			lock := &AgentLock{Agents: map[string]AgentPin{"one": {Source: source, FileHash: hash}}}
			writeAgent(t, dir, "one", tt.file)
			store := NewMetadataStore()
			if tt.recorded {
				store.Set("one", &MetadataEntry{Kind: MetadataKindAgent, Source: source, FileHashes: map[string]string{"one.md": hash}})
			}
			FollowDeclaredAgents(store, dir, []SkillEntryDTO{{Name: "one", Source: source}}, lock, nil, ParseOptions{})
			if got := store.GetExact("one").AgentLocallyModified(filepath.Join(dir, "one.md")); got != tt.modified {
				t.Errorf("modified = %v, want %v", got, tt.modified)
			}
		})
	}
}

// A repo of another origin at the declared place is not the declared one.
func TestFollowDeclaredAgents_RepoOfAnotherOrigin(t *testing.T) {
	remote, dir := agentRemote(t), t.TempDir()
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up"})
	store := NewMetadataStore()
	declared := []SkillEntryDTO{{Name: "_up", Source: "https://example.com/o/other.git", Tracked: true}}
	if FollowDeclaredAgents(store, dir, declared, &AgentLock{}, nil, ParseOptions{}) || store.Has("_up") {
		t.Error("recorded a repo of another origin as the declared one")
	}
	declared[0].Source = remote
	if !FollowDeclaredAgents(store, dir, declared, &AgentLock{}, nil, ParseOptions{}) || !store.Has("_up") {
		t.Error("want the declared repo recorded")
	}
}

// The record made from a config finds its source again, as an installed one does.
func TestDeclaredAgentRecord_FindsItsSource(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeAgent(t, filepath.Join(project, "shared"), "one", "# One\n")
	for _, source := range []string{"./shared/one.md", agentRemote(t) + "//agents/one.md"} {
		record, err := declaredAgentRecord(SkillEntryDTO{Name: "one", Source: source}, ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		found, err := DiscoverAgentSource(record, project, ParseOptions{})
		if err != nil {
			t.Errorf("%s: %v", source, err)
			continue
		}
		if len(found.Agents) == 0 {
			t.Errorf("%s: no agent found", source)
		}
		CleanupDiscovery(found)
	}
}

// An update of the lock moves the tracked repo of a teammate, unless it has edits.
func TestRestoreAgents_MovesARepoToItsLockedCommit(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	bare := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, bare, "main", map[string]string{"agents/one.md": "# One\n"})
	remote := fileURL(bare)
	first := testutil.RunGit(t, bare, "rev-parse", "main")
	seed := filepath.Join(base, "seed-main")
	writeAgent(t, filepath.Join(seed, "agents"), "one", "# Two\n")
	testutil.RunGit(t, seed, "commit", "-qam", "next")
	testutil.RunGit(t, seed, "push", "-q", "origin", "HEAD:main")
	trackAgents(t, dir, remote, "", InstallOptions{Name: "up"})
	repo := filepath.Join(dir, "_up")
	declared := []AgentDeclaration{{Name: "_up", Present: true, Commit: first, Entry: &MetadataEntry{Source: remote, Kind: MetadataKindAgent, Tracked: true}}}

	writeAgent(t, filepath.Join(repo, "agents"), "one", "# Mine\n")
	if r := RestoreAgents(dir, declared, InstallOptions{Update: true, Quiet: true, SkipAudit: true}); len(r.Relocked) != 0 || InstalledCommit(repo, nil) == first {
		t.Fatalf("result = %+v, want the edited repo left where it is", r)
	}
	testutil.ConfigureGitUser(t, repo)
	testutil.RunGit(t, repo, "commit", "-qam", "mine")
	if r := RestoreAgents(dir, declared, InstallOptions{Update: true, Quiet: true, SkipAudit: true}); len(r.Relocked) != 0 || len(r.Failures) != 1 {
		t.Fatalf("result = %+v, want the repo with a commit of its own left where it is", r)
	}
	if r := RestoreAgents(dir, declared, InstallOptions{Force: true, Quiet: true, SkipAudit: true}); len(r.Relocked) != 1 {
		t.Fatalf("result = %+v, want --force to replace the commit, as the refusal says", r)
	}
	testutil.RunGit(t, repo, "merge", "-q", "--ff-only", "origin/HEAD")
	if r := RestoreAgents(dir, declared, InstallOptions{Quiet: true, SkipAudit: true}); len(r.Relocked) != 0 {
		t.Fatalf("result = %+v, want nothing moved without Update", r)
	}
	if r := RestoreAgents(dir, declared, InstallOptions{Update: true, Quiet: true, SkipAudit: true}); len(r.Relocked) != 1 || InstalledCommit(repo, nil) != first {
		t.Errorf("result = %+v, want the repo at its locked commit", r)
	}
}

// A repo whose origin is not the declared one is no older or newer version of it.
func TestDeclaredAgents_RefusesARepoOfAnotherOrigin(t *testing.T) {
	dir := t.TempDir()
	trackAgents(t, dir, agentRemote(t), "", InstallOptions{Name: "up", Into: "grp"})
	declared, failures, err := DeclaredAgents(NewMetadataStore(), dir, []SkillEntryDTO{{Name: "_up", Group: "grp", Source: "https://example.com/o/other.git", Tracked: true}}, &AgentLock{}, ParseOptions{})
	if err != nil || len(declared) != 0 || len(failures) != 1 || !strings.Contains(failures[0].Err.Error(), "other.git") ||
		!strings.Contains(failures[0].Err.Error(), "--name _up --into grp --force") {
		t.Errorf("declared = %+v, failures = %+v, %v, want the repo refused as a copy from elsewhere", declared, failures, err)
	}
}

// Install names a repo's folder after its URL, so the name can hold a dot.
func TestDeclaredAgents_AcceptsARepoNameWithADot(t *testing.T) {
	dir, remote := t.TempDir(), agentRemote(t)
	trackAgents(t, dir, remote, "", InstallOptions{Name: "acme-my.agents"})
	declared, failures, err := DeclaredAgents(NewMetadataStore(), dir, []SkillEntryDTO{{Name: "_acme-my.agents", Source: remote, Tracked: true}}, &AgentLock{}, ParseOptions{})
	if err != nil || len(failures) != 0 || len(declared) != 1 || !declared[0].Present {
		t.Errorf("declared = %+v, failures = %+v, %v, want the installed repo accepted", declared, failures, err)
	}
}

// An insteadOf rule sends the clone elsewhere; the source stays the declared one.
func TestDeclaredAgents_AcceptsARepoClonedThroughInsteadOf(t *testing.T) {
	dir, remote := t.TempDir(), agentRemote(t)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+remote+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://example.com/o/r.git")
	const source = "https://example.com/o/r.git"
	trackAgents(t, dir, source, "", InstallOptions{Name: "up"})
	entries := []SkillEntryDTO{{Name: "_up", Source: source, Tracked: true}}
	declared, failures, err := DeclaredAgents(NewMetadataStore(), dir, entries, &AgentLock{}, ParseOptions{})
	if err != nil || len(failures) != 0 || len(declared) != 1 {
		t.Errorf("declared = %+v, failures = %+v, %v, want the repo accepted", declared, failures, err)
	}

	store := NewMetadataStore()
	if !FollowDeclaredAgents(store, dir, entries, &AgentLock{}, nil, ParseOptions{}) || store.GetExact("_up") == nil {
		t.Error("the repo got no record")
	}

	store = NewMetadataStore()
	store.Set("old/_up", trackedAgentEntry("old/_up", source, ""))
	if got := store.MovedAgentRecord(dir, "_up", true); got != "old/_up" {
		t.Errorf("moved record = %q, want old/_up", got)
	}

	parsed, err := ParseSource(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InstallTrackedRepo(parsed, dir, InstallOptions{Name: "up", Kind: MetadataKindAgent, SkipAudit: true}); !errors.Is(err, ErrSkipSameRepo) {
		t.Errorf("second install: %v, want the same repo skipped", err)
	}
}

// Agents of one repository may be locked at different commits.
func TestRestoreAgents_InstallsEachAgentAtItsCommit(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	bare := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, bare, "main", map[string]string{"agents/one.md": "# Old\n", "agents/two.md": "# Old\n"})
	first := testutil.RunGit(t, bare, "rev-parse", "main")
	seed := filepath.Join(base, "seed-main")
	writeAgent(t, filepath.Join(seed, "agents"), "one", "# New\n")
	writeAgent(t, filepath.Join(seed, "agents"), "two", "# New\n")
	testutil.RunGit(t, seed, "commit", "-qam", "next")
	testutil.RunGit(t, seed, "push", "-q", "origin", "HEAD:main")
	second := testutil.RunGit(t, bare, "rev-parse", "main")
	source := fileURL(bare) + "//agents/"
	lock := &AgentLock{Agents: map[string]AgentPin{
		"one": {Source: source + "one.md", Commit: first},
		"two": {Source: source + "two.md", Commit: second},
	}}
	declared, failures, err := DeclaredAgents(NewMetadataStore(), dir, []SkillEntryDTO{{Name: "one", Source: source + "one.md"}, {Name: "two", Source: source + "two.md"}}, lock, ParseOptions{})
	if err != nil || len(failures) != 0 {
		t.Fatalf("declared = %+v, %+v, %v", declared, failures, err)
	}
	if r := RestoreAgents(dir, declared, InstallOptions{Quiet: true, SkipAudit: true}); len(r.Agents) != 2 {
		t.Fatalf("result = %+v, want both installed", r)
	}
	for name, want := range map[string]string{"one": "# Old\n", "two": "# New\n"} {
		if got, err := os.ReadFile(filepath.Join(dir, name+".md")); err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != want { // git may check out CRLF on Windows
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
}

// A file of the same name elsewhere may be the declared agent, moved and edited.
func TestDeclaredAgents_NamesAFileElsewhere(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "team"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeAgent(t, filepath.Join(dir, "team"), "one", "# One\n")
	agents, _, err := DeclaredAgents(NewMetadataStore(), dir, []SkillEntryDTO{{Name: "one", Source: "github.com/o/r/one.md"}}, &AgentLock{}, ParseOptions{})
	if err != nil || len(agents) != 1 || agents[0].MovedTo != "team/one" {
		t.Errorf("agents = %+v, %v, want team/one named", agents, err)
	}
}

// The clone keeps the login that config.yaml leaves out.
func TestCheckRepoOrigin_IgnoresLogin(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://user:s3cret@example.com/o/r.git"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := checkRepoOrigin(dir, "_r", &MetadataEntry{Source: "https://example.com/o/r.git"}, ParseOptions{}); err != nil {
		t.Errorf("the same repository is refused: %v", err)
	}
	err := checkRepoOrigin(dir, "_r", &MetadataEntry{Source: "https://example.com/o/other.git"}, ParseOptions{})
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("another repository: got %v, want an error without the login", err)
	}
}
