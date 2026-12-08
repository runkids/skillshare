package config

import (
	"fmt"
	"path/filepath"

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

func pathInGitRoot(root, p string) (string, bool, error) {
	root, err := resolvedAbsolutePath(root)
	if err != nil {
		return "", false, err
	}
	p, err = resolvedParentPath(p)
	if err != nil {
		return "", false, err
	}
	if !withinDir(root, p) {
		return "", false, nil
	}
	rel, err := filepath.Rel(root, p)
	return filepath.ToSlash(rel), err == nil, err
}

// CheckSharedWorktree refuses to stage an unusable in-root shared file.
func (c *Config) CheckSharedWorktree() error {
	unavailable := c.SharedFileErr()
	if unavailable == nil {
		return nil
	}
	_, inside, err := pathInGitRoot(c.EffectiveGitRoot(), unavailable.Path)
	if err != nil {
		return err
	}
	if inside {
		return unavailable
	}
	return nil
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
	names := []string{"config.shared.yaml"}
	seen := map[string]bool{names[0]: true}
	full := map[string]bool{names[0]: true}
	for _, name := range current {
		if withinDir(root, name) {
			rel, err := filepath.Rel(root, name)
			if err != nil {
				return err
			}
			full[filepath.ToSlash(rel)] = true
		}
	}
	for _, name := range append(state.Paths, current...) {
		if !withinDir(root, name) {
			continue
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !seen[rel] {
			names = append(names, rel)
			seen[rel] = true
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
