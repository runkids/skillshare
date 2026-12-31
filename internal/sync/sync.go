package sync

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"

	"skillshare/internal/config"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// DiagOutput controls where diagnostic messages (dry-run notices, skip notices)
// are written. Defaults to stdout. Set to io.Discard for silent operation (e.g. JSON mode).
var DiagOutput io.Writer = os.Stdout

// DiscoveredSkill represents a skill found during recursive source directory scan.
type DiscoveredSkill struct {
	SourcePath     string      // Full path: ~/.config/skillshare/skills/_team/frontend/ui
	RelPath        string      // Relative path from source: _team/frontend/ui
	entryName      string      // Observed link name in a shared target folder
	FlatName       string      // Flat name for target: _team__frontend__ui
	IsInRepo       bool        // Whether this skill is inside a tracked repo (_-prefixed directory)
	RepoRelPath    string      // Tracked repo root relative to source (_team, or org/_team via --into); set when IsInRepo
	LogicalID      string      // Repository + full prefix/suffix identity for recognized agent variants
	VariantAgent   string      // Canonical agent from a tracked skills/<agent>/<suffix> layout
	variantRouting bool        // Targets were inferred from VariantAgent rather than explicitly declared
	Targets        []string    // From SKILL.md frontmatter; nil = all targets
	DescChars      int         // Rune count of name + description (populated when collectContext)
	BodyChars      int         // Rune count of body after frontmatter (populated when collectContext)
	DescTokens     int         // Estimated tokens of name + description (populated when collectContext)
	BodyTokens     int         // Estimated tokens of body (populated when collectContext)
	Description    string      // Frontmatter description text (populated when collectContext)
	ManualOnly     bool        // disable-model-invocation: true (populated when collectContext)
	LintIssues     []LintIssue // Lint issues (populated when collectContext)
	dependency     bool        // Only a whole-source link exposes a skill inside another skill’s node_modules.
	Disabled       bool        // Whether this skill is ignored by .skillignore
	Local          bool        // Found in a target folder rather than the source; see TargetSkills
}

// isSkillIgnored checks whether a skill inside a tracked repo should be
// skipped based on the repo's .skillignore matcher.
// relPath and repoRelPath are slash paths relative to the source root, and
// ignoreMatchers is keyed by repo root in the same form. The skill is matched
// as a directory, so a directory-only rule such as "name/" applies to it.
func isSkillIgnored(relPath, repoRelPath string, ignoreMatchers map[string]*skillignore.Matcher) bool {
	if relPath == repoRelPath {
		return false
	}
	m, ok := ignoreMatchers[repoRelPath]
	if !ok {
		return false
	}
	return m.Match(strings.TrimPrefix(relPath, repoRelPath+"/"), true)
}

// walkOptions returns the optional traversal policy passed to a Discover
// function. Omitted, no source links are followed.
func walkOptions(walk []sourcewalk.Options) sourcewalk.Options {
	if len(walk) == 0 {
		return sourcewalk.Options{}
	}
	return walk[0]
}

// DiscoverSourceSkillsLite recursively scans the source directory for skills
// without parsing SKILL.md frontmatter. Targets is always nil for each skill.
// It also collects tracked repo paths (directories starting with _ that contain
// .git) during the same walk, eliminating the need for a separate GetTrackedRepos call.
//
// Use this for commands like list/uninstall that don't need per-skill target filtering.
func DiscoverSourceSkillsLite(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, []string, error) {
	skills, trackedRepos, _, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:             walkOptions(walk),
		parseFrontmatter: false,
		collectIgnored:   false,
		collectTracked:   true,
	})
	return skills, trackedRepos, err
}

// DiscoverSourceSkillsForAudit is DiscoverSourceSkillsLite for audit: it also
// returns leftover staging folders and skills in node_modules, since a target
// linked to the whole source reads them.
func DiscoverSourceSkillsForAudit(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, error) {
	skills, _, _, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:     walkOptions(walk),
		forAudit: true,
	})
	return skills, err
}

// DiscoverSourceSkills recursively scans the source directory for skills.
// A skill is identified by the presence of a SKILL.md file.
// Returns all discovered skills with their metadata for syncing.
func DiscoverSourceSkills(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, error) {
	skills, _, _, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:             walkOptions(walk),
		parseFrontmatter: true,
		collectIgnored:   false,
		collectTracked:   false,
	})
	return skills, err
}

// DiscoverSourceSkillsForAnalyze scans skills and computes context usage
// (name+description chars, body chars) in a single pass. Avoids re-reading
// SKILL.md files in a separate analysis phase. Skills disabled by .skillignore
// are kept with Disabled=true, since a symlink-mode target still loads them;
// TargetSkills drops them for every other mode. ignorePatterns are the
// copy-sync file ignores (EffectiveFileIgnorePatterns); the hidden-files rule
// skips what they match, since sync never copies it.
func DiscoverSourceSkillsForAnalyze(sourcePath string, ignorePatterns []string, walk ...sourcewalk.Options) ([]DiscoveredSkill, error) {
	return DiscoverSkillsForTargetAnalysis(sourcePath, ignorePatterns, nil, "", walkOptions(walk))
}

// DiscoverSkillsForTargetAnalysis includes dependencies in the cost inventory
// only when an enabled target links the whole source.
func DiscoverSkillsForTargetAnalysis(sourcePath string, ignorePatterns []string, targets map[string]config.TargetConfig, defaultMode string, walk sourcewalk.Options) ([]DiscoveredSkill, error) {
	skills, _, _, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:                walk,
		parseFrontmatter:    true,
		collectContext:      true,
		includeDependencies: hasWholeSourceLink(targets, defaultMode),
		includeIgnored:      true,
		fileIgnore:          compileFileIgnore(ignorePatterns),
	})
	return skills, err
}

// DiscoverSourceSkillsWithStats recursively scans the source directory for skills
// and collects .skillignore statistics (which files are active, patterns, ignored paths).
// Use this for commands like doctor/status that need to report on .skillignore state.
func DiscoverSourceSkillsWithStats(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, *skillignore.IgnoreStats, error) {
	skills, _, stats, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:             walkOptions(walk),
		parseFrontmatter: true,
		collectIgnored:   true,
		collectTracked:   false,
	})
	return skills, stats, err
}

// DiscoverSourceSkillsWithStatsAndContext is like DiscoverSourceSkillsWithStats
// but also computes DescChars/BodyChars for each skill in a single walk pass.
// Use this for commands (e.g. sync) that need both ignore stats and context cost.
func DiscoverSourceSkillsWithStatsAndContext(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, *skillignore.IgnoreStats, error) {
	return discoverSkillsWithStatsAndContext(sourcePath, false, walk...)
}

// DiscoverSkillsForSync keeps ignored skills in the cost inventory only when
// a whole-folder link exposes them. Delivery and diagnostics stay enabled-only.
func DiscoverSkillsForSync(sourcePath string, targets map[string]config.TargetConfig, defaultMode string, walk sourcewalk.Options) (enabled, cost []DiscoveredSkill, stats *skillignore.IgnoreStats, err error) {
	includeIgnored := hasWholeSourceLink(targets, defaultMode)
	cost, stats, err = discoverSkillsWithStatsAndContext(sourcePath, includeIgnored, walk)
	enabled = cost
	if includeIgnored && err == nil {
		enabled = enabledSkills(cost)
	}
	return
}

func hasWholeSourceLink(targets map[string]config.TargetConfig, defaultMode string) bool {
	for _, target := range targets {
		if target.SkillsConfig().IsEnabled() && isSymlinkMode(target, defaultMode) {
			return true
		}
	}
	return false
}

func discoverSkillsWithStatsAndContext(sourcePath string, includeIgnored bool, walk ...sourcewalk.Options) ([]DiscoveredSkill, *skillignore.IgnoreStats, error) {
	skills, _, stats, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:                walkOptions(walk),
		parseFrontmatter:    true,
		collectIgnored:      true,
		collectContext:      true,
		includeIgnored:      includeIgnored,
		includeDependencies: includeIgnored,
	})
	return skills, stats, err
}

// DiscoverSourceSkillsAll scans the source directory and returns ALL skills
// including those ignored by .skillignore. Ignored skills have Disabled=true.
// Use this for list/UI commands that need to show disabled skills.
func DiscoverSourceSkillsAll(sourcePath string, walk ...sourcewalk.Options) ([]DiscoveredSkill, error) {
	skills, _, _, err := discoverSourceSkillsInternal(sourcePath, discoverOptions{
		walk:             walkOptions(walk),
		parseFrontmatter: true,
		includeIgnored:   true,
	})
	return skills, err
}

// TargetStatus represents the state of a target
type TargetStatus int

const (
	StatusUnknown  TargetStatus = iota
	StatusLinked                // Target is a symlink pointing to source
	StatusNotExist              // Target doesn't exist
	StatusHasFiles              // Target exists with files (needs migration)
	StatusConflict              // Target is a symlink pointing elsewhere
	StatusBroken                // Target is a broken symlink
	StatusMerged                // Target uses merge mode (individual skill symlinks)
	StatusCopied                // Target uses copy mode (individual skill copies + manifest)
)

func (s TargetStatus) String() string {
	switch s {
	case StatusLinked:
		return "linked"
	case StatusNotExist:
		return "not exist"
	case StatusHasFiles:
		return "has files"
	case StatusConflict:
		return "conflict"
	case StatusBroken:
		return "broken"
	case StatusMerged:
		return "merged"
	case StatusCopied:
		return "copied"
	default:
		return "unknown"
	}
}

// CheckStatus checks the status of a target
func CheckStatus(targetPath, sourcePath string) TargetStatus {
	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return StatusNotExist
		}
		return StatusUnknown
	}

	// Check if it's a symlink/junction
	if utils.IsSymlinkOrJunction(targetPath) {
		absLink, err := utils.ResolveLinkTarget(targetPath)
		if err != nil {
			return StatusUnknown
		}

		// Check if link points to our source
		absSource, _ := filepath.Abs(sourcePath)

		if utils.PathsEqual(absLink, absSource) {
			// Verify the link is not broken
			if _, err := os.Stat(targetPath); err != nil {
				return StatusBroken
			}
			return StatusLinked
		}
		if brokenFormerLink(absSource, targetPath) {
			return StatusBroken
		}
		// The user's own link to a folder that links to the source gives the same files.
		if IsSymlinkToSource(targetPath, sourcePath) && !goesThrough(sourcePath, targetPath) {
			return StatusLinked
		}
		return StatusConflict
	}

	// It's a directory with files
	if info.IsDir() {
		return StatusHasFiles
	}

	return StatusUnknown
}

// migrateMu keeps two targets of a parallel sync from migrating into the same
// source at once, so the second is compared with what the first moved.
var migrateMu gosync.Mutex

// MigrateToSource moves the target's own files into the source and removes the
// target, so a link can take its place. When a file would be lost it fails
// before changing anything; see planMigration.
func MigrateToSource(targetPath, sourcePath string, ignorePatterns []string, force, dryRun bool) error {
	migrateMu.Lock()
	defer migrateMu.Unlock()

	if _, err := os.Stat(sourcePath); err == nil {
		// Source exists - merge files
		plan, err := planMigration(targetPath, sourcePath, ignorePatterns, force)
		if err != nil || dryRun {
			return err
		}
		if err := mergeDirectories(plan); err != nil {
			return fmt.Errorf("failed to merge directories: %w", err)
		}
		// Remove original target
		if err := os.RemoveAll(targetPath); err != nil {
			return fmt.Errorf("failed to remove target after merge: %w", err)
		}
		return nil
	}
	if dryRun {
		return nil
	}

	// Source doesn't exist - just move
	if err := os.MkdirAll(filepath.Dir(sourcePath), 0755); err != nil {
		return fmt.Errorf("failed to create source parent: %w", err)
	}
	RemoveManifest(targetPath) //nolint:errcheck
	if err := os.Rename(targetPath, sourcePath); err != nil {
		// Cross-device? Try copy then delete
		if err := copyDirectory(targetPath, sourcePath); err != nil {
			return fmt.Errorf("failed to copy to source: %w", err)
		}
		if err := os.RemoveAll(targetPath); err != nil {
			return fmt.Errorf("failed to remove original after copy: %w", err)
		}
	}
	return nil
}

// CheckFolderSwitch returns the error that stops a sync, without force, from
// replacing the target's own folder with a link to the source. It changes nothing.
func CheckFolderSwitch(targetPath, sourcePath string, ignorePatterns []string) error {
	if _, err := os.Stat(sourcePath); err != nil {
		return fmt.Errorf("cannot read the source folder: %w", err)
	}
	if err := checkSourceApart(targetPath, sourcePath, true); err != nil {
		return err
	}
	return MigrateToSource(targetPath, sourcePath, ignorePatterns, false, true)
}

// resolveLinkRoot resolves an operation root like filepath.EvalSymlinks, but a
// root that is itself a link is first replaced by its physical target: since
// Go 1.23 EvalSymlinks leaves a Windows junction in place, and walking the
// junction entry would trip the cycle guard instead of copying its contents.
func resolveLinkRoot(root string) (string, error) {
	if info, err := os.Lstat(root); err == nil && utils.IsLinkMode(root, info.Mode()) {
		root = sourcewalk.Canonical(root)
	}
	return filepath.EvalSymlinks(root)
}

// CreateSymlink creates a symlink (or junction on Windows) from target to source.
// When projectRoot is non-empty and both paths reside under it, a relative symlink is created.
func CreateSymlink(targetPath, sourcePath, projectRoot string) error {
	relative := shouldUseRelative(projectRoot, sourcePath, targetPath)
	// Ensure target parent exists
	if err := makeTargetDir(filepath.Dir(targetPath)); err != nil {
		return fmt.Errorf("failed to create target parent: %w", err)
	}

	// Create link (uses junction on Windows, symlink on Unix)
	if err := createLink(targetPath, sourcePath, relative, sourcePath); err != nil {
		return fmt.Errorf("failed to create link: %w", err)
	}

	return nil
}

// SyncTarget performs the sync operation for a single target.
func SyncTarget(target config.TargetConfig, opts SkillRunOptions) error {
	sourcePath, dryRun, projectRoot := opts.Source, opts.DryRun, opts.ProjectRoot
	sc := target.SkillsConfig()
	if !sc.IsEnabled() {
		return nil
	}

	status := CheckStatus(sc.Path, sourcePath)

	// Remove manifest if present (merge/copy → symlink conversion). A folder's
	// manifest says which entries are skillshare's, so the migration reads it.
	if !dryRun && status != StatusHasFiles {
		RemoveManifest(sc.Path) //nolint:errcheck
	}

	switch status {
	case StatusLinked:
		relative := shouldUseRelative(projectRoot, sourcePath, sc.Path)
		dest, _ := os.Readlink(sc.Path)
		direct, err := utils.ResolveLinkTarget(sc.Path)
		if err != nil {
			return err
		}
		absSource, _ := filepath.Abs(sourcePath)
		// A link that reaches the source through another link is the user's own: keep it.
		if !linkNeedsReformat(dest, relative) || !utils.PathsEqual(direct, absSource) {
			return nil
		}
		// Correct target but wrong format — recreate
		if dryRun {
			fmt.Fprintf(DiagOutput, "[dry-run] Would reformat symlink: %s\n", sc.Path)
			return nil
		}
		return reformatLink(sc.Path, sourcePath, relative, sourcePath)

	case StatusNotExist:
		if err := BrokenTargetLinkError(sc.Path); err != nil {
			return err
		}
		if dryRun {
			fmt.Fprintf(DiagOutput, "[dry-run] Would create symlink: %s -> %s\n", sc.Path, sourcePath)
			return nil
		}
		return CreateSymlink(sc.Path, sourcePath, projectRoot)

	case StatusHasFiles:
		if err := MigrateToSource(sc.Path, sourcePath, opts.IgnorePatterns, opts.Force, dryRun); err != nil {
			return err
		}
		if dryRun {
			fmt.Fprintf(DiagOutput, "[dry-run] Would migrate files from %s to %s, then create symlink\n", sc.Path, sourcePath)
			return nil
		}
		return CreateSymlink(sc.Path, sourcePath, projectRoot)

	case StatusConflict:
		link, err := utils.ResolveLinkTarget(sc.Path)
		if err != nil {
			link = "(unable to resolve target)"
		}
		return fmt.Errorf("target is symlink to different location: %s -> %s", sc.Path, link)

	case StatusBroken:
		if dryRun {
			fmt.Fprintf(DiagOutput, "[dry-run] Would remove broken symlink and recreate: %s\n", sc.Path)
			return nil
		}
		os.Remove(sc.Path)
		return CreateSymlink(sc.Path, sourcePath, projectRoot)

	default:
		return fmt.Errorf("unknown target status: %s", status)
	}
}

// mergeDirectories copies the planned files into the source
func mergeDirectories(plan *migrationPlan) error {
	for _, rel := range plan.kept {
		fmt.Fprintf(DiagOutput, "  skip (exists): %s\n", rel)
	}
	for _, dir := range plan.dirs {
		dstPath := dir.dst
		if err := os.MkdirAll(dstPath, dir.mode); err != nil {
			return err
		}
	}
	for _, file := range plan.files {
		if err := copyFile(file.path, file.dst); err != nil {
			return err
		}
	}
	return nil
}

// copyDirectory copies a directory recursively. A source that is itself a
// symlink to a directory is copied as that directory, not opened as a file.
func copyDirectory(src, dst string) error {
	return copyDirectoryWithState(src, dst, map[string]bool{}, nil)
}

// copyDirectoryOpts controls behavior of copyDirectoryWithState.
type copyDirectoryOpts struct {
	SkipGit bool     // skip .git directories
	Skip    []string // names directly under src to leave out
	Ignore  *skillignore.Matcher

	// relPrefix is the skill-root-relative path of src when the walk re-roots
	// at a dereferenced directory symlink, so ignore rules match the same
	// paths as the checksum walk.
	relPrefix string
}

// copyDirectorySkipGit copies a directory recursively, skipping .git directories.
// Use this for collect/pull operations where .git is not wanted in the destination.
func copyDirectorySkipGit(src, dst string) error {
	return copyDirectoryWithState(src, dst, map[string]bool{}, &copyDirectoryOpts{SkipGit: true})
}

func copyDirectoryWithIgnore(src, dst string, ignorePatterns []string) error {
	return copyDirectoryWithState(src, dst, map[string]bool{}, &copyDirectoryOpts{
		SkipGit: true,
		Ignore:  compileFileIgnore(ignorePatterns),
	})
}

// copyDirectoryWithState copies recursively and dereferences directory symlinks.
// active tracks real paths in the current recursion stack to prevent cycles.
func copyDirectoryWithState(src, dst string, active map[string]bool, opts *copyDirectoryOpts) error {
	resolvedSrc, err := resolveLinkRoot(src)
	if err != nil {
		return fmt.Errorf("failed to resolve source directory %s: %w", src, err)
	}
	if active[resolvedSrc] {
		return fmt.Errorf("detected symlink directory cycle while copying: %s", src)
	}
	active[resolvedSrc] = true
	defer delete(active, resolvedSrc)

	skipGit := opts != nil && opts.SkipGit
	var ignore *skillignore.Matcher
	relPrefix := ""
	if opts != nil {
		ignore = opts.Ignore
		relPrefix = opts.relPrefix
	}

	// Ignored directories entered only because a later negation may re-include
	// something inside them. Each is created when a kept entry needs it.
	pending := map[string]os.FileMode{}

	// Walk the operation root itself as a directory, not as a second link hop.
	src = resolvedSrc
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(src, path)
		relPath = filepath.ToSlash(relPath)
		dstPath := filepath.Join(dst, relPath)

		// Ignore rules match paths relative to the skill root, like the
		// checksum walk, even below a dereferenced directory symlink.
		ignoreRel := relPath
		if ignoreRel == "." {
			ignoreRel = ""
		}
		if relPrefix != "" {
			ignoreRel = strings.TrimSuffix(relPrefix+"/"+ignoreRel, "/")
		}

		if opts != nil && slices.Contains(opts.Skip, ignoreRel) {
			return nil // a link, so there is nothing below to skip
		}

		if info.IsDir() {
			if skipGit && info.Name() == ".git" {
				return filepath.SkipDir
			}
			if ignoreRel != "" && isFileIgnored(ignore, ignoreRel, true) {
				if ignore.CanSkipDir(ignoreRel) {
					return filepath.SkipDir
				}
				pending[dstPath] = info.Mode()
				return nil
			}
			if err := createPendingDirs(filepath.Dir(dstPath), pending); err != nil {
				return err
			}
			return os.MkdirAll(dstPath, info.Mode())
		}
		if isFileIgnored(ignore, ignoreRel, false) {
			return nil
		}
		if err := createPendingDirs(filepath.Dir(dstPath), pending); err != nil {
			return err
		}

		// In copy mode we need real files/dirs, so directory symlinks are
		// dereferenced and copied as concrete directories.
		if utils.IsLinkMode(path, info.Mode()) {
			targetInfo, statErr := os.Stat(path)
			if statErr != nil {
				return fmt.Errorf("failed to stat symlink target %s: %w", path, statErr)
			}
			if targetInfo.IsDir() {
				resolvedDir, resolveErr := filepath.EvalSymlinks(path)
				if resolveErr != nil {
					return fmt.Errorf("failed to resolve symlink directory %s: %w", path, resolveErr)
				}
				subOpts := &copyDirectoryOpts{relPrefix: ignoreRel}
				if opts != nil {
					*subOpts = *opts
					subOpts.relPrefix = ignoreRel
				}
				return copyDirectoryWithState(resolvedDir, dstPath, active, subOpts)
			}
		}

		return copyFile(path, dstPath)
	})
}

// createPendingDirs creates dir when the copy walk deferred it, after its
// deferred parents, with the mode of the matching source directory.
func createPendingDirs(dir string, pending map[string]os.FileMode) error {
	mode, ok := pending[dir]
	if !ok {
		return nil
	}
	delete(pending, dir)
	if err := createPendingDirs(filepath.Dir(dir), pending); err != nil {
		return err
	}
	return os.MkdirAll(dir, mode)
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	// The walk reports a symlink as the link itself. Opening one that leads to a
	// directory fails with "is a directory", so copy what it leads to instead.
	if info, err := os.Lstat(src); err == nil && utils.IsLinkMode(src, info.Mode()) {
		if target, statErr := os.Stat(src); statErr == nil && target.IsDir() {
			return copyDirectory(src, dst)
		}
	}
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// MergeResult holds the result of a merge sync operation
type MergeResult struct {
	Linked     []string // Skills that were symlinked
	Skipped    []string // Skills whose name a local folder or another tool's link holds (kept local)
	Updated    []string // Skills that had broken symlinks fixed
	DirCreated string   // Non-empty if target directory was auto-created (or would be in dry-run)
	// UnmatchedIncludes are the include patterns that select no skill.
	UnmatchedIncludes []UnmatchedInclude
}

// IsSymlinkToSource checks whether targetPath is a symlink pointing to sourcePath.
// Both sides are canonicalized (EvalSymlinks) so that symlink aliases of the same
// physical directory are recognized as equal.
func IsSymlinkToSource(targetPath, sourcePath string) bool {
	absLink, err := utils.ResolveLinkTarget(targetPath)
	if err != nil {
		return false
	}
	absSource, _ := filepath.Abs(sourcePath)

	// Fast path: direct string comparison covers the common case.
	if utils.PathsEqual(absLink, absSource) {
		return true
	}

	// Slow path: canonicalize both sides to detect symlink aliases.
	canonLink := utils.ResolveSymlink(absLink)
	canonSource := utils.ResolveSymlink(absSource)
	return utils.PathsEqual(canonLink, canonSource)
}

// MergeLinkMatches compares relative links by filesystem identity, while
// preserving the lexical comparison used for absolute links and junctions.
func MergeLinkMatches(targetPath, sourcePath string) (bool, error) {
	raw, err := os.Readlink(targetPath)
	if err == nil && !filepath.IsAbs(raw) {
		return utils.SameDir(targetPath, sourcePath), nil
	}
	if err != nil {
		raw, err = utils.ResolveLinkTarget(targetPath)
		if err != nil {
			return false, err
		}
	}
	raw = filepath.Clean(raw)
	source, _ := filepath.Abs(sourcePath)
	return utils.PathsEqual(raw, source), nil
}

// ensureRealTargetDir handles symlink→merge/copy conversion and verifies the
// target directory exists. Returns an error if the directory is missing or
// inaccessible (never auto-creates to catch typos).
// ensureRealTargetDir handles symlink→merge/copy conversion and auto-creates
// missing target directories. Returns (true, nil) when a directory was created
// (or would be in dry-run), (false, nil) when it already existed.
func ensureRealTargetDir(targetPath, sourcePath, modeName string, dryRun bool) (created bool, err error) {
	if left, err := leaveSymlinkMode(targetPath, sourcePath, modeName, dryRun); left || err != nil {
		return false, err // converted: the directory exists
	}

	// Auto-create target directory if missing, with a visible notification.
	// This handles fresh CLI installs (e.g., ~/.claude/ exists but skills/ doesn't)
	// and built-in targets like universal (~/.agents/skills) where the entire
	// path tree may not exist yet.
	// Clean: Windows does not say "not exist" for a broken link with a trailing separator.
	fi, statErr := os.Stat(filepath.Clean(targetPath))
	if statErr != nil {
		if os.IsNotExist(statErr) {
			if err := BrokenTargetLinkError(targetPath); err != nil {
				return false, err
			}
			if dryRun {
				return true, nil
			}
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return false, fmt.Errorf("failed to create target directory: %w", err)
			}
			return true, nil
		}
		return false, fmt.Errorf("cannot access target directory: %w", statErr)
	}
	if !fi.IsDir() {
		return false, fmt.Errorf("target path is not a directory: %s", targetPath)
	}
	return false, nil
}

// BrokenTargetLinkError explains a target folder that cannot be made because it,
// or a folder above it, is a link to a place that does not exist. It returns nil
// when no such link is in the way.
func BrokenTargetLinkError(path string) error {
	link, dest, broken := utils.BrokenLink(path)
	if !broken {
		return nil
	}
	if dest == "" {
		return fmt.Errorf("target is a broken link: %s", utils.FoldHomePath(link))
	}
	return fmt.Errorf("target is a broken link: %s leads to %s, which does not exist; remove the link, or restore that folder if you made the link yourself", utils.FoldHomePath(link), utils.FoldHomePath(dest))
}

// makeTargetDir creates a folder of a target. Where a broken link is in the way
// the system only says "file exists", so the error names the link instead.
func makeTargetDir(path string) error {
	err := os.MkdirAll(path, 0755)
	if err != nil {
		if broken := BrokenTargetLinkError(path); broken != nil {
			return broken
		}
	}
	return err
}

// SyncTargetMerge performs merge mode sync - creates symlinks for each skill individually
// while preserving target-specific skills.
// Supports nested skills: source path "personal/writing/email" becomes target symlink "personal__writing__email"
// If force is true, local copies will be replaced with symlinks. Copies that copy
// mode made and nobody edited since (the manifest checksum still matches) are replaced too.
func SyncTargetMerge(name string, target config.TargetConfig, sourcePath string, dryRun, force bool, projectRoot string) (*MergeResult, error) {
	skills, err := DiscoverSourceSkills(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills: %w", err)
	}
	return SyncTargetMergeWithSkills(name, target, skills, sourcePath, dryRun, force, projectRoot)
}

// SyncTargetMergeWithSkills is like SyncTargetMerge but accepts pre-discovered skills,
// avoiding redundant filesystem walks when syncing multiple targets.
// sourcePath is the skills source directory, used to detect symlink-mode targets.
func SyncTargetMergeWithSkills(name string, target config.TargetConfig, allSkills []DiscoveredSkill, sourcePath string, dryRun, force bool, projectRoot string) (*MergeResult, error) {
	return SyncTargetMergeWithSkillsOptions(name, target, allSkills, sourcePath, dryRun, force, projectRoot, MergeOptions{
		IgnorePatterns: DefaultFileIgnorePatterns(),
	})
}

// MergeOptions controls merge-mode sync behavior.
type MergeOptions struct {
	// IgnorePatterns are the effective copy-mode patterns, used to recognize
	// an unedited copy that copy mode left behind.
	IgnorePatterns []string
}

// SyncTargetMergeWithSkillsOptions is SyncTargetMergeWithSkills with options.
func SyncTargetMergeWithSkillsOptions(name string, target config.TargetConfig, allSkills []DiscoveredSkill, sourcePath string, dryRun, force bool, projectRoot string, opts MergeOptions) (*MergeResult, error) {
	sc := target.SkillsConfig()
	result := &MergeResult{}
	if !sc.IsEnabled() {
		return result, nil
	}
	// Checked against sourcePath (root dir), not per-skill paths — all skills
	// are children of sourcePath so the result is the same for every skill.
	relative := shouldUseRelative(projectRoot, sourcePath, sc.Path)

	// Convert from symlink mode if needed, auto-create if missing.
	dirCreated, err := ensureRealTargetDir(sc.Path, sourcePath, "merge", dryRun)
	if err != nil {
		return nil, err
	}
	if dirCreated {
		result.DirCreated = sc.Path
	}
	// When dry-run would create the directory, suppress per-skill diagnostic
	// messages (they flood the terminal). Counts are still populated.
	quietDryRun := dirCreated && dryRun

	resolution, err := ResolveTargetSkillsForTarget(name, target.SkillsConfig(), allSkills)
	if err != nil {
		return nil, err
	}
	printResolutionSummary(resolution)
	result.UnmatchedIncludes = resolution.UnmatchedIncludes

	manifest, err := ReadManifest(sc.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	taken := resolution.ValidTargetNames()
	for _, resolved := range resolution.Skills {
		skill := resolved.Skill
		activeName, targetSkillPath, err := selectActiveTargetNameForSync("merge", sc.Path, resolved, taken, manifest, opts.IgnorePatterns, dryRun)
		if err != nil {
			return nil, err
		}
		// Check if skill exists in target
		_, err = os.Lstat(targetSkillPath)
		if err == nil {
			// Something exists at target path
			if utils.IsSymlinkOrJunction(targetSkillPath) {
				// It's a symlink/junction - check if it points to source
				matches, err := MergeLinkMatches(targetSkillPath, skill.SourcePath)
				if err != nil {
					return nil, fmt.Errorf("failed to resolve link target for %s: %w", activeName, err)
				}
				if matches {
					rawDest, _ := os.Readlink(targetSkillPath)
					if !linkNeedsReformat(rawDest, relative) {
						// Already correctly linked with correct format
						result.Linked = append(result.Linked, activeName)
						continue
					}
					// Correct target but wrong format (abs↔rel) — recreate
					if !dryRun {
						if err := reformatLink(targetSkillPath, skill.SourcePath, relative, sourcePath); err != nil {
							return nil, fmt.Errorf("failed to reformat link for %s: %w", activeName, err)
						}
					}
					result.Updated = append(result.Updated, activeName)
					continue
				}

				// Symlink points elsewhere - broken or wrong. A same-name link from
				// another tool is kept, like a local copy, unless --force.
				if !force && !manifest.OwnsLink(activeName, targetSkillPath, sourcePath) {
					result.Skipped = append(result.Skipped, activeName)
					continue
				}
				if dryRun {
					if !quietDryRun {
						fmt.Fprintf(DiagOutput, "[dry-run] Would fix symlink: %s\n", activeName)
					}
				} else {
					os.Remove(targetSkillPath)
					if err := createLink(targetSkillPath, skill.SourcePath, relative, sourcePath); err != nil {
						return nil, fmt.Errorf("failed to create link for %s: %w", activeName, err)
					}
				}
				result.Updated = append(result.Updated, activeName)
			} else {
				// It's a real directory
				if force || manifest.OwnsCopy(activeName, targetSkillPath, opts.IgnorePatterns) {
					// Force, or an unedited copy left by copy mode: replace it with a symlink
					if HoldsSource(targetSkillPath, skill.SourcePath) {
						return nil, fmt.Errorf("target entry %s holds the source of that skill: %s", targetSkillPath, apartAdvice)
					}
					if dryRun {
						if !quietDryRun {
							fmt.Fprintf(DiagOutput, "[dry-run] Would replace local copy: %s\n", activeName)
						}
					} else {
						err := replaceWithLink(targetSkillPath, func() error {
							return createLink(targetSkillPath, skill.SourcePath, relative, sourcePath)
						})
						if err != nil {
							return nil, fmt.Errorf("failed to replace local copy %s with a link: %w", activeName, err)
						}
					}
					result.Updated = append(result.Updated, activeName)
				} else {
					// Preserve local skill
					result.Skipped = append(result.Skipped, activeName)
				}
			}
		} else if os.IsNotExist(err) {
			// Doesn't exist - create link
			if dryRun {
				if !quietDryRun {
					fmt.Fprintf(DiagOutput, "[dry-run] Would create link: %s -> %s\n", targetSkillPath, skill.SourcePath)
				}
			} else {
				if err := createLink(targetSkillPath, skill.SourcePath, relative, sourcePath); err != nil {
					return nil, fmt.Errorf("failed to create link for %s: %w", activeName, err)
				}
			}
			result.Linked = append(result.Linked, activeName)
		} else {
			return nil, fmt.Errorf("failed to check target skill %s: %w", activeName, err)
		}
	}

	// Write manifest (additive: merge with existing entries)
	if !dryRun {
		for _, name := range result.Linked {
			manifest.Managed[name] = manifestSymlink
		}
		for _, name := range result.Updated {
			manifest.Remove(name) // drops what copy mode recorded for a copy that is now a link
			manifest.Managed[name] = manifestSymlink
		}
		// Skipped items are NOT added — they are user-local copies
		WriteManifest(sc.Path, manifest) //nolint:errcheck
	}

	return result, nil
}

// parkedPath is where replaceWithLink waits with the folder at path. The name is
// a fixed length because the entry's own name may already be near the filesystem limit.
func parkedPath(path string) string {
	return filepath.Join(filepath.Dir(path), fmt.Sprintf(".skillshare-replaced-%x", sha256.Sum256([]byte(filepath.Base(path)))))
}

// replaceWithLink swaps the real folder at path for a link. The folder waits
// beside it until link has run, so a failed link leaves the folder as it was.
func replaceWithLink(path string, link func() error) error {
	parked := parkedPath(path)
	// A leftover may be the only copy if an earlier run died before it could restore it.
	if _, err := os.Lstat(parked); err == nil {
		return fmt.Errorf("%s is left from an earlier replacement; move or delete it, then sync again", parked)
	}
	if err := os.Rename(path, parked); err != nil {
		return err
	}
	if err := link(); err != nil {
		os.Remove(path)
		if rbErr := os.Rename(parked, path); rbErr != nil {
			return fmt.Errorf("%w (the local copy is kept at %s: %v)", err, parked, rbErr)
		}
		return err
	}
	return os.RemoveAll(parked)
}

// PruneResult holds the result of a prune operation
type PruneResult struct {
	Removed   []string // Items that were removed
	Warnings  []string // Items that were kept with warnings
	LocalDirs []string // User-created entries (directories or links) not managed by skillshare
	Held      []string // Orphan copies kept because sync left a skill out for its link
}

// PruneOptions holds parameters for PruneOrphanLinks / PruneOrphanCopies.
type PruneOptions struct {
	SharedTargets []config.SkillTargetIdentity
	Agent         string
	ProjectScope  bool
	TargetPath    string
	SourcePath    string
	Skills        []DiscoveredSkill // pre-discovered; if nil, will be discovered from SourcePath
	Include       []string
	Exclude       []string
	TargetNaming  string
	TargetName    string
	DryRun        bool
	Force         bool
	// ManagedOnly removes only entries that are provably skillshare's: broken
	// links into the source and manifest-tracked links and directories. The name
	// heuristic is skipped. For directories that are not a configured target's
	// own path.
	ManagedOnly bool
}

// PruneOrphanLinks removes target entries that are no longer managed by sync.
// This includes:
// 1. Source-linked entries excluded by include/exclude filters (remove from target)
// 2. Orphan links/directories that no longer exist in source
// 3. Unknown local directories and live links skillshare never created (kept, reported as local)
// A link that still resolves into the source is only removed when the manifest
// records it (or force is set), so links created outside skillshare survive.
func PruneOrphanLinks(targetPath, sourcePath string, include, exclude []string, targetName, targetNaming string, dryRun, force bool) (*PruneResult, error) {
	allSourceSkills, err := DiscoverSourceSkills(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills for pruning: %w", err)
	}
	return PruneOrphanLinksWithSkills(PruneOptions{
		TargetPath:   targetPath,
		SourcePath:   sourcePath,
		Skills:       allSourceSkills,
		Include:      include,
		Exclude:      exclude,
		TargetNaming: targetNaming,
		TargetName:   targetName,
		DryRun:       dryRun,
		Force:        force,
	})
}

// PruneOrphanLinksWithSkills is like PruneOrphanLinks but accepts pre-discovered skills
// via PruneOptions, avoiding redundant filesystem walks.
func PruneOrphanLinksWithSkills(opts PruneOptions) (*PruneResult, error) {
	targetPath := opts.TargetPath
	sourcePath := opts.SourcePath
	allSourceSkills := opts.Skills
	include := opts.Include
	exclude := opts.Exclude
	targetNaming := opts.TargetNaming
	targetName := opts.TargetName
	dryRun := opts.DryRun
	force := opts.Force
	result := &PruneResult{}

	// Read manifest for managed-directory detection (may be empty/absent)
	manifest, _ := ReadManifest(targetPath)
	manifestChanged := false

	resolution, err := ResolveTargetSkillsForTarget(targetName, config.ResourceTargetConfig{
		SharedTargets: opts.SharedTargets,
		Agent:         opts.Agent,
		ProjectScope:  opts.ProjectScope,
		Path:          targetPath,
		TargetNaming:  targetNaming,
		Include:       include,
		Exclude:       exclude,
	}, allSourceSkills)
	if err != nil {
		return nil, err
	}

	validTargetNames := resolution.NamesToKeep("merge", targetPath, manifest)
	legacyNames := resolution.LegacyNames("merge", targetPath, manifest)
	naming := config.EffectiveTargetNaming(targetNaming)
	empty := NewEmptySources(targetPath, sourcePath, manifest)
	empty.force = force
	// Scan target directory
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil // Target doesn't exist, nothing to prune
		}
		return nil, fmt.Errorf("failed to read target directory: %w", err)
	}

	for _, entry := range entries {
		name := entry.Name()

		// Skip hidden files unless skillshare manages them
		if manifest.SkipsHidden(name) {
			continue
		}

		entryPath := filepath.Join(targetPath, name)
		info, err := os.Lstat(entryPath)
		if err != nil {
			continue
		}

		// Check if this entry is still valid
		if validTargetNames[name] {
			continue // Still exists in source, keep it
		}
		if _, keepLegacy := legacyNames[name]; keepLegacy {
			continue // Still exists in source, keep it
		}

		// Entry is orphan - determine if we should remove it
		shouldRemove := false
		reason := ""
		_, inManifest := manifest.Managed[name]

		if utils.IsSymlinkOrJunction(entryPath) {
			verdict := OrphanLink(entryPath, sourcePath, inManifest, force)
			switch {
			case verdict.RemoveReason != "":
				shouldRemove = true
				reason = verdict.RemoveReason
			case verdict.KeptWarning != "":
				// A replacement we keep must not be claimed on the next sync.
				if inManifest {
					manifest.Remove(name)
					manifestChanged = true
				}
				result.Warnings = append(result.Warnings, name+": "+verdict.KeptWarning)
				continue
			default:
				// Keep it, like the directory branch below.
				result.LocalDirs = append(result.LocalDirs, name)
				continue
			}
		} else if info.IsDir() {
			// Check manifest first (most reliable)
			if HoldsSource(entryPath, sourcePath) {
				result.LocalDirs = append(result.LocalDirs, name) // a source kept inside the target
			} else if inManifest {
				if !force && result.keepEditedCopy(manifest, name, entryPath) {
					continue
				}
				shouldRemove = true
				reason = "orphan skillshare-managed directory (manifest)"
			} else if naming == "flat" && !opts.ManagedOnly && (utils.HasNestedSeparator(name) || utils.IsTrackedRepoDir(name)) {
				// The name looks like skillshare's flat naming (team__x, _repo), but the
				// manifest does not record it. A folder the user named that way is not
				// skillshare's to delete, so only --force removes it.
				if force {
					shouldRemove = true
					reason = "orphan skillshare-named directory (force)"
				} else {
					result.Warnings = append(result.Warnings,
						fmt.Sprintf("%s: named like a skillshare folder but not in its manifest, kept (delete it yourself, or sync with --force)", name))
					result.LocalDirs = append(result.LocalDirs, name)
				}
			} else {
				// User-created local directory — record but don't warn
				result.LocalDirs = append(result.LocalDirs, name)
			}
		}

		if shouldRemove && !empty.Keeps(name) {
			if dryRun {
				fmt.Fprintf(DiagOutput, "[dry-run] Would remove %s: %s\n", reason, entryPath)
			} else {
				if err := os.RemoveAll(entryPath); err != nil {
					result.Warnings = append(result.Warnings,
						fmt.Sprintf("%s: failed to remove: %v", name, err))
					continue
				}
			}
			result.Removed = append(result.Removed, name)
			// Track manifest changes for cleanup
			if inManifest {
				manifest.Remove(name)
				manifestChanged = true
			}
		}
	}

	for _, w := range empty.Warnings() {
		result.Warnings = append(result.Warnings, targetName+": "+w)
	}

	// Write back manifest if entries were removed (skip in dry-run)
	if manifestChanged && !dryRun {
		WriteManifest(targetPath, manifest) //nolint:errcheck
	}

	return result, nil
}

// NameCollision represents a conflict where multiple skills share the same name
type NameCollision struct {
	Name  string   // The conflicting SKILL.md name
	Paths []string // All paths that have this name
}

// CheckNameCollisions detects skills with duplicate names in SKILL.md.
// Returns a list of collisions (skills that share the same name).
func CheckNameCollisions(skills []DiscoveredSkill) []NameCollision {
	// Map: skill name -> list of paths
	nameMap := make(map[string][]string)

	for _, skill := range skills {
		// Parse the actual name from SKILL.md
		name, err := utils.ParseSkillName(skill.SourcePath)
		if err != nil || name == "" {
			continue // Skip if we can't parse or no name
		}
		nameMap[name] = append(nameMap[name], skill.RelPath)
	}

	// Find collisions (names with multiple paths)
	var collisions []NameCollision
	for name, paths := range nameMap {
		if len(paths) > 1 {
			collisions = append(collisions, NameCollision{
				Name:  name,
				Paths: paths,
			})
		}
	}

	return collisions
}

// TargetCollision holds name collisions that affect a specific target after filtering.
type TargetCollision struct {
	TargetName string
	Collisions []NameCollision
}

// CheckNameCollisionsForTargets checks name collisions both globally and per-target.
// Global collisions are computed on the unfiltered skill set.
// Per-target collisions apply each target's include/exclude filters first, then check.
// Symlink-mode targets are skipped (filters don't apply).
func CheckNameCollisionsForTargets(
	skills []DiscoveredSkill,
	targets map[string]config.TargetConfig,
) (global []NameCollision, perTarget []TargetCollision) {
	global = CheckNameCollisions(skills)

	for name, target := range targets {
		sc := target.SkillsConfig()
		if sc.Mode == "symlink" || !sc.IsEnabled() {
			continue
		}
		// In flat naming mode without filters, per-target collisions are
		// identical to the global check — skip the redundant resolution.
		naming := config.EffectiveTargetNaming(sc.TargetNaming)
		if naming == "flat" && len(sc.Include) == 0 && len(sc.Exclude) == 0 {
			continue
		}
		resolution, err := ResolveTargetSkillsForTarget(name, sc, skills)
		if err != nil {
			continue
		}
		if len(resolution.Collisions) > 0 {
			perTarget = append(perTarget, TargetCollision{
				TargetName: name,
				Collisions: resolution.Collisions,
			})
		}
	}

	return global, perTarget
}

// PerSkillTargets returns the targets that sync each skill on its own: all but
// symlink mode, set or inherited from defaultMode, which links the source whole.
func PerSkillTargets(targets map[string]config.TargetConfig, defaultMode string) map[string]config.TargetConfig {
	out := make(map[string]config.TargetConfig, len(targets))
	for name, t := range targets {
		if !isSymlinkMode(t, defaultMode) {
			out[name] = t
		}
	}
	return out
}

// SharedNameWarnings returns one line per target and name that two or more of
// the target's skills want, sorted by target. Sync gives those skills their
// full path names; when their name: is the same too, a tool that loads skills
// by name may still load only one. A symlink-mode target holds the source as
// it is, so it gets none.
func SharedNameWarnings(skills []DiscoveredSkill, targets map[string]config.TargetConfig, defaultMode string) []string {
	var warnings []string
	for _, s := range SharedNames(skills, targets, defaultMode) {
		warnings = append(warnings, s.Warning())
	}
	return warnings
}

// SharedName is a name that skills share on a target, so they sync under their
// full path names instead.
type SharedName struct {
	Target string   `json:"target"`
	Name   string   `json:"name"`
	Paths  []string `json:"paths"`
	// SameName is set when the skills' name: fields match, so a tool that loads
	// skills by name still sees them as one.
	SameName bool `json:"same_name"`
}

// Warning renders the shared name as one line of CLI output.
func (s SharedName) Warning() string {
	paths := strings.Join(s.Paths[:len(s.Paths)-1], ", ") + " and " + s.Paths[len(s.Paths)-1]
	if s.SameName {
		return fmt.Sprintf("%s: %s share the name %s; they sync under their full path names, and a tool that loads skills by name may load only one", s.Target, paths, s.Name)
	}
	return fmt.Sprintf("%s: %s would both sync as %s; they sync under their full path names", s.Target, paths, s.Name)
}

// SharedNames returns the names skills share on each target that syncs skills
// one by one, sorted by target.
func SharedNames(skills []DiscoveredSkill, targets map[string]config.TargetConfig, defaultMode string) []SharedName {
	_, perTarget := CheckNameCollisionsForTargets(skills, PerSkillTargets(targets, defaultMode))
	slices.SortFunc(perTarget, func(a, b TargetCollision) int { return strings.Compare(a.TargetName, b.TargetName) })
	sourceOf := make(map[string]string, len(skills))
	for _, s := range skills {
		sourceOf[s.RelPath] = s.SourcePath
	}
	var shared []SharedName
	for _, tc := range perTarget {
		for _, c := range tc.Collisions {
			names := make(map[string]bool, len(c.Paths))
			for _, p := range c.Paths {
				name, _ := utils.ParseSkillName(sourceOf[p])
				names[name] = true
			}
			shared = append(shared, SharedName{Target: tc.TargetName, Name: c.Name, Paths: c.Paths, SameName: len(names) == 1})
		}
	}
	return shared
}

// CheckStatusMerge checks the status of a target in merge mode
func CheckStatusMerge(targetPath, sourcePath string, ignorePatterns ...string) (TargetStatus, int, int) {
	// Returns: status, linked count, local count

	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return StatusNotExist, 0, 0
		}
		return StatusUnknown, 0, 0
	}

	if status, done := rootLinkStatus(targetPath, sourcePath, info); done {
		return status, 0, 0
	}

	// Count linked vs local skills
	linkedCount := 0
	localCount := 0

	manifest, _ := ReadManifest(targetPath)
	absSource, _ := filepath.Abs(sourcePath)
	entries, _ := os.ReadDir(targetPath)
	var scan localClassifier
	for _, entry := range entries {
		if manifest.SkipsHidden(entry.Name()) {
			continue
		}
		skillPath := filepath.Join(targetPath, entry.Name())

		if utils.IsSymlinkOrJunction(skillPath) {
			// A link into the source is synced; any other link is not the user's
			// skill to collect (ClassifyLocal: another tool's, or broken).
			if linksIntoSource(skillPath, absSource) {
				linkedCount++
			}
		} else {
			items, _ := scan.localSkillsInEntry(targetPath, entry.Name(), sourcePath, "merge", manifest, ignorePatterns)
			localCount += len(items)
		}
	}

	if linkedCount > 0 {
		return StatusMerged, linkedCount, localCount
	}

	return StatusHasFiles, 0, localCount
}
