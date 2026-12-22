package listing

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Actions of a Change.
const (
	ActionAdd       = "add"
	ActionUpdate    = "update"
	ActionRemove    = "remove"
	ActionUnchanged = "unchanged"
	ActionConflict  = "conflict"
)

// Want is one target's wish for an Agent's native listing key. Value nil means
// the target sets no skills.listing_budget, so a value skillshare wrote before
// is removed, unless one of the targets it was written for still sets a budget
// in a file that follows the environment (FollowsEnv). Keep leaves the key as it is, for a target sync skips because
// its settings are invalid.
type Want struct {
	Target string
	File   string
	Key    string
	Unit   string
	Value  *float64
	Keep   bool
	// FollowsEnv marks a File the Agent's environment variable chose, which
	// another sync, run without the variable or with another value, sees
	// elsewhere (see config.ListingSetting).
	FollowsEnv bool
}

// Change is what a sync does, or would do, to one native key.
type Change struct {
	Targets []string `json:"targets"`
	File    string   `json:"file"`
	Key     string   `json:"key"`
	Action  string   `json:"action"`
	Value   string   `json:"value,omitempty"`
	// Current is the value in the file before the change, when there is one.
	Current string `json:"current,omitempty"`
	Message string `json:"message,omitempty"`
	unit    string
	release bool // skillshare no longer owns the key once the change is applied
}

// Result is the outcome of Sync, as sync --json reports it.
type Result struct {
	Changes []Change `json:"changes"`
	Applied bool     `json:"applied"`
}

// record is what skillshare wrote to one native key.
type record struct {
	File    string   `json:"file"`
	Key     string   `json:"key"`
	Value   string   `json:"value"`
	Targets []string `json:"targets"`
	// CreatedTable marks a TOML table skillshare added with the key.
	CreatedTable bool `json:"created_table,omitempty"`
}

type ledger struct {
	Version int               `json:"version"`
	Entries map[string]record `json:"entries"`
}

func ledgerKey(file, key string) string {
	return filepath.Clean(file) + "\x00" + key
}

func loadLedger(path string) (ledger, error) {
	l := ledger{Version: 1, Entries: map[string]record{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	if err := json.Unmarshal(data, &l); err != nil {
		return l, fmt.Errorf("cannot read %s: %w", path, err)
	}
	if l.Entries == nil {
		l.Entries = map[string]record{}
	}
	return l, nil
}

func saveLedger(path string, l ledger) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(data, '\n'), 0o600)
}

type group struct {
	file, key, unit string
	targets         []string
	values          map[string]float64 // canonical text -> value
	keep            bool
	// wanted marks a file and key some target now names; a file only the
	// ledger names is one a target wrote before.
	wanted bool
	// elsewhere marks a key kept for targets whose file follows the
	// environment and now names another file (see plan).
	elsewhere bool
}

// plan works out the changes for the wants without writing anything. A
// value set outside skillshare is a conflict to report; a file that cannot be
// read or parsed is an error, so the sync fails instead of passing over it.
func plan(wants []Want, l ledger) ([]Change, error) {
	groups := map[string]*group{}
	for _, w := range wants {
		k := ledgerKey(w.File, w.Key)
		g := groups[k]
		if g == nil {
			g = &group{file: w.File, key: w.Key, unit: w.Unit, values: map[string]float64{}}
			groups[k] = g
		}
		g.keep = g.keep || w.Keep
		g.wanted = true
		if w.Value != nil {
			g.targets = append(g.targets, w.Target)
			g.values[FormatValue(*w.Value)] = *w.Value
		}
	}
	// A target whose file follows the Agent's environment variable and still
	// sets a budget keeps the key it wrote in another file, at the budget's
	// value: a sync from a shell that sets the variable and one from the
	// dashboard, started without it, would otherwise remove and write it in turn.
	// A file another target now names, such as an account's config_dir, is
	// that target's, and a target sync skips leaves every key it wrote alone.
	moved := map[string]Want{}
	skipped := map[string]bool{}
	for _, w := range wants {
		switch {
		case w.Keep:
			skipped[w.Target+"\x00"+w.Key] = true
		case w.FollowsEnv && w.Value != nil:
			moved[w.Target+"\x00"+w.Key] = w
		}
	}
	// A key skillshare wrote for a target that is gone is removed as well.
	for k, r := range l.Entries {
		if groups[k] == nil {
			groups[k] = &group{file: r.File, key: r.Key, values: map[string]float64{}}
		}
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var changes []Change
	for _, k := range keys {
		g := groups[k]
		rec, owned := l.Entries[k]
		if g.keep || (len(g.values) == 0 && !owned) {
			continue
		}
		if len(g.values) == 0 && !g.wanted {
			if slices.ContainsFunc(rec.Targets, func(t string) bool { return skipped[t+"\x00"+g.key] }) {
				continue
			}
			for _, t := range rec.Targets {
				if w, ok := moved[t+"\x00"+g.key]; ok {
					g.targets = append(g.targets, t)
					g.values[FormatValue(*w.Value)] = *w.Value
					g.unit, g.elsewhere = w.Unit, true
				}
			}
		}
		data, _, err := readFile(g.file)
		if err != nil {
			return nil, err
		}
		current, present, err := currentValue(g.file, data, g.key)
		if err != nil {
			return nil, err
		}
		c := Change{Targets: g.targets, File: g.file, Key: g.key, Current: current, unit: g.unit}
		if !present {
			c.Current = ""
		}
		switch {
		case len(g.values) > 1:
			values := make([]string, 0, len(g.values))
			for v := range g.values {
				values = append(values, v)
			}
			sort.Strings(values)
			c.Action = ActionConflict
			c.Message = fmt.Sprintf("targets %s set different skills.listing_budget values (%s) for the same file", strings.Join(g.targets, ", "), strings.Join(values, ", "))
		case len(g.values) == 1:
			for v := range g.values {
				c.Value = v
			}
			switch {
			case !present && g.elsewhere:
				// Deleted where the variable no longer points: let it go.
				c.Action = ActionUnchanged
				c.Message = "already removed"
				c.release = true
			case !present:
				c.Action = ActionAdd
			case current == c.Value:
				c.Action = ActionUnchanged
				if !owned {
					c.Message = "already set outside skillshare"
				}
			case owned && rec.Value == current:
				c.Action = ActionUpdate
			default:
				c.Action = ActionConflict
				c.Message = fmt.Sprintf("set to %s outside skillshare; change it there or set skills.listing_budget to %s", current, current)
			}
		default: // owned, no longer wanted
			c.Targets = rec.Targets
			switch {
			case !present:
				c.Action = ActionUnchanged
				c.Message = "already removed"
				c.release = true
			case current == rec.Value:
				c.Action = ActionRemove
				c.Value = ""
			default:
				c.Action = ActionConflict
				c.Message = fmt.Sprintf("changed to %s outside skillshare; left in place", current)
				c.release = true
			}
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// Sync plans the changes and, unless dryRun, writes them and updates the
// ownership record. Conflicts are reported and never written. Each write
// keeps a backup of the value it replaces and a journal, next to statePath,
// so a sync that stops halfway is finished by the next one.
func Sync(wants []Want, statePath string, dryRun bool) (*Result, error) {
	dir := filepath.Dir(statePath)
	if nothingToSync(wants, dir, statePath) {
		return &Result{}, nil
	}
	if !dryRun {
		lock, err := lockWrites(dir)
		if err != nil {
			return nil, err
		}
		defer lock.Unlock()
		if err := recoverPending(dir, statePath); err != nil {
			return nil, err
		}
	}
	l, err := loadState(dir, statePath)
	if err != nil {
		return nil, err
	}
	changes, err := plan(wants, l)
	if err != nil {
		return nil, err
	}
	result := &Result{Changes: changes}
	if dryRun {
		return result, nil
	}
	ledgerChanged := false
	var errs []error
	for i := range result.Changes {
		c := &result.Changes[i]
		k := ledgerKey(c.File, c.Key)
		rec, owned := l.Entries[k]
		switch c.Action {
		case ActionAdd, ActionUpdate, ActionRemove:
			next, written, err := apply(dir, statePath, c, l)
			if written {
				l = next
				result.Applied = true
			}
			if err != nil {
				errs = append(errs, err)
				if written {
					// The file holds the write and its journal records the
					// ownership, which the next sync recovers; writing more
					// now could leave a record the journal does not hold.
					return result, errors.Join(errs...)
				}
				c.Action, c.Message = ActionConflict, err.Error()
			}
		case ActionUnchanged, ActionConflict:
			switch {
			case owned && c.release:
				// No target wants the key any more, and it is gone or someone
				// else changed it.
				delete(l.Entries, k)
				ledgerChanged = true
			case owned && c.Action == ActionUnchanged && rec.Value != c.Value:
				// Someone set the value skillshare wants: it stays owned at that value.
				rec.Value = c.Value
				l.Entries[k] = rec
				ledgerChanged = true
			}
		}
	}
	if ledgerChanged {
		if err := saveLedger(statePath, l); err != nil {
			errs = append(errs, err)
		}
		result.Applied = true
	}
	return result, errors.Join(errs...)
}

// nothingToSync reports that no target sets a budget, skillshare owns no key
// and no journal is pending, so a sync without budgets neither creates the
// state directory nor takes the lock another sync may hold. A record it cannot
// read is left to the full sync, which reports it.
func nothingToSync(wants []Want, dir, statePath string) bool {
	for _, w := range wants {
		if w.Value != nil {
			return false
		}
	}
	if _, err := os.Lstat(pendingPath(dir)); !errors.Is(err, os.ErrNotExist) {
		return false
	}
	l, err := loadLedger(statePath)
	return err == nil && len(l.Entries) == 0
}

// loadState reads the ownership record. A journal whose write reached the file
// holds the record a write recovers, so a dry run plans from that one.
func loadState(dir, statePath string) (ledger, error) {
	pending, written, err := readPending(dir)
	if err != nil {
		return ledger{}, err
	}
	if written {
		return pending.State, nil
	}
	return loadLedger(statePath)
}

// apply writes one add, update or remove, and returns the ownership record
// that follows from it and whether the file was written.
func apply(dir, statePath string, c *Change, l ledger) (ledger, bool, error) {
	k := ledgerKey(c.File, c.Key)
	rec, owned := l.Entries[k]
	data, mode, err := readFile(c.File)
	if err != nil {
		return l, false, err
	}
	// A value set since the plan read the file is someone else's, and stays.
	current, present, err := currentValue(c.File, data, c.Key)
	if err != nil {
		return l, false, fmt.Errorf("%s: %w", c.File, err)
	}
	if present != (c.Action != ActionAdd) || (present && current != c.Current) {
		return l, false, fmt.Errorf("%s in %s changed while sync ran; run sync again", c.Key, c.File)
	}
	next := ledger{Version: l.Version, Entries: maps.Clone(l.Entries)}
	var out []byte
	if c.Action == ActionRemove {
		if out, err = removeValue(c.File, data, c.Key, rec.CreatedTable); err != nil {
			return l, false, fmt.Errorf("%s: %w", c.File, err)
		}
		delete(next.Entries, k)
	} else {
		value, err := strconv.ParseFloat(c.Value, 64)
		if err != nil {
			return l, false, err
		}
		var created bool
		if out, created, err = setValue(c.File, data, c.Key, value, c.unit); err != nil {
			return l, false, fmt.Errorf("%s: %w", c.File, err)
		}
		next.Entries[k] = record{File: c.File, Key: c.Key, Value: c.Value, Targets: c.Targets, CreatedTable: created || (owned && rec.CreatedTable)}
	}
	var prev *record
	if owned {
		prev = &rec
	}
	written, err := commit(dir, statePath, c, data, out, mode, prev, next)
	if !written {
		return l, false, err
	}
	return next, true, err
}

// atomicWrite replaces path through a temporary file, as the MCP and hooks
// writers do. It checks again right before writing that path is still a
// regular file or missing.
func atomicWrite(path string, data []byte, mode os.FileMode) error {
	if _, _, err := readFile(path); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".listing-write-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err = file.Chmod(mode); err == nil {
		_, err = file.Write(data)
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
