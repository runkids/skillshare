package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/uninstall"
	"skillshare/internal/utils"
)

// uninstallOptions holds parsed arguments for uninstall command
type uninstallOptions struct {
	skillNames []string           // positional args (0+)
	groups     []string           // --group/-G values (repeatable)
	kind       resourceKindFilter // set by positional filter (e.g. "uninstall agents")
	all        bool               // --all: remove all enabled skills from source
	force      bool
	dryRun     bool
	jsonOutput bool
}

// uninstallJSONOutput is the JSON representation for uninstall --json output.
type uninstallJSONOutput struct {
	Removed    []string `json:"removed"`
	RecordOnly []string `json:"record_only,omitempty"`
	Failed     []string `json:"failed"`
	Skipped    int      `json:"skipped"`
	DryRun     bool     `json:"dry_run"`
	Duration   string   `json:"duration"`
	Error      string   `json:"error,omitempty"`
}

// uninstallTarget holds resolved target information
type uninstallTarget struct {
	name          string
	path          string
	isTrackedRepo bool
	declaration   bool // only a record: nothing on disk is removed
	skillRecord   bool // the declaration is of a plain skill, not a tracked repo
	wholeFolder   bool // installed as one unit and selected by --group
}

type uninstallTypeSummary struct {
	skills          int
	groups          int
	trackedRepos    int
	groupSkillCount map[string]int // key: target.path
}

// parseUninstallArgs parses command line arguments
func parseUninstallArgs(args []string) (*uninstallOptions, bool, error) {
	opts := &uninstallOptions{}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--all":
			opts.all = true
		case arg == "--force" || arg == "-f":
			opts.force = true
		case arg == "--dry-run" || arg == "-n":
			opts.dryRun = true
		case arg == "--json":
			opts.jsonOutput = true
		case arg == "--group" || arg == "-G":
			i++
			if i >= len(args) {
				return nil, false, fmt.Errorf("--group requires a value")
			}
			opts.groups = append(opts.groups, args[i])
		case arg == "--help" || arg == "-h":
			return nil, true, nil // showHelp = true
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			opts.skillNames = append(opts.skillNames, arg)
		}
	}

	// --all mutual exclusion checks
	if opts.all {
		if len(opts.skillNames) > 0 {
			return nil, false, fmt.Errorf("--all cannot be used with skill names")
		}
		if len(opts.groups) > 0 {
			return nil, false, fmt.Errorf("--all cannot be used with --group")
		}
		return opts, false, nil
	}

	if len(opts.skillNames) == 0 && len(opts.groups) == 0 {
		return nil, true, fmt.Errorf("skill name or --group is required")
	}

	return opts, false, nil
}

// normalizeUninstallName converts OS-native separators to the slash-separated
// logical names used by metadata and trash entries.
func normalizeUninstallName(name string) string {
	return normalizeUninstallNameForSeparator(name, os.PathSeparator)
}

func normalizeUninstallNameForSeparator(name string, separator uint8) string {
	if separator == '/' {
		return name
	}
	return strings.ReplaceAll(name, string(separator), "/")
}

// looksLikeShellGlob detects when positional args appear to be shell-expanded
// file names rather than real skill names. Heuristic: ≥3 warnings, warnings ≥50%
// of names, and ≥2 names contain a dot (file extension characteristic).
func looksLikeShellGlob(names []string, warnings []string) bool {
	if len(warnings) < 3 || len(warnings)*2 < len(names) {
		return false
	}
	dotCount := 0
	for _, name := range names {
		if strings.Contains(name, ".") {
			dotCount++
		}
	}
	return dotCount >= 2
}

// resolveUninstallTarget resolves skill name to path and checks existence.
// Supports short names for nested skills (e.g. "react-best-practices" resolves
// to "frontend/react/react-best-practices"). sourceLabel names sourceDir in
// not-found errors.
func resolveUninstallTarget(skillName, sourceDir, sourceLabel string, walk sourcewalk.Options) (*uninstallTarget, error) {
	skillName = strings.TrimRight(strings.TrimSpace(skillName), `/\`)
	skillName = normalizeUninstallName(skillName)
	if skillName == "" || skillName == "." {
		return nil, fmt.Errorf("invalid skill name: %q", skillName)
	}

	skillPath := filepath.Join(sourceDir, skillName)
	info, err := os.Stat(skillPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Preserve an existing typed path before trying tracked-repo shorthand.
			if repoName, repoPath := install.FindTrackedCheckoutUnlessSkill(sourceDir, skillName); repoPath != "" {
				skillName, skillPath = repoName, repoPath
			} else {
				resolved, resolveErr := resolveNestedSkillDir(sourceDir, skillName, sourceLabel, walk)
				if resolveErr != nil {
					return nil, resolveErr
				}
				skillName = resolved
				skillPath = filepath.Join(sourceDir, resolved)
			}
		} else {
			return nil, fmt.Errorf("cannot access skill: %w", err)
		}
	} else if !info.IsDir() {
		return nil, fmt.Errorf("'%s' is not a directory", skillName)
	}

	// ./name is looked up as typed, so it never falls back to a namesake in a
	// folder. Trash and the records take the name without "."; a path with ".."
	// stays as it is, and trash refuses it.
	if parts := strings.Split(skillName, "/"); slices.Contains(parts, ".") && !slices.Contains(parts, "..") {
		skillName = path.Clean(skillName)
	}
	if skillName == "." {
		return nil, fmt.Errorf("invalid skill name: %q", skillName)
	}

	return &uninstallTarget{
		name:          skillName,
		path:          skillPath,
		isTrackedRepo: install.IsTrackedCheckout(skillPath),
	}, nil
}

// resolveUninstallName gives an exact declaration precedence over its occupant,
// then preserves existing disk resolution before using declaration shorthand.
func resolveUninstallName(name string, mode *uninstallMode) (*uninstallTarget, error) {
	if target, err := resolveSkillRecord(name, mode); target != nil || err != nil {
		return target, err
	}
	store := mode.store
	if mode.project {
		// A folder at a project's declared path goes to trash with its entry.
		if _, err := os.Lstat(filepath.Join(mode.sourceDir, filepath.FromSlash(strings.TrimSpace(name)))); err == nil {
			store = nil
		}
	}
	var diskErr error
	item, err := uninstall.ResolveName(mode.sourceDir, store, name, false, func() (uninstall.Item, error) {
		target, err := resolveUninstallTarget(name, mode.sourceDir, mode.sourceLabel, mode.walk)
		if err != nil {
			// CLI resolution has always tried declaration shorthand after any
			// unsuccessful disk lookup; retain its original error if neither matches.
			diskErr = err
			return uninstall.Item{}, nil
		}
		return uninstall.Item{Name: target.name, Path: target.path, Repo: target.isTrackedRepo}, nil
	})
	if errors.Is(err, uninstall.ErrNotDeclared) {
		return nil, &notInSourceError{diskErr}
	}
	if err != nil {
		return nil, err
	}
	if !item.MetadataOnly && mode.store != nil {
		item.Name = recordedUninstallName(mode, item)
	}
	return &uninstallTarget{name: item.Name, path: item.Path, isTrackedRepo: item.Repo, declaration: item.MetadataOnly}, nil
}

// notInSourceError is a failed lookup in the source of a name with no record.
type notInSourceError struct{ error }

func (e *notInSourceError) Unwrap() error { return e.error }

// exactly returns the skill or repo called name, or nothing when there is none.
// A failed lookup in the source counts as none unless it saw the name: Windows
// cannot look up * or ?, and one unreadable folder must not stop every pattern.
func (m *uninstallMode) exactly(name string) ([]*uninstallTarget, error) {
	target, err := resolveUninstallName(name, m)
	var missing *notInSourceError
	var seen *nameSeenError
	if errors.As(err, &missing) && !errors.As(err, &seen) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []*uninstallTarget{target}, nil
}

// A differently cased folder can name the same directory. Match the spelling
// in the records only when both paths actually refer to the same entry.
func recordedUninstallName(mode *uninstallMode, item uninstall.Item) string {
	parts := strings.Split(item.Name, "/")
	if slices.Contains(parts, ".") || slices.Contains(parts, "..") {
		return item.Name
	}
	name := path.Clean(item.Name)
	depth := strings.Count(name, "/") + 1
	for key, entry := range mode.store.Entries {
		record := strings.SplitN(filepath.ToSlash(install.KeyToRelPath(key, entry)), "/", depth+1)
		if len(record) < depth {
			continue
		}
		rel := strings.Join(record[:depth], "/")
		if rel == name || !strings.EqualFold(rel, name) {
			continue
		}
		a, err := os.Lstat(item.Path)
		b, otherErr := os.Lstat(filepath.Join(mode.sourceDir, rel))
		if err == nil && otherErr == nil && os.SameFile(a, b) {
			return rel
		}
	}
	return item.Name
}

// resolveSkillRecord resolves the full recorded path of a plain skill whose
// folder is gone: to the copy the skill was moved to by hand, or else to the
// record alone. ./name refuses a moved copy. It runs before any shorthand, which could pick the repo _name
// or another skill with the same last name. It returns nil when there is no
// such record.
func resolveSkillRecord(name string, mode *uninstallMode) (*uninstallTarget, error) {
	if mode.store == nil {
		return nil, nil
	}
	key := install.SkillRecordWithoutFolder(mode.sourceDir, mode.store, strings.TrimSpace(name))
	if key == "" {
		return nil, nil
	}
	rel := filepath.ToSlash(install.KeyToRelPath(key, mode.store.Get(key)))
	copies, err := movedSkillCopies(key, path.Base(rel), mode)
	if err != nil {
		return nil, err
	}
	if _, atRoot := install.ExplicitRootName(strings.TrimSpace(name)); atRoot && len(copies) > 0 {
		return nil, fmt.Errorf("'%s' is not at the top of %s; it was moved to %s. Use that path to uninstall it", name, mode.sourceLabel, strings.Join(copies, ", "))
	}
	switch len(copies) {
	case 0:
		return &uninstallTarget{name: rel, path: filepath.Join(mode.sourceDir, filepath.FromSlash(rel)), declaration: true, skillRecord: true}, nil
	case 1:
		return &uninstallTarget{name: copies[0], path: filepath.Join(mode.sourceDir, filepath.FromSlash(copies[0]))}, nil
	}
	return nil, ambiguousSkillError(name, copies)
}

// movedSkillCopies lists the folders called base that are copies of the skill
// recorded at key.
func movedSkillCopies(key, base string, mode *uninstallMode) ([]string, error) {
	var copies []string
	root := utils.ResolveSymlink(mode.sourceDir)
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, nil // a fresh clone has no skills folder
	}
	err := sourcewalk.Walk(root, mode.walk, func(dir string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if dir == root || !info.IsDir() {
			return nil
		}
		if info.Name() == ".git" || sourcewalk.SkipSkillDir(root, dir, info) || install.IsTrackedCheckout(dir) {
			return filepath.SkipDir
		}
		if info.Name() != base {
			return nil
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return err
		}
		moved, err := mode.store.MovedEntryKey(root, rel, dir, mode.walk.Follow)
		if err != nil {
			return err
		}
		if moved == key {
			copies = append(copies, filepath.ToSlash(rel))
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to search for copies of '%s': %w", base, err)
	}
	return copies, nil
}

// resolveUninstallByGlob scans the source directory for top-level entries
// whose names match the given glob pattern (e.g. "core-*", "_team-?").
func resolveUninstallByGlob(pattern, sourceDir string, walk sourcewalk.Options) ([]*uninstallTarget, error) {
	entries, err := sourcewalk.ReadDir(sourceDir, walk)
	if err != nil {
		return nil, fmt.Errorf("cannot read source directory: %w", err)
	}

	var targets []*uninstallTarget
	for _, e := range entries {
		if !e.IsDir() || sourcewalk.IsStagingName(e.Name()) {
			continue
		}
		if matchGlob(pattern, e.Name()) {
			skillPath := filepath.Join(sourceDir, e.Name())
			targets = append(targets, &uninstallTarget{
				name:          e.Name(),
				path:          skillPath,
				isTrackedRepo: install.IsTrackedCheckout(skillPath),
			})
		}
	}
	return targets, nil
}

// resolveGroupSkills keeps installed folders intact unless the caller omits the store.
func resolveGroupSkills(group, sourceDir string, store *install.MetadataStore, walks ...sourcewalk.Options) ([]*uninstallTarget, error) {
	group = strings.TrimRight(strings.TrimSpace(group), `/\`)
	group = normalizeUninstallName(group)
	if group == "" || group == "." {
		return nil, fmt.Errorf("invalid group name: %q", group)
	}
	groupPath := filepath.Join(sourceDir, group)

	info, err := os.Stat(groupPath)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("group '%s' not found in source", group)
	}

	// A followed first-level link is the user's own checkout: --group would
	// move every skill out of it, while `unlink <link>` removes only the
	// link entry. Refuse the ambiguous form.
	if len(walks) > 0 && utils.PathsEqual(utils.ResolveSymlink(filepath.Dir(groupPath)), utils.ResolveSymlink(sourceDir)) {
		if _, followed := walks[0].Follow.Resolve(groupPath); followed {
			return nil, fmt.Errorf("group '%s' is a followed source link; run `skillshare unlink %s` to remove the link, or name its skills", group, group)
		}
	}
	walkRoot, logicalRoot, err := resolveGroupWalk(groupPath, sourceDir, walks)
	if err != nil {
		return nil, fmt.Errorf("group '%s' resolves outside source directory", group)
	}
	resolvedSourceDir := utils.ResolveSymlink(sourceDir)

	var targets []*uninstallTarget
	if walkErr := filepath.Walk(walkRoot, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !fi.IsDir() {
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

		// Check if this directory is a skill (has SKILL.md) or tracked repo
		hasSkillMD := false
		if _, statErr := os.Stat(filepath.Join(path, "SKILL.md")); statErr == nil {
			hasSkillMD = true
		}
		isRepo := install.IsTrackedCheckout(path)

		rel, relErr := filepath.Rel(resolvedSourceDir, logicalPath)
		if relErr != nil || strings.HasPrefix(rel, "..") {
			return filepath.SkipDir
		}
		name := normalizeUninstallName(rel)
		if hasSkillMD || isRepo {
			if path == walkRoot {
				return nil
			}
		} else {
			// A folder installed as one unit owns the record for all its skills.
			entry := store.GetExact(name)
			dir, _ := filepath.Split(name)
			parent := strings.TrimSuffix(dir, "/")
			if entry == nil || entry.Source == "" || entry.Tracked || entry.Group != parent {
				return nil
			}
			// Nested checkouts need their own dirty check before removal.
			repos, err := install.GetTrackedRepos(path)
			if err != nil {
				return err
			}
			if len(repos) > 0 {
				return nil
			}
		}
		targets = append(targets, &uninstallTarget{name: name, path: logicalPath, isTrackedRepo: isRepo, wholeFolder: !hasSkillMD && !isRepo})
		return filepath.SkipDir
	}); walkErr != nil {
		return nil, fmt.Errorf("failed to walk group '%s': %w", group, walkErr)
	}

	if len(targets) == 0 {
		return nil, fmt.Errorf("no skills found in group '%s'", group)
	}

	return targets, nil
}

// withoutCovered drops the targets that move with another selected folder. It
// compares folders on disk, so other spellings match, and follows links, so a
// skill reached through a link inside the folder is not taken for one in it.
// A link or a declaration moves nothing below it, and a declaration stays: only
// its record is removed.
func withoutCovered(targets []*uninstallTarget) []*uninstallTarget {
	var folders []os.FileInfo
	for _, t := range targets {
		if info, err := os.Lstat(t.path); err == nil && !t.declaration && !utils.IsSymlinkOrJunction(t.path) {
			folders = append(folders, info)
		}
	}
	return slices.SortedStableFunc(slices.Values(slices.DeleteFunc(targets, func(t *uninstallTarget) bool {
		if t.declaration {
			return false
		}
		for dir := utils.ResolveSymlink(filepath.Dir(t.path)); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if info, err := os.Lstat(dir); err == nil && slices.ContainsFunc(folders, func(folder os.FileInfo) bool { return os.SameFile(info, folder) }) {
				return true
			}
		}
		return false
	})), deepestFirst)
}

// deepestFirst moves a skill inside a followed link before the link it goes through.
func deepestFirst(a, b *uninstallTarget) int {
	return strings.Count(b.path, string(filepath.Separator)) - strings.Count(a.path, string(filepath.Separator))
}

// resolveNestedSkillDir searches for a skill directory by basename within
// nested organizational folders. Also matches _name variant for tracked repos.
// Returns the relative path from sourceDir, or an error listing all matches
// when the name is ambiguous.
func resolveNestedSkillDir(sourceDir, name, sourceLabel string, walk sourcewalk.Options) (string, error) {
	var matches []string
	var walkErr error // the first one; the rest of the source is still searched

	walkRoot := utils.ResolveSymlink(sourceDir)
	if err := sourcewalk.Walk(walkRoot, walk, func(path string, info os.FileInfo, err error) error {
		walkErr = cmp.Or(walkErr, err)
		if path == walkRoot || info == nil || !info.IsDir() {
			return nil
		}
		if info.Name() == ".git" || sourcewalk.SkipSkillDependencies(walkRoot, path, info) {
			return filepath.SkipDir
		}
		if info.Name() == name || info.Name() == "_"+name {
			if rel, relErr := filepath.Rel(walkRoot, path); relErr == nil && rel != "." {
				matches = append(matches, normalizeUninstallName(rel))
			}
			return filepath.SkipDir
		}
		// A leftover can be named itself, but nothing inside it is a match.
		if sourcewalk.SkipStagingDir(walkRoot, path, info) {
			return filepath.SkipDir
		}
		return nil
	}); err != nil {
		walkErr = cmp.Or(walkErr, err)
	}
	if walkErr != nil {
		err := fmt.Errorf("failed to search for skill '%s': %w", name, walkErr)
		if len(matches) > 0 {
			err = &nameSeenError{err}
		}
		return "", err
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("skill '%s' not found in %s", name, sourceLabel)
	case 1:
		return matches[0], nil
	default:
		return "", ambiguousSkillError(name, matches)
	}
}

// nameSeenError refuses a name that something in the source does have.
type nameSeenError struct{ error }

func (e *nameSeenError) Unwrap() error { return e.error }

func ambiguousSkillError(name string, matches []string) error {
	var lines []string
	for _, m := range matches {
		lines = append(lines, fmt.Sprintf("  - %s", m))
	}
	lines = append(lines, "Please specify the full path")
	return &nameSeenError{fmt.Errorf("'%s' matches multiple skills:\n%s", name, strings.Join(lines, "\n"))}
}

// countGroupSkills counts sub-skills inside a directory (non-recursive per skill).
// Returns the list of relative skill names found, or nil if not a group.
func countGroupSkills(dir string) []string {
	var names []string
	walkRoot := utils.ResolveSymlink(dir)
	_ = filepath.Walk(walkRoot, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == walkRoot || !fi.IsDir() {
			return nil
		}
		if fi.Name() == ".git" || sourcewalk.SkipSkillDir(walkRoot, path, fi) {
			return filepath.SkipDir
		}
		if _, statErr := os.Stat(filepath.Join(path, "SKILL.md")); statErr == nil {
			names = append(names, fi.Name())
			return filepath.SkipDir
		}
		if install.IsTrackedCheckout(path) {
			names = append(names, fi.Name())
			return filepath.SkipDir
		}
		return nil
	})
	return names
}

func summarizeUninstallTargets(targets []*uninstallTarget) uninstallTypeSummary {
	s := uninstallTypeSummary{
		groupSkillCount: make(map[string]int, len(targets)),
	}

	for _, t := range targets {
		if t.isTrackedRepo || t.declaration && !t.skillRecord {
			s.trackedRepos++
			continue
		}

		subSkills := countGroupSkills(t.path)
		if len(subSkills) > 0 {
			s.groups++
			s.groupSkillCount[t.path] = len(subSkills)
			continue
		}

		s.skills++
	}

	return s
}

func (s uninstallTypeSummary) noun() string {
	total := s.skills + s.groups + s.trackedRepos
	switch {
	case s.groups == total:
		return fmt.Sprintf("group%s", pluralS(total))
	case s.skills == total:
		return fmt.Sprintf("skill%s", pluralS(total))
	case s.trackedRepos == total:
		return fmt.Sprintf("tracked repo%s", pluralS(total))
	default:
		return fmt.Sprintf("item%s", pluralS(total))
	}
}

// displayUninstallInfo names the target, where it lives and what it holds.
func displayUninstallInfo(target *uninstallTarget) {
	fmt.Printf("  %s  %s\n", target.name, ui.DimText(utils.FoldHomePath(target.path)+" · "+uninstallTargetKind(target)))
}

// uninstallTargetKind describes what a target holds: a tracked repository,
// a group of skills or a skill's files.
func uninstallTargetKind(target *uninstallTarget) string {
	if target.skillRecord {
		return "skill record (no folder)"
	}
	if target.declaration {
		return "tracked repository record (no checkout)"
	}
	if target.isTrackedRepo {
		return "tracked repository"
	}
	if n := len(countGroupSkills(target.path)); n > 0 {
		return "group, " + plural(n, "skill")
	}
	files := 0
	filepath.WalkDir(target.path, func(_ string, d os.DirEntry, err error) error { //nolint:errcheck
		if err == nil && !d.IsDir() {
			files++
		}
		return nil
	})
	return plural(files, "file")
}

// gitStatusError marks a tracked repo whose git status could not be read.
type gitStatusError struct{ err error }

func (e *gitStatusError) Error() string { return fmt.Sprintf("failed to check git status: %v", e.err) }
func (e *gitStatusError) Unwrap() error { return e.err }

func cmdUninstall(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--group", "-G")
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	// Extract kind filter (e.g. "skillshare uninstall agents myagent").
	kind, rest := parseKindArg(rest)

	opts, showHelp, parseErr := parseUninstallArgs(rest)
	if showHelp {
		printUninstallHelp()
		return parseErr
	}
	if parseErr != nil {
		return parseErr
	}

	if mode == modeProject {
		if kind == kindAgents {
			return uninstallProjectAgents(cwd, opts, start)
		}
		return cmdUninstallProject(rest, cwd)
	}

	cfg, err := config.Load()
	if err != nil {
		if opts.jsonOutput {
			return writeJSONError(fmt.Errorf("failed to load config: %w", err))
		}
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Agent-only uninstall: move .md + sidecar to agent trash, then return.
	if kind == kindAgents {
		agentsDir := cfg.EffectiveAgentsSource()
		err := cmdUninstallAgents(agentsDir, nil, opts, config.ConfigPath(), trash.AgentTrashDir(), start)
		return err
	}

	// Load centralized metadata store for display/reinstall hints.
	sourceDir := cfg.EffectiveSkillsSource()
	skillsStore, err := install.LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		if opts.jsonOutput {
			return writeJSONError(err)
		}
		return err
	}

	targetNames := targetNamesFromConfig(cfg.Targets)
	sort.Strings(targetNames)
	skillsMode := &uninstallMode{
		parseOpts:      parseOptsFromConfig(cfg),
		sourceDir:      sourceDir,
		walk:           cfg.SkillsWalk(),
		sourceLabel:    "source",
		trashDir:       trash.TrashDir(),
		configPath:     config.ConfigPath(),
		store:          skillsStore,
		emptySourceErr: "no skills found in source",
		globs:          true,
		targetNames:    targetNames,
		dryRunGitignore: func(t *uninstallTarget) string {
			if t.isTrackedRepo {
				return fmt.Sprintf("would remove %s from .gitignore", t.name)
			}
			return ""
		},
		gitignoreDir: sourceDir,
		// Only tracked repos are gitignored in the global source.
		gitignoreEntry: func(t *uninstallTarget) string {
			if t.isTrackedRepo {
				return t.name
			}
			return ""
		},
		adoptMoved:     func() error { return config.AdoptMovedGlobalSkills(cfg, skillsStore) },
		preflight:      globalUninstallPreflight,
		bundleDeclared: bundleDeclaredForScope(""),
	}
	if projectConfigExists(cwd) {
		skillsMode.reinstallFlags = " --global"
	}
	return runUninstallSkills(opts, skillsMode, rest, start)
}

// uninstallOutputJSON converts uninstall results to JSON and writes to stdout.
func uninstallOutputJSON(removed, recordOnly, failed []string, skipped int, dryRun bool, start time.Time, uninstallErr error) error {
	output := uninstallJSONOutput{
		Removed:    removed,
		RecordOnly: recordOnly,
		Failed:     failed,
		Skipped:    skipped,
		DryRun:     dryRun,
		Duration:   formatDuration(start),
	}
	if uninstallErr != nil {
		output.Error = uninstallErr.Error()
	}
	return writeJSONResult(&output, uninstallErr)
}

// uninstallOpNames parses raw args to build a clean oplog names list,
// filtering out flags like --force so only skill names and semantic markers appear.
func uninstallOpNames(args []string) []string {
	opts, _, _ := parseUninstallArgs(args)
	if opts == nil {
		return args // fallback: return raw args if parsing fails
	}
	var names []string
	if opts.all {
		names = append(names, "--all")
	}
	names = append(names, opts.skillNames...)
	for _, g := range opts.groups {
		names = append(names, "--group="+g)
	}
	return names
}

func logUninstallOp(cfgPath string, names []string, succeeded int, recordOnly []string, dryRun, incomplete bool, start time.Time, cmdErr error) {
	status := statusFromErr(cmdErr)
	if succeeded > 0 && incomplete {
		status = "partial"
	}
	e := oplog.NewEntry("uninstall", status, time.Since(start))
	if len(names) == 1 {
		e.Args = map[string]any{"name": names[0]}
	} else if len(names) > 1 {
		e.Args = map[string]any{"names": names}
	}
	if succeeded > 0 && e.Args != nil {
		e.Args["succeeded"] = succeeded
	}
	if len(recordOnly) > 0 || dryRun {
		if e.Args == nil {
			e.Args = map[string]any{}
		}
		if len(recordOnly) > 0 {
			e.Args["record_only"] = recordOnly
		}
		if dryRun {
			e.Args["dry_run"] = true
		}
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func printUninstallHelp() {
	printHelp("skillshare uninstall <name>... [options]\n       skillshare uninstall [agents] <name|--all> [options]\n       skillshare uninstall --group <group> [options]\n       skillshare uninstall --all [options]", "Remove one or more skills or tracked repositories from the source directory.\nSkills are moved to trash and kept for 7 days before automatic cleanup.\nIf the skill was installed from a remote source, a reinstall command is shown.\n\nFor tracked repositories (_repo-name):\n  - Checks for uncommitted changes (requires --force to override)\n  - Fails if git status cannot be read (requires --force to override)\n  - Automatically removes the entry from .gitignore\n  - The _ prefix is optional (automatically detected)\n\nNaming a skill or repository that has no folder here removes only its record and, in project mode, its config.yaml entry.\n\nSkill names support glob patterns (e.g. \"core-*\", \"test-?\").",
		helpGroup{title: "Options", rows: []helpRow{
			{"--all", "Remove enabled skills, keeping disabled skills and their containing repos or linked folders (requires confirmation)"},
			{"-G, --group <name>", "Remove all skills in a group (prefix match, repeatable)"},
			{"-f, --force", "Skip confirmation and ignore uncommitted changes"},
			{"-n, --dry-run", "Preview without making changes"},
			{"--json", "Output JSON and skip confirmation"},
			{"-p, --project", "Use project-level config in current directory"},
			{"-g, --global", "Use global config (~/.config/skillshare)"},
		}},
		helpExamples(
			helpRow{"skillshare uninstall my-skill", "Remove a single skill"},
			helpRow{"skillshare uninstall a b c --force", "Remove multiple skills at once"},
			helpRow{"skillshare uninstall \"core-*\"", "Remove all matching a glob pattern"},
			helpRow{"skillshare uninstall --all", "Remove all enabled skills"},
			helpRow{"skillshare uninstall --all --force", "Remove enabled skills without confirmation"},
			helpRow{"skillshare uninstall --all -n", "Preview what would be removed"},
			helpRow{"skillshare uninstall --group frontend", "Remove all skills in frontend/"},
			helpRow{"skillshare uninstall --group frontend -n", "Preview group removal"},
			helpRow{"skillshare uninstall x -G backend --force", "Mix names and groups"},
			helpRow{"skillshare uninstall _team-repo", "Remove tracked repository"},
			helpRow{"skillshare uninstall team-repo", "_ prefix is optional"},
			helpRow{"skillshare uninstall agents tutor", "Uninstall an agent"},
			helpRow{"skillshare uninstall agents _team", "Uninstall a tracked agent repo"},
			helpRow{"skillshare uninstall agents --all", "Uninstall all agents"},
			helpRow{"skillshare uninstall agents -G demo", "Uninstall all agents in demo/"},
		),
	)
}
