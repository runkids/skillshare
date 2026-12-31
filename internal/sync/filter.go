package sync

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// FilterSkills filters discovered skills by include/exclude patterns.
// Matching uses filepath.Match against DiscoveredSkill.FlatName.
func FilterSkills(skills []DiscoveredSkill, include, exclude []string) ([]DiscoveredSkill, error) {
	includePatterns, excludePatterns, err := normalizedFilterPatterns(include, exclude)
	if err != nil {
		return nil, err
	}

	filtered := make([]DiscoveredSkill, 0, len(skills))
	for _, skill := range skills {
		if shouldSyncFlatName(skill.FlatName, includePatterns, excludePatterns) {
			filtered = append(filtered, skill)
		}
	}

	return filtered, nil
}

// FilterAgents filters discovered agents by include/exclude patterns.
// Agent FlatNames include the .md extension (e.g. "tutor.md"), but filter
// patterns are matched against the name without extension so users can write
// intuitive patterns like "tutor" or "team-*" instead of "tutor.md".
func FilterAgents(agents []resource.DiscoveredResource, include, exclude []string) ([]resource.DiscoveredResource, error) {
	includePatterns, excludePatterns, err := normalizedFilterPatterns(include, exclude)
	if err != nil {
		return nil, err
	}

	filtered := make([]resource.DiscoveredResource, 0, len(agents))
	for _, agent := range agents {
		name := strings.TrimSuffix(agent.FlatName, ".md")
		if shouldSyncFlatName(name, includePatterns, excludePatterns) {
			filtered = append(filtered, agent)
		}
	}

	return filtered, nil
}

// ShouldSyncFlatName returns whether a single flat skill name should be managed
// by the given include/exclude filters.
func ShouldSyncFlatName(flatName string, include, exclude []string) (bool, error) {
	includePatterns, excludePatterns, err := normalizedFilterPatterns(include, exclude)
	if err != nil {
		return false, err
	}
	return shouldSyncFlatName(flatName, includePatterns, excludePatterns), nil
}

// LiteralPattern returns an include/exclude pattern that matches name alone: the
// glob characters a folder name may hold are each put in a class of their own.
// A class, not a backslash, because filepath.Match on Windows has no escape.
func LiteralPattern(name string) string {
	return literalReplacer.Replace(name)
}

var literalReplacer = strings.NewReplacer("[", "[[]", "*", "[*]", "?", "[?]")

func normalizedFilterPatterns(include, exclude []string) ([]string, []string, error) {
	includePatterns, err := normalizePatterns(include)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid include pattern: %w", err)
	}
	excludePatterns, err := normalizePatterns(exclude)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid exclude pattern: %w", err)
	}
	return includePatterns, excludePatterns, nil
}

func normalizePatterns(patterns []string) ([]string, error) {
	if len(patterns) == 0 {
		return nil, nil
	}

	normalized := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		p := strings.TrimSpace(pattern)
		if p == "" {
			continue
		}
		if _, err := filepath.Match(p, ""); err != nil {
			return nil, fmt.Errorf("%q: %w", p, err)
		}
		normalized = append(normalized, p)
	}

	return normalized, nil
}

func matchesAnyPattern(name string, patterns []string) bool {
	_, matched := firstMatchingPattern(name, patterns)
	return matched
}

// firstMatchingPattern returns the first pattern that matches name, or ("", false).
func firstMatchingPattern(name string, patterns []string) (string, bool) {
	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, name)
		if err != nil {
			continue
		}
		if matched {
			return pattern, true
		}
	}
	return "", false
}

func shouldSyncFlatName(name string, includePatterns, excludePatterns []string) bool {
	if len(includePatterns) > 0 && !matchesAnyPattern(name, includePatterns) {
		return false
	}
	if len(excludePatterns) > 0 && matchesAnyPattern(name, excludePatterns) {
		return false
	}
	return true
}

// skillsExcludedWarning is the sync and doctor warning for a target whose
// exclude removes every skill its include selects.
const skillsExcludedWarning = "exclude filter removes every skill the include filter selects, so this target gets no skills"

// excludesEveryInclude reports whether include selects at least one of names
// and exclude then removes every name it selected, so the target gets none of
// them although its include patterns match (#1242). Only include and exclude
// count: a target emptied by a skill's own targets field or by naming checks is
// not blamed on exclude. Invalid patterns report false; FilterSkills reports them.
func excludesEveryInclude(names, include, exclude []string) bool {
	includePatterns, excludePatterns, err := normalizedFilterPatterns(include, exclude)
	if err != nil || len(includePatterns) == 0 || len(excludePatterns) == 0 {
		return false
	}
	selected := false
	for _, name := range names {
		if !matchesAnyPattern(name, includePatterns) {
			continue
		}
		if !matchesAnyPattern(name, excludePatterns) {
			return false
		}
		selected = true
	}
	return selected
}

// skillsExcludeEveryInclude is excludesEveryInclude over skills' flat names,
// which FilterSkills matches.
func skillsExcludeEveryInclude(skills []DiscoveredSkill, include, exclude []string) bool {
	if len(include) == 0 || len(exclude) == 0 {
		return false
	}
	names := make([]string, len(skills))
	for i, skill := range skills {
		names[i] = skill.FlatName
	}
	return excludesEveryInclude(names, include, exclude)
}

// SkillFilterWarnings reports each include pattern that selects no skill, and
// an exclude that removes every skill the include selects, without the target
// name. Sync reports the same two through UnmatchedIncludes and Warnings.
func SkillFilterWarnings(skills []DiscoveredSkill, include, exclude []string) []string {
	var warnings []string
	for _, unmatched := range FindUnmatchedIncludes(include, skills) {
		warnings = append(warnings, unmatched.Warning())
	}
	if skillsExcludeEveryInclude(skills, include, exclude) {
		warnings = append(warnings, skillsExcludedWarning)
	}
	return warnings
}

// AgentFilterWarnings reports each include pattern that selects no agent, and
// an exclude that removes every agent the include selects. Patterns match the
// name without .md, as in FilterAgents. Invalid patterns yield nothing;
// FilterAgents reports them.
func AgentFilterWarnings(agents []resource.DiscoveredResource, include, exclude []string) []string {
	includePatterns, _, err := normalizedFilterPatterns(include, exclude)
	if err != nil || len(includePatterns) == 0 {
		return nil
	}
	names := make([]string, len(agents))
	for i, agent := range agents {
		names[i] = strings.TrimSuffix(agent.FlatName, ".md")
	}
	var warnings []string
	for _, pattern := range includePatterns {
		if !slices.ContainsFunc(names, func(name string) bool { matched, _ := filepath.Match(pattern, name); return matched }) {
			warnings = append(warnings, fmt.Sprintf("include filter %q matches no agent in the source, so it adds nothing to this target", pattern))
		}
	}
	if excludesEveryInclude(names, include, exclude) {
		warnings = append(warnings, "exclude filter removes every agent the include filter selects, so this target gets no agents")
	}
	return warnings
}

// UnmatchedInclude is an include pattern that selects no discovered skill,
// together with the source-path names a bare pattern most likely meant.
type UnmatchedInclude struct {
	Pattern     string
	Suggestions []string
}

// FindUnmatchedIncludes returns the include patterns that select no skill.
// Patterns are matched against the source-path flat name (see FilterSkills), so
// a pattern written with the name the target directory shows selects nothing,
// and the entries a previous pattern created get pruned. exclude is not checked:
// a filter that blocks nothing is the normal state of a spare exclusion.
// Callers must have validated the patterns through FilterSkills first, which is
// also why an invalid pattern yields no report here.
// AllIncludesUnmatched reports whether unmatched covers every effective
// include pattern (blanks are ignored), so the target gets no skills.
func AllIncludesUnmatched(include []string, unmatched []UnmatchedInclude) bool {
	patterns, _ := normalizePatterns(include)
	return len(unmatched) > 0 && len(unmatched) == len(patterns)
}

func FindUnmatchedIncludes(include []string, skills []DiscoveredSkill) []UnmatchedInclude {
	patterns, err := normalizePatterns(include)
	if err != nil || len(patterns) == 0 {
		return nil
	}

	var unmatched []UnmatchedInclude
	for _, pattern := range patterns {
		selected := false
		for _, skill := range skills {
			if matched, _ := filepath.Match(pattern, skill.FlatName); matched {
				selected = true
				break
			}
		}
		if selected {
			continue
		}
		unmatched = append(unmatched, UnmatchedInclude{
			Pattern:     pattern,
			Suggestions: suggestFlatNames(pattern, skills),
		})
	}
	return unmatched
}

// suggestFlatNames returns the flat names whose last path segment is the
// pattern, which is the name the target shows under standard naming. Glob
// patterns get no suggestion, and the result is capped because this is printed
// per target on every sync.
func suggestFlatNames(pattern string, skills []DiscoveredSkill) []string {
	if strings.ContainsAny(pattern, "*?[") {
		return nil
	}

	seen := make(map[string]bool)
	var names []string
	for _, skill := range skills {
		if skill.FlatName == pattern || seen[skill.FlatName] {
			continue
		}
		flat := skill.FlatName
		last := flat
		if i := strings.LastIndex(flat, utils.NestedSeparator); i >= 0 {
			last = flat[i+len(utils.NestedSeparator):]
		}
		if last != pattern {
			continue
		}
		seen[flat] = true
		names = append(names, flat)
	}
	slices.Sort(names)
	if len(names) > 3 {
		names = names[:3]
	}
	return names
}

// SelectTargetSkills returns the source skills a target receives: enabled
// skills that pass its include/exclude filters and whose frontmatter targets
// name it or declare none.
func SelectTargetSkills(skills []DiscoveredSkill, targetName string, sc config.ResourceTargetConfig) ([]DiscoveredSkill, error) {
	selection, err := selectTargetSkills(skills, targetName, sc)
	return selection.Skills, err
}

// SelectTargetSkillsWithDiagnostics also returns selection diagnostics keyed by
// source-relative physical path. Expected exclusions and mismatches are not warnings.
func SelectTargetSkillsWithDiagnostics(skills []DiscoveredSkill, targetName string, sc config.ResourceTargetConfig) ([]DiscoveredSkill, map[string]string, error) {
	selection, err := selectTargetSkills(skills, targetName, sc)
	return selection.Skills, selection.Skipped, err
}

type targetSkillSelection struct {
	Skills   []DiscoveredSkill
	Warnings []string
	Skipped  map[string]string // Physical relative path to its selection diagnostic
}

func enabledSkills(skills []DiscoveredSkill) []DiscoveredSkill {
	return slices.DeleteFunc(slices.Clone(skills), func(s DiscoveredSkill) bool { return s.Disabled || s.dependency })
}

func selectTargetSkills(skills []DiscoveredSkill, targetName string, sc config.ResourceTargetConfig) (targetSkillSelection, error) {
	enabled := enabledSkills(skills)
	filtered, err := FilterSkills(enabled, sc.Include, sc.Exclude)
	if err != nil {
		return targetSkillSelection{}, err
	}
	if len(sc.SharedTargets) == 0 {
		return filterSkillsByTarget(filtered, targetName, targetAgent(targetName, sc), sc.ProjectScope), nil
	}
	selected := make(map[string]bool)
	skipped := make(map[string]string)
	for _, identity := range sc.SharedTargets {
		part := filterSkillsByTarget(filtered, identity.Name, targetAgent(identity.Name, config.ResourceTargetConfig{Agent: identity.Agent}), sc.ProjectScope)
		for _, skill := range part.Skills {
			selected[skill.RelPath] = true
		}
		for rel, warning := range part.Skipped {
			skipped[rel] = warning
		}
	}
	result := targetSkillSelection{Skills: make([]DiscoveredSkill, 0, len(selected)), Skipped: make(map[string]string)}
	for _, skill := range filtered {
		if selected[skill.RelPath] {
			result.Skills = append(result.Skills, skill)
		} else if warning, ok := skipped[skill.RelPath]; ok {
			result.Skipped[skill.RelPath] = warning
			result.Warnings = append(result.Warnings, warning)
		}
	}
	return result, nil
}

func filterSkillsByTarget(skills []DiscoveredSkill, targetName, agent string, project bool) targetSkillSelection {
	variants := make(map[string]int)
	for _, skill := range skills {
		if skill.variantRouting && skill.VariantAgent == agent {
			variants[skill.LogicalID]++
		}
	}
	selection := targetSkillSelection{Skills: make([]DiscoveredSkill, 0, len(skills))}
	for _, skill := range skills {
		if skill.variantRouting {
			if skill.VariantAgent == agent {
				if variants[skill.LogicalID] > 1 {
					warning := fmt.Sprintf("Target %q: skipped ambiguous %s variant %s; use include/exclude or a target override to select one", targetName, agent, skill.RelPath)
					selection.Warnings = append(selection.Warnings, warning)
					if selection.Skipped == nil {
						selection.Skipped = make(map[string]string)
					}
					selection.Skipped[skill.RelPath] = warning
				} else {
					selection.Skills = append(selection.Skills, skill)
				}
			}
			continue
		}
		if skill.Targets == nil {
			selection.Skills = append(selection.Skills, skill)
			continue
		}
		if matchesDeclaredTargets(skill.Targets, targetName, agent, false, project) {
			selection.Skills = append(selection.Skills, skill)
		}
	}
	return selection
}

func matchesDeclaredTargets(declared []string, targetName, agent string, agents, project bool) bool {
	for _, t := range declared {
		if config.MatchesTargetName(t, targetName, agents, project) {
			return true
		}
		if agent != "" && config.MatchesTargetName(t, agent, agents, project) {
			return true
		}
	}
	return false
}

// An explicit empty YAML list parses as nil (all tools). Invalid targets and
// a lone unsupported wildcard must neither deploy nor prune a previous copy.
func holdTarget(targets []string) bool {
	return targets != nil && (len(targets) == 0 || (len(targets) == 1 && targets[0] == "*"))
}

func targetRestrictionWarning(targets []string) string {
	if targets != nil && len(targets) == 0 {
		return "invalid frontmatter targets. Check the YAML and use a target name or a list of names"
	}
	if slices.Contains(targets, "*") {
		return "targets does not support the wildcard *. List target names or omit targets for all tools"
	}
	return ""
}

// FilterAgentsByTarget removes agents whose frontmatter targets field does not
// include the given target name. Agents with nil Targets (no field declared)
// pass through unconditionally. Uses the same explicit target matching as skill selection.
func FilterAgentsByTarget(agents []resource.DiscoveredResource, targetName string) []resource.DiscoveredResource {
	return FilterAgentsForScope(agents, targetName, false)
}

// FilterAgentsForScope is FilterAgentsByTarget for a target in the global config
// or, when project is set, in a project's own config.
func FilterAgentsForScope(agents []resource.DiscoveredResource, targetName string, project bool) []resource.DiscoveredResource {
	return filterAgentsForTarget(agents, targetName, "", project)
}

func filterAgentsForTarget(agents []resource.DiscoveredResource, targetName, agentName string, project bool) []resource.DiscoveredResource {
	filtered := make([]resource.DiscoveredResource, 0, len(agents))
	for _, agent := range agents {
		if agent.Targets == nil || matchesDeclaredTargets(agent.Targets, targetName, agentName, true, project) {
			filtered = append(filtered, agent)
		}
	}
	return filtered
}

// SelectTargetAgents applies frontmatter restrictions and native format
// checks after include/exclude. Extensions validate their own input.
func SelectTargetAgents(agents []resource.DiscoveredResource, name string, ac config.ResourceTargetConfig) ([]resource.DiscoveredResource, []string) {
	selected := filterAgentsForTarget(agents, name, targetAgent(name, ac), ac.ProjectScope)
	var warnings []string
	kept := selected[:0]
	for _, agent := range selected {
		if warning := AgentCompatibilityWarning(agent, name, ac); warning != "" {
			warnings = append(warnings, warning)
			continue
		}
		kept = append(kept, agent)
	}
	return kept, warnings
}

// AgentCompatibilityWarning explains why a per-file delivery is skipped.
func AgentCompatibilityWarning(agent resource.DiscoveredResource, name string, ac config.ResourceTargetConfig) string {
	if !agent.NonMappingTools || ac.Mode == "symlink" || !nativeOpenCode(name, ac) {
		return ""
	}
	return fmt.Sprintf("%s: skipped %s because OpenCode expects a tools mapping. opencode-agents cannot convert Claude tool restrictions. Use a separate agent with permission and targets: [opencode]", name, agent.RelPath)
}

func nativeOpenCode(name string, ac config.ResourceTargetConfig) bool {
	return ac.Extension == "" && targetAgent(name, ac) == "opencode"
}

// AgentFolderWarning checks the full source because a folder link bypasses
// include/exclude and per-agent targets.
func AgentFolderWarning(sourceDir, name string, ac config.ResourceTargetConfig) string {
	if ac.Mode != "symlink" || !nativeOpenCode(name, ac) {
		return ""
	}
	agents, err := (resource.AgentKind{}).DiscoverAll(sourceDir)
	if err != nil {
		return fmt.Sprintf("%s: left the agents folder unchanged because it could not be checked: %v", name, err)
	}
	var files []string
	for _, agent := range agents {
		if agent.NonMappingTools {
			files = append(files, agent.RelPath)
		}
	}
	if len(files) == 0 {
		return ""
	}
	return fmt.Sprintf("%s: left the agents folder unchanged. OpenCode expects a tools mapping in %s. Switch to merge or copy to skip incompatible agents. opencode-agents cannot convert Claude tool restrictions", name, strings.Join(files, ", "))
}
