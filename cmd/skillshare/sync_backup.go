package main

import (
	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/sync"
)

// backupBeforeSyncJSON is backupTargetsBeforeSync for --json runs: it takes the
// same snapshots, and returns what went wrong for the output's warnings instead
// of printing it, with the failures for the sync itself.
func backupBeforeSyncJSON(cfg *config.Config, skills, agents bool) ([]string, sync.BackupFailures) {
	// Without an agents folder no agent is synced, so there is nothing to protect.
	if !skills && (!agents || !dirExists(cfg.EffectiveAgentsSource())) {
		return nil, sync.BackupFailures{}
	}
	return sync.BackupTargets(cfg.Targets, skills, agents, sync.BackupTargetsOptions{
		Dir:                 backup.BackupDir(),
		Retention:           backup.RetentionConfig(cfg),
		BuiltinAgentTargets: config.DefaultAgentTargets(),
		SkillsSource:        cfg.EffectiveSkillsSource(),
		AgentsSource:        cfg.EffectiveAgentsSource(),
	})
}

// backupProjectAgentsJSON does the same for a project, where only agent folders
// are backed up. Targets in skip are left out, as the sync leaves them out.
func backupProjectAgentsJSON(projectRoot string, skip map[string]error) ([]string, sync.BackupFailures) {
	projCfg, err := config.LoadProject(projectRoot)
	if err != nil {
		return nil, sync.BackupFailures{} // the agent sync reports it
	}
	agentsSource := projCfg.EffectiveAgentsSource(projectRoot)
	if !dirExists(agentsSource) {
		return nil, sync.BackupFailures{}
	}
	builtinAgents := config.ProjectAgentTargets()
	targets := make(map[string]config.TargetConfig, len(projCfg.Targets))
	for _, entry := range projCfg.Targets {
		path := resolveProjectAgentTargetPath(entry, builtinAgents, projectRoot)
		if path == "" || skip[entry.Name] != nil {
			continue
		}
		targets[entry.Name] = config.TargetConfig{Agents: &config.ResourceTargetConfig{Path: path}}
	}
	return sync.BackupTargets(targets, false, true, sync.BackupTargetsOptions{
		Dir:          backup.ProjectBackupDir(projectRoot),
		Retention:    backup.DefaultCleanupConfig(),
		ProjectMode:  true,
		ProjectRoot:  projectRoot,
		AgentsSource: agentsSource,
	})
}
