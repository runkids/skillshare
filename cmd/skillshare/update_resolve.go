package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

type updateTarget struct {
	name   string                 // relative path from source dir (display name)
	path   string                 // absolute path on disk
	isRepo bool                   // true for tracked repos (_-prefixed git repos)
	meta   *install.MetadataEntry // cached metadata; nil for tracked repos
}

// An explicit root path must never fall back to a nested basename.
func explicitRootName(input string) (string, bool) {
	slash := filepath.ToSlash(input)
	name := path.Clean(slash)
	return name, strings.HasPrefix(slash, "./") && name != "." && !strings.Contains(name, "/")
}

// An explicit root directory takes precedence over the _repo shorthand.
func matchesRootRepo(sourceDir, name, repo string) bool {
	return repo == name || (repo == "_"+name && !isDir(filepath.Join(sourceDir, name)))
}

type ambiguousBasenameError struct{ error }

func suggestedCommandName(sourceDir, name string, follow *sourcewalk.Follow) string {
	if !strings.Contains(name, "/") {
		_, err := newUpdatableItems(sourceDir, sourcewalk.Options{Follow: follow}).byBasename(name)
		if _, ambiguous := err.(ambiguousBasenameError); ambiguous {
			return "./" + name
		}
	}
	return name
}

// updatableItems is a source's tracked repos and updatable skills. They are
// read on first use, then once for all the names a command resolves.
type updatableItems struct {
	sourceDir string
	walks     []sourcewalk.Options
	loaded    bool
	repos     []string
	skills    []string
	named     map[string][]string // skills by path and by folder name, in order
}

func newUpdatableItems(sourceDir string, walks ...sourcewalk.Options) *updatableItems {
	return &updatableItems{sourceDir: sourceDir, walks: walks}
}

func (u *updatableItems) load() {
	if u.loaded {
		return
	}
	u.loaded = true
	u.repos, _ = install.GetTrackedRepos(u.sourceDir, u.walks...)
	u.skills, _ = install.GetUpdatableSkills(u.sourceDir)
	u.named = make(map[string][]string, len(u.skills))
	for _, s := range u.skills {
		u.named[s] = append(u.named[s], s)
		if base := filepath.Base(s); base != s {
			u.named[base] = append(u.named[base], s)
		}
	}
}

// byBasename searches nested skills and tracked repos by their directory
// basename. Returns an error when zero or multiple matches found.
func (u *updatableItems) byBasename(name string) (updateTarget, error) {
	u.load()
	name, rootOnly := explicitRootName(name) // "team/" names the same item as "team"
	var matches []updateTarget

	for _, r := range install.MatchTrackedRepos(u.repos, name) {
		if rootOnly && !matchesRootRepo(u.sourceDir, name, r) {
			continue
		}
		matches = append(matches, updateTarget{name: r, path: filepath.Join(u.sourceDir, r), isRepo: true})
	}
	for _, s := range u.named[name] {
		if rootOnly && s != name {
			continue
		}
		matches = append(matches, updateTarget{name: s, path: filepath.Join(u.sourceDir, s), isRepo: false})
	}

	if len(matches) == 0 {
		return updateTarget{}, fmt.Errorf("'%s' not found as tracked repo or skill with metadata", name)
	}
	if len(matches) == 1 {
		return matches[0], nil
	}

	// Ambiguous: list all matches
	lines := []string{fmt.Sprintf("'%s' matches multiple items:", name)}
	for _, m := range matches {
		if !strings.Contains(m.name, "/") {
			m.name = "./" + m.name
		}
		lines = append(lines, fmt.Sprintf("  - %s", m.name))
	}
	lines = append(lines, "Please specify the full path")
	return updateTarget{}, ambiguousBasenameError{fmt.Errorf("%s", strings.Join(lines, "\n"))}
}

// byGlob searches tracked repos and updatable skills whose basenames match the
// given glob pattern (e.g. "core-*", "_team-?"). Returns all matches sorted by
// name.
func (u *updatableItems) byGlob(pattern string) []updateTarget {
	u.load()
	var matches []updateTarget

	for _, r := range u.repos {
		if matchGlob(pattern, filepath.Base(r)) {
			matches = append(matches, updateTarget{name: r, path: filepath.Join(u.sourceDir, r), isRepo: true})
		}
	}
	for _, s := range u.skills {
		if matchGlob(pattern, filepath.Base(s)) {
			matches = append(matches, updateTarget{name: s, path: filepath.Join(u.sourceDir, s), isRepo: false})
		}
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].name < matches[j].name })
	return matches
}

// resolveGroupUpdatable finds all updatable items (tracked repos or skills with
// metadata) under a group directory. Local skills without metadata are skipped.
func resolveGroupUpdatable(group, sourceDir string, walks ...sourcewalk.Options) ([]updateTarget, error) {
	group = strings.TrimSuffix(group, "/")
	groupPath := filepath.Join(sourceDir, group)

	info, err := os.Stat(groupPath)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("group '%s' not found in source", group)
	}

	walkRoot, logicalRoot, err := resolveGroupWalk(groupPath, sourceDir, walks)
	if err != nil {
		return nil, fmt.Errorf("group '%s' resolves outside source directory", group)
	}
	resolvedSourceDir := utils.ResolveSymlink(sourceDir)

	// Load store once before walk (not per iteration)
	store, _ := install.LoadMetadata(resolvedSourceDir)

	var matches []updateTarget
	if walkErr := filepath.Walk(walkRoot, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if path == walkRoot || !fi.IsDir() {
			return nil
		}
		if fi.Name() == ".git" || sourcewalk.SkipStagingDir(walkRoot, path, fi) {
			return filepath.SkipDir
		}

		tail, err := filepath.Rel(walkRoot, path)
		if err != nil {
			return err
		}
		logicalPath := filepath.Join(logicalRoot, tail)

		rel, relErr := filepath.Rel(resolvedSourceDir, logicalPath)
		if relErr != nil || rel == "." || strings.HasPrefix(rel, "..") {
			return nil
		}

		// Tracked repo (_-prefixed checkout)
		if install.IsTrackedCheckout(path) {
			matches = append(matches, updateTarget{name: rel, path: logicalPath, isRepo: true})
			return filepath.SkipDir
		}

		// Skill with metadata (centralized store)
		// Unpacked plugin bundle skills are updated through their bundle.
		if entry := store.GetByPath(rel); entry != nil && entry.Source != "" && entry.Bundle == "" {
			matches = append(matches, updateTarget{name: rel, path: logicalPath, isRepo: false, meta: entry})
			return filepath.SkipDir
		}

		return nil
	}); walkErr != nil {
		return nil, fmt.Errorf("failed to walk group '%s': %w", group, walkErr)
	}

	return matches, nil
}

// isGroupDir checks if a name corresponds to a group directory (a container
// for other skills). Returns false for tracked repos, skills with metadata,
// and directories that are themselves a skill (have SKILL.md).
func isGroupDir(name, sourceDir string, store *install.MetadataStore) bool {
	path := filepath.Join(sourceDir, name)
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	// Not a tracked repo
	if install.IsTrackedCheckout(path) {
		return false
	}
	// Not a skill with metadata
	if entry := store.Get(filepath.ToSlash(filepath.Clean(name))); entry != nil && entry.Source != "" {
		return false
	}
	// Not a skill directory (has SKILL.md)
	if _, statErr := os.Stat(filepath.Join(path, "SKILL.md")); statErr == nil {
		return false
	}
	return true
}

// resolveGroupWalk permits an external group only when the operation's policy
// validates that first-level source link. Nested group links retain the guard.
func resolveGroupWalk(groupPath, sourceDir string, walks []sourcewalk.Options) (physical, logical string, err error) {
	physical = utils.ResolveSymlink(groupPath)
	source := utils.ResolveSymlink(sourceDir)
	if len(walks) > 0 && utils.PathsEqual(utils.ResolveSymlink(filepath.Dir(groupPath)), source) {
		if resolved, ok := walks[0].Follow.Resolve(groupPath); ok {
			return resolved, filepath.Join(source, filepath.Base(groupPath)), nil
		}
	}
	if rel, relErr := filepath.Rel(source, physical); relErr != nil || strings.HasPrefix(rel, "..") {
		return "", "", fmt.Errorf("group resolves outside source directory")
	}
	return physical, physical, nil
}
