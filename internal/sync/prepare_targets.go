package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/resource"
)

// DiscoverTargetAgents preserves agent discovery's empty-source/prune behavior.
// all also holds .agentignore'd agents, including those in ignored folders as
// the skills ignore stats do, so NewIgnoreReport needs no second scan.
func DiscoverTargetAgents(source string) (active, all []resource.DiscoveredResource, available bool) {
	if info, err := os.Stat(source); err == nil && info.IsDir() {
		all, _ = (resource.AgentKind{}).DiscoverAll(source)
		if all == nil {
			// NewIgnoreReport treats nil as a rescan request; preserve an empty snapshot.
			all = []resource.DiscoveredResource{}
		}
		return resource.ActiveAgents(all), all, true
	}
	return nil, nil, false
}

// BackupTargetsOptions describes the adapter's backup location and policy.
type BackupTargetsOptions struct {
	Dir                 string
	Retention           backup.CleanupConfig
	ProjectMode         bool
	ProjectRoot         string
	BuiltinAgentTargets map[string]config.TargetConfig
	// Sources tell a symlink-mode link from another tool's link (see ResolveTargetRoot).
	SkillsSource string
	AgentsSource string
}

// BackupFailures holds, by target name, why a folder has no snapshot from
// before a sync. A forced sync leaves such a folder alone.
type BackupFailures struct {
	Skills, Agents map[string]error
}

// errNoBackup is why a forced sync skips a target: force replaces local files,
// and err left no copy of them.
func errNoBackup(err error) error {
	return fmt.Errorf("nothing was changed, because the backup failed and force replaces local files; fix this or sync without force: %w", err)
}

// BackupTargets snapshots folders before execution. A failure is a warning, and
// is also returned for the sync that follows.
func BackupTargets(targets map[string]config.TargetConfig, skills, agents bool, opts BackupTargetsOptions) ([]string, BackupFailures) {
	return backupTargetsAt(time.Now(), targets, skills, agents, opts)
}

// backupTargetsAt puts every folder in the snapshot of one time. Retention
// always keeps the newest snapshot, so it cannot remove part of this run's.
func backupTargetsAt(at time.Time, targets map[string]config.TargetConfig, skills, agents bool, opts BackupTargetsOptions) ([]string, BackupFailures) {
	var warnings []string
	failed := BackupFailures{Skills: map[string]error{}, Agents: map[string]error{}}
	dir := opts.Dir
	if opts.ProjectMode {
		skills = false
	}
	snapshot := func(kind backup.Kind, failures map[string]error, name, entry, path, source string) {
		if _, err := backup.CreateInDirAt(dir, entry, path, source, at, kind); err != nil {
			failures[name] = err
			warnings = append(warnings, "backup failed for "+entry+": "+err.Error())
		}
	}
	builtinAgents := opts.BuiltinAgentTargets
	for name, target := range targets {
		if skills && target.SkillsConfig().IsEnabled() {
			snapshot(backup.Skills, failed.Skills, name, name, ResolveTargetRoot(target.SkillsConfig().Path, opts.SkillsSource), opts.SkillsSource)
		}
		if p := ResolveAgentTargetPath(target, builtinAgents, name, opts.ProjectMode); agents && p != "" {
			snapshot(backup.Agents, failed.Agents, name, name+backup.AgentsEntrySuffix, ResolveTargetRoot(resolveTargetPath(opts.ProjectRoot, p), opts.AgentsSource), opts.AgentsSource)
		}
	}
	if _, err := backup.CleanupInDir(dir, opts.Retention); err != nil {
		warnings = append(warnings, "backup cleanup failed: "+err.Error())
	}
	return warnings, failed
}

func resolveTargetPath(root, path string) string {
	path = config.ExpandPath(path)
	if root != "" && !filepath.IsAbs(path) {
		return filepath.Join(root, filepath.FromSlash(path))
	}
	return path
}

// ResolveAgentTargetPath resolves explicit, builtin and tool-default agent paths.
func ResolveAgentTargetPath(target config.TargetConfig, builtinAgents map[string]config.TargetConfig, name string, projectMode bool) string {
	if ac := target.AgentsConfig(); ac.Path != "" {
		return config.ExpandPath(ac.Path)
	}
	if builtin, ok := builtinAgents[name]; ok {
		return config.ExpandPath(builtin.Path)
	}
	if projectMode {
		if builtin, ok := config.LookupProjectAgentTarget(name); ok {
			return config.ExpandPath(builtin.Path)
		}
	} else if builtin, ok := config.LookupGlobalAgentTarget(name); ok {
		return config.ExpandPath(builtin.Path)
	}
	return ""
}
