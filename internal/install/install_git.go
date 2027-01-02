package install

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"skillshare/internal/gitenv"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

var commitSHAPattern = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// IsCommitSHA reports whether ref looks like an abbreviated or full commit hash
// rather than a branch or tag name.
func IsCommitSHA(ref string) bool {
	return commitSHAPattern.MatchString(ref)
}

func isGitInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// IsGitRepo recognizes .git directories and gitdir files used by worktrees/submodules.
func IsGitRepo(path string) bool {
	gitDir := filepath.Join(path, ".git")
	info, err := os.Stat(gitDir)
	return err == nil && (info.IsDir() || info.Mode().IsRegular())
}

// IsLocalGitRepo reports whether path is the root of a git repository, either a
// working tree (.git) or a bare repository (HEAD and objects at the root).
func IsLocalGitRepo(path string) bool {
	if IsGitRepo(path) {
		return true
	}
	head, headErr := os.Stat(filepath.Join(path, "HEAD"))
	objects, objErr := os.Stat(filepath.Join(path, "objects"))
	return headErr == nil && head.Mode().IsRegular() && objErr == nil && objects.IsDir()
}

// IsTrackedCheckout reports whether path is a tracked repo checkout: a
// _-prefixed directory that is a git repo.
func IsTrackedCheckout(path string) bool {
	return utils.IsTrackedRepoDir(filepath.Base(path)) && IsGitRepo(path)
}

// IsAgentCheckout is IsTrackedCheckout as agent discovery sees it: the agents of
// a worktree or submodule, whose .git is a file, count as local files.
func IsAgentCheckout(path string) bool {
	info, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil && info.IsDir() && IsTrackedCheckout(path)
}

// TrackedAncestor returns the slash path of the first tracked checkout above
// the last element of rel, a slash path below sourceDir. A checkout behind a
// link the policy follows is the user's own and does not count.
func TrackedAncestor(sourceDir, rel string, follow *sourcewalk.Follow) (string, bool) {
	dir := sourceDir
	parents := strings.Split(rel, "/")
	for i, seg := range parents[:len(parents)-1] {
		dir = filepath.Join(dir, seg)
		if _, followed := follow.Resolve(dir); utils.IsTrackedRepoDir(seg) && !followed && IsGitRepo(dir) {
			return strings.Join(parents[:i+1], "/"), true
		}
	}
	return "", false
}

// gitCommandTimeout is the maximum time for a git network operation.
// Remote tracked-repo clones can take longer in constrained CI/Docker networks.
const gitCommandTimeout = 180 * time.Second

// gitCommand creates an exec.Cmd for git with LC_ALL=C (so WrapGitError
// matches English diagnostics regardless of system locale) and
// GIT_TERMINAL_PROMPT=0 to prevent interactive credential prompts that hang
// CLI spinners and web UI.
func gitCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmd := gitenv.CommandContext(ctx, args...)
	cmd.Env = append(cmd.Env,
		"LC_ALL=C",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=",
		"SSH_ASKPASS=",
	)
	return cmd
}

// runGitCommand runs a git command with timeout, captures stderr for error messages.
func runGitCommand(args []string, dir string) error {
	return runGitCommandEnv(args, dir, nil)
}

// runGitCommandEnv is like runGitCommand but accepts extra environment variables.
func runGitCommandEnv(args []string, dir string, extraEnv []string) error {
	return runGitCommandWithProgress(args, dir, extraEnv, nil)
}

// UsedTokenAuth reports whether extraEnv contains token-based auth overrides.
func UsedTokenAuth(extraEnv []string) bool {
	for _, env := range extraEnv {
		if strings.HasPrefix(env, gitAuthPasswordEnv+"=") {
			return true
		}
	}
	return false
}

// gitAskedForLogin matches git finding no login for an address. After a refused
// one it says "Authentication failed" instead.
var gitAskedForLogin = regexp.MustCompile(`could not read (?:Username|Password) for '([^']+)'`)

// UnsentTokenHint explains why git never sent the token it was given (see
// authEnv), or returns "" when stderr does not say so.
func UnsentTokenHint(stderr string) string {
	m := gitAskedForLogin.FindStringSubmatch(stderr)
	if m == nil {
		return ""
	}
	return "the token was not sent to " + m[1] + "\n" +
		"It goes only to the address in the repository URL: if a redirect or an insteadOf rule changed it, put the new one in the URL. Git must be 2.31 or later."
}

// Git translates progress labels, but keeps the percentage and object counts.
// The remote also emits two summaries without percentages.
var gitProgressLine = regexp.MustCompile(`(?m)^((remote: )?[^:\n]+: +[0-9]{1,3}% \([0-9]+/[0-9]+\)|` +
	`remote: (Enumerating objects: |Total )[0-9]+).*\n?`)

// WrapGitError inspects stderr output to produce actionable error messages.
func WrapGitError(stderr string, err error, tokenAuthAttempted bool) error {
	stderr = strings.ReplaceAll(stderr, "\r", "\n")
	s := sanitizeTokens(strings.TrimSpace(gitProgressLine.ReplaceAllString(stderr, "")))
	if IsSSLError(s) {
		return fmt.Errorf("SSL certificate verification failed — options:\n"+
			"       1. Custom CA bundle: GIT_SSL_CAINFO=/path/to/ca-bundle.crt skillshare install <url>\n"+
			"       2. Skip verification: GIT_SSL_NO_VERIFY=true skillshare install <url>\n"+
			"       3. Use SSH instead: git@<host>:<owner>/<repo>.git\n       %s", s)
	}
	if IsAuthError(s) {
		if tokenAuthAttempted {
			if hint := UnsentTokenHint(s); hint != "" {
				return fmt.Errorf("authentication failed — %s\n       %s", strings.ReplaceAll(hint, "\n", "\n       "), s)
			}
			return fmt.Errorf("authentication failed — token rejected, check permissions and expiry\n       %s", s)
		}
		return fmt.Errorf("authentication required — options:\n"+
			"       1. SSH URL: git@<host>:<owner>/<repo>.git\n"+
			"       2. Token env var: GITHUB_TOKEN, GITLAB_TOKEN, BITBUCKET_TOKEN, AZURE_DEVOPS_TOKEN, CNB_TOKEN, GITEA_TOKEN, or SKILLSHARE_GIT_TOKEN\n"+
			"       3. Git credential helper: gh auth login\n       %s", s)
	}
	if s != "" {
		// Extract the fatal/error line from verbose git output, strip hint lines
		fatal := extractGitFatal(s)
		msg := "git said: " + fatal
		if login := sshPublickeyLogin(fatal); login != "" {
			msg += "\n       check your SSH key: ssh -T " + login
		}
		if hint := lfsHint(s); hint != "" {
			msg += "\n       " + hint
		}
		return fmt.Errorf("%s", msg)
	}
	// When stderr is empty, extract exit code for a more actionable message
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code := exitErr.ExitCode()
		switch code {
		case 128:
			if tokenAuthAttempted {
				return fmt.Errorf("git failed (exit 128): authentication token was rejected — check permissions and expiry")
			}
			return fmt.Errorf("git failed (exit 128): repository not found or authentication required")
		case 1:
			return fmt.Errorf("git failed (exit 1): command error — check network connectivity and repository URL")
		default:
			return fmt.Errorf("git failed (exit %d)", code)
		}
	}
	return err
}

// lfsHint explains a checkout that failed in Git LFS, which repositories use for large
// media: git's own words ("smudge filter lfs failed", "the remote end hung up") do not.
func lfsHint(stderr string) string {
	lower := strings.ToLower(stderr)
	if !strings.Contains(lower, "git-lfs") {
		return ""
	}
	if strings.Contains(lower, "not found") {
		return "this repository keeps large files in Git LFS, which is not installed on this computer — install Git LFS (https://git-lfs.com), then try again"
	}
	return "this repository keeps large files in Git LFS, and they could not be downloaded — try again later, or ask the repository owner"
}

// downloadError names the source a clone failed for before git's words, so the first
// line reads plainly. The source is the user's input, with any credentials removed.
func downloadError(source *Source, err error) error {
	name, _ := RedactRepoURL(sanitizeTokens(source.Raw))
	return fmt.Errorf("could not download %s\n       %w", name, NameRefusedLogin(source.Raw, err))
}

// ErrLoginRefused is a download that failed with the login its own URL holds.
// Git does not replace its password with one from a credential helper, so the
// usual advice cannot help.
var ErrLoginRefused = errors.New("the login in the source URL did not work. To use your own access, install from the URL without the login; if it is already installed, repeat its options, such as --track or --into, and add --force, which discards local changes")

// NameRefusedLogin puts ErrLoginRefused before err, a failed download of
// repoURL, when that is the reason. With only a user name in the URL, git asks
// a credential helper as usual.
func NameRefusedLogin(repoURL string, err error) error {
	if _, login := cutLogin(repoURL); !strings.Contains(login, ":") || !IsAuthError(err.Error()) {
		return err
	}
	return fmt.Errorf("%w\n       %w", ErrLoginRefused, err)
}

// NameRefusedOriginLogin is NameRefusedLogin for the origin of a checkout. It
// reads the URL as configured: a login that insteadOf adds is not the source's.
func NameRefusedOriginLogin(repoPath string, err error) error {
	return NameRefusedLogin(configuredOrigin(repoPath), err)
}

// OriginToRecord returns the origin of a checkout for the install record, or ""
// without one. It is the URL behind an insteadOf alias, which other machines do
// not have, but never a login that such a rule only adds.
func OriginToRecord(repoPath string) string {
	origin, configured := getRemoteURL(repoPath), configuredOrigin(repoPath)
	if SameSource(origin, configured) {
		return configured
	}
	return origin
}

// clonedFrom reports whether the checkout's origin is cloneURL, as configured
// or as an insteadOf rule rewrites it.
func clonedFrom(repoPath, cloneURL string) bool {
	return sameCloneURL(cloneURL, getRemoteURL(repoPath)) || sameCloneURL(cloneURL, configuredOrigin(repoPath))
}

func configuredOrigin(repoPath string) string {
	cmd := gitCommand(context.Background(), "config", "--get", "remote.origin.url")
	cmd.Dir = repoPath
	origin, _ := cmd.Output()
	return strings.TrimSpace(string(origin))
}

// gitRemoteReadFatal is git's generic message when the transport (usually ssh)
// fails; the reason is on the line ssh printed before it.
const gitRemoteReadFatal = "Could not read from remote repository."

// sshPublickeyLogin returns "user@host" when msg carries an ssh
// "user@host: Permission denied (publickey)." reason, otherwise "".
func sshPublickeyLogin(msg string) string {
	i := strings.Index(msg, ": Permission denied (publickey")
	if i < 0 {
		return ""
	}
	login := msg[:i]
	if j := strings.LastIndex(login, " "); j >= 0 {
		login = login[j+1:]
	}
	if !strings.Contains(login, "@") {
		return ""
	}
	return login
}

// extractGitFatal extracts the "fatal:" or "error:" line from git stderr,
// stripping verbose "hint:" lines. If no fatal/error line is found, returns
// the original text with hint lines removed. For the generic remote-read
// failure it keeps the preceding transport line that explains it.
func extractGitFatal(stderr string) string {
	var fatal, reason string
	var nonHint, listed []string
	listing := false
	for _, line := range strings.Split(stderr, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "hint:") {
			continue
		}
		// git indents what an error ending in ":" lists, such as the files a merge would overwrite.
		if listing && line != trimmed {
			listed = append(listed, trimmed)
			nonHint = append(nonHint, trimmed)
			continue
		}
		listing = false
		if strings.HasPrefix(trimmed, "fatal: ") {
			fatal = strings.TrimPrefix(trimmed, "fatal: ")
			if fatal == gitRemoteReadFatal && reason == "" {
				reason = lastTransportLine(nonHint)
			}
			listed, listing = nil, strings.HasSuffix(fatal, ":")
		} else if strings.HasPrefix(trimmed, "error: ") {
			fatal = strings.TrimPrefix(trimmed, "error: ")
			listed, listing = nil, strings.HasSuffix(fatal, ":")
		}
		nonHint = append(nonHint, trimmed)
	}
	if len(listed) > 0 {
		fatal += " " + strings.Join(listed, ", ")
	}
	if fatal != "" {
		if strings.Contains(fatal, "failed to push some refs") && len(nonHint) > 1 {
			return strings.Join(nonHint, "; ")
		}
		if fatal == gitRemoteReadFatal && reason != "" {
			return strings.TrimSuffix(fatal, ".") + " — " + reason
		}
		return fatal
	}
	if len(nonHint) > 0 {
		return strings.Join(nonHint, "; ")
	}
	return stderr
}

// lastTransportLine returns the last line before a remote-read failure that
// explains it, skipping git's own progress and warning chatter.
func lastTransportLine(lines []string) string {
	for i := len(lines) - 1; i >= 0; i-- {
		l := lines[i]
		if strings.HasPrefix(l, "Cloning into") || strings.HasPrefix(l, "warning:") ||
			strings.HasPrefix(l, "fatal:") || strings.HasPrefix(l, "error:") {
			continue
		}
		return l
	}
	return ""
}

// cloneRepo performs a git clone (quiet mode for cleaner output).
// If a token is available in env vars, it injects authentication via
// GIT_CONFIG env vars without modifying the stored remote URL.
// branch specifies the branch to clone; empty string uses the remote default.
func cloneRepo(url, destPath, branch string, shallow bool, onProgress ProgressCallback) error {
	return cloneRepoWithEnv(url, destPath, branch, shallow, authEnv(url), onProgress)
}

func cloneRepoWithEnv(url, destPath, branch string, shallow bool, extraEnv []string, onProgress ProgressCallback) error {
	// git clone --branch accepts branches and tags but not commit SHAs:
	// clone the default branch, then detach HEAD at the pinned commit.
	if IsCommitSHA(branch) {
		if err := cloneRepoWithEnv(url, destPath, "", shallow, extraEnv, onProgress); err != nil {
			return err
		}
		return checkoutCommit(destPath, branch, shallow, extraEnv, onProgress)
	}
	args := []string{"clone"}
	if onProgress != nil {
		args = append(args, "--progress")
	} else {
		args = append(args, "--quiet")
	}
	if shallow {
		args = append(args, "--depth", "1")
	}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	args = append(args, "--", url, destPath)
	return runGitCommandWithProgress(args, "", extraEnv, onProgress)
}

// checkoutCommit detaches HEAD at sha. A targeted fetch works for full SHAs on
// GitHub/GitLab; when the server refuses or the SHA is abbreviated, it deepens
// the clone and resolves the commit locally.
func checkoutCommit(repoPath, sha string, shallow bool, extraEnv []string, onProgress ProgressCallback) error {
	fetch := []string{"fetch", "--quiet", "origin", sha}
	if shallow {
		fetch = []string{"fetch", "--quiet", "--depth", "1", "origin", sha}
	}
	if err := runGitCommandWithProgress(fetch, repoPath, extraEnv, onProgress); err == nil {
		return runGitCommandWithProgress([]string{"checkout", "--quiet", "--detach", "FETCH_HEAD"}, repoPath, extraEnv, nil)
	}
	// clone --depth 1 implies --single-branch, so fetch every branch and tag
	// explicitly: the pinned commit may live off the default branch.
	full := []string{"fetch", "--quiet", "--tags", "origin", "+refs/heads/*:refs/remotes/origin/*"}
	if isShallowRepo(repoPath) {
		full = append(full[:2], append([]string{"--unshallow"}, full[2:]...)...)
	}
	if err := runGitCommandWithProgress(full, repoPath, extraEnv, onProgress); err != nil {
		return fmt.Errorf("resolve commit %s: %w", sha, err)
	}
	return runGitCommandWithProgress([]string{"checkout", "--quiet", "--detach", sha}, repoPath, extraEnv, nil)
}

func isShallowRepo(repoPath string) bool {
	cmd := gitenv.Command("rev-parse", "--is-shallow-repository")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// isDetachedHead reports whether HEAD points at a commit rather than a branch.
func isDetachedHead(repoPath string) bool {
	cmd := gitenv.Command("symbolic-ref", "-q", "HEAD")
	cmd.Dir = repoPath
	return cmd.Run() != nil
}

// ref is what to clone: the locked commit when there is one, else the branch.
func (s *Source) ref() string {
	if s.Commit != "" {
		return s.Commit
	}
	return s.Branch
}

// recordCommit notes the full SHA a clone landed on, for the lockfile.
func (s *Source) recordCommit(repoPath string) {
	if hash, err := getGitFullHash(repoPath); err == nil {
		s.Commit = hash
	}
}

func cloneRepoForSource(source *Source, destPath, branch string, shallow bool, onProgress ProgressCallback) error {
	if source.Commit != "" {
		branch = source.Commit
	}
	err := cloneSourceWithFallback(source, destPath, branch, shallow, onProgress)
	if err == nil {
		source.recordCommit(destPath)
	}
	return err
}

func cloneSourceWithFallback(source *Source, destPath, branch string, shallow bool, onProgress ProgressCallback) error {
	err := cloneRepoWithEnv(source.CloneURL, destPath, branch, shallow, source.authEnv(), onProgress)
	if err == nil {
		return nil
	}
	if !shouldRetryNestedGitLabURL(err) {
		return err
	}

	var lastErr error
	for _, fallback := range cloneFallbackSourcesForNestedGitLabURL(source) {
		if cleanupErr := removeAll(destPath); cleanupErr != nil && !os.IsNotExist(cleanupErr) {
			return fmt.Errorf("clone failed (%v), and cleanup before fallback failed: %w", err, cleanupErr)
		}
		if onProgress != nil {
			onProgress("Clone failed; retrying as a nested GitLab repository...")
		}
		fallbackErr := cloneRepoWithEnv(fallback.CloneURL, destPath, branch, shallow, fallback.authEnv(), onProgress)
		if fallbackErr == nil {
			*source = fallback
			return nil
		}
		lastErr = fallbackErr
	}

	if lastErr != nil {
		return fmt.Errorf("%w (nested GitLab fallback also failed: %v)", err, lastErr)
	}
	return err
}

func shouldRetryNestedGitLabURL(err error) bool {
	if err == nil {
		return false
	}
	if IsAuthError(err.Error()) || IsSSLError(err.Error()) {
		return false
	}

	low := strings.ToLower(err.Error())
	blockedHints := []string{
		"remote branch",
		"could not resolve host",
		"failed to connect",
		"connection timed out",
		"operation timed out",
		"network is unreachable",
		"permission denied",
	}
	for _, hint := range blockedHints {
		if strings.Contains(low, hint) {
			return false
		}
	}

	retryHints := []string{
		"repository not found",
		"not a git repository",
		"not a valid git repo",
		"does not appear to be a git repository",
		"requested url returned error: 404",
	}
	for _, hint := range retryHints {
		if strings.Contains(low, hint) {
			return true
		}
	}
	if strings.Contains(low, "repository") && strings.Contains(low, "not found") {
		return true
	}
	return false
}

func cloneFallbackSourcesForNestedGitLabURL(source *Source) []Source {
	if source == nil || source.Type != SourceTypeGitHTTPS || source.Subdir == "" {
		return nil
	}

	u, err := url.Parse(source.CloneURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil
	}

	repoPath := strings.Trim(strings.TrimSuffix(u.Path, ".git"), "/")
	if repoPath == "" || strings.Contains(repoPath, "/-/") {
		return nil
	}

	subdirParts := strings.Split(strings.Trim(source.Subdir, "/"), "/")
	if len(subdirParts) == 0 {
		return nil
	}

	fallbacks := make([]Source, 0, len(subdirParts))
	for i := 1; i <= len(subdirParts); i++ {
		candidate := *source
		candidateRepoPath := repoPath + "/" + strings.Join(subdirParts[:i], "/")
		remaining := strings.Join(subdirParts[i:], "/")

		candidateURL := *u
		candidateURL.Path = "/" + candidateRepoPath + ".git"
		candidate.CloneURL = candidateURL.String()
		candidate.Subdir = remaining
		if remaining == "" {
			candidate.Name = filepath.Base(candidateRepoPath)
		} else {
			candidate.Name = filepath.Base(remaining)
		}

		fallbacks = append(fallbacks, candidate)
	}

	return fallbacks
}

// ShallowCloneToTemp clones cloneURL into a fresh temporary directory using a
// shallow (depth 1) clone, injecting auth env for the URL. The caller owns the
// returned directory and must remove it. branch may be empty to use the remote
// default. On error the temp directory is removed and an empty path returned.
func ShallowCloneToTemp(cloneURL, branch string, opts ParseOptions) (string, error) {
	dir, err := os.MkdirTemp("", "skillshare-clone-*")
	if err != nil {
		return "", err
	}
	if err := cloneRepoWithEnv(cloneURL, dir, branch, true, AuthEnvForURL(cloneURL, opts), nil); err != nil {
		cleanupTempRepo(dir)
		return "", err
	}
	return dir, nil
}

// gitPull performs a quiet pull with the operation's resolved credentials.
func gitPull(repoPath string, extraEnv []string, onProgress ProgressCallback) error {
	args := []string{"pull", "--quiet"}
	if onProgress != nil {
		args = []string{"pull", "--progress"}
	}
	return runGitCommandWithProgress(args, repoPath, extraEnv, onProgress)
}

// gitForcePull moves the checkout to its upstream branch, discarding local
// edits. It fetches first, so a failed fetch leaves the edits in place.
func gitForcePull(repoPath string, extraEnv []string, onProgress ProgressCallback) error {
	args := []string{"fetch", "--quiet"}
	if onProgress != nil {
		args = []string{"fetch", "--progress"}
	}
	if err := runGitCommandWithProgress(args, repoPath, extraEnv, onProgress); err != nil {
		return err
	}
	return runGitCommandEnv([]string{"reset", "--hard", "--quiet", "@{u}"}, repoPath, nil)
}

// getRemoteURL returns the fetch URL for the "origin" remote, or "".
func getRemoteURL(repoPath string) string {
	cmd := gitenv.Command("remote", "get-url", "origin")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// getGitCommit returns the current HEAD commit hash
func getGitCommit(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "--short", "HEAD")
	cmd.Dir = repoPath
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output[:len(output)-1]), nil // Remove trailing newline
}

// getGitFullHash returns the full HEAD commit hash for reliable rollback.
// NOTE: duplicates git.GetCurrentFullHash — kept here because internal/git
// imports internal/install (for AuthEnvForURL), so the reverse import would
// create a cycle.
func getGitFullHash(repoPath string) (string, error) {
	cmd := gitenv.Command("rev-parse", "HEAD")
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func shortHash(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}

func validateTrackedRepoDirName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("tracked repo name cannot be empty")
	}
	if !strings.HasPrefix(name, "_") || len(name) < 2 {
		return fmt.Errorf("tracked repo name must start with '_' and include at least one additional character")
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("tracked repo name cannot contain '..'")
	}
	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("tracked repo name cannot contain path separators")
	}
	if filepath.Clean(name) != name {
		return fmt.Errorf("tracked repo name contains invalid path segments")
	}
	return nil
}

// gitResetHard resets the working tree to the given revision.
// NOTE: duplicates git.ResetHard — kept here to avoid import cycle
// (internal/git imports internal/install).
func gitResetHard(repoPath, rev string) error {
	cmd := gitenv.Command("reset", "--hard", rev)
	cmd.Dir = repoPath
	return cmd.Run()
}

// getSubdirTreeHash returns the git tree hash for a subdirectory within a repo.
// This is the SHA of the tree object for that directory — it changes only when
// files inside the subdir change, even if the repo HEAD moves.
// Returns "" on any error (no .git, subdir not found, etc.), and when the
// subdir holds a symlink: install copies the link's target, whose changes the
// tree hash cannot see, so such a skill is compared by commit instead.
func getSubdirTreeHash(repoPath, subdir string) string {
	if subdir == "" {
		return ""
	}
	// Strip leading "/" from subdir — git rev-parse doesn't accept absolute paths
	subdir = strings.TrimPrefix(subdir, "/")
	if hash, isTree := treeHashAt(repoPath, subdir); isTree {
		return hash
	}
	// A skill discovered through a link records the link's path: hash the
	// folder it leads to, as check does.
	resolved, ok := ResolveTreeLinks(subdir, headLink(repoPath))
	if !ok || resolved == subdir {
		return ""
	}
	hash, _ := treeHashAt(repoPath, resolved)
	return hash
}

// headLink reports whether p is a link at HEAD and reads its text. It reads
// one entry at a time, so a blobless clone fetches only the links a path
// passes through.
func headLink(repoPath string) func(string) (string, bool, error) {
	return func(p string) (string, bool, error) {
		out, err := gitBytesOutput(repoPath, nil, "ls-tree", "-z", "HEAD", "--", p)
		if err != nil {
			return "", false, err
		}
		for _, e := range parseLsTreeEntries(out) {
			if e.path == p && e.mode == "120000" {
				texts, err := LinkTexts(repoPath, map[string]string{p: e.oid}, nil)
				return texts[p], err == nil, err
			}
		}
		return "", false, nil
	}
}

// treeHashAt returns the tree hash of subdir at HEAD, or "" when it holds a
// symlink. isTree is false when subdir is not a folder at HEAD.
func treeHashAt(repoPath, subdir string) (hash string, isTree bool) {
	// "<oid> <type> <size>", or "<name> missing".
	cmd := gitenv.Command("cat-file", "--batch-check")
	cmd.Dir = repoPath
	cmd.Stdin = strings.NewReader("HEAD:" + subdir + "\n")
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	fields := strings.Fields(string(out))
	if len(fields) != 3 || fields[1] != "tree" {
		return "", false
	}
	// shortcut: a symlink whose target stays inside the subdir also disables the tree hash, resolve link targets if that costs too many reinstalls.
	lsCmd := gitenv.Command("ls-tree", "-r", "HEAD:"+subdir)
	lsCmd.Dir = repoPath
	entries, err := lsCmd.Output()
	if err != nil || hasSymlinkEntry(string(entries)) {
		return "", true
	}
	return fields[0], true
}

// getFileBlobHash returns the git blob hash of file, a regular file in
// repoPath's HEAD; "" for a symlink, a directory, or a path git cannot read.
func getFileBlobHash(repoPath, file string) string {
	cmd := gitenv.Command("ls-tree", "-z", "HEAD", "--", file)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(strings.SplitN(string(out), "\t", 2)[0])
	if len(fields) != 3 || fields[1] != "blob" || fields[0] == "120000" {
		return ""
	}
	return fields[2]
}

// hasSymlinkEntry reports whether `git ls-tree` output lists a symlink.
func hasSymlinkEntry(lsTree string) bool {
	for _, line := range strings.Split(lsTree, "\n") {
		if strings.HasPrefix(line, "120000 ") {
			return true
		}
	}
	return false
}

// copyDir copies a directory recursively
