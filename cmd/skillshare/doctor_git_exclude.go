package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/gitexclude"
	"skillshare/internal/ui"
)

// checkProjectGitExclude reports, for each project with git_exclude on, a
// folder that is not in a Git work tree and a delivered path the repository
// tracks, which info/exclude cannot hide (#1193). It is silent when no project
// turns git_exclude on.
func checkProjectGitExclude(cfg *config.Config, result *doctorResult) {
	var roots []string
	for root := range cfg.Projects {
		if cfg.ProjectGitExclude(root) {
			roots = append(roots, root)
		}
	}
	if len(roots) == 0 {
		return
	}
	slices.Sort(roots)
	var details []string
	for _, root := range roots {
		abs := config.ExpandPath(root)
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue // the missing-projects check reports it
		}
		if _, _, err := gitexclude.Locate(abs); errors.Is(err, gitexclude.ErrNotCheckout) {
			details = append(details, fmt.Sprintf("%s is not in a Git work tree", root))
			continue
		}
		_, tracked, err := gitexclude.Delivered(cfg, abs)
		if err != nil {
			details = append(details, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		if len(tracked) > 0 {
			details = append(details, fmt.Sprintf("%s: the repository tracks %s, so git status still shows changes to it", root, strings.Join(tracked, ", ")))
		}
	}
	if len(details) == 0 {
		ui.Row(ui.MarkOK, "Git exclude", fmt.Sprintf("%d project(s)", len(roots)), doctorWidth)
		result.addCheck("project_git_exclude", checkPass, "Delivered files are excluded in every project with git_exclude", nil)
		return
	}
	for _, d := range details {
		ui.Warning("Git exclude: %s", d)
		result.addWarning()
	}
	result.addCheck("project_git_exclude", checkWarning, fmt.Sprintf("%d project(s) with git_exclude cannot hide what sync delivers", len(details)), details)
}
