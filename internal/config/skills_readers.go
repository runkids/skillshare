package config

import (
	"path/filepath"
	"slices"
	"sort"
)

// SkillsAlsoReadBy names the configured targets with skills switched off whose
// tool still reads the skills folder of target name, as its own default folder
// or one it also scans (universal's ~/.agents/skills is read by gemini, pi and omp).
// Only built-in tools are known readers, an account target reading as its
// Agent; custom targets never appear. It returns nil when name has skills off
// itself. projectRoot is "" in global
// mode; in project mode, target paths are absolute (ResolveProjectTargets).
func SkillsAlsoReadBy(targets map[string]TargetConfig, name, projectRoot string) []string {
	tc, ok := targets[name]
	if !ok || !tc.SkillsConfig().IsEnabled() {
		return nil
	}
	folder := skillsFolder(tc)
	if folder == "" {
		return nil
	}
	var names []string
	for other, otc := range targets {
		if other == name || otc.SkillsConfig().IsEnabled() {
			continue
		}
		if targetReadsSkills(other, otc, folder, projectRoot) {
			names = append(names, other)
		}
	}
	sort.Strings(names)
	return names
}

// SkillsFolderReadBy names the configured targets, other than those leaving,
// whose tool reads folder without syncing its own skills into it, with skills
// on or off: what stays in folder reaches those tools too. Only built-in tools
// are known readers. projectRoot is "" in global mode.
func SkillsFolderReadBy(targets map[string]TargetConfig, folder, projectRoot string, leaving map[string]bool) []string {
	folder = filepath.Clean(ExpandPath(folder))
	var names []string
	for name, tc := range targets {
		if leaving[name] || (tc.SkillsConfig().IsEnabled() && skillsFolder(tc) == folder) {
			continue
		}
		if targetReadsSkills(name, tc, folder, projectRoot) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// SkillsSharedWith names the other targets with skills on that write to the
// same skills folder as target name, or nil when name has skills off itself.
func SkillsSharedWith(targets map[string]TargetConfig, name string) []string {
	tc, ok := targets[name]
	if !ok || !tc.SkillsConfig().IsEnabled() {
		return nil
	}
	folder := skillsFolder(tc)
	if folder == "" {
		return nil
	}
	var names []string
	for other, otc := range targets {
		if other != name && otc.SkillsConfig().IsEnabled() && skillsFolder(otc) == folder {
			names = append(names, other)
		}
	}
	sort.Strings(names)
	return names
}

// SkillsReadFrom names the configured targets with skills on whose skills
// folder the built-in tool name reads. name need not be configured, so the
// add-target list can say a tool already sees another target's skills.
// A folder name itself syncs skills into is not another source.
func SkillsReadFrom(targets map[string]TargetConfig, name, projectRoot string) []string {
	return skillsReadFrom(targets, name, projectRoot, true)
}

// SkillsReadFromOff names the configured targets with skills off whose skills
// folder the tool name reads. Unlike SkillsReadFrom it keeps one in the folder
// name syncs into: that is another source once name's own skills go off.
func SkillsReadFromOff(targets map[string]TargetConfig, name, projectRoot string) []string {
	return skillsReadFrom(targets, name, projectRoot, false)
}

func skillsReadFrom(targets map[string]TargetConfig, name, projectRoot string, enabled bool) []string {
	var own string
	if tc, ok := targets[name]; ok && enabled && tc.SkillsConfig().IsEnabled() {
		own = skillsFolder(tc)
	}
	var names []string
	for other, otc := range targets {
		if other == name || otc.SkillsConfig().IsEnabled() != enabled {
			continue
		}
		if folder := skillsFolder(otc); folder != "" && folder != own && targetReadsSkills(name, targets[name], folder, projectRoot) {
			names = append(names, other)
		}
	}
	sort.Strings(names)
	return names
}

func skillsFolder(tc TargetConfig) string {
	raw := tc.SkillsConfig().Path
	if raw == "" {
		return ""
	}
	return filepath.Clean(ExpandPath(raw))
}

// targetReadsSkills reports whether the tool of target name reads folder. An
// account target reads what its Agent reads, with the paths inside the Agent's
// config directory moved into its own (TargetScanPaths).
func targetReadsSkills(name string, tc TargetConfig, folder, projectRoot string) bool {
	if tc.projectRoot != "" {
		return slices.Contains(TargetScanFolders(name, tc, projectRoot), folder)
	}
	if tc.Agent == "" && !tc.ownFolders {
		return ToolReadsSkills(name, folder, projectRoot)
	}
	return scansFolder(TargetScanPaths(name, tc, projectRoot != ""), folder, projectRoot)
}

// ToolReadsSkills reports whether the built-in tool name reads folder, a cleaned
// absolute path. projectRoot is "" in global mode.
func ToolReadsSkills(name, folder, projectRoot string) bool {
	return scansFolder(RuntimeScanPaths(name, projectRoot != ""), folder, projectRoot)
}

// scansFolder reports whether one of paths is folder, a project's relative
// paths taken from projectRoot.
func scansFolder(paths []string, folder, projectRoot string) bool {
	for _, p := range paths {
		if ScanPathIn(p, projectRoot) == folder {
			return true
		}
	}
	return false
}

// ScanPathIn returns a scan path as a cleaned folder path. A project's scan
// paths are relative and are taken from projectRoot, which is "" in global
// mode, so they compare with the absolute paths project targets resolve to.
func ScanPathIn(p, projectRoot string) string {
	if projectRoot != "" && !filepath.IsAbs(p) {
		p = filepath.Join(projectRoot, p)
	}
	return filepath.Clean(p)
}
