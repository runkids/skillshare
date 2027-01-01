package sync

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// Rows the diffs show for the source folders whose entries sync keeps.
const (
	EmptySourceRow      = "(empty source folder)"
	UnreadableSourceRow = "(unreadable source folder)"
	MissingSourceRow    = "(missing source folder)"
)

// EmptySources finds the orphans of one target that lead into a source folder
// with nothing in it, or one that cannot be read. The mount point of a drive
// that is not connected looks like the first, so sync keeps those entries unless
// it runs with --force. It keeps the second even then, as it does for a source
// link that is unavailable: what the folder holds is unknown, not deleted.
// Prune, the diffs and doctor share it, so they cannot disagree.
//
// A nil finder keeps nothing: a removal on purpose.
type EmptySources struct {
	targetPath, source string
	noun, remedy       string            // what an entry is, and how to remove it, for Warnings
	origins            map[string]string // copy → the source path it came from, relative to source
	kept               map[string]int    // empty folder → entries kept for it
	shared             map[string]int    // the same for links that lead outside source
	unreadable         map[string]int    // folder that cannot be read → entries kept for it
	moved              map[string]int    // recorded folder that is gone → copies kept for it, see movedFrom
	force              bool              // the sync has --force: keep only for unreadable folders
}

// KeptSource is a source folder whose orphans sync keeps, as the diffs list it.
type KeptSource struct {
	Row     string // EmptySourceRow, UnreadableSourceRow or MissingSourceRow
	Warning string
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

func newEmptySources(targetPath, source, noun, remedy string, manifest *Manifest) *EmptySources {
	e := &EmptySources{targetPath: targetPath, source: source, noun: noun, remedy: remedy, kept: map[string]int{}, shared: map[string]int{}, unreadable: map[string]int{}, moved: map[string]int{}}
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
	folder, unreadable, own := e.folder(name)
	switch {
	case folder == "" || e.force && !unreadable:
		return false
	case unreadable:
		e.unreadable[folder]++
	case own:
		e.kept[folder]++
	default:
		e.shared[folder]++
	}
	return true
}

// keepsMoved reports whether sync keeps a copy whose recorded folder dir is
// gone, and counts it for Warnings. Nothing tells a project that moved from a
// target folder copied out of one that is gone, where it may be the only copy.
func (e *EmptySources) keepsMoved(dir string) bool {
	if !e.force {
		e.moved[dir]++
	}
	return !e.force
}

// Warnings returns one sentence per folder that entries were kept for.
func (e *EmptySources) Warnings() []string {
	var warnings []string
	for _, k := range e.KeptSources() {
		warnings = append(warnings, k.Warning)
	}
	return warnings
}

// KeptSources returns the folders that entries were kept for.
func (e *EmptySources) KeptSources() []KeptSource {
	if e == nil {
		return nil
	}
	var kept []KeptSource
	for folder, n := range e.kept {
		noun := e.noun + "s"
		if n == 1 {
			noun = e.noun
		}
		remedy := "delete that folder too, or " + e.remedy
		if utils.PathsEqual(folder, filepath.Clean(e.source)) || utils.IsSymlinkOrJunction(folder) {
			remedy = e.remedy + " to remove them here too"
		}
		kept = append(kept, KeptSource{EmptySourceRow, fmt.Sprintf("kept %d %s from %s, which is empty: if its drive is not connected, connect it and sync again; if you deleted the %ss on purpose, %s", n, noun, folder, e.noun, remedy)})
	}
	for folder, n := range e.shared {
		// The folder is not this source: another extra, the agents or the user
		// owns it, so nothing here says to delete it.
		noun, them := "links", "them"
		if n == 1 {
			noun, them = "link", "it"
		}
		kept = append(kept, KeptSource{EmptySourceRow, fmt.Sprintf("kept %d %s to %s, which is empty: if its drive is not connected, connect it; otherwise %s to remove %s", n, noun, folder, e.remedy, them)})
	}
	for folder, n := range e.unreadable {
		noun := e.noun + "s"
		if n == 1 {
			noun = e.noun
		}
		kept = append(kept, KeptSource{UnreadableSourceRow, fmt.Sprintf("kept %d %s from %s, which cannot be read: check its permissions and its drive", n, noun, folder)})
	}
	for folder, n := range e.moved {
		noun, them := e.noun+"s", "them"
		if n == 1 {
			noun, them = e.noun, "it"
		}
		kept = append(kept, KeptSource{MissingSourceRow, fmt.Sprintf("kept %d %s from %s, which no longer exists: if this project was moved from there, %s to remove %s; otherwise this may be the only copy", n, noun, folder, e.remedy, them)})
	}
	slices.SortFunc(kept, func(a, b KeptSource) int { return strings.Compare(a.Warning, b.Warning) })
	return kept
}

// folder is the empty or unreadable folder that the entry name leads to, or "",
// and whether the entry came from source.
func (e *EmptySources) folder(name string) (folder string, unreadable, own bool) {
	absSource, err := filepath.Abs(e.source)
	if e.source == "" || err != nil {
		return "", false, false
	}
	path := filepath.Join(e.targetPath, name)
	if utils.IsSymlinkOrJunction(path) {
		dest, err := utils.ResolveLinkTarget(path)
		if err != nil {
			return "", false, false
		}
		own := linksIntoSource(path, absSource)
		// Agents and extras may share a folder with another extra, whose links
		// their sync would prune too once those are broken. It leaves the hidden
		// ones alone.
		if !own && (e.noun == "skill" || strings.HasPrefix(filepath.Base(name), ".")) {
			return "", false, false
		}
		folder, unreadable := keptFolderAt(dest)
		return folder, unreadable, own
	}
	// A copy of an extra keeps its path; the name of a skill or agent copied
	// before the manifest recorded origins stands for one.
	origin := e.origins[name]
	if e.noun == "file" {
		origin = name
	} else if origin == "" {
		origin = strings.ReplaceAll(name, "__", "/")
	}
	folder, unreadable = keptFolderAt(filepath.Join(e.source, filepath.FromSlash(origin)))
	return folder, unreadable, true
}

// NoSkillsWarning says why a sync of source found no skills.
func NoSkillsWarning(source string) string {
	if folder := utils.UnreadableFolderAt(source); folder != "" {
		return "source directory cannot be read: " + folder
	}
	return "source directory is empty (0 skills)"
}

// keptFolderAt returns the folder at or above path that is empty or cannot be
// read, or "".
func keptFolderAt(path string) (folder string, unreadable bool) {
	if folder := utils.UnreadableFolderAt(path); folder != "" {
		return folder, true
	}
	return utils.EmptyFolderAt(path), false
}
