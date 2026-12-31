package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/gitenv"
	"skillshare/internal/sourcewalk"
)

// Audit rollback resets the whole checkout, so followed user repositories
// must be clean before pulling even when their edits do not conflict upstream.
func checkFollowedCheckoutClean(repoPath string, opts InstallOptions) error {
	checkout, followed := opts.SourceFollow.Resolve(repoPath)
	if !followed {
		return nil
	}
	status, err := gitOutput(checkout, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return fmt.Errorf("cannot check Git status of followed checkout %s; resolve the status error and commit or stash changes before updating: %w", checkout, err)
	}
	if status != "" {
		return fmt.Errorf("uncommitted changes in followed checkout %s: commit or stash them before updating", checkout)
	}
	return nil
}

// auditInstalledResource runs the audit gate shared by skill and agent installs.
// scan performs the actual scan; cleanupOnBlock removes the installed artifact
// when the scan fails, or when findings at/above threshold fire and --force is
// not set.
func auditInstalledResource(
	destPath string,
	result *InstallResult,
	opts InstallOptions,
	scan func() (*audit.Result, error),
	cleanupOnBlock func() error,
) error {
	if opts.SkipAudit {
		result.AuditSkipped = true
		result.AuditThreshold = opts.AuditThreshold
		result.Warnings = append(result.Warnings, "audit skipped (--skip-audit)")
		return nil
	}

	threshold, err := audit.NormalizeThreshold(opts.AuditThreshold)
	if err != nil {
		threshold = audit.DefaultThreshold()
	}
	result.AuditThreshold = threshold

	scanResult, err := scan()
	if err != nil {
		return scanFailedError(destPath, err, cleanupOnBlock)
	}
	result.AuditRiskScore = scanResult.RiskScore
	result.AuditRiskLabel = scanResult.RiskLabel
	if result.AuditRiskLabel == "" && len(scanResult.Findings) == 0 {
		result.AuditRiskLabel = "CLEAN"
	}
	scanResult.Threshold = threshold
	acceptRoot, acceptPath := opts.auditAcceptTarget(destPath)
	acceptedSkipped := ApplyAcceptedFindings(acceptRoot, acceptPath, scanResult)
	scanResult.IsBlocked = scanResult.HasSeverityAtOrAbove(threshold)

	if len(scanResult.Findings) == 0 {
		return nil
	}

	for _, f := range scanResult.Findings {
		result.Warnings = append(result.Warnings, auditFindingWarning(f))
	}

	// --force overrides first; otherwise the terminal's answer decides. The
	// accepted findings are recorded either way, so the next update does not
	// ask about them again.
	override, how := opts.AuditOverride, "--force"
	var confirmErr error
	if scanResult.IsBlocked && !override {
		if confirm := opts.auditConfirmFor(destPath); confirm != nil {
			ok, err := confirm(&AuditGateResult{Audit: scanResult, Threshold: threshold, AcceptedSkipped: acceptedSkipped})
			override, how, confirmErr = ok && err == nil, "confirmation", err
		}
	}

	if scanResult.IsBlocked && !override {
		details := blockedFindingDetails(scanResult.Findings, threshold)
		if confirmErr != nil {
			details = append(details, fmt.Sprintf("(confirmation failed: %v)", confirmErr))
		}
		if cleanupErr := cleanupOnBlock(); cleanupErr != nil {
			return fmt.Errorf(
				"security audit failed — findings at/above %s detected:\n%s\n\nAutomatic cleanup failed for %s: %v\nManual removal is required: %w",
				threshold,
				strings.Join(details, "\n"),
				destPath,
				cleanupErr,
				audit.ErrBlocked,
			)
		}
		return fmt.Errorf(
			"security audit failed — findings at/above %s detected:\n%s\n\nUse --force to override or --skip-audit to bypass scanning: %w",
			threshold,
			strings.Join(details, "\n"),
			audit.ErrBlocked,
		)
	}

	if scanResult.IsBlocked && override {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings at/above block threshold (%s); proceeding due to %s", threshold, how))
		result.Warnings = append(result.Warnings, recordAcceptedWarning(acceptRoot, acceptPath, scanResult, threshold)...)
	} else if !scanResult.IsBlocked {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings detected, but none at/above block threshold (%s)", threshold))
	}

	return nil
}

// ErrAuditScanFailed marks an install refused because its audit could not run.
var ErrAuditScanFailed = errors.New("audit scan failed")

// scanFailedError removes an install whose audit could not run. --force does
// not override it: accepting findings is not accepting an unaudited install.
// It does not wrap audit.ErrBlocked, so callers do not offer --force.
func scanFailedError(path string, scanErr error, cleanup func() error) error {
	if cleanupErr := cleanup(); cleanupErr != nil {
		return fmt.Errorf("%w: %v\n\nAutomatic cleanup failed for %s: %v\nManual removal is required", ErrAuditScanFailed, scanErr, path, cleanupErr)
	}
	return fmt.Errorf("%w: %w\n\nFix the cause or use --skip-audit to bypass scanning", ErrAuditScanFailed, scanErr)
}

// auditInstalledSkill audits a skill whose metadata is not written yet, so the
// source it comes from is passed in for the publisher checks (#1330).
func auditInstalledSkill(destPath string, source *Source, result *InstallResult, opts InstallOptions) error {
	scan := func() (*audit.Result, error) {
		return audit.ScanSkillFrom(destPath, source.recordedRepoURL(), opts.AuditProjectRoot, opts.SourceFollow)
	}
	cleanup := func() error { return removeAll(destPath) }
	return auditInstalledResource(destPath, result, opts, scan, cleanup)
}

func auditInstalledAgent(destFile string, result *InstallResult, opts InstallOptions) error {
	scan := func() (*audit.Result, error) {
		if opts.AuditProjectRoot != "" {
			return audit.ScanFileForProject(destFile, opts.AuditProjectRoot)
		}
		return audit.ScanFile(destFile)
	}
	// Agents are single .md files. After removing the file, walk up any
	// newly-empty parent directories (e.g. into-subdir) so a blocked install
	// leaves nothing behind.
	cleanup := func() error {
		if err := removeAll(destFile); err != nil {
			return err
		}
		cleanEmptyInstallParents(destFile, opts.SourceDir)
		return nil
	}
	return auditInstalledResource(destFile, result, opts, scan, cleanup)
}

func cleanEmptyInstallParents(path, stopAt string) {
	stopAt = filepath.Clean(stopAt)
	dir := filepath.Dir(filepath.Clean(path))
	for dir != stopAt && dir != "." && dir != "/" {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}
		_ = os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}

// cameWithRepo tells a folder of the repository from one made in the checkout,
// such as a .venv: Git tracks nothing in the latter. When Git cannot tell, the
// folder counts as part of the repository. Paths are compared on disk, since a
// case-insensitive or Unicode-normalizing file system can name a tracked folder
// differently from Git.
func cameWithRepo(repoPath string) func(relDir string) bool {
	return func(relDir string) bool {
		out, err := gitenv.Command("-C", repoPath, "ls-files", "-z").Output()
		if err != nil || len(out) == 0 {
			return true
		}
		parts := strings.Split(relDir, "/")
		seen := map[string]bool{}
		for _, tracked := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
			// A shorter path can only match as a submodule that holds the folder.
			names := strings.Split(tracked, "/")
			n := min(len(names), len(parts))
			prefix := strings.Join(names[:n], "/")
			if seen[prefix] {
				continue
			}
			seen[prefix] = true
			if prefix == strings.Join(parts[:n], "/") || sameFile(repoPath, prefix, strings.Join(parts[:n], "/")) {
				return true
			}
		}
		return false
	}
}

// sameFile does not follow links: a tracked link to a folder is not that folder.
func sameFile(root, a, b string) bool {
	infoA, errA := os.Lstat(filepath.Join(root, filepath.FromSlash(a)))
	infoB, errB := os.Lstat(filepath.Join(root, filepath.FromSlash(b)))
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// auditTrackedRepo scans an entire tracked repo directory for security threats.
// It blocks installation when findings are at or above configured threshold
// unless force is enabled. On block or a failed scan, the repo directory is
// removed.
func auditTrackedRepo(repoPath string, result *TrackedRepoResult, opts InstallOptions) error {
	if opts.SkipAudit {
		result.AuditSkipped = true
		result.AuditThreshold = opts.AuditThreshold
		result.Warnings = append(result.Warnings, "audit skipped (--skip-audit)")
		return nil
	}

	threshold, err := audit.NormalizeThreshold(opts.AuditThreshold)
	if err != nil {
		threshold = audit.DefaultThreshold()
	}
	result.AuditThreshold = threshold

	scanResult, err := audit.ScanIncomingRepo(repoPath, opts.AuditProjectRoot, opts.SourceFollow, cameWithRepo(repoPath))
	if err != nil {
		return scanFailedError(repoPath, err, func() error { return removeAll(repoPath) })
	}
	result.AuditRiskScore = scanResult.RiskScore
	result.AuditRiskLabel = scanResult.RiskLabel
	if result.AuditRiskLabel == "" && len(scanResult.Findings) == 0 {
		result.AuditRiskLabel = "CLEAN"
	}
	scanResult.Threshold = threshold
	acceptRoot, acceptPath := opts.auditAcceptTarget(repoPath)
	ApplyAcceptedFindings(acceptRoot, acceptPath, scanResult)
	scanResult.IsBlocked = scanResult.HasSeverityAtOrAbove(threshold)

	if len(scanResult.Findings) == 0 {
		return nil
	}

	for _, f := range scanResult.Findings {
		result.Warnings = append(result.Warnings, auditFindingWarning(f))
	}

	if scanResult.IsBlocked && !opts.AuditOverride {
		details := blockedFindingDetails(scanResult.Findings, threshold)
		if removeErr := removeAll(repoPath); removeErr != nil {
			return fmt.Errorf(
				"security audit failed — findings at/above %s detected in tracked repository:\n%s\n\nAutomatic cleanup failed for %s: %v\nManual removal is required: %w",
				threshold,
				strings.Join(details, "\n"),
				repoPath,
				removeErr,
				audit.ErrBlocked,
			)
		}
		return fmt.Errorf(
			"security audit failed — findings at/above %s detected in tracked repository:\n%s\n\nUse --force to override or --skip-audit to bypass scanning: %w",
			threshold,
			strings.Join(details, "\n"),
			audit.ErrBlocked,
		)
	}

	if scanResult.IsBlocked && opts.AuditOverride {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings at/above block threshold (%s); proceeding due to --force", threshold))
		result.Warnings = append(result.Warnings, recordAcceptedWarning(acceptRoot, acceptPath, scanResult, threshold)...)
	} else if !scanResult.IsBlocked {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings detected, but none at/above block threshold (%s)", threshold))
	}

	return nil
}

// RollbackState says what the audit gate did to the checkout when it blocked.
type RollbackState int

const (
	// RolledBack means the checkout is back at the pre-pull commit.
	RolledBack RollbackState = iota
	// RollbackUnavailable means no pre-pull commit was known.
	RollbackUnavailable
	// RollbackFailed means the reset failed and pulled content may remain.
	RollbackFailed
	// CheckoutUnchanged means only an isolated candidate was changed.
	CheckoutUnchanged
)

// AuditGate is the fail-closed audit of a git checkout that has just been
// pulled. A candidate is discarded on block; a live checkout is reset.
type AuditGate struct {
	SourceDir   string // root the accepted findings are stored under
	RepoPath    string
	AcceptPath  string // path the accepted findings are keyed on; RepoPath when empty
	BeforeHash  string // pre-pull commit; without it nothing is let through
	Candidate   bool   // isolated checkout: rejection must not reset the live repo
	Threshold   string
	ProjectRoot string // non-empty scans with the project's audit rules
	Follow      *sourcewalk.Follow
	// Override lets findings at/above the threshold through (--force). A scan
	// that could not run stays blocked: "I accept these findings" is not the
	// same as "I could not be told any".
	Override bool
	// Confirm is asked once when findings would block and Override is unset.
	// Nil, false or an error blocks.
	Confirm func(*AuditGateResult) (bool, error)
}

// AuditGateResult is what the scan found. It is also returned next to an
// *AuditGateError when findings blocked.
type AuditGateResult struct {
	Name            string // the resource the findings belong to; set for installs, not for tracked repos
	Audit           *audit.Result
	Threshold       string // normalized
	AcceptedSkipped int    // findings an earlier override accepted
	Overridden      bool   // blocking findings were let through
	Unanswered      bool   // set by AuditConfirm when the user left the question with esc or ctrl+c
}

// AuditGateError reports a blocked update. It wraps audit.ErrBlocked.
type AuditGateError struct {
	ScanErr    error // the scan could not run; nil when findings blocked
	Threshold  string
	BeforeHash string
	Rollback   RollbackState
	ResetErr   error // set when Rollback is RollbackFailed
}

// RollbackNote describes the state of the checkout after the block.
func (e *AuditGateError) RollbackNote() string {
	switch e.Rollback {
	case CheckoutUnchanged:
		return "candidate rejected; checkout unchanged"
	case RollbackUnavailable:
		return "rollback commit unavailable, update aborted and repository state is unknown"
	case RollbackFailed:
		return fmt.Sprintf("WARNING: rollback also failed: %v — malicious content may remain", e.ResetErr)
	}
	return "rolled back"
}

func (e *AuditGateError) Error() string {
	return e.message("security audit failed") + ": " + audit.ErrBlocked.Error()
}

// message words the block starting with subject, e.g. "security audit failed".
func (e *AuditGateError) message(subject string) string {
	head := fmt.Sprintf("%s — findings at/above %s detected", subject, e.Threshold)
	if e.ScanErr != nil {
		head = fmt.Sprintf("%s: %v", subject, e.ScanErr)
	}
	switch e.Rollback {
	case CheckoutUnchanged:
		return head + " — " + e.RollbackNote() + " (use --skip-audit to bypass)"
	case RollbackUnavailable:
		return subject + " — " + e.RollbackNote()
	case RollbackFailed:
		return head + "; " + e.RollbackNote()
	}
	return head + " — rolled back (use --skip-audit to bypass)"
}

func (e *AuditGateError) Unwrap() error { return audit.ErrBlocked }

// Run scans the checkout and decides whether the pulled content stays.
func (g AuditGate) Run() (*AuditGateResult, error) {
	threshold, err := audit.NormalizeThreshold(g.Threshold)
	if err != nil {
		threshold = audit.DefaultThreshold()
	}
	if g.BeforeHash == "" {
		return nil, &AuditGateError{Threshold: threshold, Rollback: RollbackUnavailable}
	}

	acceptPath := g.AcceptPath
	if acceptPath == "" {
		acceptPath = g.RepoPath
	}
	if g.Candidate {
		if err := prepareCandidateAudit(g.SourceDir, acceptPath, g.RepoPath); err != nil {
			return nil, g.block(&AuditGateError{ScanErr: err, Threshold: threshold})
		}
	}
	scanResult, err := audit.ScanIncomingRepo(g.RepoPath, g.ProjectRoot, g.Follow, cameWithRepo(g.RepoPath))
	if err != nil {
		return nil, g.block(&AuditGateError{ScanErr: err, Threshold: threshold})
	}

	res := &AuditGateResult{Audit: scanResult, Threshold: threshold}
	res.AcceptedSkipped = ApplyAcceptedFindings(g.SourceDir, acceptPath, scanResult)
	if !scanResult.HasSeverityAtOrAbove(threshold) {
		return res, nil
	}
	if g.Override {
		res.Overridden = true
		return res, nil
	}
	var confirmErr error
	if g.Confirm != nil {
		// A live checkout (relock, which refuses one with local edits) goes
		// back to its old commit while the question is open: a process killed
		// at the prompt must not leave the unaudited commit published. A
		// candidate is not published, so it needs nothing.
		pulled := ""
		if !g.Candidate {
			if pulled, err = getGitFullHash(g.RepoPath); err != nil {
				return nil, g.block(&AuditGateError{ScanErr: err, Threshold: threshold})
			}
			if err := gitResetHard(g.RepoPath, g.BeforeHash); err != nil {
				return nil, &AuditGateError{Threshold: threshold, BeforeHash: g.BeforeHash, Rollback: RollbackFailed, ResetErr: err}
			}
		}
		ok, err := g.Confirm(res)
		if err == nil && ok {
			if pulled != "" {
				if err := gitResetHard(g.RepoPath, pulled); err != nil {
					return nil, fmt.Errorf("failed to apply %s after confirmation: %w", shortHash(pulled), err)
				}
			}
			res.Overridden = true
			return res, nil
		}
		confirmErr = err
	}
	blocked := g.block(&AuditGateError{Threshold: threshold})
	if confirmErr != nil {
		return res, fmt.Errorf("%w (confirmation failed: %v)", blocked, confirmErr)
	}
	return res, blocked
}

// block rejects a candidate or resets a live checkout, and records the outcome.
func (g AuditGate) block(e *AuditGateError) *AuditGateError {
	e.BeforeHash = g.BeforeHash
	if g.Candidate {
		e.Rollback = CheckoutUnchanged
		return e
	}
	if err := gitResetHard(g.RepoPath, g.BeforeHash); err != nil {
		e.Rollback, e.ResetErr = RollbackFailed, err
	}
	return e
}

// blockedDetailsError lists the blocked findings and names the override flags.
func blockedDetailsError(e *AuditGateError, res *AuditGateResult, subject string) error {
	note := "rolled back to " + shortHash(e.BeforeHash)
	if e.Rollback == CheckoutUnchanged {
		note = e.RollbackNote()
	}
	return fmt.Errorf(
		"%s (%s):\n%s\n\nUse --force to override or --skip-audit to bypass scanning: %w",
		subject,
		note,
		strings.Join(blockedFindingDetails(res.Audit.Findings, e.Threshold), "\n"),
		audit.ErrBlocked,
	)
}

// auditGateFailClosed gates a non-tracked skill update (its candidate) and
// relock (the live checkout). The dashboard reads "post-update audit failed" as "force will not
// help", so this wording stays separate from AuditGateError's.
func auditGateFailClosed(gate AuditGate) (*AuditGateResult, error) {
	res, err := gate.Run()
	var blocked *AuditGateError
	switch {
	case err == nil:
		return res, nil
	case !errors.As(err, &blocked):
		return nil, err
	case blocked.ScanErr != nil || blocked.Rollback == RollbackUnavailable:
		return nil, fmt.Errorf("%s: %w", blocked.message("post-update audit failed"), audit.ErrBlocked)
	case blocked.Rollback == RolledBack || blocked.Rollback == CheckoutUnchanged:
		return nil, blockedDetailsError(blocked, res,
			fmt.Sprintf("post-update audit failed — findings at/above %s detected", blocked.Threshold))
	}
	return nil, fmt.Errorf("post-update audit found findings at/above %s; %s: %w", blocked.Threshold, blocked.RollbackNote(), audit.ErrBlocked)
}

// auditTrackedRepoUpdate audits an isolated candidate and publishes only its
// approved revision. Accepted findings are recorded only after publication.
func auditTrackedRepoUpdate(candidate *GitUpdateCandidate, result *TrackedRepoResult, opts InstallOptions) error {
	repoPath, beforeHash := candidate.Path, candidate.BeforeHash
	revision, err := getGitFullHash(repoPath)
	if err != nil {
		return err
	}
	// Checked before the audit, whose block offers --force and --skip-audit,
	// neither of which lets such a link through.
	if revision != beforeHash {
		if err := candidate.HoldsTrackedFolders(revision); err != nil {
			return err
		}
		if err := candidate.LinksWithin(); err != nil {
			return err
		}
	}
	if opts.SkipAudit {
		result.AuditSkipped = true
		result.AuditThreshold = opts.AuditThreshold
		result.Warnings = append(result.Warnings, "audit skipped (--skip-audit)")
		return candidate.Publish(revision)
	}

	if opts.OnProgress != nil {
		opts.OnProgress("Auditing update candidate...")
	}
	acceptRoot, acceptPath := opts.auditAcceptTarget(candidate.repoPath)
	res, err := AuditGate{
		SourceDir:   acceptRoot,
		RepoPath:    repoPath,
		AcceptPath:  acceptPath,
		BeforeHash:  beforeHash,
		Candidate:   true,
		Threshold:   opts.AuditThreshold,
		ProjectRoot: opts.AuditProjectRoot,
		Follow:      opts.SourceFollow,
		Override:    opts.AuditOverride,
	}.Run()
	if err != nil {
		var blocked *AuditGateError
		// The CLI reads "tracked repository" from these to word its summary.
		if errors.As(err, &blocked) && blocked.ScanErr == nil && blocked.Rollback == CheckoutUnchanged {
			return blockedDetailsError(blocked, res,
				fmt.Sprintf("security audit failed — findings at/above %s detected in tracked repository", blocked.Threshold))
		}
		return err
	}
	if err := candidate.Publish(revision); err != nil {
		return fmt.Errorf("failed to publish audited update: %w", err)
	}
	threshold, scanResult := res.Threshold, res.Audit
	result.AuditThreshold = threshold
	result.AuditRiskScore = scanResult.RiskScore
	result.AuditRiskLabel = scanResult.RiskLabel
	if result.AuditRiskLabel == "" && len(scanResult.Findings) == 0 {
		result.AuditRiskLabel = "CLEAN"
	}

	if len(scanResult.Findings) == 0 {
		return nil
	}

	for _, f := range scanResult.Findings {
		result.Warnings = append(result.Warnings, auditFindingWarning(f))
	}

	if res.Overridden {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings at/above block threshold (%s); proceeding due to --force", threshold))
		result.Warnings = append(result.Warnings, recordAcceptedWarning(acceptRoot, acceptPath, scanResult, threshold)...)
	} else {
		result.Warnings = append(result.Warnings,
			fmt.Sprintf("audit findings detected, but none at/above block threshold (%s)", threshold))
	}

	return nil
}

// recordAcceptedWarning persists the findings a --force override just accepted
// and returns a warning line describing the outcome.
func recordAcceptedWarning(sourceDir, path string, res *audit.Result, threshold string) []string {
	n, err := RecordAcceptedFindings(sourceDir, path, res, threshold)
	if err != nil {
		return []string{fmt.Sprintf("failed to record accepted findings: %v", err)}
	}
	if n == 0 {
		return nil
	}
	return []string{fmt.Sprintf("recorded %d accepted finding(s); future updates won't block on them", n)}
}

// auditFindingWarning formats one finding as an install warning.
func auditFindingWarning(f audit.Finding) string {
	msg := fmt.Sprintf("audit %s: %s (%s:%d)", f.Severity, f.ExplainedMessage(), f.File, f.Line)
	if f.Acknowledged {
		msg += " (accepted earlier)"
	}
	if f.Snippet != "" {
		msg += "\n       " + audit.QuoteSnippet(f.Snippet)
	}
	return msg
}

func blockedFindingDetails(findings []audit.Finding, threshold string) []string {
	var details []string
	for _, f := range findings {
		if f.Acknowledged {
			continue
		}
		if audit.SeverityRank(f.Severity) <= audit.SeverityRank(threshold) {
			detail := fmt.Sprintf("  %s: %s (%s:%d)", f.Severity, f.ExplainedMessage(), f.File, f.Line)
			if f.Snippet != "" {
				detail += "\n    " + audit.QuoteSnippet(f.Snippet)
			}
			details = append(details, detail)
		}
	}
	return details
}

// isGitInstalled checks if git command is available
