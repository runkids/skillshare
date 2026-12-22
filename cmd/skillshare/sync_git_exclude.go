package main

import (
	"fmt"
	"os"

	"skillshare/internal/config"
	"skillshare/internal/gitexclude"
	"skillshare/internal/ui"
)

// gitExcludeWarnings keeps what sync delivered into the projects in roots, or
// into every project, out of their checkouts' git status (#1193). A failure is
// a warning: the files are delivered either way. A dry run changes nothing.
func gitExcludeWarnings(cfg *config.Config, roots []string, dryRun bool) []string {
	if dryRun {
		return nil
	}
	return gitexclude.Warnings(cfg, roots)
}

// syncGitExclude runs gitExcludeWarnings after a sync and prints its warnings,
// on stderr when stdout carries JSON that has no warnings field.
func syncGitExclude(cfg *config.Config, dryRun, jsonOutput bool) {
	for _, w := range gitExcludeWarnings(cfg, nil, dryRun) {
		if jsonOutput {
			fmt.Fprintln(os.Stderr, "warning: "+w)
		} else {
			ui.Warning("%s", w)
		}
	}
}
