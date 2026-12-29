package sync

import (
	"fmt"
	"os"
	"path/filepath"

	"skillshare/internal/utils"
)

// previewExtraParent allows missing directories that MkdirAll would create.
func (result *ExtraResult) previewExtraParent(tgtFile string) error {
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
		// An earlier delivery may create the missing link destination.
		if utils.IsSymlinkOrJunction(dir) {
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s: parent link %s is currently broken; sync may fail", utils.FoldHomePath(tgtFile), utils.FoldHomePath(dir)))
			return nil
		}
		dir = parent
	}
}
