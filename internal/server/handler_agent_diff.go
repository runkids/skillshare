package server

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
	"skillshare/internal/utils"
)

// computeAgentTargetDiff computes diff items for agents in a single target directory.
// Returns items with Kind="agent" for each pending action (link, update, prune, local).
// Like sync, it applies the target's include/exclude and the agents' frontmatter
// targets first, and a target with an extension compares the converted outputs
// recorded in its manifest.
func computeAgentTargetDiff(targetName, targetDir, sourceDir, extensionsDir string, ac config.ResourceTargetConfig, agents []resource.DiscoveredResource) []diffItem {
	var items []diffItem
	if err := sync.CheckAgentsSource(sourceDir); err != nil {
		return []diffItem{{Skill: "(agents source)", Action: "kept", Reason: err.Error(), Kind: kindAgent}}
	}

	if ac.Extension == "" && sync.EffectiveMode(ac.Mode) == "symlink" {
		if warning := sync.AgentFolderWarning(sourceDir, targetName, ac); warning != "" {
			return []diffItem{{Skill: "(entire directory)", Action: "skip", Reason: warning, Kind: kindAgent}}
		}
		if reason := sync.AgentsFolderChange(targetDir, sourceDir); reason != "" {
			action := "update"
			switch reason {
			case sync.FolderToLinkReason:
				action = "link"
			case sync.LocalAgentReason, sync.ForeignAgentLinkReason:
				action = "skip"
			}
			return []diffItem{{Skill: "(entire directory)", Action: action, Reason: reason, Kind: kindAgent}}
		}
		if sync.AgentsFolderLinked(targetDir, sourceDir) {
			return items
		}
	}

	allAgents := agents
	filtered, err := sync.FilterAgents(agents, ac.Include, ac.Exclude)
	if err != nil {
		filtered = agents // invalid include/exclude: sync reports it
	}
	agents, _ = sync.SelectTargetAgents(filtered, targetName, ac)

	if conflicts := sync.AgentTargetCollisions(agents, ac, extensionsDir); len(conflicts) > 0 {
		for _, c := range conflicts {
			items = append(items, diffItem{Skill: c.FlatName, Action: "kept", Reason: c.Error(), Kind: kindAgent})
		}
		return items
	}
	if sync.LeftSymlinkMode(ac.Mode, targetDir, sourceDir) {
		return []diffItem{{Skill: "(entire directory)", Action: "update", Reason: sync.FolderLinkReason, Kind: kindAgent}}
	}

	kept := sync.AgentsToKeep(agents, allAgents)
	empty := sync.NewEmptyAgentSources(targetDir, sourceDir)
	if ac.Extension != "" {
		spec, err := sync.ResolveExtensionSpec(ac.Extension, extensionsDir)
		// Without an agents folder, sync leaves the target alone and does not fail.
		if _, srcErr := os.Stat(sourceDir); err != nil && srcErr == nil {
			return []diffItem{{Skill: "(agent extension)", Action: "kept", Reason: "extension unavailable: " + err.Error(), Kind: kindAgent}}
		}
		synced, orphans := sync.AgentExtensionDiff(targetDir, sourceDir, spec, kept)
		for i, a := range agents {
			if synced[i] {
				continue
			}
			if name := sync.ApplyOutputExt(a.FlatName, spec.OutputExt); sync.FolderBlocksAgent(filepath.Join(targetDir, name)) {
				items = append(items, diffItem{Skill: name, Source: a.FlatName, Action: "skip", Reason: sync.FolderBlocksReason, Kind: kindAgent})
				continue
			}
			items = append(items, diffItem{
				Skill:  sync.ApplyOutputExt(a.FlatName, spec.OutputExt),
				Source: a.FlatName,
				Action: "link",
				Reason: "output missing or outdated",
				Kind:   kindAgent,
			})
		}
		for _, name := range orphans {
			if empty.Keeps(name) {
				continue
			}
			items = append(items, diffItem{
				Skill:  name,
				Action: "prune",
				Reason: "orphan output",
				Kind:   kindAgent,
			})
		}
		return append(items, emptySourceItems(empty, kindAgent)...)
	}

	// Build expected set
	expected := make(map[string]resource.DiscoveredResource, len(agents))
	for _, a := range agents {
		expected[a.FlatName] = a
	}

	// Read existing .md files in target
	existing := make(map[string]os.FileMode)
	if entries, err := os.ReadDir(targetDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				continue
			}
			if resource.ConventionalExcludes[e.Name()] {
				continue
			}
			existing[sync.AgentNameOf(targetDir, e.Name(), agents)] = e.Type()
		}
	}

	// Copy mode, or merge where file links are unavailable, writes copies.
	copies := sync.EffectiveAgentMode(ac.Mode) == "copy"
	copyAction := sync.AgentCopyActions(ac.Mode, targetDir, agents)

	// Missing agents → link
	for flatName, agent := range expected {
		fileType, ok := existing[flatName]
		targetPath := filepath.Join(targetDir, flatName)
		if sync.FolderBlocksAgent(targetPath) {
			items = append(items, diffItem{Skill: flatName, Action: "skip", Reason: sync.FolderBlocksReason, Kind: kindAgent})
			continue
		}
		// What is there but not listed is an empty folder, which needs --force.
		if _, err := os.Lstat(targetPath); !ok && err != nil {
			items = append(items, diffItem{
				Skill:  flatName,
				Action: "link",
				Reason: "source only",
				Kind:   kindAgent,
			})
			continue
		}

		// Exists — check if symlink points to correct source
		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
			if sync.KeepsAgentLink(targetPath, sourceDir, agent) {
				items = append(items, diffItem{Skill: flatName, Action: "skip", Reason: sync.ForeignAgentLinkReason, Kind: kindAgent})
				continue
			}
			if copies {
				// Sync replaces the link with a full copy.
				items = append(items, diffItem{Skill: flatName, Action: "update", Reason: contentChangedReason, Kind: kindAgent})
				continue
			}
			if _, err := utils.ResolveLinkTarget(targetPath); err != nil {
				items = append(items, diffItem{
					Skill:  flatName,
					Action: "update",
					Reason: "link target unreadable",
					Kind:   kindAgent,
				})
				continue
			}
			if !sync.IsSymlinkToSource(targetPath, agent.AbsPath) {
				items = append(items, diffItem{
					Skill:  flatName,
					Action: "update",
					Reason: "symlink points elsewhere",
					Kind:   kindAgent,
				})
			}
			continue
		}

		switch copyAction(agent) {
		case "":
		case "update":
			items = append(items, diffItem{Skill: flatName, Action: "update", Reason: contentChangedReason, Kind: kindAgent})
		case "relink":
			items = append(items, diffItem{Skill: flatName, Action: "update", Reason: sync.CopyToLinkReason, Kind: kindAgent})
		default:
			// Match skills diff semantics: a local file blocks sync unless forced.
			items = append(items, diffItem{
				Skill:  flatName,
				Action: "skip",
				Reason: sync.LocalAgentReason,
				Kind:   kindAgent,
			})
		}
	}

	// Orphan/local detection
	for _, a := range kept[len(agents):] {
		expected[a.FlatName] = a
	}
	pruned := sync.PrunedAgentCopies(ac.Mode, targetDir, kept)
	disabled := sync.DisabledAgentCheck(sourceDir)
	manifest, _ := sync.ReadManifest(targetDir)
	for name, fileType := range existing {
		if _, ok := expected[name]; ok {
			continue
		}
		targetPath := filepath.Join(targetDir, name)
		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
			// Sync keeps a link it would not prune, so it is not a change.
			if !sync.PrunesAgentLink(ac.Mode, targetPath, sourceDir) || empty.Keeps(name) {
				continue
			}
			items = append(items, diffItem{
				Skill:  name,
				Action: "prune",
				Reason: "orphan symlink",
				Kind:   kindAgent,
			})
		} else if pruned[name] {
			if empty.Keeps(name) {
				continue
			}
			items = append(items, diffItem{Skill: name, Action: "prune", Reason: "orphan copy", Kind: kindAgent})
		} else if !disabled(name) && (manifest == nil || manifest.SourceDirs[name] == "") {
			items = append(items, diffItem{
				Skill:  name,
				Action: "local",
				Reason: "local file",
				Kind:   kindAgent,
			})
		}
	}
	// Outputs of an extension since cleared are copies too, though not .md.
	for _, name := range slices.Sorted(maps.Keys(pruned)) {
		if _, ok := existing[name]; !ok && !empty.Keeps(name) {
			items = append(items, diffItem{Skill: name, Action: "prune", Reason: "orphan copy", Kind: kindAgent})
		}
	}

	return append(items, emptySourceItems(empty, kindAgent)...)
}
