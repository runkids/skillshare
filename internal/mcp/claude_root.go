package mcp

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/utils"
)

// claudeProjectRoot returns the directory key Claude Code uses in ~/.claude.json
// under "projects": the main Git working tree root when projectRoot is inside a
// repository, a subfolder of one, or a linked Git worktree, with symlinks resolved.
func claudeProjectRoot(projectRoot string) string {
	if projectRoot == "" {
		return ""
	}
	resolved := utils.ResolveExisting(projectRoot)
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
	gitDir = utils.ResolveExisting(gitDir)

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
	commonDir = utils.ResolveExisting(commonDir)
	if filepath.Base(commonDir) != ".git" {
		return ""
	}
	return utils.ResolveExisting(filepath.Dir(commonDir))
}

func isClaudeRepo(root string) bool {
	_, err := os.Stat(filepath.Join(root, ".git"))
	return err == nil
}
