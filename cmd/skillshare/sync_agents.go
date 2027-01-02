package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// agentSyncStats aggregates per-target agent sync results.
type agentSyncStats struct {
	linked, local, updated, pruned int
	failed                         []string // targets whose agent sync failed
	// warnings are the lines a quiet run did not print: each target's own
	// warnings, and the agent files it kept because they are not skillshare's.
	warnings []string
	// rows are the --json rows, one per target with an agents path.
	rows []syncJSONTargetDetail
}

// writeAgentsJSON writes the --json output of sync agents: a row per synced
// target, then one per target its config left out. warnings are about the run as
// a whole, such as a backup that failed.
func writeAgentsJSON(rows []syncJSONTargetDetail, invalid map[string]error, warnings []string, start time.Time, err error) error {
	rows = append([]syncJSONTargetDetail{}, rows...)
	for _, name := range slices.Sorted(maps.Keys(invalid)) {
		rows = append(rows, syncJSONTargetDetail{Name: name, Error: invalidConfigMessage(invalid[name])})
	}
	output := syncAgentsJSONOutput{Agents: rows, Duration: formatDuration(start), Warnings: warnings}
	if err != nil {
		output.Error = err.Error()
	}
	return writeJSONResult(&output, err)
}

// keptLocalAgentsWarning names the agent files a target kept, and the flag
// that replaces them. Like the skills line, it lists only the first few.
func keptLocalAgentsWarning(target string, names []string) string {
	return target + ": kept local agents: " + sync.ListNames(names) + " (sync agents --force replaces them)"
}

// syncAgentsGlobal discovers agents and syncs them to all agent-capable targets.
// Returns total stats and any error.
func syncAgentsGlobal(cfg *config.Config, backupErrs map[string]error, dryRun, force, jsonOutput bool, start time.Time, batch *backup.Run) (agentSyncStats, error) {
	agentsSource := cfg.EffectiveAgentsSource()

	// Check agent source exists
	if _, err := os.Stat(agentsSource); err != nil {
		if os.IsNotExist(err) {
			if !jsonOutput {
				fmt.Println(theme.Dim().Render("No agents folder (" + utils.FoldHomePath(agentsSource) + ")"))
			}
			return agentSyncStats{}, nil
		}
		return agentSyncStats{}, fmt.Errorf("cannot access agents source: %w", err)
	}

	// Discover agents (excludes disabled from sync)
	allAgents, err := resource.AgentKind{}.Discover(agentsSource)
	if err != nil {
		return agentSyncStats{}, fmt.Errorf("cannot discover agents: %w", err)
	}
	agents := resource.ActiveAgents(allAgents)

	if !jsonOutput {
		ui.Section("Agents")
		if len(agents) == 0 {
			ui.Note("No agents in " + utils.FoldHomePath(agentsSource) + noAgentsEffect(agentsSource, force))
		}
	}

	// Backup agent targets before sync (non-dry-run only). A --json run leaves
	// this to its caller; init's first sync, quiet too, makes no backup.
	if !dryRun && !jsonOutput {
		backupErrs = map[string]error{}
		backupDir, agentTargets, backupErr := resolveGlobalAgentBackupContextFromCfg(cfg)
		if backupErr != nil {
			ui.Warning("Failed to resolve agent backup targets: %v", backupErr)
			agentTargets = nil
		} else {
			defer func() {
				if _, err := backup.CleanupInDir(backupDir, backup.RetentionConfig(cfg)); err != nil {
					ui.Warning("Failed to clean up old agent backups: %v", err)
				}
			}()
		}
		var names []string
		var dir string
		if batch == nil {
			batch = backup.NewRun(backupDir, start, true)
		}
		for _, at := range agentTargets {
			agentsEntry := backup.AgentsEntry(at.name)
			bp, bErr := batch.Create(agentsEntry, at.agentPath, at.source)
			if bErr != nil {
				ui.Warning("Failed to backup %s: %v", agentsEntry.Name(), bErr)
				backupErrs[at.name] = bErr
			} else if bp != "" {
				names = append(names, at.name)
				dir = filepath.Dir(bp)
			}
		}
		printBackupRow(names, dir, ui.RowWidth(slices.Collect(maps.Keys(cfg.Targets))...))
	}

	// Resolve agent-capable targets: user config agents sub-key + built-in defaults
	builtinAgents := config.DefaultAgentTargets()
	var targets []sync.AgentTarget
	for _, name := range slices.Sorted(maps.Keys(cfg.Targets)) {
		tc := cfg.Targets[name]
		targets = append(targets, sync.AgentTarget{
			Name:      name,
			Path:      resolveAgentTargetPath(tc, builtinAgents, name),
			Config:    tc.AgentsConfig(),
			BackupErr: backupErrs[name],
		})
	}
	results := sync.RunAgentSync(targets, agents, sync.AgentRunOptions{
		Source: agentsSource,
		DryRun: dryRun,
		Force:  force,
		ResolveExtension: func(ext string) (*sync.ExtensionSpec, error) {
			return resolveExtension(ext, globalExtensionsDir())
		},
	})
	return renderAgentRun(results, len(agents), dryRun, jsonOutput, start)
}

// resolveAgentTargetPath returns the effective agent path for a target,
// checking user config first, then built-in defaults. Returns "" if none.
func resolveAgentTargetPath(tc config.TargetConfig, builtinAgents map[string]config.TargetConfig, name string) string {
	if ac := tc.AgentsConfig(); ac.Path != "" {
		return config.ExpandPath(ac.Path)
	}
	if builtin, ok := builtinAgents[name]; ok {
		return config.ExpandPath(builtin.Path)
	}
	if builtin, ok := config.LookupGlobalAgentTarget(name); ok {
		return config.ExpandPath(builtin.Path)
	}
	return ""
}

// syncAgentsOnlyProject runs `sync -p agents`: like the global agent-only sync,
// a target with invalid settings fails alone, and the run is logged.
func syncAgentsOnlyProject(projectRoot string, dryRun, force, jsonOutput bool, start time.Time) error {
	projCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		err = fmt.Errorf("cannot load project config: %w", err)
		if jsonOutput {
			return writeJSONError(err)
		}
		return err
	}
	warnings, invalid, validErr := config.ValidateProjectConfigForSync(projCfg, projectRoot)
	if validErr != nil {
		if jsonOutput {
			return writeJSONError(validErr)
		}
		return validErr
	}
	invalidNames := slices.Sorted(maps.Keys(invalid))
	if !jsonOutput {
		for _, w := range warnings {
			ui.Warning("%s", w)
		}
		for _, name := range invalidNames {
			ui.Error("%s: %s", name, invalidConfigMessage(invalid[name]))
		}
	}
	var backupWarnings []string
	var backups sync.BackupFailures
	if jsonOutput && !dryRun {
		backupWarnings, backups = backupProjectAgentsJSON(projectRoot, invalid)
	}
	agentStats, agentErr := syncAgentsProject(projectRoot, invalid, backups.Agents, dryRun, force, jsonOutput, start)
	if agentErr == nil && len(invalidNames) > 0 {
		agentErr = fmt.Errorf("some targets failed to sync")
	}
	logSyncOp(config.ProjectConfigPath(projectRoot), syncLogStats{
		Targets:       len(agentStats.rows) + len(invalidNames),
		FailedTargets: mergeFailedTargets(agentStats.failed, invalidNames),
		DryRun:        dryRun,
		Force:         force,
		ProjectScope:  true,
	}, start, agentErr)
	if jsonOutput {
		return writeAgentsJSON(agentStats.rows, invalid, backupWarnings, start, agentErr)
	}
	return agentErr
}

// noAgentsEffect says what a sync without any agents still does. Without
// force it removes nothing for an empty folder and warns per target instead.
func noAgentsEffect(source string, force bool) string {
	if info, err := os.Stat(source); err == nil && !info.IsDir() {
		return ": it is not a folder"
	}
	if utils.UnreadableFolderAt(source) != "" {
		return ": the folder cannot be read, so the ones synced before are kept"
	}
	if !force && utils.EmptyFolderAt(source) != "" {
		return ""
	}
	return "; only removing ones synced before"
}

// syncAgentsProject syncs agents for project mode using .skillshare/agents/ as source
// and project-level target agent paths.
// Targets in skip are left out. Returns the totals and any error.
func syncAgentsProject(projectRoot string, skip, backupErrs map[string]error, dryRun, force, jsonOutput bool, start time.Time) (agentSyncStats, error) {
	// Load project config first to resolve agents source path.
	projCfg, loadErr := config.LoadProject(projectRoot)
	if loadErr != nil {
		return agentSyncStats{}, fmt.Errorf("cannot load project config: %w", loadErr)
	}

	agentsSource := projCfg.EffectiveAgentsSource(projectRoot)

	if _, err := os.Stat(agentsSource); err != nil {
		if os.IsNotExist(err) {
			if !jsonOutput {
				fmt.Println(theme.Dim().Render("No project agents folder (" + utils.FoldHomePath(agentsSource) + ")"))
			}
			return agentSyncStats{}, nil
		}
		return agentSyncStats{}, fmt.Errorf("cannot access project agents: %w", err)
	}

	allAgents, err := resource.AgentKind{}.Discover(agentsSource)
	if err != nil {
		return agentSyncStats{}, fmt.Errorf("cannot discover project agents: %w", err)
	}
	agents := resource.ActiveAgents(allAgents)

	if !jsonOutput {
		ui.Section("Agents")
		if len(agents) == 0 {
			ui.Note("No project agents" + noAgentsEffect(agentsSource, force))
		}
	}

	builtinAgents := config.ProjectAgentTargets()

	// Backup agent targets before sync (non-dry-run only). A --json run leaves
	// this to its caller.
	if !dryRun && !jsonOutput {
		backupErrs = map[string]error{}
		backupDir := backup.ProjectBackupDir(projectRoot)
		defer func() {
			if _, err := backup.CleanupInDir(backupDir, backup.DefaultCleanupConfig()); err != nil {
				ui.Warning("Failed to clean up old project agent backups: %v", err)
			}
		}()
		batch := backup.NewRun(backupDir, start, true)
		var names, all []string
		var dir string
		for _, entry := range projCfg.Targets {
			all = append(all, entry.Name)
			agentPath := sync.ResolveTargetRoot(resolveProjectAgentTargetPath(entry, builtinAgents, projectRoot), projCfg.EffectiveAgentsSource(projectRoot))
			if agentPath == "" || skip[entry.Name] != nil {
				continue
			}
			agentsEntry := backup.AgentsEntry(entry.Name)
			bp, bErr := batch.Create(agentsEntry, agentPath, projCfg.EffectiveAgentsSource(projectRoot))
			if bErr != nil {
				ui.Warning("Failed to backup %s: %v", agentsEntry.Name(), bErr)
				backupErrs[entry.Name] = bErr
			} else if bp != "" {
				names = append(names, entry.Name)
				dir = filepath.Dir(bp)
			}
		}
		printBackupRow(names, dir, ui.RowWidth(all...))
	}

	var targets []sync.AgentTarget
	for _, entry := range projCfg.Targets {
		if skip[entry.Name] != nil {
			continue
		}
		targets = append(targets, sync.AgentTarget{
			Name:      entry.Name,
			Path:      resolveProjectAgentTargetPath(entry, builtinAgents, projectRoot),
			Config:    entry.AgentsConfig(),
			BackupErr: backupErrs[entry.Name],
		})
	}
	results := sync.RunAgentSync(targets, agents, sync.AgentRunOptions{
		Source:      agentsSource,
		ProjectRoot: projectRoot,
		DryRun:      dryRun,
		Force:       force,
		ResolveExtension: func(ext string) (*sync.ExtensionSpec, error) {
			return resolveExtension(ext, projectExtensionsDir(projectRoot))
		},
	})
	return renderAgentRun(results, len(agents), dryRun, jsonOutput, start)
}

// renderAgentRun prints one row per target and the closing line. Shared by
// the global and project sync paths. Returns the totals and an error when
// any target failed.
func renderAgentRun(results []sync.AgentTargetResult, agentCount int, dryRun, jsonOutput bool, start time.Time) (agentSyncStats, error) {
	var totals agentSyncStats
	var syncErr error
	var skippedTargets []string
	var targetCount int

	var names []string
	for _, r := range results {
		names = append(names, r.Name)
	}
	width := ui.RowWidth(names...)

	for _, r := range results {
		if r.Path == "" {
			skippedTargets = append(skippedTargets, r.Name)
			continue
		}
		targetCount++
		row := syncJSONTargetDetail{Name: r.Name, Mode: r.Mode, Warnings: slices.Clone(r.Warnings)}

		if r.Err != nil {
			if !jsonOutput {
				ui.Row(ui.MarkFail, r.Name, r.Err.Error(), width)
			}
			totals.failed = append(totals.failed, r.Name)
			syncErr = fmt.Errorf("some agent targets failed to sync")
			row.Error = r.Err.Error()
			totals.rows = append(totals.rows, row)
			continue
		}
		if r.SyncErr != nil {
			if !jsonOutput {
				ui.Row(ui.MarkFail, r.Name, "agent sync failed: "+r.SyncErr.Error(), width)
			}
			totals.failed = append(totals.failed, r.Name)
			syncErr = fmt.Errorf("some agent targets failed to sync")
			row.Error = "agent sync failed: " + r.SyncErr.Error()
		}
		if !r.Synced {
			if !jsonOutput {
				printPlanWarnings(r.Warnings)
			}
			totals.warnings = append(totals.warnings, r.Warnings...)
			totals.rows = append(totals.rows, row)
			continue
		}

		stats := agentSyncStats{
			linked:  len(r.Linked),
			local:   len(r.Skipped),
			updated: len(r.Updated),
			pruned:  len(r.Pruned),
		}
		if !jsonOutput {
			linked := "linked"
			if r.Mode == "copy" {
				linked = "copied"
			}
			ui.Row(ui.MarkOK, r.Name, syncCounts("up to date",
				countPart{stats.linked, linked}, countPart{stats.local, "local"},
				countPart{stats.updated, "updated"}, countPart{stats.pruned, "pruned"}), width)
			for _, w := range r.Warnings {
				fmt.Printf("  %s %s\n", theme.Warning().Render(ui.MarkWarn), w)
			}
		}
		totals.warnings = append(totals.warnings, r.Warnings...)
		if len(r.Skipped) > 0 {
			kept := keptLocalAgentsWarning(r.Name, r.Skipped)
			if r.Mode == "symlink" {
				// Symlink mode links the whole folder, so what it kept is the folder.
				kept = r.Name + ": kept the agents folder as it is (sync agents --force replaces it with a link to the source)"
			}
			row.Warnings = append(row.Warnings, kept)
			totals.warnings = append(totals.warnings, kept)
			if !jsonOutput {
				fmt.Printf("  %s %s\n", theme.Warning().Render(ui.MarkWarn), kept)
			}
		}
		row.Linked, row.Local, row.Updated, row.Pruned = stats.linked, stats.local, stats.updated, stats.pruned
		totals.rows = append(totals.rows, row)
		totals.linked += stats.linked
		totals.local += stats.local
		totals.updated += stats.updated
		totals.pruned += stats.pruned
	}

	if !jsonOutput {
		if len(skippedTargets) > 0 {
			ui.Note(noAgentsFolder(skippedTargets))
		}
		fmt.Println()
		switch {
		case len(totals.failed) > 0:
			ui.Done(ui.MarkFail, fmt.Sprintf("%d of %s failed", len(totals.failed), plural(targetCount, "target")), time.Since(start))
		case dryRun:
			ui.Done(ui.MarkOK, fmt.Sprintf("Would sync %s to %s", plural(agentCount, "agent"), plural(targetCount, "target")), time.Since(start))
			ui.DryRun()
		default:
			ui.Done(ui.MarkOK, fmt.Sprintf("Synced %s to %s", plural(agentCount, "agent"), plural(targetCount, "target")), time.Since(start))
		}
	}

	return totals, syncErr
}

// collectAgentTargetPathsGlobal returns the agents sync target paths of the
// global config for sync.ExtraRunOptions.AgentTargetPaths.
func collectAgentTargetPathsGlobal(cfg *config.Config) map[string]bool {
	builtinAgents := config.DefaultAgentTargets()
	var paths []string
	for name, tc := range cfg.Targets {
		paths = append(paths, resolveAgentTargetPath(tc, builtinAgents, name))
	}
	return sync.AgentTargetPaths(cfg.EffectiveAgentsSource(), paths)
}

// collectAgentTargetPathsProject returns the agents sync target paths of the
// project config for sync.ExtraRunOptions.AgentTargetPaths.
func collectAgentTargetPathsProject(projectRoot string) map[string]bool {
	projCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		return nil
	}
	builtinAgents := config.ProjectAgentTargets()
	var paths []string
	for _, entry := range projCfg.Targets {
		paths = append(paths, resolveProjectAgentTargetPath(entry, builtinAgents, projectRoot))
	}
	return sync.AgentTargetPaths(projCfg.EffectiveAgentsSource(projectRoot), paths)
}

// noAgentsFolder names the targets or tools an agent sync skipped because they
// have no agents folder.
func noAgentsFolder(names []string) string {
	return "No agents folder: " + strings.Join(slices.Sorted(slices.Values(names)), ", ")
}

// Count source agents once across targets, including converted outputs.
// A normal sync agents cannot replace a user's local override.
func printPendingAgentHint(diffs []targetDiffResult, mode runMode) {
	pending := make(map[string]bool)
	for _, diff := range diffs {
		for _, item := range diff.items {
			if !item.isSync || item.action == "remove" || item.reason == sync.LocalAgentReason || item.reason == sync.ForeignAgentLinkReason {
				continue
			}
			if item.name == "(entire directory)" {
				ui.Note("Agent folder not synced. Run skillshare sync agents" + mode.hintSuffix())
				return
			}
			source := item.srcDir
			if item.convertedFrom != "" {
				source = item.convertedFrom
			}
			pending[source] = true
		}
	}
	if len(pending) > 0 {
		ui.Note(plural(len(pending), "agent") + " not synced. Run skillshare sync agents" + mode.hintSuffix())
	}
}
