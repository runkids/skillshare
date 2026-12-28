package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

func cmdStatusProject(root string) error {
	if err := requireProjectConfig(root, false); err != nil {
		return err
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return err
	}

	walk := runtime.skillsWalk()
	sp := ui.StartSpinner("Discovering skills...")
	discovered, stats, discoverErr := sync.DiscoverSourceSkillsWithStats(runtime.sourcePath, walk)
	if discoverErr != nil {
		discovered = nil
	}
	trackedRepos := extractTrackedRepos(runtime.sourcePath, walk)
	sp.Stop()
	printSkippedSourceLinkWarnings(walk, false)

	agentCount := -1
	if agents, err := (resource.AgentKind{}).Discover(runtime.agentsSourcePath); err == nil && dirExists(runtime.agentsSourcePath) {
		agentCount = len(agents)
	}
	show := func(path string) string { return projectStatusPath(runtime.root, path) }
	counts := sync.CountSkills(discovered)
	printSourceStatus(runtime.sourcePath, runtime.agentsSourcePath, show, counts.Skills, agentCount, stats, counts.Variants,
		findDuplicates(runtime.sourcePath, discovered))
	printTrackedReposStatus(runtime.sourcePath, discovered, trackedRepos)
	if err := printProjectTargetsStatus(runtime, discovered, discoverErr == nil && !walk.Follow.Incomplete()); err != nil {
		return err
	}

	if len(runtime.config.Extras) > 0 {
		printExtrasStatus(runtime.config.Extras, func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDirProject(extra, runtime.config.EffectiveExtrasSource(root), root)
		})
	}

	printAuditStatus(runtime.config.Audit)

	return nil
}

func cmdStatusProjectJSON(root string) error {
	if err := requireProjectConfig(root, true); err != nil {
		return err
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return writeJSONError(err)
	}

	walk := runtime.skillsWalk()
	output := statusJSONOutput{
		Version: version,
	}

	discovered, stats, discoverErr := sync.DiscoverSourceSkillsWithStats(runtime.sourcePath, walk)
	sourceComplete := discoverErr == nil && !walk.Follow.Incomplete()
	trackedRepos := extractTrackedRepos(runtime.sourcePath, walk)

	printSkippedSourceLinkWarnings(walk, true)
	output.Source = statusJSONSource{
		Path:        runtime.sourcePath,
		Exists:      dirExists(runtime.sourcePath),
		Skillignore: buildSkillignoreJSON(stats),
	}
	counts := sync.CountSkills(discovered)
	output.SkillCount, output.VariantCount = counts.Skills, counts.Variants
	output.DuplicateCount = len(findDuplicates(runtime.sourcePath, discovered))
	output.TrackedRepos = buildTrackedRepoJSON(runtime.sourcePath, true, trackedRepos, discovered, walk)
	warningSkills := variantWarningSkills(runtime.sourcePath, runtime.targets, "merge", walk, discovered)

	for _, entry := range runtime.config.Targets {
		target, ok := runtime.targets[entry.Name]
		if !ok {
			continue
		}
		sc := target.SkillsConfig()
		mode := sc.Mode
		if mode == "" {
			mode = "merge"
		}
		res := getTargetStatusDetail(target, runtime.sourcePath, mode, sync.EffectiveFileIgnorePatterns(runtime.config.Ignore))
		output.Targets = append(output.Targets, statusJSONTarget{
			Name:        entry.Name,
			Path:        sc.Path,
			Mode:        mode,
			Status:      res.statusStr,
			SyncedCount: res.syncedCount,
			Include:     sc.Include,
			Exclude:     sc.Exclude,

			SkillsEnabled:  sc.IsEnabled(),
			Warning:        skillTargetWarning(target, mode, warningSkills),
			FilterWarnings: skillFilterWarnings(sc, mode, discovered, sourceComplete),
		})
	}

	policy := audit.ResolvePolicy(audit.PolicyInputs{
		ConfigProfile:   runtime.config.Audit.Profile,
		ConfigThreshold: runtime.config.Audit.BlockThreshold,
		ConfigDedupe:    runtime.config.Audit.DedupeMode,
		ConfigAnalyzers: runtime.config.Audit.EnabledAnalyzers,
	})
	output.Audit = statusJSONAudit{
		Profile:   string(policy.Profile),
		Threshold: policy.Threshold,
		Dedupe:    string(policy.DedupeMode),
		Analyzers: policy.EffectiveAnalyzers(),
	}

	output.Agents = buildProjectAgentStatusJSON(runtime)

	return writeJSON(&output)
}

// buildProjectAgentStatusJSON builds the agents section for project status --json.
func buildProjectAgentStatusJSON(rt *projectRuntime) *statusJSONAgents {
	exists := dirExists(rt.agentsSourcePath)
	result := &statusJSONAgents{
		Source: rt.agentsSourcePath,
		Exists: exists,
	}

	if !exists {
		return result
	}

	agents, discoverErr := resource.AgentKind{}.Discover(rt.agentsSourcePath)
	result.Count = len(agents)

	builtinAgents := config.ProjectAgentTargets()
	for _, entry := range rt.config.Targets {
		agentPath := resolveProjectAgentTargetPath(entry, builtinAgents, rt.root)
		if agentPath == "" {
			continue
		}

		ac := entry.AgentsConfig()
		expected, err := expectedAgentsForTarget(ac, entry.Name, agents)
		if err != nil {
			expected = resource.ActiveAgents(agents) // invalid include/exclude: keep .agentignore at least
		}
		linked := countLinkedAgents(ac, agentPath, rt.agentsSourcePath, expected)
		result.Targets = append(result.Targets, statusJSONAgentTarget{
			Name:     entry.Name,
			Path:     agentPath,
			Expected: len(expected),
			Linked:   linked,
			Drift:    linked != len(expected) && len(expected) > 0,

			FilterWarnings: agentFilterWarnings(ac, agents, discoverErr == nil),
		})
	}

	return result
}

// resolveProjectAgentTargetPath resolves the agent path for a project target entry.
func resolveProjectAgentTargetPath(entry config.ProjectTargetEntry, builtinAgents map[string]config.TargetConfig, projectRoot string) string {
	ac := entry.AgentsConfig()
	if ac.Path != "" {
		return resolveProjectPath(projectRoot, ac.Path)
	}
	if builtin, ok := builtinAgents[entry.Name]; ok {
		return resolveProjectPath(projectRoot, builtin.Path)
	}
	if builtin, ok := config.LookupProjectAgentTarget(entry.Name); ok {
		return resolveProjectPath(projectRoot, builtin.Path)
	}
	return ""
}

// printProjectTargetsStatus prints each project target; sourceComplete is as
// for printTargetsStatus.
func printProjectTargetsStatus(runtime *projectRuntime, discovered []sync.DiscoveredSkill, sourceComplete bool) error {
	warningSkills := variantWarningSkills(runtime.sourcePath, runtime.targets, "merge", runtime.skillsWalk(), discovered)
	builtinAgents := config.ProjectAgentTargets()
	agentsExist := dirExists(runtime.agentsSourcePath)
	var agents []resource.DiscoveredResource
	agentsRead := false
	if agentsExist {
		var err error
		agents, err = (resource.AgentKind{}).Discover(runtime.agentsSourcePath)
		agentsRead = err == nil
	}

	var rows []statusTarget
	var warnings []string
	notSynced := 0
	for _, entry := range runtime.config.Targets {
		target, ok := runtime.targets[entry.Name]
		if !ok {
			rows = append(rows, statusTarget{name: entry.Name, skills: statusCell{mark: ui.MarkFail, text: "target not found"}})
			continue
		}

		sc := target.SkillsConfig()
		mode := sc.Mode
		if mode == "" {
			mode = "merge"
		}
		res := getTargetStatusDetail(target, runtime.sourcePath, mode, sync.EffectiveFileIgnorePatterns(runtime.config.Ignore))
		if warning := skillTargetWarning(target, mode, warningSkills); warning != "" {
			warnings = append(warnings, entry.Name+": "+warning)
		}

		// A target with skills off expects nothing, so it has no drift.
		expected := 0
		if sc.IsEnabled() && (mode == "merge" || mode == "copy") {
			resolution, err := sync.ResolveTargetSkillsForTarget(entry.Name, sc, discovered)
			if err != nil {
				return fmt.Errorf("target %s has invalid include/exclude config: %w", entry.Name, err)
			}
			expected = len(resolution.Skills)
			synced := resolution.SyncedSkillCount(mode, sc.Path, sync.EffectiveFileIgnorePatterns(runtime.config.Ignore))
			notSynced = max(notSynced, res.countInPlace(synced, expected))
		} else if sc.IsEnabled() && (len(sc.Include) > 0 || len(sc.Exclude) > 0) {
			warnings = append(warnings, entry.Name+": include/exclude ignored in symlink mode")
		}
		for _, w := range skillFilterWarnings(sc, mode, discovered, sourceComplete) {
			warnings = append(warnings, entry.Name+": "+w)
		}

		row := statusTarget{name: entry.Name, path: projectStatusPath(runtime.root, sc.Path), skills: skillsCell(res, sc.Path, mode, expected)}
		if sc.IsEnabled() {
			row.mode = mode
		}
		if agentsExist {
			if agentPath := resolveProjectAgentTargetPath(entry, builtinAgents, runtime.root); agentPath != "" {
				ac := entry.AgentsConfig()
				expected, err := expectedAgentsForTarget(ac, entry.Name, agents)
				if err != nil {
					return err
				}
				preserved := 0
				linked := countLinkedAgents(ac, agentPath, runtime.agentsSourcePath, expected, &preserved)
				row.agents = agentsCell(linked, len(expected), preserved)
				for _, w := range agentFilterWarnings(ac, agents, agentsRead) {
					warnings = append(warnings, entry.Name+": agents "+w)
				}
			}
		}
		rows = append(rows, row)
	}
	printStatusTargets(rows, agentsExist, warnings, notSynced)
	return nil
}

// projectStatusPath shows a target folder relative to the project root when
// it is inside the project.
func projectStatusPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return utils.FoldHomePath(path)
}
