package sync

import (
	"fmt"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// TargetRoot says what a target folder is, so every command treats a
// folder that is itself a link the way sync does.
type TargetRoot int

const (
	// TargetRootPlain is not a link: a directory, a file, or nothing.
	TargetRootPlain TargetRoot = iota
	// TargetRootSourceLink links to the source: symlink mode, or left over from it.
	TargetRootSourceLink
	// TargetRootExternalLink is another tool's link (a dotfiles manager) to a
	// directory. Sync works through it, so it counts as that directory.
	TargetRootExternalLink
	// TargetRootBrokenLink is another tool's link to nothing or to a file.
	TargetRootBrokenLink
)

// ClassifyTargetRoot reports what the target folder at path is.
func ClassifyTargetRoot(path, sourcePath string) TargetRoot {
	path = filepath.Clean(path) // a trailing slash would hide that it is a link
	if !utils.IsSymlinkOrJunction(path) {
		return TargetRootPlain
	}
	if IsSymlinkToSource(path, sourcePath) {
		return TargetRootSourceLink
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return TargetRootExternalLink
	}
	return TargetRootBrokenLink
}

// FolderLinkReason is why a diff lists a target for which LeftSymlinkMode holds.
const FolderLinkReason = "still a link to the whole source folder"

// FolderToLinkReason is why a diff lists a symlink mode target whose own folder
// the next sync replaces with a link.
const FolderToLinkReason = "still a folder of its own, not a link to the source"

// The other reasons AgentsFolderChange gives.
const (
	FolderElsewhereReason = "symlink points elsewhere"
	LocalAgentReason      = "local copy (sync agents --force to replace)"
	// ForeignAgentLinkReason is the diff reason for a link that sync agents keeps.
	ForeignAgentLinkReason = "link that leads elsewhere (sync agents --force to replace)"
)

// ForeignExtraLinkReason is the diff reason for a link that sync extras keeps.
const ForeignExtraLinkReason = "link that leads elsewhere (sync extras --force to replace)"

// UnreadableExtraReason is the diff reason for a copy that cannot be compared
// with its source, such as when either file is unreadable.
const UnreadableExtraReason = "cannot compare contents"

// Diff reasons for an extra's file that sync cannot simply write. Only
// FolderInPlaceReason is one that sync --force solves.
const (
	FolderInPlaceReason = "a folder is in its place"
	FolderBlocksReason  = "a folder is in its place; move it out first"
	OwnSourceReason     = "is its own source; use a different source or target folder"
)

// ExtraFolderInPlace returns the diff reason for a real folder at path, where a
// file of a directory extra belongs, or "" when there is none. Sync --force
// replaces it when it is empty, or when an extension converts the file.
func ExtraFolderInPlace(path string, converted bool) string {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() || utils.IsLinkMode(path, info.Mode()) {
		return ""
	}
	if entries, err := os.ReadDir(path); !converted && (err != nil || len(entries) > 0) {
		return FolderBlocksReason
	}
	return FolderInPlaceReason
}

// ExtraFileBlocked returns the diff reason why no sync writes a single-file
// extra, or "" when one can.
func ExtraFileBlocked(f ExtraFile) string {
	if f.Mode != "copy" && HoldsSource(f.Target, f.Source) {
		return OwnSourceReason
	}
	if ExtraFolderInPlace(f.Target, false) != "" {
		return FolderBlocksReason
	}
	return ""
}

// LeftSymlinkMode reports whether an agents or extras target of another mode is
// still symlink mode's folder link, which the next sync replaces. Its entries
// are the source's own, so a diff must not list them as local files.
func LeftSymlinkMode(mode, path, sourcePath string) bool {
	return EffectiveMode(mode) != "symlink" && ClassifyTargetRoot(path, sourcePath) == TargetRootSourceLink
}

// leaveSymlinkMode removes the folder link that symlink mode left at path, so a
// sync in another mode writes to a folder of the target's own instead of the
// source. Another tool's link stays. left is also true in a dry run, which
// keeps the link: what is read through it is the source, not the target.
func leaveSymlinkMode(path, sourcePath, modeName string, dryRun bool) (left bool, err error) {
	if ClassifyTargetRoot(path, sourcePath) != TargetRootSourceLink {
		return false, nil
	}
	if dryRun {
		fmt.Fprintf(DiagOutput, "[dry-run] Would convert from symlink mode to %s mode: %s\n", modeName, path)
		return true, nil
	}
	if err := os.Remove(path); err != nil {
		return false, fmt.Errorf("failed to remove symlink for %s conversion: %w", modeName, err)
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return false, fmt.Errorf("failed to create target directory after symlink conversion: %w", err)
	}
	return true, nil
}

// ResolveTargetRoot returns the directory a skills or agents target folder
// stands for: where another tool's link leads, even when nothing is there
// yet, or else path itself. Backup and restore use it so they act on the files
// sync wrote and keep the link, while a link to the source still has
// nothing of its own.
func ResolveTargetRoot(path, sourcePath string) string {
	switch ClassifyTargetRoot(path, sourcePath) {
	case TargetRootExternalLink:
		return sourcewalk.Canonical(path)
	case TargetRootBrokenLink:
		// A link to nothing leads where restore can make the directory; a
		// link to a file stays, so backup skips it.
		if dest, err := utils.ResolveLinkTarget(path); err == nil {
			if _, err := os.Lstat(dest); os.IsNotExist(err) {
				return sourcewalk.Canonical(dest)
			}
		}
	}
	return path
}

// rootLinkStatus is the merge and copy status of a target folder that cannot
// hold skills of that mode, with done false when the caller should count the
// skills in it: a plain directory, or the directory an external link leads to.
func rootLinkStatus(targetPath, sourcePath string, info os.FileInfo) (TargetStatus, bool) {
	switch ClassifyTargetRoot(targetPath, sourcePath) {
	case TargetRootSourceLink: // symlink mode, or left over from it
		return StatusLinked, true
	case TargetRootBrokenLink:
		return StatusConflict, true
	case TargetRootPlain:
		if !info.IsDir() {
			return StatusUnknown, true
		}
	}
	return StatusUnknown, false
}

// SkillsFolderKeptBy is config.SkillsPathKeptBy that also follows links: a
// target whose folder leads to the same directory as name's shares it, either
// way round. A folder that links to the source is never shared, since
// removing it leaves other targets' links as they are.
func SkillsFolderKeptBy(targets map[string]config.TargetConfig, name string, leaving map[string]bool, sourcePath string) string {
	if keeper := config.SkillsPathKeptBy(targets, name, leaving); keeper != "" {
		return keeper
	}
	self := targets[name]
	path := config.ExpandPath(self.SkillsConfig().Path)
	if path == "" || ClassifyTargetRoot(path, sourcePath) == TargetRootSourceLink {
		return ""
	}
	resolved := sourcewalk.Canonical(path)
	for other, target := range targets {
		sc := target.SkillsConfig()
		if other == name || leaving[other] || sc.Path == "" || !sc.IsEnabled() {
			continue
		}
		if utils.PathsEqual(sourcewalk.Canonical(config.ExpandPath(sc.Path)), resolved) {
			return other
		}
	}
	return ""
}

// AgentsFolderKeptBy checks agent writers independently of skills settings.
func AgentsFolderKeptBy(targets map[string]config.TargetConfig, name string, leaving map[string]bool, source string, projectMode bool) (path, keeper string) {
	folders := make(map[string]config.TargetConfig, len(targets))
	for key, target := range targets {
		if dir := ResolveAgentTargetPath(target, nil, key, projectMode); dir != "" {
			folders[key] = config.TargetConfig{Path: dir}
		}
	}
	path = folders[name].Path
	if path == "" {
		return "", ""
	}
	// Count the source itself.
	folders["the agents source"] = config.TargetConfig{Path: source}
	// A parent alias can expose the same directory entry under two names.
	// Leave the final component intact: distinct links to the source are independent.
	if ClassifyTargetRoot(path, source) == TargetRootSourceLink {
		for other, folder := range folders {
			if other != name && !leaving[other] && filepath.Base(path) == filepath.Base(folder.Path) && utils.SameDir(filepath.Dir(path), filepath.Dir(folder.Path)) {
				return path, other
			}
		}
	}
	return path, SkillsFolderKeptBy(folders, name, leaving, source)
}
