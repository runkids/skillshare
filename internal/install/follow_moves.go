package install

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"skillshare/internal/gitenv"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

// FollowTeamMoves moves the installed skills that a teammate moved in the project
// config to their new paths, with the user's edits and the install records
// (#1735). It returns the old path of each by its new one, for
// InstallOptions.Moved, and what the user should know about the moves. An
// interrupt returns what moved before it. A dry run only reports the moves.
//
// A skill moves when nothing is at its declared path and one installed copy from
// the same source is no longer declared. What is not certain stays in place, and
// InstallFromConfig installs the declared path as usual.
//
// Call it before config.TrackProjectLock, which pins each skill that appears
// after it to the commit of the copy: that can be older than the teammate's pin.
func FollowTeamMoves(ctx InstallContext, dryRun bool) (moved map[string]string, warnings []string, err error) {
	sourcePath := ctx.SourcePath()
	root, err := sourcefs.Open(sourcePath) // without a follow policy, so it refuses links
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	store, err := LoadMetadata(sourcePath)
	if err != nil {
		return nil, nil, err
	}
	teamIgnore, _ := os.ReadFile(filepath.Join(sourcePath, ".skillignore")) // often there is none
	m := &teamMoves{
		root: root, store: store,
		ignore: skillignore.ReadMatcher(root.Dir()), teamIgnore: skillignore.Compile(skillignore.FileLines(string(teamIgnore))),
		declared: map[string]SkillEntryDTO{}, moved: map[string]string{}, failed: map[string]bool{},
		committed: CommittedBelow(root.Dir()),
	}
	for _, skill := range ctx.ConfigSkills() {
		m.declared[skill.FullName()] = skill
	}

	// Between the move and the save, a folder has no record at its path.
	var stop configStop
	if !dryRun {
		stop.hold()
		defer stop.unhold()
	}
	// One move can free the path of another, so look again after each round.
	for again := true; again && !stop.halted; {
		again = false
		missing, left := m.candidates()
		for _, to := range missing {
			from := closest(left, to, func(name string) bool { return m.sameSource(name, to) })
			if from == "" || closest(missing, from, func(name string) bool { return m.sameSource(from, name) }) != to || !m.canMove(from, to) {
				continue
			}
			if !dryRun {
				if err := m.rename(from, to); err != nil {
					m.warn("Could not move %s to %s: %v", from, to, err)
					m.failed[to] = true
					continue
				}
			}
			before := maps.Clone(m.moved)
			m.record(from, to)
			again = true
			if dryRun {
				continue
			}
			if err := store.Save(sourcePath); err != nil {
				_ = m.rename(to, from) // the saved records still name the old path
				m.moved = before
				stop.saveErr = err
			}
			if stop.halt() {
				break
			}
		}
	}
	m.checkIgnored(dryRun)
	// Have Git ignore the new paths here: when the install stops early, the next
	// run finds nothing left to move.
	var ignoreErr error
	if !dryRun && len(m.moved) > 0 {
		ignoreErr = ctx.PostInstallSkills(slices.Sorted(maps.Keys(m.moved)))
	}
	stop.unhold()
	return m.moved, m.warnings, errors.Join(stop.err(), ignoreErr)
}

type teamMoves struct {
	root       *sourcefs.Root
	store      *MetadataStore
	ignore     *skillignore.Matcher
	teamIgnore *skillignore.Matcher // without .skillignore.local
	declared   map[string]SkillEntryDTO
	warnings   []string
	moved      map[string]string // new path -> old path; a dry run has not moved them
	failed     map[string]bool   // new paths that could not be moved to
	committed  func(name string) bool
}

// candidates lists the declared paths with nothing there, in a fixed order, and
// the installed skills that are no longer declared there. Tracked repos never fit:
// MatchesDeclaration refuses them.
func (m *teamMoves) candidates() (missing, left []string) {
	for name, skill := range m.declared {
		_, bare := skill.EffectiveParts()
		if !m.failed[name] && !m.onDisk(name) && m.store.GetExact(name) == nil && validate.SkillName(bare) == nil {
			missing = append(missing, name)
		}
	}
	for _, key := range m.store.List() {
		entry := m.store.Get(key)
		name := filepath.ToSlash(KeyToRelPath(key, entry))
		if entry.Source == "" || entry.Bundle != "" {
			continue
		}
		// Another skill can be declared at its path by now.
		if skill, ok := m.declared[name]; ok && entry.MatchesDeclaration(skill) {
			continue
		}
		if m.onDisk(name) {
			left = append(left, name)
		}
	}
	slices.Sort(missing)
	return missing, left
}

// onDisk reports whether something is at name, or would be after a dry run. A file
// where a folder above name must be counts too.
func (m *teamMoves) onDisk(name string) bool {
	if _, ok := m.moved[name]; ok {
		return true
	}
	for _, from := range m.moved {
		if from == name {
			return false
		}
	}
	if _, err := m.root.Lstat(filepath.FromSlash(name)); !os.IsNotExist(err) {
		return true
	}
	// Windows reports a path below a file as missing as well.
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if info, err := m.root.Lstat(filepath.FromSlash(dir)); err == nil {
			return info.Mode().IsRegular()
		}
	}
	return false
}

func (m *teamMoves) sameSource(installed, declared string) bool {
	entry := m.store.GetExact(installed) // nil once it has moved in this round
	return entry != nil && entry.MatchesDeclaration(m.declared[declared])
}

// closest returns the only name that fits, or the only one of those with the
// base name of like, or "".
func closest(names []string, like string, fits func(string) bool) string {
	var found, sameBase []string
	for _, name := range names {
		if !fits(name) {
			continue
		}
		found = append(found, name)
		if path.Base(name) == path.Base(like) {
			sameBase = append(sameBase, name)
		}
	}
	switch {
	case len(found) == 1:
		return found[0]
	case len(sameBase) == 1:
		return sameBase[0]
	}
	return ""
}

// canMove reports whether the folder at from can go to to, and takes nothing
// along that has to stay.
func (m *teamMoves) canMove(from, to string) bool {
	for name := range m.declared {
		// A skill below from is declared there, which can be to itself. One above
		// to is not installed yet, and would find its folder taken.
		if strings.HasPrefix(name, from+"/") || strings.HasPrefix(to, name+"/") && !m.onDisk(name) {
			return false
		}
	}
	if CheckGroup(m.root.Dir(), path.Dir(to), nil) != nil {
		return false
	}
	if m.root.CheckNoLink(filepath.FromSlash(from)) != nil || m.root.CheckNoLink(filepath.FromSlash(to)) != nil {
		return false
	}
	// Installed skills are ignored, so a pull writes over them without asking: a
	// committed file is the team's, not part of the skill.
	return !m.committed(from)
}

// CommittedBelow returns a function that reports whether Git tracks a file
// below name, a slash path in dir. Git is asked on the first call.
func CommittedBelow(dir string) func(name string) bool {
	files := sync.OnceValue(func() []string {
		// It fails outside a repository, where nothing is committed.
		out, _ := gitenv.Command("-C", dir, "ls-files", "-z").Output()
		return strings.Split(string(out), "\x00")
	})
	return func(name string) bool {
		return slices.ContainsFunc(files(), func(file string) bool { return strings.HasPrefix(file, name+"/") })
	}
}

func (m *teamMoves) rename(from, to string) error {
	if err := m.root.MkdirAll(filepath.FromSlash(path.Dir(to)), 0o755); err != nil {
		return err
	}
	return m.root.Rename(filepath.FromSlash(from), filepath.FromSlash(to))
}

// record re-keys the records of from and of the skills below it.
func (m *teamMoves) record(from, to string) {
	for _, key := range m.store.KeysUnder(from) {
		old := filepath.ToSlash(KeyToRelPath(key, m.store.Get(key)))
		dest := to + strings.TrimPrefix(old, from)
		if first, ok := m.moved[old]; ok { // moved twice, the first time below its parent
			delete(m.moved, old)
			old = first
		}
		m.moved[dest] = old
	}
	m.store.MovePath(from, to)
}

// checkIgnored warns about each skill, with a record or not, that the moves enable
// or disable. The team's .skillignore came with the config, and says what the team
// wants at the new path; .skillignore.local did not.
func (m *teamMoves) checkIgnored(dryRun bool) {
	if !m.ignore.HasRules() {
		return
	}
	at := map[string]string{} // where each moved folder is now -> its new path
	for to, from := range m.moved {
		if dryRun {
			at[from] = to
		} else {
			at[to] = to
		}
	}
	for _, base := range slices.Sorted(maps.Keys(at)) {
		to := at[base]
		dir := utils.ResolveSymlink(filepath.Join(m.root.Dir(), filepath.FromSlash(base)))
		_ = sourcewalk.WalkDir(dir, sourcewalk.Options{}, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			below := filepath.ToSlash(strings.TrimPrefix(file, dir))
			if _, ok := at[base+below]; ok && below != "" {
				return fs.SkipDir // it has its own turn
			}
			if d.Name() != "SKILL.md" {
				return nil
			}
			below = path.Dir(below)
			was, now := path.Join(m.moved[to], below), path.Join(to, below)
			if m.ignore.Match(was, true) == m.ignore.Match(now, true) {
				return nil
			}
			if !m.ignore.Match(now, true) {
				m.warn("%s becomes enabled by the .skillignore rules", now)
			} else if !m.teamIgnore.Match(now, true) {
				m.warn("%s becomes disabled by the .skillignore rules", now)
			}
			return nil
		})
	}
}

func (m *teamMoves) warn(format string, args ...any) {
	m.warnings = append(m.warnings, fmt.Sprintf(format, args...))
}
