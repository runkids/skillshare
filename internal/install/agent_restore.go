package install

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// The global agents source records its tracked repos in .metadata.json, where
// single agents already have their records, so that `install -g` can bring both
// back on another machine.

// RecordTrackedAgentRepo records source, just installed with --track as the
// repo at rel below agentsDir. A repo that was there before keeps its record.
func RecordTrackedAgentRepo(agentsDir, rel string, source *Source, existed bool) error {
	store, err := LoadMetadata(agentsDir)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)
	if existed && store.Has(rel) {
		return nil
	}
	// A repo that was there, or was updated, may be on another branch than the
	// one asked for. A fresh clone of a tag is on none.
	branch, dir := source.Branch, filepath.Join(agentsDir, filepath.FromSlash(rel))
	if at, err := currentBranch(dir); err == nil && at != branch && (existed || at != "HEAD") {
		branch = nonDefaultBranch(dir)
	}
	raw := source.Raw
	if source.Path != "" {
		// Git cloned the file:// form, which is what later commands compare,
		// and a relative path means nothing from another folder.
		raw = source.CloneURL
	}
	store.Set(rel, trackedAgentEntry(rel, DeclaredSource(raw), branch))
	return store.Save(agentsDir)
}

func trackedAgentEntry(rel, source, branch string) *MetadataEntry {
	return &MetadataEntry{Source: source, Kind: MetadataKindAgent, Tracked: true, Group: GroupOf(rel), Branch: branch}
}

// GroupOf is the folder of an agent or repo below the agents folder, "" at its top.
func GroupOf(rel string) string {
	if group := path.Dir(rel); group != "." {
		return group
	}
	return ""
}

// AdoptTrackedAgentRepos records the tracked repos below agentsDir that have no
// record, such as those an older release installed. The record of a repo moved
// by hand follows it.
func AdoptTrackedAgentRepos(agentsDir string) error {
	store, err := LoadMetadata(agentsDir)
	if err != nil {
		return err
	}
	_, err = AdoptTrackedAgentReposIn(store, agentsDir, false)
	return err
}

// AdoptTrackedAgentReposIn is AdoptTrackedAgentRepos for a loaded store, which
// it saves unless readOnly. moved maps the old path of each repo moved by hand
// to the new one.
func AdoptTrackedAgentReposIn(store *MetadataStore, agentsDir string, readOnly bool) (moved map[string]string, err error) {
	repos, err := GetTrackedAgentRepos(agentsDir)
	if err != nil {
		return nil, ignoreNotExist(err)
	}
	changed := false
	moved = map[string]string{}
	for _, repo := range repos {
		rel, dir := filepath.ToSlash(repo), filepath.Join(agentsDir, repo)
		if store.Has(rel) {
			continue
		}
		origin := getRemoteURL(dir)
		if origin == "" {
			continue
		}
		if key := movedAgentRepo(store, agentsDir, rel); key != "" {
			moved[filepath.ToSlash(KeyToRelPath(key, store.Get(key)))] = rel
			store.MoveEntry(key, rel)
			store.Get(rel).Group = GroupOf(rel)
			changed = true
			continue
		}
		// One source cannot name the folders of a sparse checkout; installing
		// the repo again records what was asked for.
		if len(sparseCheckoutPaths(dir)) > 0 {
			continue
		}
		store.Set(rel, trackedAgentEntry(rel, DeclaredSource(origin), nonDefaultBranch(dir)))
		changed = true
	}
	if !changed || readOnly {
		return moved, nil
	}
	if err := store.Save(agentsDir); err != nil {
		return nil, err
	}
	return moved, MoveGitIgnoreEntries(agentsDir, moved)
}

func ignoreNotExist(err error) error {
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// isGone reports that nothing is at path, not merely that it cannot be read.
func isGone(path string) bool {
	_, err := os.Lstat(path)
	return os.IsNotExist(err)
}

// movedAgentRepo returns the record whose repo is gone from its path and now
// lies at rel, or "".
func movedAgentRepo(store *MetadataStore, agentsDir, rel string) string {
	dir := filepath.Join(agentsDir, filepath.FromSlash(rel))
	for _, key := range store.TrackedDeclarations() {
		at := filepath.ToSlash(KeyToRelPath(key, store.Get(key)))
		if path.Base(at) != path.Base(rel) || !isGone(filepath.Join(agentsDir, filepath.FromSlash(at))) {
			continue
		}
		if source, err := ParseSource(store.Get(key).Source); err == nil && clonedFrom(dir, source.CloneURL) {
			return key
		}
	}
	return ""
}

// MovedAgentRecord returns the recorded path of the agent or repo that now lies
// at name without a record: a repo with the same origin, or a file with the
// recorded content, that is gone from its own path. It returns "" for one that
// only shares the name.
func (s *MetadataStore) MovedAgentRecord(agentsDir, name string, repo bool) string {
	if s.Has(name) {
		return ""
	}
	at := filepath.Join(agentsDir, filepath.FromSlash(name))
	var key string
	if repo {
		key = movedAgentRepo(s, agentsDir, name)
	} else {
		key = s.movedAgentFile(agentsDir, name, at+".md")
	}
	if key == "" {
		return ""
	}
	return filepath.ToSlash(KeyToRelPath(key, s.Get(key)))
}

// MoveAgentRecord moves the record of the agent or repo at from to the path to.
func (s *MetadataStore) MoveAgentRecord(from, to string) {
	accepted := s.AuditAccepted[from+".md"]
	for _, key := range s.List() {
		if filepath.ToSlash(KeyToRelPath(key, s.Get(key))) == from {
			s.MoveEntry(key, to)
			s.Get(to).Group = GroupOf(to)
			break
		}
	}
	if len(accepted) > 0 {
		delete(s.AuditAccepted, from+".md")
		s.AuditAccepted[to+".md"] = accepted
	}
}

func (s *MetadataStore) movedAgentFile(agentsDir, name, file string) string {
	hash, err := utils.FileHashFormatted(file)
	if err != nil {
		return ""
	}
	for _, key := range s.List() {
		entry := s.Get(key)
		at := filepath.ToSlash(KeyToRelPath(key, entry))
		if entry != nil && !entry.Tracked && path.Base(at) == path.Base(name) && entry.FileHashes[filepath.Base(file)] == hash &&
			isGone(filepath.Join(agentsDir, filepath.FromSlash(at)+".md")) {
			return key
		}
	}
	return ""
}

// nonDefaultBranch returns the branch checked out in repo when it is not the
// default branch of origin. A recorded branch also stops updates while another
// one is checked out, so the default is left unrecorded.
func nonDefaultBranch(repo string) string {
	branch, err := currentBranch(repo)
	if err != nil || branch == "HEAD" {
		return ""
	}
	out, err := gitenv.Command("-C", repo, "symbolic-ref", "-q", "refs/remotes/origin/HEAD").Output()
	if err == nil && strings.TrimSpace(string(out)) == "refs/remotes/origin/"+branch {
		return ""
	}
	return branch
}

// AgentDeclaration is an agent or tracked agent repo that agents/.metadata.json
// records with a source.
type AgentDeclaration struct {
	Name    string // slash path below the agents source, without ".md"
	Entry   *MetadataEntry
	Present bool
	// MovedTo is where an unrecorded agent or repo of the same name lies when
	// the recorded one is gone: most likely the same one, moved by hand.
	MovedTo string
	// Commit is the locked commit a project installs it at, "" for the newest.
	Commit string
}

// RecordedAgents lists what agents/.metadata.json records with a source, in the
// order of its names.
func RecordedAgents(agentsDir string) ([]AgentDeclaration, error) {
	store, err := LoadMetadata(agentsDir)
	if err != nil {
		return nil, err
	}
	var declared []AgentDeclaration
	var files map[string]bool // on disk, by name
	for _, key := range store.List() {
		entry := store.Get(key)
		if entry == nil || entry.Source == "" {
			continue
		}
		name := filepath.ToSlash(KeyToRelPath(key, entry))
		if entry.Tracked && !utils.IsTrackedRepoDir(path.Base(name)) {
			continue
		}
		if files == nil {
			if files, err = agentNames(agentsDir); err != nil {
				return nil, err
			}
		}
		file := filepath.Join(agentsDir, filepath.FromSlash(name))
		if !entry.Tracked {
			file += ".md"
		}
		d := AgentDeclaration{Name: name, Entry: entry, Present: files[name] || !isGone(file)}
		if !d.Present {
			d.MovedTo = sameNamed(files, name, store.Has)
		}
		declared = append(declared, d)
	}
	return declared, nil
}

// agentNames lists the agent files, without ".md", and tracked repos below
// agentsDir. The agents inside a repo belong to the repo.
func agentNames(agentsDir string) (map[string]bool, error) {
	names := map[string]bool{}
	found, err := resource.AgentKind{}.DiscoverAll(agentsDir)
	if err != nil {
		return names, ignoreNotExist(err)
	}
	for _, agent := range found {
		if agent.IsInRepo && agent.RepoRelPath != "" {
			names[filepath.ToSlash(agent.RepoRelPath)] = true
			continue
		}
		rel := filepath.ToSlash(agent.RelPath)
		names[strings.TrimSuffix(rel, path.Ext(rel))] = true
	}
	return names, nil
}

// AgentRestoreResult is what RestoreAgents did.
type AgentRestoreResult struct {
	Repos      []string          // tracked repos installed
	RepoAgents int               // the agents in Repos
	Agents     []string          // single agents installed
	Skipped    []string          // already there
	Relocked   []string          // tracked repos moved to their locked commit
	Moved      map[string]string // not installed: recorded name → MovedTo
	Failures   []SkillFailure
	Warnings   []string
}

// Installed lists the repos and agents installed.
func (r AgentRestoreResult) Installed() []string {
	return append(append([]string{}, r.Repos...), r.Agents...)
}

// RestoreAgents installs the declared agents that are missing from agentsDir
// from their recorded sources. It never replaces a file. With opts.Update or
// opts.Force a repo that is there moves to its locked commit, with opts.Force
// also one with commits of its own. With opts.DryRun the result names what it
// would do.
func RestoreAgents(agentsDir string, declared []AgentDeclaration, opts InstallOptions) AgentRestoreResult {
	relock := opts.Update || opts.Force
	opts.Kind, opts.Update, opts.SourceDir, opts.SourceFollow = MetadataKindAgent, false, agentsDir, nil
	relockOpts := opts
	opts.Force = false

	var result AgentRestoreResult
	fail := func(name string, err error) {
		result.Failures = append(result.Failures, SkillFailure{Name: name, Err: err})
	}
	type repoKey struct{ url, branch, subdir, commit string }
	groups := map[repoKey][]AgentDeclaration{}
	var order []repoKey
	for _, d := range declared {
		switch {
		case d.Present && relock && d.Entry.Tracked && d.Commit != "":
			moved, err := relockAgentRepo(agentsDir, d, relockOpts)
			switch {
			case err != nil:
				fail(d.Name, err)
			case moved:
				result.Relocked = append(result.Relocked, d.Name)
			default:
				result.Skipped = append(result.Skipped, d.Name)
			}
		case d.Present:
			result.Skipped = append(result.Skipped, d.Name)
		case d.MovedTo != "":
			if result.Moved == nil {
				result.Moved = map[string]string{}
			}
			result.Moved[d.Name] = d.MovedTo
		case d.Entry.Tracked:
			agents, warnings, err := restoreAgentRepo(agentsDir, d, opts)
			if err != nil {
				fail(d.Name, err)
				continue
			}
			result.Repos = append(result.Repos, d.Name)
			result.RepoAgents += agents
			for _, w := range warnings {
				result.Warnings = append(result.Warnings, d.Name+": "+w)
			}
		default:
			source, err := AgentRepoSource(d.Entry, opts.ParseOptions)
			if err != nil {
				fail(d.Name, err)
				continue
			}
			key := repoKey{source.CloneURL, source.Branch, source.Subdir, d.Commit}
			if source.CloneURL == "" {
				key.url = source.Raw
			}
			if groups[key] == nil {
				order = append(order, key)
			}
			groups[key] = append(groups[key], d)
		}
	}
	for _, key := range order {
		restoreAgentGroup(agentsDir, groups[key], opts, &result, fail)
	}
	return result
}

func restoreAgentRepo(agentsDir string, d AgentDeclaration, opts InstallOptions) (agents int, warnings []string, err error) {
	source, err := ParseSourceWithOptions(d.Entry.Source, opts.ParseOptions)
	if err != nil {
		return 0, nil, fmt.Errorf("invalid source: %w", err)
	}
	source.ApplyRecordedBranch(d.Entry.Branch)
	source.Commit = d.Commit
	opts.Name, opts.Into = path.Base(d.Name), GroupOf(d.Name)
	res, err := InstallTrackedRepo(source, agentsDir, opts)
	if err != nil {
		return 0, nil, err
	}
	return res.AgentCount, slices.DeleteFunc(res.Warnings, func(w string) bool { return w == agentsFoundNote(res.AgentCount) }), nil
}

// relockAgentRepo moves a repo that is there to its locked commit, as
// InstallFromConfig does for skills. It reports false for one that is there
// already.
func relockAgentRepo(agentsDir string, d AgentDeclaration, opts InstallOptions) (bool, error) {
	dir := filepath.Join(agentsDir, filepath.FromSlash(d.Name))
	if InstalledCommit(dir, nil) == d.Commit {
		return false, nil
	}
	if opts.DryRun {
		_, err := checkRelockGitRepo(dir, d.Commit, "", opts)
		return err == nil, err
	}
	return true, relockGitRepo(dir, d.Commit, "", opts)
}

// restoreAgentGroup installs agents of one repository or folder from a single
// download.
func restoreAgentGroup(agentsDir string, group []AgentDeclaration, opts InstallOptions, result *AgentRestoreResult, fail func(string, error)) {
	if opts.DryRun {
		for _, d := range group {
			result.Agents = append(result.Agents, d.Name)
		}
		return
	}
	discovery, err := discoverAgentSourceAt(group[0].Entry, opts.AuditProjectRoot, group[0].Commit, opts.ParseOptions)
	if err != nil {
		for _, d := range group {
			fail(d.Name, err)
		}
		return
	}
	defer CleanupDiscovery(discovery)
	for _, d := range group {
		store, err := LoadMetadata(agentsDir)
		if err != nil {
			fail(d.Name, err)
			continue
		}
		if store.GetByPath(d.Name) == nil { // declared by a project, not installed here before
			store.Set(d.Name, d.Entry)
		}
		res, err := UpdateInstalledAgent(discovery, store, agentsDir, d.Name, opts)
		if errors.Is(err, ErrAgentNotInRepository) {
			err = errors.New("its repository no longer has it")
		}
		if err != nil {
			fail(d.Name, err)
			continue
		}
		result.Agents = append(result.Agents, d.Name)
		for _, w := range res.Warnings {
			result.Warnings = append(result.Warnings, d.Name+": "+w)
		}
	}
}
