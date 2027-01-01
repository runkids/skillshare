package install

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// copyDir recursively copies src into dst, skipping any `.git` directory.
func copyDir(src, dst string) error {
	return copyDirWithin(src, dst, "", nil)
}

// copyDirExcluding recursively copies src into dst, skipping any `.git`
// directory and any excluded slash-normalized paths relative to src.
func copyDirExcluding(src, dst string, excludes map[string]bool) error {
	return copyDirWithin(src, dst, "", excludes)
}

// copyDirWithin recursively copies src into dst, dereferencing directory
// symlinks as real directories. When boundary is non-empty, symlink targets
// must resolve inside boundary and outside its `.git` directory. finalDst names
// where a staged dst goes afterwards, which src may hold, or be, as well.
func copyDirWithin(src, dst, boundary string, excludes map[string]bool, finalDst ...string) error {
	dsts := []string{sourcewalk.Canonical(dst)}
	for _, d := range finalDst {
		if d = sourcewalk.Canonical(d); !pathSameOrDescendant(sourcewalk.Canonical(src), d) {
			dsts = append(dsts, d)
		}
	}

	var resolvedBoundary string
	if boundary != "" {
		var err error
		resolvedBoundary, err = resolveCopyRoot(boundary)
		if err != nil {
			return fmt.Errorf("failed to resolve source boundary %s: %w", boundary, err)
		}
	}

	links := checkoutLinkTexts(src)
	if resolvedBoundary != "" {
		// Walked once without writing, so a refused link leaves nothing half copied.
		if err := copyDirWithState(src, dst, dsts, resolvedBoundary, "", excludes, links, map[string]bool{}, true); err != nil {
			return err
		}
	}
	return copyDirWithState(src, dst, dsts, resolvedBoundary, "", excludes, links, map[string]bool{}, false)
}

// copyDirWithState copies src into dst; with checkOnly it walks the same
// links and checks them without writing.
func copyDirWithState(src, dst string, dsts []string, resolvedBoundary, relPrefix string, excludes map[string]bool, links checkoutLinks, active map[string]bool, checkOnly bool) error {
	resolvedSrc, err := resolveCopyRoot(src)
	if err != nil {
		return err
	}
	if links.root != "" {
		resolvedSrc, err = filepath.Abs(resolvedSrc)
		if err != nil {
			return err
		}
	}
	if err := checkCopyBoundary(resolvedSrc, resolvedBoundary, relPrefix); err != nil {
		return err
	}
	if active[resolvedSrc] {
		label := relPrefix
		if label == "" {
			label = src
		}
		return fmt.Errorf("symlink cycle detected while copying %s", label)
	}
	active[resolvedSrc] = true
	defer delete(active, resolvedSrc)

	return filepath.Walk(resolvedSrc, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(resolvedSrc, path)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dst, relPath)
		fullRel := joinRelPath(relPrefix, filepath.ToSlash(relPath))

		// Never traverse dst or the previous version a --force reinstall set
		// aside beside it when copying a source tree that contains dst.
		if info.IsDir() && isDestination(path, dsts) {
			return filepath.SkipDir
		}

		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		if len(excludes) > 0 && info.IsDir() && fullRel != "" {
			if excludes[fullRel] {
				return filepath.SkipDir
			}
		}

		if info.IsDir() && relPath != "." && active[path] {
			return fmt.Errorf("symlink cycle detected while copying %s", fullRel)
		}

		if info.IsDir() {
			if checkOnly {
				return nil
			}
			return os.MkdirAll(dstPath, info.Mode().Perm()|0700)
		}

		if utils.IsLinkMode(path, info.Mode()) || links.paths[path] {
			resolvedTarget, resolveErr := links.resolve(path)
			if resolveErr != nil {
				if !info.Mode().IsRegular() && resolvedBoundary != "" && errors.Is(resolveErr, fs.ErrNotExist) {
					if err := danglingWithin(resolvedBoundary, path, fullRel); err != nil {
						return err
					}
				}
				return fmt.Errorf("failed to resolve symlink %s: %w", fullRel, resolveErr)
			}
			if err := checkCopyBoundary(resolvedTarget, resolvedBoundary, fullRel); err != nil {
				return err
			}
			targetInfo, statErr := os.Stat(resolvedTarget)
			if statErr != nil {
				return fmt.Errorf("failed to stat symlink target %s: %w", fullRel, statErr)
			}
			if targetInfo.IsDir() {
				if isDestination(resolvedTarget, dsts) {
					return nil
				}
				if info.Name() == ".git" || filepath.Base(resolvedTarget) == ".git" {
					return nil
				}
				if len(excludes) > 0 && fullRel != "" && excludes[fullRel] {
					return nil
				}
				return copyDirWithState(resolvedTarget, dstPath, dsts, resolvedBoundary, fullRel, excludes, links, active, checkOnly)
			}
			if checkOnly {
				return nil
			}
			return copyFile(resolvedTarget, dstPath)
		}

		if checkOnly {
			return nil
		}
		return copyFile(path, dstPath)
	})
}

func resolveCopyRoot(path string) (string, error) {
	if info, err := os.Lstat(path); err == nil && utils.IsLinkMode(path, info.Mode()) {
		path = sourcewalk.Canonical(path)
	}
	return filepath.EvalSymlinks(path)
}

type checkoutLinks struct {
	root  string
	paths map[string]bool
}

// Git may check out a mode 120000 entry as a regular file. Index names
// relative to the repository so a link can lead outside the chosen subdir.
func checkoutLinkTexts(src string) checkoutLinks {
	root, err := gitOutput(src, "rev-parse", "--show-toplevel")
	if err != nil || root == "" {
		return checkoutLinks{}
	}
	root = sourcewalk.Canonical(root)
	out, err := gitOutput(root, "ls-files", "--stage", "-z")
	if err != nil {
		return checkoutLinks{}
	}
	links := checkoutLinks{root: root, paths: map[string]bool{}}
	for _, entry := range strings.Split(out, "\x00") {
		meta, name, ok := strings.Cut(entry, "\t")
		if ok && strings.HasPrefix(meta, "120000 ") {
			links.paths[filepath.Join(root, filepath.FromSlash(name))] = true
		}
	}
	return links
}

func (links checkoutLinks) resolve(path string) (string, error) {
	if len(links.paths) == 0 {
		return resolveCopyRoot(path)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	seen := make(map[string]bool)
	for {
		// Resolve indexed directory links before looking up their children.
		prefix := path
		for !links.paths[prefix] && filepath.Dir(prefix) != prefix {
			prefix = filepath.Dir(prefix)
		}
		if !links.paths[prefix] {
			prefix = path
		}
		suffix, err := filepath.Rel(prefix, path)
		if err != nil {
			return "", err
		}
		resolved, err := resolveCopyRoot(prefix)
		if err != nil {
			return "", err
		}
		if len(seen) > 0 {
			if err := checkCopyBoundary(resolved, links.root, path); err != nil {
				return "", err
			}
		}
		if !links.paths[resolved] {
			if suffix != "." {
				path = filepath.Join(resolved, suffix)
				continue
			}
			return resolved, nil
		}
		info, err := os.Lstat(resolved)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return resolveCopyRoot(path)
		}
		if seen[resolved] {
			return "", fmt.Errorf("symlink cycle at %s", resolved)
		}
		seen[resolved] = true
		text, err := os.ReadFile(resolved)
		if err != nil {
			return "", err
		}
		path = string(text)
		if path == "" {
			return "", fmt.Errorf("empty link at %s", resolved)
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(filepath.Dir(resolved), path)
		}
		path = filepath.Join(path, suffix)
	}
}

func checkCopyBoundary(resolvedTarget, resolvedBoundary, relPath string) error {
	if resolvedBoundary == "" {
		return nil
	}
	label := relPath
	if label == "" {
		label = resolvedTarget
	}
	if !pathSameOrDescendant(resolvedTarget, resolvedBoundary) || inGitDir(resolvedBoundary, resolvedTarget) {
		return fmt.Errorf("%s %w", label, ErrLinkOutside)
	}
	return nil
}

func joinRelPath(prefix, rel string) string {
	if rel == "." || rel == "" {
		return prefix
	}
	if prefix == "" {
		return rel
	}
	return prefix + "/" + rel
}

func isDestination(path string, dsts []string) bool {
	return slices.ContainsFunc(dsts, func(dst string) bool {
		return pathSameOrDescendant(path, dst) || isBackupOf(path, dst)
	})
}

// isBackupOf reports whether path is a previous version of dst that
// setAsideInSource or SwapStagedIntoSource keeps beside it.
func isBackupOf(path, dst string) bool {
	abs, err := filepath.Abs(path)
	return err == nil && filepath.Dir(abs) == filepath.Dir(dst) &&
		strings.HasPrefix(filepath.Base(abs), ".skillshare-"+filepath.Base(dst)+".old.")
}

func pathSameOrDescendant(path, parent string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	absParent, err := filepath.Abs(parent)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(absParent, absPath)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !filepath.IsAbs(rel) && !startsWithParentTraversal(rel))
}

func startsWithParentTraversal(path string) bool {
	return len(path) > 2 && path[:2] == ".." && os.IsPathSeparator(path[2])
}

// copyFileWithin copies a single file, enforcing boundary when non-empty.
func copyFileWithin(src, dst, boundary string) error {
	src, err := checkoutLinkTexts(filepath.Dir(src)).resolve(src)
	if err != nil {
		return err
	}
	if boundary != "" {
		resolvedBoundary, err := resolveCopyRoot(boundary)
		if err != nil {
			return fmt.Errorf("failed to resolve source boundary %s: %w", boundary, err)
		}
		resolvedTarget, err := resolveCopyRoot(src)
		if err != nil {
			return fmt.Errorf("failed to resolve symlink %s: %w", filepath.Base(src), err)
		}
		if err := checkCopyBoundary(resolvedTarget, resolvedBoundary, filepath.Base(src)); err != nil {
			return err
		}
		src = resolvedTarget
	}
	return copyFile(src, dst)
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
