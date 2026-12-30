package git

import (
	"fmt"
	"path/filepath"

	"skillshare/internal/gitenv"
	"skillshare/internal/gitexclude"
)

// DiscardChanges restores tracked files and the index to HEAD, and removes
// untracked files. Ignored files and nested repositories are kept. At root
// scope, the machine-specific config.yaml is also kept, even if tracked. So are
// the leftover staging folders in skills and new personal overrides, which no
// change list shows.
func DiscardChanges(dir, skills string, preserveConfig bool) error {
	paths := []string{"."}
	cleanArgs := []string{"clean", "-fd", "-e", "__pycache__/", "-e", "*.pyc"}
	if preserveConfig {
		paths = append(paths, ":(top,exclude)config.yaml")
		cleanArgs = append(cleanArgs, "-e", "/config.yaml")
	}
	// Not a pathspec: clean deletes a wholly untracked folder without looking
	// for an excluded path inside it.
	for _, path := range unlisted(dir, skills) {
		cleanArgs = append(cleanArgs, "-e", gitexclude.Pattern("", filepath.ToSlash(path)))
	}
	changed := false
	// Check both diffs: staged and unstaged edits can cancel each other out.
	// Skip restore when neither has changes, including an empty initial commit.
	for _, args := range [][]string{{"diff", "--name-only", "HEAD"}, {"diff", "--cached", "--name-only", "HEAD"}} {
		cmd := gitenv.Command(append(append(args, "--"), paths...)...)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("failed to check changes: %w", err)
		}
		changed = changed || len(out) > 0
	}
	// Clean first, while the local .gitignore still defines ignored files.
	// A single -f deliberately preserves nested repositories.
	commands := [][]string{append(cleanArgs, "--", ".")}
	if changed {
		commands = append(commands, append([]string{"restore", "--source=HEAD", "--staged", "--worktree", "--no-recurse-submodules", "--"}, paths...))
	}
	for _, args := range commands {
		cmd := gitenv.Command(args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to discard changes: %w: %s", err, out)
		}
	}
	return nil
}
