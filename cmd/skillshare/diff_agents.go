package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// diffProjectAgents computes agent diffs for project mode.
func diffProjectAgents(root, targetName string, opts diffRenderOpts, start time.Time) error {
	rt, err := loadProjectRuntime(root)
	if err != nil {
		return err
	}

	targetName = rt.config.ResolveTargetKey(targetName)
	agentsSource := rt.agentsSourcePath
	agents, _ := resource.AgentKind{}.Discover(agentsSource)

	builtinAgents := config.ProjectAgentTargets()
	var results []targetDiffResult

	for _, entry := range rt.config.Targets {
		if targetName != "" && entry.Name != targetName {
			continue
		}
		agentPath := resolveProjectAgentTargetPath(entry, builtinAgents, root)
		if agentPath == "" {
			continue
		}

		r := computeAgentDiff(entry.Name, agentPath, agentsSource, projectExtensionsDir(root), entry.AgentsConfig(), agents)
		results = append(results, r)
	}

	if opts.jsonOutput {
		return diffOutputJSON(results, nil, start, opts.scopeFlag)
	}

	if len(results) == 0 {
		ui.Done(ui.MarkNone, "No targets take agents", 0)
		return nil
	}

	renderGroupedDiffs(results, nil, opts)
	return nil
}

// diffGlobalAgents computes agent diffs for global mode.
func diffGlobalAgents(cfg *config.Config, targetName string, opts diffRenderOpts, start time.Time) error {
	agentsSource := cfg.EffectiveAgentsSource()
	agents, _ := resource.AgentKind{}.Discover(agentsSource)

	extensionsDir := globalExtensionsDir()
	builtinAgents := config.DefaultAgentTargets()
	var results []targetDiffResult

	for name := range cfg.Targets {
		if targetName != "" && name != targetName {
			continue
		}
		tc := cfg.Targets[name]
		agentPath := resolveAgentTargetPath(tc, builtinAgents, name)
		if agentPath == "" {
			continue
		}

		r := computeAgentDiff(name, agentPath, agentsSource, extensionsDir, tc.AgentsConfig(), agents)
		results = append(results, r)
	}

	if opts.jsonOutput {
		return diffOutputJSON(results, nil, start, opts.scopeFlag)
	}

	if len(results) == 0 {
		ui.Done(ui.MarkNone, "No targets take agents", 0)
		return nil
	}

	renderGroupedDiffs(results, nil, opts)
	return nil
}

// mergeAgentDiffsGlobal computes agent diffs for all targets and merges them
// into existing skill diff results. Targets with agent diffs get their items
// appended; targets without a skill result get a new entry.
func mergeAgentDiffsGlobal(cfg *config.Config, results []targetDiffResult, targetName string) []targetDiffResult {
	agentsSource := cfg.EffectiveAgentsSource()
	agents, _ := resource.AgentKind{}.Discover(agentsSource)

	extensionsDir := globalExtensionsDir()
	builtinAgents := config.DefaultAgentTargets()
	var agentResults []targetDiffResult
	for name := range cfg.Targets {
		if targetName != "" && name != targetName {
			continue
		}
		tc := cfg.Targets[name]
		agentPath := resolveAgentTargetPath(tc, builtinAgents, name)
		if agentPath == "" {
			continue
		}
		agentResults = append(agentResults, computeAgentDiff(name, agentPath, agentsSource, extensionsDir, tc.AgentsConfig(), agents))
	}

	return mergeAgentResults(results, agentResults)
}

// mergeAgentDiffsProject computes agent diffs for project targets and merges
// them into existing skill diff results.
func mergeAgentDiffsProject(root string, results []targetDiffResult, targetName string) []targetDiffResult {
	if !projectConfigExists(root) {
		return results
	}
	rt, err := loadProjectRuntime(root)
	if err != nil {
		return results
	}

	return mergeAgentResults(results, projectAgentDiffs(rt, targetName))
}

func projectAgentDiffs(rt *projectRuntime, targetName string) []targetDiffResult {
	root := rt.root
	agentsSource := rt.agentsSourcePath
	agents, _ := resource.AgentKind{}.Discover(agentsSource)

	builtinAgents := config.ProjectAgentTargets()
	var agentResults []targetDiffResult
	for _, entry := range rt.config.Targets {
		if targetName != "" && entry.Name != targetName {
			continue
		}
		agentPath := resolveProjectAgentTargetPath(entry, builtinAgents, root)
		if agentPath == "" {
			continue
		}
		agentResults = append(agentResults, computeAgentDiff(entry.Name, agentPath, agentsSource, projectExtensionsDir(root), entry.AgentsConfig(), agents))
	}

	return agentResults
}

// mergeAgentResults merges agent diff results into skill results by target name.
func mergeAgentResults(skillResults, agentResults []targetDiffResult) []targetDiffResult {
	if len(agentResults) == 0 {
		return skillResults
	}

	idx := make(map[string]int, len(skillResults))
	for i, r := range skillResults {
		idx[r.name] = i
	}

	for _, ar := range agentResults {
		if len(ar.items) == 0 {
			continue
		}
		if i, ok := idx[ar.name]; ok {
			skillResults[i].items = append(skillResults[i].items, ar.items...)
			skillResults[i].syncCount += ar.syncCount
			skillResults[i].localCount += ar.localCount
			if !ar.synced {
				skillResults[i].synced = false
			}
		} else {
			skillResults = append(skillResults, ar)
		}
	}
	return skillResults
}

// computeAgentDiff compares the agents a target would receive against its
// directory. Like sync, it applies the target's include/exclude and the
// agents' frontmatter targets first, and a target with an extension compares
// the converted outputs recorded in its manifest. sourceDir is the agents
// source, which decides whether sync would prune an orphan link.
func computeAgentDiff(targetName, targetDir, sourceDir, extensionsDir string, ac config.ResourceTargetConfig, agents []resource.DiscoveredResource) targetDiffResult {
	r := targetDiffResult{
		name:   targetName,
		mode:   sync.EffectiveAgentMode(ac.Mode),
		synced: true,
	}
	if err := sync.CheckAgentsSource(sourceDir); err != nil {
		r.items = []copyDiffEntry{{action: "skip", name: "(agents source)", kind: "agent", reason: err.Error()}}
		r.synced = false
		return r
	}

	if ac.Extension == "" && sync.EffectiveMode(ac.Mode) == "symlink" {
		if warning := sync.AgentFolderWarning(sourceDir, targetName, ac); warning != "" {
			r.items = []copyDiffEntry{{action: "skip", name: "(entire directory)", kind: "agent", reason: warning}}
			return r
		}
		if reason := sync.AgentsFolderChange(targetDir, sourceDir); reason != "" {
			r.items = []copyDiffEntry{{action: "modify", name: "(entire directory)", kind: "agent", reason: reason, isSync: true}}
			r.syncCount, r.synced = 1, false
			return r
		}
		if sync.AgentsFolderLinked(targetDir, sourceDir) {
			return r
		}
	}

	allAgents := agents
	agents, err := expectedAgentsForTarget(ac, targetName, agents)
	if err != nil {
		agents, _ = sync.SelectTargetAgents(resource.ActiveAgents(agents), targetName, ac) // invalid include/exclude: sync reports it
	}

	if conflicts := sync.AgentTargetCollisions(agents, ac, extensionsDir); len(conflicts) > 0 {
		for _, c := range conflicts {
			r.items = append(r.items, copyDiffEntry{action: "skip", name: c.FlatName, kind: "agent", reason: c.Error()})
		}
		r.synced = false
		return r
	}
	if sync.LeftSymlinkMode(ac.Mode, targetDir, sourceDir) {
		r.items = []copyDiffEntry{{action: "modify", name: "(entire directory)", kind: "agent", reason: sync.FolderLinkReason, isSync: true}}
		r.syncCount, r.synced = 1, false
		return r
	}

	kept := sync.AgentsToKeep(agents, allAgents)
	empty := sync.NewEmptyAgentSources(targetDir, sourceDir)
	if ac.Extension != "" {
		spec, err := sync.ResolveExtensionSpec(ac.Extension, extensionsDir)
		// Without an agents folder, sync leaves the target alone and does not fail.
		if err != nil && dirExists(sourceDir) {
			r.synced = false
			r.items = []copyDiffEntry{{action: "skip", name: "(agent extension)", kind: "agent", reason: "extension unavailable: " + err.Error()}}
			return r
		}
		synced, orphans := sync.AgentExtensionDiff(targetDir, sourceDir, spec, kept)
		for i, a := range agents {
			if synced[i] {
				continue
			}
			if name := sync.ApplyOutputExt(a.FlatName, spec.OutputExt); sync.FolderBlocksAgent(filepath.Join(targetDir, name)) {
				r.items = append(r.items, copyDiffEntry{action: "skip", name: name, source: a.FlatName, kind: "agent", reason: sync.FolderBlocksReason})
				continue
			}
			r.items = append(r.items, copyDiffEntry{
				action:        "add",
				name:          sync.ApplyOutputExt(a.FlatName, spec.OutputExt),
				source:        a.FlatName,
				convertedFrom: a.AbsPath,
				kind:          "agent",
				reason:        "output missing or outdated",
				isSync:        true,
			})
			r.syncCount++
		}
		for _, name := range orphans {
			if empty.Keeps(name) {
				continue
			}
			r.items = append(r.items, copyDiffEntry{
				action: "remove",
				name:   name,
				kind:   "agent",
				reason: "orphan output",
				isSync: true,
			})
			r.syncCount++
		}
		r.synced = len(r.items) == 0
		r.addEmptySources(empty, "agent")
		return r
	}

	// Build map of expected agents
	expected := make(map[string]resource.DiscoveredResource, len(agents))
	for _, a := range agents {
		expected[a.FlatName] = a
	}

	// Check what exists in target (store type for symlink detection)
	existing := make(map[string]os.FileMode) // key=filename, value=type bits
	if entries, err := os.ReadDir(targetDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				continue
			}
			existing[sync.AgentNameOf(targetDir, e.Name(), agents)] = e.Type()
		}
	}

	// Copy mode, or merge where file links are unavailable, writes copies.
	copies := sync.EffectiveAgentMode(ac.Mode) == "copy"
	copyAction := sync.AgentCopyActions(ac.Mode, targetDir, agents)

	blocked := false // by a folder that no sync replaces
	// Missing in target (need sync)
	for flatName, agent := range expected {
		targetPath := filepath.Join(targetDir, flatName)
		fileType, ok := existing[flatName]
		if sync.FolderBlocksAgent(targetPath) {
			r.items = append(r.items, copyDiffEntry{action: "skip", name: flatName, kind: "agent", reason: sync.FolderBlocksReason})
			blocked = true
			continue
		}
		// What is there but not listed is an empty folder, which needs --force.
		if _, err := os.Lstat(targetPath); !ok && err != nil {
			r.items = append(r.items, copyDiffEntry{
				action: "add",
				name:   flatName,
				kind:   "agent",
				reason: "not in target",
				isSync: true,
				srcDir: agent.AbsPath,
				dstDir: targetPath,
			})
			r.synced = false
			r.syncCount++
			continue
		}

		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
			if sync.KeepsAgentLink(targetPath, sourceDir, agent) {
				r.items = append(r.items, copyDiffEntry{action: "modify", name: flatName, kind: "agent", reason: sync.ForeignAgentLinkReason, isSync: true, srcDir: agent.AbsPath, dstDir: targetPath})
				r.synced = false
				r.syncCount++
				continue
			}
			if copies {
				// Sync replaces the link with a full copy.
				r.items = append(r.items, copyDiffEntry{action: "modify", name: flatName, kind: "agent", reason: "content changed", isSync: true, srcDir: agent.AbsPath, dstDir: targetPath})
				r.synced = false
				r.syncCount++
				continue
			}
			if _, err := utils.ResolveLinkTarget(targetPath); err != nil {
				r.items = append(r.items, copyDiffEntry{
					action: "modify",
					name:   flatName,
					kind:   "agent",
					reason: "link target unreadable",
					isSync: true,
					srcDir: agent.AbsPath,
					dstDir: targetPath,
				})
				r.synced = false
				r.syncCount++
				continue
			}
			if !sync.IsSymlinkToSource(targetPath, agent.AbsPath) {
				r.items = append(r.items, copyDiffEntry{
					action: "modify",
					name:   flatName,
					kind:   "agent",
					reason: "symlink points elsewhere",
					isSync: true,
					srcDir: agent.AbsPath,
					dstDir: targetPath,
				})
				r.synced = false
				r.syncCount++
			}
			continue
		}

		reason := sync.LocalAgentReason
		switch copyAction(agent) {
		case "":
			continue
		case "update":
			reason = "content changed"
		case "relink":
			reason = sync.CopyToLinkReason
		}
		r.items = append(r.items, copyDiffEntry{
			action: "modify",
			name:   flatName,
			kind:   "agent",
			reason: reason,
			isSync: true,
			srcDir: agent.AbsPath,
			dstDir: targetPath,
		})
		r.synced = false
		r.syncCount++
	}

	// Extra in target (orphans)
	for _, a := range kept[len(agents):] {
		expected[a.FlatName] = a
	}
	pruned := sync.PrunedAgentCopies(ac.Mode, targetDir, kept)
	disabled := sync.DisabledAgentCheck(sourceDir)
	manifest, _ := sync.ReadManifest(targetDir)
	for name, fileType := range existing {
		if _, ok := expected[name]; !ok {
			targetPath := filepath.Join(targetDir, name)
			if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
				// Sync keeps a link it would not prune, so it is not a change.
				if !sync.PrunesAgentLink(ac.Mode, targetPath, sourceDir) || empty.Keeps(name) {
					continue
				}
				r.items = append(r.items, copyDiffEntry{
					action: "remove",
					name:   name,
					kind:   "agent",
					reason: "orphan symlink",
					isSync: true,
					dstDir: targetPath,
				})
				r.synced = false
				r.syncCount++
			} else if pruned[name] {
				if empty.Keeps(name) {
					continue
				}
				r.items = append(r.items, copyDiffEntry{action: "remove", name: name, kind: "agent", reason: "orphan copy", isSync: true, dstDir: targetPath})
				r.synced = false
				r.syncCount++
			} else if !disabled(name) && (manifest == nil || manifest.SourceDirs[name] == "") {
				r.items = append(r.items, copyDiffEntry{
					action: "local",
					name:   name,
					kind:   "agent",
					reason: "local file",
					dstDir: targetPath,
				})
				r.localCount++
			}
		}
	}

	// Outputs of an extension since cleared are copies too, though not .md.
	for _, name := range slices.Sorted(maps.Keys(pruned)) {
		if _, ok := existing[name]; !ok && !empty.Keeps(name) {
			r.items = append(r.items, copyDiffEntry{action: "remove", name: name, kind: "agent", reason: "orphan copy", isSync: true, dstDir: filepath.Join(targetDir, name)})
			r.syncCount++
		}
	}

	r.synced = r.syncCount == 0 && r.localCount == 0 && !blocked
	r.addEmptySources(empty, "agent")
	return r
}
