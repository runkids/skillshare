package install

import (
	"fmt"
)

const ExtrasLockFileName = "extras.lock.json"

type ExtrasLock struct {
	Version int                  `json:"version"`
	Extras  map[string]LockEntry `json:"extras"`
}

func LoadExtrasLock(dir string) (*ExtrasLock, error) {
	var lock ExtrasLock
	if err := loadPinFile(dir, ExtrasLockFileName, &lock); err != nil {
		return nil, err
	}
	if lock.Version > 1 {
		return nil, fmt.Errorf("unsupported %s version %d", ExtrasLockFileName, lock.Version)
	}
	return &lock, nil
}

func IsFullCommitSHA(commit string) bool {
	return (len(commit) == 40 || len(commit) == 64) && IsCommitSHA(commit)
}

func (l *ExtrasLock) PinFor(name, source string) string {
	e := l.Extras[name]
	if e.Source == source && IsFullCommitSHA(e.Commit) {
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
	l.Version = 1
	return savePinFile(dir, ExtrasLockFileName, l, len(l.Extras) == 0)
}
