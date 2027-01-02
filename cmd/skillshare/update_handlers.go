package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/ui"
	"skillshare/internal/update"
)

// runTrackedRepoUpdate updates one tracked repo and prints what the audit gate
// found. On a terminal it asks whether to keep blocking findings. onReport,
// when set, runs once with the result so far, before any audit output or
// prompt, so the caller can print its own lines above them.
func runTrackedRepoUpdate(uc *updateContext, repoPath string, onProgress func(string), onReport func(*update.TrackedRepoResult)) (*update.TrackedRepoResult, error) {
	printed := false
	printAudit := func(res *update.TrackedRepoResult) {
		if printed {
			return
		}
		printed = true
		if onReport != nil {
			onReport(res)
		}
		if res.Audit == nil {
			return
		}
		printBlockingFindings(res.Audit, res.AcceptedSkipped, res.Threshold, trackedRepoName(uc, repoPath))
		if res.InPlace && res.Audit.HasSeverityAtOrAbove(res.Threshold) {
			ui.Note("These files are already in the checkout; another tool put them there, so blocking the update does not remove them")
		}
	}

	opts := update.TrackedRepoOptions{
		CheckReset:   uc.checkReset,
		ParseOptions: uc.parseOpts,
		SourceDir:    uc.sourcePath,
		Force:        uc.opts.force,
		DryRun:       uc.opts.dryRun,
		SkipAudit:    uc.opts.skipAudit,
		Threshold:    uc.opts.threshold,
		ProjectRoot:  uc.projectRoot,
		Follow:       uc.follow,
		OnProgress:   onProgress,
	}
	declined := false
	if ui.IsTTY() {
		opts.Confirm = func(res *update.TrackedRepoResult) (bool, error) {
			var apply bool
			var err error
			ui.WithLivePaused(func() { // a batch update has a progress bar running
				printAudit(res)
				apply, err = ui.ConfirmAction("Apply anyway?", false)
			})
			declined = err == nil && !apply
			return apply, err
		}
	}

	res, err := update.TrackedRepo(repoPath, opts)
	printAudit(res)

	if res.Overridden {
		if uc.opts.force {
			ui.Warning("Findings at/above %s; proceeding due to --force", res.Threshold)
		}
		if res.RecordErr != nil {
			ui.Warning("Failed to record accepted findings: %v", res.RecordErr)
		} else if res.Recorded > 0 {
			ui.Note(fmt.Sprintf("Recorded %s; future updates won't block on them", plural(res.Recorded, "accepted finding")))
		}
	}
	var blocked *install.AuditGateError
	if declined && errors.As(err, &blocked) && blocked.Rollback == install.CheckoutUnchanged {
		ui.Cancelled("applied")
		uc.markDeclined(trackedRepoName(uc, repoPath))
	}
	var opErr *update.Error
	if errors.As(err, &opErr) && opErr.Stage == update.StageStatus {
		return res, &gitStatusError{err: opErr.Err}
	}
	return res, err
}

// maxLocalChanges caps the paths a refused update lists.
const maxLocalChanges = 20

// printLocalChanges lists the uncommitted paths that stopped an update, real
// changes before those that already are the upstream files.
func printLocalChanges(res *update.TrackedRepoResult) {
	var edits, same []string
	for _, c := range res.LocalChanges {
		path := c.Path
		if quoted := strconv.QuoteToGraphic(path); quoted != `"`+path+`"` {
			path = quoted // a name with control characters must not reach the terminal
		}
		line := strings.TrimSpace(c.Code) + " " + path
		if c.AtUpstream {
			same = append(same, line+" (already matches upstream)")
		} else {
			edits = append(edits, line)
		}
	}
	lines := append(edits, same...)
	for _, line := range lines[:min(len(lines), maxLocalChanges)] {
		ui.Note(line)
	}
	if more := len(lines) - maxLocalChanges; more > 0 {
		ui.Note(fmt.Sprintf("and %d more", more))
	}
	if res.DirtyReason != "" {
		ui.Note("Not updated: " + res.DirtyReason)
	}
}

// trackedRepoName is the repository's path under the source, as the batch
// lists it.
func trackedRepoName(uc *updateContext, repoPath string) string {
	name, err := filepath.Rel(uc.sourcePath, repoPath)
	if err != nil {
		return filepath.Base(repoPath)
	}
	return filepath.ToSlash(name)
}

func updateTrackedRepo(uc *updateContext, repoName string) (out updateResult, updateErr error) {
	defer func() { out.addSingleItem(repoName, "repo", updateErr) }()
	repoPath := filepath.Join(uc.sourcePath, repoName)
	startUpdate := time.Now()

	spinner := ui.StartSpinner("Fetching " + repoName + "...")
	var onProgress func(string)
	if ui.IsTTY() {
		onProgress = func(line string) {
			spinner.Update(line)
		}
	}

	res, err := runTrackedRepoUpdate(uc, repoPath, onProgress, func(res *update.TrackedRepoResult) {
		spinner.Stop()
		if res.Discarded {
			ui.Warning("Discarding local changes (--force)")
		}
		info := res.Info
		if info == nil || info.UpToDate {
			return
		}
		printUpdateRow(ui.MarkOK, repoName, fmt.Sprintf("%s, %s changed (+%d −%d)",
			plural(len(info.Commits), "commit"), plural(info.Stats.FilesChanged, "file"),
			info.Stats.Insertions, info.Stats.Deletions), time.Since(startUpdate))

		printCommitNotes(info.Commits)

		if uc.opts.diff {
			renderDiffSummary(res.Changes)
		}
	})

	var statusErr *gitStatusError
	var opErr *update.Error
	var conflict *update.CommitsConflictError
	switch {
	case errors.As(err, &statusErr):
		printUpdateRow(ui.MarkFail, repoName, statusErr.Error(), 0)
		return updateResult{skipped: 1}, statusErr
	case errors.As(err, &opErr) && opErr.Stage == update.StageDiscard:
		return updateResult{skipped: 1}, err
	case errors.As(err, &conflict):
		printUpdateRow(ui.MarkFail, repoName, conflict.Error(), 0)
		return updateResult{skipped: 1, items: []updateJSONItem{repoConflictItem(repoName, conflict)}}, err
	case errors.As(err, &opErr):
		msg := opErr.Error()
		if !uc.opts.force && opErr.Stage != update.StageFolders && opErr.Stage != update.StageBranch && !errors.Is(err, install.ErrLinkOutside) && !errors.Is(err, install.ErrLoginRefused) {
			msg += " (try --force)"
		}
		printUpdateRow(ui.MarkFail, repoName, msg, 0)
		return updateResult{skipped: 1}, err
	case isSecurityError(err):
		return updateResult{securityFailed: 1, items: []updateJSONItem{securityBlockedItem(repoName, "repo", err)}}, err
	case err != nil:
		// Never reached the audit, such as a repository another process is still updating.
		return updateResult{skipped: 1}, err
	}

	switch res.Status {
	case update.StatusOffBranch:
		err := &offBranchError{reason: install.OffBranchReason(res.Branch, res.TrackedBranch)}
		printUpdateRow(ui.MarkFail, repoName, err.reason, 0)
		fmt.Println()
		ui.Next("git switch "+res.TrackedBranch, "run it in "+repoPath+", then update again")
		return updateResult{skipped: 1, items: []updateJSONItem{{Name: repoName, Type: "repo", Status: "skipped", Error: err.reason}}}, err
	case update.StatusDirty:
		printUpdateRow(ui.MarkFail, repoName, "uncommitted changes", 0)
		printLocalChanges(res)
		fmt.Println()
		scopedNext("skillshare update "+suggestedName(uc.sourcePath, repoName, uc.follow)+" --force", "discard them and update, despite audit findings")
		reason := &dirtyRepoError{detail: res.DirtyDetail(), merge: uc.opts.merge}
		result := updateResult{skipped: 1, items: []updateJSONItem{{Name: repoName, Type: "repo", Status: "skipped", Error: reason.Error()}}}
		if uc.opts.merge {
			return result, errMergeTrackedRepo
		}
		return result, fmt.Errorf("uncommitted changes in repository") // the detail is listed above
	case update.StatusDryRun:
		printUpdateRow(ui.MarkNone, repoName, "would run git pull", 0)
		fmt.Println()
		ui.DryRun()
		return updateResult{skipped: 1}, nil
	}

	if res.MetadataErr != nil {
		ui.Warning("Failed to refresh metadata for %s: %v", repoName, res.MetadataErr)
	}
	for _, w := range res.Warnings {
		ui.Warning("%s", w)
	}
	if res.Status == update.StatusUpToDate {
		printUpdateRow(ui.MarkOK, repoName, "already up to date", time.Since(startUpdate))
		return updateResult{skipped: 1}, nil
	}

	scopedNext("skillshare sync", "link the changes into your targets")
	return updateResult{updated: 1}, nil
}

func updateRegularSkill(uc *updateContext, skillName string) (updateResult, error) {
	skillPath := filepath.Join(uc.sourcePath, skillName)

	// Read metadata to get source
	store, storeErr := install.LoadMetadataWithMigration(uc.sourcePath, "")
	if storeErr != nil {
		return updateResult{skipped: 1}, fmt.Errorf("cannot read metadata for '%s': %w", skillName, storeErr)
	}
	meta := store.GetByPath(skillName)
	if meta == nil || meta.Source == "" {
		return updateResult{skipped: 1}, fmt.Errorf("skill '%s' has no source metadata, cannot update", skillName)
	}

	modified := !uc.opts.force && meta.LocallyModified(skillPath, uc.follow)
	if modified && meta.IsLocalSource() && !uc.opts.all {
		// A skill replaced by a folder of other skills cannot be forced either.
		if err := install.CheckFolderAdditions(skillName, skillPath, "", meta, uc.follow); err != nil {
			return updateResult{skipped: 1}, err
		}
	}
	if modified && (!uc.opts.merge || meta.IsLocalSource()) {
		skipped := updateResult{skipped: 1, items: []updateJSONItem{{Name: skillName, Type: "skill", Status: "skipped", Error: modifiedSkillReason}}}
		if uc.opts.dryRun {
			mark, action := skillPreview(uc.opts, true, false, "")
			printUpdateRow(mark, skillName, action, 0)
			fmt.Println()
			ui.DryRun()
			return skipped, nil
		}
		// Only a skill named on purpose fails; --all and --group skip it as the batch path does.
		if uc.opts.all || len(uc.opts.groups) > 0 {
			printUpdateRow(ui.MarkWarn, skillName, modifiedSkillReason, 0)
			printModifiedSkillNext(suggestedName(uc.sourcePath, skillName, uc.follow), meta.IsLocalSource() || meta.IsCommand())
			return skipped, nil
		}
		printUpdateRow(ui.MarkFail, skillName, modifiedSkillReason, 0)
		printModifiedSkillNext(suggestedName(uc.sourcePath, skillName, uc.follow), meta.IsLocalSource() || meta.IsCommand())
		return skipped, fmt.Errorf("local changes in skill")
	}

	from := "from " + sourceLabel(meta.Source)
	if uc.opts.dryRun {
		if err := previewRefusal(uc, skillPath, meta, modified); err != nil {
			printUpdateRow(ui.MarkFail, skillName, err.Error(), 0)
			fmt.Println()
			ui.DryRun()
			return updateResult{skipped: 1}, fmt.Errorf("update failed: %w", err)
		}
		mark, action := skillPreview(uc.opts, false, modified, " "+from)
		printUpdateRow(mark, skillName, action, 0)
		fmt.Println()
		printUpstreamNotChecked(uc.opts)
		ui.DryRun()
		return updateResult{skipped: 1}, nil
	}

	startUpdate := time.Now()
	// Parse source and reinstall
	source, err := install.RecordedSource(meta, uc.parseOpts)
	if err != nil {
		return updateResult{skipped: 1}, fmt.Errorf("invalid source in metadata: %w", err)
	}
	// Preserve branch from original install
	source.ApplyRecordedBranch(meta.Branch)

	// Snapshot before update for --diff
	var beforeHashes map[string]string
	if uc.opts.diff {
		beforeHashes, _ = install.ComputeFileHashes(skillPath, uc.follow)
	}

	spinner := ui.StartSpinner("Updating " + skillName + "...")

	installOpts := uc.makeInstallOpts()
	if ui.IsTTY() {
		installOpts.OnProgress = func(line string) {
			spinner.Update(line)
		}
	}
	if modified {
		installOpts.MergeBase = meta
	}

	result, err := install.Install(source, skillPath, installOpts)
	if err != nil {
		spinner.Stop()
		if result != nil {
			uc.noteNewUpstream(result.NewUpstream) // before a prune drops the baseline
		}

		var conflict *install.MergeConflictError
		if errors.As(err, &conflict) {
			printUpdateRow(ui.MarkFail, skillName, "conflicting changes · kept the local version", 0)
			for _, f := range conflict.Files {
				ui.Note(f)
			}
			hint := suggestedName(uc.sourcePath, skillName, uc.follow)
			scopedNext("skillshare check "+hint+" --diff", "see your changes",
				"skillshare update "+hint+" --force", "discard them and reinstall")
			return updateResult{skipped: 1, items: []updateJSONItem{mergeConflictItem(skillName, err)}}, fmt.Errorf("merge conflicts in %s", skillName)
		}

		var kept *install.FolderKeptError
		if errors.As(err, &kept) {
			item, warning := keptFolder(skillName, kept)
			printWarningLines([]string{warning}, uc.opts.jsonOutput)
			return updateResult{skipped: 1, items: []updateJSONItem{item}, resolveWarnings: []string{warning}}, nil
		}

		// Stale skill: subdir deleted from upstream
		if isStaleError(err) {
			// A merge reaches here with an edited skill, which only --force may discard.
			if modified {
				printUpdateRow(ui.MarkWarn, skillName, "stale — deleted upstream · kept for its local changes", 0)
				hint := suggestedName(uc.sourcePath, skillName, uc.follow)
				scopedNext("skillshare check "+hint+" --diff", "see your changes",
					"skillshare update "+hint+" --prune --force", "discard them and remove the skill")
				return updateResult{skipped: 1}, nil
			}
			if uc.opts.prune {
				pruneErr := pruneSkill(skillPath, skillName, uc)
				if pruneErr == nil {
					pruneRegistry([]string{skillName}, uc)
					printUpdateRow(ui.MarkWarn, skillName, "pruned — deleted upstream", 0)
					return updateResult{pruned: 1}, nil
				}
				printUpdateRow(ui.MarkFail, skillName, pruneErr.Error(), 0)
				return updateResult{skipped: 1}, pruneErr
			}
			printUpdateRow(ui.MarkWarn, skillName, "stale — deleted upstream", 0)
			displayStaleWarning([]string{skillName})
			return updateResult{skipped: 1}, nil
		}

		if isSecurityError(err) {
			return updateResult{securityFailed: 1, items: []updateJSONItem{securityBlockedItem(skillName, "skill", err)}}, err
		}
		if errors.Is(err, install.ErrCommandNotApproved) {
			warning := notApprovedWarning(skillName, suggestedName(uc.sourcePath, skillName, uc.follow), err)
			printWarningLines([]string{warning}, uc.opts.jsonOutput)
			return updateResult{skipped: 1, resolveWarnings: []string{warning}, items: []updateJSONItem{{Name: skillName, Type: "skill", Status: "skipped", Error: err.Error()}}}, nil
		}

		printUpdateRow(ui.MarkFail, skillName, err.Error(), 0)
		printCommandFailed(filepath.ToSlash(skillName), meta.Source, err)
		return updateResult{skipped: 1}, fmt.Errorf("update failed: %w", err)
	}

	spinner.Stop()
	uc.noteNewUpstream(result.NewUpstream)
	if result.Action == "up-to-date" {
		printUpdateRow(ui.MarkOK, skillName, "no upstream changes", time.Since(startUpdate))
		return updateResult{upToDate: 1}, nil
	}
	if modified {
		from = "merged local changes · " + from
	}
	printUpdateRow(ui.MarkOK, skillName, from, time.Since(startUpdate))
	renderInstallWarningsWithResult("", result.Warnings, uc.opts.auditVerbose, result)

	if uc.opts.diff {
		afterHashes, _ := install.ComputeFileHashes(skillPath, uc.follow)
		renderHashDiffSummary(beforeHashes, afterHashes)
	}

	// updateSingleSkill prints this with what the update found upstream.
	if len(uc.newUpstream) == 0 {
		scopedNext("skillshare sync", "link the changes into your targets")
	}

	if modified {
		return updateResult{updated: 1, items: []updateJSONItem{{Name: skillName, Type: "skill", Status: "merged"}}}, nil
	}
	return updateResult{updated: 1}, nil
}

// previewRefusal returns why the update a dry run previews would keep the
// installed skill as it is, as far as can be told without a fetch.
func previewRefusal(uc *updateContext, skillPath string, meta *install.MetadataEntry, merge bool) error {
	source, err := install.RecordedSource(meta, uc.parseOpts)
	if err != nil {
		source = nil // the update reports it
	}
	opts := uc.makeInstallOpts()
	if merge {
		opts.MergeBase = meta
	}
	return opts.CheckUpdate(source, skillPath, meta)
}

// printModifiedSkillNext suggests what to do with a skill update skipped
// because of its local edits.
func printModifiedSkillNext(name string, local bool) {
	if local {
		scopedNext("skillshare check "+name+" --diff", "see the changes",
			"skillshare update "+name+" --force", "discard them and reinstall")
		return
	}
	scopedNext("skillshare check "+name+" --diff", "see the changes",
		"skillshare update "+name+" --merge", "keep them and merge upstream changes",
		"skillshare update "+name+" --force", "discard them and reinstall")
}

// mergeConflictItem is the --json item for an update --merge that conflicted.
func mergeConflictItem(name string, err error) updateJSONItem {
	return updateJSONItem{Name: name, Type: "skill", Status: "conflict", Error: err.Error()}
}

// repoConflictItem is the --json item for a tracked repo whose own commits
// conflict with upstream.
func repoConflictItem(name string, err error) updateJSONItem {
	return updateJSONItem{Name: name, Type: "repo", Status: "conflict", Error: err.Error()}
}

// securityBlockedItem is the --json item for an update blocked by the security audit.
func securityBlockedItem(name, itemType string, err error) updateJSONItem {
	return updateJSONItem{Name: name, Type: itemType, Status: "security_blocked", Error: err.Error()}
}

// updateTrackedRepoQuick updates a single tracked repo in batch mode.
// Output is suppressed; caller handles display via progress bar.
// Returns (updated, auditResult, error).
func updateTrackedRepoQuick(uc *updateContext, repoPath string) (bool, *audit.Result, error) {
	res, err := runTrackedRepoUpdate(uc, repoPath, nil, nil)
	var opErr *update.Error
	var conflict *update.CommitsConflictError
	if errors.As(err, &conflict) {
		return false, nil, conflict
	}
	if errors.As(err, &opErr) && !errors.Is(err, install.ErrLinkOutside) {
		return false, nil, err
	}
	if err != nil {
		return false, res.Audit, err
	}
	if res.Status == update.StatusOffBranch {
		return false, nil, &offBranchError{reason: install.OffBranchReason(res.Branch, res.TrackedBranch)}
	}
	if res.Status == update.StatusDirty {
		return false, nil, &dirtyRepoError{detail: res.DirtyDetail(), merge: uc.opts.merge}
	}
	return res.Status == update.StatusUpdated || (uc.checkReset != nil && res.Discarded), res.Audit, nil
}

// errMergeTrackedRepo is --merge on a tracked repo with uncommitted changes.
// Only an installed skill or agent has a recorded base to merge from (#1350).
var errMergeTrackedRepo = errors.New("uncommitted changes in repository; --merge does not apply to tracked repositories, commit the changes and update again")

// dirtyRepoError is a tracked repo that a batch update skipped because of its
// uncommitted changes. merge marks a run with --merge.
type dirtyRepoError struct {
	detail string
	merge  bool
}

func (e *dirtyRepoError) Error() string {
	switch {
	case e.merge:
		return errMergeTrackedRepo.Error()
	case e.detail != "":
		return "uncommitted changes in repository; " + e.detail
	}
	return "uncommitted changes in repository"
}

// offBranchError is a tracked repo that update skipped because its checkout
// is not on the branch it tracks (#1172). Pulling would merge upstream into
// the checked-out branch, so neither --force nor --all pulls it.
type offBranchError struct{ reason string }

func (e *offBranchError) Error() string { return "not on the tracked branch: " + e.reason }

// updateSkillFromMeta updates a skill using its metadata in batch mode.
// Output is suppressed; caller handles display via progress bar.
// If cachedMeta is non-nil it is used directly; otherwise metadata is loaded from the store.
// merge merges the skill's local edits into the update (update --merge).
// Returns (updated, installResult, error).
func updateSkillFromMeta(uc *updateContext, skillPath string, cachedMeta *install.MetadataEntry, merge bool) (bool, *install.InstallResult, error) {
	if _, err := os.Stat(skillPath); err != nil {
		return false, nil, nil
	}
	if uc.opts.dryRun {
		return false, nil, previewRefusal(uc, skillPath, cachedMeta, merge)
	}

	meta := cachedMeta
	if meta == nil {
		store, storeErr := install.LoadMetadataWithMigration(uc.sourcePath, "")
		if storeErr != nil {
			return false, nil, storeErr
		}
		// GetByPath handles both full-path keys and legacy basename+group keys.
		if rel, relErr := filepath.Rel(uc.sourcePath, skillPath); relErr == nil {
			meta = store.GetByPath(filepath.ToSlash(rel))
		}
		if meta == nil || meta.Source == "" {
			return false, nil, nil
		}
	}

	source, err := install.RecordedSource(meta, uc.parseOpts)
	if err != nil {
		return false, nil, nil
	}
	source.ApplyRecordedBranch(meta.Branch)

	opts := uc.makeInstallOpts()
	if merge {
		opts.MergeBase = meta
	}
	result, err := install.Install(source, skillPath, opts)
	if result != nil {
		uc.noteNewUpstream(result.NewUpstream)
	}
	if err != nil {
		return false, nil, err
	}

	return true, result, nil
}

// renderDiffSummary prints the candidate's file-level changes, before publication.
func renderDiffSummary(changes []git.FileChange) {
	if len(changes) == 0 {
		return
	}

	ui.Section("Files changed")
	const maxFiles = 20
	for i, c := range changes {
		if i >= maxFiles {
			ui.Note(fmt.Sprintf("… and %d more", len(changes)-maxFiles))
			break
		}
		var marker string
		switch c.Status {
		case "A":
			marker = "+"
		case "D":
			marker = "-"
		default:
			marker = "~"
		}
		detail := fmt.Sprintf("  %s %s", marker, c.Path)
		if c.LinesAdded > 0 || c.LinesDeleted > 0 {
			detail += fmt.Sprintf(" (+%d -%d)", c.LinesAdded, c.LinesDeleted)
		}
		if c.OldPath != "" {
			detail += fmt.Sprintf(" (from %s)", c.OldPath)
		}
		fmt.Println(detail)
	}
}

// renderHashDiffSummary prints a file-level change summary by comparing
// file hashes before and after an update. Works for non-git skill updates.
func renderHashDiffSummary(beforeHashes, afterHashes map[string]string) {
	type fileChange struct {
		path   string
		marker string // "+", "-", "~"
	}

	var changes []fileChange

	// Added or modified
	for path, afterHash := range afterHashes {
		beforeHash, existed := beforeHashes[path]
		if !existed {
			changes = append(changes, fileChange{path: path, marker: "+"})
		} else if beforeHash != afterHash {
			changes = append(changes, fileChange{path: path, marker: "~"})
		}
	}

	// Removed
	for path := range beforeHashes {
		if _, exists := afterHashes[path]; !exists {
			changes = append(changes, fileChange{path: path, marker: "-"})
		}
	}

	if len(changes) == 0 {
		ui.Note("No file changes")
		return
	}

	// Sort for deterministic output
	sort.Slice(changes, func(i, j int) bool {
		return changes[i].path < changes[j].path
	})

	ui.Section("Files changed")
	const maxFiles = 20
	for i, c := range changes {
		if i >= maxFiles {
			ui.Note(fmt.Sprintf("… and %d more", len(changes)-maxFiles))
			break
		}
		fmt.Printf("  %s %s\n", c.marker, c.path)
	}
}

// printCommitNotes lists up to five pulled commits in dim text.
func printCommitNotes(commits []git.CommitInfo) {
	const maxCommits = 5
	for i, c := range commits {
		if i >= maxCommits {
			ui.Note(fmt.Sprintf("… and %d more", len(commits)-maxCommits))
			break
		}
		ui.Note(c.Hash + "  " + truncateString(c.Message, 60))
	}
}

// printUpdateRow reports one skill or tracked repo: its name, a dim detail
// and, when known, how long it took.
func printUpdateRow(mark, name, detail string, took time.Duration) {
	value := name
	if detail != "" {
		value += " " + ui.DimText("· "+detail)
	}
	value += ui.Took(took)
	ui.Row(mark, "Update", value, ui.RowWidth("Update", "Audit"))
}

// isSecurityError returns true if the error originated from the audit gate.
// Security-related errors wrap audit.ErrBlocked, or install.ErrAuditScanFailed
// when a reinstall's audit could not run.
func isSecurityError(err error) bool {
	return errors.Is(err, audit.ErrBlocked) || errors.Is(err, install.ErrAuditScanFailed)
}

func truncateString(s string, maxLen int) string { return truncateStr(s, maxLen) }
