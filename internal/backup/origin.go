package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/utils"
)

// Kind says which of a target's folders a snapshot holds.
type Kind string

const (
	KindSkills Kind = "skills"
	KindAgents Kind = "agents"
)

// Entry is one target's skills or agents folder in a snapshot.
type Entry struct {
	Target string `json:"target"`
	Kind   Kind   `json:"kind"`
}

func SkillsEntry(target string) Entry { return Entry{Target: target, Kind: KindSkills} }
func AgentsEntry(target string) Entry { return Entry{Target: target, Kind: KindAgents} }

// Name is the entry's folder in a snapshot. The skills of a target named
// "claude-agents" and the agents of "claude" share one, so the folder alone
// does not tell what it holds; its record does.
func (e Entry) Name() string {
	if e.Kind == KindAgents {
		return e.Target + AgentsEntrySuffix
	}
	return e.Target
}

func (e Entry) String() string { return "the " + string(e.Kind) + " of " + e.Target }

// other is the entry of the other kind with the same folder name, if one can exist.
func (e Entry) other() (Entry, bool) {
	if e.Kind == KindAgents {
		return SkillsEntry(e.Name()), true
	}
	target, ok := AgentsEntryTarget(e.Target)
	return AgentsEntry(target), ok
}

// record says what a snapshot was made from. It is a file beside the snapshot's
// folder: older versions ignore it, and a restore never copies it.
type record struct {
	Kind Kind   `json:"kind"`
	Path string `json:"path"`
	// RelPath is Path from the backup directory. It still matches when a project
	// or the home folder moved together with its backups.
	RelPath string `json:"rel_path,omitempty"`
	// RealRelPath is the same with links resolved, when that differs: only one of
	// the two folders may have been named through a link.
	RealRelPath string `json:"real_rel_path,omitempty"`
}

func recordPath(snapshotDir, name string) string {
	return filepath.Join(snapshotDir, "."+name+".origin.json")
}

// onlyRecords reports whether a snapshot holds records and nothing else: its
// removal was interrupted. It must not count as a backup.
func onlyRecords(entries []os.DirEntry) bool {
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".origin.json") {
			return false
		}
	}
	return len(entries) > 0
}

func newRecord(backupDir string, kind Kind, path string) (record, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return record{}, err
	}
	r := record{Kind: kind, Path: path}
	if dir, err := filepath.Abs(backupDir); err == nil {
		if rel, err := filepath.Rel(dir, path); err == nil {
			r.RelPath = rel
		}
		if rel, err := filepath.Rel(utils.ResolveSymlink(dir), utils.ResolveSymlink(path)); err == nil && rel != r.RelPath {
			r.RealRelPath = rel
		}
	}
	return r, nil
}

func (r record) write(snapshotDir, name string) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(recordPath(snapshotDir, name), data, 0644)
}

// readRecord returns nil when the snapshot has no usable record: an older
// version made it, or the backup was interrupted before it was written.
func readRecord(snapshotDir, name string) (*record, error) {
	data, err := os.ReadFile(recordPath(snapshotDir, name))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read what the backup was made from: %w", err)
	}
	var r record
	if json.Unmarshal(data, &r) != nil || r.Kind != KindSkills && r.Kind != KindAgents {
		return nil, nil
	}
	return &r, nil
}

// madeFrom reports whether the snapshot was made from path.
func (r record) madeFrom(backupDir, path string) bool {
	same := func(a string) bool {
		return utils.PathsEqual(a, path) || utils.SameDir(a, path)
	}
	return r.Path == "" || same(filepath.Clean(r.Path)) ||
		r.RelPath != "" && same(filepath.Join(backupDir, r.RelPath)) ||
		r.RealRelPath != "" && same(filepath.Join(utils.ResolveSymlink(backupDir), r.RealRelPath))
}

// EntryIn reads which target and kind the folder name in a snapshot belongs to.
// Without a record the name decides, as in older versions.
func EntryIn(snapshotDir, name string) Entry {
	r, _ := readRecord(snapshotDir, name) // unreadable is refused by checkKind
	return r.entry(name)
}

func (r *record) entry(name string) Entry {
	if target, ok := AgentsEntryTarget(name); ok && (r == nil || r.Kind == KindAgents) {
		return AgentsEntry(target)
	}
	return SkillsEntry(name)
}

// EntryFor is EntryIn for a config: a folder "claude-agents" without a record is
// the skills of that target when targets has no agents of "claude".
func EntryFor[T any](snapshotDir, name string, targets map[string]T, hasAgents func(name string, t T) bool) Entry {
	r, err := readRecord(snapshotDir, name)
	entry := r.entry(name)
	if err != nil || r != nil || entry.Kind == KindSkills {
		return entry
	}
	if _, configured := targets[name]; configured {
		if t, ok := targets[entry.Target]; !ok || !hasAgents(entry.Target, t) {
			return SkillsEntry(name)
		}
	}
	return entry
}

// NameShared returns the target whose entry of the other kind has e's folder
// name too, also on case-insensitive disks. hasAgents tells whether a target has
// an agents folder; one without has no such entry.
func NameShared[T any](e Entry, targets map[string]T, hasAgents func(name string, t T) bool) (string, bool) {
	other, ok := e.other()
	if !ok {
		return "", false
	}
	for name, t := range targets {
		if strings.EqualFold(name, other.Target) && (other.Kind == KindSkills || hasAgents(name, t)) {
			return name, true
		}
	}
	return "", false
}

// WrongKindError refuses a snapshot that holds the other kind.
type WrongKindError struct {
	Snapshot    string
	Want, Holds Entry
}

func (e *WrongKindError) Error() string {
	return fmt.Sprintf("backup %s holds %s, not %s", e.Snapshot, e.Holds, e.Want)
}

// UnknownKindError refuses a snapshot without a record while two configured
// targets share its folder name.
type UnknownKindError struct {
	Want Entry
	Dir  string
}

// Other is what the snapshot may hold instead.
func (e *UnknownKindError) Other() Entry {
	other, _ := e.Want.other()
	return other
}

func (e *UnknownKindError) Error() string {
	other := e.Other()
	with := "the agents of target"
	if other.Kind == KindSkills {
		with = "skills target"
	}
	return fmt.Sprintf("backup entry %q conflicts with %s %q, and this backup does not say which of them it holds; copy what you need from %s", e.Want.Name(), with, other.Target, e.Dir)
}

// OtherFolderError asks for RestoreOptions.OtherFolder: the snapshot was made
// from another folder than the one it would replace.
type OtherFolderError struct {
	Snapshot string // its timestamp
	From, To string
}

func (e *OtherFolderError) Error() string {
	return fmt.Sprintf("this backup was made from %s, not from %s", e.From, e.To)
}

// checkKind refuses a snapshot folder that holds, or may hold, the other kind.
func checkKind(snapshotDir string, want Entry, opts RestoreOptions) (*record, error) {
	r, err := readRecord(snapshotDir, want.Name())
	if err != nil {
		return nil, err
	}
	if r == nil {
		if _, shareable := want.other(); shareable && !opts.OwnName {
			return nil, &UnknownKindError{Want: want, Dir: filepath.Join(snapshotDir, want.Name())}
		}
		return nil, nil
	}
	if r.Kind != want.Kind {
		return nil, &WrongKindError{Snapshot: filepath.Base(snapshotDir), Want: want, Holds: r.entry(want.Name())}
	}
	return r, nil
}
