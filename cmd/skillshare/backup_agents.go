package main

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// createAgentBackup backs up agent target directories.
// Agent backups use "<target>-agents" as the backup entry name.
// In project mode, backups are stored under <project-dir>/backups/.
func createAgentBackup(mode runMode, cwd, targetName string, dryRun bool) error {
	backupDir, targets, err := resolveAgentBackupContext(mode, cwd, &targetName)
	if err != nil {
		return err
	}
	run := backup.NewRun(backupDir, time.Now(), targetName == "" && len(targets) > 1)
	return createAgentBackups(backupDir, targets, targetName, dryRun, run)
}

func createAgentBackups(backupDir string, targets []agentTarget, targetName string, dryRun bool, run *backup.Run) error {
	start := time.Now()
	var names []string
	for _, at := range targets {
		if targetName == "" || at.name == targetName {
			names = append(names, backup.AgentsEntry(at.name).Name())
		}
	}
	width := ui.RowWidth(names...)

	var errs []error
	created, failed := 0, 0
	for _, at := range targets {
		if targetName != "" && at.name != targetName {
			continue
		}

		entry := backup.AgentsEntry(at.name)
		entryName := entry.Name()

		if dryRun {
			if err := previewBackup(backupDir, entryName, at.agentPath, width); err != nil {
				ui.Row(ui.MarkWarn, entryName, fmt.Sprintf("could not inspect: %v", err), width)
			}
			continue
		}

		backupPath, backupErr := run.Create(entry, at.agentPath, at.source)
		if backupErr != nil {
			ui.Row(ui.MarkFail, entryName, backupErr.Error(), width)
			errs = append(errs, fmt.Errorf("%s: %w", entryName, backupErr))
			failed++
			continue
		}
		if backupPath != "" {
			ui.Row(ui.MarkOK, entryName, utils.FoldHomePath(backupPath), width)
			created++
		} else {
			ui.Row(ui.MarkNone, entryName, ui.DimText("nothing to back up"), width)
		}
	}

	if len(names) > 0 {
		fmt.Println()
	}
	if dryRun {
		ui.DryRun()
		return nil
	}
	printBackupDone(created, failed, "agents of ", start)
	return errors.Join(errs...)
}

// restoreAgentBackup restores agent target directories from backup.
func restoreAgentBackup(mode runMode, cwd, targetName string, o restoreOptions) error {
	if targetName == "" {
		return fmt.Errorf("usage: skillshare restore <agents|--all> <target> [--from <timestamp>] [--force] [--yes] [--dry-run]")
	}

	var backupDir string
	var targets []agentTarget
	var err error
	var globalTargets map[string]config.TargetConfig
	if mode == modeProject {
		backupDir, targets, err = resolveProjectAgentBackupContext(cwd, &targetName)
	} else {
		cfg, loadErr := config.Load()
		if loadErr != nil {
			return loadErr
		}
		targetName = config.ResolveTargetKey(cfg.Targets, targetName)
		globalTargets = cfg.Targets
		backupDir, targets, err = resolveGlobalAgentBackupContextFromCfg(cfg)
	}
	if err != nil {
		return err
	}

	var agentPath string
	for _, at := range targets {
		if at.name == targetName {
			agentPath = at.agentPath
			break
		}
	}
	if agentPath == "" {
		return fmt.Errorf("target '%s' has no agent path configured", targetName)
	}
	entry := backup.AgentsEntry(targetName)
	ownName := mode == modeProject || !backupNameShared(entry, globalTargets)
	return restoreEntry(backupDir, entry, agentPath, ownName, o)
}

// agentTarget holds resolved name + agent path for backup/restore.
type agentTarget struct {
	name      string
	agentPath string
	source    string // links into it are left out of a backup
}

// resolveAgentBackupContext returns the backup directory and agent-capable targets
// for the given mode.
func resolveAgentBackupContext(mode runMode, cwd string, targetName *string) (string, []agentTarget, error) {
	if mode == modeProject {
		return resolveProjectAgentBackupContext(cwd, targetName)
	}

	cfg, err := config.Load()
	if err != nil {
		return "", nil, err
	}
	*targetName = config.ResolveTargetKey(cfg.Targets, *targetName)
	if _, ok := cfg.Targets[*targetName]; *targetName != "" && !ok {
		return "", nil, fmt.Errorf("target '%s' not found", *targetName)
	}
	return resolveGlobalAgentBackupContextFromCfg(cfg)
}

// resolveGlobalAgentBackupContextFromCfg reuses the already-loaded config.
func resolveGlobalAgentBackupContextFromCfg(cfg *config.Config) (string, []agentTarget, error) {
	builtinAgents := config.DefaultAgentTargets()
	var targets []agentTarget
	for name := range cfg.Targets {
		agentPath := resolveAgentTargetPath(cfg.Targets[name], builtinAgents, name)
		if agentPath != "" {
			targets = append(targets, agentTarget{name: name, agentPath: sync.ResolveTargetRoot(agentPath, cfg.EffectiveAgentsSource()), source: cfg.EffectiveAgentsSource()})
		}
	}

	return backup.BackupDir(), targets, nil
}

func resolveProjectAgentBackupContext(cwd string, targetName *string) (string, []agentTarget, error) {
	projCfg, err := config.LoadProject(cwd)
	if err != nil {
		return "", nil, fmt.Errorf("cannot load project config: %w", err)
	}

	*targetName = projCfg.ResolveTargetKey(*targetName)
	if *targetName != "" && !slices.ContainsFunc(projCfg.Targets, func(entry config.ProjectTargetEntry) bool {
		return entry.Name == *targetName
	}) {
		return "", nil, fmt.Errorf("target '%s' not found", *targetName)
	}

	builtinAgents := config.ProjectAgentTargets()
	var targets []agentTarget
	for _, entry := range projCfg.Targets {
		agentPath := resolveProjectAgentTargetPath(entry, builtinAgents, cwd)
		if agentPath != "" {
			targets = append(targets, agentTarget{name: entry.Name, agentPath: sync.ResolveTargetRoot(agentPath, projCfg.EffectiveAgentsSource(cwd)), source: projCfg.EffectiveAgentsSource(cwd)})
		}
	}

	backupDir := backup.ProjectBackupDir(cwd)
	return backupDir, targets, nil
}
