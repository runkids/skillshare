// Package sourcewalk owns traversal of the skills source. The source root is
// resolved; links inside the source are not followed, except first-level
// directory links when the operation's Options carry a Follow policy.
package sourcewalk

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"skillshare/internal/utils"
)

// TargetDotDirs is the set of hidden directory names (e.g. ".claude", ".cursor")
// that hold target-synced copies rather than source skills. Set by the CLI
// entrypoint from config data to avoid a circular import.
var TargetDotDirs map[string]bool

// SkipTargetDotDir reports whether a directory found while walking the source
// should be skipped as a target dotdir. Only dotdirs nested below the source
// root are skipped: a skill installed from a repo that ships its own
// .claude/skills/ must not surface those as nested skills. Dotdirs directly
// under the root (e.g. ".cursor/skills/*") stay visible because host-style
// paths there are used to infer the skill's targets. The root itself is never
// skipped, even when its name matches (e.g. a source named ".skillshare").
func SkipTargetDotDir(walkRoot, path string, info os.FileInfo) bool {
	if path == walkRoot || !info.IsDir() || !TargetDotDirs[info.Name()] {
		return false
	}
	return filepath.Dir(path) != walkRoot
}

// SkillAbove reports whether dir, or a folder above it up to top, holds
// SKILL.md.
func SkillAbove(dir, top string) bool {
	for {
		if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil {
			return true
		}
		if dir == top || filepath.Dir(dir) == dir {
			return false
		}
		dir = filepath.Dir(dir)
	}
}

// SkipSkillDependencies keeps npm packages inside a skill from becoming
// independent skills. An explicitly requested root is never skipped.
func SkipSkillDependencies(root, path string, info os.FileInfo) bool {
	return path != root && info.IsDir() && info.Name() == "node_modules" && SkillAbove(filepath.Dir(path), root)
}

// SkipSkillDir excludes temporary copies and dependencies from skill lookups.
// Audit still inspects both because a link can expose them.
func SkipSkillDir(root, path string, info os.FileInfo) bool {
	return SkipStagingDir(root, path, info) || SkipSkillDependencies(root, path, info)
}

// stagingName matches the folders skillshare keeps beside a skill while it
// replaces it: a clone, a staged copy or the previous version, each ending in
// a base-36 nanosecond stamp.
var stagingName = regexp.MustCompile(`^\.skillshare-(?:clone-|collect-|.+\.)[0-9a-z]{12}$`)

// IsStagingName reports whether name is one of skillshare's staging folders.
func IsStagingName(name string) bool { return stagingName.MatchString(name) }

// SkipStagingDir reports whether a directory found while looking for skills is
// a staging folder an interrupted write left behind, which is not a skill of
// its own. The root is never skipped. Audit does not use this, because a
// target linked to the whole source still reads these folders, and Walk and
// ReadDir do not apply it, because checks of downloaded content must see
// every folder.
func SkipStagingDir(walkRoot, path string, info os.FileInfo) bool {
	return path != walkRoot && info.IsDir() && IsStagingName(info.Name())
}

// StagingDirs lists the staging folders interrupted writes left in the source,
// relative to root. Nothing inside a tracked repo is listed: skillshare stages
// nothing there. Unreadable folders are skipped.
func StagingDirs(root string, opts Options) []string {
	base := utils.ResolveSymlink(root)
	var found []string
	_ = WalkDir(root, opts, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || path == base {
			return nil
		}
		if IsStagingName(d.Name()) {
			if rel, relErr := filepath.Rel(base, path); relErr == nil {
				found = append(found, rel)
			}
			return filepath.SkipDir
		}
		if d.Name() == ".git" {
			return filepath.SkipDir
		}
		if utils.IsTrackedRepoDir(d.Name()) {
			if _, statErr := os.Stat(filepath.Join(path, ".git")); statErr == nil {
				return filepath.SkipDir
			}
		}
		return nil
	})
	return found
}

var errSkillFound = errors.New("skill found")

// AgentsSkillsDir returns repoRoot/.agents/skills when the repository authors
// its skills there. .agents is usually a target copy of skills/, so it counts
// only when no SKILL.md exists elsewhere in the repository outside .git and
// the target dot dirs in dotDirs. Ignore rules are not applied: a repository
// whose authored skills are all ignored must not fall back to its copies.
// The repository root may be linked, but both fallback components must be real
// directories so the fallback cannot follow a nested link out of the repository.
func AgentsSkillsDir(repoRoot string, dotDirs map[string]bool) (string, bool) {
	if !dotDirs[".agents"] {
		return "", false
	}
	// Resolve only the intentionally allowed repository root, then inspect each
	// fallback component without following links.
	root := utils.ResolveSymlink(repoRoot)
	dir := root
	for _, component := range [...]string{".agents", "skills"} {
		dir = filepath.Join(dir, component)
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() || utils.IsLinkMode(dir, info.Mode()) {
			return "", false
		}
	}
	// Scan the resolved root: filepath.Walk does not descend into a root that
	// is a link, which would hide the authored skills of a linked repository.
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && path != root && (info.Name() == ".git" || dotDirs[info.Name()]) {
			return filepath.SkipDir
		}
		if !info.IsDir() && info.Name() == "SKILL.md" {
			return errSkillFound
		}
		return nil
	})
	if err != nil {
		return "", false
	}
	return filepath.Join(repoRoot, ".agents", "skills"), true
}

// Options is the operation's traversal policy. The zero value follows no links.
type Options struct {
	// Follow, when set, follows directory links directly under the source root.
	Follow *Follow
}

// Walk walks the resolved source root with filepath.Walk's callback, ordering,
// SkipDir, and error semantics. Callback paths use the resolved root as base.
// A followed link is reported under its own name as a directory and its
// target's contents are walked under that logical path.
func Walk(root string, opts Options, fn filepath.WalkFunc) error {
	resolved := utils.ResolveSymlink(root)
	f := opts.Follow
	if f == nil {
		return filepath.Walk(resolved, fn)
	}
	return filepath.Walk(resolved, func(path string, info os.FileInfo, err error) error {
		if err != nil || !utils.IsLinkMode(path, info.Mode()) || !f.firstLevel(path) {
			return fn(path, info, err)
		}
		target, dirInfo, ok := f.check(path)
		if !ok {
			return fn(path, info, err)
		}
		if err := fn(path, dirInfo, nil); err != nil {
			if err == filepath.SkipDir {
				return nil
			}
			return err
		}
		var stop error
		err = filepath.Walk(target, func(p string, i os.FileInfo, e error) error {
			f.recordWalkError(path, target, p, e)
			if p == target {
				if e == nil {
					return nil // already reported under the link's name
				}
				i = dirInfo
			}
			r := fn(path+p[len(target):], i, e)
			if r == filepath.SkipAll {
				stop = r
			}
			return r
		})
		if stop != nil {
			return stop
		}
		return err
	})
}

// WalkDir is Walk's fs.DirEntry counterpart, with filepath.WalkDir semantics.
func WalkDir(root string, opts Options, fn fs.WalkDirFunc) error {
	resolved := utils.ResolveSymlink(root)
	f := opts.Follow
	if f == nil {
		return filepath.WalkDir(resolved, fn)
	}
	return filepath.WalkDir(resolved, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !utils.IsLinkMode(path, d.Type()) || !f.firstLevel(path) {
			return fn(path, d, err)
		}
		target, dirInfo, ok := f.check(path)
		if !ok {
			return fn(path, d, err)
		}
		dirEntry := fs.FileInfoToDirEntry(dirInfo)
		if err := fn(path, dirEntry, nil); err != nil {
			if err == filepath.SkipDir {
				return nil
			}
			return err
		}
		var stop error
		err = filepath.WalkDir(target, func(p string, e fs.DirEntry, walkErr error) error {
			f.recordWalkError(path, target, p, walkErr)
			if p == target {
				if walkErr == nil {
					return nil // already reported under the link's name
				}
				e = dirEntry
			}
			r := fn(path+p[len(target):], e, walkErr)
			if r == filepath.SkipAll {
				stop = r
			}
			return r
		})
		if stop != nil {
			return stop
		}
		return err
	})
}

// ReadDir reads the resolved source root in filename order. Child links remain
// links, just as with os.ReadDir, unless opts follows them: a followed link is
// reported under its own name as a directory.
func ReadDir(root string, opts Options) ([]os.DirEntry, error) {
	resolved := utils.ResolveSymlink(root)
	entries, err := os.ReadDir(resolved)
	f := opts.Follow
	if f != nil {
		for i, entry := range entries {
			path := filepath.Join(resolved, entry.Name())
			if !utils.IsLinkMode(path, entry.Type()) || !f.firstLevel(path) {
				continue
			}
			if _, dirInfo, ok := f.check(path); ok {
				entries[i] = fs.FileInfoToDirEntry(dirInfo)
			}
		}
	}
	if resolved == root {
		return entries, err
	}
	// ReadDir already follows a root link. Preserve its logical error paths,
	// including errors from a later DirEntry.Info call, for existing callers.
	for i, entry := range entries {
		entries[i] = sourceEntry{DirEntry: entry, path: filepath.Join(root, entry.Name())}
	}
	return entries, readErrorPath(err, root)
}

type sourceEntry struct {
	os.DirEntry
	path string
}

func (e sourceEntry) Info() (os.FileInfo, error) {
	info, err := e.DirEntry.Info()
	return info, readErrorPath(err, e.path)
}

func readErrorPath(err error, path string) error {
	if pathErr, ok := err.(*os.PathError); ok {
		copy := *pathErr
		copy.Path = path
		return &copy
	}
	return err
}
