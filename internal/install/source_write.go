package install

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
)

// backupName is the hidden sibling an installed skill at rel is kept under
// while it is replaced. ".old." keeps it apart from the
// ".skillshare-<name>.<time>" temp that sourcefs.MoveIn creates beside it; a
// coarse clock (Windows) made both names equal, and the failed move then
// deleted the backup.
func backupName(rel string) string {
	return filepath.Join(filepath.Dir(rel), ".skillshare-"+filepath.Base(rel)+".old."+strconv.FormatInt(time.Now().UnixNano(), 36))
}

// setAsideInSource renames destPath, below the skills source sourceDir, to a
// hidden sibling so a reinstall over it can be undone. restore puts it back in
// place of whatever the failed install left; discard deletes it.
func setAsideInSource(sourceDir, destPath string, follow *sourcewalk.Follow) (restore, discard func() error, err error) {
	src, err := sourcefs.Open(sourceDir, follow)
	if err != nil {
		return nil, nil, err
	}
	rel, err := src.Rel(destPath)
	if err != nil {
		src.Close()
		return nil, nil, err
	}
	backup := backupName(rel)
	if err := src.Rename(rel, backup); err != nil {
		src.Close()
		return nil, nil, err
	}
	restore = func() error {
		defer src.Close()
		if err := src.RemoveAll(rel); err != nil {
			return err
		}
		return src.Rename(backup, rel)
	}
	discard = func() error {
		defer src.Close()
		return src.RemoveAll(backup)
	}
	return restore, discard, nil
}

// SwapStagedIntoSource replaces destPath, below the skills source sourceDir,
// with the staged directory. The rename crosses the source's edge, so the
// in-source side is checked through the handle first. Only a cross-device
// rename falls back to a copy, and that copy also goes through the handle;
// every other failure, a refused link included, is returned as is. The old
// skill is kept under a sibling name until replacement succeeds and restored
// if copying or moving fails.
func SwapStagedIntoSource(sourceDir, staged, destPath string, follow *sourcewalk.Follow) error {
	src, err := sourcefs.Open(sourceDir, follow)
	if err != nil {
		return err
	}
	defer src.Close()
	rel, err := src.Rel(destPath)
	if err != nil {
		return err
	}
	if err := src.CheckNoLink(rel); err != nil {
		return err
	}
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return err
	}
	backup := ""
	if _, err := src.Lstat(rel); err == nil {
		backup = backupName(rel)
		if err := src.Rename(rel, backup); err != nil {
			return fmt.Errorf("failed to preserve existing skill: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	moveErr := src.MoveIn(staged, rel)
	if sourcefs.IsCrossDevice(moveErr) {
		moveErr = src.CopyIn(staged, rel)
	}
	if moveErr != nil {
		if err := src.RemoveAll(rel); err != nil {
			return fmt.Errorf("failed to move updated skill: %w; cleanup failed: %v", moveErr, err)
		}
		if backup != "" {
			if err := src.Rename(backup, rel); err != nil {
				return fmt.Errorf("failed to move updated skill: %w; restore failed: %v", moveErr, err)
			}
		}
		return fmt.Errorf("failed to move updated skill: %w", moveErr)
	}
	if backup != "" {
		if err := keepInstalledBelow(src, store, rel, backup); err != nil {
			return fmt.Errorf("failed to restore nested skills from %s: %w", backup, err)
		}
		return src.RemoveAll(backup)
	}
	return nil
}

func keepInstalledBelow(src *sourcefs.Root, store *MetadataStore, rel, backup string) error {
	parent := filepath.ToSlash(rel)
	var children []string
	for _, key := range store.KeysUnder(parent) {
		child := filepath.ToSlash(KeyToRelPath(key, store.Get(key)))
		if child != parent {
			children = append(children, strings.TrimPrefix(child, parent+"/"))
		}
	}
	// A parent carries its descendants with it. Legacy keys may sort differently from paths.
	slices.Sort(children)
	for _, child := range children {
		old := filepath.Join(backup, filepath.FromSlash(child))
		info, err := src.Lstat(old)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			continue
		}
		dest := filepath.Join(rel, filepath.FromSlash(child))
		if err := src.RemoveAll(dest); err != nil {
			return err
		}
		if err := src.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := src.Rename(old, dest); err != nil {
			return err
		}
	}
	return nil
}
