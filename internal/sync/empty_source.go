package sync

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// EmptySources finds the orphans of one target that lead into a source folder
// with nothing in it. The mount point of a drive that is not connected looks
// like that, so sync keeps those entries unless it runs with --force. Prune,
// the diffs and doctor share it, so they cannot disagree.
type EmptySources struct {
	targetPath, source string
	manifest           *Manifest
	kept               map[string]int // empty folder → entries kept for it
}

// NewEmptySources returns a finder for the target folder at targetPath.
func NewEmptySources(targetPath, source string, manifest *Manifest) *EmptySources {
	return &EmptySources{targetPath: targetPath, source: source, manifest: manifest, kept: map[string]int{}}
}

// Keeps reports whether sync keeps the orphan name, and counts it for Warnings.
func (e *EmptySources) Keeps(name string) bool {
	folder := e.folder(name)
	if folder == "" {
		return false
	}
	e.kept[folder]++
	return true
}

// Warnings returns one sentence per empty folder that entries were kept for.
func (e *EmptySources) Warnings() []string {
	var warnings []string
	for folder, n := range e.kept {
		noun := "skills"
		if n == 1 {
			noun = "skill"
		}
		remedy := "delete that folder too, or sync with --force"
		if utils.PathsEqual(folder, filepath.Clean(e.source)) || utils.IsSymlinkOrJunction(folder) {
			remedy = "sync with --force to remove them here too"
		}
		warnings = append(warnings, fmt.Sprintf("kept %d %s from %s, which is empty: if its drive is not connected, connect it and sync again; if you deleted the skills on purpose, %s", n, noun, folder, remedy))
	}
	slices.Sort(warnings)
	return warnings
}

func (e *EmptySources) folder(name string) string {
	absSource, err := filepath.Abs(e.source)
	if e.source == "" || err != nil {
		return ""
	}
	path := filepath.Join(e.targetPath, name)
	if utils.IsSymlinkOrJunction(path) {
		dest, err := utils.ResolveLinkTarget(path)
		if err != nil || !linksIntoSource(path, absSource) {
			return ""
		}
		return utils.EmptyFolderAt(dest)
	}
	// A copy. One made before the manifest recorded origins has only its name.
	origin := e.manifest.Origins[name]
	if origin == "" {
		origin = strings.ReplaceAll(name, "__", "/")
	}
	return utils.EmptyFolderAt(filepath.Join(absSource, filepath.FromSlash(origin)))
}
