package main

import (
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/instructions"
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

	shared := func() analyzeInstructionReport {
		res := instructions.Resolver{
			SourceDir: func(extra config.ExtraConfig) string {
				return config.ResolveExtrasSourceDirProject(extra, runtime.config.EffectiveExtrasSource(root), root)
			},
			TargetDir: func(path string) string {
				p := config.ExpandPath(path)
				if filepath.IsAbs(p) {
					return p
				}
				return filepath.Join(root, p)
			},
		}
		return collectInstructions(runtime.config.Extras, res, runtime.targets, root, opts)
	}
	if opts.targetName == "" && !opts.json && shouldLaunchTUI(opts.noTUI, nil) {
		loadFn := func() analyzeLoadResult {
			discovered, err := ssync.DiscoverSourceSkillsForAnalyze(runtime.sourcePath, ssync.EffectiveFileIgnorePatterns(runtime.config.Ignore), runtime.skillsWalk())
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			entries, err := buildAnalyzeEntries(discovered, runtime.targets, "", runtime.sourcePath, "")
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			attachUsage(entries, runtime.targets, root, false)
			return analyzeLoadResult{targets: entries, listing: checkListing(entries, runtime.targets, true, nil)}
		}
		if err := runAnalyzeTUI(loadFn, "project", opts.filter); err != nil {
			return err
		}
		printAnalyzeInstructions(shared())
		return nil
	}

	return runAnalyzeCore(runtime.sourcePath, root, runtime.skillsWalk(), ssync.EffectiveFileIgnorePatterns(runtime.config.Ignore), runtime.targets, "", runtime.config.ContextBudget, "-p", shared(), opts)
}
