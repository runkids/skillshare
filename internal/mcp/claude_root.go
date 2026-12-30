package mcp

import (
	"os"
	"path/filepath"
	"strings"
)

// claudeProjectRoot returns the directory key Claude Code uses in ~/.claude.json
// under "projects": the main Git working tree root when projectRoot is inside a
// repository, a subfolder of one, or a linked Git worktree, with symlinks resolved.
func claudeProjectRoot(projectRoot string) string {
	if projectRoot == "" {
		return ""
	}
	resolved := evalExistingSymlinks(projectRoot)
	for cur := resolved; ; {
		dotGit := filepath.Join(cur, ".git")
		if info, err := os.Stat(dotGit); err == nil {
			if info.IsDir() {
				return cur
			}
			if mainRoot := mainWorktreeRoot(cur, dotGit); mainRoot != "" {
				return mainRoot
			}
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return resolved
		}
		cur = parent
	}
}

// mainWorktreeRoot resolves a linked worktree's .git file back to the main
// repository's working tree when commondir points at a non-bare .git directory.
// Submodules have no commondir file and stay rooted at their own checkout.
func mainWorktreeRoot(checkout, dotGitFile string) string {
	raw, err := os.ReadFile(dotGitFile)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(raw))
	gitDir, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return ""
	}
	gitDir = strings.TrimSpace(gitDir)
	if gitDir == "" {
		return ""
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(checkout, gitDir)
	}
	gitDir = evalExistingSymlinks(gitDir)

	commonRaw, err := os.ReadFile(filepath.Join(gitDir, "commondir"))
	if err != nil {
		return ""
	}
	commonRel := strings.TrimSpace(string(commonRaw))
	if commonRel == "" {
		return ""
	}
	commonDir := commonRel
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(gitDir, commonDir)
	}
	commonDir = evalExistingSymlinks(commonDir)
	if filepath.Base(commonDir) != ".git" {
		return ""
	}
	return evalExistingSymlinks(filepath.Dir(commonDir))
}

// evalExistingSymlinks resolves symlinks along the deepest existing prefix of path
// so paths whose leaf folder has not been created yet still canonicalize symlinked ancestors.
func evalExistingSymlinks(path string) string {
	cleaned := filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved)
	}
	var tail []string
	cur := cleaned
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return cleaned
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			out := resolved
			for i := len(tail) - 1; i >= 0; i-- {
				out = filepath.Join(out, tail[i])
			}
			return filepath.Clean(out)
		}
	}
}
