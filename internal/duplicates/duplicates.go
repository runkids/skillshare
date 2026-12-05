// Package duplicates finds skills installed more than once from the same
// source: one repository and path inside it. Each copy has its own
// folder and flat name, so a target exclude written for one copy misses the
// other, and both sync (#1201).
package duplicates

import (
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
)

// Copy is one installed copy of a skill.
type Copy struct {
	RelPath  string `json:"relPath"`
	FlatName string `json:"flatName"`
	// Folder is the source folder holding the copy, "" at the top level.
	Folder      string    `json:"folder,omitempty"`
	InstalledAt time.Time `json:"installedAt,omitzero"`
	// Branch is the branch the copy was installed from, "" for the default.
	Branch string `json:"branch,omitempty"`
}

// Set is one skill installed more than once from the same source.
type Set struct {
	// Repo is the repository without scheme or ".git", such as github.com/o/r.
	Repo    string `json:"repo"`
	RepoURL string `json:"repoUrl"`
	// Subdir is the skill's path in the repository, "." for its root.
	Subdir string `json:"subdir"`
	// Copies lists the copy to keep first: one inside a folder, then by path.
	Copies []Copy `json:"copies"`
	// Differ is true when the copies' files are not identical; only
	// MarkDiffer sets it.
	Differ bool `json:"differ"`
}

// key leaves out the branch: a copy installed from a web URL records the
// branch the URL names, one installed from the bare repository records none,
// and every copy syncs whichever branch it came from.
type key struct{ repo, subdir string }

type found struct {
	copy Copy
	url  string
}

// Find groups the enabled skills of discovered by the source their metadata
// entry records, looked up by the skill's exact relPath, and returns the
// sources with more than one copy, sorted by repository and path. Skills
// without a repository, in a tracked repository or disabled are not counted:
// a disabled copy no longer syncs, so disabling all but one resolves a set.
func Find(discovered []ssync.DiscoveredSkill, entry func(relPath string) *install.MetadataEntry) []Set {
	bySource := map[key][]found{}
	var order []key
	for _, d := range discovered {
		if d.Disabled || d.IsInRepo || d.Local {
			continue
		}
		e := entry(d.RelPath)
		if e == nil || e.Tracked || e.EffectiveKind() != "skill" {
			continue
		}
		repo := install.CloneURLKey(e.RepoURL)
		if repo == "" {
			continue
		}
		subdir := strings.Trim(e.Subdir, "/")
		if subdir == "" {
			subdir = "."
		}
		k := key{repo, subdir}
		if _, seen := bySource[k]; !seen {
			order = append(order, k)
		}
		folder := path.Dir(d.RelPath)
		if folder == "." {
			folder = ""
		}
		bySource[k] = append(bySource[k], found{
			copy: Copy{RelPath: d.RelPath, FlatName: d.FlatName, Folder: folder, InstalledAt: e.InstalledAt, Branch: e.Branch},
			url:  e.RepoURL,
		})
	}

	var sets []Set
	for _, k := range order {
		copies := bySource[k]
		if len(copies) < 2 {
			continue
		}
		slices.SortFunc(copies, func(a, b found) int {
			if (a.copy.Folder == "") != (b.copy.Folder == "") {
				if a.copy.Folder != "" {
					return -1
				}
				return 1
			}
			return strings.Compare(a.copy.RelPath, b.copy.RelPath)
		})
		s := Set{Repo: k.repo, RepoURL: copies[0].url, Subdir: k.subdir}
		for _, c := range copies {
			s.Copies = append(s.Copies, c.copy)
		}
		sets = append(sets, s)
	}
	slices.SortFunc(sets, func(a, b Set) int {
		return strings.Compare(a.Repo+"\x00"+a.Subdir, b.Repo+"\x00"+b.Subdir)
	})
	return sets
}

// MarkDiffer sets Differ on each set whose copies' files are not identical,
// reading the folders discovered names. It hashes every copy, so only callers
// that show the difference call it. follow resolves linked skill folders.
func MarkDiffer(sets []Set, discovered []ssync.DiscoveredSkill, follow *sourcewalk.Follow) {
	dirs := make(map[string]string, len(discovered))
	for _, d := range discovered {
		dirs[d.RelPath] = d.SourcePath
	}
	for i := range sets {
		sets[i].Differ = differ(sets[i].Copies, dirs, follow)
	}
}

// differ reports whether any copy's files differ from the first copy's. A copy
// that cannot be read counts as different, so the user compares before choosing.
func differ(copies []Copy, dirs map[string]string, follow *sourcewalk.Follow) bool {
	var first map[string]string
	for i, c := range copies {
		hashes, err := install.ComputeFileHashes(dirs[c.RelPath], follow)
		if err != nil {
			return true
		}
		if i == 0 {
			first = hashes
		} else if !maps.Equal(first, hashes) {
			return true
		}
	}
	return false
}
