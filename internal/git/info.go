package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
)

// DiffStats holds git diff statistics
type DiffStats struct {
	FilesChanged int `json:"filesChanged"`
	Insertions   int `json:"insertions"`
	Deletions    int `json:"deletions"`
}

// CommitInfo holds a single commit info
type CommitInfo struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
}

// UpdateInfo holds info about changes from an update
type UpdateInfo struct {
	Commits    []CommitInfo
	Stats      DiffStats
	UpToDate   bool
	BeforeHash string
	AfterHash  string
}

// ErrNoRemoteBranches indicates the origin remote currently has no branches.
var ErrNoRemoteBranches = errors.New("no remote branches found")

// GetCurrentHash returns the current HEAD hash (short)
func GetCurrentHash(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "--short", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// GetCurrentFullHash returns the current HEAD hash (full 40-char).
func GetCurrentFullHash(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ResetHard resets the working tree to the given revision.
func ResetHard(repoPath, rev string) error {
	cmd := gitenv.Command("reset", "--hard", rev)
	cmd.Dir = repoPath
	return cmd.Run()
}

// Fetch runs git fetch
func Fetch(repoPath string) error {
	return FetchWithEnv(repoPath, nil)
}

// FetchWithEnv runs git fetch with additional environment variables.
func FetchWithEnv(repoPath string, extraEnv []string) error {
	cmd := gitenv.Command("fetch")
	cmd.Dir = repoPath
	cmd.Env = append(append(cmd.Env, "LC_ALL=C"), extraEnv...) // WrapGitError reads English
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Resolve the default fetch remote locally, including a non-origin upstream.
		remote := gitenv.Command("ls-remote", "--get-url")
		remote.Dir = repoPath
		url, lookupErr := remote.Output()
		if lookupErr != nil {
			return err
		}
		_, redact := install.RedactRepoURL(strings.TrimSpace(string(url)))
		return install.WrapGitError(redact.Replace(string(out)), err, install.UsedTokenAuth(extraEnv))
	}
	return nil
}

// GetCommitsBetween returns commits between two refs
func GetCommitsBetween(repoPath, from, to string) ([]CommitInfo, error) {
	cmd := gitenv.Command("-c", "color.ui=false", "log", "--oneline", from+".."+to)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	var commits []CommitInfo
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 2 {
			commits = append(commits, CommitInfo{
				Hash:    parts[0],
				Message: parts[1],
			})
		}
	}
	return commits, nil
}

// GetDiffStats returns diff statistics between two refs
func GetDiffStats(repoPath, from, to string) (DiffStats, error) {
	cmd := gitenv.Command("diff", "--shortstat", from+".."+to)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return DiffStats{}, err
	}

	return parseDiffStats(string(out)), nil
}

// parseDiffStats parses git diff --shortstat output
// Example: " 5 files changed, 120 insertions(+), 30 deletions(-)"
func parseDiffStats(output string) DiffStats {
	stats := DiffStats{}
	output = strings.TrimSpace(output)
	if output == "" {
		return stats
	}

	parts := strings.Split(output, ", ")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "file") {
			stats.FilesChanged = extractNumber(part)
		} else if strings.Contains(part, "insertion") {
			stats.Insertions = extractNumber(part)
		} else if strings.Contains(part, "deletion") {
			stats.Deletions = extractNumber(part)
		}
	}
	return stats
}

func extractNumber(s string) int {
	var numStr string
	for _, c := range s {
		if c >= '0' && c <= '9' {
			numStr += string(c)
		} else if numStr != "" {
			break
		}
	}
	n, _ := strconv.Atoi(numStr)
	return n
}

func runGitWithProgress(repoPath string, args []string, extraEnv []string, onProgress func(string)) error {
	cmd := gitenv.Command(args...)
	cmd.Dir = repoPath
	cmd.Env = append(append(cmd.Env, "LC_ALL=C"), extraEnv...) // WrapGitError reads English

	tokenAuth := install.UsedTokenAuth(extraEnv)

	if onProgress == nil {
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return install.WrapGitError(stderr.String(), err, tokenAuth)
		}
		return nil
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	var allStderr strings.Builder
	captureProgress := func(line string) {
		allStderr.WriteString(line)
		allStderr.WriteByte('\n')
		onProgress(line)
	}
	if scanErr := streamGitProgress(stderrPipe, captureProgress); scanErr != nil {
		_ = cmd.Wait()
		return scanErr
	}
	if err := cmd.Wait(); err != nil {
		return install.WrapGitError(allStderr.String(), err, tokenAuth)
	}
	return nil
}

func streamGitProgress(stderr io.Reader, onProgress func(string)) error {
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	scanner.Split(scanGitProgress)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			onProgress(line)
		}
	}
	return scanner.Err()
}

func scanGitProgress(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// PullWithAuth runs git pull with token auth env inferred from origin remote.
func PullWithAuth(repoPath string, opts install.ParseOptions) (*UpdateInfo, error) {
	return PullWithEnv(repoPath, AuthEnvForRepo(repoPath, opts))
}

// PullWithProgress runs git pull and optionally streams progress lines to
// onProgress when non-nil.
func PullWithProgress(repoPath string, extraEnv []string, onProgress func(string)) (*UpdateInfo, error) {
	return pullWithResolution(repoPath, extraEnv, onProgress, nil)
}

func pullWithResolution(repoPath string, extraEnv []string, onProgress func(string), resolution *PullResolution) (*UpdateInfo, error) {
	info := &UpdateInfo{}

	beforeHash, err := GetCurrentFullHash(repoPath)
	if err != nil {
		return nil, err
	}
	info.BeforeHash = beforeHash
	restoreCheckout := install.GitCheckoutRecovery(repoPath, "@{upstream}")

	// Merge explicitly: without pull.rebase/pull.ff configured, git refuses to
	// reconcile a branch that both this machine and the remote moved.
	args := []string{"pull", "--no-rebase", "--ff", "--no-edit", "--quiet"}
	if onProgress != nil {
		args[len(args)-1] = "--progress"
	}
	if err := runGitWithProgress(repoPath, args, extraEnv, onProgress); err != nil {
		conflicts, _ := conflictedFiles(repoPath) // none listed also aborts below
		var conflictErr error
		if len(conflicts) > 0 {
			conflictErr = resolvePullConflicts(repoPath, conflicts, resolution)
		}
		if len(conflicts) == 0 || conflictErr != nil {
			// A conflicted merge would leave markers that a later commit-all picks up.
			abort := gitenv.Command("merge", "--abort")
			abort.Dir = repoPath
			abort.Run() // best-effort; fails harmlessly when no merge started
			if after, _ := GetCurrentFullHash(repoPath); after == beforeHash {
				restoreCheckout()
			}
			if len(conflicts) > 0 {
				return nil, conflictErr
			}
			return nil, err
		}
	}

	afterHash, err := GetCurrentFullHash(repoPath)
	if err != nil {
		return nil, err
	}
	info.AfterHash = afterHash

	return finishUpdateInfo(repoPath, info), nil
}

// conflictedFiles lists the paths an in-progress merge left unmerged.
func conflictedFiles(dir string) ([]string, error) {
	cmd := gitenv.Command("diff", "--name-only", "--diff-filter=U", "-z")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to check for merge conflicts: %w", err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// CheckConflicts refuses a repo with unresolved merge conflicts. Run it before
// staging: git add -A marks every conflict as resolved, markers included.
func CheckConflicts(dir string) error {
	files, err := conflictedFiles(dir)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	// The files are named from the top of the repo, which can be above dir.
	cmd := gitenv.Command("rev-parse", "--show-toplevel")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		dir = strings.TrimSpace(string(out))
	}
	return fmt.Errorf("unresolved merge conflicts in %s; resolve them in %s with git add, then git commit (or git rebase --continue), and try again", strings.Join(files, ", "), dir)
}

// PullWithEnv runs git pull and returns update info (quiet mode) with
// additional environment variables.
func PullWithEnv(repoPath string, extraEnv []string) (*UpdateInfo, error) {
	return PullWithProgress(repoPath, extraEnv, nil)
}

// FileChange describes a single file change between two git revisions.
type FileChange struct {
	Status       string // A=added, M=modified, D=deleted, R=renamed
	Path         string
	OldPath      string // non-empty for renames
	LinesAdded   int
	LinesDeleted int
}

// GetChangedFiles returns file-level changes between two revisions.
// Uses NUL-delimited output (-z) for safe handling of special filenames.
func GetChangedFiles(repoPath, from, to string) ([]FileChange, error) {
	// Get name-status with NUL delimiter
	statusCmd := gitenv.Command("diff", "--name-status", "-z", "-M", from+".."+to)
	statusCmd.Dir = repoPath
	statusOut, err := statusCmd.Output()
	if err != nil {
		return nil, err
	}

	// Get numstat with NUL delimiter
	numCmd := gitenv.Command("diff", "--numstat", "-z", "-M", from+".."+to)
	numCmd.Dir = repoPath
	numOut, err := numCmd.Output()
	if err != nil {
		return nil, err
	}

	// Parse NUL-delimited name-status.
	// Format: status\0path\0  (for A/M/D)
	//         Rxxx\0oldpath\0newpath\0  (for renames)
	type statusEntry struct {
		status  string
		path    string
		oldPath string
	}
	var entries []statusEntry
	fields := strings.Split(string(statusOut), "\x00")
	for i := 0; i < len(fields); {
		s := fields[i]
		if s == "" {
			i++
			continue
		}
		if strings.HasPrefix(s, "R") {
			// Rename: status, oldpath, newpath
			if i+2 >= len(fields) {
				break
			}
			entries = append(entries, statusEntry{
				status:  "R",
				oldPath: fields[i+1],
				path:    fields[i+2],
			})
			i += 3
		} else {
			// A, M, D, etc.: status, path
			if i+1 >= len(fields) {
				break
			}
			entries = append(entries, statusEntry{
				status: s[:1],
				path:   fields[i+1],
			})
			i += 2
		}
	}

	// Parse NUL-delimited numstat.
	// Normal:  added\tdeleted\tpath\0
	// Rename:  added\tdeleted\t\0oldpath\0newpath\0
	// When -z is used, renames have an empty path field followed by NUL-separated old/new paths.
	numMap := map[string][2]int{} // path -> [added, deleted]
	numFields := strings.Split(string(numOut), "\x00")
	for i := 0; i < len(numFields); {
		record := numFields[i]
		if record == "" {
			i++
			continue
		}
		parts := strings.SplitN(record, "\t", 3)
		if len(parts) < 3 {
			i++
			continue
		}
		added, _ := strconv.Atoi(parts[0])
		deleted, _ := strconv.Atoi(parts[1])
		pathField := parts[2]
		if pathField == "" {
			// Rename: next two NUL-delimited fields are oldpath and newpath
			if i+2 < len(numFields) {
				newPath := numFields[i+2]
				numMap[newPath] = [2]int{added, deleted}
				i += 3
			} else {
				i++
			}
		} else {
			numMap[pathField] = [2]int{added, deleted}
			i++
		}
	}

	var changes []FileChange
	for _, e := range entries {
		fc := FileChange{
			Status:  e.status,
			Path:    e.path,
			OldPath: e.oldPath,
		}
		if nums, ok := numMap[e.path]; ok {
			fc.LinesAdded = nums[0]
			fc.LinesDeleted = nums[1]
		}
		changes = append(changes, fc)
	}

	return changes, nil
}

// IsDirty checks a tracked repository. For the source use GetStatus with SourcePathspec.
func IsDirty(repoPath string, pathspec ...string) (bool, error) {
	// The user's status.showUntrackedFiles=no must not hide new files.
	cmd := gitenv.Command(append([]string{"status", "--porcelain", "--untracked-files=normal"}, pathspec...)...)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return false, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return false, err
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// GetDirtyFiles lists source changes with the same exclusions as commit.
func GetDirtyFiles(repoPath string, pathspec ...string) ([]string, error) {
	status, err := GetStatus(repoPath, pathspec...)
	if err != nil || status == "" {
		return nil, err
	}
	return strings.Split(status, "\n"), nil
}

// LocalChange is one path that git status reports.
type LocalChange struct {
	Code       string // porcelain status code, such as " M" or "??"
	Path       string
	AtUpstream bool // the path already is what upstream has; see AdoptUpstream
}

// Staged reports whether the index holds part of the change.
func (c LocalChange) Staged() bool { return c.Code[0] != ' ' && c.Code[0] != '?' }

// LocalChanges lists the uncommitted paths in repoPath, untracked files one by one.
func LocalChanges(repoPath string) ([]LocalChange, error) {
	return localChanges(repoPath, true)
}

// ChangesForUpdate leaves untracked per-machine rules in place during a pull.
// Unlike an update, uninstall must still see those files before deleting a repo.
// Set listFiles to list each file in an untracked directory instead of its name.
func ChangesForUpdate(repoPath string, listFiles bool) (changes []LocalChange, overrides []string, err error) {
	changes, err = localChanges(repoPath, listFiles)
	changes = slices.DeleteFunc(changes, func(c LocalChange) bool {
		if c.Code != "??" || (c.Path != ".skillignore.local" && c.Path != ".agentignore.local") {
			return false
		}
		info, err := os.Lstat(filepath.Join(repoPath, c.Path))
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		overrides = append(overrides, c.Path)
		return true
	})
	return changes, overrides, err
}

func localChanges(repoPath string, listFiles bool) ([]LocalChange, error) {
	untracked := "-unormal"
	if listFiles {
		untracked = "-uall"
	}
	cmd := gitenv.Command("status", "--porcelain", "-z", untracked, "--no-renames")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var changes []LocalChange
	for _, entry := range strings.Split(string(out), "\x00") {
		if len(entry) > 3 {
			changes = append(changes, LocalChange{Code: entry[:2], Path: entry[3:]})
		}
	}
	return changes, nil
}

// CheckUntrackedReset refuses a reset that removed an untracked file in the
// candidate. Include ignored files: git reset --hard can overwrite those too.
func CheckUntrackedReset(repoPath, candidate string) error {
	untracked := func(dir string) (map[string]bool, error) {
		cmd := gitenv.Command("ls-files", "--others", "-z")
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		files := map[string]bool{}
		for _, name := range strings.Split(string(out), "\x00") {
			if name != "" {
				files[name] = true
			}
		}
		return files, nil
	}
	before, err := untracked(repoPath)
	if err != nil || len(before) == 0 {
		return err
	}
	after, err := untracked(candidate)
	if err != nil {
		return err
	}
	for name := range before {
		if !after[name] {
			return fmt.Errorf("update would overwrite untracked file %q; move it outside the repository first", name)
		}
	}
	return nil
}

// ErrUnpushed is a checkout with commits that upstream does not have.
var ErrUnpushed = errors.New("the checkout has commits that upstream does not")

// AdoptUpstream fetches in a candidate checkout, moves its branch and index to
// the upstream commit, and lists in differing the files, local changes included,
// that are not the files of that commit. ErrUnpushed means they all are, but the
// branch had commits of its own. It drops what is staged, so it must never run
// in a checkout the user works in.
func AdoptUpstream(candidatePath string, overrides, extraEnv []string, onProgress func(string)) (info *UpdateInfo, differing []string, err error) {
	run := func(args ...string) (string, error) {
		cmd := gitenv.Command(args...)
		cmd.Dir = candidatePath
		out, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
				err = errors.New(strings.TrimSpace(string(exitErr.Stderr)))
			}
			return "", fmt.Errorf("git %s: %w", args[0], err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	progress := "--quiet"
	if onProgress != nil {
		progress = "--progress"
	}
	if err := runGitWithProgress(candidatePath, []string{"fetch", progress}, extraEnv, onProgress); err != nil {
		return nil, nil, err
	}
	info = &UpdateInfo{}
	if info.BeforeHash, err = GetCurrentFullHash(candidatePath); err != nil {
		return nil, nil, err
	}
	if info.AfterHash, err = run("rev-parse", "--verify", "@{upstream}^{commit}"); err != nil {
		return nil, nil, err
	}
	own, err := run("rev-list", "--max-count=1", info.AfterHash+"..HEAD")
	if err != nil {
		return nil, nil, err
	}
	// As PublishInPlace does, so Git applies the sparse-checkout rules once for
	// both: a path outside them is no difference.
	if _, err := run("reset", "--quiet", "--mixed", info.AfterHash); err != nil {
		return nil, nil, err
	}
	changes, err := LocalChanges(candidatePath)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range changes {
		// The index now describes upstream. A tracked edit deleted upstream
		// now looks untracked too; keep it unless it was an override before.
		if c.Code == "??" && slices.Contains(overrides, c.Path) {
			continue
		}
		differing = append(differing, c.Path)
	}
	switch {
	case len(differing) > 0:
		return nil, differing, nil
	case own != "":
		return nil, nil, ErrUnpushed
	}
	return finishUpdateInfo(candidatePath, info), nil, nil
}

// finishUpdateInfo fills in what changed between the two commits of info.
func finishUpdateInfo(repoPath string, info *UpdateInfo) *UpdateInfo {
	if info.BeforeHash == info.AfterHash {
		info.UpToDate = true
		return info
	}
	info.Commits, _ = GetCommitsBetween(repoPath, info.BeforeHash, info.AfterHash)
	info.Stats, _ = GetDiffStats(repoPath, info.BeforeHash, info.AfterHash)
	return info
}

// Restore discards all local changes
func Restore(repoPath string) error {
	cmd := gitenv.Command("restore", ".")
	cmd.Dir = repoPath
	return cmd.Run()
}

// IsRepo checks if the directory is a git repository
func IsRepo(dir string) bool {
	cmd := gitenv.Command("rev-parse", "--git-dir")
	cmd.Dir = dir
	return cmd.Run() == nil
}

// TopLevel returns the top of the working tree that dir is in, the path paths
// from the repository root are relative to. ok is false when dir is not in a
// git work tree or git is unavailable. A linked worktree reports its own top.
func TopLevel(dir string) (top string, ok bool) {
	cmd := gitenv.Command("rev-parse", "--show-toplevel")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	top = strings.TrimRight(strings.TrimSpace(string(out)), `\/`)
	// A repository at a Windows drive root reports "C:/": keep the separator,
	// since "C:" alone names the drive's current folder, not its root.
	if len(top) == 2 && top[1] == ':' {
		top += string(os.PathSeparator)
	}
	if top == "" {
		return "", false
	}
	return top, true
}

// IsInstalled reports whether the git executable is available on PATH. Every
// other helper shells out to git, so callers can use this to surface a clear
// "git is not installed" message instead of a raw exec error.
func IsInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// HasRemote checks if the repo has at least one remote configured
func HasRemote(dir string) bool {
	cmd := gitenv.Command("remote")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// StageAll stages all changes (git add -A) but leftover staging folders.
func StageAll(dir, skills, operation string, warn func(string)) error {
	for _, warning := range SourceLinkWarnings(dir, skills, operation) {
		warn(warning)
	}
	return StageSource(dir, skills)
}

// StageSource also keeps caches local in repos without Python ignore rules.
func StageSource(dir, skills string) error {
	remove, err := indexedCaches(dir)
	if err != nil {
		return err
	}
	if err := untrackCaches(dir, remove, nil); err != nil {
		return err
	}
	spec := SourcePathspec(dir, skills)
	caches, err := listLocalFiles(dir, "--others", "--exclude-standard", "--", cacheFiles, bytecodeFiles)
	if err != nil {
		return err
	}
	var cmd *exec.Cmd
	if len(caches) == 0 {
		cmd = gitenv.Command(append([]string{"add", "-A"}, spec...)...)
	} else {
		// Only exclude untracked paths. Tracked symlinks still need staging.
		if len(spec) == 0 {
			spec = []string{"--", ":/"}
		}
		for _, path := range caches {
			spec = append(spec, ":(exclude,literal)"+path)
		}
		cmd = gitenv.Command("add", "-A", "--pathspec-from-file=-", "--pathspec-file-nul")
		cmd.Stdin = strings.NewReader(strings.Join(spec[1:], "\x00") + "\x00")
	}
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Commit creates a commit with the given message
func Commit(dir, msg string) error {
	cmd := gitenv.Command("commit", "-m", msg)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git commit failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// PushRemoteWithAuth pushes to the default remote with token auth env inferred
// from origin remote.
func PushRemoteWithAuth(dir string, opts install.ParseOptions) error {
	return PushRemoteWithEnv(dir, AuthEnvForRepo(dir, opts))
}

// PushRemoteWithEnv pushes to the default remote with additional environment
// variables, setting upstream on the first push (see PushArgs). Error output is
// sanitized of credential values via WrapGitError.
func PushRemoteWithEnv(dir string, extraEnv []string) error {
	cmd := gitenv.Command(PushArgs(dir, extraEnv)...)
	cmd.Dir = dir
	cmd.Env = append(append(cmd.Env, "LC_ALL=C"), extraEnv...)

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	err := cmd.Run()
	if err != nil {
		wrapped := install.WrapGitError(outBuf.String(), err, install.UsedTokenAuth(extraEnv))
		if PushNeedsPull(outBuf.String()) {
			return fmt.Errorf("%w: %v", ErrPushRejected, wrapped)
		}
		return wrapped
	}
	return nil
}

// PushNeedsPull recognizes Git's per-ref rejection, not a hook's diagnostic
// or a branch name that happens to contain "non-fast-forward".
func PushNeedsPull(output string) bool {
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "! [rejected]") &&
			(strings.HasSuffix(line, "(fetch first)") || strings.HasSuffix(line, "(non-fast-forward)")) {
			return true
		}
	}
	return false
}

// ErrPushRejected reports that the remote has commits this repository lacks,
// so the push needs a pull first.
var ErrPushRejected = errors.New("remote has commits this machine does not have; pull first, then push")

// PushArgs returns the git push arguments for dir. The first push sets
// upstream, targeting origin's default branch when it is named differently
// from the local branch (origin is fetched to find it). Later pushes name a
// upstream remote and branch explicitly, so push.default and remote.pushDefault
// cannot send other branches or another remote than CheckUnpushedConfigHistory
// checked.
func PushArgs(dir string, extraEnv []string) []string {
	local, err := GetCurrentBranch(dir)
	if err != nil {
		local = "main"
	}
	if !HasUpstream(dir) {
		fetch := gitenv.Command("fetch", "origin")
		fetch.Dir = dir
		fetch.Env = append(fetch.Env, extraEnv...)
		if fetch.Run() == nil {
			if remote, err := GetRemoteDefaultBranch(dir); err == nil && remote != local {
				return []string{"push", "-u", "origin", local + ":" + remote}
			}
		}
		return []string{"push", "-u", "origin", local}
	}
	if remote, branch, ok := upstreamRef(dir, local); ok {
		return []string{"push", remote, "HEAD:" + branch}
	}
	return []string{"push"}
}

// upstreamRef returns the remote and branch that local tracks. It reads the
// branch config rather than splitting "remote/branch", so a remote or branch
// name containing "/" stays intact.
func upstreamRef(dir, local string) (remote, branch string, ok bool) {
	get := func(key string) string {
		cmd := gitenv.Command("config", "--get", "branch."+local+"."+key)
		cmd.Dir = dir
		out, _ := cmd.Output()
		return strings.TrimSpace(string(out))
	}
	remote = get("remote")
	branch = strings.TrimPrefix(get("merge"), "refs/heads/")
	return remote, branch, remote != "" && branch != ""
}

// pushTarget returns where PushArgs sends HEAD: the upstream remote and
// branch, or origin with an empty branch when @{u} does not resolve (the first
// push, where PushArgs picks the branch after fetching).
func pushTarget(dir string) (remote, branch string) {
	if local, err := GetCurrentBranch(dir); err == nil && HasUpstream(dir) {
		if remote, branch, ok := upstreamRef(dir, local); ok {
			return remote, branch
		}
	}
	return "origin", ""
}

// AheadCount returns how many commits on HEAD are not on any remote-tracking
// branch, which is what a push would upload. It returns 0 when unknown, e.g.
// before the first commit.
func AheadCount(dir string) int {
	cmd := gitenv.Command("rev-list", "--count", "HEAD", "--not", "--remotes")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// BehindCount returns how many upstream commits HEAD lacks, as of the last
// fetch. It returns 0 when unknown, e.g. without an upstream.
func BehindCount(dir string) int {
	cmd := gitenv.Command("rev-list", "--count", "HEAD..@{u}")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// ErrMergeFailed reports that merging origin's history during a first pull
// failed, usually on a conflict. The merge has been aborted.
var ErrMergeFailed = errors.New("merging remote history failed")

// ErrRemoteTracksConfig reports that the remote repository tracks config.yaml,
// which would overwrite or corrupt machine-local configuration at root scope.
var ErrRemoteTracksConfig = errors.New("remote tracks config.yaml")

// CheckLocalOverrides reports a machine-local file that the incoming revision
// would put under version control. Git must not replace the user's copy.
func CheckLocalOverrides(dir, revision string, paths []string) error {
	for _, path := range paths {
		has := gitenv.Command("cat-file", "-e", revision+":./"+path)
		has.Dir = dir
		if has.Run() == nil {
			return fmt.Errorf("%s was never committed here, and %s has its own: move yours out of the repository, then pull again", path, revision)
		}
	}
	return nil
}

// FirstPull attaches a branch without upstream tracking to origin's default
// branch. Local content is kept by merging the remote history (it may be
// unrelated); with force, or with nothing local, the branch is reset to the
// remote instead. Returns ErrNoRemoteBranches while origin is still empty.
func FirstPull(dir string, force bool, opts install.ParseOptions) (*UpdateInfo, error) {
	authEnv := AuthEnvForRepo(dir, opts)
	fetch := gitenv.Command("fetch", "origin")
	fetch.Dir = dir
	fetch.Env = append(append(fetch.Env, "LC_ALL=C"), authEnv...)
	if out, err := fetch.CombinedOutput(); err != nil {
		return nil, install.WrapGitError(string(out), err, install.UsedTokenAuth(authEnv))
	}

	branch, err := GetRemoteDefaultBranch(dir)
	if err != nil {
		return nil, err
	}
	hasLocal, err := HasLocalContent(dir)
	if err != nil {
		return nil, err
	}

	info := &UpdateInfo{}
	info.BeforeHash, _ = GetCurrentFullHash(dir) // empty before the first commit
	remote := "origin/" + branch
	if RemoteTracksConfig(dir, remote) && HasLocalRootConfig(dir) {
		return nil, fmt.Errorf("%w at %s: remote tracks machine-specific config.yaml", ErrRemoteTracksConfig, remote)
	}
	// No status shows these. A reset replaces them without asking, and a merge does
	// so with the ones .gitignore names.
	if err := CheckLocalOverrides(dir, remote, listOverrides(dir, "--others")); err != nil {
		return nil, err
	}
	if hasLocal && !force {
		merge := gitenv.Command("-c", "merge.ff=false", "merge", "--allow-unrelated-histories", "--no-edit", remote)
		merge.Dir = dir
		if out, err := merge.CombinedOutput(); err != nil {
			// Unrelated histories have no base for shared install records.
			// Keep the first-pull error contract for every unresolved file.
			conflicts, _ := conflictedFiles(dir)
			if len(conflicts) == 0 || resolvePullConflicts(dir, conflicts, nil) != nil {
				abort := gitenv.Command("merge", "--abort")
				abort.Dir = dir
				abort.Run() // best-effort cleanup
				return nil, fmt.Errorf("%w with %s: %s", ErrMergeFailed, remote, strings.TrimSpace(string(out)))
			}
		}
	} else {
		reset := gitenv.Command("reset", "--hard", remote)
		reset.Dir = dir
		if out, err := reset.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("reset to %s failed: %s", remote, strings.TrimSpace(string(out)))
		}
	}

	local, _ := GetCurrentBranch(dir)
	if local == "" {
		local = "main"
	}
	track := gitenv.Command("branch", "--set-upstream-to="+remote, local)
	track.Dir = dir
	track.Run() // best-effort

	info.AfterHash, _ = GetCurrentFullHash(dir)
	info.UpToDate = info.BeforeHash == info.AfterHash
	if info.BeforeHash != "" && !info.UpToDate {
		info.Commits, _ = GetCommitsBetween(dir, info.BeforeHash, info.AfterHash)
		info.Stats, _ = GetDiffStats(dir, info.BeforeHash, info.AfterHash)
	}
	return info, nil
}

// Keep non-ASCII names readable while Git still escapes embedded newlines.
func previewStatusArgs(pathspec []string) []string {
	return append([]string{"-c", "core.quotePath=false", "status", "--porcelain", "--untracked-files=all"}, pathspec...)
}

// GetStatus returns source status without untracked Python caches. Each file gets
// a line of its own, whatever the user's status.showUntrackedFiles says. For the
// source repo, pass SourcePathspec.
func GetStatus(dir string, pathspec ...string) (string, error) {
	cmd := gitenv.Command(previewStatusArgs(pathspec)...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	return strings.Join(slices.DeleteFunc(lines, untrackedCache), "\n"), nil
}

// Keep tracked changes visible, including staged deletions with a local copy.
func untrackedCache(line string) bool {
	path, ok := strings.CutPrefix(line, "?? ")
	if !ok {
		return false
	}
	path = strings.Trim(path, "\"")
	return strings.Contains("/"+path, "/__pycache__/") || strings.HasSuffix(path, ".pyc")
}

// HasUpstream checks if the current branch has upstream tracking configured.
func HasUpstream(dir string) bool {
	cmd := gitenv.Command("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	cmd.Dir = dir
	return cmd.Run() == nil
}

// GetCurrentBranch returns the current branch name
func GetCurrentBranch(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ComparisonBranch returns the branch to compare with origin, or HEAD when detached.
func ComparisonBranch(repoPath string) (string, error) {
	// Read the full ref so an unborn branch or a tag with the same name
	// cannot change the branch we compare with origin.
	cmd := gitenv.Command("symbolic-ref", "--quiet", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if e, ok := err.(*exec.ExitError); ok && e.ExitCode() == 1 {
		return "HEAD", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "refs/heads/"), nil
}

// GetRemoteDefaultBranch returns the default branch name for origin.
// Resolution order:
//  1. refs/remotes/origin/HEAD
//  2. common branch names (main, master)
//  3. first discovered refs/remotes/origin/* branch
func GetRemoteDefaultBranch(repoPath string) (string, error) {
	cmd := gitenv.Command("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	cmd.Dir = repoPath
	if out, err := cmd.Output(); err == nil {
		branch := strings.TrimSpace(string(out))
		branch = strings.TrimPrefix(branch, "origin/")
		if branch != "" {
			return branch, nil
		}
	}

	for _, branch := range []string{"main", "master"} {
		checkCmd := gitenv.Command("rev-parse", "--verify", "refs/remotes/origin/"+branch)
		checkCmd.Dir = repoPath
		if err := checkCmd.Run(); err == nil {
			return branch, nil
		}
	}

	listCmd := gitenv.Command("for-each-ref", "--format=%(refname:short)", "refs/remotes/origin")
	listCmd.Dir = repoPath
	out, err := listCmd.Output()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		ref := strings.TrimSpace(line)
		if ref == "" || ref == "origin/HEAD" {
			continue
		}
		ref = strings.TrimPrefix(ref, "origin/")
		if ref != "" {
			return ref, nil
		}
	}

	return "", ErrNoRemoteBranches
}

// HasRemoteSkillDirs reports whether origin/<remoteBranch> has at least one top-level directory.
func HasRemoteSkillDirs(repoPath, remoteBranch string) (bool, error) {
	lsCmd := gitenv.Command("ls-tree", "-d", "--name-only", "origin/"+remoteBranch)
	lsCmd.Dir = repoPath
	lsOut, err := lsCmd.Output()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(lsOut)) != "", nil
}

// HasLocalContent reports whether the repo root has a directory besides .git,
// or any tracked or non-ignored file besides the Git scaffold. Files
// count because agents and extras repos keep their content as root-level
// files; ignored files (.DS_Store) do not. Directories always count, so a
// root-scope repo (skills/, agents/) keeps merging rather than resetting.
func HasLocalContent(repoPath string) (bool, error) {
	entries, err := os.ReadDir(repoPath)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() && e.Name() != ".git" {
			return true, nil
		}
	}

	cmd := gitenv.Command("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("list local files: %w", err)
	}
	for _, path := range strings.Split(string(out), "\x00") {
		if path == ".gitattributes" && hasDefaultAttributes(repoPath) {
			continue
		}
		if path != "" && path != ".gitignore" {
			return true, nil
		}
	}
	return false, nil
}

// ErrNoOriginBranch means fetch succeeded but there is no matching origin branch.
var ErrNoOriginBranch = errors.New("no matching origin branch")

// GetBehindCount fetches from origin and returns how many commits local is behind
func GetBehindCount(repoPath string) (int, error) {
	return GetBehindCountWithEnv(repoPath, nil)
}

// GetBehindCountWithAuth fetches from origin and returns how many commits local
// is behind, injecting HTTPS token auth based on origin remote when available.
func GetBehindCountWithAuth(repoPath string, opts install.ParseOptions) (int, error) {
	return GetBehindCountWithEnv(repoPath, AuthEnvForRepo(repoPath, opts))
}

// GetBehindCountWithEnv is like GetBehindCount but with additional env vars.
func GetBehindCountWithEnv(repoPath string, extraEnv []string) (int, error) {
	if err := FetchWithEnv(repoPath, extraEnv); err != nil {
		return 0, err
	}
	branch, err := ComparisonBranch(repoPath)
	if err != nil {
		return 0, err
	}
	ref := "refs/remotes/origin/" + branch
	cmd := gitenv.Command("rev-list", "--count", "HEAD.."+ref)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		verify := gitenv.Command("show-ref", "--verify", "--quiet", ref)
		verify.Dir = repoPath
		if e, ok := verify.Run().(*exec.ExitError); ok && e.ExitCode() == 1 {
			return 0, ErrNoOriginBranch
		}
		return 0, err
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n, nil
}

// RequireFullCloneBranch makes a standard full clone's fetch require the
// tracked branch, just as a single-branch clone's fetch already does. Without
// it, a fetch can succeed after the branch is deleted and a forced update
// can reset to an obsolete remote-tracking ref. Only the candidate is changed.
func RequireFullCloneBranch(c *install.GitUpdateCandidate) error {
	specs, err := gitenv.Command("-C", c.Path, "config", "--get-all", "remote.origin.fetch").Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil // no configured origin refspec
		}
		return err
	}
	if strings.TrimSpace(string(specs)) != "+refs/heads/*:refs/remotes/origin/*" {
		return nil // leave custom fetch policies unchanged
	}
	local, err := ComparisonBranch(c.Path)
	if err != nil {
		return err
	}
	remote, branch, ok := upstreamRef(c.Path, local)
	if !ok || remote != "origin" {
		return nil
	}
	ref := "+refs/heads/" + branch + ":refs/remotes/origin/" + branch
	return gitenv.Command("-C", c.Path, "config", "--add", "remote.origin.fetch", ref).Run()
}

// MissingOriginBranch checks a failed pull against origin before suggesting
// its current default. A healthy pull and unrelated failures do no extra I/O.
func MissingOriginBranch(dir string, pullErr error, opts install.ParseOptions) (missing, currentDefault string) {
	_, reported, found := strings.Cut(pullErr.Error(), "couldn't find remote ref refs/heads/")
	if !found {
		return "", ""
	}
	local, err := ComparisonBranch(dir)
	if err != nil {
		return "", ""
	}
	remote, branch, ok := upstreamRef(dir, local)
	if !ok || remote != "origin" || reported != branch {
		return "", ""
	}
	ref := "refs/heads/" + branch
	out, err := runRemoteLsRemote(dir, []string{"--symref", "--", "origin", "HEAD", ref}, AuthEnvForRepo(dir, opts))
	if err != nil || strings.Contains(out, "\t"+ref+"\n") {
		return "", ""
	}
	if head := remoteHeadBranch(out); head != "" && head != branch {
		return branch, head
	}
	return "", ""
}

// GetRemoteHeadHash returns the HEAD hash of a remote repo without cloning
func GetRemoteHeadHash(repoURL string) (string, error) {
	return GetRemoteHeadHashWithEnv(repoURL, nil)
}

// GetRemoteHeadWithAuth returns the remote HEAD hash and the branch HEAD
// points at, with HTTPS token auth injection when token env vars are available.
func GetRemoteHeadWithAuth(repoURL string, opts install.ParseOptions) (hash, branch string, err error) {
	return GetRemoteHeadWithEnv(repoURL, install.AuthEnvForURL(repoURL, opts))
}

// remoteHashTimeout bounds lightweight remote probes used by check/status flows.
var remoteHashTimeout = 15 * time.Second

// GetRemoteHeadHashWithEnv is like GetRemoteHeadHash but with additional env vars.
func GetRemoteHeadHashWithEnv(repoURL string, extraEnv []string) (string, error) {
	hash, _, err := GetRemoteHeadWithEnv(repoURL, extraEnv)
	return hash, err
}

// GetRemoteHeadWithEnv returns the remote HEAD hash and the branch HEAD points
// at; branch is empty when the remote names none, as with a detached HEAD.
// --symref only prints what git already asks the remote for, so it adds no
// round trip.
func GetRemoteHeadWithEnv(repoURL string, extraEnv []string) (hash, branch string, err error) {
	out, err := runRemoteLsRemote("", []string{"--symref", "--", repoURL, "HEAD"}, extraEnv)
	if err != nil {
		return "", "", err
	}
	hash, err = parseRemoteHash(out, "")
	return hash, remoteHeadBranch(out), err
}

// remoteHeadBranch reads the branch from ls-remote --symref's
// "ref: refs/heads/<branch>\tHEAD" line.
func remoteHeadBranch(out string) string {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[0] == "ref:" && fields[2] == "HEAD" {
			if branch, ok := strings.CutPrefix(fields[1], "refs/heads/"); ok {
				return branch
			}
		}
	}
	return ""
}

// GetRemoteRefHash returns the hash of a specific branch on a remote repo.
// If branch is empty, returns HEAD hash (same as GetRemoteHeadHash).
// The returned hash is truncated to 7 characters.
func GetRemoteRefHash(repoURL, branch string) (string, error) {
	return GetRemoteRefHashWithEnv(repoURL, branch, nil)
}

// GetRemoteRefHashWithAuth returns the remote ref hash with HTTPS token auth.
func GetRemoteRefHashWithAuth(repoURL, branch string, opts install.ParseOptions) (string, error) {
	return GetRemoteRefHashWithEnv(repoURL, branch, install.AuthEnvForURL(repoURL, opts))
}

// GetRemoteRefHashWithEnv returns the hash of a specific ref (branch, tag, or
// commit SHA) on a remote repo. A pinned SHA never moves, so a full SHA is
// returned without a network round-trip; an abbreviated hex ref is looked up
// first, since it may also be a branch or tag name.
func GetRemoteRefHashWithEnv(repoURL, branch string, extraEnv []string) (string, error) {
	if len(branch) == 40 && install.IsCommitSHA(branch) {
		return abbrevHash(branch), nil
	}
	args := []string{"--", repoURL, "HEAD"}
	if branch != "" {
		// refs/tags/<name>^{} is the peeled commit of an annotated tag.
		args = []string{"--", repoURL, "refs/heads/" + branch, "refs/tags/" + branch, "refs/tags/" + branch + "^{}"}
	}

	out, err := runRemoteLsRemote("", args, extraEnv)
	if err != nil {
		return "", err
	}

	hash, err := parseRemoteHash(out, branch)
	if err != nil && install.IsCommitSHA(branch) {
		return abbrevHash(branch), nil
	}
	return hash, err
}

func runRemoteLsRemote(dir string, args []string, extraEnv []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), remoteHashTimeout)
	defer cancel()

	cmd := gitenv.CommandContext(ctx, append([]string{"ls-remote"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Env,
		"LC_ALL=C", // WrapGitError reads English
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=",
		"SSH_ASKPASS=",
	)
	if len(extraEnv) > 0 {
		cmd.Env = append(cmd.Env, extraEnv...)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("git ls-remote timed out after %s", remoteHashTimeout)
	}
	if err != nil {
		return "", install.WrapGitError(stderr.String(), err, install.UsedTokenAuth(extraEnv))
	}
	return string(out), nil
}

// parseRemoteHash picks the commit from ls-remote output: a branch wins over a
// same-named tag, and an annotated tag's peeled commit wins over the tag object.
func parseRemoteHash(out, branch string) (string, error) {
	var hash string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		fields := strings.Fields(line)
		// A --symref line names a ref, not a commit.
		if len(fields) == 0 || fields[0] == "ref:" {
			continue
		}
		ref := ""
		if len(fields) > 1 {
			ref = fields[1]
		}
		switch {
		case strings.HasPrefix(ref, "refs/heads/"):
			return abbrevHash(fields[0]), nil
		case strings.HasSuffix(ref, "^{}"), hash == "":
			hash = fields[0]
		}
	}
	if hash == "" {
		if branch != "" {
			return "", fmt.Errorf("remote ref %q not found", branch)
		}
		return "", fmt.Errorf("no HEAD ref found")
	}
	return abbrevHash(hash), nil
}

func abbrevHash(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}

// ForcePullWithAuth runs force-pull flow with token auth env inferred from origin remote.
func ForcePullWithAuth(repoPath string, opts install.ParseOptions) (*UpdateInfo, error) {
	return ForcePullWithEnv(repoPath, AuthEnvForRepo(repoPath, opts))
}

// ForcePullWithProgress runs fetch+hard-reset and optionally streams fetch
// progress lines when onProgress is non-nil.
func ForcePullWithProgress(repoPath string, extraEnv []string, onProgress func(string)) (*UpdateInfo, error) {
	info := &UpdateInfo{}

	beforeHash, err := GetCurrentFullHash(repoPath)
	if err != nil {
		return nil, err
	}
	info.BeforeHash = beforeHash

	branch, err := GetCurrentBranch(repoPath)
	if err != nil {
		return nil, err
	}

	fetchArgs := []string{"fetch"}
	if onProgress == nil {
		fetchArgs = []string{"fetch", "--quiet"}
	} else {
		fetchArgs = []string{"fetch", "--progress"}
	}
	if err := runGitWithProgress(repoPath, fetchArgs, extraEnv, onProgress); err != nil {
		return nil, err
	}

	cmd := gitenv.Command("reset", "--hard", "origin/"+branch)
	cmd.Dir = repoPath
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	afterHash, err := GetCurrentFullHash(repoPath)
	if err != nil {
		return nil, err
	}
	info.AfterHash = afterHash

	return finishUpdateInfo(repoPath, info), nil
}

// ForcePullKeepingCommits discards what is not committed, then merges upstream
// into the branch as PullWithProgress does. Moving to upstream and back first
// clears untracked files that would block the merge.
func ForcePullKeepingCommits(repoPath string, extraEnv []string, onProgress func(string)) (*UpdateInfo, error) {
	info, err := ForcePullWithProgress(repoPath, extraEnv, onProgress)
	if err != nil {
		return nil, err
	}
	if err := ResetHard(repoPath, info.BeforeHash); err != nil {
		return nil, err
	}
	return PullWithProgress(repoPath, extraEnv, onProgress)
}

// ForcePullWithEnv fetches and resets to origin with additional env vars.
func ForcePullWithEnv(repoPath string, extraEnv []string) (*UpdateInfo, error) {
	return ForcePullWithProgress(repoPath, extraEnv, nil)
}

// AuthEnvForRepo returns HTTPS token auth env vars for the repo's origin remote.
func AuthEnvForRepo(repoPath string, opts install.ParseOptions) []string {
	url, _ := GetRemoteURL(repoPath)
	return install.AuthEnvForURL(url, opts)
}

// GetRemoteURL returns the fetch URL for the "origin" remote.
func GetRemoteURL(repoPath string) (string, error) {
	cmd := gitenv.Command("remote", "get-url", "origin")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// validRemoteArg rejects values that git could parse as an option flag. A
// remote URL beginning with "-" enables argv flag smuggling (e.g. "--upload-pack=…"),
// so reject it; a legitimate remote URL never starts with a dash.
func validRemoteArg(url string) error {
	if url == "" {
		return fmt.Errorf("empty remote URL")
	}
	if strings.HasPrefix(url, "-") {
		return fmt.Errorf("invalid remote URL %q: must not start with '-'", url)
	}
	return nil
}

// SetRemoteURL updates the fetch/push URL for the "origin" remote.
func SetRemoteURL(repoPath, newURL string) error {
	if err := validRemoteArg(newURL); err != nil {
		return err
	}
	cmd := gitenv.Command("remote", "set-url", "--", "origin", newURL)
	cmd.Dir = repoPath
	return cmd.Run()
}

// SetOrAddRemote points the "origin" remote at url: it updates the URL when
// origin already exists and adds the remote otherwise. ("git remote set-url"
// fails when origin is absent and "git remote add" fails when it exists, so the
// correct command depends on the current state.)
func SetOrAddRemote(repoPath, url string) error {
	if err := validRemoteArg(url); err != nil {
		return err
	}
	if _, err := GetRemoteURL(repoPath); err == nil {
		return SetRemoteURL(repoPath, url)
	}
	cmd := gitenv.Command("remote", "add", "--", "origin", url)
	cmd.Dir = repoPath
	return cmd.Run()
}

// GetHeadMessage returns the subject line of the HEAD commit.
func GetHeadMessage(repoPath string) (string, error) {
	cmd := gitenv.Command("log", "-1", "--format=%s")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ListLocalBranches returns local branch names sorted alphabetically.
func ListLocalBranches(repoPath string) ([]string, error) {
	cmd := gitenv.Command("branch", "--format=%(refname:short)")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if b := strings.TrimSpace(line); b != "" {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// ListRemoteBranches returns remote-only branch names (stripping "origin/" prefix).
// Branches that already exist locally are excluded.
func ListRemoteBranches(repoPath string) ([]string, error) {
	cmd := gitenv.Command("branch", "-r", "--format=%(refname:short)")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	locals, _ := ListLocalBranches(repoPath)
	localSet := make(map[string]struct{}, len(locals))
	for _, l := range locals {
		localSet[l] = struct{}{}
	}

	var branches []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		ref := strings.TrimSpace(line)
		if ref == "" || ref == "origin/HEAD" || strings.Contains(ref, "->") {
			continue
		}
		name := strings.TrimPrefix(ref, "origin/")
		if _, exists := localSet[name]; exists {
			continue
		}
		branches = append(branches, name)
	}
	return branches, nil
}

// HasLocalBranch reports whether branch exists as a local ref.
func HasLocalBranch(repoPath, branch string) bool {
	check := gitenv.Command("show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	check.Dir = repoPath
	return check.Run() == nil
}

// Checkout switches to the given branch. If the branch exists only on
// the remote, a new local tracking branch is created automatically.
func Checkout(repoPath, branch string) error {
	if HasLocalBranch(repoPath, branch) {
		// Local branch exists — simple checkout
		cmd := gitenv.Command("checkout", branch)
		cmd.Dir = repoPath
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("git checkout failed: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}

	// Try remote tracking branch
	cmd := gitenv.Command("checkout", "-b", branch, "origin/"+branch)
	cmd.Dir = repoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git checkout failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// GetTrackingBranch returns the upstream tracking branch (e.g. "origin/main").
// Returns empty string (no error) if no upstream is set.
func GetTrackingBranch(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "--abbrev-ref", "@{upstream}")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(string(out)), nil
}
