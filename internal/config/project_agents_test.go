package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

const agentSource = "https://example.com/o/r.git/agents/"

// agentProject is a project with a config and an agents folder.
type agentProject struct {
	t    *testing.T
	root string
	dir  string // agents
}

func newAgentProject(t *testing.T) agentProject {
	t.Helper()
	p := agentProject{t, t.TempDir(), ""}
	cfg := &ProjectConfig{}
	p.dir = cfg.EffectiveAgentsSource(p.root)
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(p.root); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p agentProject) write(name, text string) (hash string) {
	p.t.Helper()
	path := filepath.Join(p.dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
	hash, err := utils.FileHashFormatted(path)
	if err != nil {
		p.t.Fatal(err)
	}
	return hash
}

// repo makes a tracked repo folder with one commit.
func (p agentProject) repo(name string) {
	p.t.Helper()
	dir := filepath.Join(p.dir, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		p.t.Fatal(err)
	}
	testutil.RunGit(p.t, dir, "init", "-q")
	testutil.ConfigureGitUser(p.t, dir)
	testutil.RunGit(p.t, dir, "remote", "add", "origin", "https://example.com/o/"+name+".git")
	testutil.RunGit(p.t, dir, "commit", "-q", "--allow-empty", "-m", "one")
}

func (p agentProject) record(name, hash string, entry install.MetadataEntry) {
	p.t.Helper()
	store, err := install.LoadMetadata(p.dir)
	if err != nil {
		p.t.Fatal(err)
	}
	entry.Kind = install.MetadataKindAgent
	if !entry.Tracked {
		entry.FileHashes = map[string]string{name + ".md": hash}
	}
	store.Set(name, &entry)
	if err := store.Save(p.dir); err != nil {
		p.t.Fatal(err)
	}
}

func (p agentProject) lock(pins map[string]install.AgentPin) {
	p.t.Helper()
	if err := (&install.AgentLock{Agents: pins}).Save(projectdir.Resolve(p.root)); err != nil {
		p.t.Fatal(err)
	}
}

func (p agentProject) pins() map[string]install.AgentPin {
	p.t.Helper()
	lock, err := install.LoadAgentLock(projectdir.Resolve(p.root))
	if err != nil {
		p.t.Fatal(err)
	}
	return lock.Agents
}

func (p agentProject) open(readOnly bool) *ProjectAgents {
	p.t.Helper()
	cfg, err := LoadProject(p.root)
	if err != nil {
		p.t.Fatal(err)
	}
	agents, _, err := OpenProjectAgents(p.root, cfg, install.ParseOptions{}, readOnly)
	if err != nil {
		p.t.Fatal(err)
	}
	return agents
}

// list writes config.yaml with agents of agentSource.
func (p agentProject) list(names ...string) {
	p.t.Helper()
	cfg := &ProjectConfig{}
	for _, name := range names {
		cfg.Agents = append(cfg.Agents, ResourceEntry{Name: name, Source: agentSource + name + ".md"})
	}
	if err := cfg.Save(p.root); err != nil {
		p.t.Fatal(err)
	}
}

// listed returns the agents config.yaml lists.
func (p agentProject) listed() []string {
	p.t.Helper()
	cfg, err := LoadProject(p.root)
	if err != nil {
		p.t.Fatal(err)
	}
	var names []string
	for _, a := range cfg.Agents {
		names = append(names, a.FullName())
	}
	return names
}

// An older release drops agents: when it saves the config. What is committed
// beside it says which agents to list again.
func TestProjectAgents_ListsDroppedAgentsAgain(t *testing.T) {
	tracked := install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true}
	for _, tt := range []struct {
		name  string
		setup func(p agentProject)
		want  []string
	}{
		{"pinned file", func(p agentProject) {
			p.lock(map[string]install.AgentPin{"one": {Source: agentSource + "one.md", FileHash: p.write("one.md", "# One\n")}})
		}, []string{"one"}},
		{"pinned file removed by the older release", func(p agentProject) {
			p.lock(map[string]install.AgentPin{"one": {Source: agentSource + "one.md"}})
		}, nil},
		{"pinned repo of a fresh clone", func(p agentProject) {
			p.lock(map[string]install.AgentPin{"_up": {Source: tracked.Source, Tracked: true}})
			_ = install.UpdateGitIgnore(p.dir, "_up")
		}, []string{"_up"}},
		{"pinned repo without its .gitignore line", func(p agentProject) {
			p.lock(map[string]install.AgentPin{"_up": {Source: tracked.Source, Tracked: true}})
		}, nil},
		{"recorded file without a pin", func(p agentProject) {
			p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: agentSource + "one.md"})
		}, []string{"one"}},
		{"edited file without a pin", func(p agentProject) {
			p.write("one.md", "# Mine\n")
			p.record("one", "sha256:old", install.MetadataEntry{Source: agentSource + "one.md"})
		}, nil},
		{"file from a folder of this machine", func(p agentProject) {
			p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: filepath.Join(p.root, "elsewhere", "one.md"), Type: "local-subdir"})
		}, nil},
		{"repo with its .gitignore line", func(p agentProject) {
			p.repo("_up")
			p.record("_up", "", tracked)
			_ = install.UpdateGitIgnore(p.dir, "_up")
		}, []string{"_up"}},
		{"repo a teammate removed", func(p agentProject) {
			p.repo("_up")
			p.record("_up", "", tracked)
		}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := newAgentProject(t)
			tt.setup(p)
			cfg, err := LoadProject(p.root)
			if err != nil {
				t.Fatal(err)
			}
			preview, _, err := OpenProjectAgents(p.root, cfg, install.ParseOptions{}, true)
			if err != nil {
				t.Fatal(err)
			}
			if got := preview.Restored; !slices.Equal(got, tt.want) || p.listed() != nil || len(cfg.Agents) != 0 {
				t.Errorf("a preview restores %v and lists %v, want %v and nothing changed", got, p.listed(), tt.want)
			}
			if err := p.open(false).Reconcile(); err != nil {
				t.Fatal(err)
			}
			if got := p.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("listed = %v, want %v", got, tt.want)
			}
		})
	}
}

// Somebody may have taken an agent out of the list on purpose.
func TestProjectAgents_LeavesAnExistingListAlone(t *testing.T) {
	p := newAgentProject(t)
	p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: agentSource + "one.md"})
	p.record("two", p.write("two.md", "# Two\n"), install.MetadataEntry{Source: agentSource + "two.md"})
	p.list("one")
	agents := p.open(false)
	if err := agents.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := p.listed(); !slices.Equal(got, []string{"one"}) {
		t.Errorf("listed = %v, want only one", got)
	}
	if left, err := agents.LeftOver(); err != nil || !slices.Equal(left, []string{"two"}) {
		t.Errorf("left over = %v, %v, want two", left, err)
	}
	if err := agents.Reconcile("two"); err != nil { // installed again as it is
		t.Fatal(err)
	}
	if got := p.listed(); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("listed = %v, want two as well", got)
	}
}

// A copy that is behind the lock never moves the pin back; one this command
// updated moves it.
func TestProjectAgents_PinsWhatTheCommandChanged(t *testing.T) {
	p := newAgentProject(t)
	source := agentSource + "one.md"
	old := p.write("one.md", "# Old\n")
	p.record("one", old, install.MetadataEntry{Source: source})
	p.list("one")
	p.lock(map[string]install.AgentPin{"one": {Source: source, FileHash: "sha256:newer"}})
	agents := p.open(false)
	if err := agents.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := p.pins()["one"].FileHash; got != "sha256:newer" {
		t.Errorf("pin = %q, want it left alone", got)
	}
	updated := p.write("one.md", "# Newest\n")
	p.record("one", updated, install.MetadataEntry{Source: source})
	if err := agents.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := p.pins()["one"].FileHash; got != updated {
		t.Errorf("pin = %q, want the updated file's %q", got, updated)
	}
}

// Installing the locked version on Windows gives a file with CRLF, not a new pin.
func TestProjectAgents_PinsANewlyInstalledVersionOnly(t *testing.T) {
	locked, newer := strings.Repeat("a", 40), strings.Repeat("b", 40)
	for _, tt := range []struct {
		name, installed, locked string // locked: content the pin has the hash of
		moves                   bool
	}{
		{"the locked version", locked, "# One\n", false},
		{"a newer version", newer, "# One\n", true},
		{"the locked commit without the team's edit", locked, "# Edited\n", true},
		{"a pin without a hash", locked, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := newAgentProject(t)
			source := agentSource + "one.md"
			want := install.AgentPin{Source: source, Commit: locked}
			if tt.locked != "" {
				want.FileHash = p.write("one.md", tt.locked)
				if err := os.Remove(filepath.Join(p.dir, "one.md")); err != nil {
					t.Fatal(err)
				}
			}
			p.list("one")
			p.lock(map[string]install.AgentPin{"one": want})
			agents := p.open(false)
			hash := p.write("one.md", "# One\r\n")
			p.record("one", hash, install.MetadataEntry{Source: source, Commit: tt.installed})
			if tt.moves {
				want.Commit, want.FileHash = tt.installed, hash
			}
			if err := agents.Reconcile("one"); err != nil {
				t.Fatal(err)
			}
			if got := p.pins()["one"]; got != want {
				t.Errorf("pin = %+v, want %+v", got, want)
			}
		})
	}
}

// A config that is not committed says nothing about teammates' agents.
func TestProjectAgents_LocalConfigKeepsTheirPins(t *testing.T) {
	p := newAgentProject(t)
	if err := install.UpdateGitIgnore(projectdir.Resolve(p.root), "config.yaml"); err != nil {
		t.Fatal(err)
	}
	if !ProjectConfigIsLocal(p.root) {
		t.Fatal("the config counts as shared")
	}
	p.write("theirs.md", "# Theirs\n")
	p.lock(map[string]install.AgentPin{"theirs": {Source: agentSource + "theirs.md", FileHash: "sha256:x"}})
	agents := p.open(false)
	p.record("mine", p.write("mine.md", "# Mine\n"), install.MetadataEntry{Source: agentSource + "mine.md"})
	if err := agents.Reconcile("mine"); err != nil {
		t.Fatal(err)
	}
	if got := p.listed(); !slices.Equal(got, []string{"mine"}) {
		t.Errorf("listed = %v, want only mine", got)
	}
	if pins := p.pins(); len(pins) != 2 {
		t.Errorf("pins = %v, want theirs and mine", pins)
	}
}

func TestProjectAgents_ForgetTakesOnlyTheNamedAgent(t *testing.T) {
	p := newAgentProject(t)
	cfg := &ProjectConfig{Agents: []ResourceEntry{
		{Name: "one", Source: agentSource + "one.md"},
		{Name: "one", Group: "team", Source: agentSource + "one.md"},
	}}
	if err := cfg.Save(p.root); err != nil {
		t.Fatal(err)
	}
	p.lock(map[string]install.AgentPin{"one": {Source: agentSource + "one.md"}, "team/one": {Source: agentSource + "one.md"}})
	if err := p.open(false).Forget([]string{"one"}); err != nil {
		t.Fatal(err)
	}
	if got, pins := p.listed(), p.pins(); !slices.Equal(got, []string{"team/one"}) || len(pins) != 1 {
		t.Errorf("listed = %v, pins = %v, want team/one", got, pins)
	}
}

// A login never reaches the committed files.
func TestProjectAgents_WritesNoLogin(t *testing.T) {
	p := newAgentProject(t)
	agents := p.open(false)
	p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: "https://user:s3cr3t@example.com/o/r.git/one.md"})
	if err := agents.Reconcile("one"); err != nil {
		t.Fatal(err)
	}
	if got := p.listed(); !slices.Equal(got, []string{"one"}) {
		t.Fatalf("listed = %v, want one", got)
	}
	for _, name := range []string{"config.yaml", install.AgentLockFileName} {
		data, err := os.ReadFile(filepath.Join(projectdir.Resolve(p.root), name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "s3cr3t") {
			t.Errorf("%s holds the password", name)
		}
	}
}

func TestProjectAgents_PinsAListedAgentWithoutAPin(t *testing.T) {
	p := newAgentProject(t)
	p.list("one")
	hash := p.write("one.md", "# One\n")
	p.record("one", hash, install.MetadataEntry{Source: agentSource + "one.md"})
	if err := p.open(false).Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := p.pins()["one"].FileHash; got != hash {
		t.Errorf("pin = %q, want %q", got, hash)
	}
}

// Installing an agent from another source moves its entry and its pin there.
func TestProjectAgents_FollowsAnInstallFromAnotherSource(t *testing.T) {
	p := newAgentProject(t)
	p.list("one")
	p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: agentSource + "one.md"})
	agents := p.open(false)
	const other = "https://example.com/o/fork.git/one.md"
	p.record("one", p.write("one.md", "# Fork\n"), install.MetadataEntry{Source: other})
	if err := agents.Reconcile(); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadProject(p.root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Agents) != 1 || cfg.Agents[0].Source != other || p.pins()["one"].Source != other {
		t.Errorf("agents = %+v, pins = %+v, want both at %s", cfg.Agents, p.pins(), other)
	}
}

// A copy of another repository says nothing about the version of the listed one.
func TestProjectAgents_PinsNoCopyOfAnotherSource(t *testing.T) {
	p := newAgentProject(t)
	p.repo("_up")
	p.record("_up", "", install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true})
	cfg := &ProjectConfig{Agents: []ResourceEntry{{Name: "_up", Source: "https://example.com/o/moved.git", Tracked: true}}}
	if err := cfg.Save(p.root); err != nil {
		t.Fatal(err)
	}
	if err := p.open(false).Reconcile(); err != nil {
		t.Fatal(err)
	}
	if pins := p.pins(); len(pins) != 0 {
		t.Errorf("pins = %+v, want none", pins)
	}
}

// An agent whose source nobody knows any more cannot be installed by a teammate.
func TestProjectAgents_ListsNoAgentWithoutASource(t *testing.T) {
	p := newAgentProject(t)
	agents := p.open(false)
	p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: "agents/one.md", Type: install.SourceTypeUnknown.String()})
	if err := agents.Reconcile("one"); err != nil {
		t.Fatal(err)
	}
	if got := p.listed(); got != nil {
		t.Errorf("listed = %v, want nothing", got)
	}
}

// The dashboard reads the config again before it writes.
func TestProjectAgents_ForKeepsWhatIsNotSavedYet(t *testing.T) {
	p := newAgentProject(t)
	p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: agentSource + "one.md"})
	agents := p.open(false)
	again, err := LoadProject(p.root)
	if err != nil {
		t.Fatal(err)
	}
	if err := agents.For(again).Reconcile(); err != nil {
		t.Fatal(err)
	}
	if got := p.listed(); !slices.Equal(got, []string{"one"}) {
		t.Errorf("listed = %v, want one", got)
	}
}

func TestProjectAgents_LostRepos(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(p agentProject)
		want  []string
	}{
		{"ignored and nowhere else", func(agentProject) {}, []string{"_up"}},
		{"on this machine", func(p agentProject) { p.repo("_up") }, nil},
		{"config not shared", func(p agentProject) {
			if err := install.UpdateGitIgnore(projectdir.Resolve(p.root), "config.yaml"); err != nil {
				p.t.Fatal(err)
			}
		}, nil},
		{"moved by hand", func(p agentProject) {
			p.repo("_up")
			p.record("_up", "", install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true})
			if err := os.Mkdir(filepath.Join(p.dir, "team"), 0o755); err != nil {
				p.t.Fatal(err)
			}
			if err := os.Rename(filepath.Join(p.dir, "_up"), filepath.Join(p.dir, "team", "_up")); err != nil {
				p.t.Fatal(err)
			}
		}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := newAgentProject(t)
			if err := install.UpdateGitIgnore(p.dir, "_up"); err != nil {
				t.Fatal(err)
			}
			tt.setup(p)
			if got, err := p.open(true).LostRepos(); err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("lost = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

// Agents on a drive that is not mounted are not gone.
func TestProjectAgents_AbsentTrustsNoBrokenLink(t *testing.T) {
	p := newAgentProject(t)
	p.list("one")
	agents := p.open(true)
	if got, err := agents.Absent(); err != nil || len(got) != 1 {
		t.Fatalf("absent = %v, %v, want one", got, err)
	}
	if err := os.Remove(p.dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "drive"), p.dir); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if got, err := agents.Absent(); err != nil || len(got) != 0 {
		t.Errorf("absent = %v, %v, want none", got, err)
	}
}

// The advice to commit config.yaml fits only a config that is shared.
func TestProjectAgents_NotesFollowWhoSharesTheConfig(t *testing.T) {
	for _, local := range []bool{false, true} {
		p := newAgentProject(t)
		if local {
			if err := install.UpdateGitIgnore(projectdir.Resolve(p.root), "config.yaml"); err != nil {
				t.Fatal(err)
			}
		}
		p.record("one", p.write("one.md", "# One\n"), install.MetadataEntry{Source: agentSource + "one.md"})
		p.repo("_up")
		p.record("_up", "", install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true})
		p.repo("_here")
		p.record("_here", "", install.MetadataEntry{Source: "file:///srv/here", Tracked: true})
		agents := p.open(false)
		if got := strings.Contains(agents.RestoredNote(), "Commit config.yaml"); got == local {
			t.Errorf("local config %v: note = %q", local, agents.RestoredNote())
		}
		warnings := strings.Join(agents.SharingWarnings([]string{"one", "_up", "_here"}), "\n")
		if strings.Contains(warnings, "one stays") || strings.Contains(warnings, "_up stays") != local || !strings.Contains(warnings, "_here") {
			t.Errorf("local config %v: warnings = %s", local, warnings)
		}
	}
}

// A command that fails after Open leaves records, config and lock in step, and
// one that only reads changes none of them.
func TestProjectAgents_OpenFollowsHandMoves(t *testing.T) {
	p := newAgentProject(t)
	hash := p.write("one.md", "# One\n")
	p.record("one", hash, install.MetadataEntry{Source: agentSource + "one.md"})
	p.list("one")
	p.lock(map[string]install.AgentPin{"one": {Source: agentSource + "one.md", FileHash: hash}})
	if err := os.Mkdir(filepath.Join(p.dir, "grp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(p.dir, "one.md"), filepath.Join(p.dir, "grp", "one.md")); err != nil {
		t.Fatal(err)
	}
	for _, readOnly := range []bool{true, false} {
		want := "grp/one"
		if readOnly {
			want = "one"
		}
		p.open(readOnly)
		store, err := install.LoadMetadata(p.dir)
		if err != nil {
			t.Fatal(err)
		}
		_, pinned := p.pins()[want]
		if !store.Has(want) || !pinned || !slices.Equal(p.listed(), []string{want}) {
			t.Errorf("read only %v: records %v, pins %v, config %v; want %s", readOnly, store.List(), p.pins(), p.listed(), want)
		}
	}
}

// The lock comes from Git: a name that leaves the folder is not put back.
func TestProjectAgents_IgnoresAPinOutsideTheFolder(t *testing.T) {
	p := newAgentProject(t)
	ignore := "# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\n../../_x/\n# END SKILLSHARE MANAGED\n"
	if err := os.WriteFile(filepath.Join(p.dir, ".gitignore"), []byte(ignore), 0o644); err != nil {
		t.Fatal(err)
	}
	p.lock(map[string]install.AgentPin{"../../_x": {Source: "https://example.com/o/_x.git", Tracked: true}})
	if agents := p.open(false); len(agents.Restored) != 0 {
		t.Errorf("restored %v", agents.Restored)
	}
}

// A refused save of the config leaves the records and the lock alone.
func TestProjectAgents_KeepsAMoveTogether(t *testing.T) {
	p := newAgentProject(t)
	p.repo("_up")
	p.record("_up", "", install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true})
	p.open(false).Reconcile("_up") //nolint:errcheck // the pin below shows it
	if err := os.Mkdir(filepath.Join(p.dir, "grp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(p.dir, "_up"), filepath.Join(p.dir, "grp", "_up")); err != nil {
		t.Fatal(err)
	}
	path := ProjectConfigPath(p.root)
	outside := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.Rename(path, outside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Skip(err)
	}
	cfg, err := LoadProject(p.root)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := OpenProjectAgents(p.root, cfg, install.ParseOptions{}, false); err == nil {
		t.Fatal("want the save of the linked config refused")
	}
	store, err := install.LoadMetadata(p.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, pinned := p.pins()["_up"]; !pinned || !store.Has("_up") {
		t.Errorf("pins %v, records %v, want both at _up", p.pins(), store.List())
	}
}

// A repo's pin without a commit cannot be verified, so it is written again.
func TestProjectAgents_CompletesAPinWithoutACommit(t *testing.T) {
	p := newAgentProject(t)
	p.repo("_up")
	source := "https://example.com/o/_up.git"
	p.record("_up", "", install.MetadataEntry{Source: source, Tracked: true})
	if err := p.open(false).Reconcile("_up"); err != nil {
		t.Fatal(err)
	}
	p.lock(map[string]install.AgentPin{"_up": {Source: source, Tracked: true}})
	if err := p.open(false).Reconcile(); err != nil {
		t.Fatal(err)
	}
	if p.pins()["_up"].Commit == "" {
		t.Errorf("pins = %v, want a commit", p.pins())
	}
}

// The list comes back at the new place of a repo that was moved too.
func TestProjectAgents_ListsAMovedRepoAgain(t *testing.T) {
	p := newAgentProject(t)
	p.repo("_up")
	p.record("_up", "", install.MetadataEntry{Source: "https://example.com/o/_up.git", Tracked: true})
	if err := install.UpdateGitIgnore(p.dir, "_up"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(p.dir, "grp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(p.dir, "_up"), filepath.Join(p.dir, "grp", "_up")); err != nil {
		t.Fatal(err)
	}
	for _, readOnly := range []bool{true, false} {
		if got := p.open(readOnly).Restored; !slices.Equal(got, []string{"grp/_up"}) {
			t.Errorf("read only %v: restored = %v, want grp/_up", readOnly, got)
		}
	}
}
