package main

import (
	"fmt"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

func cmdCollectProject(opts collectOptions, root string, start time.Time) (collectLogSummary, error) {
	summary := newCollectLogSummary(kindSkills, "project", opts)

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return summary, collectCommandError(err, opts.jsonOutput)
	}

	opts.targetName = runtime.config.ResolveTargetKey(opts.targetName)
	targets, err := selectCollectProjectTargets(runtime, opts.targetName, opts.collectAll, opts.jsonOutput)
	if err != nil {
		return summary, collectCommandError(err, opts.jsonOutput)
	}
	if targets == nil {
		return summary, nil
	}

	return runCollectPlan(collectPlan{
		kind: kindSkills, source: runtime.sourcePath, walk: runtime.skillsWalk(),
		scan: func() collectResources {
			skills, scanErrs := collectLocalSkills(targets, runtime.sourcePath, "", sync.EffectiveFileIgnorePatterns(runtime.config.Ignore))
			return toCollectResources(skills, scanErrs, runtime.sourcePath, skillDisplayItem, sync.PullSkills)
		},
	}, opts, start, "project")
}

func selectCollectProjectTargets(runtime *projectRuntime, targetName string, collectAll, jsonOutput bool) (map[string]config.TargetConfig, error) {
	if targetName != "" {
		if t, ok := runtime.targets[targetName]; ok {
			return map[string]config.TargetConfig{targetName: t}, nil
		}
		return nil, fmt.Errorf("target '%s' not found in project config", targetName)
	}

	if len(runtime.targets) == 0 {
		return runtime.targets, nil
	}

	if collectAll || len(runtime.targets) == 1 {
		return runtime.targets, nil
	}

	if jsonOutput {
		return nil, fmt.Errorf("multiple targets found; specify a target name or use --all")
	}

	ui.Warning("Multiple targets found. Specify a target name or use --all")
	ui.Note("Available targets:")
	for _, entry := range runtime.config.Targets {
		ui.Note("  - " + entry.Name)
	}
	return nil, nil
}
