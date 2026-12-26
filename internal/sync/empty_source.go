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
	shared             map[string]int    // the same for links that lead outside source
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
	e := &EmptySources{targetPath: targetPath, source: source, noun: noun, force: force, kept: map[string]int{}, shared: map[string]int{}}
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
	folder, own := e.folder(name)
	if folder == "" {
		return false
	}
	if own {
		e.kept[folder]++
	} else {
		e.shared[folder]++
	}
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
	for folder, n := range e.shared {
		// The folder is not this source: another extra, the agents or the user
		// owns it, so nothing here says to delete it.
		noun, them := "links", "them"
		if n == 1 {
			noun, them = "link", "it"
		}
		warnings = append(warnings, fmt.Sprintf("kept %d %s to %s, which is empty: if its drive is not connected, connect it; otherwise %s to remove %s", n, noun, folder, e.force, them))
	}
	slices.Sort(warnings)
	return warnings
}

// folder is the empty folder that the entry name leads to, or "", and whether
// the entry came from source.
func (e *EmptySources) folder(name string) (folder string, own bool) {
	absSource, err := filepath.Abs(e.source)
	if e.source == "" || err != nil {
		return "", false
	}
	path := filepath.Join(e.targetPath, name)
	if utils.IsSymlinkOrJunction(path) {
		dest, err := utils.ResolveLinkTarget(path)
		if err != nil {
			return "", false
		}
		own := linksIntoSource(path, absSource)
		// Agents and extras may share a folder with another extra, whose links
		// their sync would prune too once those are broken. It leaves the hidden
		// ones alone.
		if !own && (e.noun == "skill" || strings.HasPrefix(filepath.Base(name), ".")) {
			return "", false
		}
		return utils.EmptyFolderAt(dest), own
	}
	// A copy of an extra keeps its path; the name of a skill or agent copied
	// before the manifest recorded origins stands for one.
	origin := e.origins[name]
	if e.noun == "file" {
		origin = name
	} else if origin == "" {
		origin = strings.ReplaceAll(name, "__", "/")
	}
	return utils.EmptyFolderAt(filepath.Join(e.source, filepath.FromSlash(origin))), true
}
