package main

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

type updateTarget struct {
	name   string                 // relative path from source dir (display name)
	path   string                 // absolute path on disk
	isRepo bool                   // true for tracked repos (_-prefixed git repos)
	meta   *install.MetadataEntry // cached metadata; nil for tracked repos
	alone  bool                   // not updated from the fetch its repository's other skills share
}

// folderInstallChanged says why replacing the folder install at dir, which
// holds skills but is none itself, would undo what was done in it since: a
// skill added or taken out, a Git repository, or a link to another folder. It
// returns "" when nothing was, and advice on what to do otherwise.
func folderInstallChanged(rel, dir string, entry *install.MetadataEntry, follow *sourcewalk.Follow) (reason, advice string) {
	again := fmt.Sprintf("'skillshare update %s' replaces it with a fresh copy", rel)
	if len(entry.FileHashes) == 0 {
		return "its install record does not list its files", again
	}
	moveOut := fmt.Sprintf("move that out of %s first to update the folder", rel)
	installed, err := install.ComputeFileHashes(dir, follow)
	if err != nil {
		return fmt.Sprintf("it cannot be read: %v", err), ""
	}
	if skill := skillOnlyIn(installed, entry.FileHashes); skill != "" {
		return fmt.Sprintf("it contains %s, which it was not installed with", path.Join(rel, skill)), moveOut
	}
	if skill := skillOnlyIn(entry.FileHashes, installed); skill != "" {
		return fmt.Sprintf("%s was taken out of it", path.Join(rel, skill)), again + ", that skill included"
	}
	added, err := addedRepoOrLink(utils.ResolveSymlink(dir), entry.FileHashes)
	if err != nil {
		return fmt.Sprintf("it cannot be read: %v", err), ""
	}
	if added == "." {
		return "it is a Git repository", again
	}
	if added != "" {
		return fmt.Sprintf("it contains %s, a Git repository or a link to a folder", path.Join(rel, added)), moveOut
	}
	return "", ""
}

// addedRepoOrLink returns the first folder below dir that is a Git repository
// or a link and was added after the install, whose files are in recorded. An
// install copies no .git folder, only the .git file of a worktree or submodule,
// and copies linked folders as real ones.
func addedRepoOrLink(dir string, recorded map[string]string) (added string, err error) {
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Name() == ".git" && recorded[rel] == "" {
			added = path.Dir(rel)
		} else if !d.IsDir() && !d.Type().IsRegular() {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				added = rel
			}
		}
		if added != "" {
			return filepath.SkipAll
		}
		return nil
	})
	return added, err
}

// skillOnlyIn returns the folder of the first skill whose SKILL.md is in files
// but not in others, both keyed by slash path as install records are.
func skillOnlyIn(files, others map[string]string) string {
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		if _, ok := others[rel]; !ok && path.Base(rel) == "SKILL.md" {
			return path.Dir(rel)
		}
	}
	return ""
}

// nestedInstalls maps each folder that holds a separate install to why it
// cannot be updated, which would replace it whole.
func nestedInstalls(root string, store *install.MetadataStore, walk sourcewalk.Options) map[string]*install.NestedSkillError {
	installs := make(map[string]*install.MetadataEntry)
	repos, _ := install.GetTrackedRepos(root, walk)
	for _, rel := range repos {
		installs[rel] = &install.MetadataEntry{Tracked: true}
	}
	for _, key := range store.List() {
		rel := install.KeyToRelPath(key, store.Get(key))
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && info.IsDir() {
			installs[rel] = store.Get(key)
		}
	}
	nested := make(map[string]*install.NestedSkillError)
	for _, rel := range slices.Sorted(maps.Keys(installs)) {
		for dir := path.Dir(rel); dir != "." && dir != "/" && nested[dir] == nil; dir = path.Dir(dir) {
			nested[dir] = &install.NestedSkillError{Parent: dir, Child: rel, Bundle: installs[rel].Bundle, Tracked: installs[rel].Tracked}
		}
	}
	return nested
}

type refusedFolders []updateJSONItem

// addTo counts the folders in the result of the only item that was updated.
// That path prints no summary, so in text mode one is added for them.
func (folders refusedFolders) addTo(result *updateResult, err error, opts *updateOptions) {
	result.skipped += len(folders)
	result.items = append(result.items, folders...)
	if len(folders) > 0 && err == nil && !opts.jsonOutput && !opts.dryRun {
		ui.UpdateSummary(ui.UpdateStats{Updated: result.updated, Skipped: result.skipped, Pruned: result.pruned, SecurityFailed: result.securityFailed})
	}
}

// updateTargetForDir picks what --all updates at dir: a tracked repo, or a
// recorded install as one item. A folder it must not replace is noted in
// folders, with the returned warning, so that the skills in it are still found.
func (folders *refusedFolders) updateTargetForDir(root, dir string, store *install.MetadataStore, nested map[string]*install.NestedSkillError, follow *sourcewalk.Follow) (updateTarget, bool, string) {
	rel, _ := filepath.Rel(root, dir)
	if install.IsTrackedCheckout(dir) {
		return updateTarget{name: rel, path: dir, isRepo: true}, true, ""
	}
	entry := store.GetExact(rel)
	if entry == nil || entry.Source == "" || entry.Bundle != "" {
		return updateTarget{}, false, ""
	}
	_, statErr := os.Stat(filepath.Join(dir, "SKILL.md"))
	isFolder := statErr != nil
	if isFolder && (entry.Tracked || entry.FileHashes["SKILL.md"] != "") {
		// The record is of a missing repo, which is reported as one, or of a
		// skill that is gone from this folder.
		return updateTarget{}, false, ""
	}
	slashRel := filepath.ToSlash(rel)
	var reason, advice string
	if held := nested[slashRel]; held != nil {
		reason = held.Error()
	} else if isFolder {
		reason, advice = folderInstallChanged(slashRel, dir, entry, follow)
	}
	if reason == "" {
		return updateTarget{name: rel, path: dir, meta: entry}, true, ""
	}
	*folders = append(*folders, updateJSONItem{Name: rel, Type: "skill", Status: "skipped", Error: reason})
	warning := fmt.Sprintf("%s was not updated: %s", slashRel, reason)
	if advice != "" {
		warning += "; " + advice
	}
	return updateTarget{}, false, warning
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
	store     *install.MetadataStore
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
	u.store, _ = install.LoadMetadata(u.sourceDir)
	u.named = make(map[string][]string, len(u.skills))
	for _, s := range u.skills {
		u.named[s] = append(u.named[s], s)
		if base := filepath.Base(s); base != s {
			u.named[base] = append(u.named[base], s)
		}
	}
}

// skillTarget carries the skill's install record: without it an update cannot
// tell that the skill was edited and overwrites the edits. The shared fetch
// installs a copy, so a Git checkout, which is pulled, and a folder deleted by
// hand, which stays deleted, are updated alone.
func (u *updatableItems) skillTarget(rel string) updateTarget {
	path := filepath.Join(u.sourceDir, rel)
	_, statErr := os.Stat(path)
	return updateTarget{
		name:  rel,
		path:  path,
		meta:  u.store.GetByPath(filepath.ToSlash(rel)),
		alone: statErr != nil || install.IsGitRepo(path),
	}
}

// byBasename searches nested skills and tracked repos by their directory
// basename. Returns an error when zero or multiple matches found.
func (u *updatableItems) byBasename(name string) (updateTarget, error) {
	u.load()
	name = path.Clean(filepath.ToSlash(name)) // "team/" names the same item as "team"
	var matches []updateTarget

	for _, r := range install.MatchTrackedRepos(u.repos, name) {
		matches = append(matches, updateTarget{name: r, path: filepath.Join(u.sourceDir, r), isRepo: true})
	}
	for _, s := range u.named[name] {
		matches = append(matches, u.skillTarget(s))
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
		lines = append(lines, fmt.Sprintf("  - %s", m.name))
	}
	lines = append(lines, "Please specify the full path")
	return updateTarget{}, fmt.Errorf("%s", strings.Join(lines, "\n"))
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
			matches = append(matches, u.skillTarget(s))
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
	store, err := install.LoadMetadata(resolvedSourceDir)
	if err != nil {
		return nil, err
	}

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
	if entry := store.GetByPath(name); entry != nil && entry.Source != "" {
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
