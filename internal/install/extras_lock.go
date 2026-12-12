package install

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const ExtrasLockFileName = "extras.lock.json"

type ExtrasLock struct {
	Version int                  `json:"version"`
	Extras  map[string]LockEntry `json:"extras"`
}

func LoadExtrasLock(dir string) (*ExtrasLock, error) {
	data, err := os.ReadFile(filepath.Join(dir, ExtrasLockFileName))
	if os.IsNotExist(err) {
		return &ExtrasLock{}, nil
	}
	if err != nil {
		return nil, err
	}
	var lock ExtrasLock
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", ExtrasLockFileName, err)
	}
	if lock.Version > 1 {
		return nil, fmt.Errorf("unsupported %s version %d", ExtrasLockFileName, lock.Version)
	}
	return &lock, nil
}

func (l *ExtrasLock) PinFor(name, source string) string {
	e := l.Extras[name]
	if e.Source == source && (len(e.Commit) == 40 || len(e.Commit) == 64) && IsCommitSHA(e.Commit) {
		return e.Commit
	}
	return ""
}
func (l *ExtrasLock) Set(name, source, commit string) {
	if l.Extras == nil {
		l.Extras = make(map[string]LockEntry)
	}
	l.Extras[name] = LockEntry{Source: source, Commit: commit}
}
func (l *ExtrasLock) Drop(name string) { delete(l.Extras, name) }
func (l *ExtrasLock) Save(dir string) error {
	path := filepath.Join(dir, ExtrasLockFileName)
	if len(l.Extras) == 0 {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	l.Version = 1
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
