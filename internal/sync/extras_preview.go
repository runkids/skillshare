package sync

import (
	"fmt"
	"os"
	"path/filepath"
)

// previewExtraParent allows missing directories that MkdirAll would create.
func previewExtraParent(tgtFile string) error {
	dir := filepath.Dir(tgtFile)
	for {
		info, err := os.Stat(dir)
		if err == nil {
			if !info.IsDir() {
				return fmt.Errorf("%s: not a directory", dir)
			}
			return nil
		}
		parent := filepath.Dir(dir)
		if !os.IsNotExist(err) || parent == dir {
			return err
		}
		dir = parent
	}
}
