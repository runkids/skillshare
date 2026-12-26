package install

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcefs"
	"skillshare/internal/ui"
	"skillshare/internal/validate"
)

// FollowTeamMoves moves the installed skills that a teammate moved in the project
// config to their new paths, with the user's edits and the install records
// (#1735). It returns the old path of each by its new one, for
// InstallOptions.Moved. A dry run only reports them.
//
// A skill moves when nothing is at its declared path and one installed copy from
// the same source is no longer declared. What is not certain stays in place, and
// InstallFromConfig installs the declared path as usual.
//
// Call it before config.TrackProjectLock: a copy can be behind the teammate's
// pin, and a skill that appears during a tracked command takes its pin along.
func FollowTeamMoves(ctx InstallContext, dryRun bool) (map[string]string, error) {
	sourcePath := ctx.SourcePath()
	root, err := sourcefs.Open(sourcePath) // without a follow policy, so it refuses links
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	store, err := LoadMetadata(sourcePath)
	if err != nil {
		return nil, err
	}
	m := &teamMoves{root: root, store: store, declared: map[string]SkillEntryDTO{}, moved: map[string]string{}, failed: map[string]bool{}}
	for _, skill := range ctx.ConfigSkills() {
		m.declared[skill.FullName()] = skill
	}

	// One move can free the path of another, so look again after each round.
	for again := true; again; {
		again = false
		missing, left := m.candidates()
		for _, to := range missing {
			from := closest(left, to, func(name string) bool { return m.sameSource(name, to) })
			if from == "" || closest(missing, from, func(name string) bool { return m.sameSource(from, name) }) != to || !m.canMove(from, to) {
				continue
			}
			if !dryRun {
				if err := m.rename(from, to); err != nil {
					ui.Warning("Could not move %s to %s: %v", from, to, err)
					m.failed[to] = true
					continue
				}
			}
			m.record(from, to)
			again = true
			if dryRun {
				continue
			}
			if err := store.Save(sourcePath); err != nil {
				_ = m.rename(to, from) // the saved records still name the old path
				return nil, fmt.Errorf("failed to save install records: %w", err)
			}
		}
	}
	return m.moved, nil
}

type teamMoves struct {
	root      *sourcefs.Root
	store     *MetadataStore
	declared  map[string]SkillEntryDTO
	moved     map[string]string // new path -> old path; a dry run has not moved them
	failed    map[string]bool   // new paths that could not be moved to
	committed []string          // files below the source that Git tracks, once read
	readGit   bool
}

// candidates lists the declared paths with nothing there, a parent before what
// is below it, and the installed skills that are no longer declared there.
func (m *teamMoves) candidates() (missing, left []string) {
	for name, skill := range m.declared {
		_, bare := skill.EffectiveParts()
		if !skill.Tracked && !m.failed[name] && !m.onDisk(name) && m.store.GetExact(name) == nil && validate.SkillName(bare) == nil {
			missing = append(missing, name)
		}
	}
	for _, key := range m.store.List() {
		entry := m.store.Get(key)
		name := filepath.ToSlash(KeyToRelPath(key, entry))
		if entry.Source == "" || entry.Tracked || entry.Bundle != "" || entry.Kind == MetadataKindAgent {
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

// onDisk reports whether something is at name, or would be after a dry run.
func (m *teamMoves) onDisk(name string) bool {
	if _, ok := m.moved[name]; ok {
		return true
	}
	for _, from := range m.moved {
		if from == name {
			return false
		}
	}
	_, err := m.root.Lstat(filepath.FromSlash(name))
	return !os.IsNotExist(err)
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
	if m.onDisk(to) || strings.HasPrefix(to, from+"/") {
		return false
	}
	for name := range m.declared {
		// A skill below from is declared there. One above to is not installed yet,
		// and would find its folder taken.
		if strings.HasPrefix(name, from+"/") || strings.HasPrefix(to, name+"/") && !m.onDisk(name) {
			return false
		}
	}
	if _, ok := TrackedAncestor(m.root.Dir(), to, nil); ok {
		return false
	}
	if m.root.CheckNoLink(filepath.FromSlash(from)) != nil || m.root.CheckNoLink(filepath.FromSlash(to)) != nil {
		return false
	}
	return !m.holdsCommitted(from)
}

// holdsCommitted reports whether Git tracks a file below name. Installed skills
// are ignored, so a pull writes over them without asking: such a file is the
// team's, not part of the skill.
func (m *teamMoves) holdsCommitted(name string) bool {
	if !m.readGit {
		m.readGit = true
		// It fails outside a repository, where nothing is committed.
		out, _ := gitenv.Command("-C", m.root.Dir(), "ls-files", "-z").Output()
		m.committed = strings.Split(string(out), "\x00")
	}
	return slices.ContainsFunc(m.committed, func(file string) bool { return strings.HasPrefix(file, name+"/") })
}

func (m *teamMoves) rename(from, to string) error {
	if err := m.root.MkdirAll(filepath.FromSlash(path.Dir(to)), 0o755); err != nil {
		return err
	}
	return m.root.Rename(filepath.FromSlash(from), filepath.FromSlash(to))
}

// record re-keys the records of from and of the skills below it.
func (m *teamMoves) record(from, to string) {
	// The team's .skillignore came with the config; .skillignore.local did not.
	if rules := skillignore.ReadMatcher(m.root.Dir()); rules.Match(from, true) && !rules.Match(to, true) {
		ui.Warning("%s becomes enabled by the .skillignore rules", to)
	}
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
