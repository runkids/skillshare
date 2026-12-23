package sync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

const apartAdvice = "sync could delete the only copy; use a different source or target folder"

// checkSourceApart refuses a target folder that is the source folder itself,
// where replacing an entry deletes the only copy. With wholeFolder, sync puts a
// link where the folder is, so neither may hold any part of the other either.
// It compares real folders: the config check sees only the paths as written,
// and only in a project. A target that is a link is not checked here: replacing
// the link leaves its folder, and HoldsSource covers entries written through it.
func checkSourceApart(targetPath, sourcePath string, wholeFolder bool) error {
	info, err := os.Lstat(targetPath)
	if err != nil || utils.IsLinkMode(targetPath, info.Mode()) {
		return nil // nothing to lose; the sync reports any other error itself
	}
	if _, err := os.Stat(sourcePath); err != nil {
		return nil
	}
	if utils.SameDir(targetPath, sourcePath) {
		return fmt.Errorf("target folder %s is the same folder as the source %s: %s", targetPath, sourcePath, apartAdvice)
	}
	if !wholeFolder {
		return nil
	}
	source := sourcewalk.Canonical(sourcePath)
	if holds(targetPath, source) || holds(source, sourcewalk.Canonical(targetPath)) {
		return fmt.Errorf("target folder %s overlaps the source %s: %s", targetPath, sourcePath, apartAdvice)
	}
	return filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrPermission) {
			return fs.SkipDir // sync leaves out what it cannot read
		}
		if err != nil {
			return fmt.Errorf("check source for links into %s: %w", targetPath, err)
		}
		if !utils.IsLinkMode(path, d.Type()) {
			return nil
		}
		if holds(targetPath, sourcewalk.Canonical(path)) {
			rel, _ := filepath.Rel(source, path)
			return fmt.Errorf("source entry %s links into the target folder %s, so linking that folder would delete what it points to; move the files into the source first", filepath.ToSlash(rel), targetPath)
		}
		return nil
	})
}

// HoldsSource reports whether the target entry is the source entry itself or a
// folder it lies in, so that replacing the target entry deletes the source.
func HoldsSource(targetEntry, sourceEntry string) bool {
	info, err := os.Lstat(targetEntry)
	if err != nil || utils.IsLinkMode(targetEntry, info.Mode()) {
		return false
	}
	source := sourcewalk.Canonical(sourceEntry)
	if info.IsDir() {
		return holds(targetEntry, source)
	}
	// A hard link is the same file under a second name, which can go.
	sourceInfo, err := os.Stat(source)
	return err == nil && os.SameFile(info, sourceInfo) &&
		strings.EqualFold(filepath.Base(targetEntry), filepath.Base(source)) &&
		utils.SameDir(filepath.Dir(targetEntry), filepath.Dir(source))
}

// holds reports whether path, spelled without links, is dir or below it. It
// compares folder identity, so a different case on a case-insensitive volume matches.
func holds(dir, path string) bool {
	for {
		if utils.SameDir(dir, path) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}
