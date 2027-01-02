package check

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"

	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// AgentCheckResult holds the check result for a single agent.
type AgentCheckResult struct {
	Name     string `json:"name"`
	Source   string `json:"source,omitempty"`
	Version  string `json:"version,omitempty"`
	RepoURL  string `json:"repoUrl,omitempty"`
	Branch   string `json:"branch,omitempty"`
	RepoPath string `json:"repoPath,omitempty"`
	Status   string `json:"status"` // "up_to_date", "drifted", "dirty", "local", "error", "update_available"
	Message  string `json:"message,omitempty"`
	// TrackedRelPath preserves the discovered filename, including extension case.
	TrackedRelPath string `json:"-"`
	// UpstreamChanged marks a drifted agent whose remote has moved on, so
	// update agents --merge has upstream changes to merge into it.
	UpstreamChanged bool `json:"upstreamChanged,omitempty"`
	// DefaultBranch is the branch the remote HEAD points at, for an agent that
	// recorded no branch. Only the dashboard links with it, so check --json
	// leaves it out.
	DefaultBranch string `json:"-"`
	// LocalSourceChanged marks a drifted agent whose local source changed too.
	// Unlike UpstreamChanged there is no recorded version to merge from.
	LocalSourceChanged bool `json:"-"`
	// localHash is the recorded hash of an agent installed from a local folder.
	localHash string
	// treeHash is the git blob hash of the agent file it was installed from.
	treeHash string
}

// versionUnknownNote is the message of an agent with a source and no recorded
// version: an update could take an edit for an older version and overwrite it.
func versionUnknownNote(name string) string {
	into := ""
	if group := path.Dir(name); group != "." {
		into = " --into " + group
	}
	return "installed version unknown, so it is not updated; install it again from its source with --force" + into + " to follow it, which replaces local edits"
}

// CheckAgents scans the agents source directory for installed agents and
// compares their file hashes against metadata to detect drift.
// Uses resource.AgentKind{}.Discover() to recurse into subdirectories.
// store holds the metadata, nil to read it from agentsDir.
func CheckAgents(agentsDir string, store *install.MetadataStore) []AgentCheckResult {
	discovered, err := resource.AgentKind{}.Discover(agentsDir)
	if err != nil {
		return nil
	}
	return CheckDiscoveredAgents(agentsDir, store, discovered)
}

// CheckDiscoveredAgents checks the supplied agents against their installed metadata.
// store is as for CheckAgents.
func CheckDiscoveredAgents(agentsDir string, store *install.MetadataStore, discovered []resource.DiscoveredResource) []AgentCheckResult {
	var loadErr error
	if store == nil {
		// Load centralized metadata store (auto-migrates any lingering sidecars).
		store, loadErr = install.LoadMetadata(agentsDir)
	}

	repos := map[string]AgentCheckResult{} // a tracked repo is checked once for all its agents
	var results []AgentCheckResult
	for _, d := range discovered {
		if loadErr != nil {
			// Surface corruption instead of silently treating all agents as local.
			key := d.RelPath[:len(d.RelPath)-len(".md")]
			results = append(results, AgentCheckResult{
				Name:    key,
				Status:  "error",
				Message: "invalid metadata: " + loadErr.Error(),
			})
			continue
		}
		if d.RepoRelPath == "" {
			results = append(results, checkOneAgent(store, d.SourcePath, d.RelPath))
			continue
		}
		result, seen := repos[d.RepoRelPath]
		if !seen {
			result = checkTrackedAgentRepo(agentsDir, d.RepoRelPath)
			repos[d.RepoRelPath] = result
		}
		result.TrackedRelPath = d.RelPath
		result.Name = d.RelPath[:len(d.RelPath)-len(".md")]
		results = append(results, result)
	}

	return results
}

// checkTrackedAgentRepo checks the repo at repoRel. The result holds for each
// agent inside it; the caller fills in the name.
func checkTrackedAgentRepo(agentsDir, repoRel string) AgentCheckResult {
	result := AgentCheckResult{RepoPath: filepath.Join(agentsDir, filepath.FromSlash(repoRel))}

	if !install.IsGitRepo(result.RepoPath) {
		result.Status = "local"
		return result
	}

	// Update skips such a checkout. Returned before RepoURL is set, so the
	// remote probe, which would compare the wrong branch, leaves it out too.
	if branch, tracked, off := install.OffTrackedBranch(agentsDir, result.RepoPath); off {
		result.Status = "error"
		result.Message = install.OffBranchReason(branch, tracked)
		return result
	}

	repoURL, _ := git.GetRemoteURL(result.RepoPath)
	version, _ := git.GetCurrentFullHash(result.RepoPath)
	result.Source = repoURL
	result.RepoURL = repoURL
	result.Version = version
	if branch, err := git.GetCurrentBranch(result.RepoPath); err == nil && branch != "HEAD" {
		result.Branch = branch
	}

	if repoURL == "" || version == "" {
		result.Status = "local"
		return result
	}

	if changes, _, _ := git.ChangesForUpdate(result.RepoPath, false); len(changes) != 0 {
		result.Status = "dirty"
		result.Message = "tracked repo has uncommitted changes"
		return result
	}

	result.Status = "up_to_date"
	return result
}

// checkOneAgent checks a single agent file against the centralized metadata store.
// sourcePath is the absolute path to the .md file; relPath is relative to the
// agents root (e.g. "demo/code-reviewer.md").
func checkOneAgent(store *install.MetadataStore, sourcePath, relPath string) AgentCheckResult {
	fileName := filepath.Base(relPath)
	key := relPath[:len(relPath)-len(".md")]
	result := AgentCheckResult{Name: key}

	entry := store.GetByPath(key)
	if entry == nil || entry.Source == "" {
		result.Status = "local"
		return result
	}

	result.Source = entry.Source
	result.Version = entry.Version
	result.RepoURL = entry.RepoURL
	result.Branch = entry.Branch
	result.treeHash = entry.TreeHash

	if entry.AgentSourceLost() {
		result.Status = "error"
		result.Message = install.ErrAgentSourceLost.Error()
		return result
	}

	// Compare file hash
	if entry.FileHashes == nil || entry.FileHashes[fileName] == "" {
		result.Status = "local"
		result.Message = versionUnknownNote(filepath.ToSlash(key))
		return result
	}
	if entry.IsLocalSource() {
		result.localHash = entry.FileHashes[fileName]
	}

	currentHash, err := utils.FileHashFormatted(sourcePath)
	if err != nil {
		result.Status = "error"
		result.Message = "cannot hash file"
		return result
	}

	if currentHash == entry.FileHashes[fileName] {
		result.Status = "up_to_date"
	} else {
		result.Status = "drifted"
		result.Message = "file content changed since install"
	}

	return result
}

// CompareLocalAgentSources checks the agents installed from a local folder
// against the file they were installed from. projectRoot is the base of
// relative sources; "" in global mode.
func CompareLocalAgentSources(results []AgentCheckResult, projectRoot string) {
	for i := range results {
		r := &results[i]
		if r.localHash == "" || r.Status == "error" {
			continue
		}
		path, ok := install.RecordedLocalPath(r.Source, projectRoot)
		if !ok {
			continue
		}
		hash, err := utils.FileHashFormatted(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			r.Status, r.Message = "error", "local source not found: "+path
		case err != nil:
			r.Status, r.Message = "error", "cannot read local source: "+err.Error()
		case hash == r.localHash:
		case r.Status == "up_to_date":
			r.Status, r.Message = "update_available", "local source changed"
		case r.Status == "drifted":
			r.LocalSourceChanged = true
			r.Message += "; its source changed too (update it with --force to replace your edits)"
		}
	}
}

// agentRemotes groups the agents that have RepoURL + Version by the remote
// branch they were installed from: the branches in the order first seen, and
// the indexes of each one's agents.
func agentRemotes(results []AgentCheckResult) ([]remoteKey, map[remoteKey][]int) {
	groups := make(map[remoteKey][]int)
	var refs []remoteKey
	for i, r := range results {
		if r.RepoURL == "" || r.Version == "" {
			continue
		}
		ref := remoteKey{url: r.RepoURL, branch: r.Branch}
		if _, ok := groups[ref]; !ok {
			refs = append(refs, ref)
		}
		groups[ref] = append(groups[ref], i)
	}
	return refs, groups
}

// AgentRemotes counts the remote branches EnrichAgentResultsWithRemote probes
// for results.
func AgentRemotes(results []AgentCheckResult) int {
	refs, _ := agentRemotes(results)
	return len(refs)
}

// EnrichAgentResultsWithRemote checks agents that have RepoURL + Version
// against the remote head of the branch they were installed from.
// Each remote branch is probed once; every agent is compared with its own version.
func EnrichAgentResultsWithRemote(results []AgentCheckResult, onDone func(), parseOpts install.ParseOptions) {
	refs, groups := agentRemotes(results)
	if len(refs) == 0 {
		return
	}

	inputs := make([]URLCheckInput, len(refs))
	for i, ref := range refs {
		inputs[i] = URLCheckInput{RepoURL: ref.url, Branch: ref.branch, ParseOptions: parseOpts}
	}

	outputs := ParallelCheckURLs(inputs, onDone)

	for i, out := range outputs {
		// Fetched once per remote, and only when an agent's commit moved.
		var trees *RemoteTrees
		fetched := false
		for _, idx := range groups[refs[i]] {
			results[idx].DefaultBranch = out.DefaultBranch
			if out.Err != nil {
				results[idx].Status = "error"
				results[idx].Message = out.Err.Error()
				continue
			}
			// The remote hash is abbreviated; a tracked repo records the full one.
			if out.RemoteHash == "" || strings.HasPrefix(results[idx].Version, out.RemoteHash) {
				continue
			}
			// A moved commit alone does not mean the agent changed: its file's
			// blob hash, when recorded, decides.
			if hash := results[idx].treeHash; hash != "" {
				if !fetched {
					trees, fetched = FetchRemoteTreeHashesForRef(refs[i].url, refs[i].branch, parseOpts), true
				}
				if trees != nil && trees.Hashes[install.AgentBlobPath(results[idx].Source, parseOpts)] == hash {
					continue
				}
			}
			switch results[idx].Status {
			case "up_to_date":
				results[idx].Status = "update_available"
				results[idx].Message = "newer version available"
			case "drifted":
				results[idx].UpstreamChanged = true
				results[idx].Message += UpstreamChangedNote
			}
		}
	}
}
