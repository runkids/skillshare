package main

import (
	"fmt"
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

// explicitRootName cleans a typed name and reports whether it was written as
// ./name: the item at the top of the source, never a namesake inside a folder.
func explicitRootName(input string) (string, bool) {
	slash := filepath.ToSlash(input)
	name := path.Clean(slash)
	return name, strings.HasPrefix(slash, "./") && name != "." && !strings.Contains(name, "/")
}

// reposFor leaves out the tracked repos that input cannot mean. For ./name only
// name and _name at the top of the source remain, and a folder called name
// comes before the repo _name.
func reposFor(sourceDir, input string, repos []string) []string {
	name, atRoot := explicitRootName(input)
	if !atRoot {
		return repos
	}
	var kept []string
	for _, r := range repos {
		if r == name || (r == "_"+name && !isDir(filepath.Join(sourceDir, name))) {
			kept = append(kept, r)
		}
	}
	return kept
}

// suggestedName is how a suggested command names the item at the source-relative
// path name: ./name when plain name would also match an item in a folder.
func suggestedName(sourceDir, name string, follow *sourcewalk.Follow) string {
	if !strings.Contains(name, "/") && len(newUpdatableItems(sourceDir, sourcewalk.Options{Follow: follow}).withName(name)) > 1 {
		return "./" + name
	}
	return name
}

type refusedFolders []updateJSONItem

// addTo counts the folders in the result of the only item that was updated.
// That path prints no summary, so one is added for them; --json silences it.
func (folders refusedFolders) addTo(result *updateResult, err error, opts *updateOptions) {
	result.skipped += len(folders)
	result.items = append(result.items, folders...)
	if len(folders) > 0 && err == nil && !opts.dryRun {
		ui.UpdateSummary(ui.UpdateStats{Updated: result.updated, Skipped: result.skipped, Pruned: result.pruned, SecurityFailed: result.securityFailed})
	}
}

// updateTargetForDir picks what --all updates at dir: a tracked repo, or a
// recorded install as one item. A folder it must not replace is noted in
// folders, with the returned warning, so that the skills in it are still found.
func (folders *refusedFolders) updateTargetForDir(root, dir string, store *install.MetadataStore, nested map[string]*install.NestedSkillError, follow *sourcewalk.Follow, parseOpts install.ParseOptions) (updateTarget, bool, string) {
	rel, _ := filepath.Rel(root, dir)
	if install.IsTrackedCheckout(dir) || recordedRepo(store, filepath.ToSlash(rel), dir) {
		return updateTarget{name: filepath.ToSlash(rel), path: dir, isRepo: true}, true, ""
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
		from := "" // a repository's folder is compared again once it is fetched
		if source, err := install.RecordedSource(entry, parseOpts); err == nil && source.Type == install.SourceTypeLocalPath {
			from = source.Path
		}
		reason, advice = install.FolderInstallChanged(slashRel, dir, from, entry, follow, hintFlag)
	}
	if reason == "" {
		return updateTarget{name: rel, path: dir, meta: entry}, true, ""
	}
	item, warning := keptFolder(rel, &install.FolderKeptError{Reason: reason, Advice: advice})
	*folders = append(*folders, item)
	return updateTarget{}, false, warning
}

// keptFolder is the result item and the warning for a folder install that --all
// left as it is.
func keptFolder(name string, err *install.FolderKeptError) (updateJSONItem, string) {
	return updateJSONItem{Name: name, Type: "skill", Status: "skipped", Error: err.Reason},
		fmt.Sprintf("%s was not updated: %v", filepath.ToSlash(name), err)
}

func recordedRepo(store *install.MetadataStore, rel, dir string) bool {
	entry := store.GetExact(rel)
	return entry != nil && entry.Source != "" && entry.Tracked && install.CanRestoreGit(dir)
}

// updatableItems is a source's tracked repos and updatable skills. They are
// read on first use, then once for all the names a command resolves.
type updatableItems struct {
	sourceDir string
	walks     []sourcewalk.Options
	loaded    bool
	missing   []string
	repos     []string
	skills    []string
	named     map[string][]string // skills by path and by folder name, in order
	store     *install.MetadataStore
}

func newUpdatableItems(sourceDir string, walks ...sourcewalk.Options) *updatableItems {
	return &updatableItems{sourceDir: sourceDir, walks: walks, store: install.LoadMetadataOrNew(sourceDir)}
}

func (u *updatableItems) load() {
	if u.loaded {
		return
	}
	u.loaded = true
	u.repos, _ = updatableRepos(u.sourceDir, u.walks...)
	u.missing = install.DeclarationsWithoutCheckout(u.sourceDir, u.store)
	u.skills = filterOutRepos(u.store.UpdatableSkills(u.sourceDir), u.repos)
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

// withName lists the tracked repos and skills called exactly name, by path or
// by folder name. ./name matches only at the top of the source.
func (u *updatableItems) withName(input string) []updateTarget {
	u.load()
	name, atRoot := explicitRootName(input) // "team/" names the same item as "team"
	var matches []updateTarget
	for _, r := range install.MatchTrackedRepos(reposFor(u.sourceDir, input, u.repos), name) {
		matches = append(matches, updateTarget{name: r, path: filepath.Join(u.sourceDir, r), isRepo: true})
	}
	for _, s := range u.named[name] {
		if atRoot && s != name {
			continue
		}
		matches = append(matches, u.skillTarget(s))
	}
	return matches
}

// byBasename searches nested skills and tracked repos by their directory
// basename. Returns an error when zero or multiple matches found.
func (u *updatableItems) byBasename(input string) (updateTarget, error) {
	// An exact followed link wins over aliases such as _dev for dev,
	// matching the project update resolver.
	if len(u.walks) > 0 {
		if rel, dir := findFollowedCheckout(u.sourceDir, input, u.walks[0].Follow); dir != "" {
			return updateTarget{name: rel, path: dir, isRepo: true}, nil
		}
	}
	name, _ := explicitRootName(input)
	matches := u.withName(input)
	missing, exact, missingErr := install.MatchTrackedDeclaration(reposFor(u.sourceDir, input, u.missing), name)
	if exact {
		return updateTarget{name: missing, path: filepath.Join(u.sourceDir, missing), isRepo: true}, nil
	}
	if len(matches) == 0 {
		if missingErr != nil {
			return updateTarget{}, missingErr
		}
		if missing != "" {
			return updateTarget{name: missing, path: filepath.Join(u.sourceDir, missing), isRepo: true}, nil
		}
		return updateTarget{}, fmt.Errorf("'%s' not found as tracked repo or skill with metadata", name)
	}
	if len(matches) == 1 {
		return matches[0], nil
	}

	// Ambiguous: list all matches
	lines := []string{fmt.Sprintf("'%s' matches multiple items:", name)}
	for _, m := range matches {
		if !strings.Contains(m.name, "/") {
			m.name = "./" + m.name // the plain name is the one just refused
		}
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

	for _, r := range slices.Concat(u.repos, u.missing) {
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
	store, err := install.LoadMetadata(sourceDir)
	if err != nil {
		return nil, err
	}
	return resolveGroupWithStore(group, sourceDir, store, walks...)
}

func resolveGroupWithStore(group, sourceDir string, store *install.MetadataStore, walks ...sourcewalk.Options) ([]updateTarget, error) {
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

	var matches []updateTarget
	if walkErr := filepath.Walk(walkRoot, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if path == walkRoot || !fi.IsDir() {
			return nil
		}
		if fi.Name() == ".git" || sourcewalk.SkipSkillDir(walkRoot, path, fi) {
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
		if install.IsTrackedCheckout(path) || recordedRepo(store, filepath.ToSlash(rel), logicalPath) {
			matches = append(matches, updateTarget{name: filepath.ToSlash(rel), path: logicalPath, isRepo: true})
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
// for other skills). Returns false for tracked repos, followed linked checkouts,
// skills with metadata, and directories that are themselves a skill (have SKILL.md).
func isGroupDir(name, sourceDir string, store *install.MetadataStore, follow ...*sourcewalk.Follow) bool {
	name, _ = explicitRootName(name)
	path := filepath.Join(sourceDir, name)
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	// Not a tracked repo or followed linked checkout
	if install.IsTrackedCheckout(path) || recordedRepo(store, name, path) {
		return false
	}
	if len(follow) > 0 {
		if _, repoPath := findFollowedCheckout(sourceDir, name, follow[0]); repoPath != "" {
			return false
		}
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
