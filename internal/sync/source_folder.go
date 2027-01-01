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

// SourceApartError returns the error that stops a sync from writing the target
// folder because the target is the source folder itself, or holds it where
// sync replaces the whole folder (wholeFolder). It changes nothing.
func SourceApartError(targetPath, sourcePath string, wholeFolder bool) error {
	return checkSourceApart(targetPath, sourcePath, wholeFolder)
}

// checkSourceApart refuses a target folder that is the source folder itself,
// where replacing an entry deletes the only copy. With wholeFolder, sync puts a
// link where the folder is, so neither may hold any part of the other either.
// It compares real folders: the config check sees only the paths as written,
// and only in a project. Replacing a target that is a link leaves its folder,
// so that is refused only when the source goes through the link. Symlink mode
// can leave such a link as it is.
func checkSourceApart(targetPath, sourcePath string, wholeFolder bool) error {
	info, err := os.Lstat(targetPath)
	if err != nil {
		return nil // nothing to lose; the sync reports any other error itself
	}
	if utils.IsLinkMode(targetPath, info.Mode()) {
		if !wholeFolder && goesThrough(sourcePath, targetPath) {
			return sameFolderError(targetPath, sourcePath)
		}
		return nil
	}
	if _, err := os.Stat(sourcePath); err != nil {
		return nil
	}
	if utils.SameDir(targetPath, sourcePath) {
		return sameFolderError(targetPath, sourcePath)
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

func sameFolderError(targetPath, sourcePath string) error {
	return fmt.Errorf("target folder %s is the same folder as the source %s: %s", targetPath, sourcePath, apartAdvice)
}

// goesThrough reports whether path is link, or a chain of links that leads
// through it, so that removing link cuts path off from its files.
func goesThrough(path, link string) bool {
	linkInfo, err := os.Lstat(link)
	if err != nil {
		return false
	}
	return utils.GoesThrough(path, linkInfo)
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

// Cache source ancestors once per prune. A target child can be a bind mount
// of a source directory even when their parents have different identities.
type targetSourceIndex struct {
	ancestors  []os.FileInfo
	all        []DiscoveredSkill
	incomplete bool
}

func newTargetSourceIndex(skills []DiscoveredSkill) *targetSourceIndex {
	idx := &targetSourceIndex{all: skills}
	seen := make(map[string]bool)
	for _, skill := range skills {
		for path := sourcewalk.Canonical(skill.SourcePath); !seen[path]; path = filepath.Dir(path) {
			seen[path] = true
			info, err := os.Stat(path)
			if err != nil {
				idx.incomplete = true
				continue
			}
			if info.IsDir() {
				// Windows loads the file ID lazily. Capture it while the
				// original path still names this directory.
				if !os.SameFile(info, info) {
					idx.incomplete = true
					continue
				}
				idx.ancestors = append(idx.ancestors, info)
			}
		}
	}
	return idx
}

func (idx *targetSourceIndex) holds(entryPath string) bool {
	info, err := os.Lstat(entryPath)
	if err == nil && info.IsDir() && !utils.IsLinkMode(entryPath, info.Mode()) {
		for _, ancestor := range idx.ancestors {
			if os.SameFile(info, ancestor) {
				return true
			}
		}
		if !idx.incomplete {
			return false
		}
	}
	for _, skill := range idx.all {
		if HoldsSource(entryPath, skill.SourcePath) {
			return true
		}
	}
	return false
}
