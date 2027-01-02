// Package update holds update operations shared by the CLI and the dashboard.
package update

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"skillshare/internal/audit"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

// Status is how far TrackedRepo got when it returned without an error.
type Status string

const (
	StatusUpdated  Status = "updated"
	StatusUpToDate Status = "up-to-date"
	// StatusDirty means uncommitted changes stopped the update. Changes that
	// already are the upstream files do not stop it; see TrackedRepo.
	StatusDirty Status = "dirty"
	// StatusOffBranch means the checkout is not on the branch the repo tracks,
	// so the update did not pull. Force does not change this.
	StatusOffBranch Status = "off-branch"
	// StatusDryRun means the pull was not run.
	StatusDryRun Status = "dry-run"
)

// Stage names the step of TrackedRepo that failed before the audit gate.
type Stage string

const (
	StageStatus  Stage = "status"
	StageDiscard Stage = "discard"
	StagePull    Stage = "pull"
	StageBranch  Stage = "branch"
	StageLinks   Stage = "links"
	StageFolders Stage = "folders"
)

// Error is a failure before the audit gate. A blocked audit is reported as
// *install.AuditGateError instead.
type Error struct {
	Stage Stage
	Err   error
}

func (e *Error) Error() string {
	switch e.Stage {
	case StageStatus:
		return fmt.Sprintf("failed to check git status: %v", e.Err)
	case StageDiscard:
		return fmt.Sprintf("failed to discard changes: %v", e.Err)
	case StageLinks, StageFolders, StageBranch:
		return fmt.Sprintf("update refused: %v", e.Err)
	}
	return fmt.Sprintf("git pull failed: %v", e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// CommitsConflictError is a pull that stopped because upstream changed the same
// lines as the checkout's own commits. Force keeps those commits, so it stops too.
type CommitsConflictError struct {
	RepoPath string
	Files    []string
}

func (e *CommitsConflictError) Error() string {
	return fmt.Sprintf("your commits conflict with upstream in %s; merge them with git in %s", strings.Join(e.Files, ", "), e.RepoPath)
}

// TrackedRepoOptions configures one tracked-repo update.
type TrackedRepoOptions struct {
	// SourceDir is the source root that holds the repo's metadata and accepted
	// findings.
	SourceDir    string
	ParseOptions install.ParseOptions
	// Force discards uncommitted changes and lets audit findings through. It
	// keeps commits of the checkout's own and merges upstream into them; without
	// any it resets to upstream. It never overrides a scan that could not run.
	Force       bool
	DryRun      bool
	SkipAudit   bool
	Threshold   string
	ProjectRoot string // non-empty audits with the project's rules
	Follow      *sourcewalk.Follow
	// CheckReset restricts a forced reset to the caller's selection.
	CheckReset func(candidate string) error
	// Confirm is asked once when findings would block and Force is unset. It
	// receives the result so far (Info, Audit, Threshold, AcceptedSkipped).
	// Nil, false or an error rejects the candidate without changing the checkout.
	Confirm    func(*TrackedRepoResult) (bool, error)
	OnProgress func(string)
}

// TrackedRepoResult is always returned, also next to an error, filled as far
// as the update got.
type TrackedRepoResult struct {
	Status Status
	// Branch and TrackedBranch are what the checkout has checked out ("HEAD"
	// when detached) and the branch its metadata records; set with StatusOffBranch.
	Branch        string
	TrackedBranch string
	Discarded     bool // Force discarded uncommitted changes (in a dry run: would)
	// LocalChanges lists the uncommitted paths and DirtyReason says what beside
	// them stopped the update, if anything; set with StatusDirty.
	LocalChanges []git.LocalChange
	DirtyReason  string
	// InPlace means the new files were in the checkout before the update, so a
	// blocked audit does not keep them out of it.
	InPlace   bool
	Info      *git.UpdateInfo  // set once the candidate pull succeeded
	Changes   []git.FileChange // candidate diff, also available before publication
	Audit     *audit.Result    // nil when the audit was skipped or could not scan
	Threshold string           // normalized block threshold of the audit

	AcceptedSkipped int      // findings ignored because they were accepted earlier
	Overridden      bool     // blocking findings were let through by Force or Confirm
	Recorded        int      // findings newly recorded as accepted
	RecordErr       error    // recording accepted findings failed; the update stays applied
	MetadataChanged bool     // the repo's entry under SourceDir was rewritten
	MetadataErr     error    // refreshing metadata failed; the update stays applied
	Warnings        []string // git submodules the pulled checkout leaves empty
}

// ChangesAtUpstream counts the local changes that already are the upstream files.
func (r *TrackedRepoResult) ChangesAtUpstream() int {
	n := 0
	for _, c := range r.LocalChanges {
		if c.AtUpstream {
			n++
		}
	}
	return n
}

// TrackedRepo updates one tracked repo: it refuses or discards uncommitted
// changes, pulls and audits in isolation, publishes the approved revision,
// and refreshes the repo's metadata. A checkout whose files another tool, such
// as a file sync, already brought to the upstream commit has nothing to lose,
// so it is audited and published like a clean one (#1350).
func TrackedRepo(repoPath string, opts TrackedRepoOptions) (*TrackedRepoResult, error) {
	res := &TrackedRepoResult{}

	if !opts.DryRun {
		unlock, err := install.LockCheckout(repoPath)
		if err != nil {
			return res, err
		}
		defer unlock()
	}

	// Before the dirty check and dry run: neither --force nor a discard makes
	// a pull here safe, since it would merge upstream into the wrong branch.
	if branch, tracked, off := install.OffTrackedBranch(opts.SourceDir, repoPath); off {
		res.Status, res.Branch, res.TrackedBranch = StatusOffBranch, branch, tracked
		return res, nil
	}

	// Force resets the checkout anyway, so it does not need a readable status.
	changes, overrides, err := git.ChangesForUpdate(repoPath, !opts.Force)
	if err != nil && !opts.Force {
		return res, &Error{Stage: StageStatus, Err: err}
	}
	dirty := len(changes) != 0
	compare := dirty && !opts.Force
	if compare {
		res.LocalChanges = changes
		if opts.DryRun {
			res.Status, res.DirtyReason = StatusDirty, "a dry run does not compare them with upstream"
			return res, nil
		}
	}
	if opts.DryRun {
		res.Discarded = dirty && opts.Force
		res.Status = StatusDryRun
		return res, nil
	}

	// --force can discard local changes, but it cannot restore a missing
	// upstream branch. The same diagnosis applies when fetch fails while
	// comparing a dirty checkout with upstream.
	failedPull := func(err error) (*TrackedRepoResult, error) {
		err = install.NameRefusedOriginLogin(repoPath, err)
		if missing, head := git.MissingOriginBranch(repoPath, err, opts.ParseOptions); missing != "" {
			return res, &Error{Stage: StageBranch, Err: fmt.Errorf("origin no longer has tracked branch %q; its default branch is %q. To follow it, save any local work before reinstalling with the same name and destination using --track --force", missing, head)}
		}
		if compare {
			res.Status, res.DirtyReason = StatusDirty, notCompared(err)
			return res, nil
		}
		return res, &Error{Stage: StagePull, Err: err}
	}
	candidate, err := install.StageGitUpdate(repoPath, opts.Force, opts.ParseOptions)
	if err != nil {
		return failedPull(err)
	}
	defer candidate.Close()
	if err := git.RequireFullCloneBranch(candidate); err != nil {
		return failedPull(err)
	}

	publish := candidate.Publish
	var info *git.UpdateInfo
	if compare {
		info, err = adoptUpstream(candidate.Path, repoPath, overrides, res, opts)
		if err != nil {
			return failedPull(err)
		}
		if info == nil {
			res.Status = StatusDirty
			return res, nil
		}
		res.InPlace, publish = true, candidate.PublishInPlace
	} else {
		// Asked of the checkout: the candidate has no reflog of upstream.
		authEnv := git.AuthEnvForRepo(repoPath, opts.ParseOptions)
		ownCommits := install.HasOwnCommits(repoPath, "", authEnv)
		pull := git.PullWithProgress
		switch {
		case opts.Force && ownCommits:
			pull = git.ForcePullKeepingCommits
		case opts.Force:
			pull = git.ForcePullWithProgress
		}
		if info, err = pull(candidate.Path, authEnv, opts.OnProgress); err != nil {
			var conflict *git.PullConflictError
			if errors.As(err, &conflict) {
				if ownCommits {
					err = &CommitsConflictError{RepoPath: repoPath, Files: conflict.Paths()}
				} else {
					// Every commit here came from origin, but not all are on its branch:
					// a rewrite dropped them, or a lock pins a commit of another branch.
					err = fmt.Errorf("the installed commit is not on the upstream branch, which may have rewritten its history; the two versions conflict in %s, and %s was not changed", strings.Join(conflict.Paths(), ", "), repoPath)
				}
			}
			// An ordinary pull can keep local override files until upstream
			// adds the same path. Surface that refusal to agent batches,
			// which otherwise skip a failed pull as if nothing changed.
			if !opts.Force {
				if conflict := git.CheckLocalOverrides(candidate.Path, "@{upstream}", overrides); conflict != nil {
					return res, fmt.Errorf("%v: %w", conflict, install.NameRefusedOriginLogin(repoPath, err))
				}
			}
			return failedPull(err)
		}
	}
	res.Info = info
	if !info.UpToDate {
		res.Changes, _ = git.GetChangedFiles(candidate.Path, info.BeforeHash, info.AfterHash)
	}

	// Checked before the audit, whose block offers --force and --skip-audit,
	// neither of which lets such an update through.
	if !info.UpToDate {
		if err := candidate.HoldsTrackedFolders(info.AfterHash); err != nil {
			return res, &Error{Stage: StageFolders, Err: err}
		}
		if err := candidate.LinksWithin(); err != nil {
			return res, &Error{Stage: StageLinks, Err: err}
		}
	}

	if !info.UpToDate && !opts.SkipAudit {
		if opts.OnProgress != nil {
			opts.OnProgress("Auditing update candidate...")
		}
		if err := auditPulled(candidate.Path, repoPath, res, opts); err != nil {
			return res, err
		}
	}

	// Recheck after staging: edits may have appeared since the initial check.
	// Publish rejects subsequent changes to the checkout.
	if opts.Force && opts.CheckReset != nil {
		if err := opts.CheckReset(candidate.Path); err != nil {
			return res, err
		}
	}

	if err := publish(info.AfterHash); err != nil {
		return res, &Error{Stage: StagePull, Err: err}
	}
	res.Discarded = dirty && opts.Force
	if res.Overridden {
		res.Recorded, res.RecordErr = install.RecordAcceptedFindings(opts.SourceDir, repoPath, res.Audit, res.Threshold)
	}

	if !info.UpToDate {
		res.Warnings = install.SubmoduleWarnings(repoPath, git.AuthEnvForRepo(repoPath, opts.ParseOptions))
	}

	res.MetadataChanged, res.MetadataErr = refreshMetadata(repoPath, opts)
	res.Status = StatusUpdated
	if info.UpToDate {
		res.Status = StatusUpToDate
	}
	return res, nil
}

// adoptUpstream compares res.LocalChanges with upstream in the candidate. It
// returns nil, with the reason in res, unless the whole checkout already is the
// upstream commit and moving to it loses nothing.
func adoptUpstream(candidatePath, repoPath string, overrides []string, res *TrackedRepoResult, opts TrackedRepoOptions) (*git.UpdateInfo, error) {
	info, differing, err := git.AdoptUpstream(candidatePath, overrides, git.AuthEnvForRepo(repoPath, opts.ParseOptions), opts.OnProgress)
	if err != nil && !errors.Is(err, git.ErrUnpushed) {
		return nil, err
	}
	differs := make(map[string]bool, len(differing))
	for _, path := range differing {
		differs[path] = true
	}
	staged := false
	for i := range res.LocalChanges {
		c := &res.LocalChanges[i]
		c.AtUpstream = !differs[c.Path]
		staged = staged || c.Staged()
	}
	switch {
	case err != nil:
		res.DirtyReason = err.Error()
		return nil, nil
	case res.ChangesAtUpstream() < len(res.LocalChanges):
		return nil, nil // the listed edits are the reason
	case len(differing) > 0:
		res.DirtyReason = "other files here still differ from upstream"
		return nil, nil
	case staged:
		res.DirtyReason = "some of them are staged"
		return nil, nil
	}
	return info, nil
}

// DirtyDetail says in one line how the local changes compare with upstream and
// why they stopped the update, or "" when they are plain edits.
func (r *TrackedRepoResult) DirtyDetail() string {
	var parts []string
	if n := r.ChangesAtUpstream(); n > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d already match upstream", n, len(r.LocalChanges)))
	}
	if r.DirtyReason != "" {
		parts = append(parts, r.DirtyReason)
	}
	return strings.Join(parts, "; ")
}

func notCompared(err error) string {
	// The error can quote file names and several lines of Git output.
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, err.Error())
	return "could not compare them with upstream: " + strings.TrimSpace(text)
}

func auditPulled(candidatePath, repoPath string, res *TrackedRepoResult, opts TrackedRepoOptions) error {
	fill := func(g *install.AuditGateResult) {
		res.Audit, res.Threshold, res.AcceptedSkipped, res.Overridden = g.Audit, g.Threshold, g.AcceptedSkipped, g.Overridden
	}
	gate := install.AuditGate{
		SourceDir:   opts.SourceDir,
		RepoPath:    candidatePath,
		AcceptPath:  repoPath,
		BeforeHash:  res.Info.BeforeHash,
		Candidate:   true,
		Threshold:   opts.Threshold,
		ProjectRoot: opts.ProjectRoot,
		Follow:      opts.Follow,
		Override:    opts.Force,
	}
	if opts.Confirm != nil {
		gate.Confirm = func(g *install.AuditGateResult) (bool, error) {
			fill(g)
			return opts.Confirm(res)
		}
	}
	g, err := gate.Run()
	if g != nil {
		fill(g)
	}
	return err
}

func refreshMetadata(repoPath string, opts TrackedRepoOptions) (bool, error) {
	rel, err := filepath.Rel(opts.SourceDir, repoPath)
	if err != nil {
		return false, err
	}
	return install.RefreshTrackedRepoMetadata(opts.SourceDir, rel, repoPath, opts.Follow)
}
