package listing

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

// keepBackups bounds the backups kept per native file, like the MCP writer's;
// every write adds one.
const keepBackups = 20

// journal is written before a native file and removed once the ownership
// record matches the file, as the MCP writer does. A sync that stops in
// between finds it and records State when the file holds the journal's write.
type journal struct {
	File string `json:"file"`
	// Before and After are SHA-256 digests of the file around the write.
	Before string `json:"before"`
	After  string `json:"after"`
	State  ledger `json:"state"`
}

// backup is the value one write replaced, with the ownership skillshare had
// of it, kept next to the ownership record.
type backup struct {
	ID      string   `json:"id"`
	Targets []string `json:"targets"`
	File    string   `json:"file"`
	Key     string   `json:"key"`
	Action  string   `json:"action"`
	// Before is the value the file held, "" when the key was missing.
	Before string `json:"before,omitempty"`
	// After is the value written, "" when the key was removed.
	After string `json:"after,omitempty"`
	// Ownership is skillshare's record of the key before the write, if any.
	Ownership *record `json:"ownership,omitempty"`
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// lockWrites keeps a second sync, from the CLI or the dashboard, from
// recovering or writing while one writes, as MCP's operation.lock does.
func lockWrites(dir string) (*flock.Flock, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(dir, "operation.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("another sync is writing skill listing limits; retry when it completes")
	}
	return lock, nil
}

func pendingPath(dir string) string { return filepath.Join(dir, "pending.json") }

func backupDir(dir string) string { return filepath.Join(dir, "backups") }

// backupSuffix ends every backup ID of one native file, so pruning selects
// them by name without decoding each backup.
func backupSuffix(file string) string { return digest([]byte(filepath.Clean(file)))[:8] }

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(data, '\n'), 0o600)
}

// readPending returns an interrupted write's journal and whether its native
// file holds the write, in which case the journal's state is the ownership
// record to keep.
func readPending(dir string) (*journal, bool, error) {
	data, err := os.ReadFile(pendingPath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var pending journal
	if json.Unmarshal(data, &pending) != nil || pending.File == "" || pending.State.Version != 1 || pending.State.Entries == nil {
		return nil, false, fmt.Errorf("skill listing recovery journal %s is invalid; manual recovery required", pendingPath(dir))
	}
	current, _, err := readFile(pending.File)
	if err != nil {
		return nil, false, err
	}
	return &pending, current != nil && digest(current) == pending.After, nil
}

// recoverPending finishes a write a sync left behind: when the file holds it,
// its ownership is recorded. Otherwise the write never happened, or the file
// changed again, and the next plan compares the record with the file as it is.
func recoverPending(dir, statePath string) error {
	pending, written, err := readPending(dir)
	if err != nil || pending == nil {
		return err
	}
	if written {
		if err := saveLedger(statePath, pending.State); err != nil {
			return err
		}
	}
	return os.Remove(pendingPath(dir))
}

// pruneBackups keeps the newest backups of one native file. It is best
// effort: a backup that fails to delete only costs disk space.
func pruneBackups(dir, file string) {
	entries, _ := os.ReadDir(backupDir(dir))
	suffix := "-" + backupSuffix(file) + ".json"
	kept := 0
	// IDs start with a 19-digit nanosecond time, so name order is time order.
	for i := len(entries) - 1; i >= 0; i-- {
		if name := entries[i].Name(); strings.HasSuffix(name, suffix) {
			if kept++; kept > keepBackups {
				_ = os.Remove(filepath.Join(backupDir(dir), name))
			}
		}
	}
}

// commit writes one change to its native file. The backup and the journal go
// first, so a sync stopped at any point keeps both the replaced value and the
// ownership the write needs. It returns whether the file was written; next is
// then the ownership record, even when saving it failed.
func commit(dir, statePath string, c *Change, data, out []byte, mode os.FileMode, prev *record, next ledger) (bool, error) {
	b := backup{ID: fmt.Sprintf("%019d-%s", time.Now().UnixNano(), backupSuffix(c.File)), Targets: c.Targets, File: c.File, Key: c.Key, Action: c.Action, Before: c.Current, After: c.Value, Ownership: prev}
	if err := writeJSON(filepath.Join(backupDir(dir), b.ID+".json"), b); err != nil {
		return false, fmt.Errorf("skill listing backup failed: %w", err)
	}
	if err := writeJSON(pendingPath(dir), journal{File: c.File, Before: digest(data), After: digest(out), State: next}); err != nil {
		return false, err
	}
	if err := atomicWrite(c.File, out, mode); err != nil {
		// The rename is the last step, so the file is untouched; a journal
		// left behind by a failed removal is dropped by the next sync.
		_ = os.Remove(pendingPath(dir))
		return false, err
	}
	if err := saveLedger(statePath, next); err != nil {
		return true, fmt.Errorf("%s written, but recording its ownership failed; run sync again to recover: %w", c.File, err)
	}
	if err := os.Remove(pendingPath(dir)); err != nil {
		return true, err
	}
	pruneBackups(dir, c.File)
	return true, nil
}

// Health reports a recovery journal or an ownership record that sync cannot
// read, either of which stops every global sync from writing listing keys,
// and how many keys skillshare owns. It changes nothing.
func Health(statePath string) (owned int, err error) {
	if _, _, err := readPending(filepath.Dir(statePath)); err != nil {
		return 0, err
	}
	l, err := loadLedger(statePath)
	if err != nil {
		return 0, err
	}
	return len(l.Entries), nil
}
