package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/hooks"
	"skillshare/internal/listing"
	"skillshare/internal/mcp"
	"skillshare/internal/oplog"
	"skillshare/internal/skillignore"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

type syncLogStats struct {
	Targets int
	// FailedTargets names each target whose skills or agents failed, once.
	FailedTargets []string
	DryRun        bool
	Force         bool
	ProjectScope  bool
}

// syncJSONOutput is the JSON representation for sync --json output.
type syncJSONOutput struct {
	Error         string                 `json:"error,omitempty"`
	Targets       int                    `json:"targets"`
	Linked        int                    `json:"linked"`
	Local         int                    `json:"local"`
	Updated       int                    `json:"updated"`
	Pruned        int                    `json:"pruned"`
	IgnoredCount  int                    `json:"ignored_count"`
	IgnoredSkills []string               `json:"ignored_skills"`
	DryRun        bool                   `json:"dry_run"`
	Duration      string                 `json:"duration"`
	Details       []syncJSONTargetDetail `json:"details"`
	Extras        []syncExtrasJSONEntry  `json:"extras,omitempty"`
	ContextCost   *contextCostJSON       `json:"context_cost,omitempty"`
	MCP           *mcp.Result            `json:"mcp,omitempty"`
	Hooks         *hooks.Result          `json:"hooks,omitempty"`
	Plugins       *syncPluginsJSON       `json:"plugins,omitempty"`
	// Agents is one row per agent target, with --all.
	Agents []syncJSONTargetDetail `json:"agents,omitempty"`
	// Warnings lists source links the run did not follow; a run that kept
	// target entries because a link was unavailable says so here. A project
	// whose Git info/exclude could not be updated is listed too, and so is a
	// target that could not be backed up before the run. Global sync also
	// reports how many registered project folders were missing.
	Warnings []string `json:"warnings,omitempty"`
}

type syncJSONTargetDetail struct {
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	Linked  int    `json:"linked"`
	Local   int    `json:"local"`
	Updated int    `json:"updated"`
	Pruned  int    `json:"pruned"`
	Error   string `json:"error,omitempty"`
	// SkillsOff is true for a target with skills switched off (nothing synced).
	SkillsOff bool `json:"skills_off,omitempty"`
	// Warnings are the lines text output prints under the target, such as an
	// include filter that matches nothing or a failed prune.
	Warnings []string `json:"warnings,omitempty"`
}

// syncAgentsJSONOutput is the --json output of sync agents.
type syncAgentsJSONOutput struct {
	Agents   []syncJSONTargetDetail `json:"agents"`
	Duration string                 `json:"duration"`
	// Error is the error the run ended with, such as an unreadable agents source.
	Error string `json:"error,omitempty"`
	// Warnings lists targets that could not be backed up before the run, and a
	// failed cleanup of old backups.
	Warnings []string `json:"warnings,omitempty"`
}

// syncModeStats aggregates per-target sync results for UI summary.
type syncModeStats struct {
	linked, local, updated, pruned int
}

func cmdSync(args []string) error {
	if i := slices.Index(args, "plugins"); i >= 0 {
		return cmdPlugin(append([]string{"sync"}, slices.Delete(slices.Clone(args), i, i+1)...))
	}
	// "mcp" is a subcommand in any position, e.g. "sync -g --dry-run mcp".
	if i := slices.Index(args, "mcp"); i >= 0 {
		return cmdSyncMCP(slices.Delete(slices.Clone(args), i, i+1))
	}
	if i := slices.Index(args, "hooks"); i >= 0 {
		return cmdSyncHooks(slices.Delete(slices.Clone(args), i, i+1))
	}
	if wantsHelp(args) {
		printSyncHelp()
		return nil
	}

	// Subcommand: sync extras, also after flags, e.g. "sync -g extras".
	if i := slices.Index(args, "extras"); i >= 0 {
		return cmdSyncExtras(slices.Delete(slices.Clone(args), i, i+1))
	}

	// Extract --all flag before mode parsing
	hasAll, withPlugins := false, false
	var filteredArgs []string
	for _, a := range args {
		if a == "--all" {
			hasAll = true
		} else if a == "--plugins" {
			withPlugins = true
		} else {
			filteredArgs = append(filteredArgs, a)
		}
	}
	args = filteredArgs
	if withPlugins && !hasAll {
		return fmt.Errorf("--plugins only works with --all; to sync plugins alone, run: skillshare sync plugins")
	}

	start := time.Now()

	mode, rest, err := parseModeArgs(args)
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	// Extract kind filter (e.g. "skillshare sync agents"). Sync flags take no
	// values, so the kind may also follow them: "sync --dry-run agents".
	if i := slices.IndexFunc(rest, func(arg string) bool {
		_, remaining := parseKindArg([]string{arg})
		return len(remaining) == 0
	}); i > 0 {
		rest = append([]string{rest[i]}, slices.Delete(slices.Clone(rest), i, i+1)...)
	}
	kind, flags := parseKindArg(rest)
	plainSync := !hasAll && len(flags) == len(rest)
	rest = flags

	dryRun, force, jsonOutput, quiet, err := parseSyncFlags(rest)
	if err != nil {
		return err
	}
	showAgentHint := plainSync && !quiet && !dryRun && !jsonOutput
	if mode == modeProject {
		if err := prepareProject(cwd, jsonOutput, !dryRun); err != nil {
			return err
		}
	}

	var mcpResult *mcp.Result
	var mcpService *mcp.Service
	var hooksResult *hooks.Result
	var hooksService *hooks.Service
	if hasAll {
		preflightErr := func(err error) error {
			if jsonOutput {
				return writeJSONError(err)
			}
			return err
		}
		// Loading can migrate legacy skill/extras configuration. Complete that
		// existing normalization before fingerprinting the MCP source.
		if mode == modeProject {
			_, err = config.LoadProject(cwd)
		} else {
			_, err = config.Load()
		}
		if err != nil {
			return preflightErr(err)
		}
		scope := "-g"
		if mode == modeProject {
			scope = "-p"
		}
		mcpService, _, err = mcpContext([]string{scope})
		if err != nil {
			return preflightErr(err)
		}
		plan, planErr := mcpService.Preview()
		if planErr != nil {
			return preflightErr(fmt.Errorf("MCP preflight: %w", planErr))
		}
		mcpResult = &mcp.Result{Plan: plan, Applied: []string{}, BackupIDs: []string{}}
		if plan.Blocked {
			err = fmt.Errorf("MCP conflicts found; no resources synchronized")
			if jsonOutput {
				// Changes are credential-free and tell scripts which entries conflict.
				return writeJSONResult(map[string]any{"error": err.Error(), "mcp": mcpResult}, err)
			}
			_ = printMCPPlan(plan, false)
			return err
		}
		hooksService, _, err = hooksContext([]string{scope})
		if err != nil {
			return preflightErr(err)
		}
		hooksPlan, planErr := hooksService.Preview()
		if planErr != nil {
			return preflightErr(fmt.Errorf("hooks preflight: %w", planErr))
		}
		hooksResult = &hooks.Result{Plan: hooksPlan, Applied: []string{}, BackupIDs: []string{}}
		if hooksPlan.Blocked {
			err = fmt.Errorf("hooks conflicts found; no resources synchronized")
			if jsonOutput {
				return writeJSONResult(map[string]any{"error": err.Error(), "hooks": hooksResult}, err)
			}
			printHooksPlan(hooksPlan)
			return err
		}
	}
	finishMCP := func(previous error) error {
		if previous != nil {
			// Keep MCP untouched after a resource failure; drop the preflight plan
			// so JSON output does not look processed.
			mcpResult = nil
			if !jsonOutput {
				ui.Warning("MCP settings were not applied because resource sync failed")
			}
			return previous
		}
		if len(mcpResult.Plan.Changes) == 0 && !mcpResult.Plan.Migrates {
			if !jsonOutput && !quiet {
				printPlanWarnings(mcpResult.Plan.Notices)
			}
			return nil
		}
		var applyErr error
		if !dryRun {
			// Skills sync ran after the preflight; plan again under the MCP lock so
			// unrelated config writes cannot fail the run with a stale revision.
			mcpResult, applyErr = mcpService.Apply("")
			logMCPOp(mcpService.ConfigPath, "sync mcp", start, applyErr)
		}
		if !jsonOutput && !quiet && mcpResult != nil {
			_ = printMCPPlan(mcpResult.Plan, false)
			for _, id := range mcpResult.BackupIDs {
				ui.Note(fmt.Sprintf("MCP backup: %s", id))
			}
			printMCPMigrated(mcpResult)
			if applyErr == nil {
				printServiceMCPToolCosts(mcpService)
			}
		}
		return applyErr
	}
	finishHooks := func(previous error) error {
		if previous != nil {
			hooksResult = nil
			if !jsonOutput {
				ui.Warning("Hooks were not applied because an earlier sync step failed")
			}
			return previous
		}
		if len(hooksResult.Plan.Changes) == 0 {
			if !jsonOutput && !quiet {
				printPlanWarnings(hooksResult.Plan.Warnings)
			}
			return nil
		}
		var applyErr error
		if !dryRun {
			// Resources synced after the preflight: preview again and apply that revision.
			hooksResult, applyErr = applyHooksSync(hooksService, start)
		}
		if !jsonOutput && !quiet && hooksResult != nil {
			printHooksPlan(hooksResult.Plan)
			for _, id := range hooksResult.BackupIDs {
				ui.Note(fmt.Sprintf("Hooks backup: %s", id))
			}
		}
		return applyErr
	}
	// finishNative applies MCP, then hooks, only after every resource synced.
	finishNative := func(previous error) error {
		if !hasAll {
			return previous
		}
		return finishHooks(finishMCP(previous))
	}

	// syncPluginsStep runs plugin sync after every other kind, as `sync plugins` does.
	// It is opt-in (--all --plugins): each Agent's native installer runs.
	var pluginsResult *syncPluginsJSON
	syncPluginsStep := func(previous error) error {
		if !withPlugins {
			return previous
		}
		// Plugins wait for every earlier step, extras included, to succeed.
		if previous != nil {
			if !jsonOutput {
				ui.Warning("Plugins were not synced because an earlier sync step failed")
			}
			return previous
		}
		var stepErr error
		pluginsResult, stepErr = runSyncPlugins(mode, dryRun, jsonOutput)
		return stepErr
	}

	prevDiagOutput := sync.DiagOutput
	if jsonOutput {
		sync.DiagOutput = io.Discard
		defer func() {
			sync.DiagOutput = prevDiagOutput
		}()
	}

	if mode == modeProject {
		// Agent-only project sync
		if kind == kindAgents {
			return syncAgentsOnlyProject(cwd, dryRun, force, jsonOutput, start)
		}

		if hasAll && !jsonOutput {
			ui.Section("Skills")
		}
		stats, results, projIgnoreStats, projCtxCost, invalid, linkWarnings, err := cmdSyncProject(cwd, dryRun, force, jsonOutput, quiet, showAgentHint)
		stats.ProjectScope = true

		// Append agent sync when kind=all or --all
		var agentRows []syncJSONTargetDetail
		if kind == kindAll || hasAll {
			var backups sync.BackupFailures
			if jsonOutput && !dryRun {
				var backupWarnings []string
				backupWarnings, backups = backupProjectAgentsJSON(cwd, invalid)
				linkWarnings = append(linkWarnings, backupWarnings...)
			}
			agentStats, agentErr := syncAgentsProject(cwd, invalid, backups.Agents, dryRun, force, jsonOutput, start)
			if agentErr != nil && err == nil {
				err = agentErr
			}
			stats.FailedTargets = mergeFailedTargets(stats.FailedTargets, agentStats.failed)
			agentRows = agentStats.rows
		}
		logSyncOp(config.ProjectConfigPath(cwd), stats, start, err)

		if jsonOutput {
			err = finishNative(err)
			if hasAll {
				projCfg, loadErr := config.LoadProject(cwd)
				if loadErr == nil && len(projCfg.Extras) > 0 {
					if validationErr := projCfg.ValidateExtras(cwd); validationErr != nil {
						if err == nil {
							err = validationErr
						}
						err = syncPluginsStep(err)
						return syncOutputJSON(results, dryRun, start, projIgnoreStats, err, projCtxCost, mcpResult, hooksResult, pluginsResult, linkWarnings, agentRows)
					}
					agentPaths := collectAgentTargetPathsProject(cwd)
					extrasEntries, extrasErr := runExtrasSyncEntries(projCfg.Extras, "", func(extra config.ExtraConfig) string {
						return config.ResolveExtrasSourceDirProject(extra, projCfg.EffectiveExtrasSource(cwd), cwd)
					}, dryRun, force, cwd, agentPaths)
					if err == nil {
						err = extrasErr
					}
					err = syncPluginsStep(err)
					return syncOutputJSON(results, dryRun, start, projIgnoreStats, err, projCtxCost, mcpResult, hooksResult, pluginsResult, linkWarnings, agentRows, extrasEntries)
				}
			}
			err = syncPluginsStep(err)
			return syncOutputJSON(results, dryRun, start, projIgnoreStats, err, projCtxCost, mcpResult, hooksResult, pluginsResult, linkWarnings, agentRows)
		}
		err = finishNative(err)
		if hasAll {
			// Run project extras sync after project skills sync (text mode)
			if extrasErr := syncExtras(append([]string{"-p"}, rest...), true); extrasErr != nil {
				ui.Warning("Extras sync: %v", extrasErr)
				if err == nil {
					err = extrasErr
				}
			}
		}
		return syncPluginsStep(err)
	}

	cfg, err := config.Load()
	if err != nil {
		if jsonOutput {
			return writeJSONError(err)
		}
		return err
	}

	// Validate config before sync. A target with invalid settings fails alone:
	// it is reported as failed and skipped, and the other targets still sync.
	warnings, invalid, validErr := config.ValidateConfigForSync(cfg)
	if validErr != nil {
		if jsonOutput {
			return writeJSONError(validErr)
		}
		return validErr
	}
	if !jsonOutput {
		for _, w := range warnings {
			ui.Warning("%s", w)
		}
	}

	syncCfg := withoutTargets(cfg, invalid)

	// Agent-only mode: skip skill discovery/sync entirely
	if kind == kindAgents {
		invalidNames := slices.Sorted(maps.Keys(invalid))
		if !jsonOutput {
			for _, name := range invalidNames {
				ui.Error("%s: %s", name, invalidConfigMessage(invalid[name]))
			}
		}
		var backupWarnings []string
		var backups sync.BackupFailures
		if jsonOutput && !dryRun {
			backupWarnings, backups = backupBeforeSyncJSON(syncCfg, false, true)
		}
		agentStats, agentErr := syncAgentsGlobal(syncCfg, backups.Agents, dryRun, force, jsonOutput, start, nil)
		if agentErr == nil && len(invalidNames) > 0 {
			agentErr = fmt.Errorf("some targets failed to sync")
		}
		logSyncOp(config.ConfigPath(), syncLogStats{
			Targets:       len(agentStats.rows) + len(invalidNames),
			FailedTargets: mergeFailedTargets(agentStats.failed, invalidNames),
			DryRun:        dryRun,
			Force:         force,
		}, start, agentErr)
		syncGitExclude(cfg, dryRun, jsonOutput)
		if jsonOutput {
			return writeAgentsJSON(agentStats.rows, invalid, append(cfg.UnknownKeyWarnings(), backupWarnings...), start, agentErr)
		}
		return agentErr
	}

	var metaWarnings []string
	if !dryRun {
		metaWarnings = adoptMovedGlobalSkills(cfg)
	}

	// Phase 1: Discovery (skills)
	var spinner *ui.Spinner
	if !jsonOutput {
		spinner = ui.StartSpinner("Discovering skills")
	}
	walk := cfg.SkillsWalk()
	discoveredSkills, costSkills, ignoreStats, discoverErr := sync.DiscoverSkillsForSync(cfg.EffectiveSkillsSource(), syncCfg.Targets, cfg.Mode, walk)
	if discoverErr != nil {
		if spinner != nil {
			spinner.Fail("Discovery failed")
		}
		if jsonOutput {
			return writeJSONError(discoverErr)
		}
		return discoverErr
	}
	if spinner != nil {
		spinner.Stop()
		reportCollisions(discoveredSkills, sync.PerSkillTargets(syncCfg.Targets, cfg.Mode))
	}
	sourceIncomplete := walk.Follow.Incomplete()
	linkWarnings := append(metaWarnings, sync.SourceLinkWarnings(walk, sourceIncomplete)...)
	if jsonOutput {
		linkWarnings = append(linkWarnings, cfg.UnknownKeyWarnings()...)
		// Text output reports shared names above, with how to fix them.
		linkWarnings = append(linkWarnings, sync.SharedNameWarnings(discoveredSkills, syncCfg.Targets, cfg.Mode)...)
	} else {
		for _, w := range linkWarnings {
			ui.Warning("%s", w)
		}
	}

	if !jsonOutput && hasAll {
		ui.Section("Skills")
	}

	// Backup targets before sync (only if not dry-run and there are skills).
	// A --json run also covers the agents of --all here, as syncAgentsGlobal is quiet.
	var backups sync.BackupFailures
	var batch *backup.Run
	if !dryRun {
		hasSkills := len(discoveredSkills) > 0
		if jsonOutput {
			var backupWarnings []string
			backupWarnings, backups = backupBeforeSyncJSON(syncCfg, hasSkills, hasSkills || kind == kindAll || hasAll)
			linkWarnings = append(linkWarnings, backupWarnings...)
		} else if hasSkills {
			batch = backup.NewRun(backup.BackupDir(), start, true)
			backups.Skills = backupTargetsBeforeSync(syncCfg, batch)
		}
	}

	// Phase 2: Per-target sync (parallel)
	if missing := len(cfg.MissingProjects()); missing > 0 {
		warning := fmt.Sprintf("%s not found on this machine, skipped; run skillshare project list to inspect", plural(missing, "registered project"))
		if jsonOutput {
			linkWarnings = append(linkWarnings, warning)
		} else {
			ui.Warning("%s", warning)
		}
	}

	var entries []syncTargetEntry
	for _, name := range slices.Sorted(maps.Keys(cfg.Targets)) {
		target := cfg.Targets[name]
		entries = append(entries, syncTargetEntry{name: name, target: target, mode: getTargetMode(target.SkillsConfig().Mode, cfg.Mode), configErr: invalid[name], backupErr: backups.Skills[name], sourceIncomplete: sourceIncomplete})
	}

	var results []syncTargetResult
	var failedTargets int
	if jsonOutput {
		results, failedTargets = runParallelSyncQuiet(entries, cfg.EffectiveSkillsSource(), discoveredSkills, sync.EffectiveFileIgnorePatterns(cfg.Ignore), dryRun, force, "")
	} else {
		results, failedTargets = runParallelSync(entries, cfg.EffectiveSkillsSource(), discoveredSkills, sync.EffectiveFileIgnorePatterns(cfg.Ignore), dryRun, force, "")
	}

	var syncErr error
	if failedTargets > 0 {
		syncErr = fmt.Errorf("some targets failed to sync")
	}

	if !jsonOutput {
		// Phase 3: Summary
		printSyncDone(sync.CountSkills(discoveredSkills), len(cfg.Targets), failedTargets, dryRun, time.Since(start))

		// Show ignored skills from .skillignore
		printIgnoredSkills(ignoreStats)

		// One-liner path-overlap hint — points users at `doctor` for details.
		printSyncOverlapHint(cfg.Targets, cfg.Projects, "", jsonOutput, cfg.Mode, cfg.EffectiveSkillsSource(), discoveredSkills)

		// Opportunistic cleanup of expired trash items
		if !dryRun {
			if n, _ := trash.Cleanup(trash.TrashDir(), 0); n > 0 {
				ui.Note(fmt.Sprintf("Removed %s older than 7 days from trash", plural(n, "item")))
			}
		}
	}

	// Registry entries are managed by install/uninstall, not sync.
	// Sync only manages symlinks — it must not prune registry entries
	// for installed skills whose files may be missing from disk.

	// Compute token cost once — used by both text summary and JSON output
	analyzeEntries, analyzeErr := buildAnalyzeEntries(costSkills, syncCfg.Targets, cfg.Mode, cfg.EffectiveSkillsSource(), "", cfg.Ignore)

	if analyzeErr == nil {
		attachCachedUsage(analyzeEntries, cfg.ContextBudget, syncCfg.Targets, "")
	}

	if !jsonOutput && !quiet && analyzeErr == nil && len(analyzeEntries) > 0 {
		printTokenSummary(analyzeEntries)
		if violations := checkBudget(analyzeEntries, cfg.ContextBudget); len(violations) > 0 {
			printBudgetWarning(violations, true)
		}
	}

	// Each Agent's own skill listing limit: write the native key that a
	// target's skills.listing_budget asks for, then compare with the value
	// the Agent reads from now on, so a budget the sync could not write gives
	// way to the setting's own value. A dry run compares with its plan.
	listingResult, listingErr := syncListingSettings(cfg, invalid, dryRun)
	var listingWarnings []listing.Warning
	if analyzeErr == nil && (jsonOutput || !quiet) {
		// The whole configuration, as syncListingSettings reads it, so an
		// account target skipped for invalid settings still moves the plain
		// target's setting to the default directory.
		if dryRun {
			listingWarnings = checkListing(analyzeEntries, cfg.Targets, false, listingResult)
		} else {
			listingWarnings = checkSyncedListing(analyzeEntries, cfg.Targets)
		}
	}
	if !jsonOutput {
		if !quiet {
			printListingWarning(listingWarnings)
		}
		printListingResult(listingResult, dryRun)
	}
	if listingErr != nil && syncErr == nil {
		// A native key that could not be written fails the run, as an MCP or hooks write does.
		syncErr = fmt.Errorf("skill listing limit: %w", listingErr)
	}

	logStats := syncLogStats{
		Targets:       len(cfg.Targets),
		FailedTargets: failedSkillTargets(results),
		DryRun:        dryRun,
		Force:         force,
	}

	// Agents are included in --all in both human-readable and JSON output.
	var agentRows []syncJSONTargetDetail
	if kind == kindAll || hasAll {
		agentStats, agentErr := syncAgentsGlobal(syncCfg, backups.Agents, dryRun, force, jsonOutput, start, batch)
		agentRows = agentStats.rows
		if agentErr != nil && syncErr == nil {
			syncErr = agentErr
		}
		logStats.FailedTargets = mergeFailedTargets(logStats.FailedTargets, agentStats.failed)
	}
	logSyncOp(config.ConfigPath(), logStats, start, syncErr)

	if jsonOutput {
		syncErr = finishNative(syncErr)
		var ctxCost *contextCostJSON
		if analyzeErr == nil && len(analyzeEntries) > 0 {
			ctxCost = buildContextCostJSON(analyzeEntries, cfg.ContextBudget)
		}
		ctxCost = withListing(ctxCost, listingWarnings, listingResult, listingErr)
		if extras := cfg.EffectiveExtras(); hasAll && len(extras) > 0 {
			agentPaths := collectAgentTargetPathsGlobal(cfg)
			extrasEntries, extrasErr := runExtrasSyncEntries(extras, "", globalExtraSource(cfg, dryRun, true), dryRun, force, "", agentPaths)
			if syncErr == nil {
				syncErr = extrasErr
			}
			linkWarnings = append(linkWarnings, gitExcludeWarnings(cfg, nil, dryRun)...)
			syncErr = syncPluginsStep(syncErr)
			return syncOutputJSON(results, dryRun, start, ignoreStats, syncErr, ctxCost, mcpResult, hooksResult, pluginsResult, linkWarnings, agentRows, extrasEntries)
		}
		linkWarnings = append(linkWarnings, gitExcludeWarnings(cfg, nil, dryRun)...)
		syncErr = syncPluginsStep(syncErr)
		return syncOutputJSON(results, dryRun, start, ignoreStats, syncErr, ctxCost, mcpResult, hooksResult, pluginsResult, linkWarnings, agentRows)
	}

	var extrasErr error
	if hasAll {
		if extrasErr = syncExtras(append([]string{"-g"}, rest...), true); extrasErr != nil {
			ui.Warning("Extras sync: %v", extrasErr)
		}
	}

	if showAgentHint && syncErr == nil && dirExists(syncCfg.EffectiveAgentsSource()) {
		printPendingAgentHint(mergeAgentDiffsGlobal(syncCfg, nil, ""), modeGlobal)
	}

	syncGitExclude(cfg, dryRun, false)

	// An extras failure fails the run but, as in JSON mode, does not hold back MCP or hooks.
	err = finishNative(syncErr)
	if err == nil {
		err = extrasErr
	}
	return syncPluginsStep(err)
}

func parseSyncFlags(args []string) (dryRun, force, jsonOutput, quiet bool, err error) {
	for _, arg := range args {
		switch arg {
		case "--dry-run", "-n":
			dryRun = true
		case "--force", "-f":
			force = true
		case "--json":
			jsonOutput = true
		case "--quiet", "-q":
			quiet = true
		case "--no-tui": // sync has no TUI; its mcp and plugins subcommands do
		default:
			return false, false, false, false, unknownArg(arg)
		}
	}
	return dryRun, force, jsonOutput, quiet, nil
}

func logSyncOp(cfgPath string, stats syncLogStats, start time.Time, cmdErr error) {
	failed := len(stats.FailedTargets)
	status := statusFromErr(cmdErr)
	if failed > 0 && failed < stats.Targets {
		status = "partial"
	}
	e := oplog.NewEntry("sync", status, time.Since(start))
	e.Args = map[string]any{
		"targets_total":  stats.Targets,
		"targets_failed": failed,
		"dry_run":        stats.DryRun,
		"force":          stats.Force,
		"scope":          "global",
	}
	if failed > 0 {
		e.Args["failed_targets"] = stats.FailedTargets
	}
	if stats.ProjectScope {
		e.Args["scope"] = "project"
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

// withoutTargets returns cfg, or a copy of it without the targets in skip.
func withoutTargets(cfg *config.Config, skip map[string]error) *config.Config {
	if len(skip) == 0 {
		return cfg
	}
	c := *cfg
	c.Targets = maps.Clone(cfg.Targets)
	for name := range skip {
		delete(c.Targets, name)
	}
	return &c
}

// invalidConfigMessage is the failure shown for a target with invalid settings.
func invalidConfigMessage(err error) string {
	return "invalid config: " + err.Error()
}

// failedSkillTargets returns the targets whose skills sync failed.
func failedSkillTargets(results []syncTargetResult) []string {
	var names []string
	for _, r := range results {
		if r.errMsg != "" {
			names = append(names, r.name)
		}
	}
	return mergeFailedTargets(names)
}

// mergeFailedTargets returns the distinct target names of lists, sorted.
func mergeFailedTargets(lists ...[]string) []string {
	names := slices.Concat(lists...)
	slices.Sort(names)
	return slices.Compact(names)
}

// printIgnoredSkills prints the list of .skillignore-excluded skills with source hints.
func printIgnoredSkills(stats *skillignore.IgnoreStats) {
	if stats == nil || stats.IgnoredCount() == 0 {
		return
	}
	fmt.Println()
	fmt.Printf(ui.Dim+"%d skill(s) ignored by .skillignore: %s"+ui.Reset+"\n", stats.IgnoredCount(), ignoredSkillGroups(stats.IgnoredSkills))
	// Show source hint
	hasRoot := stats.RootFile != ""
	hasRootLocal := stats.RootLocalFile != ""
	hasRepo := len(stats.RepoFiles) > 0
	hasRepoLocal := len(stats.RepoLocalFiles) > 0
	repoPlural := "file"
	if len(stats.RepoFiles) > 1 {
		repoPlural = "files"
	}

	// Build source hint parts
	var parts []string
	if hasRoot {
		rootHint := "root .skillignore"
		if hasRootLocal {
			rootHint += " + .local"
		}
		parts = append(parts, rootHint)
	} else if hasRootLocal {
		parts = append(parts, "root .skillignore.local")
	}
	if hasRepo {
		repoHint := fmt.Sprintf("%d repo-level %s", len(stats.RepoFiles), repoPlural)
		if hasRepoLocal {
			repoHint += " + .local"
		}
		parts = append(parts, repoHint)
	} else if hasRepoLocal {
		parts = append(parts, fmt.Sprintf("%d repo-level .skillignore.local", len(stats.RepoLocalFiles)))
	}
	from := ""
	if len(parts) > 0 {
		from = "from " + strings.Join(parts, " + ") + " · "
	}
	fmt.Printf(ui.Dim+"  (%slist them: skillshare list --status disabled)"+ui.Reset+"\n", from)
}

// ignoredSkillGroups names ignored skills compactly: a folder holding several is
// named once with its count, so a whole ignored pack takes one entry.
func ignoredSkillGroups(names []string) string {
	var order []string
	members := map[string][]string{}
	for _, name := range names {
		group, _, _ := strings.Cut(name, "/")
		if len(members[group]) == 0 {
			order = append(order, group)
		}
		members[group] = append(members[group], name)
	}
	parts := make([]string, 0, len(order))
	for _, group := range order {
		if m := members[group]; len(m) > 1 {
			parts = append(parts, fmt.Sprintf("%s (%d)", group, len(m)))
		} else {
			parts = append(parts, m[0])
		}
	}
	return strings.Join(parts, ", ")
}

// syncOutputJSON converts sync results to JSON and writes to stdout.
// extras is optional and included when --all is used.
func syncOutputJSON(results []syncTargetResult, dryRun bool, start time.Time, iStats *skillignore.IgnoreStats, syncErr error, ctxCost *contextCostJSON, mcpResult *mcp.Result, hooksResult *hooks.Result, pluginsResult *syncPluginsJSON, warnings []string, agents []syncJSONTargetDetail, extras ...[]syncExtrasJSONEntry) error {
	var totals syncModeStats
	var details []syncJSONTargetDetail
	for _, r := range results {
		totals.linked += r.stats.linked
		totals.local += r.stats.local
		totals.updated += r.stats.updated
		totals.pruned += r.stats.pruned
		details = append(details, syncJSONTargetDetail{
			Name:    r.name,
			Mode:    r.mode,
			Linked:  r.stats.linked,
			Local:   r.stats.local,
			Updated: r.stats.updated,
			Pruned:  r.stats.pruned,
			Error:   r.errMsg,

			SkillsOff: r.skillsOff,
			Warnings:  r.warnings,
		})
	}
	output := syncJSONOutput{
		Targets:  len(results),
		Linked:   totals.linked,
		Local:    totals.local,
		Updated:  totals.updated,
		Pruned:   totals.pruned,
		DryRun:   dryRun,
		Duration: formatDuration(start),
		Details:  details,
		Warnings: warnings,
	}
	ignoredSkills := []string{}
	if iStats != nil && len(iStats.IgnoredSkills) > 0 {
		ignoredSkills = iStats.IgnoredSkills
	}
	output.IgnoredCount = len(ignoredSkills)
	output.IgnoredSkills = ignoredSkills
	if len(extras) > 0 && extras[0] != nil {
		output.Extras = extras[0]
	}
	output.ContextCost = ctxCost
	output.MCP = mcpResult
	output.Hooks = hooksResult
	output.Plugins = pluginsResult
	output.Agents = agents
	if syncErr != nil && len(results) == 0 {
		output.Error = syncErr.Error()
	}
	return writeJSONResult(&output, syncErr)
}

// printSyncDone closes a skills sync with source inventory and target counts,
// or which part failed. Per-target rows retain physical operation counts.
func printSyncDone(counts sync.SkillCounts, targets, failed int, dryRun bool, took time.Duration) {
	fmt.Println()
	skills := sourceSkillCountText(counts.Skills, counts.Variants)
	switch {
	case failed > 0:
		ui.Done(ui.MarkFail, fmt.Sprintf("%d of %s failed", failed, plural(targets, "target")), took)
	case dryRun:
		ui.Done(ui.MarkOK, fmt.Sprintf("Would sync %s to %s", skills, plural(targets, "target")), took)
		ui.DryRun()
	default:
		ui.Done(ui.MarkOK, fmt.Sprintf("Synced %s to %s", skills, plural(targets, "target")), took)
	}
}

// printBackupRow reports the targets backed up before a sync and where.
func printBackupRow(names []string, dir string, width int) {
	if len(names) == 0 {
		return
	}
	ui.Row(ui.MarkOK, "Backup", strings.Join(names, ", ")+" "+theme.Dim().Render("→ "+utils.FoldHomePath(dir)), width)
}

// backupTargetsBeforeSync snapshots every target and returns why a skills
// folder has no snapshot, by target name. Every backup of a run shares
// one snapshot: retention always keeps the newest one, and
// would otherwise remove the others before the sync replaces their files.
func backupTargetsBeforeSync(cfg *config.Config, batch *backup.Run) map[string]error {
	failed := map[string]error{}
	// Pre-sync backups are automatic, so retention must be too — otherwise
	// every sync adds a snapshot that nothing ever removes.
	defer func() {
		if _, err := backup.Cleanup(backup.RetentionConfig(cfg)); err != nil {
			ui.Warning("Failed to clean up old backups: %v", err)
		}
	}()

	var names []string
	var dir string
	backedUp := func(name, path string) {
		names = append(names, name)
		dir = filepath.Dir(path)
	}
	for _, name := range slices.Sorted(maps.Keys(cfg.Targets)) {
		target := cfg.Targets[name]
		if !target.SkillsConfig().IsEnabled() {
			continue
		}
		backupPath, err := batch.Create(backup.SkillsEntry(name), sync.ResolveTargetRoot(target.SkillsConfig().Path, cfg.EffectiveSkillsSource()), cfg.EffectiveSkillsSource())
		if err != nil {
			ui.Warning("Failed to backup %s: %v", name, err)
			failed[name] = err
		} else if backupPath != "" {
			backedUp(name, backupPath)
		}
	}
	defer func() { printBackupRow(names, dir, ui.RowWidth(slices.Collect(maps.Keys(cfg.Targets))...)) }()

	// Also backup agent targets if any exist.
	_, agentTargets, err := resolveGlobalAgentBackupContextFromCfg(cfg)
	if err != nil {
		ui.Warning("Failed to resolve agent backup targets: %v", err)
		return failed
	}
	for _, at := range agentTargets {
		entry := backup.AgentsEntry(at.name)
		bp, bErr := batch.Create(entry, at.agentPath, at.source)
		if bErr != nil {
			ui.Warning("Failed to backup %s: %v", entry.Name(), bErr)
		} else if bp != "" {
			backedUp(entry.Name(), bp)
		}
	}
	return failed
}

func reportCollisions(skills []sync.DiscoveredSkill, targets map[string]config.TargetConfig) {
	_, perTarget := sync.CheckNameCollisionsForTargets(skills, targets)
	// Duplicates that filters or naming keep apart are not a problem, so only collisions
	// that reach a target are reported.
	if len(perTarget) == 0 {
		return
	}
	tracked := make(map[string]bool)
	for _, skill := range skills {
		tracked[skill.RelPath] = skill.IsInRepo
	}

	// Deduplicate collisions across targets: group by skill name
	type collisionInfo struct {
		Paths []string
		// Prefixed is set when a tracked skill collides on a prefixed target: its name
		// comes from its repo, so SKILL.md is not where to change it. Other is set when
		// some target's collision has no such skill. A name can have both across targets.
		Prefixed, Other bool
	}
	deduped := make(map[string]*collisionInfo)
	var orderedNames []string
	var targetNames []string
	seenTargets := make(map[string]bool)
	var sharedTracked bool

	for _, tc := range perTarget {
		if !seenTargets[tc.TargetName] {
			seenTargets[tc.TargetName] = true
			targetNames = append(targetNames, tc.TargetName)
		}
		target := targets[tc.TargetName]
		targetPrefixed := config.EffectiveTargetNaming(target.SkillsConfig().TargetNaming) == "prefixed"
		for _, c := range tc.Collisions {
			info, ok := deduped[c.Name]
			if !ok {
				info = &collisionInfo{Paths: c.Paths}
				deduped[c.Name] = info
				orderedNames = append(orderedNames, c.Name)
			}
			trackedPaths := 0
			for _, p := range c.Paths {
				if tracked[p] {
					trackedPaths++
				}
			}
			if !targetPrefixed && trackedPaths == len(c.Paths) {
				sharedTracked = true
				continue
			}
			trackedClash := targetPrefixed && trackedPaths > 0
			// Re-tracking fixes the tracked skill only: ordinary skills still clash if two remain.
			info.Prefixed = info.Prefixed || trackedClash
			info.Other = info.Other || !trackedClash || len(c.Paths)-trackedPaths >= 2
		}
	}

	// Summary line
	if len(targetNames) == len(seenTargets) && len(seenTargets) > 1 {
		ui.Warning("%d duplicate skill names affect %d targets (%s); those skills sync under their full path name",
			len(deduped), len(targetNames), strings.Join(targetNames, ", "))
	} else {
		ui.Warning("%d duplicate skill names detected; those skills sync under their full path name", len(deduped))
	}

	// One entry per collision name
	var anyPrefixed, anyOther bool
	for _, name := range orderedNames {
		info := deduped[name]
		// Show only parent directories for brevity (e.g., "skillshare/, skillshare2/")
		dirs := make([]string, 0, len(info.Paths))
		for _, p := range info.Paths {
			parts := strings.SplitN(p, "/", 2)
			if len(parts) > 0 {
				dirs = append(dirs, parts[0]+"/")
			}
		}
		ui.Note(fmt.Sprintf("%-30s  %s", name, strings.Join(dirs, " vs ")))
		anyPrefixed, anyOther = anyPrefixed || info.Prefixed, anyOther || info.Other
	}
	if sharedTracked {
		ui.Note("Use include/exclude filters to select one tracked skill, or use prefixed naming in copy mode for skills from different repos")
	}
	if anyPrefixed {
		ui.Note("A tracked skill cannot be renamed in SKILL.md: rename the other skill, re-track the repo with --name (prefixed naming puts the repo name in front), or adjust include/exclude filters")
	}
	if anyOther {
		ui.Note("Rename one of them (its folder and the name in its SKILL.md) or adjust include/exclude filters")
	}
	fmt.Println()
}

func printSyncHelp() {
	printHelp("skillshare sync [agents|extras|mcp|hooks|plugins] [options]", "Sync skills from source to all configured targets.",
		helpGroup{title: "Options", rows: []helpRow{
			{"--all", "Sync skills, agents, extras, MCP and hooks"},
			{"--plugins", "With --all, also sync plugins (runs each Agent's native installer)"},
			{"-n, --dry-run", "Preview changes without applying"},
			{"-f, --force", "Force sync (overwrite local changes, remove what an empty source folder left)"},
			{"--json", "Output results as JSON"},
			{"-q, --quiet", "Suppress token summary, budget warnings and the pending agent hint"},
			{"-p, --project", "Use project-level config"},
			{"-g, --global", "Use global config"},
		}},
		helpGroup{title: "Commands", rows: []helpRow{
			{"agents", "Sync only agents"},
			{"plugins [name]", "Apply plugin sync selection (see: skillshare plugin --help)"},
			{"mcp", "Sync only MCP settings (no --force; conflicts require review)"},
			{"hooks", "Sync only hooks (same as skillshare hooks sync)"},
			{"extras", "Sync only extras (see: skillshare sync extras --help)"},
		}},
		helpExamples(
			helpRow{"skillshare sync", "Sync skills to all targets"},
			helpRow{"skillshare sync --dry-run", "Preview sync changes"},
			helpRow{"skillshare sync --all", "Sync skills, agents, extras, MCP and hooks"},
			helpRow{"skillshare sync --all --plugins", "Also sync plugins, after everything else"},
			helpRow{"skillshare sync -p", "Sync project-level skills"},
			helpRow{"skillshare sync agents", "Sync agents only"},
			helpRow{"skillshare sync plugins", "Apply selected plugin installations/removals"},
			helpRow{"skillshare sync plugins --dry-run --json", "Preview plugin changes"},
		),
		helpNotes("Notes",
			"Plugins are not included in --all unless you add --plugins: plugin sync runs each",
			"Agent's native installer (network, source snapshots, slower, more ways to fail),",
			"while the other kinds only write files. With --all --plugins it runs last, as",
			"sync plugins does, and skips an Agent whose CLI is not installed here.",
			"--force and --quiet do not apply to the plugin step. Enable/disable saves selection only;",
			"run sync plugins to install selected targets or uninstall deselected targets.",
		),
	)
}

func printPlanWarnings(warnings []string) {
	for _, w := range warnings {
		ui.Warning("%s", w)
	}
}
