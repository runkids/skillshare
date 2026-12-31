package main

import (
	ssync "skillshare/internal/sync"
)

// cmdAnalyzeProject runs the analyze command in project mode.
func cmdAnalyzeProject(root string, opts *analyzeOptions) error {
	if !projectConfigExists(root) {
		if opts.json {
			return writeJSONError(errProjectNotInitialized)
		}
		return errProjectNotInitialized
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		if opts.json {
			return writeJSONError(err)
		}
		return err
	}

	if opts.targetName == "" && !opts.json && shouldLaunchTUI(opts.noTUI, nil) {
		loadFn := func() analyzeLoadResult {
			discovered, err := ssync.DiscoverSkillsForTargetAnalysis(runtime.sourcePath, ssync.EffectiveFileIgnorePatterns(runtime.config.Ignore), runtime.targets, "", runtime.skillsWalk())
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			entries, err := buildAnalyzeEntries(discovered, runtime.targets, "", runtime.sourcePath, "", runtime.config.Ignore)
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			attachUsage(entries, runtime.targets, root, false)
			return analyzeLoadResult{targets: entries, listing: checkListing(entries, runtime.targets, true, nil)}
		}
		return runAnalyzeTUI(loadFn, "project", opts.filter)
	}

	return runAnalyzeCore(runtime.sourcePath, root, runtime.skillsWalk(), ssync.EffectiveFileIgnorePatterns(runtime.config.Ignore), runtime.targets, "", runtime.config.ContextBudget, "-p", opts)
}
