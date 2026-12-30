package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// largeRepoThreshold is the skill count above which the directory-based
// selection UI is shown instead of a flat MultiSelect.
const largeRepoThreshold = 50

// directoryGroup groups discovered skills by their parent directory.
type directoryGroup struct {
	dir    string
	skills []install.SkillInfo
}

// groupSkillsByDirectory groups skills by their first directory segment
// after stripping the given prefix. For example, with prefix "data" and
// path "data/subdir-a/skill", the group key is "subdir-a".
// Root-level skills (no directory segment after prefix) are grouped under "(root)".
// Groups are sorted alphabetically by directory name, with "(root)" first.
func groupSkillsByDirectory(skills []install.SkillInfo, prefix string) []directoryGroup {
	groupMap := make(map[string][]install.SkillInfo)
	for _, s := range skills {
		rel := s.Path
		if prefix != "" {
			rel = strings.TrimPrefix(rel, prefix+"/")
		}
		dir := strings.SplitN(rel, "/", 2)[0]
		// If no slash remained (single segment) or root path, it's a root-level skill
		if dir == rel || dir == "." || s.Path == "." {
			dir = "(root)"
		}
		groupMap[dir] = append(groupMap[dir], s)
	}

	groups := make([]directoryGroup, 0, len(groupMap))
	for dir, dirSkills := range groupMap {
		groups = append(groups, directoryGroup{dir: dir, skills: dirSkills})
	}

	sort.Slice(groups, func(i, j int) bool {
		// "(root)" always first
		if groups[i].dir == "(root)" {
			return true
		}
		if groups[j].dir == "(root)" {
			return false
		}
		return groups[i].dir < groups[j].dir
	})

	return groups
}

func promptSkillSelection(skills []install.SkillInfo) ([]install.SkillInfo, error) {
	// Check for orchestrator structure (root + children)
	var rootSkill *install.SkillInfo
	var childSkills []install.SkillInfo
	for i := range skills {
		if skills[i].Path == "." {
			rootSkill = &skills[i]
		} else {
			childSkills = append(childSkills, skills[i])
		}
	}

	// If orchestrator structure detected, use two-stage selection
	if rootSkill != nil && len(childSkills) > 0 {
		return promptOrchestratorSelection(*rootSkill, childSkills)
	}

	// Large repo: directory-based selection with search
	if len(skills) >= largeRepoThreshold {
		return promptLargeRepoSelection(skills, "")
	}

	// Otherwise, use standard multi-select
	return promptMultiSelect(skills)
}

func promptOrchestratorSelection(rootSkill install.SkillInfo, childSkills []install.SkillInfo) ([]install.SkillInfo, error) {
	// Stage 1: Choose install mode
	cfg := checklistConfig{
		title:        "Install mode",
		singleSelect: true,
		itemName:     "option",
		items: []checklistItemData{
			{label: fmt.Sprintf("Install entire pack (%s + %d children)", rootSkill.Name, len(childSkills)), preSelected: true},
			{label: "Select individual skills"},
		},
	}

	indices, err := runChecklistTUI(cfg)
	if err != nil || len(indices) == 0 {
		return nil, nil
	}

	// Build the full skill list (root first, then children) — used for both
	// "entire pack" and individual selection so the root skill remains a
	// selectable option in the multi-select UI (issue #124).
	allSkills := make([]install.SkillInfo, 0, len(childSkills)+1)
	allSkills = append(allSkills, rootSkill)
	allSkills = append(allSkills, childSkills...)

	// If "entire pack" selected, return all skills
	if indices[0] == 0 {
		return allSkills, nil
	}

	// Stage 2: Select individual skills (root + children)
	return promptMultiSelect(allSkills)
}

// promptLargeRepoSelection asks which folder of a large repo to install
// from, then which skills in it. prefix is unused (kept for caller
// compatibility); the picker keeps its own folder stack.
func promptLargeRepoSelection(skills []install.SkillInfo, _ string) ([]install.SkillInfo, error) {
	for {
		selected, installAll, err := runDirPickerTUI(skills)
		if err != nil {
			return nil, err
		}
		if selected == nil {
			return nil, nil // user cancelled the folder picker
		}
		if installAll {
			return selected, nil
		}
		// Leaf directory — let user pick individual skills
		result, err := promptMultiSelect(selected)
		if err != nil {
			return nil, err
		}
		if result != nil {
			return result, nil
		}
		// User cancelled the skill list — ask for the folder again
	}
}

func promptMultiSelect(skills []install.SkillInfo) ([]install.SkillInfo, error) {
	return runSkillSelectTUI(skills)
}

// selectSkills routes to the appropriate skill selection method:
// --skill filter, --all/--yes auto-select, or interactive prompt.
func selectSkills(skills []install.SkillInfo, opts install.InstallOptions) ([]install.SkillInfo, error) {
	switch {
	case opts.HasSkillFilter():
		if err := checkSharedNames(skills, opts.Skills); err != nil {
			return nil, err
		}
		matched, notFound := filterSkillsByName(skills, opts.Skills)
		if len(notFound) > 0 {
			return nil, fmt.Errorf("skills not found: %s\nAvailable: %s",
				strings.Join(notFound, ", "), skillNames(skills))
		}
		return matched, nil
	case opts.ShouldInstallAll():
		return skills, nil
	default:
		return promptSkillSelection(skills)
	}
}

// applyExclude removes the skills that exclude names from selected. It supports
// glob patterns (e.g. "test-*"). available are the skills selected comes from:
// one of them called exactly like a pattern is what the pattern means.
func (summary *installLogSummary) applyExclude(selected, available []install.SkillInfo, exclude []string) []install.SkillInfo {
	names := func(skills []install.SkillInfo, match func(name string) bool) (found []string) {
		for _, skill := range skills {
			if match(skill.Name) {
				found = append(found, skill.Name)
			}
		}
		return found
	}
	dropped := make(map[string]bool)
	var missing []string
	for _, pattern := range exclude {
		matched, _ := exactOrGlob(pattern, func(string) ([]string, error) {
			return names(available, func(n string) bool { return n == pattern }), nil
		}, func() ([]string, error) {
			return names(selected, func(n string) bool { return n == pattern || isGlobPattern(pattern) && matchGlob(pattern, n) }), nil
		})
		for _, name := range matched {
			dropped[name] = true
		}
		if len(names(selected, func(n string) bool { return slices.Contains(matched, n) })) == 0 && !slices.Contains(missing, pattern) {
			missing = append(missing, pattern)
		}
	}
	var excluded []string
	filtered := make([]install.SkillInfo, 0, len(selected))
	for _, skill := range selected {
		if dropped[skill.Name] {
			excluded = append(excluded, skill.Name)
		} else {
			filtered = append(filtered, skill)
		}
	}
	if len(missing) > 0 {
		warning := "--exclude matched no selected skills: " + strings.Join(missing, ", ")
		ui.Warning("%s", warning)
		summary.Warnings = append(summary.Warnings, warning)
	}
	if len(excluded) > 0 {
		ui.Note("Excluded " + plural(len(excluded), "skill") + ": " + strings.Join(excluded, ", "))
	}
	return filtered
}

// filterSkillsByName matches requested names against discovered skills.
// It tries exact match first, then glob pattern matching (if the name
// contains wildcards) or case-insensitive substring matching, and last the
// path in the source, which a hub made from installed skills names. "." is the
// skill at the root of the source.
func filterSkillsByName(skills []install.SkillInfo, names []string) (matched []install.SkillInfo, notFound []string) {
	skillByName := make(map[string]install.SkillInfo, len(skills))
	for _, s := range skills {
		if _, taken := skillByName[s.Name]; !taken || s.Path == s.Name {
			skillByName[s.Name] = s
		}
		if s.Path == "." {
			skillByName["."] = s
		}
	}

	for _, name := range names {
		// Try exact match first
		if s, ok := skillByName[name]; ok {
			matched = append(matched, s)
			continue
		}
		if name == "." { // no skill at the root, so not a part of a name either
			notFound = append(notFound, name)
			continue
		}

		// Try glob pattern matching (e.g. "core-*", "test-?")
		if isGlobPattern(name) {
			var globMatches []install.SkillInfo
			for _, s := range skills {
				if matchGlob(name, s.Name) {
					globMatches = append(globMatches, s)
				}
			}
			if len(globMatches) > 0 {
				matched = append(matched, globMatches...)
			} else if s, ok := skillAtPath(skills, name); ok {
				matched = append(matched, s)
			} else {
				notFound = append(notFound, name)
			}
			continue
		}

		// Fall back to case-insensitive substring match
		nameLower := strings.ToLower(name)
		var candidates []install.SkillInfo
		for _, s := range skills {
			if strings.Contains(strings.ToLower(s.Name), nameLower) {
				candidates = append(candidates, s)
			}
		}

		if len(candidates) == 1 {
			matched = append(matched, candidates[0])
		} else if s, ok := skillAtPath(skills, name); ok {
			matched = append(matched, s)
		} else if len(candidates) > 1 {
			suggestions := make([]string, len(candidates))
			for i, c := range candidates {
				suggestions[i] = c.Name
				if len(pathsCalled(candidates, c.Name)) > 1 {
					suggestions[i] = c.Path
				}
			}
			notFound = append(notFound, fmt.Sprintf("%s (did you mean: %s?)", name, strings.Join(suggestions, ", ")))
		} else {
			notFound = append(notFound, name)
		}
	}
	// Overlapping selectors still identify a single install.
	seen := make(map[install.SkillInfo]bool)
	unique := matched[:0]
	for _, s := range matched {
		if !seen[s] {
			seen[s] = true
			unique = append(unique, s)
		}
	}
	return unique, notFound
}

// checkSharedNames refuses a name that several skills have, unless one of them
// is at exactly that path. They can be different skills, so -s does not choose.
func checkSharedNames(skills []install.SkillInfo, names []string) error {
	var shared []string
	for _, name := range names {
		if paths := pathsCalled(skills, name); len(paths) > 1 && !slices.Contains(paths, name) {
			shared = append(shared, fmt.Sprintf("%d skills are called %s: %s\nPick one by its path, such as -s %s",
				len(paths), name, strings.Join(paths, ", "), shellArg(examplePath(paths))))
		}
	}
	if len(shared) == 0 {
		return nil
	}
	return errors.New(strings.Join(shared, "\n"))
}

// pathsCalled returns the paths of the skills called name.
func pathsCalled(skills []install.SkillInfo, name string) (paths []string) {
	for _, s := range skills {
		if s.Name == name {
			paths = append(paths, s.Path)
		}
	}
	return paths
}

// examplePath picks the path to suggest for -s: the root skill, or else one with
// "/", since a path without it can also be a name, which -s tries first.
func examplePath(paths []string) string {
	if slices.Contains(paths, ".") {
		return "."
	}
	return paths[max(0, slices.IndexFunc(paths, func(p string) bool { return strings.Contains(p, "/") }))]
}

// skillAtPath returns the skill at path in the source.
func skillAtPath(skills []install.SkillInfo, path string) (install.SkillInfo, bool) {
	i := slices.IndexFunc(skills, func(s install.SkillInfo) bool { return s.Path == path })
	if i < 0 {
		return install.SkillInfo{}, false
	}
	return skills[i], true
}

// skillNames returns a comma-separated list of skill names for error messages.
func skillNames(skills []install.SkillInfo) string {
	names := make([]string, len(skills))
	for i, s := range skills {
		names[i] = s.Name
	}
	return strings.Join(names, ", ")
}

// printSkillListCompact prints a list of skills with compression for large lists.
// ≤20 skills: print each with SkillBoxCompact. >20: first 10 + "... and N more".
func printSkillListCompact(skills []install.SkillInfo) {
	const threshold = 20
	const showCount = 10

	if len(skills) <= threshold {
		for _, skill := range skills {
			ui.SkillBoxCompact(skill.Name, skill.Path)
		}
		return
	}

	for i := 0; i < showCount; i++ {
		ui.SkillBoxCompact(skills[i].Name, skills[i].Path)
	}
	ui.Note("... and " + plural(len(skills)-showCount, "more skill"))
}

// selectAgents routes agent selection through filter, all, or interactive TUI.
func selectAgents(agents []install.AgentInfo, opts install.InstallOptions) ([]install.AgentInfo, error) {
	switch {
	case opts.HasAgentFilter():
		matched, notFound := filterAgentsByName(agents, opts.AgentNames)
		if len(notFound) > 0 {
			return nil, fmt.Errorf("agents not found: %s", strings.Join(notFound, ", "))
		}
		return matched, nil
	case opts.ShouldInstallAll():
		return agents, nil
	default:
		return promptAgentInstallSelection(agents)
	}
}

// filterAgentsByName returns agents matching any of the given names (case-insensitive).
func filterAgentsByName(agents []install.AgentInfo, names []string) (matched []install.AgentInfo, notFound []string) {
	nameSet := make(map[string]bool, len(names))
	for _, n := range names {
		nameSet[strings.ToLower(n)] = true
	}
	found := make(map[string]bool)
	for _, a := range agents {
		if nameSet[strings.ToLower(a.Name)] {
			matched = append(matched, a)
			found[strings.ToLower(a.Name)] = true
		}
	}
	for _, n := range names {
		if !found[strings.ToLower(n)] {
			notFound = append(notFound, n)
		}
	}
	return
}

// promptAgentInstallSelection shows a multi-select TUI for agent installation.
func promptAgentInstallSelection(agents []install.AgentInfo) ([]install.AgentInfo, error) {
	items := make([]checklistItemData, len(agents))
	for i, a := range agents {
		items[i] = checklistItemData{label: a.Name, desc: a.FileName}
	}
	indices, err := runChecklistTUI(checklistConfig{
		title:    "Select agents to install",
		items:    items,
		itemName: "agent",
	})
	if err != nil {
		return nil, err
	}
	if indices == nil {
		return nil, nil // cancelled
	}
	selected := make([]install.AgentInfo, len(indices))
	for i, idx := range indices {
		selected[i] = agents[idx]
	}
	return selected, nil
}
