package check

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"skillshare/internal/install"
)

// fakeRemote answers from maps keyed by "url" or "url@branch" and records
// every call.
type fakeRemote struct {
	hashes map[string]string
	trees  map[string]map[string]string
	// skills are the skill folders a remote's tree lists, keyed like trees.
	skills map[string][]string

	mu    sync.Mutex
	calls []string
}

func fakeRef(repoURL, branch string) string {
	if branch == "" {
		return repoURL
	}
	return repoURL + "@" + branch
}

func (f *fakeRemote) record(call string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
}

// Hash names "main" as the default branch of every remote it can reach.
func (f *fakeRemote) Hash(repoURL, branch string) (string, string, error) {
	ref := fakeRef(repoURL, branch)
	f.record("hash " + ref)
	hash, ok := f.hashes[ref]
	if !ok {
		return "", "", errors.New("unreachable")
	}
	if branch != "" {
		return hash, "", nil
	}
	return hash, "main", nil
}

func (f *fakeRemote) TreeHashes(repoURL, branch string) *RemoteTrees {
	ref := fakeRef(repoURL, branch)
	f.record("trees " + ref)
	if f.trees[ref] == nil && f.skills[ref] == nil {
		return nil
	}
	return &RemoteTrees{Hashes: f.trees[ref], SkillPaths: f.skills[ref], SkillPathsKnown: f.skills[ref] != nil}
}

func remoteSkill(name, version, treeHash, subdir string) Skill {
	return Skill{Name: name, Entry: &install.MetadataEntry{
		Source: "src/" + name, RepoURL: "u", Version: version, TreeHash: treeHash, Subdir: subdir,
	}}
}

func TestResolution_DefaultBranchOnlyForSkillsFollowingHEAD(t *testing.T) {
	pinned := remoteSkill("pinned", "c1", "", "")
	pinned.Entry.Branch = "dev"
	remote := &fakeRemote{hashes: map[string]string{"u": "c1", "u@dev": "c1"}}
	results, err := Plan([]Skill{remoteSkill("head", "c1", "", ""), pinned}, "").Run(context.Background(), Options{Remote: remote})
	if err != nil {
		t.Fatal(err)
	}
	got := []string{results[0].DefaultBranch, results[1].DefaultBranch}
	if want := []string{"main", ""}; !reflect.DeepEqual(got, want) {
		t.Fatalf("default branches = %q, want %q", got, want)
	}
}

func TestResolution_Statuses(t *testing.T) {
	tests := []struct {
		name   string
		skills []Skill
		hashes map[string]string
		trees  map[string]map[string]string
		want   []string // statuses, in skill order
		calls  []string
	}{
		{
			name:   "remote unreachable marks every skill an error",
			skills: []Skill{remoteSkill("a", "c1", "t1", "a"), remoteSkill("b", "c1", "", "")},
			want:   []string{"error", "error"},
			calls:  []string{"hash u"},
		},
		{
			name:   "all at the remote commit skips the tree fetch",
			skills: []Skill{remoteSkill("a", "c1", "t1", "a"), remoteSkill("b", "c1", "", "")},
			hashes: map[string]string{"u": "c1"},
			want:   []string{"up_to_date", "up_to_date"},
			calls:  []string{"hash u"},
		},
		{
			name:   "moved commit without recorded tree hashes skips the tree fetch",
			skills: []Skill{remoteSkill("a", "c1", "", "a"), remoteSkill("b", "c1", "t1", "")},
			hashes: map[string]string{"u": "c2"},
			want:   []string{"update_available", "update_available"},
			calls:  []string{"hash u"},
		},
		{
			name: "moved commit is decided per skill by tree hash",
			skills: []Skill{
				remoteSkill("unchanged", "c1", "t1", "skills/unchanged"),
				remoteSkill("slash", "c1", "t1", "/skills/unchanged"),
				remoteSkill("changed", "c1", "t2", "skills/changed"),
				remoteSkill("removed", "c1", "t3", "skills/removed"),
				remoteSkill("notree", "c1", "", "skills/unchanged"),
				remoteSkill("atremote", "c2", "t9", "skills/changed"),
			},
			hashes: map[string]string{"u": "c2"},
			trees:  map[string]map[string]string{"u": {"skills/unchanged": "t1", "skills/changed": "t2b"}},
			want:   []string{"up_to_date", "up_to_date", "update_available", "stale", "update_available", "up_to_date"},
			calls:  []string{"hash u", "trees u"},
		},
		{
			name:   "failed tree fetch falls back to the commit comparison",
			skills: []Skill{remoteSkill("a", "c1", "t1", "a"), remoteSkill("b", "c2", "t2", "b")},
			hashes: map[string]string{"u": "c2"},
			want:   []string{"update_available", "up_to_date"},
			calls:  []string{"hash u", "trees u"},
		},
		{
			name:   "empty remote tree makes a recorded subdir stale",
			skills: []Skill{remoteSkill("a", "c1", "t1", "a")},
			hashes: map[string]string{"u": "c2"},
			trees:  map[string]map[string]string{"u": {}},
			want:   []string{"stale"},
			calls:  []string{"hash u", "trees u"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remote := &fakeRemote{hashes: tt.hashes, trees: tt.trees}
			results, err := Plan(tt.skills, "").Run(context.Background(), Options{Remote: remote})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for i, r := range results {
				if r.Name != tt.skills[i].Name {
					t.Fatalf("result %d is %q, want %q", i, r.Name, tt.skills[i].Name)
				}
				got = append(got, r.Status)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("statuses = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(remote.calls, tt.calls) {
				t.Errorf("remote calls = %v, want %v", remote.calls, tt.calls)
			}
		})
	}
}

func TestResolution_UnreachableRemoteSaysWhy(t *testing.T) {
	results, err := Plan([]Skill{remoteSkill("a", "c1", "", "")}, "").Run(context.Background(), Options{Remote: &fakeRemote{}})
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Message != "unreachable" {
		t.Errorf("message = %q, want the remote error", results[0].Message)
	}
}

func TestResolution_GroupsByURLAndBranch(t *testing.T) {
	entry := func(url, branch, version string) *install.MetadataEntry {
		return &install.MetadataEntry{RepoURL: url, Branch: branch, Version: version}
	}
	skills := []Skill{
		{Name: "head-1", Entry: entry("u", "", "c1")},
		{Name: "dev", Entry: entry("u", "dev", "c1")},
		{Name: "other", Entry: entry("v", "", "c1")},
		{Name: "head-2", Entry: entry("u", "", "c1")},
	}
	remote := &fakeRemote{hashes: map[string]string{"u": "c1", "u@dev": "d1", "v": "c1"}}

	plan := Plan(skills, "")
	if plan.Remotes() != 3 || plan.RemoteSkills() != 4 {
		t.Fatalf("Remotes() = %d, RemoteSkills() = %d, want 3 and 4", plan.Remotes(), plan.RemoteSkills())
	}
	var done []int
	results, err := plan.Run(context.Background(), Options{Remote: remote, OnRemoteDone: func(skills int) {
		done = append(done, skills)
	}})
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]string{}
	var order []string
	for _, r := range results {
		got[r.Name] = r.Status
		order = append(order, r.Name)
	}
	want := map[string]string{"head-1": "up_to_date", "head-2": "up_to_date", "dev": "update_available", "other": "up_to_date"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}
	if wantOrder := []string{"head-1", "head-2", "dev", "other"}; !reflect.DeepEqual(order, wantOrder) {
		t.Errorf("order = %v, want %v", order, wantOrder)
	}
	if wantCalls := []string{"hash u", "hash u@dev", "hash v"}; !reflect.DeepEqual(remote.calls, wantCalls) {
		t.Errorf("remote calls = %v, want %v", remote.calls, wantCalls)
	}
	if wantDone := []int{2, 1, 1}; !reflect.DeepEqual(done, wantDone) {
		t.Errorf("OnRemoteDone got %v, want %v", done, wantDone)
	}
}

func TestResolution_EditedRemoteSkillIsModified(t *testing.T) {
	skill := func(name, version string) Skill {
		dir := filepath.Join(t.TempDir(), name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# v1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		hashes, err := install.ComputeFileHashes(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# edited\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return Skill{Name: name, Dir: dir, Entry: &install.MetadataEntry{RepoURL: "u", Version: version, FileHashes: hashes}}
	}
	remote := &fakeRemote{hashes: map[string]string{"u": "c2"}}

	results, err := Plan([]Skill{skill("current", "c2"), skill("behind", "c1")}, "").Run(context.Background(), Options{Remote: remote})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range results {
		got[r.Name] = r.Status + ": " + r.Message
	}
	want := map[string]string{
		"current": "modified: local changes since install",
		"behind":  "modified: local changes since install; update available upstream",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolution_LocalSkillsComeFirstWithTheirMetadata(t *testing.T) {
	installed := time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)
	skills := []Skill{
		{Name: "remote", Entry: &install.MetadataEntry{Source: "src/remote", RepoURL: "u", Version: "c1", InstalledAt: installed}},
		{Name: "bare"},
		{Name: "local", Entry: &install.MetadataEntry{Source: "src/local", Version: "v1", InstalledAt: installed}},
	}
	remote := &fakeRemote{hashes: map[string]string{"u": "c1"}}

	results, err := Plan(skills, "").Run(context.Background(), Options{Remote: remote})
	if err != nil {
		t.Fatal(err)
	}
	want := []SkillResult{
		{Name: "bare", Status: "local", Local: true},
		{Name: "local", Source: "src/local", Version: "v1", InstalledAt: "2024-05-06", Status: "local", Local: true},
		{Name: "remote", Source: "src/remote", Version: "c1", InstalledAt: "2024-05-06", Status: "up_to_date", DefaultBranch: "main"},
	}
	if !reflect.DeepEqual(results, want) {
		t.Errorf("results:\n got %+v\nwant %+v", results, want)
	}
}

func TestResolution_ParallelKeepsPlanOrder(t *testing.T) {
	var skills []Skill
	hashes := map[string]string{}
	var want []string
	for _, url := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"} {
		skills = append(skills, Skill{Name: url, Entry: &install.MetadataEntry{RepoURL: url, Version: "c1"}})
		hashes[url] = "c1"
		want = append(want, url)
	}
	var mu sync.Mutex
	done := 0
	results, err := Plan(skills, "").Run(context.Background(), Options{
		Remote:   &fakeRemote{hashes: hashes},
		Parallel: true,
		OnRemoteDone: func(skills int) {
			mu.Lock()
			defer mu.Unlock()
			done += skills
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range results {
		got = append(got, r.Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
	if done != len(skills) {
		t.Errorf("OnRemoteDone counted %d skills, want %d", done, len(skills))
	}
}

func TestResolution_StopsBeforeNextRemoteWhenCancelled(t *testing.T) {
	skills := []Skill{
		{Name: "a", Entry: &install.MetadataEntry{RepoURL: "a", Version: "c1"}},
		{Name: "b", Entry: &install.MetadataEntry{RepoURL: "b", Version: "c1"}},
	}
	remote := &fakeRemote{hashes: map[string]string{"a": "c1", "b": "c1"}}
	ctx, cancel := context.WithCancel(context.Background())

	results, err := Plan(skills, "").Run(ctx, Options{Remote: remote, OnRemoteDone: func(int) { cancel() }})
	if !errors.Is(err, context.Canceled) || results != nil {
		t.Fatalf("Run = %v, %v; want nil, context.Canceled", results, err)
	}
	if want := []string{"hash a"}; !reflect.DeepEqual(remote.calls, want) {
		t.Errorf("remote calls = %v, want %v", remote.calls, want)
	}
}

// The dashboard handlers rely on net/http recovering a panic, which it only
// does on the request's goroutine: a panic on another one ends the server.
func TestResolution_SequentialRunStaysOnTheCallersGoroutine(t *testing.T) {
	skills := []Skill{{Name: "a", Entry: &install.MetadataEntry{RepoURL: "a", Version: "c1"}}}
	remote := &fakeRemote{hashes: map[string]string{"a": "c1"}}
	defer func() {
		if recover() == nil {
			t.Fatal("a panic during a sequential Run must reach the caller")
		}
	}()
	Plan(skills, "").Run(context.Background(), Options{Remote: remote, OnRemoteDone: func(int) { panic("boom") }})
}

// TestGitRemoteHash_DefaultBranchUsesAuth verifies that a skill without a
// pinned branch still probes the remote HEAD with token auth, as the
// branch-pinned probe does. The fake git answers ls-remote only when the auth
// env carries the token.
func TestGitRemoteHash_DefaultBranchUsesAuth(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script named git is not found by exec on Windows")
	}
	const token = "ghp_check_default_branch_token"
	fakeBin := t.TempDir()
	script := "#!/bin/sh\n" +
		"case \"$SKILLSHARE_GIT_AUTH_PASSWORD\" in " + token + ") ;; *) echo 'fatal: Authentication failed' >&2; exit 128;; esac\n" +
		"printf '0123456789abcdef0123456789abcdef01234567\\tHEAD\\n'\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "git"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_CONFIG_COUNT", "")
	t.Setenv("GITHUB_TOKEN", token)

	hash, _, err := GitRemote{}.Hash("https://github.com/org/private-skills.git", "")
	if err != nil {
		t.Fatalf("Hash without branch failed: %v", err)
	}
	if !strings.HasPrefix("0123456789abcdef0123456789abcdef01234567", hash) || hash == "" {
		t.Fatalf("unexpected hash %q", hash)
	}
}

func TestResolution_NewSkills(t *testing.T) {
	installed := func(subdirs ...string) *install.MetadataStore {
		store := install.NewMetadataStore()
		for _, d := range subdirs {
			store.Set(d, &install.MetadataEntry{Source: "src/" + d, RepoURL: "u", Subdir: d})
		}
		return store
	}
	tests := []struct {
		name     string
		store    *install.MetadataStore
		baseline []string // nil: no baseline
		remote   *fakeRemote
		want     []string // new skill paths
		fetched  bool     // whether the tree was fetched
	}{
		{
			name:     "a skill added upstream is new",
			store:    installed("a"),
			baseline: []string{"a"},
			remote:   &fakeRemote{hashes: map[string]string{"u": "c2"}, skills: map[string][]string{"u": {"a", "b"}}},
			want:     []string{"b"}, fetched: true,
		},
		{
			name:     "a skill left out at install is not new",
			store:    installed("a"),
			baseline: []string{"a", "b"},
			remote:   &fakeRemote{hashes: map[string]string{"u": "c2"}, skills: map[string][]string{"u": {"a", "b"}}},
			fetched:  true,
		},
		{
			name:   "a source without a baseline reports nothing and fetches no tree",
			store:  installed("a"),
			remote: &fakeRemote{hashes: map[string]string{"u": "c2"}, skills: map[string][]string{"u": {"a", "b"}}},
		},
		{
			name:     "every skill at the remote commit fetches no tree",
			store:    installed("a"),
			baseline: []string{"a"},
			remote:   &fakeRemote{hashes: map[string]string{"u": "c1"}, skills: map[string][]string{"u": {"a", "b"}}},
		},
		{
			name:     "a tree that could not be fetched reports nothing",
			store:    installed("a"),
			baseline: []string{"a"},
			remote:   &fakeRemote{hashes: map[string]string{"u": "c2"}},
			fetched:  true,
		},
		{
			name:     "a skill installed outside the checked ones is not new",
			store:    installed("a", "c"),
			baseline: []string{"a"},
			remote:   &fakeRemote{hashes: map[string]string{"u": "c2"}, skills: map[string][]string{"u": {"a", "c"}}},
			fetched:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.baseline != nil {
				tt.store.SetBaseline("u", "", tt.baseline)
			}
			plan := Plan([]Skill{remoteSkill("a", "c1", "", "a")}, "")
			plan.FindNew(tt.store)
			if _, err := plan.Run(context.Background(), Options{Remote: tt.remote}); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, n := range plan.NewSkills() {
				got = append(got, n.Path)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("new skills = %v, want %v", got, tt.want)
			}
			fetched := false
			for _, c := range tt.remote.calls {
				fetched = fetched || c == "trees u"
			}
			if fetched != tt.fetched {
				t.Errorf("tree fetched = %v, want %v (calls %v)", fetched, tt.fetched, tt.remote.calls)
			}
		})
	}
}

func TestResolution_NewSkillsAreNamedFromTheirFolder(t *testing.T) {
	store := install.NewMetadataStore()
	store.SetBaseline("https://github.com/acme/tools.git", "", []string{"a"})
	skill := remoteSkill("a", "c1", "", "a")
	skill.Entry.RepoURL = "https://github.com/acme/tools.git"
	plan := Plan([]Skill{skill}, "")
	plan.FindNew(store)
	remote := &fakeRemote{
		hashes: map[string]string{"https://github.com/acme/tools.git": "c2"},
		skills: map[string][]string{"https://github.com/acme/tools.git": {".", "a", "skills/deep/b"}},
	}
	if _, err := plan.Run(context.Background(), Options{Remote: remote}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range plan.NewSkills() {
		got = append(got, n.Name+"@"+n.Path)
	}
	if want := []string{"tools@.", "b@skills/deep/b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("new skills = %v, want %v", got, want)
	}
}

// A new skill belongs beside the skills installed from its source, when those
// share one folder.
func TestResolution_NewSkillsCarryTheirSiblingsGroup(t *testing.T) {
	grouped := func(groups ...string) *install.MetadataStore {
		store := install.NewMetadataStore()
		for i, g := range groups {
			name := string(rune('a' + i))
			store.Set(g+"/"+name, &install.MetadataEntry{Source: "src/" + name, RepoURL: "u", Subdir: name, Group: g})
		}
		store.SetBaseline("u", "", []string{"a", "b"})
		return store
	}
	for name, tt := range map[string]struct {
		store *install.MetadataStore
		want  string
	}{
		"one shared folder": {grouped("team", "team"), "team"},
		"two folders":       {grouped("team", "ops"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			plan := Plan([]Skill{remoteSkill("a", "c1", "", "a")}, "")
			plan.FindNew(tt.store)
			remote := &fakeRemote{hashes: map[string]string{"u": "c2"}, skills: map[string][]string{"u": {"a", "b", "z"}}}
			if _, err := plan.Run(context.Background(), Options{Remote: remote}); err != nil {
				t.Fatal(err)
			}
			got := plan.NewSkills()
			if len(got) != 1 || got[0].Group != tt.want {
				t.Errorf("new skills = %+v, want one with group %q", got, tt.want)
			}
		})
	}
}

func TestRemoteStatus_FolderWithoutSkillMDIsStale(t *testing.T) {
	trees := &RemoteTrees{
		Hashes: map[string]string{
			"split":                       "t2",
			"split/README.md":             "b1",
			"split/js":                    "t3",
			"split/js/SKILL.md":           "b2",
			".claude/skills/dot":          "t4",
			".claude/skills/dot/SKILL.md": "b3",
			"kept":                        "t5",
			"kept/SKILL.md":               "b4",
		},
	}

	skill := map[string]string{"SKILL.md": "h"}
	folder := map[string]string{"js/SKILL.md": "h"}
	tests := []struct {
		name  string
		entry *install.MetadataEntry
		want  string
	}{
		{
			name:  "subdir kept without SKILL.md is stale",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "split", TreeHash: "t1", FileHashes: skill},
			want:  "stale",
		},
		{
			name:  "subdir without recorded TreeHash is still stale when SKILL.md is gone",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "split", FileHashes: skill},
			want:  "stale",
		},
		{
			name:  "root skill is stale when root SKILL.md is gone",
			entry: &install.MetadataEntry{Version: "c1", FileHashes: skill},
			want:  "stale",
		},
		{
			name:  "target dot-dir skill with SKILL.md stays updatable",
			entry: &install.MetadataEntry{Version: "c1", Subdir: ".claude/skills/dot", TreeHash: "old", FileHashes: skill},
			want:  "update_available",
		},
		{
			name:  "unchanged skill with SKILL.md stays up_to_date",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "kept", TreeHash: "t5", FileHashes: skill},
			want:  "up_to_date",
		},
		{
			name:  "changed folder of skills stays updatable",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "split", TreeHash: "t1", FileHashes: folder},
			want:  "update_available",
		},
		{
			name:  "unchanged folder of skills stays up_to_date",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "split", TreeHash: "t2", FileHashes: folder},
			want:  "up_to_date",
		},
		{
			name:  "whole repository of skills stays updatable",
			entry: &install.MetadataEntry{Version: "c1", FileHashes: folder},
			want:  "update_available",
		},
		{
			name:  "folder of skills removed upstream is stale",
			entry: &install.MetadataEntry{Version: "c1", Subdir: "gone", TreeHash: "t1", FileHashes: folder},
			want:  "stale",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := remoteStatus(Skill{Entry: tt.entry, Dir: t.TempDir()}, "c2", trees); got != tt.want {
				t.Errorf("remoteStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}
