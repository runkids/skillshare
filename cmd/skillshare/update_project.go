package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

	release, err := lockProjectChange(root, opts.dryRun, opts.jsonOutput)
	if err != nil {
		return nil, err
	}
	defer release()
	if err := ensureProjectConfigFor(root, opts.dryRun); err != nil {
		return nil, err
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return nil, err
	}

	sourcePath := utils.ResolveSymlink(runtime.sourcePath)
	if opts.threshold == "" {
		opts.threshold = resolveAuditPolicy(projectAuditConfig(runtime.config), auditOptions{}).Threshold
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

	reconcile := func(installed ...string) error {
		if err := reconcileProjectInstalledSkills(runtime); err != nil {
			return err
		}
		noteHowSkillsAreShared(runtime, installed)
		return nil
	}

	uc := &updateContext{sourcePath: sourcePath, projectRoot: root, opts: opts, parseOpts: parseOptsFromProjectConfig(runtime.config), follow: runtime.skillsWalk().Follow}
	uc.reconcile = reconcile
	defer func() { uc.commands.Close() }()
	_, warnings, err := setUpCLISkills(uc, install.LoadMetadataOrNew(sourcePath), runtime.skillsWalk())
	printWarningLines(warnings, opts.jsonOutput)
	if err != nil {
		return nil, err
	}

	var result *updateResult
	if opts.all {
		result, err = updateAllProjectSkills(uc, runtime.skillsWalk())
	} else {
		result, err = cmdUpdateProjectBatch(uc)
	}
	if result != nil {
		result.resolveWarnings = append(warnings, result.resolveWarnings...)
	}
	return result, cmp.Or(err, uc.setUpErr)
}

func cmdUpdateProjectBatch(uc *updateContext) (*updateResult, error) {
	sourcePath, opts, projectRoot, follow := uc.sourcePath, uc.opts, uc.projectRoot, uc.follow

	// --- Resolve targets ---
	var targets []updateTarget
	seen := map[string]bool{}
	var resolveWarnings []string

	metaStore, err := install.LoadMetadataWithMigration(sourcePath, "")
	if err != nil {
		return nil, err
	}
	bundleNames := configuredBundleNames(projectRoot, &resolveWarnings)

	items := &updatableItems{sourceDir: sourcePath, walks: []sourcewalk.Options{{Follow: follow}}, store: metaStore}
	for _, typed := range opts.names {
		name, _ := install.ExplicitRootName(typed)
		// "*/.." is a pattern that matches nothing, not the folder its cleaned
		// path leads to.
		if isGlobPattern(typed) && !isGlobPattern(name) {
			resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: no skills match pattern", typed))
			continue
		}

		// Check group directory first (before repo/skill lookup,
		// so "feature-radar" expands to all skills rather than
		// matching a single nested "feature-radar/feature-radar").
		if isGroupDir(name, sourcePath, metaStore, follow) {
			groupMatches, groupErr := resolveGroupWithStore(name, sourcePath, metaStore, sourcewalk.Options{Follow: follow})
			if groupErr != nil {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: %v", name, groupErr))
				continue
			}
			if len(groupMatches) == 0 {
				resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("update", name, fmt.Sprintf("%s: no updatable skills in group", name), bundleNames))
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

		if repoName, repoPath := findFollowedCheckout(sourcePath, name, follow); repoPath != "" {
			if !seen[repoPath] {
				seen[repoPath] = true
				targets = append(targets, updateTarget{name: repoName, path: repoPath, isRepo: true})
			}
			continue
		}

		if repoName, repoPath := install.FindTrackedCheckoutUnlessSkill(sourcePath, name); repoPath != "" && len(reposFor(sourcePath, typed, []string{repoName})) > 0 {
			if !seen[repoPath] {
				seen[repoPath] = true
				targets = append(targets, updateTarget{name: repoName, path: repoPath, isRepo: true})
			}
			continue
		}

		// Regular skill with metadata
		skillPath := filepath.Join(sourcePath, name)
		info, statErr := os.Stat(skillPath)
		exists := statErr == nil && info.IsDir()
		if rel, exact, err := install.MatchTrackedDeclaration(reposFor(sourcePath, typed, install.DeclarationsWithoutCheckout(sourcePath, metaStore)), name); exact || !exists {
			if err != nil {
				resolveWarnings = append(resolveWarnings, err.Error())
				continue
			}
			if rel != "" {
				repoPath := filepath.Join(sourcePath, rel)
				if !seen[repoPath] {
					seen[repoPath] = true
					targets = append(targets, updateTarget{name: rel, path: repoPath, isRepo: true})
				}
				continue
			}
		}
		if exists {
			entry := metaStore.GetByPath(name)
			if bErr := install.BundleSkillError(name, entry); bErr != nil {
				resolveWarnings = append(resolveWarnings, bErr.Error())
				continue
			}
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

		if isGlobPattern(name) {
			for _, m := range items.expandUpdateGlob(typed, &resolveWarnings) {
				if !seen[m.path] {
					seen[m.path] = true
					targets = append(targets, m)
				}
			}
			continue
		}

		resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("update", name, fmt.Sprintf("skill '%s' not found", name), bundleNames))
	}

	for _, group := range opts.groups {
		groupMatches, err := resolveGroupWithStore(group, sourcePath, metaStore, sourcewalk.Options{Follow: follow})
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

	if len(targets) == 0 {
		if len(resolveWarnings) > 0 {
			noTargetsErr := fmt.Errorf("no valid skills to update")
			if opts.jsonOutput {
				noTargetsErr = fmt.Errorf("%w: %s", noTargetsErr, strings.Join(resolveWarnings, "; "))
			}
			return nil, noTargetsErr
		}
		return nil, fmt.Errorf("no skills found")
	}

	// --- Execute ---
	if len(targets) == 1 {
		t := targets[0]
		var r updateResult
		var updateErr error
		if t.isRepo {
			if mr, missing := missingTrackedRepoResult(t); missing {
				r = mr
				displayMissingTrackedReposWarning(sourcePath, r.missingTrackedRepos, true)
			} else {
				r, updateErr = updateTrackedRepo(uc, t.name)
			}
		} else {
			r, updateErr = updateSingleSkill(uc, t.name)
		}
		r.resolveWarnings = append(resolveWarnings, r.resolveWarnings...)
		return &r, updateErr
	}

	// Batch mode
	batchResult, batchErr := executeBatchUpdate(uc, targets)
	batchResult.resolveWarnings = append(resolveWarnings, batchResult.resolveWarnings...)
	return &batchResult, batchErr
}

func updateAllProjectSkills(uc *updateContext, walk sourcewalk.Options) (*updateResult, error) {
	var targets []updateTarget
	var refused refusedFolders
	var refusedWarnings []string
	metaStore, err := install.LoadMetadataWithMigration(uc.sourcePath, "")
	if err != nil {
		return nil, err
	}

	var resolveWarnings []string
	scanSpinner := ui.StartSpinner("Scanning skills...")
	walkRoot := uc.sourcePath
	repos, _ := install.GetTrackedRepos(walkRoot, walk)
	nested := install.NestedInstalls(walkRoot, metaStore, repos)
	err = sourcewalk.Walk(walkRoot, walk, func(path string, info os.FileInfo, err error) error {
		if err != nil || path == walkRoot {
			return nil
		}
		if info.IsDir() && utils.IsHidden(info.Name()) {
			return filepath.SkipDir
		}

		// Followed checkouts are skipped whatever their name: a root SKILL.md
		// would otherwise schedule them as a regular update below.
		if info.IsDir() {
			if warning, skip := followedRepoSkipped(walk, walkRoot, path); skip {
				if warning != "" {
					resolveWarnings = append(resolveWarnings, warning)
					ui.Warning("%s", warning)
				}
				return filepath.SkipDir
			}
			target, ok, warning := refused.updateTargetForDir(walkRoot, path, metaStore, nested, walk.Follow, uc.parseOpts)
			if warning != "" {
				refusedWarnings = append(refusedWarnings, warning)
			}
			if ok {
				targets = append(targets, target)
				return filepath.SkipDir
			}
		}
		return nil
	})
	scanSpinner.Stop()
	printWarningLines(refusedWarnings, uc.opts.jsonOutput)
	resolveWarnings = append(resolveWarnings, refusedWarnings...)
	if err != nil {
		return nil, fmt.Errorf("failed to scan skills: %w", err)
	}
	for _, w := range ssync.SourceLinkWarnings(walk, false) {
		resolveWarnings = append(resolveWarnings, w)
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

	total := len(targets)
	if total == 0 {
		ui.UpdateSummary(ui.UpdateStats{Skipped: len(refused)})
		return &updateResult{skipped: len(refused), items: refused, resolveWarnings: resolveWarnings}, nil
	}

	// Single item: use verbose single-target path
	if total == 1 {
		t := targets[0]
		var r updateResult
		var updateErr error
		if t.isRepo {
			if mr, missing := missingTrackedRepoResult(t); missing {
				r = mr
				displayMissingTrackedReposWarning(uc.sourcePath, r.missingTrackedRepos, true)
			} else {
				r, updateErr = updateTrackedRepo(uc, t.name)
			}
		} else {
			r, updateErr = updateSingleSkill(uc, t.name)
		}
		refused.addTo(&r, updateErr, uc.opts)
		r.resolveWarnings = append(resolveWarnings, r.resolveWarnings...)
		return &r, updateErr
	}

	batchResult, batchErr := executeBatchUpdate(uc, targets, refused...)
	batchResult.resolveWarnings = append(resolveWarnings, batchResult.resolveWarnings...)
	return &batchResult, batchErr
}
