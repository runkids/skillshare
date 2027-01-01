package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ErrAlreadyExists is returned when a skill or agent already exists in source
// and --force was not specified.
var ErrAlreadyExists = errors.New("already exists in source")

// ErrHoldsSkills prevents collect from deleting other installed skills.
var ErrHoldsSkills = errors.New("source folder holds other skills; rename the skill in the target to collect it")

// ErrFollowedLink prevents collect from replacing a user's source link.
var ErrFollowedLink = errors.New("followed source link preserved; collect cannot replace it")

// ErrSelfCollect prevents collect from copying an entry onto itself, which
// --force would otherwise delete before copying (the input is the output).
var ErrSelfCollect = errors.New("already in source; collect cannot copy it onto itself")

// LocalSkillInfo describes a local skill in a target directory
type LocalSkillInfo struct {
	Name       string
	Path       string
	TargetName string
	Size       int64
	ModTime    time.Time
}

// PullOptions holds options for pull operation
type PullOptions struct {
	DryRun bool
	Force  bool
	Walk   sourcewalk.Options
}

// PullResult describes the result of a pull operation
type PullResult struct {
	Pulled   []string
	Skipped  []string
	Warnings map[string]string
	Failed   map[string]error
}

// HasSkillFile reports whether dir holds a regular SKILL.md file; a folder
// without one (a scratch dir) is not a skill, and a FIFO would block a copy.
func HasSkillFile(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "SKILL.md"))
	return err == nil && info.Mode().IsRegular()
}

// ForeignSkillReason describes a link to another tool's skill in a target.
const ForeignSkillReason = "skill from another tool"

// LocalKind is what an entry of a target's skills folder is to collect.
type LocalKind int

const (
	// NotLocal is an entry sync put there, or one that holds no skill: a plain
	// file, a folder without SKILL.md, a broken link, a hidden name. A skill
	// folder the source root's ignore rules disable is NotLocal too.
	NotLocal LocalKind = iota
	// LocalSkill is a folder holding a skill, which collect copies into the source.
	LocalSkill
	// ForeignSkill is a link to a skill outside the source that skillshare did
	// not make, such as one another tool installed. Sync and collect leave it alone.
	ForeignSkill
)

// ClassifyLocal reports what the entry name in targetPath is. The target
// status count, collect and diff all use it, so they list the same skills.
// Copy mode excludes all recorded folders. After switching to merge, edited
// copies remain collectable until sync, unless the source root's ignore rules
// disable them. A prefixed name rewritten by sync also looks edited because the
// manifest records the original checksum.
func ClassifyLocal(targetPath, name, sourcePath, syncMode string, manifest *Manifest, ignorePatterns ...string) LocalKind {
	var scan localClassifier
	return scan.classify(targetPath, name, sourcePath, syncMode, manifest, ignorePatterns...)
}

// localClassifier classifies the entries of one scan. It reads the source root's
// ignore rules once, on the first folder that needs them.
type localClassifier struct {
	ignore *skillignore.Matcher
}

func (c *localClassifier) classify(targetPath, name, sourcePath, syncMode string, manifest *Manifest, ignorePatterns ...string) LocalKind {
	if utils.IsHidden(name) {
		return NotLocal
	}
	path := filepath.Join(targetPath, name)
	info, err := os.Lstat(path)
	if err != nil {
		return NotLocal
	}
	// Check SKILL.md before hashing a recorded directory.
	if utils.IsLinkMode(path, info.Mode()) {
		absSource, absErr := filepath.Abs(sourcePath)
		if absErr != nil || manifest.Records(name) || linksIntoSource(path, absSource) || !HasSkillFile(path) {
			return NotLocal
		}
		return ForeignSkill
	}
	if !info.IsDir() || (syncMode == "copy" && manifest.Records(name)) || !HasSkillFile(path) {
		return NotLocal
	}
	return c.classifySkill(path, name, sourcePath, manifest, ignorePatterns)
}

// classifySkill checks a real skill directory against its destination name.
func (c *localClassifier) classifySkill(path, name, sourcePath string, manifest *Manifest, ignorePatterns []string) LocalKind {
	if c.ignore == nil {
		c.ignore = skillignore.ReadMatcher(sourcePath)
	}
	if disabledInSource(c.ignore, sourcePath, name) {
		return NotLocal
	}
	if manifest.copyUnedited(name, path, ignorePatterns) {
		return NotLocal
	}
	return LocalSkill
}

// disabledInSource reports whether the source root's ignore rules match a target
// folder's name, or the existing source skill it stands for: a nested one, or
// on a case-insensitive disk one spelled in another case.
func disabledInSource(ignore *skillignore.Matcher, sourcePath, name string) bool {
	if !ignore.HasRules() {
		return false
	}
	if ignore.Match(name, true) || ignore.Match(migrationOrigin(&Manifest{}, sourcePath, name), true) {
		return true
	}
	sourceSkill := filepath.Join(sourcePath, name)
	if _, err := os.Stat(sourceSkill); os.IsNotExist(err) {
		return false
	}
	entries, _ := sourcewalk.ReadDir(sourcePath, sourcewalk.Options{})
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		return strings.EqualFold(e.Name(), name) && ignore.Match(e.Name(), true) &&
			utils.SameDir(filepath.Join(sourcePath, e.Name()), sourceSkill)
	})
}

// FindLocalSkills finds the skills collect can copy from a target directory:
// the entries ClassifyLocal reports as LocalSkill.
// syncMode should be the target's current sync mode ("merge", "copy", or "symlink").
func FindLocalSkills(targetPath, sourcePath, syncMode string, ignorePatterns ...string) ([]LocalSkillInfo, error) {
	var skills []LocalSkillInfo

	// Check if target exists
	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return skills, nil // Empty list if target doesn't exist
		}
		return nil, err
	}

	// If target and source are one directory — symlink mode, including a
	// dotfiles-style source link that makes their spellings differ — there
	// are no local skills: every entry is already in the source. Compare
	// directory identity, not path spellings.
	if utils.SameDir(targetPath, sourcePath) {
		return skills, nil
	}

	// If it's an external symlink (e.g., dotfiles manager), follow it and scan.
	if utils.IsLinkMode(targetPath, info.Mode()) {
		resolved, statErr := os.Stat(targetPath)
		if statErr != nil || !resolved.IsDir() {
			return skills, nil
		}
		// Fall through to scan the resolved directory
	}

	// Without it, skillshare's own copies would pass for local skills.
	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var scan localClassifier
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]string)
	for _, entry := range entries {
		items, err := scan.localSkillsInEntry(targetPath, entry.Name(), sourcePath, syncMode, manifest, ignorePatterns)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if prev, ok := seen[item.Name]; ok {
				return nil, fmt.Errorf("ambiguous skill name %q: %q and %q", item.Name, prev, item.Path)
			}
			seen[item.Name] = item.Path
			skills = append(skills, item)
		}
	}
	return skills, nil
}

// LocalSkillsInEntry lists collectable skills under one target entry for diff.
// Like status, diff skips unreadable entries. Collect reports scan errors.
func LocalSkillsInEntry(targetPath, name, sourcePath, mode string, manifest *Manifest, ignorePatterns []string) []LocalSkillInfo {
	var scan localClassifier
	items, _ := scan.localSkillsInEntry(targetPath, name, sourcePath, mode, manifest, ignorePatterns)
	return items
}

func (c *localClassifier) localSkillsInEntry(targetPath, name, sourcePath, mode string, manifest *Manifest, ignorePatterns []string) ([]LocalSkillInfo, error) {
	if utils.IsHidden(name) || (mode == "copy" && manifest.Records(name)) {
		return nil, nil
	}
	path := filepath.Join(targetPath, name)
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || utils.IsLinkMode(path, info.Mode()) {
		return nil, nil
	}
	if HasSkillFile(path) {
		name = strings.ReplaceAll(filepath.ToSlash(name), "/", utils.NestedSeparator)
		if c.classifySkill(path, name, sourcePath, manifest, ignorePatterns) != LocalSkill {
			return nil, nil
		}
		return []LocalSkillInfo{{Name: name, Path: path, ModTime: info.ModTime()}}, nil
	}
	// Only direct children can be recorded in the target manifest.
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var skills []LocalSkillInfo
	for _, child := range entries {
		if !child.IsDir() || utils.IsHidden(child.Name()) {
			continue
		}
		items, err := c.localSkillsInEntry(targetPath, filepath.Join(name, child.Name()), sourcePath, mode, nil, ignorePatterns)
		if err != nil {
			return nil, err
		}
		skills = append(skills, items...)
	}
	return skills, nil
}

// PullSkill copies a single skill from target to source
func PullSkill(skill LocalSkillInfo, sourcePath string, force bool, walks ...sourcewalk.Options) error {
	destPath := filepath.Join(sourcePath, skill.Name)
	if utils.SameDir(skill.Path, destPath) {
		return ErrSelfCollect
	}
	if force && len(walks) > 0 {
		if _, ok := walks[0].Follow.Resolve(destPath); ok && utils.IsSymlinkOrJunction(destPath) {
			return ErrFollowedLink
		}
	}

	// Check if skill already exists in source
	if _, err := os.Stat(destPath); err == nil && !force {
		return ErrAlreadyExists
	}
	return copyIntoSource(skill.Path, sourcePath, skill.Name, force)
}

// copyIntoSource copies the skill at path to name in the source. The copy is
// made under a hidden sibling and swapped in once complete, so a failed one
// leaves name as it was: free to retry, or holding the old skill.
func copyIntoSource(path, sourcePath, name string, force bool) (err error) {
	source, err := sourcefs.Create(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()

	staged := ".skillshare-collect-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	stagedPath := filepath.Join(sourcePath, staged)
	defer func() {
		if err != nil {
			err = errors.Join(err, source.RemoveAll(staged))
		}
	}()
	// Skip .git directories: collect brings user content, not repository metadata.
	if err := copyDirectorySkipGit(path, stagedPath); err != nil {
		return err
	}
	destPath := filepath.Join(sourcePath, name)
	// --force replaces a link itself, never what it points at.
	if force && utils.IsSymlinkOrJunction(destPath) {
		if err := source.Unlink(name); err != nil {
			return fmt.Errorf("failed to remove existing: %w", err)
		}
	}
	return install.SwapStagedIntoSource(sourcePath, stagedPath, destPath, nil)
}

// Preserve groups and any children missing from a replacement skill.
// Source discovery excludes a skill's bundled target dot folders.
func wouldDropSkills(dest, incoming string) (bool, error) {
	if _, err := os.Stat(dest); os.IsNotExist(err) || utils.IsSymlinkOrJunction(dest) {
		return false, nil
	}
	skills, _, _, err := discoverSourceSkillsInternal(dest, discoverOptions{
		includeIgnored:  true,
		failOnWalkError: true,
	})
	if err != nil {
		return false, err
	}
	rootSkill := HasSkillFile(dest)
	for _, child := range skills {
		top, _, _ := strings.Cut(child.RelPath, "/")
		if !rootSkill || (!sourcewalk.TargetDotDirs[top] && !HasSkillFile(filepath.Join(incoming, child.RelPath))) {
			return true, nil
		}
	}
	return false, nil
}

// PullSkills pulls multiple skills to source
func PullSkills(skills []LocalSkillInfo, sourcePath string, opts PullOptions) (*PullResult, error) {
	result := &PullResult{
		Failed:   make(map[string]error),
		Warnings: make(map[string]string),
	}

	// Dashboard requests can arrive after the source rules have changed.
	ignore := skillignore.ReadMatcher(sourcePath)
	claimed := make(map[string]string)
	for _, skill := range skills {
		if target, ok := claimed[skill.Name]; ok {
			result.skipDuplicate(skill.Name, target)
			continue
		}
		claimed[skill.Name] = skill.TargetName
		dest := filepath.Join(sourcePath, skill.Name)
		if disabledInSource(ignore, sourcePath, skill.Name) {
			result.Skipped = append(result.Skipped, skill.Name)
			result.Warnings[skill.Name] = "disabled in source"
			continue
		}
		if utils.SameDir(skill.Path, dest) {
			result.Skipped = append(result.Skipped, skill.Name)
			result.Warnings[skill.Name] = ErrSelfCollect.Error()
			continue
		}
		if opts.Force {
			if _, ok := opts.Walk.Follow.Resolve(dest); ok && utils.IsSymlinkOrJunction(dest) {
				result.Skipped = append(result.Skipped, skill.Name)
				result.Warnings[skill.Name] = ErrFollowedLink.Error()
				continue
			}
		}
		drops, err := wouldDropSkills(dest, skill.Path)
		if err != nil && opts.Force {
			result.Failed[skill.Name] = err
			continue
		}
		if drops {
			result.Skipped = append(result.Skipped, skill.Name)
			result.Warnings[skill.Name] = ErrHoldsSkills.Error()
			continue
		}
		if opts.DryRun {
			// Preview must match apply: an entry already in source is
			// skipped without --force, not predicted as pulled.
			if !opts.Force {
				if _, err := os.Stat(dest); err == nil {
					claimed[skill.Name] = ""
					result.Skipped = append(result.Skipped, skill.Name)
					continue
				}
			}
			result.Pulled = append(result.Pulled, skill.Name)
			continue
		}

		err = PullSkill(skill, sourcePath, opts.Force, opts.Walk)
		if err != nil {
			if errors.Is(err, ErrFollowedLink) || errors.Is(err, ErrSelfCollect) {
				result.Skipped = append(result.Skipped, skill.Name)
				result.Warnings[skill.Name] = err.Error()
			} else if errors.Is(err, ErrAlreadyExists) {
				claimed[skill.Name] = ""
				result.Skipped = append(result.Skipped, skill.Name)
			} else {
				result.Failed[skill.Name] = err
			}
			continue
		}

		result.Pulled = append(result.Pulled, skill.Name)
	}

	return result, nil
}

// CalculateDirSize calculates total size of a directory by walking all files.
func CalculateDirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

func (r *PullResult) skipDuplicate(name, target string) {
	r.Skipped = append(r.Skipped, name)
	if _, ok := r.Warnings[name]; !ok && target != "" {
		r.Warnings[name] = fmt.Sprintf("in more than one target; selected the one from %s", target)
	}
}
