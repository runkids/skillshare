package projects

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"skillshare/internal/config"
	res "skillshare/internal/resource"
	ssync "skillshare/internal/sync"
)

// Compare the proposed tools and filters under both names. Only changes
// caused by the rename need guarding, not deliberate filter edits.
func checkProjectRename(cfg *config.Config, root, old string, next config.ManagedProject) error {
	groups, err := next.ToolGroups(root)
	if err != nil {
		return err
	}
	var skills []ssync.DiscoveredSkill
	if next.Skills != nil && next.Skills.IsEnabled() && ssync.EffectiveMode(cmp.Or(next.Skills.Mode, cfg.Mode)) != "symlink" {
		skills, err = ssync.DiscoverSourceSkills(cfg.EffectiveSkillsSource(), cfg.SkillsWalk())
		if err != nil {
			return fmt.Errorf("cannot check skills before renaming: %w", err)
		}
	}
	var agents []res.DiscoveredResource
	if next.Agents != nil && next.Agents.IsEnabled() && next.Agents.Mode != "symlink" {
		all, err := res.AgentKind{}.Discover(cfg.EffectiveAgentsSource())
		if err != nil {
			return fmt.Errorf("cannot check agents before renaming: %w", err)
		}
		agents, err = ssync.FilterAgents(res.ActiveAgents(all), next.Agents.Include, next.Agents.Exclude)
		if err != nil {
			return err
		}
	}

	nameAfter := next.ProjectName(root)
	var changes []string
	for _, group := range groups {
		items := func(name string) (map[string]bool, error) {
			selected := map[string]bool{}
			target := config.ProjectTargetName(name, group.Target())
			if len(skills) > 0 {
				sc := *next.Skills
				sc.TargetNaming = cmp.Or(sc.TargetNaming, cfg.TargetNaming)
				if len(group.Tools) > 1 {
					for _, tool := range group.Tools {
						sc.SharedTargets = append(sc.SharedTargets, config.SkillTargetIdentity{Name: config.ProjectTargetName(name, tool)})
					}
				}
				resolution, err := ssync.ResolveTargetSkillsForTarget(target, sc, skills)
				if err != nil {
					return nil, err
				}
				for _, skill := range resolution.Skills {
					selected["skill "+skill.Skill.RelPath] = true
				}
			}
			if len(agents) > 0 && group.AgentsPath != "" {
				matches, _ := ssync.SelectTargetAgents(agents, target, *next.Agents)
				for _, agent := range matches {
					selected["agent "+agent.RelPath] = true
				}
			}
			return selected, nil
		}
		before, err := items(old)
		if err != nil {
			return err
		}
		after, err := items(nameAfter)
		if err != nil {
			return err
		}
		target := config.ProjectTargetName(nameAfter, group.Target())
		for _, item := range slices.Sorted(maps.Keys(before)) {
			if !after[item] {
				changes = append(changes, target+" would lose "+item)
			}
		}
		for _, item := range slices.Sorted(maps.Keys(after)) {
			if !before[item] {
				changes = append(changes, target+" would also get "+item)
			}
		}
	}
	if len(changes) > 0 {
		return fmt.Errorf("project not renamed: %s. Adjust targets or project filters first", strings.Join(changes, "; "))
	}
	return nil
}
