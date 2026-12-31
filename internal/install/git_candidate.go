package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/sourcewalk"
)

// GitUpdateCandidate isolates a pull from a checkout already published to tools.
// Close removes only the temporary clone; publication never fetches upstream
// refs, though a partial clone may lazily fetch the blobs it lacks.
// It lives in install because internal/git imports install for authentication.
type GitUpdateCandidate struct {
	Path       string
	BeforeHash string
	repoPath   string
	tempDir    string
	discard    bool
	state      [3]string // status, staged patch, unstaged patch
	env        []string  // for local transports between repoPath and Path
}

// StageGitUpdate clones the current branch and preserves the pull's local Git
// configuration. discard omits local edits for the update command's force mode.
func StageGitUpdate(repoPath string, discard bool, opts ParseOptions) (_ *GitUpdateCandidate, err error) {
	repoPath, err = filepath.Abs(repoPath)
	if err != nil {
		return nil, err
	}
	before, err := getGitFullHash(repoPath)
	if err != nil {
		return nil, fmt.Errorf("cannot determine candidate base commit: %w", err)
	}
	if before == "" {
		return nil, fmt.Errorf("cannot determine candidate base commit: empty commit hash")
	}
	state, err := gitCandidateState(repoPath)
	if err != nil && !discard {
		return nil, err
	}
	temp, err := os.MkdirTemp("", "skillshare-git-update-*")
	if err != nil {
		return nil, err
	}
	// Partial clones lack intermediate blobs; git >= 2.45.1 refuses to
	// lazy-fetch them through a local upload-pack unless re-enabled.
	env := append(AuthEnvForURL(getRemoteURL(repoPath), opts), "GIT_NO_LAZY_FETCH=0")
	c := &GitUpdateCandidate{Path: filepath.Join(temp, filepath.Base(repoPath)), BeforeHash: before, repoPath: repoPath, tempDir: temp, discard: discard, state: state, env: env}
	defer func() {
		if err != nil {
			c.Close()
		}
	}()
	// Shared objects are immutable; fetched and merged candidate objects stay
	// private until Publish imports the approved revision.
	if err = runGitCommandEnv([]string{"clone", "--quiet", "--shared", "--no-checkout", repoPath, c.Path}, "", c.env); err != nil {
		return nil, err
	}
	// The clone records repoPath's local branches as its remote-tracking refs.
	// Replace them, reflogs included, with repoPath's own: a pull --rebase
	// would otherwise find an unpushed commit in the upstream's reflog and
	// drop it, and Publish would copy local branches back as remote ones.
	clonedRemotes, err := gitOutput(c.Path, "for-each-ref", "--format=option no-deref%0adelete %(refname)", "refs/remotes")
	if err != nil {
		return nil, err
	}
	if clonedRemotes != "" {
		cmd := gitenv.Command("update-ref", "--stdin")
		cmd.Dir, cmd.Stdin = c.Path, strings.NewReader(clonedRemotes+"\n")
		if out, e := cmd.CombinedOutput(); e != nil {
			return nil, fmt.Errorf("cannot reset candidate remote refs: %w: %s", e, out)
		}
	}
	if err = runGitCommandEnv([]string{"fetch", "--quiet", "--no-tags", repoPath, "+refs/remotes/*:refs/remotes/*"}, c.Path, c.env); err != nil {
		return nil, err
	}
	configPath, err := gitOutput(repoPath, "rev-parse", "--path-format=absolute", "--git-path", "config")
	if err != nil {
		return nil, err
	}
	if err = copyFile(configPath, filepath.Join(c.Path, ".git", "config")); err != nil {
		return nil, err
	}
	// Sparse state must be copied before checkout, including per-worktree config.
	// Excludes keep the candidate's git status the same as the checkout's.
	for _, name := range []string{"config.worktree", "info/sparse-checkout", "info/exclude"} {
		path, e := gitOutput(repoPath, "rev-parse", "--git-path", name)
		if e != nil {
			return nil, e
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(repoPath, path)
		}
		if _, e := os.Stat(path); os.IsNotExist(e) {
			continue
		}
		if err = copyFile(path, filepath.Join(c.Path, ".git", name)); err != nil {
			return nil, err
		}
	}
	if err = runGitCommandEnv([]string{"config", "--worktree", "core.worktree", c.Path}, c.Path, nil); err != nil {
		return nil, err
	}
	if err = gitResetHard(c.Path, before); err != nil {
		return nil, err
	}
	// Relative filesystem remotes must still resolve from the original repo.
	remotes, err := gitOutput(repoPath, "remote")
	if err != nil {
		return nil, err
	}
	for _, remote := range strings.Fields(remotes) {
		u, e := gitOutput(repoPath, "remote", "get-url", remote)
		if e != nil {
			return nil, e
		}
		if u != "" && !filepath.IsAbs(u) && !strings.Contains(u, ":") && !strings.HasPrefix(u, "~") {
			if err = runGitCommandEnv([]string{"remote", "set-url", remote, filepath.Join(repoPath, u)}, c.Path, nil); err != nil {
				return nil, err
			}
		}
	}
	if !discard {
		if err = applyGitCandidatePatches(c.Path, state[1:]); err != nil {
			return nil, err
		}
	}
	// Include untracked and ignored files, as the existing audit did. Overlay
	// edited worktree bytes too: git apply can change them via core.autocrlf.
	commands := [][]string{{"ls-files", "--others", "-z"}}
	if !discard {
		commands = append(commands,
			[]string{"diff", "--name-only", "--diff-filter=ACMRT", "-z", "HEAD"},
			[]string{"diff", "--name-only", "--diff-filter=ACMRT", "-z"})
	}
	files := make(map[string]bool)
	for _, args := range commands {
		cmd := gitenv.Command(args...)
		cmd.Dir = repoPath
		out, e := cmd.Output()
		if e != nil {
			return nil, e
		}
		for _, name := range strings.Split(string(out), "\x00") {
			if name != "" {
				files[name] = true
			}
		}
	}
	for name := range files {
		src, dst := filepath.Join(repoPath, name), filepath.Join(c.Path, name)
		if err = os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return nil, err
		}
		info, e := os.Lstat(src)
		if e != nil {
			return nil, e
		}
		// Never write through a candidate symlink when replacing a local edit.
		if err = os.Remove(dst); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, e := os.Readlink(src)
			if e != nil {
				return nil, e
			}
			err = os.Symlink(target, dst)
		} else {
			err = copyFile(src, dst)
		}
		if err != nil {
			return nil, err
		}
	}
	return c, nil
}

// HoldsTrackedFolders refuses an update after which a checkout that tracks only
// some folders would hold none of them, because upstream renamed or removed
// them: the next sync would remove every skill. Folders that were already gone
// before the update do not count.
func (c *GitUpdateCandidate) HoldsTrackedFolders(revision string) error {
	var gone []string
	for _, folder := range sparseCheckoutPaths(c.Path) {
		has := func(rev string) bool {
			_, err := gitOutput(c.Path, "rev-parse", "--verify", "--quiet", rev+":"+folder)
			return err == nil
		}
		switch {
		case has(revision):
			return nil
		case has(c.BeforeHash):
			gone = append(gone, folder)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	return fmt.Errorf("upstream no longer has %s, the only part of the repository tracked here; the installed version was kept. If it moved, track the new folder: skillshare install <repo>//<folder> --track --force", strings.Join(gone, ", "))
}

// prepareCandidateAudit keeps path-sensitive scans equivalent after relocation.
func prepareCandidateAudit(sourceDir, logicalPath, candidatePath string) error {
	candidatePath, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		return err
	}
	inside := func(path string) bool {
		rel, err := filepath.Rel(candidatePath, path)
		return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	}
	if err := sourcewalk.Walk(candidatePath, sourcewalk.Options{}, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return nil
		}
		resolved, err := filepath.EvalSymlinks(path)
		var missing *fs.PathError
		if errors.As(err, &missing) && errors.Is(err, fs.ErrNotExist) {
			// Sparse checkouts leave links into excluded directories dangling,
			// and the published checkout shares that sparse state. Only a link
			// that leaves the candidate can reach content the scan did not see.
			// Check the lexical target too, since Windows cleans ".." first.
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if filepath.IsAbs(target) || filepath.VolumeName(target) != "" || os.IsPathSeparator(target[0]) ||
				!inside(missing.Path) || !inside(filepath.Join(filepath.Dir(path), target)) {
				return fmt.Errorf("candidate symlink %s escapes the isolated checkout", path)
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("cannot resolve candidate symlink %s: %w", path, err)
		}
		if !inside(resolved) {
			return fmt.Errorf("candidate symlink %s escapes the isolated checkout", path)
		}
		return nil
	}); err != nil {
		return err
	}
	if sourceDir == "" {
		sourceDir = filepath.Dir(logicalPath)
	}
	rel, err := filepath.Rel(sourceDir, logicalPath)
	if err != nil {
		return err
	}
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return nil // The ordinary scanner also skips unavailable metadata.
	}
	if entry := store.GetByPath(filepath.ToSlash(rel)); entry != nil {
		snapshot := NewMetadataStore()
		snapshot.Set(filepath.Base(candidatePath), entry)
		return snapshot.Save(filepath.Dir(candidatePath))
	}
	return nil
}

func applyGitCandidatePatches(repoPath string, patches []string) error {
	for i, patch := range patches {
		if patch == "" {
			continue
		}
		args := []string{"apply", "--binary"}
		if i == 0 {
			args = append(args, "--index")
		}
		cmd := gitenv.Command(args...)
		cmd.Dir, cmd.Stdin = repoPath, strings.NewReader(patch)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("cannot apply local edits: %w: %s", err, out)
		}
	}
	return nil
}

func gitCandidateState(repoPath string) (state [3]string, err error) {
	for i, args := range [][]string{
		{"status", "--porcelain", "-z", "-uall"},
		{"diff", "--binary", "--cached", "HEAD"},
		{"diff", "--binary"},
	} {
		cmd := gitenv.Command(args...)
		cmd.Dir = repoPath
		out, e := cmd.Output()
		if e != nil {
			return state, e
		}
		state[i] = string(out)
	}
	return state, nil
}

// LinksWithin fails with ErrLinkOutside when a link committed in the candidate
// leads outside it or into its .git folder.
func (c *GitUpdateCandidate) LinksWithin() error {
	return checkoutLinksWithin(c.Path)
}

// Publish imports precisely revision from the local candidate, not upstream.
// The active checkout must still match the state used to prepare the candidate.
func (c *GitUpdateCandidate) Publish(revision string) error {
	if err := c.importRevision(revision); err != nil {
		return err
	}
	var localEdits string
	var err error
	if c.discard && (c.state[1] != "" || c.state[2] != "") {
		// Create an immutable snapshot without changing the worktree or stash ref.
		localEdits, err = gitOutput(c.repoPath, "-c", "user.name=skillshare", "-c", "user.email=skillshare@localhost", "stash", "create")
		if err != nil {
			return fmt.Errorf("cannot preserve local edits before force update: %w", err)
		}
	}
	restoreCheckout := GitCheckoutRecovery(c.repoPath, revision)
	if c.discard || c.state[0] == "" {
		err = gitResetHard(c.repoPath, revision)
	} else {
		// install --track --update permits compatible local edits.
		err = runGitCommandEnv([]string{"merge", "--ff-only", "--no-edit", revision}, c.repoPath, nil)
	}
	if err != nil {
		_ = runGitCommandEnv([]string{"merge", "--abort"}, c.repoPath, nil)
		if head, _ := getGitFullHash(c.repoPath); head == c.BeforeHash {
			restoreCheckout()
			if localEdits != "" {
				// Include originally deleted paths when restoring the saved worktree.
				baseErr := runGitCommandEnv([]string{"read-tree", "-m", c.BeforeHash}, c.repoPath, nil)
				// Restore every writable path even if another path is read-only.
				restoreErr := runGitCommandEnv([]string{"restore", "--source=" + localEdits, "--worktree", "--", "."}, c.repoPath, nil)
				indexErr := runGitCommandEnv([]string{"read-tree", "-m", localEdits + "^2"}, c.repoPath, nil)
				if baseErr != nil || restoreErr != nil || indexErr != nil {
					err = fmt.Errorf("%w (restoring local edits failed: base: %v; worktree: %v; index: %v)", err, baseErr, restoreErr, indexErr)
				}
			}
		}
	}
	return err
}

// PublishInPlace is Publish for a checkout whose files already are revision's
// (git.AdoptUpstream). It moves only the branch and the index and writes no
// file, so an edit made since the comparison stays as a local change.
func (c *GitUpdateCandidate) PublishInPlace(revision string) error {
	if err := c.importRevision(revision); err != nil {
		return err
	}
	return runGitCommandEnv([]string{"reset", "--quiet", "--mixed", revision}, c.repoPath, nil)
}

// importRevision checks that revision may be published and the active checkout
// is still the one the candidate was made from, then fetches it there.
func (c *GitUpdateCandidate) importRevision(revision string) error {
	// Checked here, not in the audit, so an update with the audit skipped
	// cannot publish a link that leaves the repository either. An update with
	// nothing new publishes nothing, so it is not checked.
	if revision != c.BeforeHash {
		if err := c.LinksWithin(); err != nil {
			return err
		}
	}
	head, err := getGitFullHash(c.repoPath)
	if err != nil {
		return err
	}
	state, err := gitCandidateState(c.repoPath)
	if err != nil && !c.discard {
		return err
	}
	if head != c.BeforeHash || state != c.state {
		return fmt.Errorf("checkout changed while auditing; update aborted, retry after committing or stashing changes")
	}
	return runGitCommandEnv([]string{"fetch", "--quiet", "--no-tags", c.Path, revision, "+refs/remotes/*:refs/remotes/*"}, c.repoPath, c.env)
}

func (c *GitUpdateCandidate) Close() {
	_ = os.RemoveAll(c.tempDir)
}
