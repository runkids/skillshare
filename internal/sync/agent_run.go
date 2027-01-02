package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// AgentTarget is one target an agent sync run visits.
type AgentTarget struct {
	Name   string
	Path   string // resolved agents path; "" when the target has none
	Config config.ResourceTargetConfig
	// BackupErr is as in SkillTarget.
	BackupErr error
}

// AgentRunOptions holds what differs between agent sync callers.
type AgentRunOptions struct {
	Source      string // agents source directory
	ProjectRoot string // passed to SyncAgents; "" in global mode
	DryRun      bool
	Force       bool
	// ResolveExtension turns a target's extension value into a transform
	// spec. A nil spec links or copies agents instead of transforming them.
	ResolveExtension func(ext string) (*ExtensionSpec, error)
}

// AgentTargetResult is the outcome of an agent sync for one target.
type AgentTargetResult struct {
	Name string
	Path string // "" when the target has no agents path and was not synced
	// Mode is the configured mode (merge when unset), after the file-link
	// fallback for syncs that do not transform.
	Mode     string
	Linked   []string
	Updated  []string
	Skipped  []string
	Pruned   []string
	Synced   bool  // sync or transform returned results, possibly partial
	PruneErr error // also reported in Warnings; the sync itself stands
	Warnings []string
	Err      error // invalid filter or extension; nothing was synced
	SyncErr  error // sync or transform failure
}

// PrunesAgentLink reports whether an agent sync in mode removes the orphan link
// at path. After switching to copy, remove only links into the agent
// source. A broken link elsewhere is not evidence of a previous merge.
func PrunesAgentLink(mode, path, sourceDir string) bool {
	if mode == "copy" {
		// Only a link with the original merge output name is ours. Cleaning
		// a path through a symlink followed by ".." can change its destination.
		dest, err := os.Readlink(path)
		if err != nil || filepath.Clean(dest) != dest || sourceDir == "" {
			return false
		}
		abs, err := utils.ResolveLinkTarget(path)
		if err != nil {
			return false
		}
		root, err := filepath.Abs(sourceDir)
		if err != nil {
			return false
		}
		for _, dir := range []string{root, utils.ResolveSymlink(root)} {
			rel, err := filepath.Rel(dir, abs)
			if err == nil && filepath.IsLocal(rel) && utils.PathsEqual(resource.AgentFlatName(filepath.ToSlash(rel)), filepath.Base(path)) {
				return true
			}
		}
		return false
	}
	return EffectiveMode(mode) == "merge" && PrunableLink(path, sourceDir)
}

// AgentExtensionDiff includes stale merge links when switching to a converter.
func AgentExtensionDiff(targetDir, sourceDir string, spec *ExtensionSpec, agents []resource.DiscoveredResource) ([]bool, []string) {
	synced, orphans := ExtensionOutputStatus(targetDir, spec, agents)
	if spec != nil && !utils.SameDir(targetDir, sourceDir) {
		kept := agentsKeepingLinks(targetDir, agents, spec.OutputExt, nil)
		links, _ := pruneAgentSymlinks(targetDir, sourceDir, "copy", kept, nil, true)
		orphans = append(orphans, links...)
		slices.Sort(orphans)
	}
	return synced, orphans
}

// A renamed output supersedes its merge link only after successful conversion.
// Diff has no result, so predict the same outputs as dry-run without running code.
func agentsKeepingLinks(targetDir string, agents []resource.DiscoveredResource, outputExt string, result *AgentSyncResult) []resource.DiscoveredResource {
	if outputExt == "" {
		return agents
	}
	converted := make(map[string]bool)
	if result != nil {
		for _, name := range result.Linked {
			converted[name] = true
		}
		for _, name := range result.Updated {
			converted[name] = true
		}
	}
	var kept []resource.DiscoveredResource
	for _, a := range agents {
		name := ApplyOutputExt(a.FlatName, outputExt)
		if result == nil {
			path := filepath.Join(targetDir, name)
			converted[name] = !HoldsSource(path, a.AbsPath) && !FolderBlocksAgent(path)
		}
		if holdTarget(a.Targets) || utils.PathsEqual(name, a.FlatName) || !converted[name] {
			kept = append(kept, a)
		}
	}
	return kept
}

// PrunedAgentCopies is the set of files an agent sync in mode prunes from
// targetDir as copies it made of agents no longer synced there: copy mode's
// copies, and merge's where file links were unavailable. Edited copies stay. It
// includes the copies that sync keeps for an empty source folder.
func PrunedAgentCopies(mode, targetDir string, agents []resource.DiscoveredResource) map[string]bool {
	if m := EffectiveMode(mode); m != "copy" && m != "merge" {
		return nil
	}
	// A dry run removes nothing, so it has no removal error to report.
	removed, _ := PruneOrphanAgentCopies(targetDir, agents, "", nil, true)
	set := make(map[string]bool, len(removed))
	for _, name := range removed {
		set[name] = true
	}
	return set
}

// AgentsToKeep adds entries with unreadable restrictions to the prune set
// only. They must not be written to a target while their scope is unknown.
func AgentsToKeep(selected, all []resource.DiscoveredResource) []resource.DiscoveredResource {
	kept := selected[:len(selected):len(selected)]
	for _, a := range all {
		if !a.Disabled && holdTarget(a.Targets) {
			kept = append(kept, a)
		}
	}
	return kept
}

// AgentTargetCollisions checks the selected agents after target filtering.
// Whole-directory links preserve nested paths instead of flattening them.
func AgentTargetCollisions(agents []resource.DiscoveredResource, ac config.ResourceTargetConfig, extensionsDir string) []AgentCollision {
	if len(agents) < 2 || ac.Mode == "symlink" && ac.Extension == "" {
		return nil
	}
	// A missing converter is diagnosed by sync. Diff can still detect
	// duplicate names that collide even without changing the suffix.
	spec, _ := ResolveExtensionSpec(ac.Extension, extensionsDir)
	if spec != nil {
		return CheckAgentCollisions(agents, spec.OutputExt)
	}
	return CheckAgentCollisions(agents, "")
}

// RunAgentSync filters agents for each target, syncs or transforms them into
// the target's agents path, and prunes orphans left by earlier syncs.
func RunAgentSync(targets []AgentTarget, agents []resource.DiscoveredResource, opts AgentRunOptions) []AgentTargetResult {
	results := make([]AgentTargetResult, 0, len(targets))
	for _, t := range targets {
		results = append(results, runAgentTarget(t, agents, opts))
	}
	return results
}

// CheckAgentsSource refuses a file in place of the agents folder. It would look
// like a folder without agents, and prune would clear the target.
func CheckAgentsSource(source string) error {
	if info, err := os.Stat(source); err == nil && !info.IsDir() {
		return fmt.Errorf("agents source is not a directory: %s", source)
	}
	return nil
}

func runAgentTarget(t AgentTarget, agents []resource.DiscoveredResource, opts AgentRunOptions) AgentTargetResult {
	res := AgentTargetResult{Name: t.Name, Path: t.Path}
	if t.Path == "" {
		return res
	}
	// The dashboard stores the path as typed. With a trailing slash it means what
	// a link leads to, and a linked folder would look like the source itself.
	t.Path = filepath.Clean(t.Path)
	mode := t.Config.Mode
	if mode == "" {
		mode = "merge"
	}
	res.Mode = mode
	if opts.DryRun && opts.Force && t.BackupErr == nil {
		t.BackupErr = backup.CheckReadable(ResolveTargetRoot(t.Path, opts.Source))
	}
	if opts.Force && t.BackupErr != nil {
		res.Err = errNoBackup(t.BackupErr)
		return res
	}

	filtered, err := FilterAgents(agents, t.Config.Include, t.Config.Exclude)
	if err != nil {
		res.Err = fmt.Errorf("invalid agent filter: %w", err)
		return res
	}
	// Symlink mode links the whole folder, so its filters select nothing.
	if mode != "symlink" {
		for _, w := range AgentFilterWarnings(agents, t.Config.Include, t.Config.Exclude) {
			res.Warnings = append(res.Warnings, t.Name+": agents "+w)
		}
	}
	for _, a := range filtered {
		if warning := targetRestrictionWarning(a.Targets); warning != "" {
			res.Warnings = append(res.Warnings, t.Name+": "+a.RelPath+": "+warning)
		}
	}
	if warning := AgentFolderWarning(opts.Source, t.Name, t.Config); warning != "" {
		res.Warnings = append(res.Warnings, warning)
		return res
	}
	if res.Err = CheckAgentsSource(opts.Source); res.Err != nil {
		return res
	}
	filtered, warnings := SelectTargetAgents(filtered, t.Name, t.Config)
	res.Warnings = append(res.Warnings, warnings...)

	spec, err := opts.ResolveExtension(t.Config.Extension)
	if err != nil {
		res.Err = err
		return res
	}

	outputExt := ""
	if spec != nil {
		outputExt = spec.OutputExt
	}
	if mode != "symlink" || spec != nil {
		if conflicts := CheckAgentCollisions(filtered, outputExt); len(conflicts) != 0 {
			res.Err = conflicts[0]
			return res
		}
	}

	if res.SyncErr = checkSourceApart(t.Path, opts.Source, mode == "symlink"); res.SyncErr != nil {
		return res
	}

	var result *AgentSyncResult
	if spec != nil {
		result, res.SyncErr = SyncAgentsTransform(filtered, opts.Source, t.Path, mode, spec, opts.DryRun, opts.Force)
	} else {
		result, res.SyncErr = SyncAgents(filtered, opts.Source, t.Path, mode, opts.DryRun, opts.Force, opts.ProjectRoot)
		res.Mode = EffectiveAgentMode(mode)
		if res.Mode != mode {
			res.Warnings = append(res.Warnings, t.Name+": agents "+FileLinkFallbackWarning)
		}
	}
	// A transform returns partial results when only some agents failed;
	// the rest still count and orphans still get pruned.
	if result == nil {
		return res
	}
	res.Synced = true
	res.Linked, res.Updated, res.Skipped = result.Linked, result.Updated, result.Skipped
	if mode != "symlink" {
		// Callers say that --force replaces what was skipped, which it never does
		// with a folder.
		res.Skipped = slices.DeleteFunc(res.Skipped, func(name string) bool {
			blocked := FolderBlocksAgent(filepath.Join(t.Path, name))
			if blocked {
				res.Warnings = append(res.Warnings, t.Name+": "+name+": "+FolderBlocksReason)
			}
			return blocked
		})
	}

	// In a dry run a target that left symlink mode is still a link to the
	// source, and nothing in it is an orphan. Pruning the source is never right.
	if utils.SameDir(t.Path, opts.Source) {
		return res
	}

	// Prune without any agents too, so uninstall-all clears previously synced
	// target entries, matching skills. Its metadata stays in the source, so the
	// source is not an empty folder then.
	empty := NewEmptyAgentSources(t.Path, opts.Source)
	empty.force = opts.Force
	filtered = AgentsToKeep(filtered, agents)
	switch mode {
	case "copy":
		res.Pruned, res.PruneErr = PruneOrphanAgentCopies(t.Path, filtered, outputExt, empty, opts.DryRun)
		kept := agentsKeepingLinks(t.Path, filtered, outputExt, result)
		links, err := pruneAgentSymlinks(t.Path, opts.Source, mode, kept, empty, opts.DryRun)
		res.Pruned = append(res.Pruned, links...)
		res.PruneErr = errors.Join(res.PruneErr, err)
	case "merge":
		res.Pruned, res.PruneErr = PruneOrphanAgentLinks(t.Path, opts.Source, filtered, empty, opts.DryRun)
	}
	for _, w := range empty.Warnings() {
		res.Warnings = append(res.Warnings, t.Name+": "+w)
	}
	if res.PruneErr != nil {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%s: agents prune failed: %v", t.Name, res.PruneErr))
	}
	return res
}
