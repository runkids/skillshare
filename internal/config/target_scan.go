package config

import (
	"cmp"
	"slices"
)

// ScanTools returns the built-in tools whose scan rules target name follows: for
// a target of a project in the global config, each tool of its folder group;
// otherwise its own name, or its Agent's for an account target.
func ScanTools(name string, tc TargetConfig) []string {
	if tc.projectRoot == "" {
		return []string{ScanAgent(name, tc)}
	}
	if len(tc.sharedSkillTargets) == 0 {
		_, tool, _ := SplitProjectTarget(name)
		return []string{tool}
	}
	tools := make([]string, 0, len(tc.sharedSkillTargets))
	for _, id := range tc.sharedSkillTargets {
		_, tool, _ := SplitProjectTarget(id.Name)
		tools = append(tools, tool)
	}
	return tools
}

// TargetScanRoot is the folder a target's project scan paths are taken from:
// its project's for a target of a project in the global config, else
// projectRoot, which is "" in global mode.
func TargetScanRoot(tc TargetConfig, projectRoot string) string {
	return cmp.Or(tc.projectRoot, projectRoot)
}

// TargetScanFolders returns the cleaned folders the tools of target name read
// skills from. A project's tools read only its project folders here: the
// global folders they also read are cross_scope's concern.
func TargetScanFolders(name string, tc TargetConfig, projectRoot string) []string {
	root := TargetScanRoot(tc, projectRoot)
	var paths []string
	if tc.projectRoot == "" {
		paths = TargetScanPaths(name, tc, root != "")
	} else {
		for _, tool := range ScanTools(name, tc) {
			paths = append(paths, RuntimeScanPaths(tool, true)...)
		}
	}
	folders := make([]string, 0, len(paths))
	for _, p := range paths {
		if folder := ScanPathIn(p, root); !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	return folders
}

// TargetLoadsOneSkillPerName reports whether every tool of target name keeps
// one skill per name (LoadsOneSkillPerName).
func TargetLoadsOneSkillPerName(name string, tc TargetConfig) bool {
	for _, tool := range ScanTools(name, tc) {
		if !LoadsOneSkillPerName(tool) {
			return false
		}
	}
	return true
}

// WritesSkills reports whether sync puts skills in the target's folder: skills
// are on, and it is not the target of a project that declares no skills, which
// excludes every skill. Such a target still syncs its folder, pruning what it
// manages there, so the checks of what sync does to a folder (shared paths,
// folder conflicts, who keeps a folder) count it. DetectPathOverlap and
// cross_target_discovery leave it out, as writer and as scanner, as they do a
// target with skills off.
func (tc TargetConfig) WritesSkills() bool {
	return tc.SkillsConfig().Path != "" && tc.SkillsConfig().IsEnabled() && !tc.noSkills
}
