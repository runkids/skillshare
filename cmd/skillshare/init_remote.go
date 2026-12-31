package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	gitops "skillshare/internal/git"
	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/skillignore"
	ssync "skillshare/internal/sync"
	"skillshare/internal/trash"
	"skillshare/internal/utils"
)

const remoteInspectTimeout = 60 * time.Second

// remoteRepo is what init learned about a remote before writing anything.
type remoteRepo struct {
	url           string
	reachable     bool
	hasAttributes bool
	branch        string   // checked-out default branch, empty for an unborn HEAD
	reason        string   // why it could not be reached
	names         []string // top-level skill folder names
	skills        int      // logical skills found (agent variants count once)
	agents        int
	extras        int
	// rootScope means the repo versions the whole skillshare folder
	// (skills/, agents/, extras/), as git_root "root" pushes it.
	rootScope bool
	// subdir is the folder holding the skills in a skills-only repo.
	subdir string
}

// A root repository can start with agents, extras, or just a README.
// Git does not record the empty skills folder on the first machine.
func (p *initPlan) canPullRemote() bool {
	r := p.remote
	return r != nil && r.reachable && (r.skills > 0 || (r.branch != "" && p.gitScope == "root"))
}

// inspectRemote shallow-clones the repo into a temporary folder to see what
// it holds. Nothing outside the temporary folder is touched.
func inspectRemote(url string) *remoteRepo {
	r := &remoteRepo{url: url}
	if strings.HasPrefix(url, "-") {
		r.reason = "invalid URL"
		return r
	}
	tmp, err := os.MkdirTemp("", "skillshare-remote-*")
	if err != nil {
		r.reason = err.Error()
		return r
	}
	defer os.RemoveAll(tmp)

	ctx, cancel := context.WithTimeout(context.Background(), remoteInspectTimeout)
	defer cancel()
	repo := filepath.Join(tmp, "repo")
	env := remoteFetchEnv(url, parseOptsFromConfig(&config.Config{}))
	cmd := gitenv.CommandContext(ctx, "clone", "--depth", "1", "--quiet", "--", url, repo)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			r.reason = "timed out"
		} else {
			r.reason = remoteFailureReason(string(out))
		}
		return r
	}
	// A short ref can be "heads/main" when there is also a tag named main.
	if head, err := gitOutput(repo, "rev-parse", "--verify", "--symbolic-full-name", "HEAD"); err == nil {
		r.branch = strings.TrimPrefix(head, "refs/heads/")
	} else {
		r.branch, err = checkoutRemoteFallbackBranch(ctx, repo, env)
		if err != nil && !errors.Is(err, gitops.ErrNoRemoteBranches) {
			r.reason = err.Error()
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				r.reason = "timed out"
			}
			return r
		}
	}
	r.reachable = true
	// A remote without skills may still supply rules on the first pull.
	_, attrErr := os.Lstat(filepath.Join(repo, ".gitattributes"))
	r.hasAttributes = !os.IsNotExist(attrErr)

	skillsDir := repo
	switch {
	case gitops.HasConfigIgnoreRule(repo) && isDir(filepath.Join(repo, "skills")):
		r.rootScope = true
		skillsDir = filepath.Join(repo, "skills")
	case isDir(filepath.Join(repo, "skills")) && !hasSkillDirsBesides(repo, "skills"):
		r.subdir = "skills"
		skillsDir = filepath.Join(repo, "skills")
	}
	entries, _ := os.ReadDir(skillsDir)
	for _, e := range entries {
		if isSkillEntry(skillsDir, e) {
			r.names = append(r.names, e.Name())
		}
	}
	if discovered, err := ssync.DiscoverSourceSkills(skillsDir); err == nil {
		r.skills = ssync.CountSkills(discovered).Skills
	}
	if r.rootScope || (r.skills == 0 && r.branch != "") {
		r.agents = countEntries(filepath.Join(repo, "agents"))
		r.extras = countEntries(filepath.Join(repo, "extras"))
	}
	return r
}

// checkoutRemoteFallbackBranch checks out the branch GetRemoteDefaultBranch
// selects when the shallow clone left an unborn HEAD (for example a bare repo
// initialized with HEAD -> main while commits were pushed to master).
func checkoutRemoteFallbackBranch(ctx context.Context, repo string, env []string) (string, error) {
	fetch := gitenv.CommandContext(ctx, "fetch", "--depth", "1", "--no-tags", "--quiet", "origin", "+refs/heads/*:refs/remotes/origin/*")
	fetch.Dir = repo
	fetch.Env = env
	if out, err := fetch.CombinedOutput(); err != nil {
		// A wildcard fetch can fail silently when there are no heads to fetch.
		heads := gitenv.CommandContext(ctx, "ls-remote", "--heads", "origin")
		heads.Dir = repo
		heads.Env = env
		if refs, err := heads.Output(); err == nil && len(refs) == 0 {
			return "", gitops.ErrNoRemoteBranches
		}
		return "", fmt.Errorf("fetch failed: %s", remoteFailureReason(string(out)))
	}
	branch, err := gitops.GetRemoteDefaultBranch(repo)
	if err != nil {
		return "", err
	}
	checkout := gitenv.CommandContext(ctx, "checkout", "--quiet", "--detach", "refs/remotes/origin/"+branch)
	checkout.Dir = repo
	checkout.Env = env
	if out, err := checkout.CombinedOutput(); err != nil {
		return "", fmt.Errorf("checkout failed: %s", remoteFailureReason(string(out)))
	}
	return branch, nil
}

// remoteFailureReason turns git's error output into a short reason.
func remoteFailureReason(out string) string {
	switch {
	case strings.Contains(out, "Could not read from remote"), strings.Contains(out, "Permission denied"):
		return "no access (check your SSH key or token)"
	case strings.Contains(out, "not found"), strings.Contains(out, "does not exist"):
		return "repo not found"
	case strings.Contains(out, "Could not resolve host"):
		return "no network"
	}
	if line, _, _ := strings.Cut(strings.TrimSpace(out), "\n"); line != "" {
		return line
	}
	return "unreachable"
}

// replacedLocal names the local versions that a pulled repo's own replaced.
type replacedLocal struct {
	skills []string // copied to the trash
	files  []string // saved to the file history
}

// pullRemote fetches origin and moves the new repo at gitRoot onto the remote's
// default branch. The remote's files win; keepReplaced saves what they replace.
func pullRemote(gitRoot, skillsDir string, remote *remoteRepo, parseOpts install.ParseOptions, rootScope bool) (replacedLocal, error) {
	ctx, cancel := context.WithTimeout(context.Background(), remoteFetchTimeout*4)
	defer cancel()
	fetch := gitenv.CommandContext(ctx, "fetch", "origin")
	fetch.Dir = gitRoot
	fetch.Env = remoteFetchEnv(remote.url, parseOpts)
	if out, err := fetch.CombinedOutput(); err != nil {
		return replacedLocal{}, fmt.Errorf("fetch failed: %s", remoteFailureReason(string(out)))
	}
	// A fresh fetch may not set origin/HEAD. Use the branch we showed
	// during inspection instead of guessing from common branch names.
	if remote.branch == "" {
		return replacedLocal{}, gitops.ErrNoRemoteBranches
	}
	ref := "refs/remotes/origin/" + remote.branch
	if rootScope {
		if gitops.RemoteTracksConfig(gitRoot, ref) {
			return replacedLocal{}, errors.New("remote tracks machine-specific config.yaml; untrack it on the remote first")
		}
		entry, err := gitOutput(gitRoot, "ls-tree", ref, "--", ".gitignore")
		if err != nil || (entry != "" && !strings.HasPrefix(entry, "100")) {
			return replacedLocal{}, errors.New("cannot safely combine the remote .gitignore with local rules")
		}
	}
	replaced, err := keepReplaced(gitRoot, skillsDir, ref)
	if err != nil {
		return replacedLocal{}, fmt.Errorf("nothing was replaced, because a local file could not be saved first: %w", err)
	}
	if err := resetToRemoteBranch(gitRoot, ref); err != nil {
		if len(replaced.skills) > 0 {
			err = fmt.Errorf("%w; the trash holds a copy of %s", err, strings.Join(replaced.skills, ", "))
		}
		return replacedLocal{}, err
	}
	return replaced, nil
}

// keepReplaced saves the local files that checking out ref would overwrite: git
// replaces untracked files without keeping them. A skill is copied to the trash
// as a whole, any other file goes to the file history. Files that already hold
// the same content are left out.
func keepReplaced(gitRoot, skillsDir, ref string) (replacedLocal, error) {
	var out replacedLocal
	paths, err := replacedPaths(gitRoot, ref)
	if err != nil {
		return out, err
	}
	seen := map[string]bool{}
	for _, path := range paths {
		abs := filepath.Join(gitRoot, filepath.FromSlash(path))
		if skill := skillFolderOf(skillsDir, abs); skill != "" {
			if seen[skill] {
				continue
			}
			seen[skill] = true
			dir, keep := filepath.Join(skillsDir, filepath.FromSlash(skill)), trash.CopyToTrash
			if utils.IsSymlinkOrJunction(dir) {
				keep = trash.MoveToTrash
			}
			if _, err := keep(dir, skill, trash.TrashDir()); err != nil {
				return out, err
			}
			out.skills = append(out.skills, skill)
			continue
		}
		info, err := os.Lstat(abs)
		if err != nil {
			return out, err
		}
		if !info.Mode().IsRegular() {
			return out, fmt.Errorf("%s is in the way of a file in the repo; move it elsewhere", utils.FoldHomePath(abs))
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return out, err
		}
		if err := ssync.BackupContent(abs, data, ssync.BackupReasonPull); err != nil {
			return out, err
		}
		out.files = append(out.files, path)
	}
	return out, nil
}

// replacedPaths lists what checking out ref in gitRoot would replace, as slash
// paths: files with other content, and whatever sits where ref has a folder.
func replacedPaths(gitRoot, ref string) ([]string, error) {
	tree, err := gitBytes(gitRoot, nil, "ls-tree", "-r", "-z", ref)
	if err != nil {
		return nil, fmt.Errorf("failed to list the repo's files: %w", err)
	}
	var paths, same, want []string // same[i] is a path to compare with the blob want[i]
	seen := map[string]bool{}
	for line := range strings.SplitSeq(string(tree), "\x00") {
		entry, path, ok := strings.Cut(line, "\t")
		// init has just written the root .gitignore itself.
		if !ok || path == ".gitignore" {
			continue
		}
		at, info := firstNonDir(gitRoot, path)
		if info == nil || seen[at] {
			continue
		}
		seen[at] = true
		if fields := strings.Fields(entry); at == path && info.Mode().IsRegular() && strings.HasPrefix(fields[0], "100") && !strings.Contains(path, "\n") {
			same, want = append(same, path), append(want, fields[2])
			continue
		}
		paths = append(paths, at)
	}
	if len(same) == 0 {
		return paths, nil
	}
	out, err := gitBytes(gitRoot, []byte(strings.Join(same, "\n")+"\n"), "hash-object", "--stdin-paths")
	if err != nil {
		return nil, fmt.Errorf("failed to compare local files with the repo: %w", err)
	}
	have := strings.Fields(string(out))
	if len(have) != len(same) {
		return nil, errors.New("failed to compare local files with the repo")
	}
	for i, path := range same {
		if have[i] != want[i] {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// firstNonDir follows the slash path below root and returns the first part that
// exists and is not a real folder, or the path itself when all of it exists.
// info is nil when nothing is there.
func firstNonDir(root, path string) (at string, info os.FileInfo) {
	for i := 0; i <= len(path); i++ {
		if i < len(path) && path[i] != '/' {
			continue
		}
		abs := filepath.Join(root, filepath.FromSlash(path[:i]))
		info, err := os.Lstat(abs)
		if err != nil {
			return "", nil
		}
		if i == len(path) || !info.IsDir() || utils.IsSymlinkOrJunction(abs) {
			return path[:i], info
		}
	}
	return "", nil
}

// skillFolderOf returns the outermost skill folder below skillsDir that holds
// abs, as a slash path, or "" when abs is not part of a skill.
func skillFolderOf(skillsDir, abs string) string {
	rel, err := filepath.Rel(skillsDir, abs)
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	rel = filepath.ToSlash(rel)
	for i := 0; i <= len(rel); i++ {
		if i < len(rel) && rel[i] != '/' {
			continue
		}
		if _, err := os.Stat(filepath.Join(skillsDir, filepath.FromSlash(rel[:i]), "SKILL.md")); err == nil {
			return rel[:i]
		}
	}
	return ""
}

func gitBytes(dir string, stdin []byte, args ...string) ([]byte, error) {
	cmd := gitenv.Command(args...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd.Output()
}

// resetToRemoteBranch checks out origin/<branch> and tracks it so push and
// pull work without naming the remote.
func resetToRemoteBranch(gitRoot, ref string) error {
	reset := gitenv.Command("reset", "--hard", ref)
	reset.Dir = gitRoot
	if out, err := reset.CombinedOutput(); err != nil {
		return fmt.Errorf("git reset failed: %s", strings.TrimSpace(string(out)))
	}
	local := "main"
	current := gitenv.Command("branch", "--show-current")
	current.Dir = gitRoot
	if out, err := current.Output(); err == nil {
		if b := strings.TrimSpace(string(out)); b != "" {
			local = b
		}
	}
	track := gitenv.Command("branch", "--set-upstream-to="+ref, local)
	track.Dir = gitRoot
	track.Run() // best-effort
	return nil
}

// Keep the existing source scope when moving into skills/ would discard
// root ignore rules that apply to a mixed repository.
func hasSkillDirsBesides(dir, skip string) bool {
	if len(skillignore.ReadMatcher(dir).Patterns()) > 0 {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return true
		}
		for _, e := range entries {
			if e.Name() != skip && isSkillEntry(dir, e) {
				return true
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err == nil {
		return true
	}
	skills, _, err := ssync.DiscoverSourceSkillsLite(dir)
	if err != nil {
		return true
	}
	prefix := skip + "/"
	for _, s := range skills {
		// Only descendants belong to a collection. The folder itself may be a skill.
		if !strings.HasPrefix(s.RelPath, prefix) {
			return true
		}
	}
	return false
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func countEntries(dir string) int {
	entries, _ := os.ReadDir(dir)
	n := 0
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			n++
		}
	}
	return n
}
