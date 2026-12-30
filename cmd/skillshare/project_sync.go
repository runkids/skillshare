package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projects"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// projectResult is a project operation and the sync it ran, if any.
type projectResult struct {
	projects.Result
	Sync *projectSyncRun
	// FilterChanges names each pattern the add/remove filter flags changed.
	FilterChanges []string
}

// projectSyncRun is one project's sync: its targets, then the extras it
// declares.
type projectSyncRun struct {
	ssync.ExecuteResult
	Extras []syncExtrasJSONEntry
	// NoAgentsFolder names the tools that get none of the project's agents
	// while another tool does; text output notes them, as sync agents does.
	NoAgentsFolder []string
}

// noProjectAgentsWarning warns when a project syncs agents but none of its
// tools has a project agents folder, so its agents go nowhere.
func noProjectAgentsWarning(entry config.ManagedProject) []string {
	if tools, none := entry.ToolsWithoutAgents(); none {
		return []string{noAgentsFolder(tools)}
	}
	return nil
}

// syncProject syncs the enabled skills and agents of the project declared
// under root in cfg, which may be an unsaved candidate, and the extras it
// declares. It prepares the run as `skillshare sync` does and executes it with
// the target engine the dashboard uses, so only this project's targets change.
// A nil result means nothing ran.
func syncProject(cfg *config.Config, root string, dryRun bool) (*projectSyncRun, error) {
	entry, ok := cfg.Projects[root]
	if !ok {
		return nil, fmt.Errorf("%w: %s", projects.ErrNotFound, root)
	}
	abs := config.ExpandPath(root)
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: %s", projects.ErrFolderNotFound, root)
	}
	skills := entry.Skills != nil && entry.Skills.IsEnabled()
	agents := entry.Agents != nil && entry.Agents.IsEnabled()
	var kinds []string
	if skills {
		kinds = append(kinds, "skill")
	}
	if agents {
		kinds = append(kinds, "agent")
	}
	name := entry.ProjectName(root)
	targets := map[string]config.TargetConfig{}
	for target, tc := range cfg.Targets {
		project, _, isProject := config.SplitProjectTarget(target)
		if isProject && project == name && tc.ProjectRoot() != "" && utils.PathsEqual(tc.ProjectRoot(), abs) {
			targets[target] = tc
		}
	}

	// A target with invalid settings fails alone, as in `skillshare sync`.
	warnings, invalid, err := config.ValidateConfigForSync(cfg)
	if err != nil {
		return nil, err
	}
	var failed []ssync.TargetFailure
	for _, target := range slices.Sorted(maps.Keys(targets)) {
		if err := invalid[target]; err != nil {
			delete(targets, target)
			msg := target + ": invalid config: " + err.Error()
			warnings = append(warnings, msg)
			failed = append(failed, ssync.TargetFailure{Target: target, Part: "config", Error: err.Error(), Message: msg})
		}
	}
	extras, extrasWarnings, extrasErr := syncProjectExtras(cfg, name, dryRun)
	warnings = append(warnings, extrasWarnings...)
	if len(kinds) == 0 {
		run := &projectSyncRun{Extras: extras}
		run.Warnings = append(warnings, gitExcludeWarnings(cfg, []string{root}, dryRun)...)
		return run, extrasErr
	}
	if !dryRun {
		// A project sync never forces, so a failed backup stays a warning.
		backupWarnings, _ := ssync.BackupTargets(targets, skills, agents, ssync.BackupTargetsOptions{Dir: backup.BackupDir(), Retention: backup.RetentionConfig(cfg), BuiltinAgentTargets: config.DefaultAgentTargets(), SkillsSource: cfg.EffectiveSkillsSource(), AgentsSource: cfg.EffectiveAgentsSource()})
		warnings = append(warnings, backupWarnings...)
	}

	discovery := ssync.TargetDiscovery{}
	if skills {
		if !dryRun {
			warnings = append(warnings, adoptMovedGlobalSkills(cfg)...)
		}
		walk := cfg.SkillsWalk()
		discovery.Skills, discovery.IgnoreStats, err = ssync.DiscoverSourceSkillsWithStatsAndContext(cfg.EffectiveSkillsSource(), walk)
		if err != nil {
			return nil, fmt.Errorf("failed to discover skills: %w", err)
		}
		discovery.SourceIncomplete = walk.Follow.Incomplete()
		warnings = append(warnings, ssync.SourceLinkWarnings(walk, discovery.SourceIncomplete)...)
		warnings = append(warnings, ssync.SharedNameWarnings(discovery.Skills, targets, cfg.Mode)...)
		if len(discovery.Skills) == 0 {
			warnings = append(warnings, ssync.NoSkillsWarning(cfg.EffectiveSkillsSource()))
		}
	}
	var noAgents []string
	if agents {
		discovery.Agents, discovery.AllAgents, discovery.AgentsAvailable = ssync.DiscoverTargetAgents(cfg.EffectiveAgentsSource())
		if tools, none := entry.ToolsWithoutAgents(); none {
			warnings = append(warnings, noAgentsFolder(tools))
		} else {
			noAgents = tools
		}
	}

	extensionsDir := filepath.Join(filepath.Dir(config.ReadOnlyConfigPath()), "extensions")
	executed, err := ssync.ExecuteTargets(context.Background(), cfg, targets, ssync.ExecuteOptions{
		Kinds: kinds, DryRun: dryRun, AgentsSource: cfg.EffectiveAgentsSource(), Discovery: discovery,
		BuiltinAgentTargets: config.DefaultAgentTargets(), DiagnosticsTargets: cfg.Targets,
		ResolveExtension: func(ext string) (*ssync.ExtensionSpec, error) { return resolveExtension(ext, extensionsDir) },
	})
	executed.Warnings = append(warnings, executed.Warnings...)
	executed.Warnings = append(executed.Warnings, gitExcludeWarnings(cfg, []string{root}, dryRun)...)
	executed.Failed = append(failed, executed.Failed...)
	return &projectSyncRun{ExecuteResult: executed, Extras: extras, NoAgentsFolder: noAgents}, errors.Join(err, extrasErr)
}

// syncProjectExtras syncs the extras declared in the project named name. It
// warns about each one whose source folder is missing.
func syncProjectExtras(cfg *config.Config, name string, dryRun bool) ([]syncExtrasJSONEntry, []string, error) {
	prefix := config.ProjectTargetName(name, "")
	var extras []config.ExtraConfig
	for _, extra := range cfg.EffectiveExtras() {
		if strings.HasPrefix(extra.Name, prefix) {
			extras = append(extras, extra)
		}
	}
	if len(extras) == 0 {
		return nil, nil, nil
	}
	source := func(e config.ExtraConfig) string {
		return config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
	}
	var warnings []string
	for _, extra := range extras {
		if _, err := os.Stat(source(extra)); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: source %s does not exist", extra.Name, source(extra)))
		}
	}
	entries, err := runExtrasSyncEntries(cfg.EffectiveExtras(), prefix, source, dryRun, false, "", nil)
	return entries, warnings, err
}

// adoptMovedGlobalSkills keeps the install record of a skill moved by hand;
// sync never prunes one. A failure is a warning.
func adoptMovedGlobalSkills(cfg *config.Config) []string {
	store, err := install.LoadMetadata(cfg.EffectiveSkillsSource())
	if err == nil {
		err = config.AdoptMovedGlobalSkills(cfg, store)
	}
	if err != nil {
		return []string{fmt.Sprintf("install metadata not updated: %v", err)}
	}
	return nil
}
