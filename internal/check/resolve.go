package check

import (
	"context"
	"path"
	"strings"
	"sync"

	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

// Skill is an installed skill to check. Entry is nil when the skill has no
// metadata. Dir is the skill's directory, resolved through Follow, and is
// hashed to detect local changes to a remote skill.
type Skill struct {
	Name   string
	Entry  *install.MetadataEntry
	Dir    string
	Follow *sourcewalk.Follow
}

// SkillResult is the update status of one skill.
type SkillResult struct {
	Name        string
	Source      string
	Version     string
	InstalledAt string // "2006-01-02", empty when unknown
	Status      string // "up_to_date", "update_available", "stale", "modified", "local", "error"
	Message     string
	Local       bool // the skill has no remote; Status comes from LocalSourceStatus
	// DefaultBranch is the branch the remote HEAD points at, for a skill that
	// recorded no branch of its own; empty when unknown.
	DefaultBranch string
	// UpstreamChanged marks a modified skill whose upstream has also moved on,
	// so update --merge has changes to merge into it.
	UpstreamChanged bool
}

// Remote reports the state of a remote repository. An empty branch means the
// remote HEAD.
type Remote interface {
	// Hash returns the commit the ref points at and, for an empty branch, the
	// branch the remote HEAD points at, if the remote names one.
	Hash(repoURL, branch string) (hash, defaultBranch string, err error)
	// TreeHashes maps every directory at the ref to its git tree hash and
	// every file to its blob hash, and carries the link texts. It returns nil
	// when the hashes cannot be fetched.
	TreeHashes(repoURL, branch string) *RemoteTrees
}

// GitRemote is the Remote backed by git, with token auth for private repos.
type GitRemote struct {
	ParseOptions install.ParseOptions
}

func (r GitRemote) Hash(repoURL, branch string) (hash, defaultBranch string, err error) {
	if branch != "" {
		hash, err = git.GetRemoteRefHashWithAuth(repoURL, branch, r.ParseOptions)
	} else {
		hash, defaultBranch, err = git.GetRemoteHeadWithAuth(repoURL, r.ParseOptions)
	}
	if err != nil {
		err = install.NameRefusedLogin(repoURL, err)
	}
	return hash, defaultBranch, err
}

func (r GitRemote) TreeHashes(repoURL, branch string) *RemoteTrees {
	return FetchRemoteTreeHashesForRef(repoURL, branch, r.ParseOptions)
}

// Options configures Resolution.Run.
type Options struct {
	ParseOptions install.ParseOptions
	// Remote is the source of remote hashes; nil means GitRemote.
	Remote Remote
	// Parallel checks up to maxWorkers remotes at once instead of one by one.
	Parallel bool
	// OnRemoteDone, if set, is called after each remote is resolved with the
	// number of skills installed from it. With Parallel it is called from
	// several goroutines.
	OnRemoteDone func(skills int)
}

// Resolution is a planned check: skills without a remote are already
// resolved, the rest are grouped by clone URL and installed branch so each
// remote is asked once.
type Resolution struct {
	local  []SkillResult
	groups []remoteGroup

	// store holds the upstream baselines and the installed skills that tell a
	// skill added upstream from one never installed; nil looks for none.
	store *install.MetadataStore
	// newSkills are the skills Run found added upstream, one slot per group so
	// the remotes can be asked at once.
	newSkills [][]NewSkill
}

// NewSkill is a skill added to a source repository since the user last
// installed or updated from it, and not installed.
type NewSkill struct {
	// Name is the skill folder's name; for the repository root, the repository's.
	Name string
	// RepoURL and Branch identify the source; Path is the skill's folder in it.
	RepoURL string
	Branch  string
	Path    string
	// Group is the folder the skills already installed from the source share,
	// where this one belongs beside them; empty when they share none.
	Group string
}

type remoteKey struct{ url, branch string }

type remoteGroup struct {
	remoteKey
	skills  []Skill
	archive bool
}

// Plan resolves the skills that have no remote and groups the others by
// remote. projectRoot is the base of relative local sources; "" in global mode.
func Plan(skills []Skill, projectRoot string) *Resolution {
	r := &Resolution{}
	index := make(map[remoteKey]int)
	for _, s := range skills {
		archive := s.Entry.IsArchive()
		if s.Entry == nil || (s.Entry.RepoURL == "" && !archive) {
			result := baseResult(s)
			result.Local = true
			result.Status, result.Message = LocalSourceStatus(s.Entry, projectRoot)
			if s.Entry.IsCommand() {
				// Only an update runs the command.
				command, _ := install.SourceCommand(s.Entry.Source)
				result.Message = "not checked: update runs " + command
			}
			result.markModified(s)
			r.local = append(r.local, result)
			continue
		}
		key := remoteKey{s.Entry.RepoURL, s.Entry.Branch}
		if archive {
			key.url, _, _ = strings.Cut(s.Entry.Source, "#")
		}
		i, ok := index[key]
		if !ok {
			i = len(r.groups)
			index[key] = i
			r.groups = append(r.groups, remoteGroup{remoteKey: key, archive: archive})
		}
		r.groups[i].skills = append(r.groups[i].skills, s)
	}
	return r
}

// FindNew makes Run also look for skills added upstream: of each remote it
// fetches the tree of, those absent from the source's baseline in store and
// not installed. store covers every installed skill, not only the planned
// ones, so a filtered check does not report a skill installed another way.
func (r *Resolution) FindNew(store *install.MetadataStore) { r.store = store }

// NewSkills returns what the last Run found added upstream, in the order of
// the remotes. It needs FindNew, and a remote whose baseline or tree is
// unknown reports none.
func (r *Resolution) NewSkills() []NewSkill {
	var all []NewSkill
	for _, group := range r.newSkills {
		all = append(all, group...)
	}
	return all
}

// Remotes returns how many remotes Run asks.
func (r *Resolution) Remotes() int { return len(r.groups) }

// RemoteSkills returns how many skills are installed from those remotes.
func (r *Resolution) RemoteSkills() int {
	n := 0
	for _, g := range r.groups {
		n += len(g.skills)
	}
	return n
}

// Run asks each remote and returns every skill's status: skills without a
// remote first, then each remote's skills in the order Plan received them.
// When ctx is cancelled it stops before the next remote and returns ctx's
// error.
func (r *Resolution) Run(ctx context.Context, opts Options) ([]SkillResult, error) {
	remote := opts.Remote
	if remote == nil {
		remote = GitRemote{ParseOptions: opts.ParseOptions}
	}

	resolved := make([][]SkillResult, len(r.groups))
	r.newSkills = make([][]NewSkill, len(r.groups))
	resolve := func(i int) {
		g := r.groups[i]
		resolved[i], r.newSkills[i] = g.resolve(remote, r.store)
		for j, skill := range g.skills {
			resolved[i][j].markModified(skill)
		}
		if opts.OnRemoteDone != nil {
			opts.OnRemoteDone(len(g.skills))
		}
	}

	if !opts.Parallel {
		// On the caller's goroutine, so a panic reaches the caller.
		for i := range r.groups {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			resolve(i)
		}
	} else {
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup
		var err error
		for i := range r.groups {
			sem <- struct{}{}
			if err = ctx.Err(); err != nil {
				break
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				resolve(i)
			}()
		}
		wg.Wait()
		if err != nil {
			return nil, err
		}
	}

	results := append([]SkillResult(nil), r.local...)
	for _, group := range resolved {
		results = append(results, group...)
	}
	return results, nil
}

func (g remoteGroup) resolve(remote Remote, store *install.MetadataStore) ([]SkillResult, []NewSkill) {
	results := make([]SkillResult, len(g.skills))
	for i, s := range g.skills {
		results[i] = baseResult(s)
	}

	if g.archive {
		return g.resolveArchive(results), nil
	}
	remoteHash, defaultBranch, err := remote.Hash(g.url, g.branch)
	for i := range results {
		results[i].DefaultBranch = defaultBranch
	}
	if err != nil {
		for i := range results {
			results[i].Status = "error"
			results[i].Message = err.Error()
		}
		return results, nil
	}

	// Tree hashes cost a fetch, so they are skipped when every skill is at the
	// remote commit and when no skill recorded one, unless the source has a
	// baseline to compare its skill list with.
	allMatch, hasTreeHash := true, false
	for _, s := range g.skills {
		allMatch = allMatch && s.Entry.Version == remoteHash
		hasTreeHash = hasTreeHash || (s.Entry.TreeHash != "" && s.Entry.Subdir != "")
	}
	hasBaseline := store.Baseline(g.url, g.branch) != nil
	var trees *RemoteTrees
	if !allMatch && (hasTreeHash || hasBaseline) {
		trees = remote.TreeHashes(g.url, g.branch)
	}

	for i, s := range g.skills {
		results[i].Status = remoteStatus(s, remoteHash, trees)
	}
	return results, g.newSkills(store, trees)
}

// resolveArchive compares each skill's ContentHash with the files its member
// holds now, so a repacked archive or a change to another member does not
// count as an update.
func (g remoteGroup) resolveArchive(results []SkillResult) []SkillResult {
	entries := make([]*install.MetadataEntry, len(g.skills))
	for i, s := range g.skills {
		entries[i] = s.Entry
	}
	upstream, errs := install.ArchiveContentHashes(g.url, entries)
	for i, s := range g.skills {
		switch {
		case errs[i] != nil:
			results[i].Status, results[i].Message = "error", errs[i].Error()
		case s.Entry.ContentHash != "" && upstream[i] == s.Entry.ContentHash:
			results[i].Status = "up_to_date"
		default:
			results[i].Status = "update_available"
		}
	}
	return results
}

// newSkills lists the skills the fetched tree holds that were added upstream.
func (g remoteGroup) newSkills(store *install.MetadataStore, trees *RemoteTrees) []NewSkill {
	if trees == nil || !trees.SkillPathsKnown {
		return nil
	}
	var fresh []NewSkill
	group := ""
	if groups := store.InstalledGroups(g.url, g.branch); len(groups) == 1 {
		group = groups[0]
	}
	for _, p := range store.NewUpstreamPaths(g.url, g.branch, trees.SkillPaths) {
		name := path.Base(p)
		if p == "." {
			name = RepoName(g.url)
		}
		fresh = append(fresh, NewSkill{Name: name, RepoURL: g.url, Branch: g.branch, Path: p, Group: group})
	}
	return fresh
}

// RepoName is the last path segment of a clone URL, without ".git": the name
// of the skill at a repository's root.
func RepoName(url string) string {
	url = strings.TrimSuffix(strings.TrimRight(url, "/"), ".git")
	if i := strings.LastIndexAny(url, "/:"); i >= 0 {
		return url[i+1:]
	}
	return url
}

// RepoLabel shortens a clone URL to its last two path segments, "owner/repo".
func RepoLabel(url string) string {
	url = strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(url), "/"), ".git")
	i := strings.LastIndexAny(url, "/:")
	if i < 0 {
		return url
	}
	if j := strings.LastIndexAny(url[:i], "/:"); j >= 0 {
		return url[j+1:]
	}
	return url[i+1:]
}

// UpstreamChangedNote ends the message of a modified skill whose upstream
// has also moved on: update --merge has changes to merge into it.
const UpstreamChangedNote = "; update available upstream"

// Keep check errors visible. Only a remote commit can be used for --merge.
func (r *SkillResult) markModified(s Skill) {
	if r.Status == "error" || !s.Entry.LocallyModified(s.Dir, s.Follow) {
		return
	}
	r.Message = "local changes since install"
	if r.Status == "update_available" {
		r.Message += UpstreamChangedNote
		r.UpstreamChanged = !r.Local
	}
	r.Status = "modified"
}

// remoteStatus compares one skill with its remote. A moved commit alone does
// not mean the skill changed: when the skill's subdir tree hash is known on
// both sides, that decides. A skill whose folder lost its SKILL.md is stale
// even if the folder remains, as when it was split into smaller skills; a
// folder of skills never had one. trees is nil when it was not fetched.
func remoteStatus(s Skill, remoteHash string, trees *RemoteTrees) string {
	entry := s.Entry
	if entry.Version == remoteHash {
		return "up_to_date"
	}
	if trees == nil {
		return "update_available"
	}
	// ls-tree paths never have a leading "/", but Subdir may.
	subdir := strings.TrimPrefix(entry.Subdir, "/")
	if !install.IsFolderInstall(s.Dir, entry) && !trees.HasSkillFile(subdir) {
		return "stale"
	}
	if entry.TreeHash == "" || subdir == "" {
		return "update_available"
	}
	tree, ok := trees.Hash(subdir)
	switch {
	case !ok:
		return "stale" // removed upstream
	case tree == entry.TreeHash:
		return "up_to_date"
	default:
		return "update_available"
	}
}

func baseResult(s Skill) SkillResult {
	result := SkillResult{Name: s.Name}
	if s.Entry != nil {
		result.Source = s.Entry.Source
		result.Version = s.Entry.Version
		if !s.Entry.InstalledAt.IsZero() {
			result.InstalledAt = s.Entry.InstalledAt.Format("2006-01-02")
		}
	}
	return result
}
