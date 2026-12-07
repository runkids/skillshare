package utils

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gofrs/flock"
)

// LockClaudeSettings serializes Skillshare's read-modify-write operations on a
// Claude settings file. Keep the lock in the cache so hooks can still remove a
// settings directory they created and no longer use.
func LockClaudeSettings(path string) (func(), error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	key := resolveExisting(abs)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	// Cache overrides may differ between the dashboard and CLI writing this file.
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	cache := filepath.Join(home, ".cache")
	switch runtime.GOOS {
	case "darwin":
		cache = filepath.Join(home, "Library", "Caches")
	case "windows":
		cache = filepath.Join(home, "AppData", "Local")
	}
	dir := filepath.Join(cache, "skillshare", "native-config-locks")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(dir, fmt.Sprintf("%x.lock", sha256.Sum256([]byte(key))))
	if info, err := os.Lstat(lockPath); err == nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular lock file: %s", lockPath)
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	lock := flock.New(lockPath, flock.SetPermissions(0600))
	ok, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("Claude settings are in use by another Skillshare operation: %s; try again", path)
	}
	return func() { _ = lock.Unlock() }, nil
}
