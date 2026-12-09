package config

import (
	"fmt"
	"path/filepath"
	"slices"

	gitops "skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/utils"
)

func resolvedAbsolutePath(p string) (string, error) {
	p, err := utils.ConfigWritePath(p, false)
	if err != nil {
		return "", err
	}
	return filepath.Abs(p)
}

func resolvedParentPath(p string) (string, error) {
	dir, err := resolvedAbsolutePath(filepath.Dir(p))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(p)), nil
}

func pathInGitRoot(root, p string) (bool, error) {
	root, err := resolvedAbsolutePath(root)
	if err != nil {
		return false, err
	}
	names, err := sharedNames(p)
	return slices.ContainsFunc(names, func(name string) bool { return withinDir(root, name) }), err
}

// PathInGitRoot reports whether p resolves within the configured Git root.
func PathInGitRoot(root, p string) (bool, error) { return pathInGitRoot(root, p) }

// CheckSharedWorktree refuses to stage an unusable in-root shared file.
func (c *Config) CheckSharedWorktree() error {
	unavailable := c.SharedFileErr()
	if unavailable == nil {
		return nil
	}
	inside, err := pathInGitRoot(c.EffectiveGitRoot(), unavailable.Path)
	if inside {
		return unavailable
	}
	return err
}

// sharedNames captures the tracked name and its resolved target at load time.
func sharedNames(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	tracked, err := resolvedParentPath(path)
	if err != nil {
		return nil, err
	}
	target, err := resolvedAbsolutePath(path)
	if err != nil {
		return nil, err
	}
	return []string{tracked, target}, nil
}

// CheckSharedOutgoing validates current names and checks remembered names for privacy.
func (c *Config) CheckSharedOutgoing(configPath string, opts install.ParseOptions) error {
	if c.Shared == nil {
		return nil
	}
	if err := c.CheckSharedWorktree(); err != nil {
		return err
	}
	root, err := resolvedAbsolutePath(c.EffectiveGitRoot())
	if err != nil {
		return err
	}
	current, err := sharedNames(c.SharedFileStatus().Path)
	if err != nil {
		return err
	}
	state, err := rememberSharedNames(configPath, root, current)
	if err != nil {
		return err
	}
	// State now holds every in-root current name too; rel is exact inside root.
	rel := func(name string) string {
		r, _ := filepath.Rel(root, name)
		return filepath.ToSlash(r)
	}
	names := []string{"config.shared.yaml"}
	full := map[string]bool{names[0]: true}
	for _, name := range current {
		if withinDir(root, name) {
			full[rel(name)] = true
		}
	}
	for _, name := range state.Paths {
		resolvedName, err := resolvedParentPath(name)
		if err != nil {
			return err
		}
		for _, candidate := range []string{name, resolvedName} {
			if withinDir(root, candidate) && !slices.Contains(names, rel(candidate)) {
				names = append(names, rel(candidate))
			}
		}
	}
	blobs, err := gitops.OutgoingBlobs(root, names, opts)
	if err != nil {
		return err
	}
	var findings []string
	oldest := ""
	for _, blob := range blobs {
		var failure *SharedFileUnavailable
		if full[blob.Path] && !blob.Symlink {
			_, failure = CheckSharedFile(blob.Path, []byte(blob.Text))
		} else {
			failure = CheckSharedFilePrivacy(blob.Path, []byte(blob.Text))
		}
		if failure == nil {
			continue
		}
		hash := blob.Commit
		if len(hash) > 7 {
			hash = hash[:7]
		}
		findings = append(findings, fmt.Sprintf("commit %s %s: %s", hash, blob.Path, failure.problem()))
		oldest = blob.Commit
	}
	if len(findings) > 0 {
		return &gitops.UnpushedSharedHistoryError{Findings: findings, Base: gitops.HistoryParent(root, oldest)}
	}
	return nil
}
