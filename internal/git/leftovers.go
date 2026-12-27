package git

import (
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
)

// untrackedLeftovers lists, relative to the repo at dir, the staging folders an
// interrupted write left in the skills source that git neither tracks nor
// ignores. One already committed is not listed, so its changes and removal
// still count. One already ignored needs no exclusion, and git add fails on an
// exclude that names it.
func untrackedLeftovers(dir, skills string) []string {
	rel, err := filepath.Rel(sourcewalk.Canonical(dir), sourcewalk.Canonical(skills))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil
	}
	var found []string
	// Git records a link, not what it points at, so none is followed.
	for _, name := range sourcewalk.StagingDirs(skills, sourcewalk.Options{}) {
		path := filepath.Join(rel, name)
		if !IsTracked(dir, ":(literal)"+filepath.ToSlash(path)) && !IsIgnoredUntracked(dir, path) {
			found = append(found, path)
		}
	}
	return found
}

// SourcePathspec returns the arguments that keep leftover staging folders out
// of a `git status` or `git add -A` of the source repo at dir, or nil when
// there are none. A check for changes and the staging after it must both use
// it, or a leftover alone reads as a change that can never be committed. It is
// not for tracked repos, where skillshare stages nothing.
func SourcePathspec(dir, skills string) []string {
	leftovers := untrackedLeftovers(dir, skills)
	if len(leftovers) == 0 {
		return nil
	}
	spec := []string{"--", ":/"}
	for _, path := range leftovers {
		spec = append(spec, ":(exclude,literal)"+filepath.ToSlash(path))
	}
	return spec
}
