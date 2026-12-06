package main

import (
	"fmt"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

func cmdUpdateProject(args []string, root string) (*updateResult, error) {
	opts, showHelp, parseErr := parseUpdateArgs(args)
	if showHelp {
		printUpdateHelp()
		return nil, parseErr
	}
	if parseErr != nil {
		return nil, parseErr
	}

	// Project mode default: no args and no groups → --all
	if len(opts.names) == 0 && len(opts.groups) == 0 && !opts.all {
		opts.all = true
	}

	if err := ensureProjectConfig(root); err != nil {
		return nil, err
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return nil, err
	}

	sourcePath := utils.ResolveSymlink(runtime.sourcePath)
	if opts.threshold == "" {
		opts.threshold = runtime.config.Audit.BlockThreshold
	}

	// An update is what moves the lockfile forward.
	if !opts.dryRun {
		defer trackProjectLock(runtime)()
		// Runs before the lockfile is written, which pins by the config's source.
		before := install.LoadMetadataOrNew(runtime.sourcePath)
		defer func() {
			// The update may have saved the config through another copy (--prune).
			if fresh, err := config.LoadProject(root); err == nil {
				*runtime.config = *fresh
			}
			if err := config.FollowRepairedSources(root, runtime.config, before, install.LoadMetadataOrNew(runtime.sourcePath), parseOptsFromProjectConfig(runtime.config)); err != nil {
				ui.Warning("Could not update the project config: %v", err)
			}
		}()
	}

	if opts.all {
		uc := &updateContext{sourcePath: sourcePath, projectRoot: root, opts: opts, parseOpts: parseOptsFromProjectConfig(runtime.config), follow: runtime.skillsWalk().Follow}
		uc.reconcile = func() error { return reconcileProjectInstalledSkills(runtime) }
		return updateAllProjectSkills(uc, runtime.skillsWalk())
	}

	return cmdUpdateProjectBatch(sourcePath, opts, root, parseOptsFromProjectConfig(runtime.config), runtime.skillsWalk().Follow, func() error { return reconcileProjectInstalledSkills(runtime) })
}

func cmdUpdateProjectBatch(sourcePath string, opts *updateOptions, projectRoot string, pOpts install.ParseOptions, follow *sourcewalk.Follow, reconcile func() error) (*updateResult, error) {
	// --- Resolve targets ---
	var targets []updateTarget
	seen := map[string]bool{}
	var resolveWarnings []string

	metaStore, _ := install.LoadMetadataWithMigration(sourcePath, "")
	configuredBundles := map[string]bool{}
	bundleItems, bundleErr := listBundlesForScope(projectRoot)
	if bundleErr != nil {
		resolveWarnings = append(resolveWarnings, bundleErr.Error())
	}
	for _, item := range bundleItems {
		configuredBundles[item.Bundle.EffectiveName()] = true
	}
	var bundleNames []string

	for _, name := range opts.names {
		if configuredBundles[name] {
			bundleNames = append(bundleNames, name)
			continue
		}
		// Check group directory first (before repo/skill lookup,
		// so "feature-radar" expands to all skills rather than
		// matching a single nested "feature-radar/feature-radar").
		if isGroupDir(name, sourcePath, metaStore) {
			groupMatches, groupErr := resolveGroupUpdatable(name, sourcePath, sourcewalk.Options{Follow: follow})
			if groupErr != nil {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: %v", name, groupErr))
				continue
			}
			if len(groupMatches) == 0 {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: no updatable skills in group", name))
				continue
			}
			ui.Note(fmt.Sprintf("'%s' is a group — expanding to %s", name, plural(len(groupMatches), "updatable skill")))
			for _, m := range groupMatches {
				if !seen[m.path] {
					seen[m.path] = true
					targets = append(targets, m)
				}
			}
			continue
		}

		if repoName, repoPath := install.FindTrackedCheckoutUnlessSkill(sourcePath, name); repoPath != "" {
			if !seen[repoPath] {
				seen[repoPath] = true
				targets = append(targets, updateTarget{name: repoName, path: repoPath, isRepo: true})
			}
			continue
		}

		// Regular skill with metadata
		skillPath := filepath.Join(sourcePath, name)
		if info, err := os.Stat(skillPath); err == nil && info.IsDir() {
			entry := metaStore.Get(name)
			if entry != nil && entry.Source != "" {
				if !seen[skillPath] {
					seen[skillPath] = true
					targets = append(targets, updateTarget{name: name, path: skillPath, isRepo: false, meta: entry})
				}
				continue
			}
			resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s is a local skill, nothing to update", name))
			continue
		}

		resolveWarnings = append(resolveWarnings, fmt.Sprintf("skill '%s' not found", name))
	}

	for _, group := range opts.groups {
		groupMatches, err := resolveGroupUpdatable(group, sourcePath, sourcewalk.Options{Follow: follow})
		if err != nil {
			resolveWarnings = append(resolveWarnings, fmt.Sprintf("--group %s: %v", group, err))
			continue
		}
		if len(groupMatches) == 0 {
			resolveWarnings = append(resolveWarnings, fmt.Sprintf("--group %s: no updatable skills in group", group))
			continue
		}
		for _, m := range groupMatches {
			if !seen[m.path] {
				seen[m.path] = true
				targets = append(targets, m)
			}
		}
	}

	for _, w := range resolveWarnings {
		ui.Warning("%s", w)
	}

	if len(targets) == 0 && len(bundleNames) == 0 {
		if len(resolveWarnings) > 0 {
			return nil, fmt.Errorf("no valid skills to update")
		}
		return nil, fmt.Errorf("no skills found")
	}
	if len(targets) == 0 {
		var r updateResult
		bErr := applyBundleUpdatesToResult(projectRoot, opts, bundleNames, &r)
		return &r, bErr
	}

	// --- Execute ---
	uc := &updateContext{sourcePath: sourcePath, projectRoot: projectRoot, opts: opts, parseOpts: pOpts, follow: follow, reconcile: reconcile}

	if len(targets) == 1 {
		t := targets[0]
		var r updateResult
		var updateErr error
		if t.isRepo {
			r, updateErr = updateTrackedRepo(uc, t.name)
		} else {
			r, updateErr = updateSingleSkill(uc, t.name)
		}
		if len(bundleNames) > 0 {
			if bErr := applyBundleUpdatesToResult(projectRoot, opts, bundleNames, &r); bErr != nil && updateErr == nil {
				updateErr = bErr
			}
		}
		return &r, updateErr
	}

	// Batch mode
	batchResult, batchErr := executeBatchUpdate(uc, targets)
	if len(bundleNames) > 0 {
		if bErr := applyBundleUpdatesToResult(projectRoot, opts, bundleNames, &batchResult); bErr != nil && batchErr == nil {
			batchErr = bErr
		}
	}
	return &batchResult, batchErr
}

func updateAllProjectSkills(uc *updateContext, walk sourcewalk.Options) (*updateResult, error) {
	var targets []updateTarget

	scanSpinner := ui.StartSpinner("Scanning skills...")
	walkRoot := uc.sourcePath
	metaStore, _ := install.LoadMetadataWithMigration(uc.sourcePath, "")
	err := sourcewalk.Walk(walkRoot, walk, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if path == walkRoot {
			return nil
		}
		if info.IsDir() && utils.IsHidden(info.Name()) {
			return filepath.SkipDir
		}
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		// Followed checkouts are skipped whatever their name: a root SKILL.md
		// would otherwise schedule them as a regular update below.
		if info.IsDir() {
			if warning, skip := followedRepoSkipped(walk, walkRoot, path); skip {
				if warning != "" {
					ui.Warning("%s", warning)
				}
				return filepath.SkipDir
			}
		}

		// Tracked repo (_-prefixed)
		if info.IsDir() && install.IsTrackedCheckout(path) {
			rel, _ := filepath.Rel(walkRoot, path)
			targets = append(targets, updateTarget{name: rel, path: path, isRepo: true})
			return filepath.SkipDir
		}

		// Regular skill with metadata
		if !info.IsDir() && info.Name() == "SKILL.md" {
			skillDir := filepath.Dir(path)
			rel, _ := filepath.Rel(walkRoot, skillDir)
			if rel != "." {
				if entry := metaStore.Get(rel); entry != nil && entry.Source != "" && entry.Bundle == "" {
					targets = append(targets, updateTarget{name: rel, path: skillDir, isRepo: false, meta: entry})
				}
			}
		}
		return nil
	})
	scanSpinner.Stop()
	if err != nil {
		return nil, fmt.Errorf("failed to scan skills: %w", err)
	}
	for _, w := range ssync.SourceLinkWarnings(walk, false) {
		ui.Warning("%s", w)
	}

	// Tracked repos declared in metadata but absent on disk (issue #212):
	// surface them instead of silently ignoring (mirrors global --all).
	existing := make(map[string]bool, len(targets))
	for _, t := range targets {
		existing[t.name] = true
	}
	missingRepos, _ := install.GetMissingTrackedRepos(uc.sourcePath, walk)
	for _, repo := range missingRepos {
		if !existing[repo.Name] {
			existing[repo.Name] = true
			targets = append(targets, updateTarget{name: repo.Name, path: filepath.Join(uc.sourcePath, filepath.FromSlash(repo.Name)), isRepo: true})
		}
	}

	hasBundles := bundlesConfiguredForScope(uc.projectRoot)
	total := len(targets)
	if total == 0 {
		if hasBundles {
			var r updateResult
			bErr := applyBundleUpdatesToResult(uc.projectRoot, uc.opts, nil, &r)
			return &r, bErr
		}
		ui.UpdateSummary(ui.UpdateStats{})
		return &updateResult{}, nil
	}

	// Single item: use verbose single-target path
	if total == 1 {
		t := targets[0]
		var r updateResult
		var updateErr error
		if t.isRepo {
			if mr, missing := missingTrackedRepoResult(t); missing {
				r = mr
				displayMissingTrackedReposWarning(r.missingTrackedRepos, true)
			} else {
				r, updateErr = updateTrackedRepo(uc, t.name)
			}
		} else {
			r, updateErr = updateSingleSkill(uc, t.name)
		}
		if hasBundles {
			if bErr := applyBundleUpdatesToResult(uc.projectRoot, uc.opts, nil, &r); bErr != nil && updateErr == nil {
				updateErr = bErr
			}
		}
		return &r, updateErr
	}

	batchResult, batchErr := executeBatchUpdate(uc, targets)
	if hasBundles {
		if bErr := applyBundleUpdatesToResult(uc.projectRoot, uc.opts, nil, &batchResult); bErr != nil && batchErr == nil {
			batchErr = bErr
		}
	}
	return &batchResult, batchErr
}
