package server

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// handleDiffStream serves an SSE endpoint that streams diff computation progress.
// Events:
//   - "discovering" → {"phase":"..."}                immediately on connect
//   - "start"       → {"total": N}                   after discovery (N = target count)
//   - "result"      → diffTarget                     per-target diff result
//   - "done"        → {"diffs":[...]}                final payload (same shape as GET /api/diff)
func (s *Server) handleDiffStream(w http.ResponseWriter, r *http.Request) {
	safeSend, ok := initSSE(w)
	if !ok {
		return
	}

	ctx := r.Context()

	// Snapshot config under RLock, then release before slow I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cloneTargets()
	s.mu.RUnlock()

	if globalMode == "" {
		globalMode = "merge"
	}

	safeSend("discovering", map[string]string{"phase": "scanning source directory"})

	walk := s.skillsWalk()
	discovered, ignoreStats, err := ssync.DiscoverSourceSkillsWithStats(source, walk)
	if err != nil {
		safeSend("error", map[string]string{"error": err.Error()})
		return
	}

	safeSend("start", map[string]int{"total": len(targets)})

	var diffs []diffTarget
	checked := 0

	for name, target := range targets {
		select {
		case <-ctx.Done():
			return
		default:
		}

		dt := s.computeTargetDiff(name, target, discovered, globalMode, source, ignorePatterns)
		if walk.Follow.Incomplete() {
			dt.Items = withoutPrunes(dt.Items)
		}
		diffs = append(diffs, dt)
		checked++

		safeSend("result", map[string]any{
			"diff":    dt,
			"checked": checked,
		})
	}

	diffs = s.appendAgentDiffs(diffs, targets, agentsSource, "")

	donePayload := map[string]any{"diffs": diffs}
	if links := walk.Follow.Unavailable(); len(links) > 0 {
		donePayload["unavailable_source_links"] = links
	}
	maps.Copy(donePayload, ignorePayload(ignoreStats))
	maps.Copy(donePayload, agentIgnorePayload(agentsSource, nil))
	safeSend("done", donePayload)
}

// withoutPrunes drops the prune items: while a followed source link is
// unavailable, sync prunes nothing.
func withoutPrunes(items []diffItem) []diffItem {
	kept := items[:0]
	for _, item := range items {
		if item.Action != "prune" && item.Reason != ssync.EditedRemovalReason {
			kept = append(kept, item)
		}
	}
	return kept
}

// computeTargetDiff computes the diff for a single target.
// Extracted from handleDiff to share logic with the stream handler.
func (s *Server) computeTargetDiff(name string, target config.TargetConfig, discovered []ssync.DiscoveredSkill, globalMode, source string, ignorePatterns []string) diffTarget {
	sc := target.SkillsConfig()
	mode := sc.Mode
	if mode == "" {
		mode = globalMode
	}

	dt := diffTarget{Target: name, Items: make([]diffItem, 0)}
	if !sc.IsEnabled() {
		return dt // skills off: nothing is synced, so nothing differs
	}

	// As in the CLI diff: another tool's link counts as the directory it leads
	// to, and sync to copy or merge replaces a link to the source with an empty one.
	root := ssync.ClassifyTargetRoot(sc.Path, source)
	leavesSymlink := root == ssync.TargetRootSourceLink && (mode == "copy" || mode == "merge")
	switch {
	case mode == "symlink" || (root == ssync.TargetRootSourceLink && !leavesSymlink):
		status := ssync.CheckStatus(sc.Path, source)
		if status != ssync.StatusLinked {
			dt.Items = append(dt.Items, diffItem{Skill: "(entire directory)", Action: "link", Reason: "source only", Kind: kindSkill})
		}
		return dt
	case root == ssync.TargetRootBrokenLink:
		dt.Items = append(dt.Items, diffItem{Skill: "(entire directory)", Action: "skip", Reason: "target link does not lead to a directory", Kind: kindSkill})
		return dt
	}

	resolution, err := ssync.ResolveTargetSkillsForTarget(name, sc, discovered)
	if err != nil {
		dt.Items = append(dt.Items, diffItem{Skill: "(target naming)", Action: "skip", Reason: err.Error(), Kind: kindSkill})
		return dt
	}
	// Surface validation stats so the UI can show why skills were skipped
	dt.SkippedCount = resolution.SkippedCount
	dt.NamingSkippedCount = resolution.NamingSkippedCount
	dt.SharedNameSkippedCount = resolution.SharedNameSkippedCount
	dt.Warnings = resolution.Warnings
	for _, warning := range resolution.SelectionWarnings {
		dt.Items = append(dt.Items, diffItem{Skill: "(skill selection)", Action: "skip", Reason: warning, Kind: kindSkill})
	}
	if leavesSymlink {
		for _, resolved := range resolution.Skills {
			dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "link", Reason: "source only", Kind: kindSkill})
		}
		return dt
	}
	manifest, err := ssync.ReadManifest(sc.Path)
	if err != nil {
		dt.Items = append(dt.Items, diffItem{Skill: "(sync manifest)", Action: "skip", Reason: "failed to read manifest: " + err.Error(), Kind: kindSkill})
		return dt
	}
	validNames := resolution.NamesToKeep(mode, sc.Path, manifest)
	legacyNames := resolution.LegacyNames(mode, sc.Path, manifest)
	renamedFrom := ssync.RenamedFrom(legacyNames)
	// The target's own entries, for the local skills and orphans listed below.
	entries, _ := os.ReadDir(sc.Path)

	if mode == "copy" {
		hold := false
		for _, resolved := range resolution.Skills {
			skill := resolved.Skill
			oldChecksum, isManaged := manifest.Managed[resolved.TargetName]
			currentStamp, validStamp, linkErr := ssync.CopyDiffStamp(skill.SourcePath, ignorePatterns)
			if linkErr != nil {
				if !ssync.IsLinkError(linkErr) {
					dt.Items = []diffItem{{Skill: resolved.TargetName, Action: "skip", Reason: "cannot sync target: " + linkErr.Error(), Kind: kindSkill}}
					return dt
				}
				hold = true
				dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: linkErr.Error(), Kind: kindSkill})
				continue
			}
			targetSkillPath := filepath.Join(sc.Path, resolved.TargetName)
			// Another tool's link on the skill's name: sync keeps it, like a local copy.
			if utils.IsSymlinkOrJunction(targetSkillPath) && !manifest.OwnsLink(resolved.TargetName, targetSkillPath, source) {
				dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: ssync.ForeignLinkReason, Kind: kindSkill})
				continue
			}
			if !isManaged {
				if info, statErr := os.Stat(targetSkillPath); statErr == nil {
					if old, ok := renamedFrom[resolved.TargetName]; ok {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "kept", Reason: ssync.KeptLegacyReason(old), Kind: kindSkill})
					} else if info.IsDir() {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: "local copy (sync --force to replace)", Kind: kindSkill})
					} else {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "target entry is not a directory", Kind: kindSkill})
					}
				} else if old, ok := renamedFrom[resolved.TargetName]; ok && os.IsNotExist(statErr) {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: manifest.CopyRenameReason(old, sc.Path, ignorePatterns), Kind: kindSkill})
				} else if os.IsNotExist(statErr) {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "link", Reason: "source only", Kind: kindSkill})
				} else {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "cannot access target entry", Kind: kindSkill})
				}
			} else {
				targetInfo, statErr := os.Stat(targetSkillPath)
				if os.IsNotExist(statErr) {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "link", Reason: "missing (deleted from target)", Kind: kindSkill})
				} else if statErr != nil {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "cannot access target entry", Kind: kindSkill})
				} else if !targetInfo.IsDir() {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "target entry is not a directory", Kind: kindSkill})
				} else if manifest.KeepCopy(resolved.TargetName, targetSkillPath, ignorePatterns) {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: ssync.EditedCopyReason, Kind: kindSkill})
				} else if recorded := manifest.Naming[resolved.TargetName]; recorded != "" && recorded != resolved.Naming {
					// A copy made under another naming carries another name:, so sync re-copies it.
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: ssync.NamingChangedReason, Kind: kindSkill})
				} else {

					if validStamp && manifest.CopyUnchanged(resolved.TargetName, skill.RelPath, currentStamp) {
						continue
					}
					modeChanged, localMode := manifest.CopyModeChanges(skill.SourcePath, sc.Path, resolved.TargetName, ignorePatterns, validStamp)
					if localMode {
						dt.Items = append(dt.Items, diffItem{Action: "skip", Skill: resolved.TargetName, Reason: ssync.EditedCopyReason, Kind: kindSkill})
						continue
					}
					srcChecksum, checksumErr := ssync.DirChecksumWithIgnore(skill.SourcePath, ignorePatterns)
					if checksumErr != nil {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "cannot compute checksum", Kind: kindSkill})
					} else if srcChecksum != oldChecksum {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: contentChangedReason, Kind: kindSkill})
					} else if modeChanged {
						dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: ssync.ExecutableChangedReason, Kind: kindSkill})
					}
				}
			}
		}
		empty := ssync.NewEmptySources(sc.Path, source, manifest)
		for managedName := range manifest.Managed {
			if _, keepLegacy := legacyNames[managedName]; keepLegacy {
				continue
			}
			if !validNames[managedName] && !manifest.ForgetReplacedCopy(managedName, filepath.Join(sc.Path, managedName), source) && !empty.Keeps(managedName) {
				if ssync.HoldCopy(hold, filepath.Join(sc.Path, managedName)) {
					dt.Items = append(dt.Items, diffItem{Skill: managedName, Action: "skip", Reason: ssync.HeldCopyReason, Kind: kindSkill})
					continue
				}
				if manifest.KeepOrphanCopy(managedName, filepath.Join(sc.Path, managedName)) {
					dt.Items = append(dt.Items, diffItem{Skill: managedName, Action: "skip", Reason: ssync.EditedRemovalReason, Kind: kindSkill})
					continue
				}
				dt.Items = append(dt.Items, diffItem{Skill: managedName, Action: "prune", Reason: "orphan copy", Kind: kindSkill})
			}
		}
		dt.Items = append(dt.Items, emptySourceItems(empty, kindSkill)...)
		for _, entry := range entries {
			if _, keepLegacy := legacyNames[entry.Name()]; keepLegacy || validNames[entry.Name()] {
				continue
			}
			dt.Items = append(dt.Items, localDiffItems(sc.Path, entry.Name(), source, mode, manifest, ignorePatterns)...)
		}
		return dt
	}

	// Merge mode
	for _, resolved := range resolution.Skills {
		skill := resolved.Skill
		targetSkillPath := filepath.Join(sc.Path, resolved.TargetName)
		_, err := os.Lstat(targetSkillPath)
		if err != nil {
			if old, ok := renamedFrom[resolved.TargetName]; ok && os.IsNotExist(err) {
				dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: ssync.RenameReason(old), Kind: kindSkill})
			} else if os.IsNotExist(err) {
				dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "link", Reason: "source only", Kind: kindSkill})
			}
			continue
		}

		if utils.IsSymlinkOrJunction(targetSkillPath) {
			matches, linkErr := ssync.MergeLinkMatches(targetSkillPath, skill.SourcePath)
			if linkErr != nil {
				dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "link target unreadable", Kind: kindSkill})
				continue
			}
			if !matches {
				if manifest.OwnsLink(resolved.TargetName, targetSkillPath, source) {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: "symlink points elsewhere", Kind: kindSkill})
				} else {
					dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: ssync.ForeignLinkReason, Kind: kindSkill})
				}
			}
		} else if old, ok := renamedFrom[resolved.TargetName]; ok {
			dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "kept", Reason: ssync.KeptLegacyReason(old), Kind: kindSkill})
		} else if manifest.OwnsCopy(resolved.TargetName, targetSkillPath, ignorePatterns) {
			dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "update", Reason: ssync.CopyToLinkReason, Kind: kindSkill})
		} else {
			dt.Items = append(dt.Items, diffItem{Skill: resolved.TargetName, Action: "skip", Reason: "local copy (sync --force to replace)", Kind: kindSkill})
		}
	}

	// Orphan check
	empty := ssync.NewEmptySources(sc.Path, source, manifest)
	for _, entry := range entries {
		eName := entry.Name()
		if manifest.SkipsHidden(eName) {
			continue
		}
		if _, keepLegacy := legacyNames[eName]; keepLegacy {
			continue
		}
		entryPath := filepath.Join(sc.Path, eName)
		if !validNames[eName] {
			info, statErr := os.Lstat(entryPath)
			if statErr != nil {
				continue
			}
			if utils.IsSymlinkOrJunction(entryPath) {
				_, inManifest := manifest.Managed[eName]
				if ssync.OrphanLink(entryPath, source, inManifest, false).RemoveReason != "" {
					if !empty.Keeps(eName) {
						dt.Items = append(dt.Items, diffItem{Skill: eName, Action: "prune", Reason: "orphan symlink", Kind: kindSkill})
					}
				} else {
					dt.Items = append(dt.Items, localDiffItems(sc.Path, eName, source, mode, manifest, ignorePatterns)...)
				}
			} else if info.IsDir() {
				if _, inManifest := manifest.Managed[eName]; inManifest {
					if !empty.Keeps(eName) {
						if manifest.KeepOrphanCopy(eName, entryPath) {
							dt.Items = append(dt.Items, diffItem{Skill: eName, Action: "skip", Reason: ssync.EditedRemovalReason, Kind: kindSkill})
							continue
						}
						dt.Items = append(dt.Items, diffItem{Skill: eName, Action: "prune", Reason: "orphan managed directory (manifest)", Kind: kindSkill})
					}
				} else {
					dt.Items = append(dt.Items, localDiffItems(sc.Path, eName, source, mode, manifest, ignorePatterns)...)
				}
			}
		}
	}
	dt.Items = append(dt.Items, emptySourceItems(empty, kindSkill)...)

	return dt
}

// emptySourceItems says which orphans sync keeps because their source folder is
// empty or cannot be read.
func emptySourceItems(empty *ssync.EmptySources, kind string) []diffItem {
	var items []diffItem
	for _, kept := range empty.KeptSources() {
		items = append(items, diffItem{Skill: kept.Row, Action: "skip", Reason: kept.Warning, Kind: kind})
	}
	return items
}

func localDiffItems(targetPath, name, source, mode string, manifest *ssync.Manifest, ignorePatterns []string) []diffItem {
	if utils.IsSymlinkOrJunction(filepath.Join(targetPath, name)) && ssync.ClassifyLocal(targetPath, name, source, mode, manifest, ignorePatterns...) == ssync.ForeignSkill {
		return []diffItem{{Skill: name, Action: "local", Reason: ssync.ForeignSkillReason, Kind: kindSkill, Foreign: true}}
	}
	var items []diffItem
	for _, skill := range ssync.LocalSkillsInEntry(targetPath, name, source, mode, manifest, ignorePatterns) {
		items = append(items, diffItem{Skill: skill.Name, Action: "local", Reason: "local only", Kind: kindSkill})
	}
	return items
}
