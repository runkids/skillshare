package install

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/gitenv"
)

func handleUpdate(source *Source, destPath string, result *InstallResult, opts InstallOptions) (*InstallResult, error) {
	result.SkillPath = destPath

	// For git repos without subdir, use git pull for true single-skill repo
	// installs. Legacy installs of repo-root orchestrators (root SKILL.md plus
	// child skills) used to be full repository clones; migrate those through the
	// discovery installer so the root skill becomes SKILL.md-only.
	wholeRepo := source.IsGit() && !source.HasSubdir()
	pullInPlace := wholeRepo && IsGitRepo(destPath) && checkoutOnBranch(destPath, source.Branch)
	if pullInPlace && opts.MergeBase != nil {
		// A merge stages the new version and swaps it in like a reinstall, which
		// would replace a followed checkout: the user's own clone.
		if _, followed := opts.SourceFollow.Resolve(destPath); followed {
			return nil, fmt.Errorf("%s is a linked git checkout; merge upstream changes there with git", destPath)
		}
		pullInPlace = false
	}
	// A config install copies such a repository whole, without its .git folder.
	plainCopy := wholeRepo && opts.MergeBase == nil && !IsGitRepo(destPath)
	if (pullInPlace || plainCopy) && hasDescendantSkillFile(destPath) {
		migrated, err := updateRepoRootOrchestrator(source, destPath, result, opts)
		if migrated || err != nil {
			return result, err
		}
	}
	if pullInPlace {
		if opts.DryRun {
			result.Action = "would update (git pull)"
			return result, nil
		}

		unlock, err := LockCheckout(destPath)
		if err != nil {
			return nil, err
		}
		defer unlock()

		if err := checkFollowedCheckoutClean(destPath, opts); err != nil {
			return nil, err
		}

		threshold, err := audit.NormalizeThreshold(opts.AuditThreshold)
		if err != nil {
			threshold = audit.DefaultThreshold()
		}
		result.AuditThreshold = threshold

		// Pull and audit an isolated candidate. The checkout that tools read
		// moves only to an approved revision, so nothing unaudited is published
		// while a question is open, after a block, or if the process dies.
		// update --force discards local edits, which a pull refuses to merge over. A
		// followed checkout is the user's own clone and must be clean, so it keeps pulling.
		_, followed := opts.SourceFollow.Resolve(destPath)
		discard := opts.Reinstall && !followed
		candidate, err := StageGitUpdate(destPath, discard, opts.ParseOptions)
		if err != nil {
			return nil, fmt.Errorf("failed to stage update: %w", err)
		}
		defer candidate.Close()
		pull := gitPull
		if discard {
			pull = gitForcePull
		}
		if err := pull(candidate.Path, source.authEnv(), opts.OnProgress); err != nil {
			return nil, fmt.Errorf("failed to update: %w", err)
		}
		afterHash, err := getGitFullHash(candidate.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to read the updated commit: %w", err)
		}

		var gate *AuditGateResult
		if opts.SkipAudit {
			result.AuditSkipped = true
		} else if afterHash != candidate.BeforeHash {
			// Checked before the audit, whose block offers --force and
			// --skip-audit, neither of which lets such a link through.
			if err := candidate.LinksWithin(); err != nil {
				return nil, err
			}
			acceptRoot, acceptPath := opts.auditAcceptTarget(destPath)
			gate, err = auditGateFailClosed(AuditGate{
				SourceDir:   acceptRoot,
				RepoPath:    candidate.Path,
				AcceptPath:  acceptPath,
				BeforeHash:  candidate.BeforeHash,
				Candidate:   true,
				Threshold:   threshold,
				ProjectRoot: opts.AuditProjectRoot,
				Follow:      opts.SourceFollow,
				Override:    opts.AuditOverride,
				Confirm:     opts.auditConfirmFor(destPath),
			})
			if err != nil {
				return nil, err
			}
		}
		if err := candidate.Publish(afterHash); err != nil {
			return nil, fmt.Errorf("failed to publish audited update: %w", err)
		}
		if gate != nil {
			result.AuditRiskScore = gate.Audit.RiskScore
			result.AuditRiskLabel = gate.Audit.RiskLabel
			if gate.Overridden {
				result.Warnings = append(result.Warnings, recordAcceptedWarning(opts.SourceDir, destPath, gate.Audit, threshold)...)
			}
		}

		// Update centralized metadata timestamp and file hashes.
		meta, _ := ReadMeta(destPath)
		if meta == nil {
			meta = NewMetaFromSource(source)
		}
		if hash, err := getGitCommit(destPath); err == nil {
			meta.Version = hash
		}
		meta.Commit, _ = getGitFullHash(destPath)
		if meta.Subdir != "" {
			meta.TreeHash = getSubdirTreeHash(destPath, meta.Subdir)
		}
		if hashes, hashErr := ComputeFileHashes(destPath, opts.SourceFollow); hashErr == nil {
			meta.FileHashes = hashes
		}
		if err := opts.recordMeta(destPath, meta); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
		}

		result.Action = "updated"
		return result, nil
	}

	// For other cases (e.g., git with subdir), reinstall automatically
	// --update implies willingness to reinstall when git pull is not possible

	if err := opts.checkReplacement(destPath); err != nil {
		return nil, err
	}
	if opts.DryRun {
		if err := opts.CheckUpdate(source, destPath, recordedEntry(destPath, opts.SourceDir)); err != nil {
			return nil, err
		}
		result.Action = "would reinstall from source"
		return result, nil
	}

	// Safe update: install to temp first, then swap
	tempDir, err := os.MkdirTemp("", "skillshare-update-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	tempDest := filepath.Join(tempDir, "skill")

	entry := opts.MergeBase
	if entry == nil && (source.IsGit() || source.Type == SourceTypeLocalPath) {
		entry = recordedEntry(destPath, opts.SourceDir)
	}
	recordedSubdir := ""
	if entry != nil && source.IsGit() && repoURLsMatch(entry.RepoURL, source.CloneURL) {
		recordedSubdir = entry.Subdir
	}

	// An unchanged folder of skills is left alone here; the fetch that a
	// repository's skills share does the same for them.
	var unlessAt *MetadataEntry
	if opts.UpdateAll && !opts.Reinstall && opts.MergeBase == nil && IsFolderInstall(destPath, entry) {
		unlessAt = entry
	}

	// Install to temp location first.
	// Force is NOT set: tempDest is fresh, so no overwrite needed.
	// AuditOverride is forwarded so --force can still override the audit gate
	// without granting overwrite semantics.
	innerResult, err := Install(source, tempDest, InstallOptions{
		Name:             opts.Name,
		Force:            false,
		AuditOverride:    opts.AuditOverride,
		AuditConfirm:     opts.AuditConfirm,
		DryRun:           false,
		Update:           false,
		OnProgress:       opts.OnProgress,
		SkipAudit:        opts.SkipAudit,
		AuditThreshold:   opts.AuditThreshold,
		AuditProjectRoot: opts.AuditProjectRoot,
		AuditAcceptRoot:  opts.SourceDir,
		AuditAcceptPath:  destPath,
		skillFileOnly:    isSkillFileOnlyLocalInstall(source, destPath, opts.SourceDir),
		recordedSubdir:   recordedSubdir,
		unlessAt:         unlessAt,
		noBaseline:       true,
	})
	if err != nil {
		// Installation failed - original skill is preserved
		if innerResult != nil {
			result.upstream = innerResult.upstream
		}
		return result, err
	}
	if unlessAt != nil && innerResult.Action == "up-to-date" {
		result.upstream = innerResult.upstream
		result.Action = innerResult.Action
		return result, nil
	}
	// Preserve metadata generated during the temp install, then write it against
	// the real destination after the swap. Writing the temp install directly to
	// opts.SourceDir would create ../../ temp-path keys for nested skills.
	updatedMeta := readTempUpdateMeta(tempDir)
	if updatedMeta != nil {
		updatedMeta.Locked = source.Locked
		// A direct reinstall copies the whole tree. Resolve the selector before
		// keepInstalledShape removes children: their names can affect the root.
		if updatedMeta.SkillFilter == "" && entry != nil && entry.SkillFilter != "" && source.IsGit() &&
			entry.Subdir == updatedMeta.Subdir && repoURLsMatch(entry.RepoURL, updatedMeta.RepoURL) {
			updatedMeta.setSkillFilter(tempDest, discoverSkillsIn(tempDest, tempDest, true), opts.ParseOptions)
		}
		// Keep the discovery layout across direct Git reinstalls, including
		// an empty legacy layout that excluded dependency skills.
		if source.IsGit() && entry != nil {
			updatedMeta.Layout = entry.Layout
		}
		if !source.IsGit() && updatedMeta.Layout == LayoutDirectory && entry.leavesOutNestedSkills() {
			updatedMeta.Layout = LayoutOwnFiles
		}
	}
	trimmed, err := keepInstalledShape(entry, source, tempDest)
	if err != nil {
		return nil, fmt.Errorf("failed to keep the installed layout: %w", err)
	}
	if trimmed && updatedMeta != nil {
		hashes, err := ComputeFileHashes(tempDest)
		if err != nil {
			return nil, fmt.Errorf("failed to hash the new version: %w", err)
		}
		updatedMeta.FileHashes = hashes
	}
	// A branch or upstream commit that dropped SKILL.md would replace a skill
	// with a plain folder.
	if skillFileExists(destPath) && !skillFileExists(tempDest) {
		if source.IsGit() && !holdsRenamedSkillFile(tempDest) {
			result.upstream = innerResult.upstream
			return result, errSkillFileGoneUpstream
		}
		return nil, errSkillFileGone
	}
	if opts.MergeBase == nil {
		if err := opts.checkUpdateAll(destPath, tempDest, entry); err != nil {
			return nil, err
		}
	}
	// So would a source folder that was emptied, or is not mounted.
	if !skillFileExists(tempDest) && !holdsSkill(tempDest) && holdsSkill(destPath, opts.SourceFollow) {
		if opts.UpdateAll {
			return nil, &FolderKeptError{Reason: "its source has no skills"}
		}
		return nil, fmt.Errorf("the source has no skills; kept the installed ones")
	}
	rel, err := filepath.Rel(opts.SourceDir, destPath)
	if err != nil {
		return nil, err
	}
	if opts.MergeBase == nil {
		if entry == nil {
			entry = recordedEntry(destPath, opts.SourceDir)
		}
		if err := CheckFolderAdditions(filepath.ToSlash(rel), destPath, tempDest, entry, opts.SourceFollow); err != nil {
			return nil, err
		}
	}
	// The repository listing reaches the caller even when the merge leaves this
	// skill alone, so a sibling added upstream is reported and not absorbed.
	if innerResult != nil {
		result.upstream = innerResult.upstream
	}
	if opts.MergeBase != nil {
		changed, err := mergeLocalEdits(opts.MergeBase, destPath, tempDest, opts)
		if err != nil {
			return nil, err
		}
		if !changed {
			// Upstream left this skill alone: keep the local files, record the
			// new version.
			if updatedMeta != nil {
				if err := opts.recordMeta(destPath, updatedMeta); err != nil {
					result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
				}
			}
			result.Action = "up-to-date"
			return result, nil
		}
		// tempDest is the merge now: a skill taken out here stays out of it.
		if err := opts.checkUpdateAll(destPath, tempDest, entry); err != nil {
			return nil, err
		}
		if err := checkMergeAdditions(filepath.ToSlash(rel), destPath, opts.MergeBase); err != nil {
			return nil, err
		}
	}

	// Propagate audit results and warnings from inner install
	if innerResult != nil {
		result.AuditRiskScore = innerResult.AuditRiskScore
		result.AuditRiskLabel = innerResult.AuditRiskLabel
		result.AuditSkipped = innerResult.AuditSkipped
		result.AuditThreshold = innerResult.AuditThreshold
		result.Warnings = append(result.Warnings, innerResult.Warnings...)
	}

	// Installation succeeded - now safe to remove original and move new
	if err := SwapStagedIntoSource(opts.SourceDir, tempDest, destPath, opts.SourceFollow); err != nil {
		return nil, err
	}

	if updatedMeta != nil {
		if err := opts.recordMeta(destPath, updatedMeta); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
		}
	}

	result.Action = "reinstalled"
	if opts.MergeBase != nil {
		result.Action = "merged"
	}
	return result, nil
}

func readTempUpdateMeta(tempDir string) *SkillMeta {
	store, err := LoadMetadata(tempDir)
	if err != nil {
		return nil
	}
	entry := store.Get("skill")
	if entry == nil {
		return nil
	}
	return &SkillMeta{
		Source:      entry.Source,
		Kind:        entry.Kind,
		Type:        entry.Type,
		InstalledAt: entry.InstalledAt,
		RepoURL:     entry.RepoURL,
		Subdir:      entry.Subdir,
		SkillFilter: entry.SkillFilter,
		Version:     entry.Version,
		TreeHash:    entry.TreeHash,
		FileHashes:  entry.FileHashes,
		Layout:      entry.Layout,
		Branch:      entry.Branch,
		Commit:      entry.Commit,
	}
}

func hasDescendantSkillFile(root string) bool {
	found := false
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || found {
			return nil
		}
		if info.IsDir() {
			if path != root && info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Name() == "SKILL.md" && filepath.Dir(path) != root {
			found = true
		}
		return nil
	})
	return found
}

func updateRepoRootOrchestrator(source *Source, destPath string, result *InstallResult, opts InstallOptions) (bool, error) {
	discovery, err := DiscoverFromGitWithProgress(source, opts.OnProgress)
	if err != nil {
		return false, fmt.Errorf("failed to discover repository for orchestrator update: %w", err)
	}
	defer CleanupDiscovery(discovery)

	rootSkill, ok := repoRootOrchestratorRoot(discovery)
	if !ok {
		return false, nil
	}

	if err := opts.checkReplacement(destPath); err != nil {
		return true, err
	}
	if opts.DryRun {
		result.Action = "would reinstall root skill"
		return true, nil
	}

	tempDir, err := os.MkdirTemp("", "skillshare-update-*")
	if err != nil {
		return true, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	tempDest := filepath.Join(tempDir, "skill")
	innerResult, err := installFromDiscoveryInternal(discovery, rootSkill, tempDest, InstallOptions{
		Name:             opts.Name,
		Force:            false,
		AuditOverride:    opts.AuditOverride,
		AuditConfirm:     opts.AuditConfirm,
		DryRun:           false,
		Update:           false,
		OnProgress:       opts.OnProgress,
		SkipAudit:        opts.SkipAudit,
		AuditThreshold:   opts.AuditThreshold,
		AuditProjectRoot: opts.AuditProjectRoot,
		AuditAcceptRoot:  opts.SourceDir,
		AuditAcceptPath:  destPath,
	}, false)
	if err != nil {
		return true, err
	}
	if innerResult != nil {
		result.AuditRiskScore = innerResult.AuditRiskScore
		result.AuditRiskLabel = innerResult.AuditRiskLabel
		result.AuditSkipped = innerResult.AuditSkipped
		result.AuditThreshold = innerResult.AuditThreshold
		result.Warnings = append(result.Warnings, innerResult.Warnings...)
	}
	if err := opts.checkUpdateAll(destPath, tempDest, nil); err != nil {
		return true, err
	}

	if err := SwapStagedIntoSource(opts.SourceDir, tempDest, destPath, opts.SourceFollow); err != nil {
		return true, err
	}

	if paths, ok := discovery.upstreamPaths(); ok {
		result.upstream = &upstreamListing{source: discovery.Source, paths: paths}
	}
	fullSource, fullSubdir := discoveredSkillSourceParts(discovery, rootSkill)
	if err := writeDiscoveredSkillMetadata(discovery, rootSkill, destPath, fullSource, fullSubdir, opts); err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write metadata: %v", err))
	}

	result.Action = "reinstalled"
	return true, nil
}

func repoRootOrchestratorRoot(discovery *DiscoveryResult) (SkillInfo, bool) {
	if discovery == nil || discovery.Source == nil || discovery.Source.HasSubdir() {
		return SkillInfo{}, false
	}
	for _, skill := range discovery.Skills {
		if skill.Path == "." && descendantSkillPaths(discovery, skill) != nil {
			return skill, true
		}
	}
	return SkillInfo{}, false
}

// checkoutOnBranch reports whether a pull keeps a checkout on branch. An empty
// branch is the remote default the clone tracks, and a commit pin is checked
// out detached on purpose; any other branch needs a fresh clone.
func checkoutOnBranch(repoPath, branch string) bool {
	if branch == "" || IsCommitSHA(branch) {
		return true
	}
	current, err := currentBranch(repoPath)
	return err == nil && current == branch
}

// currentBranch returns the branch repoPath has checked out, or "HEAD" when
// it is detached. It reads the full ref: a tag of the same name makes the
// short forms print "heads/<branch>".
func currentBranch(repoPath string) (string, error) {
	out, err := gitenv.Command("-C", repoPath, "symbolic-ref", "-q", "HEAD").Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "HEAD", nil
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "refs/heads/"), err
}
