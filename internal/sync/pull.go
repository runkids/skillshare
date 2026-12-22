package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ErrAlreadyExists is returned when a skill or agent already exists in source
// and --force was not specified.
var ErrAlreadyExists = errors.New("already exists in source")

// ErrHoldsSkills prevents collect from deleting other installed skills.
var ErrHoldsSkills = errors.New("source folder holds other skills; collect cannot replace it")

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
	// file, a folder without SKILL.md, a broken link, a hidden name.
	NotLocal LocalKind = iota
	// LocalSkill is a folder holding a skill, which collect copies into the source.
	LocalSkill
	// ForeignSkill is a link to a skill outside the source that skillshare did
	// not make, such as one another tool installed. Sync and collect leave it alone.
	ForeignSkill
)

// ClassifyLocal reports what the entry name in targetPath is. The target
// status count, collect and diff all use it, so they list the same skills.
// In copy mode, folders the manifest records are skillshare's copies; in merge
// mode they are listed until sync prunes them, so collect can still keep them.
func ClassifyLocal(targetPath, name, sourcePath, syncMode string, manifest *Manifest) LocalKind {
	if utils.IsHidden(name) {
		return NotLocal
	}
	path := filepath.Join(targetPath, name)
	info, err := os.Lstat(path)
	if err != nil {
		return NotLocal
	}
	// The SKILL.md check costs a stat, so it runs last.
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
	return LocalSkill
}

// FindLocalSkills finds the skills collect can copy from a target directory:
// the entries ClassifyLocal reports as LocalSkill.
// syncMode should be the target's current sync mode ("merge", "copy", or "symlink").
func FindLocalSkills(targetPath, sourcePath, syncMode string) ([]LocalSkillInfo, error) {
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

	manifest, _ := ReadManifest(targetPath)

	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if ClassifyLocal(targetPath, entry.Name(), sourcePath, syncMode, manifest) != LocalSkill {
			continue
		}
		skillPath := filepath.Join(targetPath, entry.Name())
		skillInfo, err := os.Lstat(skillPath)
		if err != nil {
			continue
		}
		skills = append(skills, LocalSkillInfo{
			Name:    entry.Name(),
			Path:    skillPath,
			ModTime: skillInfo.ModTime(),
		})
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

// Collect must preserve groups. A root skill can be replaced only if the
// incoming copy includes all its children. Discover from the source to
// exclude bundled target copies.
func wouldDropSkills(source, dest, incoming string) (bool, error) {
	if utils.IsSymlinkOrJunction(dest) {
		return false, nil
	}
	info, err := os.Stat(dest)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil || !info.IsDir() {
		return false, err
	}

	root := utils.ResolveSymlink(source)
	skills, _, _, err := discoverSourceSkillsInternal(source, discoverOptions{
		includeIgnored: true,
		pruneDir: func(path string) bool {
			if filepath.Dir(path) != root {
				return false
			}
			st, err := os.Stat(path)
			return err != nil || !os.SameFile(st, info)
		},
	})
	if err != nil {
		return false, err
	}
	for _, child := range skills {
		_, rel, nested := strings.Cut(child.RelPath, "/")
		if nested && !(HasSkillFile(dest) && HasSkillFile(filepath.Join(incoming, rel))) {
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

	for _, skill := range skills {
		dest := filepath.Join(sourcePath, skill.Name)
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
		drops, err := wouldDropSkills(sourcePath, dest, skill.Path)
		if err != nil {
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
