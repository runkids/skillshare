package main

import (
	"fmt"
	gosync "sync"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

func cmdDiffProject(root, targetName string, kind resourceKindFilter, opts diffRenderOpts, start time.Time) error {
	if kind == kindAgents {
		return diffProjectAgents(root, targetName, opts, start)
	}
	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return err
	}

	targetName = runtime.config.ResolveTargetKey(targetName)
	var spinner *ui.Spinner
	if !opts.jsonOutput {
		spinner = ui.StartSpinner("Discovering skills")
	}
	walk := runtime.skillsWalk()
	discovered, err := sync.DiscoverSourceSkills(runtime.sourcePath, walk)
	if err != nil {
		if spinner != nil {
			spinner.Fail("Discovery failed")
		}
		return fmt.Errorf("failed to discover skills: %w", err)
	}
	if spinner != nil {
		spinner.Stop()
	}
	printWarningLines(sync.SourceLinkWarnings(walk, true), opts.jsonOutput)

	targets := make([]config.ProjectTargetEntry, len(runtime.config.Targets))
	copy(targets, runtime.config.Targets)

	if targetName != "" {
		found := false
		for _, entry := range runtime.config.Targets {
			if entry.Name == targetName {
				targets = []config.ProjectTargetEntry{entry}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("target '%s' not found", targetName)
		}
	}

	// Resolve each target once, preserving selection diagnostics for the preview.
	type resolvedTarget struct {
		name       string
		target     config.TargetConfig
		mode       string
		resolution *sync.TargetSkillResolution
	}
	var resolved []resolvedTarget
	totalSkills := 0
	hasCopyMode := false
	for _, entry := range targets {
		target, ok := runtime.targets[entry.Name]
		if !ok {
			return fmt.Errorf("target '%s' not resolved", entry.Name)
		}
		sc := target.SkillsConfig()
		// Skills off: nothing is synced, so there is nothing to compare.
		if !sc.IsEnabled() {
			continue
		}
		resolution, err := sync.ResolveTargetSkillsForTarget(entry.Name, sc, discovered)
		if err != nil {
			return fmt.Errorf("target %s has invalid include/exclude config: %w", entry.Name, err)
		}
		mode := sc.Mode
		if mode == "" {
			mode = "merge"
		}
		resolved = append(resolved, resolvedTarget{entry.Name, target, mode, resolution})
		totalSkills += len(resolution.Skills)
		if mode == "copy" {
			hasCopyMode = true
		}
	}

	names := make([]string, len(resolved))
	for i, rt := range resolved {
		names[i] = rt.name
	}
	var progress *diffProgress
	if !opts.jsonOutput {
		progress = newDiffProgress(names, totalSkills, hasCopyMode)
	}

	results := make([]targetDiffResult, len(resolved))
	ignorePatterns := sync.EffectiveFileIgnorePatterns(runtime.config.Ignore)
	sem := make(chan struct{}, 8)
	var wg gosync.WaitGroup
	for i, rt := range resolved {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, rt resolvedTarget) {
			defer wg.Done()
			defer func() { <-sem }()
			progress.startTarget(rt.name)
			r := collectTargetDiff(rt.name, rt.target, runtime.sourcePath, rt.mode, rt.resolution, ignorePatterns, walk.Follow.Incomplete(), progress)
			progress.doneTarget(rt.name, r)
			results[idx] = r
		}(i, rt)
	}
	wg.Wait()

	progress.stop()

	// Extras diff (always included when extras are configured)
	var extrasResults []extraDiffResult
	if len(runtime.config.Extras) > 0 {
		var agentPaths map[string]bool
		if i, _ := findExtraByName(runtime.config.Extras, config.AgentsExtraName); i >= 0 {
			agentPaths = collectAgentTargetPathsProject(root)
		}
		extrasResults = collectExtrasDiff(runtime.config.Extras, projectExtensionsDir(root), func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDirProject(extra, runtime.config.EffectiveExtrasSource(root), root)
		}, func(path string) string { return resolveProjectPath(root, path) }, agentPaths)
	}

	// Merge agent diffs into skill results so they appear together
	results = mergeAgentDiffsProject(root, results, targetName)

	if opts.jsonOutput {
		return diffOutputJSON(results, extrasResults, start, opts.scopeFlag)
	}
	if shouldLaunchTUI(opts.noTUI, nil) && len(results) > 0 {
		return runDiffTUI(results, extrasResults, opts.scopeFlag)
	}
	opts.noTargets = len(runtime.config.Targets) == 0
	renderGroupedDiffs(results, extrasResults, opts)
	return nil
}
