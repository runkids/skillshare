package utils

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// EmptyFolderAt returns path, or the nearest folder above it that exists, when
// that folder is empty; "" when it is not. The mount point of a drive that is
// not connected is such a folder.
func EmptyFolderAt(path string) string {
	for {
		entries, err := os.ReadDir(path)
		if err == nil && len(entries) == 0 {
			return path
		}
		parent := filepath.Dir(path)
		if !errors.Is(err, fs.ErrNotExist) || parent == path {
			return ""
		}
		path = parent
	}
}
