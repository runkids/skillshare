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
// Returns items with Kind="agent" for each pending action (link, update, skip, prune, local).
// Like sync, it applies the target's include/exclude and the agents' frontmatter
// targets first, and a target with an extension compares the converted outputs
// recorded in its manifest.
func computeAgentTargetDiff(targetName, targetDir, sourceDir string, ac config.ResourceTargetConfig, agents []resource.DiscoveredResource) []diffItem {
	var items []diffItem
	if ac.Mode == "symlink" && ac.Extension == "" {
		if info, err := os.Stat(sourceDir); err == nil && info.IsDir() {
			root := sync.ClassifyTargetRoot(targetDir, sourceDir)
			if root == sync.TargetRootSourceLink {
				return nil
			}
			items = append(items, diffItem{
				Skill: "(entire directory)", Action: "link", Kind: kindAgent,
				Reason: "agents directory is not linked to source",
			})
			if _, err := os.Lstat(targetDir); root != sync.TargetRootPlain || err != nil {
				return items
			}
			items[0].Action = "skip"
			items[0].Reason = "real folder or file (sync --force to replace)"
			locals, _ := sync.FindLocalAgents(targetDir, sourceDir)
			for _, local := range locals {
				items = append(items, diffItem{
					Skill: local.Name, Action: "local", Reason: "local file", Kind: kindAgent,
				})
			}
			return items
		}
	} else {
		filtered, err := sync.FilterAgents(agents, ac.Include, ac.Exclude)
		if err != nil {
			filtered = agents // invalid include/exclude: sync reports it
		}
		agents = sync.FilterAgentsByTarget(filtered, targetName)
	}

	if ac.Extension != "" {
		synced, orphans := sync.ExtensionOutputStatus(targetDir, agents)
		for i, a := range agents {
			if !synced[i] {
				items = append(items, diffItem{
					Skill:  a.FlatName,
					Action: "link",
					Reason: "output missing or outdated",
					Kind:   kindAgent,
				})
			}
		}
		for _, name := range orphans {
			items = append(items, diffItem{
				Skill:  name,
				Action: "prune",
				Reason: "orphan output",
				Kind:   kindAgent,
			})
		}
		return items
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
			existing[e.Name()] = e.Type()
		}
	}

	// Copy mode, or merge where file links are unavailable, writes copies.
	copies := sync.EffectiveAgentMode(ac.Mode) == "copy"
	copyAction := sync.AgentCopyActions(ac.Mode, targetDir)

	// Missing agents → link
	for flatName, agent := range expected {
		fileType, ok := existing[flatName]
		if !ok {
			items = append(items, diffItem{
				Skill:  flatName,
				Action: "link",
				Reason: "source only",
				Kind:   kindAgent,
			})
			continue
		}

		// Exists — check if symlink points to correct source
		targetPath := filepath.Join(targetDir, flatName)
		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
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
				Reason: "local copy (sync --force to replace)",
				Kind:   kindAgent,
			})
		}
	}

	// Orphan/local detection
	pruned := sync.PrunedAgentCopies(ac.Mode, targetDir, agents)
	for name, fileType := range existing {
		if _, ok := expected[name]; ok {
			continue
		}
		targetPath := filepath.Join(targetDir, name)
		if fileType&os.ModeSymlink != 0 || utils.IsSymlinkOrJunction(targetPath) {
			// Sync keeps a link it would not prune, so it is not a change.
			if !sync.PrunesAgentLink(ac.Mode, targetPath, sourceDir) {
				continue
			}
			items = append(items, diffItem{
				Skill:  name,
				Action: "prune",
				Reason: "orphan symlink",
				Kind:   kindAgent,
			})
		} else if pruned[name] {
			items = append(items, diffItem{Skill: name, Action: "prune", Reason: "orphan copy", Kind: kindAgent})
		} else {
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
		if _, ok := existing[name]; !ok {
			items = append(items, diffItem{Skill: name, Action: "prune", Reason: "orphan copy", Kind: kindAgent})
		}
	}

	return items
}
