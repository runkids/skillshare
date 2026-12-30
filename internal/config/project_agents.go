package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

// ProjectAgents keeps the agents: list of a project's config.yaml, and
// agents.lock.json, in step with the agents a command installs, updates or
// removes. Open it before the command changes anything.
type ProjectAgents struct {
	root   string
	cfg    *ProjectConfig
	dir    string
	opts   install.ParseOptions
	lock   *install.AgentLock
	before map[string]install.AgentState
	moved  map[string]string // moved by hand, old name to new

	// Restored holds the agents that config.yaml had lost: see rebuild.
	Restored []string
}

// OpenProjectAgents gives the declared agents their records and follows those
// moved by hand, on disk too unless readOnly, and notes how things stand before
// the command. With readOnly cfg stays as it is. store holds the records.
func OpenProjectAgents(root string, cfg *ProjectConfig, opts install.ParseOptions, readOnly bool) (p *ProjectAgents, store *install.MetadataStore, err error) {
	if readOnly {
		copied := *cfg
		copied.Agents = slices.Clone(cfg.Agents)
		cfg = &copied
	}
	p = &ProjectAgents{root: root, cfg: cfg, dir: cfg.EffectiveAgentsSource(root), opts: opts, moved: map[string]string{}}
	if store, err = install.LoadMetadata(p.dir); err != nil {
		return nil, nil, err
	}
	if p.lock, err = install.LoadAgentLock(projectdir.Resolve(root)); err != nil {
		return nil, nil, err
	}
	// Repos an older release installed have no record, and the record of one
	// moved by hand follows it.
	moved, err := install.AdoptTrackedAgentReposIn(store, p.dir, true)
	if err != nil {
		return nil, nil, err
	}
	p.followMoves(moved)
	if len(cfg.Agents) == 0 {
		if err := p.rebuild(store); err != nil {
			return nil, nil, err
		}
	}
	if moved, err = install.MovedAgents(store, p.dir, p.declared()); err != nil {
		return nil, nil, err
	}
	for from, to := range moved {
		store.MoveAgentRecord(from, to)
	}
	p.followMoves(moved)
	if !readOnly {
		if err := p.saveMoves(store, len(moved) > 0); err != nil {
			return nil, nil, fmt.Errorf("failed to follow moved agents: %w", err)
		}
	}
	if err := p.follow(store, nil, readOnly); err != nil {
		return nil, nil, err
	}
	p.before = install.AgentStates(store, p.dir)
	return p, store, nil
}

// saveMoves writes what Open found moved by hand: a command that fails later
// must not leave the records at the new names and the config at the old ones.
// The config goes first, because its save can be refused.
func (p *ProjectAgents) saveMoves(store *install.MetadataStore, files bool) error {
	if len(p.moved) > 0 {
		if err := p.cfg.Save(p.root); err != nil {
			return err
		}
		if err := p.lock.Save(projectdir.Resolve(p.root)); err != nil {
			return err
		}
	}
	if err := install.AdoptTrackedAgentRepos(p.dir); err != nil || !files {
		return err
	}
	return store.Save(p.dir)
}

// MovedNote names the agents whose entries followed a hand move, "" for none.
func (p *ProjectAgents) MovedNote() string {
	if len(p.moved) == 0 {
		return ""
	}
	var moves []string
	for _, from := range slices.Sorted(maps.Keys(p.moved)) {
		moves = append(moves, from+" → "+p.moved[from])
	}
	return "Moved in config.yaml, as on disk: " + strings.Join(moves, ", ")
}

// rebuild lists the project's agents again when config.yaml has no agents: at
// all. A release that does not know the key drops it whenever it saves the
// config, and it never wrote it for agents it installed. What is committed
// beside it tells which agents belong to the project: agents.lock.json, which
// that release leaves alone, the file of a single agent, and the line of a
// tracked repo in agents/.gitignore. Without a pin, as for what that release
// installed, the source comes from the record on this machine, and an edited
// file stays out. A repo that is merely on this disk stays out too: a teammate
// may have removed it.
//
// A list that is there is taken at its word: someone may have edited it.
func (p *ProjectAgents) rebuild(store *install.MetadataStore) error {
	ignored, err := install.ManagedGitIgnoreEntries(p.dir)
	if err != nil {
		return err
	}
	for i, name := range ignored { // not renamed yet
		if to := p.moved[name]; to != "" {
			ignored[i] = to
		}
	}
	if !ProjectConfigIsLocal(p.root) { // else the lock lists what teammates installed
		for _, name := range slices.Sorted(maps.Keys(p.lock.Agents)) {
			pin := p.lock.Agents[name]
			if filepath.IsLocal(filepath.FromSlash(name)) &&
				(pin.Tracked && slices.Contains(ignored, name) || !pin.Tracked && !p.absent(name+".md")) {
				p.declare(name, pin.Source, pin.Tracked, pin.Branch)
				p.Restored = append(p.Restored, name)
			}
		}
	}
	states := install.AgentStates(store, p.dir)
	for _, name := range slices.Sorted(maps.Keys(states)) {
		entry := states[name].Entry
		ours := entry.Tracked && slices.Contains(ignored, name) || !entry.Tracked && !states[name].Edited
		if ours && !p.lists(name) && canDeclare(entry) {
			p.declare(name, install.DeclaredSource(entry.Source), entry.Tracked, entry.Branch)
			p.Restored = append(p.Restored, name)
		}
	}
	return nil
}

func (p *ProjectAgents) declare(name, source string, tracked bool, branch string) {
	p.cfg.Agents = append(p.cfg.Agents, ResourceEntry{
		Name: path.Base(name), Source: source, Tracked: tracked, Group: install.GroupOf(name), Branch: branch,
	})
}

// For makes p write to cfg from now on: the dashboard may read the config again
// while a request runs.
func (p *ProjectAgents) For(cfg *ProjectConfig) *ProjectAgents {
	if len(cfg.Agents) == 0 {
		cfg.Agents = p.cfg.Agents // those put back are not saved yet
	}
	p.cfg = cfg
	return p
}

// follow brings the records in store in line with config.yaml and the lock.
func (p *ProjectAgents) follow(store *install.MetadataStore, known map[string]bool, readOnly bool) error {
	if !install.FollowDeclaredAgents(store, p.dir, p.declared(), p.lock, known, p.opts) || readOnly {
		return nil
	}
	return store.Save(p.dir)
}

func (p *ProjectAgents) declared() []install.SkillEntryDTO { return ProjectSkillEntries(p.cfg.Agents) }

// Any reports whether the project declares agents.
func (p *ProjectAgents) Any() bool { return len(p.cfg.Agents) > 0 }

func (p *ProjectAgents) lists(name string) bool {
	return slices.ContainsFunc(p.cfg.Agents, func(a ResourceEntry) bool { return a.FullName() == name })
}

// Declarations lists the declared agents for install.RestoreAgents, at their
// locked versions.
func (p *ProjectAgents) Declarations(store *install.MetadataStore) ([]install.AgentDeclaration, []install.SkillFailure, error) {
	return install.DeclaredAgents(store, p.dir, p.declared(), p.lock, p.opts)
}

// Frozen returns the pin of d, and whether --frozen can rely on it.
func (p *ProjectAgents) Frozen(d install.AgentDeclaration) (install.AgentPin, install.FrozenStatus) {
	return p.lock.Frozen(d.Name, d.Entry.Source, d.Entry.Branch)
}

// Reconcile writes what the command changed. An agent it installed, or that is
// in named because the user asked for it, is declared as installed here. What
// is declared and not on this machine stays declared.
func (p *ProjectAgents) Reconcile(named ...string) error {
	store, err := install.LoadMetadata(p.dir)
	if err != nil {
		return err
	}
	now := install.AgentStates(store, p.dir)
	written := map[string]bool{} // records this command wrote
	for name, is := range now {
		was, ok := p.before[name]
		written[name] = !ok || was.Commit != is.Commit || was.Hash != is.Hash || !sameOrigin(was.Entry, is.Entry)
	}
	changed := len(p.Restored) > 0
	for _, name := range slices.Sorted(maps.Keys(now)) {
		entry, was := now[name].Entry, p.before[name].Entry
		source := install.DeclaredSource(entry.Source)
		i := slices.IndexFunc(p.cfg.Agents, func(a ResourceEntry) bool { return a.FullName() == name })
		switch {
		case i < 0:
			if (slices.Contains(named, name) || !sameOrigin(was, entry)) && canDeclare(entry) {
				p.declare(name, source, entry.Tracked, entry.Branch)
				changed = true
			}
		case !sameOrigin(was, entry): // this command installed it from another source
			if a := &p.cfg.Agents[i]; a.Source != source || a.Tracked != entry.Tracked || a.Branch != entry.Branch {
				a.Source, a.Tracked, a.Branch = source, entry.Tracked, entry.Branch
				changed = true
			}
		}
	}
	if changed {
		if err := p.cfg.Save(p.root); err != nil {
			return fmt.Errorf("failed to save project config: %w", err)
		}
	}
	if err := p.follow(store, written, false); err != nil {
		return err
	}
	now = install.AgentStates(store, p.dir)
	if err := p.writeLock(now); err != nil {
		return fmt.Errorf("failed to write %s: %w", install.AgentLockFileName, err)
	}
	p.before = now
	if len(now) == 0 {
		return nil
	}
	return ignoreProjectMetadata(p.root, p.dir)
}

// canDeclare reports whether the source of entry means anything in config.yaml.
func canDeclare(entry *install.MetadataEntry) bool {
	return !installedFromThisMachine(entry) && !entry.AgentSourceLost()
}

func sameOrigin(a, b *install.MetadataEntry) bool {
	return a != nil && b != nil && a.Source == b.Source && a.Tracked == b.Tracked && a.Branch == b.Branch
}

// followMoves renames the entries and pins of agents moved by hand.
func (p *ProjectAgents) followMoves(moved map[string]string) {
	for i := range p.cfg.Agents {
		if to := moved[p.cfg.Agents[i].FullName()]; to != "" {
			p.cfg.Agents[i].Name, p.cfg.Agents[i].Group = path.Base(to), install.GroupOf(to)
		}
	}
	for from, to := range moved {
		p.moved[from] = to
		if pin, ok := p.lock.Agents[from]; ok {
			p.lock.Agents[to] = pin
			delete(p.lock.Agents, from)
		}
	}
}

// writeLock pins the declared agents that have no pin yet and moves the pins of
// those this command changed. As in WriteProjectLock, a copy that is merely
// behind never drags a pin back.
func (p *ProjectAgents) writeLock(now map[string]install.AgentState) error {
	lock := &install.AgentLock{Agents: map[string]install.AgentPin{}}
	if ProjectConfigIsLocal(p.root) { // the others are in a teammate's config.yaml
		lock.Agents = maps.Clone(p.lock.Agents)
	}
	for _, a := range p.cfg.Agents {
		name := a.FullName()
		prev, pinned := p.lock.Pin(name, a.Source, a.Branch)
		state, here := now[name]
		if here && (install.DeclaredSource(state.Entry.Source) != a.Source || state.Entry.Branch != a.Branch) {
			here = false // another copy than the config asks for
		}
		was, known := p.before[name]
		moved := was.Commit != state.Commit || was.Hash != state.Hash
		if !known { // the locked version, just installed, needs no other pin
			moved = prev.Commit != state.Commit || !install.IsTextOf(filepath.Join(p.dir, filepath.FromSlash(name))+".md", prev.FileHash)
		}
		if a.Tracked && prev.Commit == "" { // a pin that nothing can verify
			pinned = false
		}
		if here && (!pinned || moved) && (state.Commit != "" || state.Hash != "") {
			lock.Agents[name] = install.AgentPin{
				Source: a.Source, Tracked: a.Tracked, Branch: a.Branch,
				Commit: state.Commit, TreeHash: state.Entry.TreeHash, FileHash: state.Hash,
			}
		} else if old, had := p.lock.Agents[name]; had {
			// Kept also when it names another source than the config: the
			// copy the config asks for is not here to replace it.
			lock.Agents[name] = old
		}
	}
	p.lock = lock
	return lock.Save(projectdir.Resolve(p.root))
}

// Forget drops the config entries and pins of uninstalled agents. An agent owns
// no folder, so each name stands for itself alone.
func (p *ProjectAgents) Forget(names []string) error {
	gone := func(name string) bool { return slices.Contains(names, name) }
	declared := len(p.cfg.Agents)
	p.cfg.Agents = slices.DeleteFunc(p.cfg.Agents, func(a ResourceEntry) bool { return gone(a.FullName()) })
	p.Restored = slices.DeleteFunc(p.Restored, gone)
	if len(p.cfg.Agents) != declared || len(p.Restored) > 0 {
		if err := p.cfg.Save(p.root); err != nil {
			return fmt.Errorf("failed to save project config: %w", err)
		}
	}
	for _, name := range names {
		delete(p.lock.Agents, name)
		delete(p.before, name)
	}
	return p.lock.Save(projectdir.Resolve(p.root))
}

// LostRepos lists the tracked repos that agents/.gitignore names although
// nothing says where they come from, neither config.yaml nor agents.lock.json,
// and this machine does not have them: an older release installed them. A
// config that is not shared never says what a teammate installed.
func (p *ProjectAgents) LostRepos() ([]string, error) {
	if ProjectConfigIsLocal(p.root) {
		return nil, nil
	}
	return p.absentIgnoredRepos()
}

// absentIgnoredRepos lists the undeclared repos of agents/.gitignore that are
// not on this machine.
func (p *ProjectAgents) absentIgnoredRepos() ([]string, error) {
	ignored, err := install.ManagedGitIgnoreEntries(p.dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, name := range ignored {
		if p.moved[name] == "" && filepath.IsLocal(filepath.FromSlash(name)) && utils.IsTrackedRepoDir(path.Base(name)) && !p.lists(name) && p.absent(name) {
			names = append(names, name)
		}
	}
	return names, nil
}

func (p *ProjectAgents) absent(file string) bool {
	_, err := os.Lstat(filepath.Join(p.dir, filepath.FromSlash(file)))
	return errors.Is(err, os.ErrNotExist)
}

// Absent lists the agents and repos that the project names and this machine
// does not have, as uninstall sees them: nothing but their entries is left. It
// lists none while the agents folder is a link to a drive that is not mounted,
// say, which may still hold them.
func (p *ProjectAgents) Absent() ([]install.AgentDeclaration, error) {
	if _, err := os.Stat(p.dir); err != nil && !p.absent("") {
		return nil, nil
	}
	var absent []install.AgentDeclaration
	add := func(name string, tracked bool) {
		absent = append(absent, install.AgentDeclaration{Name: name, Entry: &install.MetadataEntry{Tracked: tracked}})
	}
	for _, d := range p.declared() {
		name := d.FullName()
		file := name
		if !d.Tracked {
			file += ".md"
		}
		if filepath.IsLocal(filepath.FromSlash(name)) && p.absent(file) {
			add(name, d.Tracked)
		}
	}
	repos, err := p.absentIgnoredRepos()
	for _, name := range repos {
		add(name, true)
	}
	return absent, err
}

// LeftOver lists the agents and tracked repos installed on this machine that
// config.yaml does not list: a teammate removed or moved them, or somebody took
// them out of the list.
func (p *ProjectAgents) LeftOver() ([]string, error) {
	repos, err := install.GetTrackedAgentRepos(p.dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var names []string
	for _, repo := range repos {
		if name := filepath.ToSlash(repo); !p.lists(name) {
			names = append(names, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.before)) {
		if entry := p.before[name].Entry; !entry.Tracked && !p.lists(name) && canDeclare(entry) {
			names = append(names, name)
		}
	}
	return names, nil
}

// SharingWarnings says which of names, tracked repos just installed, teammates
// do not get as things stand. The file of a single agent is committed.
func (p *ProjectAgents) SharingWarnings(names []string) (warnings []string) {
	configIsLocal := ProjectConfigIsLocal(p.root)
	for _, name := range names {
		entry := p.before[name].Entry
		switch {
		case entry == nil || !entry.Tracked:
		case configIsLocal:
			warnings = append(warnings, name+" stays on this machine: config.yaml is not shared here, and a tracked repo cannot be committed. To share its agents, uninstall it and install it without --track.")
		case localRepoURL.MatchString(entry.Source):
			warnings = append(warnings, fmt.Sprintf("config.yaml lists %s at a path of this machine, so teammates cannot install it. To share it, uninstall it and install it from a URL they can reach.", name))
		}
	}
	return warnings
}

// RestoredNote tells the user that Reconcile put agents back, "" when it did not.
func (p *ProjectAgents) RestoredNote() string {
	if len(p.Restored) == 0 {
		return ""
	}
	note := "Added to agents: in config.yaml: " + strings.Join(p.Restored, ", ") + ". The list was missing: an older skillshare drops it when it saves the file."
	if !ProjectConfigIsLocal(p.root) {
		note += " Commit config.yaml to share it."
	}
	return note
}
