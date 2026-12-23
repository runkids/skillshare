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
	backupDir, targets, err := resolveAgentBackupContext(mode, cwd, targetName)
	if err != nil {
		return err
	}
	return createAgentBackups(backupDir, targets, targetName, dryRun, time.Now())
}

func createAgentBackups(backupDir string, targets []agentTarget, targetName string, dryRun bool, snapshotTime time.Time) error {
	start := time.Now()
	var names []string
	for _, at := range targets {
		if targetName == "" || at.name == targetName {
			names = append(names, at.name+"-agents")
		}
	}
	width := ui.RowWidth(names...)

	var errs []error
	created, failed := 0, 0
	for _, at := range targets {
		if targetName != "" && at.name != targetName {
			continue
		}

		entryName := at.name + "-agents"

		if dryRun {
			if err := previewBackup(backupDir, entryName, at.agentPath, width); err != nil {
				ui.Row(ui.MarkWarn, entryName, fmt.Sprintf("could not inspect: %v", err), width)
			}
			continue
		}

		backupPath, backupErr := backup.CreateInDirAt(backupDir, entryName, at.agentPath, at.source, snapshotTime)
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
func restoreAgentBackup(mode runMode, cwd, targetName, fromTimestamp string, force, dryRun bool, allCfg *config.Config) error {
	if targetName == "" {
		return fmt.Errorf("usage: skillshare restore <agents|--all> <target> [--from <timestamp>] [--force] [--dry-run]")
	}

	var backupDir string
	var targets []agentTarget
	var err error
	cfg := allCfg
	if mode == modeProject {
		backupDir, targets, err = resolveProjectAgentBackupContext(cwd, "")
	} else {
		if cfg == nil {
			cfg, err = config.Load()
			if err != nil {
				return err
			}
		}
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
	if agentPath != "" && cfg != nil {
		if err := checkAgentBackupName(cfg, targetName); err != nil {
			return err
		}
	}

	entryName := targetName + "-agents"
	if allCfg != nil {
		available := false
		if agentPath != "" {
			backups, err := backup.FindBackupsForTargetInDir(backupDir, entryName)
			if err != nil {
				return err
			}
			for _, snapshot := range backups {
				if fromTimestamp == "" || snapshot.Timestamp == fromTimestamp {
					available = true
					break
				}
			}
		}
		if !available {
			ui.Done(ui.MarkNone, fmt.Sprintf("Agents for %s: nothing to restore", targetName), 0)
			return nil
		}
	}
	if agentPath == "" {
		return fmt.Errorf("target '%s' has no agent path configured", targetName)
	}

	opts := backup.RestoreOptions{Force: force}
	if dryRun {
		return previewRestoreInDir(backupDir, entryName, agentPath, fromTimestamp, opts)
	}
	if fromTimestamp != "" {
		return restoreFromTimestampInDir(backupDir, entryName, agentPath, fromTimestamp, opts)
	}
	return restoreFromLatestInDir(backupDir, entryName, agentPath, opts)
}

// agentTarget holds resolved name + agent path for backup/restore.
type agentTarget struct {
	name      string
	agentPath string
	source    string // links into it are left out of a backup
}

// resolveAgentBackupContext returns the backup directory and agent-capable targets
// for the given mode.
func resolveAgentBackupContext(mode runMode, cwd, targetName string) (string, []agentTarget, error) {
	if mode == modeProject {
		return resolveProjectAgentBackupContext(cwd, targetName)
	}
	return resolveGlobalAgentBackupContext(targetName)
}

func resolveGlobalAgentBackupContext(targetName string) (string, []agentTarget, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", nil, err
	}
	if _, ok := cfg.Targets[targetName]; targetName != "" && !ok {
		return "", nil, fmt.Errorf("target '%s' not found", targetName)
	}
	return resolveGlobalAgentBackupContextFromCfg(cfg)
}

// resolveGlobalAgentBackupContextFromCfg is like resolveGlobalAgentBackupContext
// but accepts an already-loaded config to avoid redundant config.Load() calls.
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

func resolveProjectAgentBackupContext(cwd, targetName string) (string, []agentTarget, error) {
	projCfg, err := config.LoadProject(cwd)
	if err != nil {
		return "", nil, fmt.Errorf("cannot load project config: %w", err)
	}

	if targetName != "" && !slices.ContainsFunc(projCfg.Targets, func(entry config.ProjectTargetEntry) bool {
		return entry.Name == targetName
	}) {
		return "", nil, fmt.Errorf("target '%s' not found", targetName)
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
