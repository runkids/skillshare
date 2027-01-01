package utils

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// EmptyFolderAt returns path, or the nearest folder above it that exists, when
// that folder is empty; "" when it is not. The mount point of a drive that is
// not connected is such a folder.
func EmptyFolderAt(path string) string {
	for {
		empty, err := isEmptyFolder(path)
		if err == nil && empty {
			return path
		}
		parent := filepath.Dir(path)
		if !errors.Is(err, fs.ErrNotExist) || parent == path {
			return ""
		}
		path = parent
	}
}

// isEmptyFolder reads only the first entry: prune asks for every orphan, and
// listing a large folder each time made it slow.
func isEmptyFolder(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false, err
	}
	dir, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer dir.Close()
	_, err = dir.ReadDir(1)
	if errors.Is(err, io.EOF) {
		return true, nil
	}
	return false, err
}

// UnreadableFolderAt returns path, or the highest folder above it, that exists
// but cannot be read or entered; "" when nothing there is in the way. What such
// a folder holds is unknown, so a file missing from a walk of it was not deleted.
func UnreadableFolderAt(path string) string {
	unreadable := ""
	for {
		info, err := os.Stat(path)
		if err == nil {
			if !info.IsDir() {
				return "" // a file took the folder's place
			}
			_, err := isEmptyFolder(path)
			if err == nil {
				// Without execute permission a folder lists but nothing in it opens.
				_, err = os.Stat(path + string(filepath.Separator) + ".")
			}
			if err != nil {
				return path
			}
			return unreadable
		}
		// A link that leads to itself holds nothing.
		if !errors.Is(err, fs.ErrNotExist) && !isLinkLoop(err) {
			unreadable = path
		}
		parent := filepath.Dir(path)
		if parent == path {
			return unreadable
		}
		path = parent
	}
}
