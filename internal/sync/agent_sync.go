package sync

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"

	"skillshare/internal/resource"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcefs"
	"skillshare/internal/utils"
)

// AgentSyncResult holds the result of syncing agents to a target.
type AgentSyncResult struct {
	Linked  []string // Agents that were symlinked (merge) or copied (copy)
	Skipped []string // Agents that already exist in target (kept local)
	Updated []string // Agents that had broken symlinks fixed or content updated
}

// AgentCollision represents two agents that flatten to the same filename.
type AgentCollision struct {
	FlatName string // The colliding flat name (e.g. "helper.md")
	PathA    string // First agent relative path
	PathB    string // Second agent relative path
}

func (c AgentCollision) Error() string {
	return fmt.Sprintf("agent name collision: %q and %q both map to %q; rename one source or restrict its targets", c.PathA, c.PathB, c.FlatName)
}

// LocalAgentInfo describes a local agent file in a target directory.
type LocalAgentInfo struct {
	Name       string
	Path       string
	TargetName string
}

// CheckAgentCollisions detects agents that flatten to the same filename.
func CheckAgentCollisions(agents []resource.DiscoveredResource, outputExt string) []AgentCollision {
	seen := make(map[string]string) // flatName → first relPath
	var collisions []AgentCollision

	for _, a := range agents {
		name := ApplyOutputExt(a.FlatName, outputExt)
		if prev, ok := seen[name]; ok {
			collisions = append(collisions, AgentCollision{
				FlatName: name,
				PathA:    prev,
				PathB:    a.RelPath,
			})
		} else {
			seen[name] = a.RelPath
		}
	}

	return collisions
}

// SyncAgents dispatches to the appropriate sync mode for agents.
// mode: "merge" (per-file symlinks), "symlink" (whole dir), "copy" (file copy).
// projectRoot enables relative symlinks when non-empty.
func SyncAgents(agents []resource.DiscoveredResource, sourceDir, targetDir, mode string, dryRun, force bool, projectRoot ...string) (*AgentSyncResult, error) {
	root := ""
	if len(projectRoot) > 0 {
		root = projectRoot[0]
	}

	if mode == "symlink" {
		return syncAgentsSymlink(sourceDir, targetDir, dryRun, force, root)
	}
	left, err := leaveSymlinkMode(targetDir, sourceDir, EffectiveMode(mode), dryRun)
	if err != nil {
		return nil, err
	}
	if left && dryRun {
		result := &AgentSyncResult{}
		for _, agent := range agents {
			result.Linked = append(result.Linked, agent.FlatName)
		}
		return result, nil
	}
	if err := BrokenTargetLinkError(targetDir); err != nil {
		return nil, err
	}

	switch mode {
	case "copy":
		return syncAgentsCopy(agents, sourceDir, targetDir, dryRun, force)
	default: // "merge" or ""
		if !canCreateFileLink() {
			return syncAgentsMergeCopy(agents, sourceDir, targetDir, dryRun, force)
		}
		return syncAgentsMerge(agents, sourceDir, targetDir, dryRun, force, root)
	}
}

// linkResolvesToSource reports whether a resolved symlink target (absLink) and a
// source path (absSource) reference the same file. The fast path is a direct
// string compare; the slow path canonicalizes both sides through EvalSymlinks so
// symlinked ancestors (e.g. macOS /var → /private/var) do not make a stable
// relative link look like it points elsewhere. Mirrors IsSymlinkToSource in sync.go.
func linkResolvesToSource(absLink, absSource string) bool {
	if utils.PathsEqual(absLink, absSource) {
		return true
	}
	return utils.PathsEqual(utils.ResolveSymlink(absLink), utils.ResolveSymlink(absSource))
}

// PrunableLink reports whether an orphan link at path may be removed: it is
// broken, or it resolves inside sourceDir. Live links to other locations, which
// skillshare never creates, survive. Merge-mode prune and the agent diffs both
// call this, so a diff lists only the links sync removes.
func PrunableLink(path, sourceDir string) bool {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return true
	} else if err != nil {
		return false // e.g. permission denied: not proven broken
	}
	return linkPointsIntoSource(path, sourceDir)
}

// KeepsAgentLink reports whether sync without --force keeps the link at path, on
// agent's name in a target: it leads to a file of the user's or another tool's.
// Sync and every display of agents call this.
func KeepsAgentLink(path, sourceDir string, agent resource.DiscoveredResource) bool {
	return KeepsLink(path, sourceDir, agent.AbsPath)
}

// KeepsLink reports whether sync without --force keeps the link at path, on the
// name it gives srcFile: it leads outside sourceDir, to another file than srcFile
// is. Sync and every display of extras call this.
func KeepsLink(path, sourceDir, srcFile string) bool {
	return leadsElsewhere(path, sourceDir) && !IsSymlinkToSource(path, srcFile)
}

// leadsElsewhere reports whether the link at path leads to something outside
// sourceDir. A broken link leads nowhere.
func leadsElsewhere(path, sourceDir string) bool {
	if _, err := os.Stat(path); err != nil && !errors.Is(err, fs.ErrPermission) {
		return false
	}
	return !linkPointsIntoSource(path, sourceDir)
}

func linkPointsIntoSource(path, sourceDir string) bool {
	absDir, err := filepath.Abs(sourceDir)
	if err != nil {
		return false
	}
	sep := string(filepath.Separator)
	under := func(p string) bool {
		return utils.PathHasPrefix(p, absDir+sep) || utils.PathHasPrefix(p, utils.ResolveSymlink(absDir)+sep)
	}
	absLink, err := utils.ResolveLinkTarget(path)
	return err == nil && (under(absLink) || under(utils.ResolveSymlink(absLink)))
}

// syncAgentsMerge creates per-file symlinks in targetDir for each discovered agent.
// Existing files, and links to files elsewhere, are preserved (skipped) unless
// force is true.
func syncAgentsMerge(agents []resource.DiscoveredResource, sourceDir, targetDir string, dryRun, force bool, projectRoot string) (synced *AgentSyncResult, err error) {
	result := &AgentSyncResult{}
	relative := shouldUseRelative(projectRoot, sourceDir, targetDir)

	if !dryRun {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create agent target directory: %w", err)
		}
	}

	// Copies made while file links were unavailable are relinked.
	copies := loadCopyTracker(targetDir)
	defer copies.finish(nil, dryRun, &synced, &err)
	copies.followCaseRenames(agents, "", dryRun)
	// The link names the agent in the source, also when that is itself a link, so
	// it is still skillshare's once the agent leads to another file.
	link := func(write func(string, string, bool, ...string) error, agent resource.DiscoveredResource) error {
		return write(filepath.Join(targetDir, agent.FlatName), agent.AbsPath, relative, filepath.Dir(agent.AbsPath))
	}

	for _, agent := range agents {
		targetPath := filepath.Join(targetDir, agent.FlatName)
		// The source is a link to this very file, so it is up to date, and it
		// is the user's: an ownership record would let a later prune delete it.
		if HoldsSource(targetPath, agent.AbsPath) {
			copies.forget(agent.FlatName)
			result.Linked = append(result.Linked, agent.FlatName)
			continue
		}

		if FolderBlocksAgent(targetPath) {
			result.Skipped = append(result.Skipped, agent.FlatName)
			continue
		}

		_, err := os.Lstat(targetPath)
		if err == nil {
			if utils.IsSymlinkOrJunction(targetPath) {
				absLink, linkErr := utils.ResolveLinkTarget(targetPath)
				if linkErr != nil {
					return nil, fmt.Errorf("failed to resolve link for %s: %w", agent.FlatName, linkErr)
				}
				absSource, _ := filepath.Abs(agent.AbsPath)

				// A link that names the file the source also links to can be the user's,
				// so it is left as it is.
				inSource := linkPointsIntoSource(targetPath, sourceDir)
				// After a rename that only changes case, a new link takes the new name.
				renamed := inSource && differOnlyInCase(filepath.Base(absLink), filepath.Base(absSource))

				if linkResolvesToSource(absLink, absSource) && fileLinkUsable(targetPath) && !renamed {
					dest, _ := os.Readlink(targetPath)
					if !inSource || !linkNeedsReformat(dest, relative) {
						result.Linked = append(result.Linked, agent.FlatName)
						continue
					}
					if !dryRun {
						if err := link(reformatLink, agent); err != nil {
							return nil, fmt.Errorf("failed to reformat symlink for %s: %w", agent.FlatName, err)
						}
					}
					result.Updated = append(result.Updated, agent.FlatName)
					continue
				}

				if !force && KeepsAgentLink(targetPath, sourceDir, agent) {
					result.Skipped = append(result.Skipped, agent.FlatName)
					continue
				}
				if !dryRun {
					os.Remove(targetPath)
					if err := link(createLink, agent); err != nil {
						return nil, fmt.Errorf("failed to create symlink for %s: %w", agent.FlatName, err)
					}
				}
				result.Updated = append(result.Updated, agent.FlatName)
			} else {
				if force || copies.owns(agent.FlatName) {
					if !dryRun {
						os.Remove(targetPath)
						if err := link(createLink, agent); err != nil {
							return nil, fmt.Errorf("failed to create symlink for %s: %w", agent.FlatName, err)
						}
						copies.forget(agent.FlatName)
					}
					result.Updated = append(result.Updated, agent.FlatName)
				} else {
					result.Skipped = append(result.Skipped, agent.FlatName)
				}
			}
		} else if os.IsNotExist(err) {
			if !dryRun {
				if err := link(createLink, agent); err != nil {
					return nil, fmt.Errorf("failed to create symlink for %s: %w", agent.FlatName, err)
				}
			}
			result.Linked = append(result.Linked, agent.FlatName)
		} else {
			return nil, fmt.Errorf("failed to check target path for %s: %w", agent.FlatName, err)
		}
	}

	return result, nil
}

// syncAgentsMergeCopy is merge mode where file links are unavailable: each
// agent is copied and tracked, so later syncs keep the copies updated and
// pruned while local agent files stay preserved as in merge mode.
func syncAgentsMergeCopy(agents []resource.DiscoveredResource, sourceDir, targetDir string, dryRun, force bool) (synced *AgentSyncResult, err error) {
	result := &AgentSyncResult{}

	if !dryRun {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create agent target directory: %w", err)
		}
	}
	copies := loadCopyTracker(targetDir)
	defer copies.finish(agents, dryRun, &synced, &err)
	copies.followCaseRenames(agents, "", dryRun)

	for _, agent := range agents {
		name := agent.FlatName
		targetPath := filepath.Join(targetDir, name)
		// The source is a link to this very file, so it is up to date, and it
		// is the user's: an ownership record would let a later prune delete it.
		if HoldsSource(targetPath, agent.AbsPath) {
			copies.forget(name)
			result.Linked = append(result.Linked, name)
			continue
		}

		info, err := os.Lstat(targetPath)
		exists := err == nil
		switch {
		case os.IsNotExist(err):
		case err != nil:
			return nil, fmt.Errorf("failed to check target path for %s: %w", name, err)
		case utils.IsSymlinkOrJunction(targetPath):
			// A merge-mode link, or a junction to a file that cannot be read.
			if !force && KeepsAgentLink(targetPath, sourceDir, agent) {
				copies.forget(name)
				result.Skipped = append(result.Skipped, name)
				continue
			}
		case info.IsDir() && (!force || FolderBlocksAgent(targetPath)):
			result.Skipped = append(result.Skipped, name)
			continue
		case contentEqual(agent.AbsPath, targetPath):
			switch {
			case copies.owns(name):
				result.Linked = append(result.Linked, name)
			case force:
				result.Updated = append(result.Updated, name)
			default:
				result.Skipped = append(result.Skipped, name)
				continue
			}
			if !dryRun {
				copies.record(name, "")
			}
			continue
		case !force && !copies.owns(name):
			result.Skipped = append(result.Skipped, name)
			continue
		}

		if !dryRun {
			if exists {
				if err := os.Remove(targetPath); err != nil {
					return nil, fmt.Errorf("failed to replace %s: %w", name, err)
				}
			}
			if err := copyFile(agent.AbsPath, targetPath); err != nil {
				// Half a file would pass for the user's own on the next sync.
				os.Remove(targetPath)
				return nil, fmt.Errorf("failed to copy %s: %w", name, err)
			}
			copies.record(name, "")
		}
		if exists {
			result.Updated = append(result.Updated, name)
		} else {
			result.Linked = append(result.Linked, name)
		}
	}

	return result, nil
}

// SyncedAgentCopies counts regular files matching their source, independently
// of ownership. Status equality does not authorize overwriting or pruning.
func SyncedAgentCopies(targetDir string, agents []resource.DiscoveredResource, preserved ...*int) int {
	copies := loadCopyTracker(targetDir)
	copies.followCaseRenames(agents, "", true)
	n := 0
	// Different sources can flatten to the same tracked file.
	counted := make(map[string]bool)
	for _, a := range agents {
		if counted[a.FlatName] {
			continue
		}
		if canCreateFileLink() {
			if _, tracked := copies.m.Managed[a.FlatName]; !tracked {
				continue
			}
		}
		target := filepath.Join(targetDir, a.FlatName)
		if info, err := os.Lstat(target); err == nil && info.Mode().IsRegular() && contentEqual(a.AbsPath, target) {
			if len(preserved) > 0 && !copies.owns(a.FlatName) {
				*preserved[0]++
			}
			counted[a.FlatName] = true
			n++
		}
	}
	return n
}

// SyncedExtensionOutputs counts agents whose extension output is tracked in
// the target's manifest, unchanged since sync, and converted from the
// source's current content. See ExtensionOutputStatus. Refs #391.
func SyncedExtensionOutputs(targetDir string, spec *ExtensionSpec, agents []resource.DiscoveredResource) int {
	synced, _ := ExtensionOutputStatus(targetDir, spec, agents)
	n := 0
	for _, ok := range synced {
		if ok {
			n++
		}
	}
	return n
}

// ExtensionOutputStatus compares agents with an extension target's manifest.
// synced[i] reports whether agents[i] has a tracked output that is unchanged
// since sync and was converted from the source's current content. orphans are
// unchanged tracked outputs that no agent converts to; sync prunes them.
//
// A missing spec leaves all outputs unverified and no names safe to prune.
func ExtensionOutputStatus(targetDir string, spec *ExtensionSpec, agents []resource.DiscoveredResource) (synced []bool, orphans []string) {
	synced = make([]bool, len(agents))
	if spec == nil {
		return synced, nil
	}
	copies := loadCopyTracker(targetDir)
	// Each expected name can satisfy at most one agent.
	matched := make(map[string]bool, len(agents))
	for i, a := range agents {
		rel := ApplyOutputExt(a.FlatName, spec.OutputExt)
		key := filepath.ToSlash(rel)
		if matched[key] {
			continue
		}
		synced[i] = copies.m.SourceDirs[key] == "" && copies.convertedMatches(rel, a.AbsPath)
		matched[key] = synced[i]
	}
	for key := range copies.m.Managed {
		if copies.m.SourceDirs[key] != "" {
			continue
		}
		if _, expected := matched[key]; !expected && copies.owns(filepath.FromSlash(key)) {
			orphans = append(orphans, key)
		}
	}
	slices.Sort(orphans)
	return synced, orphans
}

// syncAgentsSymlink creates a single directory symlink from targetDir to sourceDir.
// A real directory at targetDir is replaced when everything in it came from
// skillshare, as after a switch from merge or copy mode, or with force. A link
// to another folder is replaced only with force.
func syncAgentsSymlink(sourceDir, targetDir string, dryRun, force bool, projectRoot string) (*AgentSyncResult, error) {
	result := &AgentSyncResult{}

	// With a trailing slash the path means what a link leads to, not the link.
	targetDir = filepath.Clean(targetDir)
	if err := BrokenTargetLinkError(filepath.Dir(targetDir)); err != nil {
		return nil, err
	}
	info, err := os.Lstat(targetDir)
	if err == nil {
		relative := shouldUseRelative(projectRoot, sourceDir, targetDir)
		if utils.IsLinkMode(targetDir, info.Mode()) {
			// Already a symlink — check if correct
			absLink, linkErr := utils.ResolveLinkTarget(targetDir)
			if linkErr != nil {
				return nil, fmt.Errorf("failed to resolve link: %w", linkErr)
			}
			absSource, _ := filepath.Abs(sourceDir)

			if linkResolvesToSource(absLink, absSource) {
				dest, _ := os.Readlink(targetDir)
				if !linkNeedsReformat(dest, relative) || goesThrough(sourceDir, targetDir) {
					result.Linked = append(result.Linked, "(directory)")
					return result, nil
				}
				if !dryRun {
					if err := reformatLink(targetDir, sourceDir, relative); err != nil {
						return nil, fmt.Errorf("failed to reformat directory symlink: %w", err)
					}
				}
				result.Updated = append(result.Updated, "(directory)")
				return result, nil
			}

			if !force && leadsElsewhere(targetDir, sourceDir) {
				result.Skipped = append(result.Skipped, "(directory)")
				return result, nil
			}
			if !dryRun {
				os.Remove(targetDir)
				if err := createLink(targetDir, sourceDir, relative); err != nil {
					return nil, fmt.Errorf("failed to create directory symlink: %w", err)
				}
			}
			result.Updated = append(result.Updated, "(directory)")
		} else {
			// Real directory
			if force || holdsOnlySyncedAgents(targetDir, sourceDir) {
				if !dryRun {
					if err := replaceFolderWithLink(targetDir, sourceDir, relative); err != nil {
						return nil, err
					}
				}
				result.Updated = append(result.Updated, "(directory)")
			} else {
				result.Skipped = append(result.Skipped, "(directory)")
			}
		}
	} else if os.IsNotExist(err) {
		if !dryRun {
			if err := CreateSymlink(targetDir, sourceDir, projectRoot); err != nil {
				return nil, fmt.Errorf("failed to create directory symlink: %w", err)
			}
		}
		result.Linked = append(result.Linked, "(directory)")
	} else {
		return nil, fmt.Errorf("failed to check target path: %w", err)
	}

	return result, nil
}

// replaceFolderWithLink puts a link to sourceDir in the place of the folder at
// dir. The link is made beside the folder first, so a place where none can be
// made keeps the folder and what is in it.
func replaceFolderWithLink(dir, sourceDir string, relative bool) error {
	tmpPath := dir + ".ss-reformat"
	os.Remove(tmpPath) // clean up stale temp
	if err := createLink(tmpPath, sourceDir, relative); err != nil {
		return fmt.Errorf("failed to create directory symlink: %w", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to replace the agents folder with a link: %w", err)
	}
	if err := os.Rename(tmpPath, dir); err == nil {
		return nil
	}
	// Rename failed (Windows junction); see reformatLink.
	os.Remove(tmpPath)
	if err := createLink(dir, sourceDir, relative); err != nil {
		return fmt.Errorf("failed to create directory symlink: %w", err)
	}
	return nil
}

// AgentsFolderLinked reports whether symlink mode has linked the whole agents
// folder, so the tool sees every agent in the source.
func AgentsFolderLinked(targetDir, sourceDir string) bool {
	return ClassifyTargetRoot(targetDir, sourceDir) == TargetRootSourceLink
}

// AgentsFolderChange is why a diff lists the agents folder of a symlink mode
// target as one change, or "" when the folder is linked or not there yet, or
// there is no source to link to.
// LocalAgentReason and ForeignAgentLinkReason need --force.
func AgentsFolderChange(targetDir, sourceDir string) string {
	switch ClassifyTargetRoot(targetDir, sourceDir) {
	case TargetRootSourceLink:
		return ""
	case TargetRootExternalLink, TargetRootBrokenLink:
		if leadsElsewhere(targetDir, sourceDir) {
			return ForeignAgentLinkReason
		}
		return FolderElsewhereReason
	}
	for _, dir := range []string{targetDir, sourceDir} {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return ""
		}
	}
	if holdsOnlySyncedAgents(targetDir, sourceDir) {
		return FolderToLinkReason
	}
	return LocalAgentReason
}

// holdsOnlySyncedAgents reports whether removing targetDir loses nothing of the
// user's: it is empty, or holds links into the source, copies of the agents as
// skillshare wrote them, and its manifest. What an extra wrote is not the
// agents' own: that extra would write its next file through the link into the
// source.
func holdsOnlySyncedAgents(targetDir, sourceDir string) bool {
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return false
	}
	copies := loadCopyTracker(targetDir)
	agents := map[string]bool{}
	if found, err := (resource.AgentKind{}).DiscoverAll(sourceDir); err == nil {
		for _, a := range found {
			agents[a.FlatName] = true
		}
	}
	ofAgent := func(name string) bool {
		return copies.owns(name) && copies.m.SourceDirs[name] == "" && (agents[name] || copies.m.Sources[name] != "")
	}
	for _, e := range entries {
		path := filepath.Join(targetDir, e.Name())
		switch {
		case utils.IsSymlinkOrJunction(path):
			if !linkPointsIntoSource(path, sourceDir) {
				return false
			}
		case e.Name() == ManifestFile:
		case !ofAgent(e.Name()):
			return false
		}
	}
	return true
}

// syncAgentsCopy copies agent .md files to targetDir.
// Copies it made are overwritten if content differs. A file of the user's own,
// or a link to one, is preserved (skipped) unless force is true.
func syncAgentsCopy(agents []resource.DiscoveredResource, sourceDir, targetDir string, dryRun, force bool) (synced *AgentSyncResult, err error) {
	result := &AgentSyncResult{}

	if !dryRun {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create agent target directory: %w", err)
		}
	}

	// Copies are tracked so prune removes only what skillshare wrote.
	copies := loadCopyTracker(targetDir)
	defer copies.finish(agents, dryRun, &synced, &err)
	copies.followCaseRenames(agents, "", dryRun)

	for _, agent := range agents {
		targetPath := filepath.Join(targetDir, agent.FlatName)
		// The source is a link to this very file, so it is up to date, and it
		// is the user's: an ownership record would let a later prune delete it.
		if HoldsSource(targetPath, agent.AbsPath) {
			copies.forget(agent.FlatName)
			result.Linked = append(result.Linked, agent.FlatName)
			continue
		}

		if FolderBlocksAgent(targetPath) {
			result.Skipped = append(result.Skipped, agent.FlatName)
			continue
		}

		srcData, err := os.ReadFile(agent.AbsPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read source %s: %w", agent.FlatName, err)
		}

		// A link left by merge mode (or an unreadable junction) is replaced;
		// writing through it would edit the source. An empty folder needs force.
		folder := isRealFolder(targetPath)
		if folder || utils.IsSymlinkOrJunction(targetPath) {
			if !force && (folder || KeepsAgentLink(targetPath, sourceDir, agent)) {
				copies.forget(agent.FlatName)
				result.Skipped = append(result.Skipped, agent.FlatName)
				continue
			}
			if !dryRun {
				if err := os.Remove(targetPath); err != nil {
					return nil, fmt.Errorf("failed to replace %s: %w", agent.FlatName, err)
				}
				if err := os.WriteFile(targetPath, srcData, 0644); err != nil {
					// Half a file would pass for the user's own on the next sync.
					os.Remove(targetPath)
					return nil, fmt.Errorf("failed to write %s: %w", agent.FlatName, err)
				}
				copies.record(agent.FlatName, "")
			}
			result.Updated = append(result.Updated, agent.FlatName)
			continue
		}

		if _, statErr := os.Stat(targetPath); statErr == nil {
			// File exists — check if content matches
			tgtData, readErr := os.ReadFile(targetPath)
			if readErr == nil && string(tgtData) == string(srcData) && !force {
				if !dryRun {
					copies.record(agent.FlatName, "") // adopts copies made before tracking
				}
				result.Linked = append(result.Linked, agent.FlatName)
				continue
			}
			if !force && !copies.tracks(agent.FlatName) {
				result.Skipped = append(result.Skipped, agent.FlatName)
				continue
			}
			// A copy whose content differs, or force — overwrite
			if !dryRun {
				if err := os.WriteFile(targetPath, srcData, 0644); err != nil {
					return nil, fmt.Errorf("failed to write %s: %w", agent.FlatName, err)
				}
				copies.record(agent.FlatName, "")
			}
			result.Updated = append(result.Updated, agent.FlatName)
		} else {
			// New file
			if !dryRun {
				if err := os.WriteFile(targetPath, srcData, 0644); err != nil {
					// Half a file would pass for the user's own on the next sync.
					os.Remove(targetPath)
					return nil, fmt.Errorf("failed to write %s: %w", agent.FlatName, err)
				}
				copies.record(agent.FlatName, "")
			}
			result.Linked = append(result.Linked, agent.FlatName)
		}
	}

	return result, nil
}

// SyncAgentsTransform pipes each agent through spec and writes the output into
// targetDir, renamed per spec.OutputExt. Unlike copy mode, the target is owned by
// skillshare, so differing files are overwritten. A failing agent is reported in
// the returned error without stopping the others.
func SyncAgentsTransform(agents []resource.DiscoveredResource, sourceDir, targetDir, mode string, spec *ExtensionSpec, dryRun, force bool) (*AgentSyncResult, error) {
	if _, err := ResolveExtensionMode(mode); err != nil {
		return nil, err
	}
	result := &AgentSyncResult{}
	var errs []error

	// A symlink-mode leftover points the whole target at the source; writing
	// through it would overwrite source agents.
	left, err := leaveSymlinkMode(targetDir, sourceDir, "copy", dryRun)
	if err != nil {
		return nil, err
	}
	if !left {
		if err := BrokenTargetLinkError(targetDir); err != nil {
			return nil, err
		}
	}
	// Outputs are tracked so prune removes only what skillshare wrote.
	copies := loadCopyTracker(targetDir)
	copies.followCaseRenames(agents, spec.OutputExt, dryRun)

	for _, agent := range agents {
		name := ApplyOutputExt(agent.FlatName, spec.OutputExt)
		if !left && HoldsSource(filepath.Join(targetDir, name), agent.AbsPath) {
			errs = append(errs, fmt.Errorf("%s: %s is the source file itself, which the converted file would overwrite", agent.FlatName, filepath.Join(targetDir, name)))
			continue
		}
		if !left && FolderBlocksAgent(filepath.Join(targetDir, name)) {
			errs = append(errs, fmt.Errorf("%s: %s", name, FolderBlocksReason))
			continue
		}
		// A preview must never execute extension code, so dry-run can't know
		// whether the output would change.
		if dryRun {
			result.Linked = append(result.Linked, name)
			continue
		}

		tgtFile := filepath.Join(targetDir, name)
		info, statErr := os.Lstat(tgtFile)
		isLink := statErr == nil && utils.IsLinkMode(tgtFile, info.Mode())
		out, err := runExtension(spec, agent.AbsPath, map[string]string{
			"SS_SRC_PATH":   agent.AbsPath,
			"SS_REL_PATH":   agent.RelPath,
			"SS_TARGET_DIR": targetDir,
			"SS_MODE":       "sync",
		})
		if err != nil {
			// Keeping the old output, or a merge-mode link to the source, would leave
			// an unconverted agent active. A file skillshare did not write, one edited
			// since, or a link to another folder is the user's and stays.
			if (isLink && PrunableLink(tgtFile, sourceDir)) || (!isLink && copies.owns(name)) {
				os.Remove(tgtFile)
			}
			copies.forget(name)
			errs = append(errs, fmt.Errorf("%s: %w", agent.FlatName, err))
			continue
		}
		// Replace a link itself; never write through it. A folder here is empty.
		if isLink || isRealFolder(tgtFile) {
			if err := os.Remove(tgtFile); err != nil {
				errs = append(errs, fmt.Errorf("%s: make room for the output: %w", agent.FlatName, err))
				continue
			}
		}
		existing, readErr := os.ReadFile(tgtFile)
		if readErr == nil && bytes.Equal(existing, out) && !force {
			copies.record(name, "") // adopts outputs made before tracking
			copies.recordSource(name, agent.AbsPath)
			result.Linked = append(result.Linked, name)
			continue
		}
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create agent target directory: %w", err)
		}
		if err := os.WriteFile(tgtFile, out, 0644); err != nil {
			errs = append(errs, fmt.Errorf("%s: write target: %w", agent.FlatName, err))
			continue
		}
		copies.record(name, "")
		copies.recordSource(name, agent.AbsPath)
		if readErr == nil {
			result.Updated = append(result.Updated, name)
		} else {
			result.Linked = append(result.Linked, name)
		}
	}

	if !dryRun {
		copies.recordOrigins(agents, spec.OutputExt)
		if err := copies.save(); err != nil {
			errs = append(errs, fmt.Errorf("failed to update agent manifest: %w", err))
		}
	}
	return result, errors.Join(errs...)
}

// SyncAgentsToTarget creates file symlinks in targetDir for each discovered agent.
// Uses merge semantics. Kept for backward compatibility; prefer SyncAgents().
func SyncAgentsToTarget(agents []resource.DiscoveredResource, targetDir string, dryRun, force bool) (*AgentSyncResult, error) {
	return syncAgentsMerge(agents, "", targetDir, dryRun, force, "")
}

// PruneOrphanAgentLinks removes file symlinks in targetDir that point into
// sourceDir but don't correspond to any discovered agent. Links to other
// locations, and the entries that empty keeps, stay. For merge mode only.
func PruneOrphanAgentLinks(targetDir, sourceDir string, agents []resource.DiscoveredResource, empty *EmptySources, dryRun bool) (removed []string, _ error) {
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read agent target directory: %w", err)
	}

	expected := make(map[string]bool, len(agents))
	for _, a := range agents {
		expected[a.FlatName] = true
	}

	// Copies stand in for links when file links are unavailable.
	copies := loadCopyTracker(targetDir)
	copies.followCaseRenames(agents, "", dryRun)
	var errs []error
	owned := maps.Clone(expected)
	copies.keepOtherExtraOutputs(owned, "")
	removed, err = copies.pruneOrphans(owned, empty, dryRun)
	if err != nil {
		errs = append(errs, err)
	}
	if !dryRun {
		if err := copies.save(); err != nil {
			return removed, errors.Join(append(errs, fmt.Errorf("failed to update agent manifest: %w", err))...)
		}
	}

	for _, entry := range entries {
		name := entry.Name()

		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if !utils.IsLinkMode(filepath.Join(targetDir, name), info.Mode()) {
			continue
		}

		if expected[AgentNameOf(targetDir, name, agents)] || !PrunableLink(filepath.Join(targetDir, name), sourceDir) || empty.Keeps(name) {
			continue
		}

		if !dryRun {
			if err := os.Remove(filepath.Join(targetDir, name)); err != nil {
				errs = append(errs, fmt.Errorf("failed to remove orphaned link %s: %w", name, err))
				continue
			}
		}
		removed = append(removed, name)
	}

	return removed, errors.Join(errs...)
}

// PruneOrphanAgentCopies removes tracked copies in targetDir that don't
// correspond to any discovered agent. For copy mode only. outputExt is the
// extension a transform renames outputs to ("" keeps .md); a stale tracked .md
// copy of a transformed agent counts as an orphan. Files skillshare never wrote,
// copies edited since, and those that empty keeps, are preserved.
func PruneOrphanAgentCopies(targetDir string, agents []resource.DiscoveredResource, outputExt string, empty *EmptySources, dryRun bool) (removed []string, _ error) {
	expected := make(map[string]bool, len(agents))
	for _, a := range agents {
		expected[ApplyOutputExt(a.FlatName, outputExt)] = true
	}

	copies := loadCopyTracker(targetDir)
	copies.followCaseRenames(agents, outputExt, dryRun)
	// A copy made before tracking under the pre-transform name is still
	// identical to its agent; adopt it so the renamed output replaces it.
	for _, a := range agents {
		if copies.m.SourceDirs[a.FlatName] != "" || ApplyOutputExt(a.FlatName, outputExt) == a.FlatName {
			continue
		}
		stale := filepath.Join(targetDir, a.FlatName)
		if info, err := os.Lstat(stale); err == nil && info.Mode().IsRegular() && contentEqual(a.AbsPath, stale) {
			copies.record(a.FlatName, "")
		}
	}
	copies.keepOtherExtraOutputs(expected, "")
	removed, err := copies.pruneOrphans(expected, empty, dryRun)
	if !dryRun {
		if saveErr := copies.save(); saveErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to update agent manifest: %w", saveErr))
		}
	}
	return removed, err
}

// DisabledAgentCheck returns a check for target files that collect leaves alone:
// the source root's .agentignore matches the file's name or disables the source
// agent it stands for, which may be nested or, on a case-insensitive disk,
// spelled in another case.
func DisabledAgentCheck(sourcePath string) func(name string) bool {
	ignore := skillignore.ReadAgentIgnoreMatcher(sourcePath)
	if !ignore.HasRules() {
		return func(string) bool { return false }
	}
	// Discovery reads every source agent, so it waits for a file that needs it.
	agents := gosync.OnceValue(func() []resource.DiscoveredResource {
		all, _ := resource.AgentKind{}.DiscoverAll(sourcePath)
		return all
	})
	return func(name string) bool {
		return ignore.Match(name, false) || slices.ContainsFunc(agents(), func(a resource.DiscoveredResource) bool {
			return a.Disabled && (a.FlatName == name ||
				strings.EqualFold(a.FlatName, name) && utils.SameDir(a.AbsPath, filepath.Join(sourcePath, name)))
		})
	}
}

// FindLocalAgents finds local (non-symlinked) agent files in a target directory,
// without those the source disables.
// If the target directory itself is a symlink to sourcePath, it returns no local agents.
func FindLocalAgents(targetDir, sourcePath string) ([]LocalAgentInfo, error) {
	var agents []LocalAgentInfo

	info, err := os.Lstat(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			return agents, nil
		}
		return nil, fmt.Errorf("failed to read agent target directory: %w", err)
	}

	// One directory under two spellings (a dotfiles-style source link)
	// holds no local agents: every entry is already in the source.
	if utils.SameDir(targetDir, sourcePath) {
		return agents, nil
	}

	if utils.IsLinkMode(targetDir, info.Mode()) {
		absLink, err := utils.ResolveLinkTarget(targetDir)
		if err != nil {
			return nil, err
		}
		absSource, _ := filepath.Abs(sourcePath)
		if linkResolvesToSource(absLink, absSource) {
			return agents, nil
		}
		resolved, statErr := os.Stat(targetDir)
		if statErr != nil || !resolved.IsDir() {
			return agents, nil
		}
	}

	// The folder exists by now. On Windows a file in its place also matches
	// os.IsNotExist, so that check here would hide it.
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read agent target directory: %w", err)
	}

	manifest, err := ReadManifest(targetDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}
	copies := &copyTracker{dir: targetDir, m: manifest}
	disabled := DisabledAgentCheck(sourcePath)
	for _, entry := range entries {
		name := entry.Name()

		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}
		if utils.IsHidden(name) || resource.ConventionalExcludes[name] {
			continue
		}
		if copies.owns(name) {
			continue // a copy standing in for a link, not a local agent
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.IsDir() || utils.IsLinkMode(filepath.Join(targetDir, name), info.Mode()) || disabled(name) {
			continue
		}

		agents = append(agents, LocalAgentInfo{
			Name: name,
			Path: filepath.Join(targetDir, name),
		})
	}

	return agents, nil
}

// PullAgent copies a single local agent file from target to source.
func PullAgent(agent LocalAgentInfo, sourcePath string, force bool) error {
	destPath := filepath.Join(sourcePath, agent.Name)
	if utils.SameDir(agent.Path, destPath) {
		return ErrSelfCollect
	}

	if _, err := os.Stat(destPath); err == nil && !force {
		return ErrAlreadyExists
	}

	// Read first and write atomically, so a failure leaves the source as it was.
	data, err := os.ReadFile(agent.Path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", agent.Name, err)
	}
	source, err := sourcefs.Create(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()
	// --force replaces a link itself, never what it points at.
	if force && utils.IsSymlinkOrJunction(destPath) {
		if err := source.Unlink(agent.Name); err != nil {
			return fmt.Errorf("failed to remove existing: %w", err)
		}
	}
	if err := source.WriteFileAtomic(agent.Name, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", agent.Name, err)
	}

	return nil
}

// PullAgents copies multiple local agent files from targets to source.
func PullAgents(agents []LocalAgentInfo, sourcePath string, opts PullOptions) (*PullResult, error) {
	result := &PullResult{
		Failed:   make(map[string]error),
		Warnings: make(map[string]string),
	}

	if !opts.DryRun {
		if err := os.MkdirAll(sourcePath, 0755); err != nil {
			return nil, fmt.Errorf("failed to create agent source dir: %w", err)
		}
	}

	// Dashboard requests can arrive after the source rules have changed.
	disabled := DisabledAgentCheck(sourcePath)
	claimed := make(map[string]string)
	for _, agent := range agents {
		if target, ok := claimed[agent.Name]; ok {
			result.skipDuplicate(agent.Name, target)
			continue
		}
		claimed[agent.Name] = agent.TargetName
		if disabled(agent.Name) {
			result.Skipped = append(result.Skipped, agent.Name)
			result.Warnings[agent.Name] = "disabled in source"
			continue
		}
		if utils.SameDir(agent.Path, filepath.Join(sourcePath, agent.Name)) {
			result.Skipped = append(result.Skipped, agent.Name)
			result.Warnings[agent.Name] = ErrSelfCollect.Error()
			continue
		}
		if opts.DryRun {
			if !opts.Force {
				if _, err := os.Stat(filepath.Join(sourcePath, agent.Name)); err == nil {
					claimed[agent.Name] = ""
					result.Skipped = append(result.Skipped, agent.Name)
					continue
				}
			}
			result.Pulled = append(result.Pulled, agent.Name)
			continue
		}

		err := PullAgent(agent, sourcePath, opts.Force)
		if err != nil {
			if errors.Is(err, ErrAlreadyExists) {
				claimed[agent.Name] = ""
				result.Skipped = append(result.Skipped, agent.Name)
			} else if errors.Is(err, ErrSelfCollect) {
				result.Skipped = append(result.Skipped, agent.Name)
				result.Warnings[agent.Name] = err.Error()
			} else {
				result.Failed[agent.Name] = err
			}
			continue
		}

		result.Pulled = append(result.Pulled, agent.Name)
	}

	return result, nil
}
