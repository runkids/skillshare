package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// EmptySources finds the orphans of one target that lead into a source folder
// with nothing in it. The mount point of a drive that is not connected looks
// like that, so sync keeps those entries unless it runs with --force. Prune,
// the diffs and doctor share it, so they cannot disagree.
//
// A nil finder keeps nothing: a sync with --force, and a removal on purpose.
type EmptySources struct {
	targetPath, source string
	noun               string                   // what an entry is, for Warnings
	origin             func(name string) string // the source path that a copy came from
	kept               map[string]int           // empty folder → entries kept for it
}

// NewEmptySources returns a finder for the skills folder at targetPath.
func NewEmptySources(targetPath, source string, manifest *Manifest) *EmptySources {
	return &EmptySources{targetPath: targetPath, source: source, noun: "skill", kept: map[string]int{}, origin: func(name string) string {
		// A copy made before the manifest recorded origins has only its name.
		origin := manifest.Origins[name]
		if origin == "" {
			origin = strings.ReplaceAll(name, "__", "/")
		}
		return filepath.Join(source, filepath.FromSlash(origin))
	}}
}

// NewEmptyAgentSources returns a finder for the agents folder at targetPath.
func NewEmptyAgentSources(targetPath, source string) *EmptySources {
	return &EmptySources{targetPath: targetPath, source: source, noun: "agent", kept: map[string]int{}, origin: func(name string) string {
		// The manifest records no origin, and a folder name can hold "__" too,
		// so follow the parts of the flat name down the folders that exist.
		dir, parts := source, strings.Split(name, "__")
		for start, end := 0, 1; end < len(parts); end++ {
			next := filepath.Join(dir, strings.Join(parts[start:end], "__"))
			if info, err := os.Stat(next); err == nil && info.IsDir() {
				dir, start = next, end
			}
		}
		return dir
	}}
}

// NewEmptyExtraSources returns a finder for the target folder of an extra. A
// flattened copy does not say which subfolder it came from, so only an extra
// whose whole source is empty keeps those.
func NewEmptyExtraSources(targetPath, source string) *EmptySources {
	return &EmptySources{targetPath: targetPath, source: source, noun: "file", kept: map[string]int{}, origin: func(name string) string {
		return filepath.Join(source, name)
	}}
}

// Keeps reports whether sync keeps the orphan name, and counts it for Warnings.
func (e *EmptySources) Keeps(name string) bool {
	if e == nil {
		return false
	}
	folder := e.folder(name)
	if folder == "" {
		return false
	}
	e.kept[folder]++
	return true
}

// Warnings returns one sentence per empty folder that entries were kept for.
func (e *EmptySources) Warnings() []string {
	if e == nil {
		return nil
	}
	var warnings []string
	for folder, n := range e.kept {
		noun := e.noun + "s"
		if n == 1 {
			noun = e.noun
		}
		remedy := "delete that folder too, or sync with --force"
		if utils.PathsEqual(folder, filepath.Clean(e.source)) || utils.IsSymlinkOrJunction(folder) {
			remedy = "sync with --force to remove them here too"
		}
		warnings = append(warnings, fmt.Sprintf("kept %d %s from %s, which is empty: if its drive is not connected, connect it and sync again; if you deleted the %ss on purpose, %s", n, noun, folder, e.noun, remedy))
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
	return utils.EmptyFolderAt(e.origin(name))
}
