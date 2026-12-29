package install

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

// A project declares its agents in config.yaml, and agents.lock.json holds their
// versions. .metadata.json stays on each machine, so on a teammate's machine the
// records below come from those two files.

// DeclaredAgentSource is what a project config writes for entry: its source
// without a login. The config is committed; the record keeps what was typed.
func DeclaredAgentSource(entry *MetadataEntry) string {
	if entry.IsArchive() {
		return entry.Source
	}
	clean, _ := RedactRepoURL(entry.Source)
	return clean
}

// declares reports whether entry is a record of what d asks for.
func declares(d SkillEntryDTO, entry *MetadataEntry) bool {
	return entry.Tracked == d.Tracked && DeclaredAgentSource(entry) == d.Source && entry.Branch == d.Branch
}

// checkDeclaredAgent refuses a name that no install writes: a config comes from
// Git, and its names become paths.
func checkDeclaredAgent(d SkillEntryDTO) error {
	group, name := d.EffectiveParts()
	if group != "" {
		if err := validate.IntoPath(group); err != nil {
			return fmt.Errorf("invalid group: %w", err)
		}
	}
	if d.Tracked {
		return validate.TrackedRepoName(name)
	}
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) {
		return errors.New("invalid agent name")
	}
	return nil
}

// declaredAgentRecord is the record of d as a fresh install would write it,
// without a version.
func declaredAgentRecord(d SkillEntryDTO, opts ParseOptions) (*MetadataEntry, error) {
	group, _ := d.EffectiveParts()
	if d.Tracked {
		return &MetadataEntry{Source: d.Source, Kind: MetadataKindAgent, Tracked: true, Group: group, Branch: d.Branch}, nil
	}
	source, err := ParseSourceWithOptions(d.Source, opts)
	if err != nil {
		return nil, fmt.Errorf("invalid source: %w", err)
	}
	source.Raw = d.Source
	source.ApplyRecordedBranch(d.Branch)
	entry := &MetadataEntry{}
	entry.SetSource(source)
	entry.Kind, entry.Group = MetadataKindAgent, group
	// The source names the file; AgentRepoSource cuts it off again.
	if source.Type == SourceTypeLocalPath {
		entry.Type, entry.Subdir = "local-subdir", filepath.Base(source.Path)
	} else if entry.Subdir != "" {
		entry.Subdir = path.Base(entry.Subdir)
	}
	return entry, nil
}

// FollowDeclaredAgents gives the declared agents below agentsDir the records
// that check and update need, taken from the lock. A teammate's update moves
// the lock and the file together, so a record that its file does not match any
// more follows the lock too. It leaves an agent that known lists alone: the
// running command wrote its record. store is not saved.
func FollowDeclaredAgents(store *MetadataStore, agentsDir string, declared []SkillEntryDTO, lock *AgentLock, known map[string]bool, opts ParseOptions) (changed bool) {
	for _, d := range declared {
		name := d.FullName()
		if checkDeclaredAgent(d) != nil {
			continue
		}
		at := filepath.Join(agentsDir, filepath.FromSlash(name))
		entry := store.GetExact(name)
		if d.Tracked {
			if entry != nil && declares(d, entry) {
				continue
			}
			if entry != nil && isGone(at) {
				// Installing the repo again must not declare the old source.
				store.Remove(name)
				changed = true
				continue
			}
			if !IsGitRepo(at) {
				continue
			}
			source, err := ParseSourceWithOptions(d.Source, opts)
			if err != nil || !repoURLsMatch(source.CloneURL, getRemoteURL(at)) {
				continue // another repository; install -p says so
			}
			store.Set(name, trackedAgentEntry(name, d.Source, d.Branch))
			changed = true
			continue
		}
		file := path.Base(name) + ".md"
		hash, err := utils.FileHashFormatted(at + ".md")
		if err != nil {
			continue
		}
		if entry != nil && declares(d, entry) && (known[name] || entry.FileHashes[file] == hash) {
			continue
		}
		pin, pinned := lock.Pin(name, d.Source, d.Branch)
		pinned = pinned && pin.FileHash != ""
		want := pin.FileHash
		if pinned && isTextOf(at+".md", want) {
			want = hash
		}
		if entry != nil && declares(d, entry) && (!pinned || entry.FileHashes[file] == want) {
			continue
		}
		record, err := declaredAgentRecord(d, opts)
		if err != nil {
			continue
		}
		if pinned {
			record.TreeHash, record.FileHashes = pin.TreeHash, map[string]string{file: want}
			if isFullCommit(pin.Commit) {
				record.Commit, record.Version = pin.Commit, shortHash(pin.Commit)
			}
		}
		store.Set(name, record)
		changed = true
	}
	return changed
}

// isTextOf reports whether file has the content of hash with other line endings
// at most: Git may check a file out with CRLF on one machine and LF on another.
func isTextOf(file, hash string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	lf := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	for _, text := range [][]byte{data, lf, bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n"))} {
		if fmt.Sprintf("sha256:%x", sha256.Sum256(text)) == hash {
			return true
		}
	}
	return false
}

// DeclaredAgents pairs what a project declares with what is on disk, for
// RestoreAgents. failures are the entries that cannot be installed.
func DeclaredAgents(store *MetadataStore, agentsDir string, declared []SkillEntryDTO, lock *AgentLock, opts ParseOptions) (agents []AgentDeclaration, failures []SkillFailure, err error) {
	if len(declared) == 0 {
		return nil, nil, nil
	}
	files, err := agentNames(agentsDir)
	if err != nil {
		return nil, nil, err
	}
	byName := map[string]bool{}
	for _, d := range declared {
		byName[d.FullName()] = true
	}
	for _, d := range declared {
		name := d.FullName()
		err := checkDeclaredAgent(d)
		var entry *MetadataEntry
		if err == nil {
			entry, err = declaredAgentRecord(d, opts)
		}
		if err != nil {
			failures = append(failures, SkillFailure{Name: name, Err: err})
			continue
		}
		file := filepath.Join(agentsDir, filepath.FromSlash(name))
		if !d.Tracked {
			file += ".md"
		} else if err := checkRepoOrigin(file, name, entry, opts); err != nil {
			failures = append(failures, SkillFailure{Name: name, Err: err})
			continue
		}
		a := AgentDeclaration{Name: name, Entry: entry, Present: files[name] || !isGone(file), Commit: lock.CommitFor(name, d.Source, d.Branch)}
		if !a.Present {
			a.MovedTo = sameNamed(files, name, func(at string) bool { return byName[at] || store.Has(at) })
		}
		agents = append(agents, a)
	}
	return agents, failures, nil
}

// checkRepoOrigin refuses a repo at dir that was cloned from another repository
// than its entry names, and says how to replace it.
func checkRepoOrigin(dir, name string, entry *MetadataEntry, opts ParseOptions) error {
	source, err := ParseSourceWithOptions(entry.Source, opts)
	if err != nil {
		return fmt.Errorf("invalid source: %w", err)
	}
	if !IsGitRepo(dir) {
		return nil
	}
	origin := getRemoteURL(dir)
	if origin == "" || repoURLsMatch(source.CloneURL, origin) {
		return nil
	}
	from, _ := RedactRepoURL(origin)
	at := "--name " + path.Base(name)
	if group := GroupOf(name); group != "" {
		at += " --into " + group
	}
	return fmt.Errorf("this copy comes from %s, not from %s as config.yaml says; to replace it, install that source with --track --kind agent %s --force", from, DeclaredAgentSource(entry), at)
}

// sameNamed returns the first of files with the base name of name that taken
// does not claim, or "".
func sameNamed(files map[string]bool, name string, taken func(string) bool) string {
	found := ""
	for at := range files {
		if path.Base(at) == path.Base(name) && !taken(at) && (found == "" || at < found) {
			found = at
		}
	}
	return found
}

// AgentState is what a command compares to learn which agents it changed.
type AgentState struct {
	Entry  *MetadataEntry
	Commit string // HEAD of a repo, else the recorded commit
	Hash   string // recorded hash of an agent file
	Edited bool   // the file differs from Hash
}

// AgentStates lists the recorded agents and repos that are on disk, by name.
func AgentStates(store *MetadataStore, agentsDir string) map[string]AgentState {
	states := map[string]AgentState{}
	for _, key := range store.List() {
		entry := store.Get(key)
		if entry == nil || entry.Source == "" {
			continue
		}
		name := filepath.ToSlash(KeyToRelPath(key, entry))
		at := filepath.Join(agentsDir, filepath.FromSlash(name))
		copied := *entry
		state := AgentState{Entry: &copied, Commit: entry.Commit}
		if entry.Tracked {
			if !utils.IsTrackedRepoDir(path.Base(name)) || !IsGitRepo(at) {
				continue
			}
			state.Commit = InstalledCommit(at, nil)
		} else {
			if isGone(at + ".md") {
				continue
			}
			state.Hash = entry.FileHashes[path.Base(name)+".md"]
			state.Edited = entry.AgentLocallyModified(at + ".md")
		}
		states[name] = state
	}
	return states
}

// MovedAgents finds the declared agent files that were moved by hand: the
// record is there, its file is not, and a file of the same name and content
// lies elsewhere without a record.
func MovedAgents(store *MetadataStore, agentsDir string, declared []SkillEntryDTO) (map[string]string, error) {
	moved := map[string]string{}
	var files map[string]bool
	for _, d := range declared {
		name := d.FullName()
		if d.Tracked || store.GetExact(name) == nil || !isGone(filepath.Join(agentsDir, filepath.FromSlash(name)+".md")) {
			continue
		}
		if files == nil {
			var err error
			if files, err = agentNames(agentsDir); err != nil {
				return nil, err
			}
		}
		for _, at := range slices.Sorted(maps.Keys(files)) {
			if path.Base(at) == path.Base(name) && !store.Has(at) && store.MovedAgentRecord(agentsDir, at, false) == name {
				moved[name] = at
				break
			}
		}
	}
	return moved, nil
}
