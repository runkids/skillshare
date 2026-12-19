package sync

import (
	"fmt"
	"os"
	"path/filepath"

	"skillshare/internal/utils"
)

// CheckAgentDirectory refuses a tracked setup destination that is itself a
// directory link. Per-file agent extras follow that link when they publish a
// file, which would make a tracked setup write into the linked source tree.
// A missing destination is safe because sync will create it as a directory.
func CheckAgentDirectory(path string) error {
	path = filepath.Clean(path)
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("cannot inspect agent destination %s: %w", path, err)
	}
	if utils.IsLinkMode(path, info.Mode()) {
		return fmt.Errorf("agent destination %s is a directory link; disable agent-mode symlink before tracked setup", path)
	}
	if !info.IsDir() {
		return fmt.Errorf("agent destination %s is not a directory", path)
	}
	return nil
}

// A tracked update can add a filename after approval. Check every
// destination before merge can replace a link owned by another source.
func checkAgentFiles(targetPath, absSrc string, files []string, copies *copyTracker) error {
	for _, rel := range files {
		path := filepath.Join(targetPath, rel)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if utils.IsLinkMode(path, info.Mode()) {
			if dest, err := os.Readlink(path); err == nil && filepath.Clean(resolveReadlink(dest, path)) == filepath.Join(absSrc, rel) {
				continue
			}
		} else if info.Mode().IsRegular() && copies != nil && copies.owns(rel) {
			continue
		}
		return fmt.Errorf("agent destination %s is not owned by this setup", path)
	}
	return nil
}
