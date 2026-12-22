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
	lock := &Lock{}
	if err := loadPinFile(dir, LockFileName, lock); err != nil {
		return nil, err
	}
	return lock, nil
}

func loadPinFile(dir, name string, lock any) error {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, lock); err != nil {
		return fmt.Errorf("invalid %s: %w", name, err)
	}
	return nil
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
	l.Version = 1
	return savePinFile(dir, LockFileName, l, len(l.Skills) == 0)
}

func savePinFile(dir, name string, lock any, empty bool) error {
	path := filepath.Join(dir, name)
	if empty {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	// encoding/json sorts map keys, so the file diffs cleanly.
	data, err := json.MarshalIndent(lock, "", "  ")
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
	// Local edits are the user's; update refuses to run over them and so does this.
	if out, err := gitOutput(repoPath, "status", "--porcelain"); err != nil || out != "" {
		return fmt.Errorf("uncommitted changes in %s: commit or discard them, then install again", filepath.Base(repoPath))
	}
	// Tracked repos are cloned at depth 1. Resetting such a clone to an older
	// commit leaves the branch with no ancestor in common with origin, and the
	// next pull refuses to merge. Fetch the history first; the clone filters
	// blobs, so this is commits and trees only.
	if isShallowRepo(repoPath) {
		if err := runGitCommandEnv([]string{"fetch", "--quiet", "--unshallow", "origin"}, repoPath, extraEnv); err != nil {
			return fmt.Errorf("fetch history for locked commit %s: %w", shortHash(sha), err)
		}
	}
	// A commit already here is on the cloned branch or the user's own.
	if hasCommitLocally(repoPath, sha) {
		return gitResetHard(repoPath, sha)
	}
	// Only origin can have it, so it is recorded as such.
	ref := LockedCommitRefs + sha
	if err := runGitCommandEnv([]string{"fetch", "--quiet", "origin", "+" + sha + ":" + ref}, repoPath, extraEnv); err != nil {
		return fmt.Errorf("locked commit %s is not available: %w", shortHash(sha), err)
	}
	return gitResetHard(repoPath, ref)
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

// relockGitRepo moves an installed git checkout (tracked repo, or a skill that
// is a whole repo) to the locked commit, behind the same audit gate as update.
func relockGitRepo(repoPath, sha string, opts InstallOptions) error {
	before, err := getGitFullHash(repoPath)
	if err != nil || before == "" {
		return fmt.Errorf("cannot read the current commit of %s", repoPath)
	}
	if err := resetTrackedToCommit(repoPath, sha, AuthEnvForURL(getRemoteURL(repoPath), opts.ParseOptions)); err != nil {
		return err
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
