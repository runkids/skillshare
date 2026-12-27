package git

import (
	"path/filepath"
	"strings"

	"skillshare/internal/gitenv"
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

// untrackedOverrides lists, relative to dir, the personal override files in its
// repo that git neither tracks nor ignores: committed, they would apply on every
// machine. They get no .gitignore rule, because a merge replaces an ignored file
// without asking when another machine did commit one.
func untrackedOverrides(dir string) []string {
	return listOverrides(dir, "--others", "--exclude-standard")
}

func listOverrides(dir string, which ...string) []string {
	args := append([]string{"ls-files", "-z"}, which...)
	cmd := gitenv.Command(append(args, "--", ":(top,glob)**/.skillignore.local", ":(top,glob)**/.agentignore.local")...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
}

// unlisted lists, relative to dir, what no change list shows: a commit leaves it
// out, and discarding changes must keep it.
func unlisted(dir, skills string) []string {
	return append(untrackedLeftovers(dir, skills), untrackedOverrides(dir)...)
}

// SourcePathspec returns the arguments that keep leftover staging folders and
// personal overrides out of a `git status` or `git add -A` of the source repo
// at dir, or nil when there are none. A check for changes and the staging after
// it must both use it, or such a file alone reads as a change that can never be
// committed. It is not for tracked repos, where skillshare stages nothing.
func SourcePathspec(dir, skills string) []string {
	excluded := unlisted(dir, skills)
	if len(excluded) == 0 {
		return nil
	}
	spec := []string{"--", ":/"}
	for _, path := range excluded {
		spec = append(spec, ":(exclude,literal)"+filepath.ToSlash(path))
	}
	return spec
}
