package main

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/update"
)

// updateContext holds mode-specific configuration for update operations.
// projectRoot == "" means global mode.
type updateContext struct {
	checkReset  func(candidate string) error // agent updates may discard only selected files
	sourcePath  string
	registryDir string // cached SourceRoot result for global mode
	projectRoot string
	opts        *updateOptions
	parseOpts   install.ParseOptions
	follow      *sourcewalk.Follow // writes pass through followed source links; nil follows none
	declined    map[string]bool    // resources whose findings the user declined at the prompt

	commands *install.CommandRunner // one per run, so a CLI that provides several skills runs once

	// newUpstream collects the skills this run found added to the sources it
	// updated; --discover installs them.
	newUpstream []install.NewUpstreamSkill
	// upstreamGroups holds the groups of the skills installed from a source
	// when its new skills were found, for when --prune removes all of them.
	upstreamGroups map[string][]string
	// newLeft is the new skills --discover could not install, because the
	// audit blocked them or the install failed; Next names an install for each.
	newLeft []install.NewUpstreamSkill
	// reconcile records the installed skills, given by source-relative path, in
	// the config; nil when there is none.
	reconcile func(installed ...string) error
	// setUpErr names the CLI skills that could not be given a source; the other
	// skills still update, and the run ends with it.
	setUpErr error
}

func (uc *updateContext) markDeclined(name string) {
	if uc.declined == nil {
		uc.declined = map[string]bool{}
	}
	uc.declined[filepath.ToSlash(name)] = true
}

func (uc *updateContext) wasDeclined(name string) bool {
	return uc.declined[filepath.ToSlash(name)]
}

// recordDeclined wraps an audit confirmation so a no is remembered: the batch
// summary then counts it as declined instead of listing it again. A nil
// confirmation (no terminal) stays nil.
func (uc *updateContext) recordDeclined(confirm func(*install.AuditGateResult) (bool, error)) func(*install.AuditGateResult) (bool, error) {
	if confirm == nil {
		return nil
	}
	return func(g *install.AuditGateResult) (bool, error) {
		ok, err := confirm(g)
		if err == nil && !ok {
			uc.markDeclined(g.Name)
		}
		return ok, err
	}
}

// splitDeclined drops the blocks the user already answered at the prompt and
// counts them.
func (uc *updateContext) splitDeclined(entries []batchBlockedEntry) ([]batchBlockedEntry, int) {
	var blocked []batchBlockedEntry
	declined := 0
	for _, e := range entries {
		if uc.wasDeclined(e.name) {
			declined++
			continue
		}
		blocked = append(blocked, e)
	}
	return blocked, declined
}

func (uc *updateContext) isProject() bool {
	return uc.projectRoot != ""
}

func (uc *updateContext) makeInstallOpts() install.InstallOptions {
	if uc.commands == nil {
		uc.commands = newCommandRunner(uc.opts.jsonOutput)
	}
	opts := install.InstallOptions{
		ParseOptions:    uc.parseOpts,
		Commands:        uc.commands,
		Force:           true,
		AuditOverride:   uc.opts.force,
		Reinstall:       uc.opts.force,
		Update:          true,
		SkipAudit:       uc.opts.skipAudit,
		AuditThreshold:  uc.opts.threshold,
		SourceDir:       uc.sourcePath,
		SourceFollow:    uc.follow,
		UpdateAll:       uc.opts.all,
		RecordGone:      true,
		UpdateScopeFlag: hintFlag,
		UpdateName:      func(rel string) string { return suggestedName(uc.sourcePath, rel, uc.follow) },
		AuditConfirm:    uc.recordDeclined(interactiveAuditConfirm(uc.opts.jsonOutput, "Apply anyway?", "applied")),
	}
	if uc.isProject() {
		opts.AuditProjectRoot = uc.projectRoot
	}
	return opts
}

// updateSkillsFromRepo is replaced in tests.
var updateSkillsFromRepo = install.UpdateSkillsFromRepo

// executeBatchUpdate runs the 3-phase batch update loop shared by global and
// project modes. Returns combined updateResult and any security error.
func executeBatchUpdate(uc *updateContext, targets []updateTarget, skipped ...updateJSONItem) (updateResult, error) {
	defer func() { uc.commands.Close() }()
	total := len(targets)
	start := time.Now()

	result := updateResult{skipped: len(skipped), items: skipped}
	var auditEntries []batchAuditEntry
	var blockedEntries []batchBlockedEntry
	var staleNames []string
	var modifiedNames []string
	var mergeNames []string // modified ones a dry run with --merge would merge
	var notMergedEntries []batchBlockedEntry
	var prunedNames []string
	var missingRepoNames []string
	var statusFailedEntries []batchBlockedEntry
	var failedEntries []batchBlockedEntry
	var linkRefusedEntries []batchBlockedEntry
	var folderGoneEntries []batchBlockedEntry
	var conflictEntries []batchBlockedEntry
	var offBranchEntries []batchBlockedEntry
	var dirtyEntries []batchBlockedEntry
	var fetchFailedEntries []batchBlockedEntry
	var refused []batchBlockedEntry
	recordRefusal := func(t updateTarget, err error) {
		refused = append(refused, batchBlockedEntry{name: t.name, errMsg: err.Error()})
		result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "failed", Error: err.Error()})
	}

	var keptWarnings []string
	// recordKept records a folder that --all left alone, if that is what err says.
	recordKept := func(name string, err error) bool {
		var kept *install.FolderKeptError
		if !errors.As(err, &kept) {
			return false
		}
		item, warning := keptFolder(name, kept)
		result.record(item)
		keptWarnings = append(keptWarnings, warning)
		return true
	}

	recordFailure := func(name, kind string, err error) {
		item := updateJSONItem{Name: name, Type: kind, Status: "failed", Error: err.Error()}
		result.record(item)
		failedEntries = append(failedEntries, batchBlockedEntry{name: item.Name, errMsg: item.Error})
	}

	var commandFailure error // the first, of the skill commandFailedAt
	var commandFailedAt updateTarget
	var notAttempted []string
	recordNotAttempted := func(name string, err error) {
		result.record(updateJSONItem{Name: name, Type: "skill", Status: "failed", Error: err.Error()})
		notAttempted = append(notAttempted, name)
	}

	// Group skills by RepoURL to optimize updates
	type repoGroup struct {
		key  string
		copy int // a second local copy of the same repo path needs a group of its own
	}
	repoGroups := make(map[repoGroup][]updateTarget)
	copies := make(map[string]int)
	var standaloneSkills []updateTarget
	var trackedRepos []updateTarget

	for _, t := range targets {
		if t.isRepo {
			trackedRepos = append(trackedRepos, t)
			continue
		}
		// An edited checkout still merges with its group.
		alone := (t.alone || install.IsFolderInstall(t.path, t.meta)) && !(uc.opts.merge && t.meta.LocallyModified(t.path, uc.follow))
		if t.meta != nil && t.meta.RepoURL != "" && !alone {
			// Group by URL+branch: skills installed from a non-default branch
			// must be re-fetched from that branch, not the remote HEAD.
			key := urlBranchKey(t.meta.RepoURL, t.meta.Branch)
			repoPath := key + "\x00" + cmp.Or(t.meta.Subdir, ".")
			group := repoGroup{key: key, copy: copies[repoPath]}
			copies[repoPath]++
			repoGroups[group] = append(repoGroups[group], t)
		} else {
			standaloneSkills = append(standaloneSkills, t)
		}
	}

	// Count non-empty phases for dynamic numbering
	phaseTotal := 0
	if len(trackedRepos) > 0 {
		phaseTotal++
	}
	if len(repoGroups) > 0 {
		phaseTotal++
	}
	if len(standaloneSkills) > 0 {
		phaseTotal++
	}
	phaseCurrent := 0

	// Create a single progress bar up front — phase headers are rendered
	// inline via SetHeader so the bar never duplicates on screen.
	progressBar := ui.StartProgress("Updating skills", total)

	// Phase 1: tracked repos (git pull)
	if len(trackedRepos) > 0 {
		phaseCurrent++
		if phaseTotal > 1 {
			progressBar.SetHeader(ui.FormatPhaseHeader(phaseCurrent, phaseTotal, "Pulling %s...", plural(len(trackedRepos), "tracked repo")))
		}
	}
	for _, t := range trackedRepos {
		progressBar.UpdateTitle(fmt.Sprintf("Updating %s", t.name))
		// Tracked repo declared in metadata but clone dir is absent (issue #212):
		// surface it instead of silently skipping (mirrors the single-target path).
		if mr, missing := missingTrackedRepoResult(t); missing {
			result.skipped++
			missingRepoNames = append(missingRepoNames, t.name)
			result.items = append(result.items, mr.items[0])
			progressBar.Increment()
			continue
		}
		updated, auditResult, err := updateTrackedRepoQuick(uc, t.path)
		var statusErr *gitStatusError
		var offBranch *offBranchError
		var dirtyRepo *dirtyRepoError
		var repoConflict *update.CommitsConflictError
		var opErr *update.Error
		if err != nil {
			if isSecurityError(err) {
				result.securityFailed++
				blockedEntries = append(blockedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.items = append(result.items, securityBlockedItem(t.name, "repo", err))
			} else if errors.Is(err, install.ErrLinkOutside) {
				linkRefusedEntries = append(linkRefusedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "failed", Error: err.Error()})
			} else if errors.As(err, &opErr) && opErr.Stage == update.StageFolders {
				folderGoneEntries = append(folderGoneEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "failed", Error: err.Error()})
			} else if errors.As(err, &repoConflict) {
				result.skipped++
				conflictEntries = append(conflictEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.items = append(result.items, repoConflictItem(t.name, err))
			} else if errors.As(err, &offBranch) {
				result.skipped++
				offBranchEntries = append(offBranchEntries, batchBlockedEntry{name: t.name, errMsg: offBranch.reason})
				result.items = append(result.items, updateJSONItem{Name: t.name, Type: "repo", Status: "skipped", Error: offBranch.reason})
			} else if errors.As(err, &statusErr) {
				statusFailedEntries = append(statusFailedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "failed", Error: err.Error()})
			} else if errors.As(err, &dirtyRepo) {
				dirtyEntries = append(dirtyEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "skipped", Error: err.Error()})
			} else {
				recordFailure(t.name, "repo", err)
			}
		} else if updated {
			result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "updated"})
		} else if uc.opts.dryRun {
			result.record(updateJSONItem{Name: t.name, Type: "repo", Status: "skipped"})
		} else {
			result.upToDate++
		}
		if auditResult != nil {
			auditEntries = append(auditEntries, batchAuditEntryFromAuditResult(t.name, auditResult, uc.opts.skipAudit))
		}
		progressBar.Increment()
	}
	result.missingTrackedRepos = missingRepoNames

	// Phase 2: grouped skills (one clone per group)
	if len(repoGroups) > 0 {
		phaseCurrent++
		groupedCount := 0
		for _, g := range repoGroups {
			groupedCount += len(g)
		}
		if phaseTotal > 1 {
			progressBar.SetHeader(ui.FormatPhaseHeader(phaseCurrent, phaseTotal, "Updating %s from %s...", plural(groupedCount, "grouped skill"), plural(len(repoGroups), "repo")))
		}
	}
	var batchErr error
	for group, groupTargets := range repoGroups {
		if batchErr != nil {
			for _, t := range groupTargets {
				recordNotAttempted(t.name, install.NotAttempted(batchErr))
				progressBar.Increment()
			}
			continue
		}
		repoURL, branch := splitURLBranch(group.key)
		if uc.opts.dryRun {
			for _, t := range groupTargets {
				progressBar.UpdateTitle(fmt.Sprintf("Updating %s", t.name))
				item := updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"}
				if !uc.opts.force && t.meta.LocallyModified(t.path, uc.follow) {
					if uc.opts.merge {
						if _, _, err := updateSkillFromMeta(uc, t.path, t.meta, true); err != nil {
							progressBar.Increment()
							recordFailure(t.name, "skill", err)
							continue
						}
						mergeNames = append(mergeNames, t.name)
					} else {
						modifiedNames = append(modifiedNames, t.name)
						item.Error = modifiedSkillReason
					}
				}
				progressBar.Increment()
				result.record(item)
			}
			continue
		}

		progressBar.UpdateTitle(fmt.Sprintf("Updating %d skills from %s", len(groupTargets), repoURL))

		skillTargetMap := make(map[string]string)
		pathToTarget := make(map[string]updateTarget)
		for _, t := range groupTargets {
			if t.meta == nil {
				ui.Warning("Skipping %s: missing metadata", t.name)
				result.skipped++
				continue
			}
			if !uc.opts.force && t.meta.LocallyModified(t.path, uc.follow) {
				if uc.opts.merge {
					// A merge needs this skill's own base, not the shared fetch.
					progressBar.UpdateTitle(fmt.Sprintf("Merging %s", t.name))
					ok, res, err := updateSkillFromMeta(uc, t.path, t.meta, true)
					var conflict *install.MergeConflictError
					switch {
					case err == nil && !ok:
						result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"})
					case err == nil && res.Action == "up-to-date":
						result.upToDate++
					case err == nil:
						result.updated++
						result.items = append(result.items, updateJSONItem{Name: t.name, Type: "skill", Status: "merged"})
						auditEntries = append(auditEntries, batchAuditEntryFromInstallResult(t.name, res))
					case recordKept(t.name, err):
					case isSecurityError(err):
						result.securityFailed++
						blockedEntries = append(blockedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
						result.items = append(result.items, securityBlockedItem(t.name, "skill", err))
					case errors.As(err, &conflict):
						result.skipped++
						notMergedEntries = append(notMergedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
						result.items = append(result.items, mergeConflictItem(t.name, err))
					default:
						result.skipped++
						notMergedEntries = append(notMergedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
						result.items = append(result.items, updateJSONItem{Name: t.name, Type: "skill", Status: "failed", Error: err.Error()})
					}
					progressBar.Increment()
					continue
				}
				modifiedNames = append(modifiedNames, t.name)
				result.skipped++
				result.items = append(result.items, updateJSONItem{Name: t.name, Type: "skill", Status: "skipped", Error: modifiedSkillReason})
				progressBar.Increment()
				continue
			}
			subdir := t.meta.Subdir
			if subdir == "" {
				subdir = "."
			}
			skillTargetMap[subdir] = t.path
			pathToTarget[subdir] = t
		}

		if len(skillTargetMap) == 0 {
			continue
		}

		batchOpts := uc.makeInstallOpts()
		batchOpts.CatchBatchSignals = true
		if ui.IsTTY() {
			batchOpts.OnProgress = func(line string) {
				if handleGroupedBatchProgress(progressBar, line) {
					return
				}
				progressBar.UpdateTitle(line)
			}
		}

		batchResult, err := updateSkillsFromRepo(repoURL, branch, skillTargetMap, batchOpts)
		if batchResult != nil {
			uc.noteNewUpstream(batchResult.NewUpstream)
		}
		if err != nil && batchResult == nil {
			failure := fetchFailedEntry(repoURL, err)
			// A second copy of a skill fetches the same repository again.
			if !slices.Contains(fetchFailedEntries, failure) {
				fetchFailedEntries = append(fetchFailedEntries, failure)
			}
			for _, t := range pathToTarget {
				progressBar.UpdateTitle(fmt.Sprintf("Failed %s: %v", t.name, err))
				result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "failed", Error: failure.errMsg})
				progressBar.Increment()
			}
			continue
		}

		for subdir := range skillTargetMap {
			t := pathToTarget[subdir]

			if err := batchResult.Errors[subdir]; err != nil {
				var nested *install.NestedSkillError
				if errors.As(err, &nested) {
					recordRefusal(t, err)
				} else if errors.Is(err, install.ErrNotAttempted) {
					recordNotAttempted(t.name, err)
				} else if isStaleError(err) {
					if uc.opts.prune {
						if pruneErr := pruneSkill(t.path, t.name, uc); pruneErr == nil {
							prunedNames = append(prunedNames, t.name)
							result.pruned++
						} else {
							recordFailure(t.name, "skill", pruneErr)
						}
					} else {
						staleNames = append(staleNames, t.name)
						result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"})
					}
				} else if isSecurityError(err) {
					result.securityFailed++
					blockedEntries = append(blockedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
					result.items = append(result.items, securityBlockedItem(t.name, "skill", err))
				} else {
					recordFailure(t.name, "skill", err)
				}
			} else if res := batchResult.Results[subdir]; res != nil {
				result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "updated"})
				auditEntries = append(auditEntries, batchAuditEntryFromInstallResult(t.name, res))
			} else if batchResult.Current[subdir] {
				result.upToDate++
			} else {
				result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"})
			}
		}

		// Non-TTY: increment progress bar for each skill in this group.
		// In TTY mode, handleGroupedBatchProgress already increments via OnProgress.
		if !ui.IsTTY() {
			for range skillTargetMap {
				progressBar.Increment()
			}
		}
		batchErr = err
	}

	// Phase 3: standalone skills
	if batchErr == nil && len(standaloneSkills) > 0 {
		phaseCurrent++
		if phaseTotal > 1 {
			progressBar.SetHeader(ui.FormatPhaseHeader(phaseCurrent, phaseTotal, "Updating %s...", plural(len(standaloneSkills), "standalone skill")))
		}
	}
	for _, t := range standaloneSkills {
		if batchErr != nil {
			recordNotAttempted(t.name, install.NotAttempted(batchErr))
			progressBar.Increment()
			continue
		}
		progressBar.UpdateTitle(fmt.Sprintf("Updating %s", t.name))
		if !uc.opts.force && t.meta.LocallyModified(t.path, uc.follow) {
			modifiedNames = append(modifiedNames, t.name)
			result.skipped++
			result.items = append(result.items, updateJSONItem{Name: t.name, Type: "skill", Status: "skipped", Error: modifiedSkillReason})
			progressBar.Increment()
			continue
		}
		updated, installRes, err := updateSkillFromMeta(uc, t.path, t.meta, false)
		if err != nil {
			var nested *install.NestedSkillError
			if uc.opts.dryRun {
				recordFailure(t.name, "skill", err) // only reported, never pruned
			} else if recordKept(t.name, err) {
				// reported with the results
			} else if errors.As(err, &nested) {
				recordRefusal(t, err)
			} else if isStaleError(err) {
				if uc.opts.prune {
					if pruneErr := pruneSkill(t.path, t.name, uc); pruneErr == nil {
						prunedNames = append(prunedNames, t.name)
						result.pruned++
					} else {
						recordFailure(t.name, "skill", pruneErr)
					}
				} else {
					staleNames = append(staleNames, t.name)
					result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"})
				}
			} else if isSecurityError(err) {
				result.securityFailed++
				blockedEntries = append(blockedEntries, batchBlockedEntry{name: t.name, errMsg: err.Error()})
				result.items = append(result.items, securityBlockedItem(t.name, "skill", err))
			} else if errors.Is(err, install.ErrCommandNotApproved) {
				keptWarnings = append(keptWarnings, notApprovedWarning(t.name, suggestedName(uc.sourcePath, t.name, uc.follow), err))
				result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped", Error: err.Error()})
			} else {
				recordFailure(t.name, "skill", err)
				if commandFailure == nil && asCommandError(err) != nil {
					commandFailure, commandFailedAt = err, t
				}
			}
		} else if installRes != nil && installRes.Action == "up-to-date" {
			result.upToDate++
		} else if updated {
			result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "updated"})
		} else {
			result.record(updateJSONItem{Name: t.name, Type: "skill", Status: "skipped"})
		}
		if installRes != nil && installRes.Action != "up-to-date" {
			auditEntries = append(auditEntries, batchAuditEntryFromInstallResult(t.name, installRes))
		}
		progressBar.Increment()
	}

	progressBar.Stop()

	// Registry cleanup for pruned skills
	if len(prunedNames) > 0 {
		pruneRegistry(prunedNames, uc)
	}

	// Render results
	installedNew := 0
	var upstreamErr error
	if !uc.opts.dryRun {
		blocked, declined := uc.splitDeclined(blockedEntries)
		displayUpdateBlockedSection(blocked)
		printWarningLines(keptWarnings, uc.opts.jsonOutput)
		result.resolveWarnings = keptWarnings
		for _, e := range fetchFailedEntries {
			ui.Warning("Could not fetch %s: %s", e.name, e.errMsg)
		}
		for _, e := range slices.Concat(failedEntries, statusFailedEntries, linkRefusedEntries, folderGoneEntries, conflictEntries, refused) {
			ui.Error("%s: %s", e.name, e.errMsg)
		}
		if commandFailure != nil {
			printCommandFailed(filepath.ToSlash(commandFailedAt.name), commandFailedAt.meta.Source, commandFailure)
		}
		slices.Sort(notAttempted)
		printNotAttempted(notAttempted, "skill")
		for _, e := range offBranchEntries {
			ui.Error("%s: %s; switch back to update it", e.name, e.errMsg)
		}
		for _, e := range dirtyEntries {
			ui.Warning("%s: %s", e.name, e.errMsg)
		}
		displayPrunedSection(prunedNames)
		displayStaleWarning(staleNames)
		displayModifiedWarning(modifiedNames)
		displayNotMergedSection(notMergedEntries)
		displayMissingTrackedReposWarning(uc.sourcePath, missingRepoNames, uc.isProject())
		displayUpdateAuditResults(auditEntries, uc.opts.auditVerbose)
		if batchErr == nil {
			installedNew, upstreamErr = uc.reportUpstream(&result)
		} else {
			uc.newLeft = uc.newUpstream
			result.newSkills = uc.newSkillsJSON()
			upstreamErr = uc.discoverStopError(batchErr, true)
		}
		ui.UpdateSummary(ui.UpdateStats{
			Updated:        result.updated,
			UpToDate:       result.upToDate,
			Skipped:        result.skipped,
			Pruned:         result.pruned,
			Declined:       declined,
			SecurityFailed: len(blocked),
			Failed:         slices.ContainsFunc(result.items, func(item updateJSONItem) bool { return item.Status == "failed" }),
			Duration:       time.Since(start),
		})
	} else {
		offBranch := make(map[string]string, len(offBranchEntries))
		for _, e := range offBranchEntries {
			offBranch[e.name] = e.errMsg
		}
		dirty := make(map[string]string, len(dirtyEntries))
		for _, e := range dirtyEntries {
			dirty[e.name] = e.errMsg
		}
		for _, name := range missingRepoNames {
			dirty[name] = missingTrackedRepoReason(filepath.Join(uc.sourcePath, name))
		}
		failed := make(map[string]string, len(failedEntries))
		for _, e := range failedEntries {
			failed[e.name] = e.errMsg
		}
		repos, kept := 0, 0
		for _, t := range targets {
			if reason, ok := failed[t.name]; ok && !t.isRepo {
				kept++
				printUpdateRow(ui.MarkFail, t.name, reason, 0)
			} else if reason, ok := dirty[t.name]; ok && t.isRepo {
				printUpdateRow(ui.MarkFail, t.name, reason, 0)
			} else if reason, ok := offBranch[t.name]; ok && t.isRepo {
				printUpdateRow(ui.MarkFail, t.name, reason+"; would skip", 0)
			} else if t.isRepo {
				repos++
				printUpdateRow(ui.MarkNone, t.name, "would run git pull", 0)
			} else {
				mark, action := skillPreview(uc.opts, slices.Contains(modifiedNames, t.name), slices.Contains(mergeNames, t.name), "")
				printUpdateRow(mark, t.name, action, 0)
			}
		}
		var parts []string
		if len(trackedRepos) > 0 {
			parts = append(parts, plural(repos, "tracked repo"))
		}
		skills := total - repos - len(offBranchEntries) - len(dirty) - len(modifiedNames) - kept
		if skills > 0 {
			parts = append(parts, plural(skills, "skill"))
		}
		fmt.Println()
		if len(parts) == 0 {
			ui.Done(ui.MarkNone, "Nothing to update", 0)
		} else {
			ui.Done(ui.MarkNone, "Would update "+strings.Join(parts, ", "), 0)
		}
		if skills > 0 {
			printUpstreamNotChecked(uc.opts)
		}
		ui.DryRun()
	}

	var next []string
	if (result.updated > 0 || result.pruned > 0 || installedNew > 0) && !uc.opts.dryRun {
		next = append(next, "skillshare sync", "link the changes into your targets")
	}
	scopedNext(append(next, uc.upstreamNext()...)...)

	var errs []error
	if len(refused) > 0 {
		errs = append(errs, fmt.Errorf("%s could not be replaced", plural(len(refused), "skill")))
	}
	if upstreamErr != nil {
		errs = append(errs, upstreamErr)
	}
	if result.securityFailed > 0 {
		errs = append(errs, fmt.Errorf("%s blocked by security audit", plural(result.securityFailed, "update")))
	}
	if len(failedEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s could not be updated", plural(len(failedEntries), "item")))
	}
	if len(fetchFailedEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s could not be fetched", plural(len(fetchFailedEntries), "repository")))
	}
	if len(statusFailedEntries) > 0 {
		errs = append(errs, fmt.Errorf("%d repo(s) failed to check git status", len(statusFailedEntries)))
	}
	if len(offBranchEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s not updated: not on the tracked branch", plural(len(offBranchEntries), "tracked repo")))
	}
	if len(linkRefusedEntries) > 0 {
		errs = append(errs, fmt.Errorf("%d repo(s) refused: links outside the repository", len(linkRefusedEntries)))
	}
	if len(folderGoneEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s refused: upstream no longer has the tracked folder", plural(len(folderGoneEntries), "tracked repo")))
	}
	if len(conflictEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s not updated: local commits conflict with upstream", plural(len(conflictEntries), "tracked repo")))
	}
	if len(notMergedEntries) > 0 {
		errs = append(errs, fmt.Errorf("%s could not be merged", plural(len(notMergedEntries), "skill")))
	}
	return result, errors.Join(errs...)
}

// skillPreview returns the row a dry run prints for a skill that is not a
// tracked repo: left alone because of local edits (skip), merged into them, or
// updated. from is empty or " from <source>".
func skillPreview(opts *updateOptions, skip, merge bool, from string) (mark, action string) {
	switch {
	case skip:
		return ui.MarkWarn, "would skip — " + modifiedSkillReason
	case merge:
		return ui.MarkNone, "would merge upstream changes" + from
	case opts.force:
		return ui.MarkNone, "would reinstall" + from
	default:
		return ui.MarkNone, "would update" + from + " if changed upstream"
	}
}

// printUpstreamNotChecked says what a dry run leaves open, since it does not fetch.
func printUpstreamNotChecked(opts *updateOptions) {
	deleted := "skipped"
	if opts.prune {
		deleted = "moved to the trash"
	}
	ui.Note("Upstream was not checked; a skill deleted there would be " + deleted)
}

func handleGroupedBatchProgress(progressBar *ui.ProgressBar, line string) bool {
	if !strings.HasPrefix(line, install.BatchUpdateProgressPrefix) {
		return false
	}
	payload := strings.TrimSpace(strings.TrimPrefix(line, install.BatchUpdateProgressPrefix))
	if payload == "" {
		progressBar.UpdateTitle("Updating skills")
		progressBar.Increment()
		return true
	}

	parts := strings.SplitN(payload, " ", 2)
	if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
		progressBar.UpdateTitle(fmt.Sprintf("Updating %s", strings.TrimSpace(parts[1])))
	} else {
		progressBar.UpdateTitle("Updating skills")
	}
	progressBar.Increment()
	return true
}

// isStaleError returns true if the error indicates a skill path was deleted
// from the upstream repository.
func isStaleError(err error) bool {
	if asCommandError(err) != nil {
		return false // it quotes whatever the CLI printed
	}
	msg := err.Error()
	return strings.Contains(msg, "not found in repository") ||
		strings.Contains(msg, "does not exist in repository")
}

// pruneSkill moves a stale skill to the trash directory.
func pruneSkill(skillPath, name string, uc *updateContext) error {
	if err := sourcefs.CheckMoveOut(uc.sourcePath, skillPath, uc.follow); err != nil {
		return err
	}
	if _, err := trash.MoveToTrash(skillPath, filepath.ToSlash(name), skillTrashDir(uc.projectRoot)); err != nil {
		return err
	}
	sourcefs.RemoveEmptyParents(uc.sourcePath, skillPath, uc.follow)
	return nil
}

// pruneRegistry removes pruned skill entries from the metadata store.
func pruneRegistry(prunedNames []string, uc *updateContext) {
	store, err := install.LoadMetadata(uc.sourcePath)
	if err != nil {
		return
	}

	changed := false
	// Both the metadata store and project declarations use slash-form keys.
	for i, name := range prunedNames {
		name = filepath.ToSlash(name)
		prunedNames[i] = name
		if entry := store.Get(name); entry != nil {
			store.RemoveTargetOverrides(install.KeyToRelPath(name, entry))
			store.Remove(name)
			changed = true
		}
	}

	if uc.isProject() {
		// The config must not keep declaring a skill its source no longer has.
		if cfg, cfgErr := config.LoadProject(uc.projectRoot); cfgErr != nil {
			ui.Warning("Failed to update the project config after prune: %v", cfgErr)
		} else if forgetErr := config.ForgetProjectSkills(uc.projectRoot, cfg, prunedNames, nil); forgetErr != nil {
			ui.Warning("Failed to update the project config after prune: %v", forgetErr)
		}
	}

	if changed {
		if saveErr := store.Save(uc.sourcePath); saveErr != nil {
			ui.Warning("Failed to update metadata after prune: %v", saveErr)
		}
	}
}

// fetchFailedEntry describes a repo group that could not be fetched. A stored
// HTTPS repo URL can carry a token as userinfo or in its query, and git's error
// text echoes the URL, so both are redacted before they reach the terminal.
func fetchFailedEntry(repoURL string, err error) batchBlockedEntry {
	name, redact := install.RedactRepoURL(repoURL)
	return batchBlockedEntry{name: name, errMsg: redact.Replace(err.Error())}
}
