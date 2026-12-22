package sync

import (
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// TargetRoot says what a skills target folder is, so every command treats a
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

// ClassifyTargetRoot reports what the skills target folder at path is.
func ClassifyTargetRoot(path, sourcePath string) TargetRoot {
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

func targetFolderIdentity(path, sourcePath string) string {
	if ClassifyTargetRoot(path, sourcePath) == TargetRootSourceLink {
		entry := func(p string) string {
			return filepath.Join(sourcewalk.Canonical(filepath.Dir(p)), filepath.Base(p))
		}
		if link := entry(path); !utils.PathsEqual(link, entry(sourcePath)) {
			return link
		}
	}
	return sourcewalk.Canonical(path)
}

// SkillsFolderKeptBy extends config.SkillsPathKeptBy to follow directory aliases.
// For links to the source, only paths to the same link entry share ownership.
// Separate links can be removed independently.
func SkillsFolderKeptBy(targets map[string]config.TargetConfig, name string, leaving map[string]bool, sourcePath string) string {
	if keeper := config.SkillsPathKeptBy(targets, name, leaving); keeper != "" {
		return keeper
	}
	self := targets[name]
	path := config.ExpandPath(self.SkillsConfig().Path)
	if path == "" {
		return ""
	}
	resolved := targetFolderIdentity(path, sourcePath)
	for other, target := range targets {
		sc := target.SkillsConfig()
		if other == name || leaving[other] || sc.Path == "" || !sc.IsEnabled() {
			continue
		}
		if utils.PathsEqual(targetFolderIdentity(config.ExpandPath(sc.Path), sourcePath), resolved) {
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
	return path, SkillsFolderKeptBy(folders, name, leaving, source)
}
