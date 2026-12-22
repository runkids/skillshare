package main

import (
	"fmt"
	"path/filepath"

	"skillshare/internal/install"
)

// missingTrackedRepoReason is the concise per-item reason used in summarized
// output (JSON items, UI). The full rehydration hint is surfaced once via
// missingTrackedRepoHint instead of being repeated on every item.
func missingTrackedRepoReason(dir string) string {
	if install.CanRestoreGit(dir) {
		return install.MissingGitReason
	}
	return "clone directory absent"
}

// missingTrackedRepoHint is the one-shot recovery instruction for missing
// tracked repos, shown alongside the summarized list.
func missingTrackedRepoHint(isProject bool) string {
	if isProject {
		return "Run 'skillshare install -p' to rehydrate tracked repositories"
	}
	return "Run 'skillshare install -g' to rehydrate tracked repositories, or 'skillshare uninstall <name> -g' to remove an unwanted declaration"
}

func missingTrackedRepoMessage(source, name string, isProject bool) string {
	if reason := missingTrackedRepoReason(filepath.Join(source, name)); reason == install.MissingGitReason {
		return fmt.Sprintf("%s: %s. %s.", name, reason, missingTrackedRepoHint(isProject))
	}
	return fmt.Sprintf("tracked repository clone is missing: %s (metadata exists but directory is absent). %s.", name, missingTrackedRepoHint(isProject))
}

// missingTrackedRepoResult returns a skipped updateResult for a tracked repo
// with no checkout on disk, and true. If the checkout exists it returns the
// zero value and false. Shared by the global and project single-target
// update paths so both report missing repos consistently (issue #212).
func missingTrackedRepoResult(t updateTarget) (updateResult, bool) {
	if !install.IsTrackedCheckout(t.path) {
		return updateResult{
			skipped:             1,
			items:               []updateJSONItem{{Name: t.name, Type: "repo", Status: "skipped", Error: missingTrackedRepoReason(t.path)}},
			missingTrackedRepos: []string{t.name},
		}, true
	}
	return updateResult{}, false
}
