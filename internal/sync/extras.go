package sync

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/projectdir"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ExtraResult holds the result of an extras sync operation.
type ExtraResult struct {
	Preserved    int           // Skipped files whose identical local content was kept
	Explained    int           // Skipped files a warning names; force does not help
	Synced       int           // Files synced (new + already correct)
	Skipped      int           // Files skipped (local conflict, no --force)
	Pruned       int           // Orphan files removed
	Errors       []string      // Non-fatal error messages
	Warnings     []string      // Non-fatal warnings (e.g. flatten collisions)
	FileWarnings []FileWarning // Structured single-file warnings for API consumers

	planned *string // a dry run of a block or import: the target's new content, nil when unchanged
}

// reservedMetadataFile is skillshare's per-directory install-tracking store
// (mirrors install.MetadataFileName, duplicated here to avoid an import cycle).
// It is internal bookkeeping, not user content, so it must never be synced or
// transformed into a target directory.
const reservedMetadataFile = ".metadata.json"

// DiscoverExtraFiles recursively walks sourcePath and returns relative paths
// of all regular files. Directories named ".git" and skillshare's reserved
// .metadata.json bookkeeping file are skipped. Results are sorted for
// deterministic output.
func DiscoverExtraFiles(sourcePath string) ([]string, error) {
	return discoverExtraFiles(sourcePath, false)
}

func discoverExtraFiles(sourcePath string, strict bool) ([]string, error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("extras source directory does not exist: %s", sourcePath)
		}
		return nil, fmt.Errorf("failed to stat extras source: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("extras source is not a directory: %s", sourcePath)
	}

	walkRoot, err := resolveLinkRoot(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve extras source: %w", err)
	}

	var files []string
	err = filepath.Walk(walkRoot, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			if strict {
				return walkErr
			}
			return nil // skip inaccessible paths
		}
		if fi.IsDir() {
			if fi.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if fi.Name() == reservedMetadataFile {
			return nil // skillshare's internal tracking store, never sync it
		}
		rel, relErr := filepath.Rel(walkRoot, path)
		if relErr != nil {
			if strict {
				return relErr
			}
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk extras source: %w", err)
	}

	sort.Strings(files)
	return files, nil
}

// ExtraSyncOptions holds the run flags of one extras sync or collect.
type ExtraSyncOptions struct {
	CheckDir    config.ExtraDirectoryCheck
	extraName   string
	ResolvePath func(string) string // resolves sibling target directories
	DryRun      bool
	Force       bool
	// ProjectRoot decides relative links; empty in global mode.
	ProjectRoot string
	previewed   map[string]bool // see ExtraRunOptions.Previewed
}

// A nested output can pass through a directory link below the checked target.
func (o ExtraSyncOptions) checkOutput(target, rel string) error {
	if o.CheckDir == nil {
		return nil
	}
	if filepath.Dir(rel) != "." {
		if err := o.CheckDir(o.extraName, filepath.Join(target, filepath.Dir(rel)), false); err != nil {
			return err
		}
	}
	// A forced transform can replace a whole directory with one output file.
	if o.Force {
		path := filepath.Join(target, rel)
		if info, err := os.Lstat(path); err == nil && info.IsDir() && !utils.IsLinkMode(path, info.Mode()) {
			return o.CheckDir(o.extraName, path, true)
		}
	}
	return nil
}

// syncExtraDir synchronises the files of a directory extra from sourcePath
// into targetPath, the resolved path of target.
//
// Supported modes:
//   - "merge" (default): per-file symlink from target to source
//   - "copy":            per-file copy
//   - "symlink":         entire directory symlink
//
// When spec is non-nil, the sync is routed through syncExtraTransform
// (transform/extension mode). Only the source files that pass target's include
// and exclude (see FilterExtraFiles) are synced; files filtered out count as
// absent, so merge prunes their links like links to deleted source files.
// When opts.DryRun is true the function counts what would happen but makes no
// filesystem changes.
func syncExtraDir(sourcePath, targetPath, mode string, target config.ExtraTargetConfig, spec *ExtensionSpec, opts ExtraSyncOptions) (*ExtraResult, error) {
	if err := checkSourceApart(targetPath, sourcePath, mode == "symlink"); err != nil {
		return nil, err
	}
	if mode != "symlink" {
		if err := checkExtraOverlap(targetPath, sourcePath); err != nil {
			return nil, err
		}
	}
	if spec != nil {
		// Transform extensions emit generated files into the target, so only
		// copy semantics apply. Reject merge/symlink here so the API and the
		// CLI (validateExtensionMode) enforce the same contract.
		if mode != "" && mode != "copy" {
			return nil, fmt.Errorf("extension %q requires copy mode, got %q", spec.Name, mode)
		}
		return syncExtraTransform(sourcePath, targetPath, target, spec, opts)
	}
	if mode == "" {
		mode = "merge"
	}
	if target.Flatten && mode == "symlink" {
		return nil, fmt.Errorf("flatten cannot be used with symlink mode")
	}
	if mode == "symlink" && (len(target.Include) > 0 || len(target.Exclude) > 0) {
		return nil, fmt.Errorf("include and exclude cannot be used with symlink mode")
	}

	switch mode {
	case "symlink":
		return syncExtraSymlinkMode(sourcePath, targetPath, opts.DryRun, opts.Force, opts.ProjectRoot)
	case "merge", "copy":
		return syncExtraPerFile(sourcePath, targetPath, mode, target, opts)
	default:
		return nil, fmt.Errorf("unsupported extras sync mode: %q", mode)
	}
}

// syncExtraTransform applies an extension to every source file and writes the
// transformed output into targetPath using copy semantics. Output files are
// renamed per spec.OutputExt. It does not prune output-looking orphans because
// copy targets do not carry ownership metadata.
func syncExtraTransform(sourcePath, targetPath string, target config.ExtraTargetConfig, spec *ExtensionSpec, opts ExtraSyncOptions) (*ExtraResult, error) {
	dryRun, force := opts.DryRun, opts.Force
	result := &ExtraResult{}

	files, warnings, err := DiscoverExtraTargetFiles(sourcePath, "", target)
	if err != nil {
		return nil, err
	}
	result.Warnings = warnings
	absSrc, err := filepath.Abs(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve source path: %w", err)
	}
	left, err := leaveSymlinkMode(targetPath, sourcePath, "copy", dryRun)
	if err != nil {
		return nil, err
	}
	if !left {
		if err := BrokenTargetLinkError(targetPath); err != nil {
			return nil, err
		}
	}

	// The outputs are recorded in the target's manifest, so a later switch to
	// symlink mode can tell them from the user's own files.
	copies := loadCopyTracker(targetPath)
	outputs := extraOutputs(files, target.Flatten, spec.OutputExt)
	copies.followNames(outputs, sourcePath, dryRun)
	if !dryRun {
		defer func() {
			if shouldUseRelative(opts.ProjectRoot, sourcePath, targetPath) {
				copies.recordRelative(sourcePath)
			}
			if err := copies.save(); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to update manifest: %v", err))
			}
		}()
	}

	if dryRun {
		at := target
		at.Path = targetPath
		defer claimPreviewed(opts.previewed, sourcePath, at, "copy", spec.OutputExt, force, files)
	}
	seen := make(map[string]string) // final output path → first source
	for _, rel := range files {
		srcFile := filepath.Join(absSrc, rel)
		tgtRel, prev := ExtraOutputRel(rel, target.Flatten, spec.OutputExt, seen)
		if prev != "" {
			kind := "transform"
			if target.Flatten {
				kind = "flatten"
			}
			result.Skipped++
			result.Explained++
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("%s conflict: %s skipped (%s is taken by %s)", kind, rel, tgtRel, prev))
			continue
		}
		tgtFile := filepath.Join(targetPath, tgtRel)
		if err := opts.checkOutput(targetPath, tgtRel); err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		if force && !left && HoldsSource(tgtFile, srcFile) {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %s is the source file itself, which the converted file would overwrite", rel, tgtFile))
			continue
		}

		if dryRun && !left {
			if err := result.previewExtraParent(tgtFile); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: create target dir: %v", rel, err))
				continue
			}
		}

		// Dry-run reports the outcome without spawning the extension and without
		// touching the filesystem. The transformed output can only be produced by
		// a subprocess, and a preview must never execute arbitrary extension code,
		// so content can't be compared here. An output that is unchanged since a
		// sync recorded it, as is its source, counts as synced. Any other real file
		// or directory, or a link of the user's own, is conservatively reported as a
		// conflict requiring --force — matching the non-dry-run skip path below —
		// while a missing target, a leftover symlink or copy made in place of one,
		// or --force would be (re)written and counts as synced.
		if dryRun {
			// An extra that runs before this one may replace what is there.
			ours := !opts.previewed[previewedKey(tgtFile)] && (copies.convertedMatches(tgtRel, srcFile) || copies.freeLinkCopy(tgtRel, sourcePath))
			if info, lstatErr := os.Lstat(tgtFile); lstatErr == nil && !left && !force && !ours &&
				(!utils.IsLinkMode(tgtFile, info.Mode()) || KeepsLink(tgtFile, sourcePath, srcFile)) {
				result.Skipped++
			} else {
				result.Synced++
			}
			continue
		}

		env := map[string]string{
			"SS_SRC_PATH":   srcFile,
			"SS_REL_PATH":   rel,
			"SS_TARGET_DIR": targetPath,
			"SS_MODE":       "sync",
		}

		out, runErr := runExtension(spec, srcFile, env)
		if runErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", rel, runErr))
			continue
		}

		// Conflict/force contract, mirroring syncOneExtraFile copy semantics:
		// only leftover symlinks auto-replace; real files, directories and links
		// that lead elsewhere are never replaced without --force.
		if info, lstatErr := os.Lstat(tgtFile); lstatErr == nil {
			switch {
			case utils.IsLinkMode(tgtFile, info.Mode()):
				if KeepsLink(tgtFile, sourcePath, srcFile) {
					if !force {
						result.Skipped++
						continue
					}
					if bErr := backupExtraDrift(tgtFile, ""); bErr != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", rel, bErr))
						continue
					}
				}
				// Leftover symlink from a different mode: safe to replace.
				// os.Remove drops the link itself without following it.
				if rmErr := os.Remove(tgtFile); rmErr != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: failed to remove conflicting symlink: %v", rel, rmErr))
					continue
				}
			case info.IsDir():
				// A real directory is never silently destroyed; require --force,
				// then replace it wholesale with the generated file.
				if !force {
					result.Skipped++
					continue
				}
				if bErr := backupExtraFolder(tgtFile); bErr != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", rel, bErr))
					continue
				}
				if rmErr := os.RemoveAll(tgtFile); rmErr != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: failed to remove conflicting directory: %v", rel, rmErr))
					continue
				}
			default:
				// Regular file: idempotent if identical, otherwise needs --force,
				// except for a leftover copy that stood in for a link.
				if existing, readErr := os.ReadFile(tgtFile); readErr == nil && bytes.Equal(existing, out) {
					copies.record(tgtRel, sourcePath)
					copies.recordSource(tgtRel, srcFile)
					result.Synced++
					continue
				}
				if !force && !copies.freeLinkCopy(tgtRel, sourcePath) {
					result.Skipped++
					continue
				}
				// WriteFile overwrites the file in place below.
				if !copies.owns(tgtRel) {
					if bErr := backupExtraDrift(tgtFile, ""); bErr != nil {
						result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", rel, bErr))
						continue
					}
				}
			}
		}

		if mkErr := os.MkdirAll(filepath.Dir(tgtFile), 0755); mkErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: create target dir: %v", rel, mkErr))
			continue
		}
		if wErr := os.WriteFile(tgtFile, out, 0644); wErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: write target: %v", rel, wErr))
			continue
		}
		copies.record(tgtRel, sourcePath)
		copies.recordSource(tgtRel, srcFile)
		result.Synced++
	}
	if !dryRun {
		followFolderCases(sourcePath, targetPath, outputs, copies)
	}

	return result, nil
}

// Where the target of a symlink-mode extra stands, as sync judges it.
const (
	ExtraLinkSynced    = "synced"           // a link to the source
	ExtraLinkMissing   = "missing"          // nothing there yet
	ExtraLinkElsewhere = "linked elsewhere" // a link to another path
	ExtraLinkNotLink   = "not a symlink"    // a real file or folder; --force replaces it only when it holds nothing but what sync placed
	// ExtraFolderHoldsOwnFiles is a real folder that holds files skillshare did
	// not place: not replaced, even with --force.
	ExtraFolderHoldsOwnFiles = "holds files skillshare did not place"
)

// ExtraDirLinkState reports where the target of a symlink-mode extra stands.
// Symlink mode links the whole folder, so only the target itself is checked;
// a file read through a correct link is the source file, not a change.
func ExtraDirLinkState(sourcePath, targetPath string) string {
	info, err := os.Lstat(targetPath)
	if err != nil {
		return ExtraLinkMissing
	}
	if !utils.IsLinkMode(targetPath, info.Mode()) {
		return ExtraLinkNotLink
	}
	if !LinksTo(targetPath, sourcePath) {
		return ExtraLinkElsewhere
	}
	return ExtraLinkSynced
}

// CanRepairExtraDirLink reports whether plain sync can replace a link
// pointing to the project's former location after a folder move.
func CanRepairExtraDirLink(sourcePath, targetPath string) bool {
	return brokenFormerLink(sourcePath, targetPath)
}

func brokenFormerLink(sourcePath, targetPath string) bool {
	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		return false
	}
	old := projectdir.BeforeMove(sourcePath)
	return old != "" && LinksTo(targetPath, old)
}

// OwnExtraFiles lists what sits in dir that a directory extra synced from
// sourceDir did not place, stopping after limit entries when limit > 0. Placed
// are links into sourceDir, the manifest, copies the manifest records and the
// user has not edited (extension outputs, copies made for merge mode), and
// copies still equal to a source file at the same path or, as flatten places
// them, with the same name. A dir that is a file is listed whole.
func OwnExtraFiles(dir, sourceDir string, limit int) ([]string, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{dir}, nil
	}
	copies := loadCopyTracker(dir)
	var byName map[string][]string // source files by base name, for flatten
	placed := func(rel, path string) bool {
		if rel == ManifestFile || copies.owns(rel) || contentEqual(filepath.Join(sourceDir, rel), path) {
			return true
		}
		if byName == nil {
			files, _ := DiscoverExtraFiles(sourceDir)
			byName = extraFilesByName(files)
		}
		for _, f := range byName[filepath.Base(rel)] {
			if contentEqual(filepath.Join(sourceDir, f), path) {
				return true
			}
		}
		return false
	}
	var own []string
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if utils.IsLinkMode(path, info.Mode()) {
			if dest, err := utils.ResolveLinkTarget(path); err == nil && within(dest, sourceDir) {
				return nil
			}
		} else if info.Mode().IsRegular() && placed(rel, path) {
			return nil
		}
		own = append(own, filepath.ToSlash(rel))
		if limit > 0 && len(own) >= limit {
			return filepath.SkipAll
		}
		return nil
	})
	return own, err
}

// syncExtraSymlinkMode symlinks the entire source directory to the target path.
func syncExtraSymlinkMode(sourcePath, targetPath string, dryRun, force bool, projectRoot string) (*ExtraResult, error) {
	result := &ExtraResult{}

	absSrc, err := filepath.Abs(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve source path: %w", err)
	}

	switch ExtraDirLinkState(absSrc, targetPath) {
	case ExtraLinkSynced:
		dest, _ := os.Readlink(targetPath)
		relative := shouldUseRelative(projectRoot, absSrc, targetPath)
		// Correct target but wrong format (abs↔rel) — recreate
		if !dryRun && linkNeedsReformat(dest, relative) && !goesThrough(absSrc, targetPath) {
			if err := reformatLink(targetPath, absSrc, relative); err != nil {
				return nil, fmt.Errorf("failed to reformat directory symlink: %w", err)
			}
		}
		result.Synced = 1
		return result, nil
	case ExtraLinkElsewhere:
		if !force && !CanRepairExtraDirLink(absSrc, targetPath) {
			result.Skipped = 1
			return result, nil
		}
		if !dryRun {
			if err := os.Remove(targetPath); err != nil {
				return nil, fmt.Errorf("failed to remove wrong symlink: %w", err)
			}
		}
	case ExtraLinkNotLink:
		if !force {
			result.Skipped = 1
			return result, nil
		}
		// Force replaces a folder of what skillshare placed, never the
		// user's own files.
		own, err := OwnExtraFiles(targetPath, absSrc, 4)
		if err != nil {
			return nil, err
		}
		if len(own) > 0 {
			if len(own) > 3 {
				own = append(own[:3], "…")
			}
			return nil, fmt.Errorf("%s holds files skillshare did not place (%s); move them out, then sync again", targetPath, strings.Join(own, ", "))
		}
		if !dryRun {
			if err := os.RemoveAll(targetPath); err != nil {
				return nil, fmt.Errorf("failed to replace %s: %w", targetPath, err)
			}
		}
	}

	if err := BrokenTargetLinkError(filepath.Dir(targetPath)); err != nil {
		return nil, err
	}
	if dryRun {
		result.Synced = 1
		return result, nil
	}

	if err := makeTargetDir(filepath.Dir(targetPath)); err != nil {
		return nil, fmt.Errorf("failed to create parent directory: %w", err)
	}
	relative := shouldUseRelative(projectRoot, absSrc, targetPath)
	if err := createLink(targetPath, absSrc, relative); err != nil {
		return nil, fmt.Errorf("failed to create directory symlink: %w", err)
	}
	result.Synced = 1
	return result, nil
}

// syncExtraPerFile handles merge (symlink) and copy modes on a per-file basis.
// Merge copies instead when file links are unavailable; those copies are
// tracked so later syncs keep them updated and pruned like links.
func syncExtraPerFile(sourcePath, targetPath, mode string, target config.ExtraTargetConfig, opts ExtraSyncOptions) (*ExtraResult, error) {
	dryRun, force, projectRoot := opts.DryRun, opts.Force, opts.ProjectRoot
	result := &ExtraResult{}

	files, warnings, err := DiscoverExtraTargetFiles(sourcePath, "", target)
	if err != nil {
		return nil, err
	}
	absSrc, err := filepath.Abs(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve source path: %w", err)
	}
	left, err := leaveSymlinkMode(targetPath, sourcePath, mode, dryRun)
	if err != nil {
		return nil, err
	}
	if !left {
		if err := BrokenTargetLinkError(targetPath); err != nil {
			return nil, err
		}
	}

	var copies *copyTracker
	if mode == "merge" {
		copies = loadCopyTracker(targetPath)
		if !canCreateFileLink() {
			mode = "copy"
			result.Warnings = append(result.Warnings, FileLinkFallbackWarning)
		}
	}
	result.Warnings = append(result.Warnings, warnings...)
	expected := extraOutputs(files, target.Flatten, "")
	if copies != nil {
		copies.followNames(expected, sourcePath, dryRun)
	}

	seen := make(map[string]string) // basename → original rel path (flatten only)

	// Compute once for entire batch — all files share the same source/target root.
	relative := shouldUseRelative(projectRoot, sourcePath, targetPath)

	for _, rel := range files {
		srcFile := filepath.Join(absSrc, rel)
		tgtRel := rel
		if target.Flatten {
			base := filepath.Base(rel)
			if prev, exists := seen[base]; exists {
				result.Skipped++
				result.Explained++
				result.Warnings = append(result.Warnings,
					fmt.Sprintf("flatten conflict: %s skipped (%s already synced from %s)", rel, base, prev))
				continue
			}
			seen[base] = rel
			tgtRel = base
		}
		tgtFile := filepath.Join(targetPath, tgtRel)
		if err := opts.checkOutput(targetPath, tgtRel); err != nil {
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		// A link to the folder at the target itself is up to date.
		if info, err := os.Stat(srcFile); mode == "copy" && err == nil && info.IsDir() && !HoldsSource(tgtFile, srcFile) {
			result.Skipped++
			result.Explained++
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("%s skipped: %s", rel, FolderLinkCopiedReason))
			continue
		}
		if left && dryRun {
			result.Synced++
			continue
		}

		// Remove a managed file before creating children at its former path.
		if copies != nil {
			parent, err := extraManagedParent(targetPath, sourcePath, tgtRel, copies)
			if err != nil {
				result.Errors = append(result.Errors, err.Error())
				continue
			}
			if parent != "" {
				if dryRun {
					result.Synced++
					continue
				}
				if err := os.Remove(parent); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("prune %s: %v", parent, err))
					continue
				}
				result.Pruned++
			}
		}

		if dryRun {
			if err := result.previewExtraParent(tgtFile); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: failed to create parent dir: %v", rel, err))
				continue
			}
		}
		if dryRun && force && opts.previewed[previewedKey(tgtFile)] && isRealFolder(tgtFile) {
			result.Synced++ // a conversion that runs before this extra replaces the folder
			continue
		}
		synced, skipped, syncErr := syncOneExtraFile(srcFile, tgtFile, sourcePath, mode, dryRun, force, relative, copies, tgtRel)
		if syncErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", rel, syncErr))
			continue
		}
		result.Synced += synced
		result.Skipped += skipped
		if skipped > 0 {
			if info, err := os.Lstat(tgtFile); err == nil && info.Mode().IsRegular() && contentEqual(srcFile, tgtFile) {
				result.Preserved += skipped
			} else if _, reason := ExtraFilePlace(srcFile, tgtFile, mode, false); reason == FolderBlocksReason {
				result.Explained += skipped
				result.Warnings = append(result.Warnings, fmt.Sprintf("%s skipped: %s", rel, reason))
			}
		}
	}

	if dryRun {
		at := target
		at.Path = targetPath
		defer claimPreviewed(opts.previewed, sourcePath, at, EffectiveMode(target.Mode), "", force, files)
	}
	if copies != nil {
		if !dryRun && relative {
			copies.recordRelative(sourcePath)
		}
		empty := NewEmptyExtraSources(targetPath, sourcePath)
		empty.force = force
		removed, pruneErrors := pruneExtraMerge(sourcePath, targetPath, expected, mode == "merge", copies, empty, dryRun)
		if dryRun {
			removed = firstPreviewed(opts.previewed, targetPath, removed)
		} else {
			followFolderCases(sourcePath, targetPath, expected, copies)
		}
		result.Pruned += len(removed)
		result.Errors = append(result.Errors, pruneErrors...)
		result.Warnings = append(result.Warnings, empty.Warnings()...)
	}

	return result, nil
}

// pruneExtraMerge removes what earlier merge syncs of sourcePath left in
// targetPath and expected no longer names: links, when links is set, and the
// copies that stood in for them. It returns their names; a dry run only names
// them. Copy targets do not carry ownership metadata, so sync must not delete
// local files there.
func pruneExtraMerge(sourcePath, targetPath string, expected map[string]bool, links bool, copies *copyTracker, empty *EmptySources, dryRun bool) (removed, errs []string) {
	// Never prune a target that leads to the source: that deletes source files.
	if utils.SameDir(targetPath, sourcePath) {
		return nil, nil
	}
	if links {
		removed, errs = pruneExtraOrphans(targetPath, sourcePath, expected, "merge", empty, dryRun)
		if dryRun {
			removed = append(removed, replacedParents(targetPath, sourcePath, expected, copies)...)
		}
	}
	// What another extra converted or copied shares this manifest, and this
	// extra does not own it. Its own earlier outputs, from before it stopped
	// using an extension, are pruned.
	current := expected
	expected = maps.Clone(expected)
	copies.keepOtherExtraOutputs(expected, sourcePath)
	for name, dir := range copies.movedFrom(sourcePath) {
		if !current[name] && !empty.keepsMoved(dir) {
			delete(expected, name)
		}
	}
	for key := range copies.m.Origins {
		expected[filepath.FromSlash(key)] = true
	}
	pruned, err := copies.pruneOrphans(expected, empty, dryRun)
	if err != nil {
		errs = append(errs, err.Error())
	}
	if !dryRun {
		for _, rel := range pruned {
			cleanEmptyParents(filepath.Dir(filepath.Join(targetPath, rel)), targetPath)
		}
		if err := copies.save(); err != nil {
			errs = append(errs, fmt.Sprintf("failed to update manifest: %v", err))
		}
	}
	removed = append(removed, pruned...)
	slices.Sort(removed)
	return slices.Compact(removed), errs
}

// followFolderCases gives a folder in targetPath whose name differs from the one
// in expected only in case its new name, where the disk takes both for one folder.
// One that holds anything but this extra's links and copies keeps its name.
func followFolderCases(sourcePath, targetPath string, expected map[string]bool, copies *copyTracker) {
	folders := make(map[string]bool)
	for name := range expected {
		for dir := filepath.Dir(name); dir != "." && !folders[dir]; dir = filepath.Dir(dir) {
			folders[dir] = true
		}
	}
	listed := make(map[string][]os.DirEntry)
	// Subfolders first, so that the files below have their new names.
	for _, dir := range slices.Backward(slices.Sorted(maps.Keys(folders))) {
		path := filepath.Join(targetPath, dir)
		parent, name := filepath.Dir(path), filepath.Base(path)
		if info, err := os.Lstat(path); err != nil || !info.IsDir() {
			continue
		}
		entries, ok := listed[parent]
		if !ok {
			entries, _ = os.ReadDir(parent)
			listed[parent] = entries
		}
		if _, same := slices.BinarySearchFunc(entries, name, func(e os.DirEntry, name string) int { return strings.Compare(e.Name(), name) }); same {
			continue
		}
		for _, e := range entries {
			if oneFile(parent, e.Name(), name) && holdsOnlyExtra(sourcePath, targetPath, dir, copies) {
				_ = os.Rename(filepath.Join(parent, e.Name()), path) // the old name works too
				break
			}
		}
	}
}

// holdsOnlyExtra reports whether the folder dir in targetPath holds nothing but
// links into sourcePath and the unedited copies that stand in for them.
func holdsOnlyExtra(sourcePath, targetPath, dir string, copies *copyTracker) bool {
	return filepath.WalkDir(filepath.Join(targetPath, dir), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(targetPath, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if linkPointsIntoSource(path, sourcePath) || copies.m.SourceDirs[key] != "" && copies.mayBeFrom(key, sourcePath) && copies.owns(rel) {
			return nil
		}
		return errNotOurs
	}) == nil
}

// errNotOurs stops holdsOnlyExtra's walk at the first other file.
var errNotOurs = errors.New("not placed by this extra")

// replacedParents names the links that sync removes to make a folder for the
// files in expected: their source was a file and is a folder now. The prune may
// not see them, since Windows cannot read a file link that leads to a folder.
func replacedParents(targetPath, sourcePath string, expected map[string]bool, copies *copyTracker) (parents []string) {
	checked := map[string]bool{".": true}
	for name := range expected {
		if dir := filepath.Dir(name); !checked[dir] {
			checked[dir] = true
			if parent, err := extraManagedParent(targetPath, sourcePath, name, copies); err == nil && parent != "" {
				if rel, err := filepath.Rel(targetPath, parent); err == nil {
					parents = append(parents, rel)
				}
			}
		}
	}
	return parents
}

// ExtraRemoval is a file that the next sync removes from a target of a directory
// extra, as the diffs list it.
type ExtraRemoval struct {
	File   string // relative to the target
	Reason string
}

const (
	OrphanedExtraReason = "orphaned file"
	// LeftOutExtraReason is for a file that a filter leaves out, or that flatten
	// puts elsewhere.
	LeftOutExtraReason = "still in source, but no longer goes here"
)

// ExtraRemovals names what a sync without --force removes from target of the
// extra called name, because files, the ones sync places there, no longer
// includes it. target.Path is resolved. kept says what sync leaves there for an
// empty source folder. Every preview of a directory extra calls this; of opts it
// uses AgentTargetPaths, ResolveExtension and Previewed.
func ExtraRemovals(name, sourcePath string, target config.ExtraTargetConfig, files []string, opts ExtraRunOptions) (removed []ExtraRemoval, kept []KeptSource) {
	if opts.leavesToAgents(name, target.Path) {
		return nil, nil
	}
	mode := EffectiveMode(target.EffectiveMode())
	outputExt := ""
	if target.Extension != "" && opts.ResolveExtension != nil {
		// Without its extension the extra converts nothing, and the callers report that.
		if spec, err := opts.ResolveExtension(target.Extension); err == nil && spec != nil {
			outputExt = spec.OutputExt
		}
	}
	defer claimPreviewed(opts.Previewed, sourcePath, target, mode, outputExt, false, files)
	if mode != "merge" {
		return nil, nil
	}
	empty := NewEmptyExtraSources(target.Path, sourcePath)
	copies := loadCopyTracker(target.Path)
	expected := extraOutputs(files, target.Flatten, "")
	copies.followNames(expected, sourcePath, true)
	names, _ := pruneExtraMerge(sourcePath, target.Path, expected, canCreateFileLink(), copies, empty, true)
	for _, rel := range firstPreviewed(opts.Previewed, target.Path, names) {
		removal := ExtraRemoval{rel, OrphanedExtraReason}
		if stillInSource(target.Path, rel, sourcePath, copies) {
			removal.Reason = LeftOutExtraReason
		}
		removed = append(removed, removal)
	}
	return removed, empty.KeptSources()
}

// stillInSource reports whether the source still has the file behind rel, a link
// or copy in targetPath that sync removes. A name that an extension gave it does
// not tell.
func stillInSource(targetPath, rel, sourcePath string, copies *copyTracker) bool {
	path := filepath.Join(targetPath, rel)
	if utils.IsSymlinkOrJunction(path) {
		dest, err := utils.ResolveLinkTarget(path)
		if err != nil || !linkPointsIntoSource(path, sourcePath) {
			return false
		}
		info, err := os.Lstat(dest)
		return err == nil && !info.IsDir()
	}
	_, converted := copies.m.Sources[filepath.ToSlash(rel)]
	return !converted && copies.inSource(rel, sourcePath, false)
}

// claimPreviewed adds to seen what this extra replaces, links and the copies that
// stood in for them: an extra after it that shares the folder no longer removes
// them. outputExt is what its extension, if any, names the files. Whether a
// conversion gives exactly what another extra converted earlier is not known
// without running the extension.
func claimPreviewed(seen map[string]bool, sourcePath string, target config.ExtraTargetConfig, mode, outputExt string, force bool, files []string) {
	if seen == nil || mode != "copy" && mode != "merge" {
		return
	}
	merge, converted := mode == "merge", target.Extension != ""
	if !canCreateFileLink() {
		mode = "copy"
	}
	copies := loadCopyTracker(target.Path)
	copies.followNames(extraOutputs(files, target.Flatten, outputExt), sourcePath, true)
	outputs := map[string]string{}
	for _, rel := range files {
		out, taken := ExtraOutputRel(rel, target.Flatten, outputExt, outputs)
		if taken != "" {
			continue
		}
		path, src := filepath.Join(target.Path, out), filepath.Join(sourcePath, rel)
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		replaced := force
		switch {
		case utils.IsLinkMode(path, info.Mode()):
			// A link that is already right stays, and a later extra with the same
			// source can still remove it.
			current := mode == "merge" && ExtraLinkCurrent(path, sourcePath, src)
			replaced = !current && (force || !KeepsLink(path, sourcePath, src))
		case info.IsDir():
			replaced = converted && force
		case merge:
			// A copy that is already right stays with the extra that made it.
			replaced = copies.owns(out) && (canCreateFileLink() || !copies.heldByOther(out, sourcePath) || !contentEqual(src, path))
		case converted:
			replaced = force || copies.freeLinkCopy(out, sourcePath)
		default:
			replaced = force && !contentEqual(src, path)
		}
		if replaced && replacesForGood(src, mode, converted) {
			seen[previewedKey(path)] = true
		}
	}
}

// replacesForGood reports whether nothing is left for a later extra to remove
// once sync has put src where a link or copy was.
func replacesForGood(src, mode string, converted bool) bool {
	info, err := os.Stat(src)
	switch {
	case converted: // a failed conversion leaves what was there
		return err == nil && !info.IsDir()
	case mode == "copy": // skips a folder, and removes the old file before a copy that fails
		return err != nil || !info.IsDir()
	}
	// A link to a missing file is broken again. Windows refuses to make one after
	// the old link is gone.
	return err == nil || runtime.GOOS == "windows"
}

// ClaimExtraFile is claimPreviewed for a single-file extra, for previews that do
// not run SyncExtraFile.
func ClaimExtraFile(f ExtraFile, seen map[string]bool) {
	if result, err := SyncExtraFile(f, true, ""); err == nil {
		claimPreviewedFile(f, result, seen)
	}
}

// claimPreviewedFile adds f's target to seen when the sync that result previews
// replaces what is there.
func claimPreviewedFile(f ExtraFile, result *ExtraResult, seen map[string]bool) {
	info, err := os.Lstat(f.Target)
	if seen == nil || err != nil || result.Skipped > 0 {
		return
	}
	link := utils.IsLinkMode(f.Target, info.Mode())
	var replaced bool
	switch {
	case f.Mode == "copy":
		replaced = link || !contentEqual(f.Source, f.Target)
	case f.Mode != "import" && !isContentBlockMode(f.Mode):
		replaced = !f.isOurLink() || !fileLinkUsable(f.Target)
	default:
		// These write through a link, so one that works is still there after.
		_, statErr := os.Stat(f.Target)
		replaced = result.planned != nil && (!link || statErr != nil)
	}
	if replaced {
		seen[previewedKey(f.Target)] = true
	}
}

// previewedKey names path the same however its folder is spelled.
func previewedKey(path string) string {
	return filepath.Join(utils.ResolveExisting(filepath.Dir(path)), filepath.Base(path))
}

// firstPreviewed drops the names in dir that seen holds and adds the others to it,
// as false: they are removed, not replaced.
func firstPreviewed(seen map[string]bool, dir string, names []string) []string {
	if seen == nil {
		return names
	}
	return slices.DeleteFunc(names, func(rel string) bool {
		key := previewedKey(filepath.Join(dir, rel))
		_, known := seen[key]
		if !known {
			seen[key] = false
		}
		return known
	})
}

// ExtraLinkCurrent reports whether merge mode has nothing to do for the link at
// path: it names srcFile, or it leads outside sourceDir to the very file that
// srcFile is itself a link to. The second can be the user's own, so sync leaves
// it as it is.
func ExtraLinkCurrent(path, sourceDir, srcFile string) bool {
	if !fileLinkUsable(path) {
		return false
	}
	dest, err := utils.ResolveLinkTarget(path)
	if err != nil {
		return false
	}
	return dest == filepath.Clean(srcFile) || leadsElsewhere(path, sourceDir) && IsSymlinkToSource(path, srcFile)
}

// syncOneExtraFile syncs a single file of the extra at sourceDir. Returns
// (synced, skipped, error). copies, when set, tracks copies made in place of
// merge-mode links under the target-relative name tgtRel.
func syncOneExtraFile(srcFile, tgtFile, sourceDir, mode string, dryRun, force, relative bool, copies *copyTracker, tgtRel string) (int, int, error) {
	// Ensure parent directory exists
	if !dryRun {
		if err := os.MkdirAll(filepath.Dir(tgtFile), 0755); err != nil {
			return 0, 0, fmt.Errorf("failed to create parent dir: %w", err)
		}
	}

	// Check if target already exists
	info, lstatErr := os.Lstat(tgtFile)
	if lstatErr == nil {
		isSymlink := utils.IsSymlinkOrJunction(tgtFile)

		// The source is a link to this very file, so it is up to date, and it is
		// the user's: an ownership record would let a later prune delete it.
		if HoldsSource(tgtFile, srcFile) {
			if copies != nil {
				copies.forget(tgtRel)
			}
			return 1, 0, nil
		}

		// Already correct? → skip (idempotent)
		if mode == "merge" && isSymlink && fileLinkUsable(tgtFile) {
			dest, readErr := os.Readlink(tgtFile)
			if readErr == nil {
				absDest := resolveReadlink(dest, tgtFile)
				if absDest == srcFile {
					if !linkNeedsReformat(dest, relative) {
						return 1, 0, nil
					}
					// Correct target but wrong format — recreate
					if !dryRun {
						if err := reformatLink(tgtFile, srcFile, relative, filepath.Dir(srcFile)); err != nil {
							return 0, 0, fmt.Errorf("failed to reformat symlink: %w", err)
						}
					}
					return 1, 0, nil
				}
			}
			if ExtraLinkCurrent(tgtFile, sourceDir, srcFile) {
				return 1, 0, nil
			}
		}
		if mode == "copy" && !isSymlink && !info.IsDir() {
			srcInfo, srcErr := os.Stat(srcFile)
			if srcErr == nil && srcInfo.Size() == info.Size() && contentEqual(srcFile, tgtFile) {
				if copies != nil && !copies.owns(tgtRel) {
					return 0, 1, nil
				}
				if copies != nil && !dryRun && !copies.heldByOther(tgtRel, sourceDir) {
					copies.record(tgtRel, sourceDir) // older versions did not record the source folder
				}
				return 1, 0, nil
			}
		}

		// Broken links and links into the source, such as those left over from a
		// different mode, are safe to replace, and so are unedited copies made in
		// place of merge-mode links.
		autoReplace := (isSymlink && !KeepsLink(tgtFile, sourceDir, srcFile)) || (copies != nil && !info.IsDir() && copies.owns(tgtRel))
		if !autoReplace && !force {
			return 0, 1, nil
		}
		if info.IsDir() && !isSymlink && !removableFolder(tgtFile) {
			return 0, 0, errors.New(FolderBlocksReason)
		}

		if !dryRun {
			if !autoReplace && !info.IsDir() {
				if err := backupExtraDrift(tgtFile, ""); err != nil {
					return 0, 0, err
				}
			}
			if err := os.Remove(tgtFile); err != nil {
				return 0, 0, fmt.Errorf("failed to remove conflicting file: %w", err)
			}
		}
	}

	if dryRun {
		return 1, 0, nil
	}

	switch mode {
	case "merge":
		if err := createLink(tgtFile, srcFile, relative, filepath.Dir(srcFile)); err != nil {
			return 0, 0, fmt.Errorf("failed to create symlink: %w", err)
		}
		if copies != nil {
			copies.forget(tgtRel)
		}
	case "copy":
		if err := copyFile(srcFile, tgtFile); err != nil {
			// Half a file would pass for the user's own on the next sync.
			os.Remove(tgtFile)
			return 0, 0, fmt.Errorf("failed to copy file: %w", err)
		}
		if copies != nil {
			copies.record(tgtRel, sourceDir)
		}
	}

	return 1, 0, nil
}

// extraManagedParent returns the first parent of rel that we can prune. It
// stops at a user's file, but looks for our old links under a user's folder link.
func extraManagedParent(root, sourcePath, rel string, copies *copyTracker) (string, error) {
	parts := strings.Split(rel, string(filepath.Separator))
	for i := range parts[:len(parts)-1] {
		parent := filepath.Join(parts[:i+1]...)
		path := filepath.Join(root, parent)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			link := utils.IsLinkMode(path, info.Mode())
			key := filepath.ToSlash(parent)
			if copies.m.Origins[key] != "" {
				return "", nil
			}
			dir := cmp.Or(copies.m.SourceDirs[key], sourcePath)
			if link && linkPointsIntoSource(path, sourcePath) {
				dest, err := utils.ResolveLinkTarget(path)
				if err != nil || filepath.Base(dest) != filepath.Base(parent) {
					return "", fmt.Errorf("%s: failed to create parent dir: unrelated link", rel)
				}
				return path, nil
			}
			if sameExtraSource(dir, sourcePath) && copies.owns(parent) {
				return path, nil
			}
			if !link {
				return "", nil
			}
		}
	}
	return "", nil
}

// pruneExtraOrphans walks the target directory and removes files that have no
// corresponding source. In merge mode only symlinks into sourcePath are pruned;
// user-created local files, links elsewhere and the links that empty keeps are
// preserved. Empty parent directories are cleaned up. A dry run removes nothing.
func pruneExtraOrphans(targetPath, sourcePath string, sourceFiles map[string]bool, mode string, empty *EmptySources, dryRun bool) (pruned, errors []string) {
	if ClassifyTargetRoot(targetPath, sourcePath) == TargetRootSourceLink || utils.SameDir(targetPath, sourcePath) {
		return nil, nil
	}
	if err := checkExtraOverlap(targetPath, sourcePath); err != nil {
		return nil, []string{err.Error()}
	}
	walkRoot, err := resolveLinkRoot(targetPath)
	if err != nil {
		return nil, nil
	}

	variant := caseVariants(walkRoot, sourceFiles)
	// Collect paths to prune (walk first, delete after to avoid mutation during walk)
	var toRemove []string

	_ = filepath.Walk(walkRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			// A directory occupying a claimed output path is a skipped conflict
			// (the source wanted a file there but we refused to clobber it).
			// Leave its contents entirely untouched — never prune inside it.
			if rel, relErr := filepath.Rel(walkRoot, path); relErr == nil && sourceFiles[rel] {
				return filepath.SkipDir
			}
			return nil
		}

		rel, relErr := filepath.Rel(walkRoot, path)
		if relErr != nil {
			return nil
		}

		// Check if corresponding source file exists
		if sourceFiles[rel] || variant(rel) != "" {
			return nil // source exists, keep it
		}

		if strings.HasPrefix(info.Name(), ".") {
			// Merge links retain the source path, even when the source is gone.
			if !utils.IsLinkMode(path, info.Mode()) {
				return nil
			}
			dest, err := utils.ResolveLinkTarget(path)
			if err != nil || !strings.HasSuffix(dest, string(filepath.Separator)+rel) || !linkPointsIntoSource(path, sourcePath) {
				return nil
			}
		} else if mode == "merge" {
			// In merge mode, only prune symlinks (don't delete user's local files)
			if !utils.IsLinkMode(path, info.Mode()) || !PrunableLink(path, sourcePath) {
				return nil
			}
		}

		if !empty.Keeps(rel) {
			toRemove = append(toRemove, rel)
		}
		return nil
	})
	if dryRun {
		return toRemove, nil
	}

	for _, rel := range toRemove {
		path := filepath.Join(walkRoot, rel)
		if err := os.Remove(path); err != nil {
			errors = append(errors, fmt.Sprintf("prune %s: %v", path, err))
			continue
		}
		pruned = append(pruned, rel)

		// Clean empty parent directories up to walkRoot
		cleanEmptyParents(filepath.Dir(path), walkRoot)
	}

	return pruned, errors
}

// PruneExtraTarget removes all skillshare-managed files from a single extra
// target directory. It is used when a target is removed from an extra: in
// merge mode only symlinks into sourcePath are deleted (the user's own files
// and links are preserved); in copy mode callers should prefer
// PruneExtraTargetFiles with a managed file set. Empty parent directories are
// cleaned up. An empty mode is treated as "merge".
func PruneExtraTarget(targetPath, sourcePath, mode string) (pruned int, errors []string) {
	if mode == "" {
		mode = "merge"
	}
	// An empty source set means "nothing should remain" — every managed file
	// under the target is an orphan and gets pruned.
	removed, errors := pruneExtraOrphans(targetPath, sourcePath, map[string]bool{}, mode, nil, false)
	return len(removed), errors
}

// PruneExtraTargetFiles removes the files known to be managed in a removed
// target. Copy targets use the managed file set so local files in the same
// directory survive. Merge targets lose the links into sourcePath and the
// unedited copies made in place of such links. Symlink targets remove only the
// target symlink itself.
func PruneExtraTargetFiles(targetPath, sourcePath, mode string, managedFiles map[string]bool) (pruned int, errors []string) {
	if mode == "" {
		mode = "merge"
	}

	switch mode {
	case "merge":
		pruned, errors = PruneExtraTarget(targetPath, sourcePath, mode)
		if utils.SameDir(targetPath, sourcePath) || checkExtraOverlap(targetPath, sourcePath) != nil {
			return pruned, errors // PruneExtraTarget reported the overlap
		}
		n, err := pruneLinkCopies(targetPath, sourcePath)
		if err != nil {
			errors = append(errors, err.Error())
		}
		return pruned + n, errors
	case "copy":
		if utils.SameDir(targetPath, sourcePath) {
			return 0, nil
		}
		if err := checkExtraOverlap(targetPath, sourcePath); err != nil {
			return 0, []string{err.Error()}
		}
		return pruneExtraManagedFiles(targetPath, managedFiles)
	case "symlink":
		return pruneExtraSymlinkTarget(targetPath)
	default:
		return 0, []string{fmt.Sprintf("unsupported extras sync mode: %q", mode)}
	}
}

// ClearExtraTarget removes what skillshare put at one target: a single-file
// target goes back to how it was, links into sourceDir and copies made in place
// of them go in merge mode, the managedFiles go in copy mode, and in symlink
// mode the target goes only when it is a link to sourceDir. kept reports a
// symlink-mode target left in place because it is something else, or a target
// that is the source folder.
func ClearExtraTarget(extra config.ExtraConfig, sourceDir, targetPath, as, mode string, managedFiles map[string]bool, resolve func(string) string) (pruned int, kept bool, errors []string) {
	if extra.File != "" {
		changed, err := RestoreExtraTarget(NewExtraFile(sourceDir, extra.File, targetPath, as, mode).WithSiblings(extra, resolve))
		if err != nil {
			return 0, false, []string{err.Error()}
		}
		if changed {
			return 1, false, nil
		}
		return 0, false, nil
	}
	if mode != "symlink" && utils.SameDir(targetPath, sourceDir) {
		return 0, true, nil // these are the source's own files
	}
	if mode == "symlink" && !LinksTo(targetPath, sourceDir) {
		// Only a missing target is safe to forget; any other error must stop
		// the caller before it drops the target from the config.
		if _, err := os.Lstat(targetPath); err == nil {
			return 0, true, nil
		} else if !os.IsNotExist(err) {
			return 0, false, []string{err.Error()}
		}
		return 0, false, nil
	}
	if len(managedFiles) > 0 {
		managedFiles = withoutLinkedSources(managedFiles, sourceDir, targetPath)
	}
	pruned, errors = PruneExtraTargetFiles(targetPath, sourceDir, mode, managedFiles)
	return pruned, false, errors
}

// withoutLinkedSources leaves out the target files that source entries link
// to: they are the only copy, not something sync wrote.
func withoutLinkedSources(managed map[string]bool, sourceDir, targetPath string) map[string]bool {
	files, err := DiscoverExtraFiles(sourceDir)
	if err != nil {
		return managed
	}
	managed = maps.Clone(managed)
	target := sourcewalk.Canonical(targetPath)
	for _, rel := range files {
		if held, err := filepath.Rel(target, sourcewalk.Canonical(filepath.Join(sourceDir, rel))); err == nil {
			delete(managed, held)
		}
	}
	return managed
}

// ManagedExtraTargetFiles lists the files a directory extra placed in
// targetPath, after flatten and the output extension of the target's extension:
// the managedFiles ClearExtraTarget takes for a copy-mode target. A file under
// one of those names counts only while it is what sync writes: an output the
// manifest records or, without an extension, the content of the source. Any
// other, and a link that leads elsewhere, is in changed, as it may be the user's
// own, which sync skips.
func ManagedExtraTargetFiles(target config.ExtraTargetConfig, sourceDir, targetPath, extensionsDir string) (managed map[string]bool, changed []string, err error) {
	files, _, err := DiscoverExtraTargetFiles(sourceDir, "", target)
	if err != nil {
		return nil, nil, err
	}
	outputExt := ""
	if target.Extension != "" {
		spec, err := ResolveExtensionSpec(target.Extension, extensionsDir)
		if err != nil {
			return nil, nil, err
		}
		if spec != nil {
			outputExt = spec.OutputExt
		}
	}
	seen := make(map[string]string)
	managed = make(map[string]bool)
	copies := loadCopyTracker(targetPath)
	for _, rel := range files {
		tgtRel, prev := ExtraOutputRel(rel, target.Flatten, outputExt, seen)
		if prev != "" {
			continue
		}
		tgtFile := filepath.Join(targetPath, tgtRel)
		srcFile := filepath.Join(sourceDir, rel)
		if info, err := os.Lstat(tgtFile); err == nil && !info.IsDir() && !copies.owns(tgtRel) &&
			(target.Extension != "" || !contentEqual(srcFile, tgtFile) ||
				utils.IsLinkMode(tgtFile, info.Mode()) && KeepsLink(tgtFile, sourceDir, srcFile)) {
			changed = append(changed, tgtRel)
			continue
		}
		managed[tgtRel] = true
	}
	return managed, changed, nil
}

// LinksTo reports whether link is a symlink to dir, comparing the link text
// too, so a link whose folder has since moved or been deleted still counts.
func LinksTo(link, dir string) bool {
	// ResolveLinkTarget also resolves a real directory, so check the link itself
	// first; it handles Windows junctions, which Readlink can't read.
	if !utils.IsSymlinkOrJunction(link) {
		return false
	}
	dest, err := utils.ResolveLinkTarget(link)
	if err != nil {
		return false
	}
	if abs, absErr := filepath.Abs(dir); absErr == nil && utils.PathsEqual(dest, filepath.Clean(abs)) {
		return true
	}
	real, err := filepath.EvalSymlinks(link)
	src, srcErr := filepath.EvalSymlinks(dir)
	return err == nil && srcErr == nil && utils.PathsEqual(real, src)
}

func pruneExtraManagedFiles(targetPath string, managedFiles map[string]bool) (pruned int, errors []string) {
	if len(managedFiles) == 0 {
		return 0, nil
	}
	if _, err := os.Stat(targetPath); err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, []string{fmt.Sprintf("prune %s: %v", targetPath, err)}
	}
	walkRoot, err := resolveLinkRoot(targetPath)
	if err != nil {
		return 0, []string{fmt.Sprintf("prune %s: %v", targetPath, err)}
	}

	var toRemove []string
	_ = filepath.Walk(walkRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			errors = append(errors, fmt.Sprintf("prune %s: %v", path, walkErr))
			return nil
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			if rel, relErr := filepath.Rel(walkRoot, path); relErr == nil && managedFiles[rel] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}
		rel, relErr := filepath.Rel(walkRoot, path)
		if relErr != nil {
			return nil
		}
		if managedFiles[rel] {
			toRemove = append(toRemove, path)
		}
		return nil
	})

	// A transform target's manifest records its outputs; forget the removed
	// ones, which drops the manifest once it records nothing.
	copies := loadCopyTracker(targetPath)
	for _, path := range toRemove {
		if err := os.Remove(path); err != nil {
			errors = append(errors, fmt.Sprintf("prune %s: %v", path, err))
			continue
		}
		pruned++
		if rel, err := filepath.Rel(walkRoot, path); err == nil {
			copies.forget(rel)
		}
		cleanEmptyParents(filepath.Dir(path), walkRoot)
	}
	if err := copies.save(); err != nil {
		errors = append(errors, fmt.Sprintf("prune %s: %v", targetPath, err))
	}

	return pruned, errors
}

func pruneExtraSymlinkTarget(targetPath string) (pruned int, errors []string) {
	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, []string{fmt.Sprintf("prune %s: %v", targetPath, err)}
	}
	if !utils.IsLinkMode(targetPath, info.Mode()) {
		return 0, []string{fmt.Sprintf("prune %s: target is not a symlink", targetPath)}
	}
	if err := os.Remove(targetPath); err != nil {
		return 0, []string{fmt.Sprintf("prune %s: %v", targetPath, err)}
	}
	return 1, nil
}

// contentEqual returns true if two files have identical content.
func contentEqual(a, b string) bool {
	equal, _ := CompareContent(a, b)
	return equal
}

// CompareContent reports whether the files have identical contents. An error
// means that they could not be compared.
func CompareContent(a, b string) (bool, error) {
	// Opening a named pipe would wait for a writer.
	for _, path := range []string{a, b} {
		info, err := os.Stat(path)
		if err != nil {
			return false, err
		}
		if info.Mode()&os.ModeNamedPipe != 0 {
			return false, fmt.Errorf("%s is a named pipe", path)
		}
	}
	fa, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer fa.Close()

	fb, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer fb.Close()

	bufA := make([]byte, 4096)
	bufB := make([]byte, 4096)
	for {
		nA, errA := fa.Read(bufA)
		nB, errB := fb.Read(bufB)
		if errA != nil && errA != io.EOF {
			return false, errA
		}
		if errB != nil && errB != io.EOF {
			return false, errB
		}
		if !bytes.Equal(bufA[:nA], bufB[:nB]) {
			return false, nil
		}
		if errA == io.EOF && errB == io.EOF {
			return true, nil
		}
		if errA != nil || errB != nil {
			return false, nil
		}
	}
}

// EffectiveMode returns the mode to use for sync, defaulting to "merge".
func EffectiveMode(mode string) string {
	if mode == "" {
		return "merge"
	}
	return mode
}

// ExtraOutputRel applies flattening and conversion before detecting collisions.
// The second result names the first source that claimed this output, if any.
func ExtraOutputRel(rel string, flatten bool, outputExt string, seen map[string]string) (string, string) {
	if !flatten && outputExt == "" {
		return rel, ""
	}
	out := rel
	if flatten {
		out = filepath.Base(rel)
	}
	out = ApplyOutputExt(out, outputExt)
	if first := seen[out]; first != "" {
		return out, first
	}
	seen[out] = rel
	return out, ""
}

// extraOutputs returns the names that files get in a target.
func extraOutputs(files []string, flatten bool, outputExt string) map[string]bool {
	outputs := make(map[string]bool, len(files))
	seen := make(map[string]string)
	for _, rel := range files {
		out, _ := ExtraOutputRel(rel, flatten, outputExt, seen)
		outputs[out] = true
	}
	return outputs
}

// FlattenRel returns the target-relative path for a source file under flatten mode.
// When flatten is true, it uses only the basename and tracks seen basenames to skip
// collisions (first-wins, matching sync behavior). Returns ("", false) for collisions.
func FlattenRel(rel string, flatten bool, seen map[string]bool) (tgtRel string, ok bool) {
	if !flatten {
		return rel, true
	}
	base := filepath.Base(rel)
	if seen[base] {
		return "", false
	}
	seen[base] = true
	return base, true
}

// ExtraFolderStatus is CheckSyncStatus for target of the extra called name,
// whose path is resolved, that also counts files a sync would remove as drift.
// An extra named "agents" is not checked for those: agents sync may manage its
// folder.
func ExtraFolderStatus(name, sourceDir string, target config.ExtraTargetConfig, mode string, files []string, spec *ExtensionSpec) string {
	status := CheckSyncStatus(files, sourceDir, target.Path, mode, target.Flatten, spec)
	if status == "synced" && name != config.AgentsExtraName {
		if removed, _ := ExtraRemovals(name, sourceDir, target, files, ExtraRunOptions{}); len(removed) > 0 {
			return "drift"
		}
	}
	return status
}

// CheckSyncStatus compares plain copies directly and converted files against
// the recorded source and output hashes, even when the filename is unchanged.
func CheckSyncStatus(sourceFiles []string, sourceDir, targetDir, mode string, flatten bool, spec *ExtensionSpec) string {
	if mode == "symlink" {
		switch ExtraDirLinkState(sourceDir, targetDir) {
		case ExtraLinkSynced:
			return "synced"
		case ExtraLinkNotLink:
			if own, _ := OwnExtraFiles(targetDir, sourceDir, 1); len(own) > 0 {
				return ExtraFolderHoldsOwnFiles
			}
		}
		return "drift"
	}
	if LeftSymlinkMode(mode, targetDir, sourceDir) || ExtraOverlapsSource(targetDir, sourceDir) {
		return "drift"
	}
	if mode == "merge" && !canCreateFileLink() {
		mode = "copy"
	}
	outputExt := ""
	var copies *copyTracker
	if spec != nil {
		outputExt = spec.OutputExt
		copies = loadCopyTracker(targetDir)
	}
	seen := make(map[string]string)
	for _, rel := range sourceFiles {
		tgtRel, prev := ExtraOutputRel(rel, flatten, outputExt, seen)
		if prev != "" {
			continue
		}
		sourceFile := filepath.Join(sourceDir, rel)
		targetFile := filepath.Join(targetDir, tgtRel)
		if current, _ := ExtraFilePlace(sourceFile, targetFile, mode, spec != nil); current {
			continue
		}

		tInfo, err := os.Lstat(targetFile)
		if err != nil {
			return "drift"
		}

		switch mode {
		case "merge":
			if !utils.IsSymlinkOrJunction(targetFile) || !ExtraLinkCurrent(targetFile, sourceDir, sourceFile) {
				return "drift"
			}
		case "copy":
			if !tInfo.Mode().IsRegular() {
				return "drift"
			}
			if copies != nil {
				if !copies.convertedMatches(tgtRel, sourceFile) {
					return "drift"
				}
			} else if !contentEqual(sourceFile, targetFile) {
				return "drift"
			}
		}
	}
	return "synced"
}

// cleanEmptyParents removes empty directories from dir up to (but not
// including) stopAt.
func cleanEmptyParents(dir, stopAt string) {
	for dir != stopAt && dir != filepath.Dir(dir) {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}
		os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}

// ExtraCollectResult holds results from collecting extra files.
type ExtraCollectResult struct {
	Collected int
	Skipped   int
	Errors    []string
}

func extraFilesByName(files []string) map[string][]string {
	byName := make(map[string][]string)
	for _, rel := range files {
		base := filepath.Base(rel)
		byName[base] = append(byName[base], rel)
	}
	return byName
}

// CollectExtraFiles scans targetDir for non-symlink local files,
// copies them to sourceDir, and replaces originals with symlinks.
// In copy mode the target files are left in place, since copy-mode
// targets hold real files rather than symlinks.
// When force is true, files that already exist in source are overwritten
// (identical content is still skipped).
// Flatten resolves top-level copies by name, flags ambiguous edits,
// and places new files in the source root.
// Files that include and exclude leave out of the target are skipped.
// targetDir is the resolved path of target.
func CollectExtraFiles(sourceDir, targetDir string, target config.ExtraTargetConfig, opts ExtraSyncOptions) (*ExtraCollectResult, error) {
	mode := target.Mode
	result := &ExtraCollectResult{}
	// Without file links the collected files stay in place, as copies.
	if !canCreateFileLink() {
		mode = "copy"
	}

	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("target directory does not exist: %s", targetDir)
	}
	if utils.SameDir(targetDir, sourceDir) {
		return result, nil
	}
	if err := checkExtraOverlap(targetDir, sourceDir); err != nil {
		return nil, err
	}
	walkTarget, err := resolveLinkRoot(targetDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve target directory: %w", err)
	}

	// Ensure source directory exists
	if !opts.DryRun {
		if err := os.MkdirAll(sourceDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create source directory: %w", err)
		}
	}

	var byName map[string][]string
	if target.Flatten {
		// A partial scan can make a duplicate basename look unique.
		if _, err := os.Stat(sourceDir); !opts.DryRun || !os.IsNotExist(err) {
			files, err := discoverExtraFiles(sourceDir, true)
			if err != nil {
				return nil, err
			}
			byName = extraFilesByName(FilterExtraFiles(files, target.Include, target.Exclude))
		}
	}

	// Source paths claimed this run: with flatten, two target files can share
	// a basename, and the second must not overwrite the first.
	claimed := make(map[string]bool)
	filter := newExtraFilter(target.Include, target.Exclude)

	err = filepath.Walk(walkTarget, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil
		}

		// Skip directories and .git
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		// filepath.Walk follows symlinks, so check via Lstat to detect them
		linfo, err := os.Lstat(path)
		if err != nil {
			return nil
		}
		if utils.IsLinkMode(path, linfo.Mode()) {
			result.Skipped++
			return nil
		}
		if info.Name() == ManifestFile {
			return nil // skillshare's copy tracking, not user content
		}

		rel, err := filepath.Rel(walkTarget, path)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("cannot compute relative path: %s", path))
			return nil
		}

		destRel, syncedRel := rel, rel
		if target.Flatten {
			destRel = filepath.Base(rel)
		}
		matches := byName[destRel]
		if rel == destRel && len(matches) > 0 {
			syncedRel = matches[0] // Flatten keeps the first path in source order.
		}
		if target.Flatten {
			source := filepath.Join(sourceDir, syncedRel)
			fi, err := os.Lstat(source)
			if err != nil && (!os.IsNotExist(err) || len(matches) > 0) {
				result.Errors = append(result.Errors, fmt.Sprintf("cannot inspect source %s: %v", syncedRel, err))
				return nil
			}
			if err == nil && (!fi.Mode().IsRegular() || utils.IsLinkMode(source, fi.Mode())) {
				result.Errors = append(result.Errors, fmt.Sprintf("skipped %s: expected a regular source file at %s", rel, syncedRel))
				return nil
			}
		}
		switch {
		case target.Flatten && !claimed[filepath.Join(sourceDir, syncedRel)] && contentEqual(filepath.Join(sourceDir, syncedRel), path),
			len(matches) == 0 && !filter.keeps(destRel):
			result.Skipped++
			return nil
		case len(matches) > 0 && rel == destRel && (len(matches) == 1 || matches[0] == rel):
			destRel = matches[0]
		case len(matches) > 0:
			result.Errors = append(result.Errors, fmt.Sprintf("skipped %s: name conflicts with source: %s", rel, strings.Join(matches, ", ")))
			return nil
		}
		destPath := filepath.Join(sourceDir, destRel)
		if claimed[destPath] {
			result.Errors = append(result.Errors, fmt.Sprintf("skipped %s: %s already collected from another file", rel, destRel))
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("read failed: %v", err))
			return nil
		}

		// Skip if already exists in source, unless forcing a changed file
		if _, err := os.Stat(destPath); err == nil {
			existing, readErr := os.ReadFile(destPath)
			if !opts.Force || (readErr == nil && bytes.Equal(existing, content)) {
				result.Skipped++
				return nil
			}
		}

		claimed[destPath] = true
		if opts.DryRun {
			result.Collected++
			return nil
		}

		// Create parent directory
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("mkdir failed: %v", err))
			return nil
		}

		// Write to source dir
		if err := os.WriteFile(destPath, content, info.Mode().Perm()); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("write failed: %v", err))
			return nil
		}

		if mode == "copy" {
			result.Collected++
			return nil
		}

		// Remove original and create symlink
		if err := os.Remove(path); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("remove original failed: %v", err))
			return nil
		}

		relative := shouldUseRelative(opts.ProjectRoot, destPath, path)
		if err := createLink(path, destPath, relative); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("symlink failed: %v", err))
			return nil
		}

		result.Collected++
		return nil
	})

	if err != nil {
		return result, fmt.Errorf("walk error: %w", err)
	}

	return result, nil
}

// Per-file operations walk through a linked target root. Neither tree may
// contain the other, or a target walk can move or prune the source itself.
func checkExtraOverlap(target, source string) error {
	if source == "" || utils.SameDir(target, source) {
		return nil
	}
	if holds(target, sourcewalk.Canonical(source)) || holds(source, sourcewalk.Canonical(target)) {
		return fmt.Errorf("target folder %s overlaps the source %s: %s", target, source, apartAdvice)
	}
	return nil
}
