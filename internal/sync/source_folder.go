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
	for range 40 { // links can form a loop
		path = filepath.Clean(path) // Lstat follows a link that ends in a slash
		info, err := os.Lstat(path)
		if err != nil {
			return false
		}
		if os.SameFile(info, linkInfo) {
			return true
		}
		if !utils.IsLinkMode(path, info.Mode()) {
			return false
		}
		if path, err = utils.ResolveLinkTarget(path); err != nil {
			return false
		}
	}
	return false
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
	dirInfo, _ := os.Stat(dir)
	for {
		if sameDirWithInfo(dir, dirInfo, path) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

// sameDirWithInfo matches utils.SameDir while avoiding repeated os.Stat(dir)
// and filepath.EvalSymlinks calls when both paths exist as distinct entries.
func sameDirWithInfo(dir string, dirInfo os.FileInfo, path string) bool {
	if dirInfo != nil {
		if pathInfo, err := os.Stat(path); err == nil {
			return os.SameFile(dirInfo, pathInfo)
		}
	}
	return utils.SameDir(dir, path)
}

type targetMatch struct {
	inTarget bool
	isTarget bool
	child    string
}

// targetSourceIndex pre-filters source skills that lie inside one target
// directory so pruning many orphan copies does not walk every source skill for
// every removed copy.
type targetSourceIndex struct {
	inTarget []string          // canonical direct children of targetPath holding a source skill
	all      []DiscoveredSkill // fallback for non-direct entry names
}

func newTargetSourceIndex(targetPath string, skills []DiscoveredSkill) *targetSourceIndex {
	idx := &targetSourceIndex{all: skills}
	if len(skills) == 0 {
		return idx
	}

	targetInfo, _ := os.Stat(targetPath)
	dirCanon := make(map[string]string)
	canonicalDir := func(dir string) string {
		if c, ok := dirCanon[dir]; ok {
			return c
		}
		c := sourcewalk.Canonical(dir)
		dirCanon[dir] = c
		return c
	}

	matchCache := make(map[string]targetMatch)
	var match func(string) targetMatch
	match = func(p string) targetMatch {
		if m, ok := matchCache[p]; ok {
			return m
		}
		if sameDirWithInfo(targetPath, targetInfo, p) {
			m := targetMatch{inTarget: true, isTarget: true}
			matchCache[p] = m
			return m
		}
		parent := filepath.Dir(p)
		if parent == p {
			matchCache[p] = targetMatch{}
			return targetMatch{}
		}
		pm := match(parent)
		if !pm.inTarget {
			matchCache[p] = targetMatch{}
			return targetMatch{}
		}
		child := pm.child
		if pm.isTarget {
			child = p
		}
		m := targetMatch{inTarget: true, child: child}
		matchCache[p] = m
		return m
	}

	seen := make(map[string]struct{})
	record := func(child string) {
		if child == "" {
			return
		}
		if _, ok := seen[child]; ok {
			return
		}
		seen[child] = struct{}{}
		idx.inTarget = append(idx.inTarget, child)
	}

	for _, s := range skills {
		srcPath := filepath.Clean(s.SourcePath)
		if !filepath.IsAbs(srcPath) {
			if abs, err := filepath.Abs(srcPath); err == nil {
				srcPath = abs
			}
		}
		linfo, err := os.Lstat(srcPath)
		if err == nil && !utils.IsLinkMode(srcPath, linfo.Mode()) {
			parent := canonicalDir(filepath.Dir(srcPath))
			pm := match(parent)
			if !pm.inTarget {
				continue
			}
			if pm.isTarget {
				record(filepath.Join(parent, filepath.Base(srcPath)))
			} else {
				record(pm.child)
			}
			continue
		}
		if m := match(sourcewalk.Canonical(srcPath)); m.inTarget {
			record(m.child)
		}
	}

	return idx
}

func (idx *targetSourceIndex) holds(entryName, entryPath string) bool {
	if isDirectEntryName(entryName) {
		for _, src := range idx.inTarget {
			if HoldsSource(entryPath, src) {
				return true
			}
		}
		return false
	}
	for _, s := range idx.all {
		if HoldsSource(entryPath, s.SourcePath) {
			return true
		}
	}
	return false
}

func isDirectEntryName(name string) bool {
	return filepath.IsLocal(name) && !strings.ContainsAny(name, `/\`)
}
