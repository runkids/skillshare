package install

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"skillshare/internal/gitenv"
)

func gitSupportsSparseCheckout() bool {
	out, err := gitenv.Command("--version").Output()
	if err != nil {
		return false
	}
	return supportsSparseCheckoutVersion(strings.TrimSpace(string(out)))
}

func supportsSparseCheckoutVersion(versionOutput string) bool {
	// Examples:
	//   git version 2.44.0
	//   git version 2.39.3 (Apple Git-146)
	fields := strings.Fields(versionOutput)
	if len(fields) < 3 {
		return false
	}
	ver := fields[2]
	parts := strings.Split(ver, ".")
	if len(parts) < 2 {
		return false
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	if major > 2 {
		return true
	}
	return major == 2 && minor >= 25
}

func sparseCloneSubdir(url, subdir, destPath, branch string, extraEnv []string, onProgress ProgressCallback) error {
	return sparseCloneSubdirs(url, []string{subdir}, destPath, branch, extraEnv, onProgress)
}

// sparseCloneSubdirs sparse-clones only the named subdirectories of a repo
// in one clone, so a group of skills from one repository fetches just their
// folders instead of the whole tree (#1386).
func sparseCloneSubdirs(url string, subdirs []string, destPath, branch string, extraEnv []string, onProgress ProgressCallback) error {
	seen := make(map[string]bool, len(subdirs))
	uniq := make([]string, 0, len(subdirs))
	for _, subdir := range subdirs {
		subdir = strings.TrimSpace(subdir)
		if subdir == "" {
			return fmt.Errorf("sparse checkout requires non-empty subdir")
		}
		if !seen[subdir] {
			seen[subdir] = true
			uniq = append(uniq, subdir)
		}
	}
	if len(uniq) == 0 {
		return fmt.Errorf("sparse checkout requires non-empty subdir")
	}

	if err := cloneTrees(url, destPath, branch, extraEnv, onProgress); err != nil {
		return err
	}
	return checkoutFolders(destPath, uniq, extraEnv)
}

// cloneTrees clones the commit at branch without any file content: enough to
// list its folders and compare their tree hashes. HEAD is the commit, and
// nothing is checked out.
func cloneTrees(url, destPath, branch string, extraEnv []string, onProgress ProgressCallback) error {
	cloneArgs := []string{"clone", "--filter=blob:none", "--no-checkout", "--depth", "1"}
	// clone --branch rejects a commit SHA: clone the default branch and fetch
	// the commit below instead.
	sha := IsCommitSHA(branch)
	if branch != "" && !sha {
		cloneArgs = append(cloneArgs, "--branch", branch)
	}
	if onProgress != nil {
		cloneArgs = append(cloneArgs, "--progress")
	} else {
		cloneArgs = append(cloneArgs, "--quiet")
	}
	cloneArgs = append(cloneArgs, "--", url, destPath)
	if err := runGitCommandWithProgress(cloneArgs, "", extraEnv, onProgress); err != nil {
		return err
	}

	if !sha {
		return nil
	}
	// Servers only resolve a full SHA here; an abbreviated one fails and the
	// caller falls back to a full clone.
	if err := runGitCommandWithProgress([]string{"fetch", "--quiet", "--depth", "1", "--filter=blob:none", "origin", branch}, destPath, extraEnv, nil); err != nil {
		return err
	}
	return runGitCommandWithProgress([]string{"update-ref", "--no-deref", "HEAD", "FETCH_HEAD"}, destPath, extraEnv, nil)
}

// checkoutFolders fetches and checks out only subdirs of a cloneTrees clone.
func checkoutFolders(repoPath string, subdirs, extraEnv []string) error {
	if err := runGitCommandWithProgress(append([]string{"sparse-checkout", "set", "--"}, subdirs...), repoPath, extraEnv, nil); err != nil {
		return err
	}
	return runGitCommandWithProgress([]string{"checkout", "--quiet"}, repoPath, extraEnv, nil)
}

// sparseLinksFetched fails when a link under subdir points to something the
// sparse checkout left out, such as ../../shared/ref.md, so a caller that
// copies subdir falls back to a full clone where the link resolves. A
// tracked checkout keeps such links instead (#1030). A directory link needs
// its whole target tree fetched: another selected folder inside the target
// makes the directory exist while leaving the rest out, and copying would
// silently drop it.
func sparseLinksFetched(repoPath, subdir string, extraEnv []string) error {
	entries, err := gitLsTree(repoPath, extraEnv, strings.Trim(subdir, "/"))
	if err != nil {
		return err
	}
	visited := make(map[string]bool)
	for _, e := range entries {
		if e.mode != "120000" {
			continue
		}
		if err := sparseLinkTargetFetched(repoPath, e.path, extraEnv, visited); err != nil {
			return err
		}
	}
	return nil
}

// sparseLinkTargetFetched checks one link at repo-relative linkPath: its
// target must exist, and a directory target inside the repository must have
// every tracked entry present, following links inside it as well.
func sparseLinkTargetFetched(repoPath, linkPath string, extraEnv []string, visited map[string]bool) error {
	if visited[linkPath] {
		return nil
	}
	visited[linkPath] = true
	absLink := filepath.Join(repoPath, filepath.FromSlash(linkPath))
	info, err := os.Stat(absLink)
	if err != nil {
		return fmt.Errorf("%s links to something the sparse checkout did not fetch", linkPath)
	}
	target, err := os.Readlink(absLink)
	if err != nil {
		// With core.symlinks=false Stat saw the placeholder, not its target.
		// Retry with the full tree so the copy can resolve the indexed link.
		return fmt.Errorf("cannot verify sparse link %s: %w", linkPath, err)
	}
	if filepath.IsAbs(target) || !info.IsDir() {
		return nil
	}
	targetAbs := filepath.Clean(filepath.Join(filepath.Dir(absLink), target))
	rel, err := filepath.Rel(repoPath, targetAbs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil
	}
	entries, err := gitLsTree(repoPath, extraEnv, filepath.ToSlash(rel))
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		// The path leads through another link, which ls-tree does not follow.
		return fmt.Errorf("cannot tell whether %s, which %s links to, was fetched whole", filepath.ToSlash(rel), linkPath)
	}
	for _, e := range entries {
		if _, err := os.Lstat(filepath.Join(repoPath, filepath.FromSlash(e.path))); err != nil {
			return fmt.Errorf("%s links to %s, which the sparse checkout only fetched in part", linkPath, filepath.ToSlash(rel))
		}
		if e.mode == "120000" {
			if err := sparseLinkTargetFetched(repoPath, e.path, extraEnv, visited); err != nil {
				return err
			}
		}
	}
	return nil
}

type gitTreeEntry struct {
	mode string
	kind string
	oid  string
	path string
}

func gitLsTree(repoPath string, extraEnv []string, paths ...string) ([]gitTreeEntry, error) {
	args := append([]string{"ls-tree", "-r", "-z", "HEAD", "--"}, paths...)
	out, err := gitBytesOutput(repoPath, extraEnv, args...)
	if err != nil {
		return nil, err
	}
	return parseLsTreeEntries(out), nil
}

func gitBytesOutput(repoPath string, extraEnv []string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
	defer cancel()

	cmd := gitCommand(ctx, args...)
	cmd.Dir = repoPath
	cmd.Env = append(cmd.Env, extraEnv...)
	return cmd.Output()
}

func parseLsTreeEntries(raw []byte) []gitTreeEntry {
	var entries []gitTreeEntry
	for _, rec := range bytes.Split(raw, []byte{0}) {
		if len(rec) == 0 {
			continue
		}
		tab := bytes.IndexByte(rec, '\t')
		if tab <= 0 {
			continue
		}
		fields := strings.Fields(string(rec[:tab]))
		if len(fields) < 3 {
			continue
		}
		entries = append(entries, gitTreeEntry{
			mode: fields[0],
			kind: fields[1],
			oid:  fields[2],
			path: string(rec[tab+1:]),
		})
	}
	return entries
}
