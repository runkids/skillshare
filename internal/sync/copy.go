package sync

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/gitenv"
	"skillshare/internal/skillignore"
	"skillshare/internal/utils"
)

// CopyResult holds the result of a copy sync operation.
type CopyResult struct {
	Copied     []string // newly copied skills
	Skipped    []string // checksum unchanged, or a user's folder kept
	KeptLocal  []string // the Skipped that are a user's folder, or a link skillshare did not create, on a skill's name; --force replaces them
	Updated    []string // checksum changed, overwritten
	DirCreated string   // Non-empty if target directory was auto-created (or would be in dry-run)
	// UnmatchedIncludes are the include patterns that select no skill.
	UnmatchedIncludes []UnmatchedInclude
	Warnings          []string // one per skill left out because a link in it cannot be followed
}

// linkError marks a skill that cannot be copied because a link in it cannot be
// followed. Sync leaves that skill out and copies the others.
type linkError struct{ err error }

func (e *linkError) Error() string {
	if errors.Is(e.err, os.ErrNotExist) {
		return "broken link: " + e.err.Error()
	}
	return "cannot follow link: " + e.err.Error()
}

func (e *linkError) Unwrap() error { return e.err }

// IsLinkError reports whether copy can skip this skill and continue.
func IsLinkError(err error) bool {
	var link *linkError
	return errors.As(err, &link)
}

func linkWarning(name string, err error) string {
	return fmt.Sprintf("%s: not copied: %v", name, err)
}

// CopyOptions controls copy-mode sync behavior.
type CopyOptions struct {
	IgnorePatterns []string
}

// SyncTargetCopy performs copy mode sync — copies each skill individually
// while preserving target-specific (unmanaged) skills.
func SyncTargetCopy(name string, target config.TargetConfig, sourcePath string, dryRun, force bool) (*CopyResult, error) {
	return SyncTargetCopyWithOptions(name, target, sourcePath, dryRun, force, CopyOptions{
		IgnorePatterns: DefaultFileIgnorePatterns(),
	})
}

// SyncTargetCopyWithOptions is SyncTargetCopy with explicit copy behavior options.
func SyncTargetCopyWithOptions(name string, target config.TargetConfig, sourcePath string, dryRun, force bool, opts CopyOptions) (*CopyResult, error) {
	skills, err := DiscoverSourceSkills(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills: %w", err)
	}
	return SyncTargetCopyWithSkillsOptions(name, target, skills, sourcePath, dryRun, force, nil, opts)
}

// SyncTargetCopyWithSkills is like SyncTargetCopy but accepts pre-discovered skills
// and an optional progress callback for per-skill UI updates.
// sourcePath is the skills source directory, used to detect symlink-mode targets.
func SyncTargetCopyWithSkills(name string, target config.TargetConfig, allSkills []DiscoveredSkill, sourcePath string, dryRun, force bool, onProgress func(current, total int, skill string)) (*CopyResult, error) {
	return SyncTargetCopyWithSkillsOptions(name, target, allSkills, sourcePath, dryRun, force, onProgress, CopyOptions{
		IgnorePatterns: DefaultFileIgnorePatterns(),
	})
}

// SyncTargetCopyWithSkillsOptions is SyncTargetCopyWithSkills with explicit copy behavior options.
func SyncTargetCopyWithSkillsOptions(name string, target config.TargetConfig, allSkills []DiscoveredSkill, sourcePath string, dryRun, force bool, onProgress func(current, total int, skill string), opts CopyOptions) (_ *CopyResult, err error) {
	sc := target.SkillsConfig()
	result := &CopyResult{}
	if !sc.IsEnabled() {
		return result, nil
	}
	ignorePatterns := opts.IgnorePatterns
	if ignorePatterns == nil {
		ignorePatterns = DefaultFileIgnorePatterns()
	}

	// Convert from symlink mode if needed, auto-create if missing.
	dirCreated, err := ensureRealTargetDir(sc.Path, sourcePath, "copy", dryRun)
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

	// Read existing manifest
	manifest, err := ReadManifest(sc.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}
	// Written on failure too: a copy the manifest does not name would pass for
	// the user's own skill, and no later sync would update it.
	defer func() {
		if dryRun {
			return
		}
		if saveErr := WriteManifest(sc.Path, manifest); saveErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to write manifest: %w", saveErr))
		}
	}()
	// A clone gets new source mtimes. Keep tracked stamps for unchanged
	// content, even on --force. Local manifests still refresh their cache.
	tracked := sync.OnceValue(func() bool { return gitenv.IsTracked(sc.Path, ManifestFile) })
	taken := resolution.ValidTargetNames()
	for i, resolved := range resolution.Skills {
		skill := resolved.Skill
		// A failed link must not move a legacy copy to its new name.
		var executable []string
		currentStamp, validStamp, linkErr := copyStamp(skill.SourcePath, ignorePatterns, &executable)
		if linkErr != nil {
			if !IsLinkError(linkErr) {
				return nil, fmt.Errorf("failed to checksum source skill %s: %w", resolved.TargetName, linkErr)
			}
			result.Warnings = append(result.Warnings, linkWarning(resolved.TargetName, linkErr))
			continue
		}
		activeName, targetSkillPath, err := selectActiveTargetNameForSync("copy", sc.Path, resolved, taken, manifest, ignorePatterns, dryRun)
		if err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(i+1, len(resolution.Skills), activeName)
		}

		// Fast path: if the source stamp is unchanged AND target is still a valid dir, skip checksum
		oldChecksum, isManaged := manifest.Managed[activeName]
		oldStamp := manifest.Mtimes[activeName] // 0 if missing
		// A copy made under another naming carries another name:, so it is
		// refreshed even when the source is unchanged. A legacy entry kept
		// under its old name keeps its old naming.
		onDesiredName := activeName == resolved.TargetName
		naming := resolved.Naming
		recordedNaming := manifest.Naming[activeName]
		namingChanged := onDesiredName && recordedNaming != "" && recordedNaming != naming
		// Under prefixed naming the copy's name: becomes the entry name, so it
		// matches its folder. A held prefixed copy keeps its rewritten name.
		rewriteName := ""
		if onDesiredName {
			rewriteName = resolved.CopyName()
			// Reclassification can drop the prefix without changing the naming mode.
			if recordedNaming == "prefixed" && rewriteName == "" && manifest.Rewritten[activeName] != "" {
				namingChanged = true
			}
		} else if recordedNaming == "prefixed" && manifest.Rewritten[activeName] != "" {
			rewriteName = activeName
		}
		recordNaming := func() {
			if dryRun {
				return
			}
			if manifest.Origins == nil {
				manifest.Origins = make(map[string]string)
			}
			manifest.Origins[activeName] = skill.RelPath
			if onDesiredName {
				manifest.Naming[activeName] = naming
			}
		}
		if validStamp && isManaged && !force && !namingChanged && manifest.CopyUnchanged(activeName, skill.RelPath, currentStamp) {
			// Verify target still exists as a directory (user may have replaced it)
			if ti, err := os.Lstat(targetSkillPath); err == nil && ti.IsDir() {
				recordNaming()
				result.Skipped = append(result.Skipped, activeName)
				continue
			}
		}

		// Stamp changed or no record — compute full checksum
		srcChecksum, err := DirChecksumWithIgnore(skill.SourcePath, ignorePatterns)
		if IsLinkError(err) {
			result.Warnings = append(result.Warnings, linkWarning(activeName, err))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("failed to checksum source skill %s: %w", activeName, err)
		}

		recordStamp := func() {
			if validStamp && currentStamp != oldStamp && (oldChecksum != srcChecksum || !tracked()) {
				manifest.Mtimes[activeName] = currentStamp
				if manifest.Executables == nil {
					manifest.Executables = make(map[string][]string)
				}
				manifest.Executables[activeName] = executable
			}
		}
		deliver := func() error {
			if err := copySkillToTarget(skill.SourcePath, targetSkillPath, rewriteName, ignorePatterns); err != nil {
				return err
			}
			delete(manifest.Rewritten, activeName)
			if rewriteName != "" {
				sum, err := DirChecksumWithIgnore(targetSkillPath, copyHashPatterns(ignorePatterns))
				if err != nil {
					return err
				}
				if manifest.Rewritten == nil {
					manifest.Rewritten = make(map[string]string)
				}
				manifest.Rewritten[activeName] = sum
			}
			manifest.Managed[activeName] = srcChecksum
			recordNaming()
			recordStamp()
			return nil
		}

		// Check what exists at the target path
		targetInfo, lstatErr := os.Lstat(targetSkillPath)
		exists := lstatErr == nil

		if exists {
			// A link left from merge mode is replaced with a copy. A same-name link
			// from another tool is kept, like a local copy, unless --force.
			if utils.IsSymlinkOrJunction(targetSkillPath) {
				if !force && !manifest.OwnsLink(activeName, targetSkillPath, sourcePath) {
					result.Skipped = append(result.Skipped, activeName)
					result.KeptLocal = append(result.KeptLocal, activeName)
					continue
				}
				if dryRun {
					if !quietDryRun {
						fmt.Fprintf(DiagOutput, "[dry-run] Would replace symlink with copy: %s\n", activeName)
					}
				} else {
					os.Remove(targetSkillPath)
				}
				// Fall through to copy below
			} else {
				// Non-directory entries are invalid for managed skills.
				// Managed/forced entries should be replaced with a proper skill directory.
				if !targetInfo.IsDir() {
					if isManaged || force {
						if dryRun {
							if !quietDryRun {
								fmt.Fprintf(DiagOutput, "[dry-run] Would replace non-directory entry with copy: %s\n", activeName)
							}
						} else {
							if err := deliver(); err != nil {
								return nil, fmt.Errorf("failed to copy skill %s: %w", activeName, err)
							}
						}
						result.Updated = append(result.Updated, activeName)
						continue
					}

					// Local non-directory entry — preserve unless --force.
					result.Skipped = append(result.Skipped, activeName)
					result.KeptLocal = append(result.KeptLocal, activeName)
					continue
				}

				var modeChanged, localMode bool
				if !force && isManaged {
					modeChanged, localMode = manifest.CopyModeChanges(skill.SourcePath, sc.Path, activeName, ignorePatterns, validStamp)
				}
				if !force && isManaged && !namingChanged && oldChecksum == srcChecksum && !modeChanged && !localMode {
					if !dryRun {
						recordStamp()
					}
					recordNaming()
					result.Skipped = append(result.Skipped, activeName)
					continue
				}

				if !force && (localMode || manifest.KeepCopy(activeName, targetSkillPath, ignorePatterns)) {
					result.Skipped = append(result.Skipped, activeName)
					result.KeptLocal = append(result.KeptLocal, activeName)
					continue
				}
				if isManaged || force {
					// Managed or forced — overwrite
					if HoldsSource(targetSkillPath, skill.SourcePath) {
						return nil, fmt.Errorf("target entry %s holds the source of that skill: %s", targetSkillPath, apartAdvice)
					}
					if dryRun {
						if !quietDryRun {
							fmt.Fprintf(DiagOutput, "[dry-run] Would update copy: %s\n", activeName)
						}
					} else {
						if err := deliver(); err != nil {
							return nil, fmt.Errorf("failed to copy skill %s: %w", activeName, err)
						}
					}
					result.Updated = append(result.Updated, activeName)
					continue
				}

				// Not managed (local skill) — preserve
				result.Skipped = append(result.Skipped, activeName)
				result.KeptLocal = append(result.KeptLocal, activeName)
				continue
			}
		}

		// Copy skill to target
		if dryRun {
			if !quietDryRun {
				fmt.Fprintf(DiagOutput, "[dry-run] Would copy: %s -> %s\n", skill.SourcePath, filepath.Join(sc.Path, activeName))
			}
		} else {
			if err := deliver(); err != nil {
				return nil, fmt.Errorf("failed to copy skill %s: %w", activeName, err)
			}
		}
		result.Copied = append(result.Copied, activeName)
	}

	return result, nil
}

// copySkillToTarget copies a skill into dst, replacing what is there, and, when
// newName is set, rewrites name: in the copied SKILL.md to it. The copy is made
// under a hidden sibling and moved in once complete, so a failed one leaves dst
// as it was. The source is never touched.
func copySkillToTarget(src, dst, newName string, ignorePatterns []string) (err error) {
	staged := filepath.Join(filepath.Dir(dst), ".skillshare-copy-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	defer func() {
		if err != nil {
			os.RemoveAll(staged)
		}
	}()
	if err := copyDirectoryWithIgnore(src, staged, ignorePatterns); err != nil {
		return err
	}
	if newName != "" {
		if err := setCopiedName(filepath.Join(staged, "SKILL.md"), newName); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(dst); err != nil {
		return fmt.Errorf("failed to remove the previous entry: %w", err)
	}
	return os.Rename(staged, dst)
}

func setCopiedName(skillFile, name string) error {
	// The copy keeps the source's mode; lift a read-only one for the rewrite only.
	if info, err := os.Stat(skillFile); err == nil && info.Mode().Perm()&0o200 == 0 {
		os.Chmod(skillFile, info.Mode().Perm()|0o200)
		defer os.Chmod(skillFile, info.Mode().Perm())
	}
	if err := utils.SetFrontmatterValue(skillFile, "name", name); err != nil {
		return fmt.Errorf("failed to set prefixed name: %w", err)
	}
	return nil
}

const EditedRemovalReason = "edited copy or unverifiable contents (sync --force to remove)"

// KeepOrphanCopy allows stale manifest entries for missing copies to be cleared.
func (m *Manifest) KeepOrphanCopy(name, path string) bool {
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return false
	}
	return m.KeepCopy(name, path, nil)
}

func (r *PruneResult) keepEditedCopy(m *Manifest, name, path string) bool {
	if !m.KeepOrphanCopy(name, path) {
		return false
	}
	r.Warnings = append(r.Warnings, name+": kept "+EditedRemovalReason)
	r.LocalDirs = append(r.LocalDirs, name)
	return true
}

// PruneOrphanCopies removes managed copies that no longer exist in source.
func PruneOrphanCopies(targetPath, sourcePath string, include, exclude []string, targetName, targetNaming string, dryRun bool) (*PruneResult, error) {
	allSourceSkills, err := DiscoverSourceSkills(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills for pruning: %w", err)
	}
	sc := config.ResourceTargetConfig{Path: targetPath, TargetNaming: targetNaming, Include: include, Exclude: exclude}
	return pruneOrphanCopiesWithConfig(targetName, sc, allSourceSkills, sourcePath, true, false, false, dryRun)
}

// PruneOrphanCopiesWithSkills is like PruneOrphanCopies but accepts pre-discovered skills.
func PruneOrphanCopiesWithSkills(targetPath, sourcePath string, allSourceSkills []DiscoveredSkill, include, exclude []string, targetName, targetNaming string, dryRun bool) (*PruneResult, error) {
	sc := config.ResourceTargetConfig{Path: targetPath, TargetNaming: targetNaming, Include: include, Exclude: exclude}
	return pruneOrphanCopiesWithConfig(targetName, sc, allSourceSkills, sourcePath, false, false, false, dryRun)
}

// pruneOrphanCopiesWithConfig keeps live external links that replaced copies.
// With keepEmpty it also preserves copies of empty or unreadable source folders;
// force then removes those of empty ones. With hold it removes no copy, also
// under force, and lists those it would have in Held.
func pruneOrphanCopiesWithConfig(targetName string, sc config.ResourceTargetConfig, allSourceSkills []DiscoveredSkill, sourcePath string, keepEmpty, hold, force, dryRun bool) (*PruneResult, error) {
	targetPath := sc.Path
	result := &PruneResult{}

	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	resolution, err := ResolveTargetSkillsForTarget(targetName, sc, allSourceSkills)
	if err != nil {
		return nil, err
	}
	validTargetNames := resolution.NamesToKeep("copy", targetPath, manifest)
	legacyNames := resolution.LegacyNames("copy", targetPath, manifest)

	var empty *EmptySources
	if keepEmpty {
		empty = NewEmptySources(targetPath, sourcePath, manifest)
		empty.force = force
	}
	var sources *targetSourceIndex
	managedBefore := len(manifest.Managed)
	for entryName := range manifest.Managed {
		if validTargetNames[entryName] {
			continue
		}
		if _, keepLegacy := legacyNames[entryName]; keepLegacy {
			continue
		}

		entryPath := filepath.Join(targetPath, entryName)
		if manifest.ForgetReplacedCopy(entryName, entryPath, sourcePath) {
			continue
		}
		if sources == nil {
			sources = newTargetSourceIndex(allSourceSkills)
		}
		if sources.holds(entryPath) {
			continue // a source kept inside the target
		}
		if empty.Keeps(entryName) {
			continue
		}
		// Before the edited-copy check, whose advice to use force would not remove it.
		if HoldCopy(hold, entryPath) {
			result.Held = append(result.Held, entryName)
			continue
		}
		if !force && result.keepEditedCopy(manifest, entryName, entryPath) {
			continue
		}
		if dryRun {
			fmt.Fprintf(DiagOutput, "[dry-run] Would remove orphan copy: %s\n", entryPath)
		} else {
			if err := os.RemoveAll(entryPath); err != nil {
				result.Warnings = append(result.Warnings,
					fmt.Sprintf("%s: failed to remove: %v", entryName, err))
				continue
			}
			manifest.Remove(entryName)
		}
		result.Removed = append(result.Removed, entryName)
	}

	sort.Strings(result.Held)
	for _, w := range empty.Warnings() {
		result.Warnings = append(result.Warnings, targetName+": "+w)
	}

	if !dryRun && len(manifest.Managed) != managedBefore {
		if err := WriteManifest(targetPath, manifest); err != nil {
			return result, fmt.Errorf("failed to write manifest: %w", err)
		}
	}

	return result, nil
}

// CheckStatusCopy checks the status of a target in copy mode.
// Returns: status, managed count, local count.
func CheckStatusCopy(targetPath, sourcePath string) (TargetStatus, int, int) {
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

	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return StatusUnknown, 0, 0
	}

	// Count managed entries that actually exist on disk
	managedCount := 0
	for name := range manifest.Managed {
		if info, err := os.Stat(filepath.Join(targetPath, name)); err == nil && info.IsDir() {
			managedCount++
		}
	}

	// Count local (non-managed) entries
	localCount := 0
	entries, _ := os.ReadDir(targetPath)
	var scan localClassifier
	for _, entry := range entries {
		items, _ := scan.localSkillsInEntry(targetPath, entry.Name(), sourcePath, "copy", manifest, nil)
		localCount += len(items)
	}

	if managedCount > 0 || len(manifest.Managed) > 0 {
		return StatusCopied, managedCount, localCount
	}

	return StatusHasFiles, 0, localCount
}

// DirStampWithIgnore returns a number that changes when a non-ignored file in
// dir is added, removed, renamed or written, or becomes executable or stops
// being so: a hash of every path, size, ModTime and executable bit. It never
// reads file content and skips .git directories. An empty dir has stamp 0.
func DirStampWithIgnore(dir string, ignorePatterns []string) (int64, error) {
	return dirStamp(dir, ignorePatterns, nil)
}

func dirStamp(dir string, ignorePatterns []string, executable *[]string) (int64, error) {
	h := sha256.New()
	hasFile, hasSymlink := false, false
	ignore := compileFileIgnore(ignorePatterns)
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, relErr := filepath.Rel(dir, path)
		if relErr != nil {
			return relErr
		}
		relPath = strings.ReplaceAll(relPath, "\\", "/")
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			if relPath != "." && ignore.CanSkipDir(relPath) {
				return filepath.SkipDir
			}
			return nil
		}
		if isFileIgnored(ignore, relPath, false) {
			return nil
		}
		// Symlink targets can change without updating the link mtime.
		// Disable the fast path for symlink-containing skills.
		if utils.IsLinkMode(path, info.Mode()) {
			hasSymlink = true
			return nil
		}
		hasFile = true
		if executable != nil && isExecutable(info) {
			*executable = append(*executable, relPath)
		}
		// Include both states so a legacy stamp cannot hide a removed executable bit.
		fmt.Fprintf(h, "%s\x00%d\x00%d\x00%t\x00", relPath, info.Size(), info.ModTime().UnixNano(), isExecutable(info))
		return nil
	})
	if err != nil {
		return 0, err
	}
	if hasSymlink {
		return 0, fmt.Errorf("fast path not supported for directories containing symlinks")
	}
	if !hasFile {
		return 0, nil
	}
	return int64(binary.BigEndian.Uint64(h.Sum(nil))>>1) | 1, nil // positive: 0 means no record
}

// CopyDiffStamp also checks links before diff can report a new, edited or
// missing copy. A valid stamp already proves there are no links to check.
func CopyDiffStamp(dir string, ignorePatterns []string) (stamp int64, valid bool, linkErr error) {
	return copyStamp(dir, ignorePatterns, nil)
}

func copyStamp(dir string, ignorePatterns []string, executable *[]string) (int64, bool, error) {
	stamp, err := dirStamp(dir, ignorePatterns, executable)
	if err == nil {
		return stamp, true, nil
	}
	err = walkCopiedFiles(dir, "", map[string]bool{}, compileFileIgnore(ignorePatterns), func(string, string) error { return nil })
	return 0, false, err
}

const HeldCopyReason = "not pruned: a skill could not be copied because of a link"

// HoldCopy reports whether a failed link leaves this directory as a possible
// last copy of a moved skill. Links and non-directories are not copies.
func HoldCopy(hold bool, path string) bool {
	if !hold {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// ExecutableChangedReason is the diff reason for a copy whose contents match
// the source but where a file became executable or stopped being so.
const ExecutableChangedReason = "executable bit changed"

// CopyModeChanges distinguishes a source chmod from a local edit. A local
// change holds the entire copy, including any pending source changes. Do not
// advance its stamp until the conflict is resolved.
func (m *Manifest) CopyModeChanges(src, targetPath, name string, ignorePatterns []string, validStamp bool) (changed, local bool) {
	if !recordedCopy(m, name) {
		return false, false
	}
	previous, known := m.Executables[name]
	files, err := CopiedFiles(src, ignorePatterns)
	if err != nil {
		return false, true
	}
	wasExecutable := make(map[string]bool, len(previous))
	for _, rel := range previous {
		wasExecutable[rel] = true
	}
	for rel, info := range files {
		copied, err := os.Stat(filepath.Join(targetPath, name, filepath.FromSlash(rel)))
		if err != nil || isExecutable(info) == isExecutable(copied) {
			continue
		}
		// On upgrade, an old stamp cannot identify which side changed.
		// Allow removing execute permission but never grant it by guessing.
		if isExecutable(info) && (!known || wasExecutable[rel]) {
			// Never restore execute permission removed locally, even for
			// a Git-tracked manifest whose cache must stay untouched.
			return false, true
		}
		if known && !isExecutable(info) && !wasExecutable[rel] {
			local = true
		}
		changed = true
	}
	// A tracked stamp cannot be refreshed after a mode-only change.
	if !changed || !validStamp || gitenv.IsTracked(targetPath, ManifestFile) {
		return false, false
	}
	return !local, local
}

func isExecutable(info os.FileInfo) bool { return info.Mode()&0o111 != 0 }

// DirChecksum computes a deterministic SHA256 checksum of a directory.
// It hashes sorted relative paths and file contents.
func DirChecksum(dir string) (string, error) {
	return DirChecksumWithIgnore(dir, nil)
}

// DirChecksumWithIgnore computes a deterministic checksum of non-ignored files in dir.
func DirChecksumWithIgnore(dir string, ignorePatterns []string) (string, error) {
	return dirChecksum(dir, nil, ignorePatterns)
}

// dirChecksum is DirChecksumWithIgnore with skillFile, unless nil, hashed in
// place of the SKILL.md in dir.
func dirChecksum(dir string, skillFile []byte, ignorePatterns []string) (string, error) {
	var entries []checksumEntry
	err := collectChecksumEntries(dir, "", &entries, map[string]bool{}, compileFileIgnore(ignorePatterns))
	if err != nil {
		return "", err
	}

	// Sort for deterministic output
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].relPath < entries[j].relPath
	})

	return hashSortedChecksumEntries(entries, skillFile)
}

func hashSortedChecksumEntries(entries []checksumEntry, skillFile []byte) (string, error) {
	h := sha256.New()
	separator := []byte{0}
	var buf [32 << 10]byte
	for _, e := range entries {
		io.WriteString(h, e.relPath)
		h.Write(separator)

		if skillFile != nil && e.relPath == "SKILL.md" {
			h.Write(skillFile)
			h.Write(separator)
			continue
		}

		f, err := os.Open(e.path)
		if err != nil {
			return "", err
		}
		for {
			n, readErr := f.Read(buf[:])
			if n > 0 {
				h.Write(buf[:n])
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				_ = f.Close()
				return "", readErr
			}
		}
		_ = f.Close()

		h.Write(separator)
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type checksumEntry struct {
	relPath string
	path    string
}

// collectChecksumEntries recursively collects file entries for checksumming.
// Directory symlinks are dereferenced to hash effective copied content.
func collectChecksumEntries(root, relPrefix string, entries *[]checksumEntry, active map[string]bool, ignore *skillignore.Matcher) error {
	return walkCopiedFiles(root, relPrefix, active, ignore, func(relPath, path string) error {
		*entries = append(*entries, checksumEntry{relPath: relPath, path: path})
		return nil
	})
}

// CopiedFiles lists, by skill-relative path, the files copy mode copies from
// dir under ignorePatterns. Directory symlinks are followed as the copy does.
func CopiedFiles(dir string, ignorePatterns []string) (map[string]os.FileInfo, error) {
	files := map[string]os.FileInfo{}
	err := walkCopiedFiles(dir, "", map[string]bool{}, compileFileIgnore(ignorePatterns), func(relPath, path string) error {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		files[relPath] = info
		return nil
	})
	return files, err
}

// walkCopiedFiles calls visit for each file the copy walk copies from root,
// with its skill-relative path. Directory symlinks are dereferenced.
func walkCopiedFiles(root, relPrefix string, active map[string]bool, ignore *skillignore.Matcher, visit func(relPath, path string) error) error {
	resolvedRoot, err := resolveLinkRoot(root)
	if err != nil {
		return fmt.Errorf("failed to resolve checksum root %s: %w", root, err)
	}
	if active[resolvedRoot] {
		return fmt.Errorf("detected symlink directory cycle while checksumming: %s", root)
	}
	active[resolvedRoot] = true
	defer delete(active, resolvedRoot)

	// The root link has already been resolved and entered in the cycle set.
	root = resolvedRoot
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// Normalize path separators for cross-platform consistency
		relPath = strings.ReplaceAll(relPath, "\\", "/")
		if relPath == "." {
			relPath = ""
		}

		fullRelPath := relPath
		if relPrefix != "" {
			if fullRelPath == "" {
				fullRelPath = relPrefix
			} else {
				fullRelPath = relPrefix + "/" + fullRelPath
			}
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			if fullRelPath != "" && ignore.CanSkipDir(fullRelPath) {
				return filepath.SkipDir
			}
			return nil
		}
		if isFileIgnored(ignore, fullRelPath, false) {
			return nil
		}

		// A symlink can point to a directory. In copy mode we dereference
		// directory symlinks, so checksum should include effective contents.
		if utils.IsLinkMode(path, info.Mode()) {
			targetInfo, statErr := os.Stat(path)
			if statErr != nil {
				return &linkError{statErr}
			}
			if targetInfo.IsDir() {
				resolvedDir, resolveErr := filepath.EvalSymlinks(path)
				if resolveErr != nil {
					return fmt.Errorf("failed to resolve symlink directory %s: %w", path, resolveErr)
				}
				return walkCopiedFiles(resolvedDir, fullRelPath, active, ignore, visit)
			}
		}

		return visit(fullRelPath, path)
	})
}
