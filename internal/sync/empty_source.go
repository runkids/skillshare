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
//
// A nil finder keeps nothing: a sync with --force, and a removal on purpose.
type EmptySources struct {
	targetPath, source string
	noun, force        string            // what an entry is, and how to remove it, for Warnings
	origins            map[string]string // copy → the source path it came from, relative to source
	kept               map[string]int    // empty folder → entries kept for it
}

// NewEmptySources returns a finder for the skills folder at targetPath.
func NewEmptySources(targetPath, source string, manifest *Manifest) *EmptySources {
	return newEmptySources(targetPath, source, "skill", "sync with --force", manifest)
}

// NewEmptyAgentSources returns a finder for the agents folder at targetPath.
func NewEmptyAgentSources(targetPath, source string) *EmptySources {
	manifest, _ := ReadManifest(targetPath) // without one, names tell where copies came from
	return newEmptySources(targetPath, source, "agent", "sync agents with --force", manifest)
}

// NewEmptyExtraSources returns a finder for the target folder of an extra. A
// flattened copy does not say which subfolder it came from, so only an extra
// whose whole source is empty keeps those.
func NewEmptyExtraSources(targetPath, source string) *EmptySources {
	return newEmptySources(targetPath, source, "file", "sync extras with --force", nil)
}

func newEmptySources(targetPath, source, noun, force string, manifest *Manifest) *EmptySources {
	e := &EmptySources{targetPath: targetPath, source: source, noun: noun, force: force, kept: map[string]int{}}
	if manifest != nil {
		e.origins = manifest.Origins
	}
	return e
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
		remedy := "delete that folder too, or " + e.force
		if utils.PathsEqual(folder, filepath.Clean(e.source)) || utils.IsSymlinkOrJunction(folder) {
			remedy = e.force + " to remove them here too"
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
		if err != nil {
			return ""
		}
		// Agents and extras may share a folder with another extra, whose links
		// their sync would prune too once those are broken.
		if e.noun == "skill" && !linksIntoSource(path, absSource) {
			return ""
		}
		return utils.EmptyFolderAt(dest)
	}
	// A copy made before the manifest recorded origins has only its name.
	origin := e.origins[name]
	if origin == "" {
		origin = strings.ReplaceAll(name, "__", "/")
	}
	return utils.EmptyFolderAt(filepath.Join(e.source, filepath.FromSlash(origin)))
}
