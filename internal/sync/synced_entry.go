package sync

import (
	"os"
	"path/filepath"

	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// SkillSyncedToTarget reports whether sync has placed the skill at relPath in
// the skills directory targetPath under mode. resolution is the target's
// ResolveTargetSkillsForTarget result, so a caller asking about many skills
// resolves the target once; it may be nil in symlink mode, which links the
// whole directory and so ignores filters and naming.
func SkillSyncedToTarget(resolution *TargetSkillResolution, mode, targetPath, sourcePath, relPath string) bool {
	if mode == "symlink" {
		return CheckStatus(targetPath, sourcePath) == StatusLinked
	}
	if resolution == nil {
		return false
	}
	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return false
	}
	taken := resolution.ValidTargetNames()
	for _, resolved := range resolution.Skills {
		if resolved.Skill.RelPath != relPath {
			continue
		}
		// A managed entry still under an earlier naming's name counts as synced.
		if legacy, err := findLegacyTargetEntry(mode, targetPath, resolved, taken, manifest); err == nil && legacy.name != "" {
			return true
		}
		return managedAtTargetName(mode, targetPath, resolved, manifest)
	}
	return false
}

func managedAtTargetName(mode, targetPath string, resolved ResolvedTargetSkill, manifest *Manifest) bool {
	entry := filepath.Join(targetPath, resolved.TargetName)
	info, err := os.Lstat(entry)
	return err == nil && isManagedTargetEntry(mode, entry, info, resolved, manifest, namedTarget{name: resolved.TargetName})
}

// SyncedSkillCount counts expected skills present under their current or earlier
// names. As in LegacyNames, a shared legacy copy counts for just one skill.
// ignorePatterns are the effective copy-mode patterns.
func (r *TargetSkillResolution) SyncedSkillCount(mode, targetPath string, ignorePatterns []string) int {
	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return 0
	}
	taken := r.ValidTargetNames()
	count := 0
	for _, skill := range r.Skills {
		if managedAtTargetName(mode, targetPath, skill, manifest) ||
			mode == "copy" && sameAsOtherSkillsCopy(targetPath, skill, manifest, ignorePatterns) {
			count++
		} else if legacy, err := findLegacyTargetEntry(mode, targetPath, skill, taken, manifest); err == nil && legacy.name != "" {
			count++
			taken[legacy.name] = true
		}
	}
	return count
}

// sameAsOtherSkillsCopy reports whether the copy at the skill's name is recorded
// as another skill's but holds what this one would copy, as after a skill moved
// under standard naming. Sync and diff call that copy up to date.
func sameAsOtherSkillsCopy(targetPath string, skill ResolvedTargetSkill, manifest *Manifest, ignorePatterns []string) bool {
	entry := filepath.Join(targetPath, skill.TargetName)
	info, err := os.Lstat(entry)
	if err != nil || !heldByAnotherSkill("copy", entry, info, skill, manifest) {
		return false
	}
	checksum, err := DirChecksumWithIgnore(skill.Skill.SourcePath, ignorePatterns)
	return err == nil && checksum == manifest.Managed[skill.TargetName]
}

// AgentSyncedToTarget reports whether sync has placed agent in targetDir.
// mode is the target's agents mode (empty is merge); extension is its
// agents extension, whose outputs are tracked in the manifest.
func AgentSyncedToTarget(mode, extension, extensionsDir, targetDir, sourceDir string, agent resource.DiscoveredResource) bool {
	one := []resource.DiscoveredResource{agent}
	if extension != "" {
		spec, _ := ResolveExtensionSpec(extension, extensionsDir)
		synced, _ := ExtensionOutputStatus(targetDir, spec, one)
		return synced[0]
	}
	switch EffectiveAgentMode(mode) {
	case "symlink":
		return CheckStatus(targetDir, sourceDir) == StatusLinked
	case "copy":
		return SyncedAgentCopies(targetDir, one) == 1
	default:
		link := filepath.Join(targetDir, agent.FlatName)
		return utils.IsSymlinkOrJunction(link) && IsSymlinkToSource(link, agent.AbsPath)
	}
}
