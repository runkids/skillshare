package install

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/gitenv"
)

// LockFileName sits next to the project config and is meant to be committed.
// The config says what to follow ("main"); the lock says which commit that was
// when someone last installed or updated, so everyone else gets the same one.
const LockFileName = "skills.lock.json"

// Lock pins each remote skill of a project to a commit.
type Lock struct {
	Version int                  `json:"version"`
	Skills  map[string]LockEntry `json:"skills"`
}

// LockEntry is one pinned skill. Source guards against a stale pin: once the
// config points the name at another source, the entry no longer applies.
type LockEntry struct {
	Source   string `json:"source"`
	Commit   string `json:"commit"`
	TreeHash string `json:"tree_hash,omitempty"`
}

// LoadLock reads the lockfile in dir. A missing file is an empty lock.
func LoadLock(dir string) (*Lock, error) {
	data, err := os.ReadFile(filepath.Join(dir, LockFileName))
	if os.IsNotExist(err) {
		return &Lock{}, nil
	}
	if err != nil {
		return nil, err
	}
	lock := &Lock{}
	if err := json.Unmarshal(data, lock); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", LockFileName, err)
	}
	return lock, nil
}

// CommitFor returns the pinned commit for name, or "" when there is none, the
// pin was made for a different source, or it is not a full commit SHA.
func (l *Lock) CommitFor(name, source string) string {
	if l == nil {
		return ""
	}
	// The file is committed, so anyone's pull request can edit it, and the value
	// ends up as a git argument: accept a full SHA and nothing else.
	if e, ok := l.Skills[name]; ok && e.Source == source && len(e.Commit) == 40 && IsCommitSHA(e.Commit) {
		return e.Commit
	}
	return ""
}

// MoveLockPins re-keys the pins of the skills in moves (old path to new path)
// in dir's lockfile and saves it when one changed.
func MoveLockPins(dir string, moves map[string]string) error {
	lock, err := LoadLock(dir)
	if err != nil {
		return err
	}
	if len(lock.Skills) == 0 || len(moves) == 0 {
		return nil
	}
	moved := make(map[string]LockEntry)
	var removed []string
	for from, to := range moves {
		if from == to {
			continue
		}
		if pin, ok := lock.Skills[from]; ok {
			removed = append(removed, from)
			moved[to] = pin
		}
	}
	if len(removed) == 0 {
		return nil
	}
	for _, from := range removed {
		delete(lock.Skills, from)
	}
	for to, pin := range moved {
		lock.Skills[to] = pin
	}
	return lock.Save(dir)
}

// Save writes the lockfile, leaving it untouched when nothing changed and
// removing it when there is nothing to pin.
func (l *Lock) Save(dir string) error {
	path := filepath.Join(dir, LockFileName)
	if len(l.Skills) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	l.Version = 1
	// encoding/json sorts map keys, so the file diffs cleanly.
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return os.WriteFile(path, data, 0o644)
}

// InstalledCommit is the full SHA a skill is at: HEAD for a tracked repo, the
// recorded commit otherwise. "" when unknown (local source, API download).
func InstalledCommit(skillPath string, entry *MetadataEntry) string {
	if IsGitRepo(skillPath) {
		hash, _ := getGitFullHash(skillPath)
		return hash
	}
	if entry == nil {
		return ""
	}
	return entry.Commit
}

// LockedCommitRefs is where a tracked repo keeps locked commits that its branch
// did not hold. They came from origin, but no reflog of the branch says so, and
// update --force must not take them for the user's.
const LockedCommitRefs = "refs/skillshare/locked/"

// resetTrackedToCommit moves a freshly cloned tracked repo to the locked
// commit. HEAD stays on its branch so `update` can still pull.
func resetTrackedToCommit(repoPath, sha string, extraEnv []string) error {
	if head, _ := getGitFullHash(repoPath); strings.HasPrefix(head, sha) {
		return nil
	}
	target, err := fetchLockedCommit(repoPath, sha, extraEnv)
	if err != nil {
		return err
	}
	return gitResetHard(repoPath, target)
}

// checkRepoCleanForRelock rejects uncommitted edits in a git checkout before
// moving it to a locked commit.
func checkRepoCleanForRelock(repoPath string) error {
	if out, err := gitOutput(repoPath, "status", "--porcelain", "--untracked-files=normal"); err != nil || out != "" {
		return fmt.Errorf("uncommitted changes in %s: commit or discard them, then install again", filepath.Base(repoPath))
	}
	return nil
}

// fetchLockedCommit makes the locked commit available in a repo without
// uncommitted changes and returns what to reset to.
func fetchLockedCommit(repoPath, sha string, extraEnv []string) (string, error) {
	// Local edits are the user's; update refuses to run over them and so does this.
	if err := checkRepoCleanForRelock(repoPath); err != nil {
		return "", err
	}
	// Tracked repos are cloned at depth 1. Resetting such a clone to an older
	// commit leaves the branch with no ancestor in common with origin, and the
	// next pull refuses to merge. Fetch the history first; the clone filters
	// blobs, so this is commits and trees only.
	if isShallowRepo(repoPath) {
		if err := runGitCommandEnv([]string{"fetch", "--quiet", "--unshallow", "origin"}, repoPath, extraEnv); err != nil {
			return "", fmt.Errorf("fetch history for locked commit %s: %w", shortHash(sha), err)
		}
	}
	// A commit already here is on the cloned branch or the user's own.
	if hasCommitLocally(repoPath, sha) {
		return sha, nil
	}
	// Only origin can have it, so it is recorded as such.
	ref := LockedCommitRefs + sha
	if err := runGitCommandEnv([]string{"fetch", "--quiet", "origin", "+" + sha + ":" + ref}, repoPath, extraEnv); err != nil {
		return "", fmt.Errorf("locked commit %s is not available: %w", shortHash(sha), err)
	}
	return ref, nil
}

// HasOwnCommits reports whether the checked-out branch holds work that never
// came from origin. After upstream rewrote its history the old upstream commits
// are not on its branch any more either; the branch's reflog and the refs a
// locked install leaves tell them from the user's. A merge counts only when its
// result differs from what git makes of its parents, as after a conflict the
// user resolved. installed is the commit on record for the copy, "" if none: a
// copy installed at a pinned commit is on no branch that would name it. A
// repository that cannot say counts as having some.
func HasOwnCommits(repoPath, installed string, extraEnv []string) bool {
	branch, err := currentBranch(repoPath)
	if err != nil {
		return true
	}
	var known strings.Builder // "^<commit>" lines, on stdin because a reflog can be long
	run := func(args ...string) (string, error) {
		cmd := gitenv.Command(args...)
		cmd.Dir = repoPath
		cmd.Stdin = strings.NewReader(known.String())
		cmd.Env = append(cmd.Env, extraEnv...)
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	upstream := "refs/remotes/origin/" + branch
	out, err := run("rev-list", "--walk-reflogs", upstream)
	if err != nil {
		return true
	}
	reflog := strings.Fields(out)
	// The walk lists what each entry moved to. What the oldest one moved from
	// is the commit the repo was cloned at; @{n} names it.
	if n := len(reflog); n > 0 {
		cloned, err := run("rev-parse", "--verify", "--quiet", fmt.Sprintf("%s@{%d}", upstream, n))
		if err == nil && strings.Trim(cloned, "0") != "" {
			reflog = append(reflog, cloned)
		}
	}
	if installed != "" && hasCommitLocally(repoPath, installed) {
		reflog = append(reflog, installed)
	}
	for _, rev := range append(reflog, upstream) {
		known.WriteString("^" + rev + "\n")
	}
	own := func(args ...string) (string, error) {
		return run(append(args, "HEAD", "--stdin", "--not", "--glob="+LockedCommitRefs+"*")...)
	}
	if out, err = own("rev-list", "--max-count=1"); err != nil || out == "" {
		return err != nil
	}
	if out, err = own("rev-list", "--max-count=1", "--no-merges"); err != nil || out != "" {
		return true
	}
	// Only merges are left. Git before 2.35 has no --remerge-diff and fails here.
	out, err = own("log", "--merges", "--remerge-diff", "--no-ext-diff", "--no-textconv", "--no-show-signature", "--format=")
	return err != nil || out != ""
}

// hasCommitLocally reports whether the repo holds the commit. In a partial clone
// git fetches a missing object as soon as a command names it, which would make
// every commit origin has look present, so no transport is allowed here.
func hasCommitLocally(repoPath, sha string) bool {
	cmd := gitenv.Command("cat-file", "-e", sha+"^{commit}")
	cmd.Dir = repoPath
	cmd.Env = append(cmd.Env, "GIT_ALLOW_PROTOCOL=none")
	return cmd.Run() == nil
}

func gitOutput(repoPath string, args ...string) (string, error) {
	cmd := gitenv.Command(args...)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// isCommitAncestor reports whether ancestor is reachable from descendant without
// triggering any network fetch.
func isCommitAncestor(repoPath, ancestor, descendant string) bool {
	cmd := gitenv.Command("merge-base", "--is-ancestor", ancestor, descendant)
	cmd.Dir = repoPath
	cmd.Env = append(cmd.Env, "GIT_ALLOW_PROTOCOL=none")
	return cmd.Run() == nil
}

// checkRelockGitRepo runs the read-only local guards of relockGitRepo for
// --dry-run without fetching or modifying refs.
func checkRelockGitRepo(repoPath, sha, installed string, opts InstallOptions) error {
	before, err := getGitFullHash(repoPath)
	if err != nil || before == "" {
		return fmt.Errorf("cannot read the current commit of %s", repoPath)
	}
	if strings.HasPrefix(before, sha) {
		return nil
	}
	if err := checkRepoCleanForRelock(repoPath); err != nil {
		return err
	}
	if !opts.Force && HasOwnCommits(repoPath, installed, []string{"GIT_ALLOW_PROTOCOL=none"}) {
		if hasCommitLocally(repoPath, sha) && isCommitAncestor(repoPath, "HEAD", sha) {
			return nil
		}
		return errOwnCommits
	}
	return nil
}

// relockGitRepo moves an installed git checkout (tracked repo, or a skill that
// is a whole repo) to the locked commit, behind the same audit gate as update.
// installed is the commit on record for it.
func relockGitRepo(repoPath, sha, installed string, opts InstallOptions) error {
	before, err := getGitFullHash(repoPath)
	if err != nil || before == "" {
		return fmt.Errorf("cannot read the current commit of %s", repoPath)
	}
	authEnv := AuthEnvForURL(getRemoteURL(repoPath), opts.ParseOptions)
	if !strings.HasPrefix(before, sha) {
		target, err := fetchLockedCommit(repoPath, sha, authEnv)
		if err != nil {
			return err
		}
		// Asked after the fetch: commits the locked one contains are not lost.
		if !opts.Force && HasOwnCommits(repoPath, installed, authEnv) {
			return errOwnCommits
		}
		if err := gitResetHard(repoPath, target); err != nil {
			return err
		}
	}
	if after, _ := getGitFullHash(repoPath); after != before {
		if err := checkoutLinksWithin(repoPath); err != nil {
			if resetErr := gitResetHard(repoPath, before); resetErr != nil {
				return fmt.Errorf("%w; rolling back to %s failed: %v", err, before, resetErr)
			}
			return fmt.Errorf("%w; rolled back to %s", err, before)
		}
	}
	if opts.SkipAudit {
		return nil
	}
	threshold, err := audit.NormalizeThreshold(opts.AuditThreshold)
	if err != nil {
		threshold = audit.DefaultThreshold()
	}
	gate, err := auditGateFailClosed(AuditGate{
		SourceDir:   opts.SourceDir,
		RepoPath:    repoPath,
		BeforeHash:  before,
		Threshold:   threshold,
		ProjectRoot: opts.AuditProjectRoot,
		Override:    opts.AuditOverride,
		Confirm:     opts.auditConfirmFor(repoPath),
	})
	if err != nil {
		return err
	}
	if gate.Overridden {
		// Remembered like any other override, so the next update does not
		// stop on the same findings. A failure to record is not fatal.
		_, _ = RecordAcceptedFindings(opts.SourceDir, repoPath, gate.Audit, threshold)
	}
	return nil
}
