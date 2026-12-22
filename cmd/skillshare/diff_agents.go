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

		r := computeAgentDiff(entry.Name, agentPath, agentsSource, entry.AgentsConfig(), agents)
		results = append(results, r)
	}

	if opts.jsonOutput {
		return diffOutputJSON(results, start)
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

		r := computeAgentDiff(name, agentPath, agentsSource, tc.AgentsConfig(), agents)
		results = append(results, r)
	}

	if opts.jsonOutput {
		return diffOutputJSON(results, start)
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
		agentResults = append(agentResults, computeAgentDiff(name, agentPath, agentsSource, tc.AgentsConfig(), agents))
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
		agentResults = append(agentResults, computeAgentDiff(entry.Name, agentPath, agentsSource, entry.AgentsConfig(), agents))
	}

	return mergeAgentResults(results, agentResults)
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
		if i, ok := idx[ar.name]; ok {
			skillResults[i].agentMode = ar.mode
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
func computeAgentDiff(targetName, targetDir, sourceDir string, ac config.ResourceTargetConfig, agents []resource.DiscoveredResource) targetDiffResult {
	mode, _ := agentStatusLabel(ac)
	r := targetDiffResult{name: targetName, mode: mode, synced: true}

	if mode == "symlink" && ac.Extension == "" && dirExists(sourceDir) {
		root := sync.ClassifyTargetRoot(targetDir, sourceDir)
		r.synced = root == sync.TargetRootSourceLink
		if !r.synced {
			reason := "not in target"
			if root == sync.TargetRootPlain && pathExists(targetDir) {
				reason = "real folder (sync agents --force to replace)"
			}
			r.items = append(r.items, copyDiffEntry{
				action: "add", name: "(directory)", kind: "agent",
				reason: reason, isSync: true,
			})
			r.syncCount++
		}
		if root == sync.TargetRootPlain {
			locals, _ := sync.FindLocalAgents(targetDir, sourceDir)
			for _, local := range locals {
				r.items = append(r.items, copyDiffEntry{
					action: "local", name: local.Name, kind: "agent", reason: "local file",
				})
				r.localCount++
			}
		}
		return r
	}

	agents, err := expectedAgentsForTarget(ac, targetName, agents)
	if err != nil {
		agents = sync.FilterAgentsByTarget(resource.ActiveAgents(agents), targetName) // invalid include/exclude: sync reports it
	}

	if ac.Extension != "" {
		synced, orphans := sync.ExtensionOutputStatus(targetDir, agents)
		for i, a := range agents {
			if !synced[i] {
				r.items = append(r.items, copyDiffEntry{
					action: "add",
					name:   a.FlatName,
					kind:   "agent",
					reason: "output missing or outdated",
					isSync: true,
				})
				r.syncCount++
			}
		}
		for _, name := range orphans {
			r.items = append(r.items, copyDiffEntry{
				action: "remove",
				name:   name,
				kind:   "agent",
				reason: "orphan output",
				isSync: true,
			})
			r.syncCount++
		}
		r.synced = r.syncCount == 0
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
			existing[e.Name()] = e.Type()
		}
	}

	// Copy mode, or merge where file links are unavailable, writes copies.
	copies := mode == "copy"
	copyAction := sync.AgentCopyActions(ac.Mode, targetDir)

	// Missing in target (need sync)
	for flatName, agent := range expected {
		fileType, ok := existing[flatName]
		if !ok {
			r.items = append(r.items, copyDiffEntry{
				action: "add",
				name:   flatName,
				kind:   "agent",
				reason: "not in target",
				isSync: true,
			})
			r.synced = false
			r.syncCount++
			continue
		}

		targetPath := filepath.Join(targetDir, flatName)
		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
			if copies {
				// Sync replaces the link with a full copy.
				r.items = append(r.items, copyDiffEntry{action: "modify", name: flatName, kind: "agent", reason: "content changed", isSync: true})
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
				})
				r.synced = false
				r.syncCount++
			}
			continue
		}

		reason := "local copy (sync --force to replace)"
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
		})
		r.synced = false
		r.syncCount++
	}

	// Extra in target (orphans)
	pruned := sync.PrunedAgentCopies(ac.Mode, targetDir, agents)
	for name, fileType := range existing {
		if _, ok := expected[name]; !ok {
			targetPath := filepath.Join(targetDir, name)
			if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
				// Sync keeps a link it would not prune, so it is not a change.
				if !sync.PrunesAgentLink(ac.Mode, targetPath, sourceDir) {
					continue
				}
				r.items = append(r.items, copyDiffEntry{
					action: "remove",
					name:   name,
					kind:   "agent",
					reason: "orphan symlink",
					isSync: true,
				})
				r.synced = false
				r.syncCount++
			} else if pruned[name] {
				r.items = append(r.items, copyDiffEntry{action: "remove", name: name, kind: "agent", reason: "orphan copy", isSync: true})
				r.synced = false
				r.syncCount++
			} else {
				r.items = append(r.items, copyDiffEntry{
					action: "local",
					name:   name,
					kind:   "agent",
					reason: "local file",
				})
				r.localCount++
			}
		}
	}

	// Outputs of an extension since cleared are copies too, though not .md.
	for _, name := range slices.Sorted(maps.Keys(pruned)) {
		if _, ok := existing[name]; !ok {
			r.items = append(r.items, copyDiffEntry{action: "remove", name: name, kind: "agent", reason: "orphan copy", isSync: true})
			r.syncCount++
		}
	}

	r.synced = r.syncCount == 0 && r.localCount == 0
	return r
}
