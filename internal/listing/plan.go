package listing

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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
// is removed. Keep leaves the key as it is, for a target sync skips because
// its settings are invalid.
type Want struct {
	Target string
	File   string
	Key    string
	Unit   string
	Value  *float64
	Keep   bool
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
}

// plan works out the changes for the wants without writing anything.
func plan(wants []Want, l ledger) []Change {
	groups := map[string]*group{}
	for _, w := range wants {
		k := ledgerKey(w.File, w.Key)
		g := groups[k]
		if g == nil {
			g = &group{file: w.File, key: w.Key, unit: w.Unit, values: map[string]float64{}}
			groups[k] = g
		}
		g.keep = g.keep || w.Keep
		if w.Value != nil {
			g.targets = append(g.targets, w.Target)
			g.values[FormatValue(*w.Value)] = *w.Value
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
		data, _, err := readFile(g.file)
		if err != nil {
			changes = append(changes, Change{Targets: g.targets, File: g.file, Key: g.key, Action: ActionConflict, Message: err.Error()})
			continue
		}
		current, present, err := currentValue(g.file, data, g.key)
		if err != nil {
			changes = append(changes, Change{Targets: g.targets, File: g.file, Key: g.key, Action: ActionConflict, Message: err.Error()})
			continue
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
	return changes
}

// Sync plans the changes and, unless dryRun, writes them and updates the
// ownership record. Conflicts are reported and never written.
func Sync(wants []Want, statePath string, dryRun bool) (*Result, error) {
	l, err := loadLedger(statePath)
	if err != nil {
		return nil, err
	}
	result := &Result{Changes: plan(wants, l)}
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
		case ActionAdd, ActionUpdate:
			created, err := write(c)
			if err != nil {
				errs = append(errs, err)
				c.Action, c.Message = ActionConflict, err.Error()
				continue
			}
			l.Entries[k] = record{File: c.File, Key: c.Key, Value: c.Value, Targets: c.Targets, CreatedTable: created || (owned && rec.CreatedTable)}
			ledgerChanged = true
		case ActionRemove:
			if err := remove(c, rec.CreatedTable); err != nil {
				errs = append(errs, err)
				c.Action, c.Message = ActionConflict, err.Error()
				continue
			}
			delete(l.Entries, k)
			ledgerChanged = true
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

func write(c *Change) (createdTable bool, err error) {
	data, mode, err := readFile(c.File)
	if err != nil {
		return false, err
	}
	var value float64
	if _, err := fmt.Sscan(c.Value, &value); err != nil {
		return false, err
	}
	out, createdTable, err := setValue(c.File, data, c.Key, value, c.unit)
	if err != nil {
		return false, fmt.Errorf("%s: %w", c.File, err)
	}
	return createdTable, atomicWrite(c.File, out, mode)
}

func remove(c *Change, dropTable bool) error {
	data, mode, err := readFile(c.File)
	if err != nil {
		return err
	}
	out, err := removeValue(c.File, data, c.Key, dropTable)
	if err != nil {
		return fmt.Errorf("%s: %w", c.File, err)
	}
	return atomicWrite(c.File, out, mode)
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
