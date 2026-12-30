package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
)

// projectSkillsWalk returns a fresh traversal policy for one operation on a
// project's skills source, for commands that do not load a projectRuntime.
func projectSkillsWalk(root string, cfg *config.ProjectConfig) sourcewalk.Options {
	targets, _ := config.ResolveValidProjectTargets(root, cfg)
	return config.SkillsWalk(cfg.FollowSourceLinks, cfg.EffectiveSkillsSource(root), targets)
}

// followedRepoSkipped reports whether a git checkout directory met by an
// update --all walk sits behind a followed source link, which is the user's
// own checkout rather than a clone skillshare manages: --all must not pull,
// reset or audit-rollback it. The warning is non-empty only for the link
// entry itself; the walk skips the directory either way.
func followedRepoSkipped(walk sourcewalk.Options, walkRoot, path string) (warning string, skip bool) {
	if _, followed := walk.Follow.Resolve(path); !followed || !install.IsGitRepo(path) {
		return "", false
	}
	rel, err := filepath.Rel(walkRoot, path)
	if err != nil || strings.ContainsRune(rel, filepath.Separator) {
		return "", true
	}
	return fmt.Sprintf("%s: followed source link, not updated by --all; run `skillshare update %s%s` to pull that checkout", rel, rel, hintFlag), true
}

// findFollowedCheckout reports whether name names a first-level followed source
// link directly under sourceDir whose target is a git checkout, regardless of
// whether the link name carries the "_" tracked-repo prefix.
func findFollowedCheckout(sourceDir, name string, follow *sourcewalk.Follow) (rel, repoPath string) {
	if follow == nil {
		return "", ""
	}
	rel = path.Clean(filepath.ToSlash(name))
	if rel == "" || rel == "." || rel == ".." || rel == ".git" || strings.Contains(rel, "/") {
		return "", ""
	}
	p := filepath.Join(sourceDir, rel)
	if _, ok := follow.Resolve(p); !ok || !install.IsGitRepo(p) {
		return "", ""
	}
	return rel, p
}

// updatableRepos returns the tracked repositories under sourceDir together with
// any first-level followed source links that point at git checkouts (including
// links named without a leading "_").
func updatableRepos(sourceDir string, walks ...sourcewalk.Options) ([]string, error) {
	repos, err := install.GetTrackedRepos(sourceDir, walks...)
	if err != nil {
		return nil, err
	}
	if len(walks) == 0 || walks[0].Follow == nil {
		return repos, nil
	}
	seen := make(map[string]bool, len(repos))
	for _, r := range repos {
		seen[r] = true
	}
	entries, readErr := sourcewalk.ReadDir(sourceDir, walks[0])
	if readErr != nil {
		return repos, nil
	}
	added := false
	for _, entry := range entries {
		name := entry.Name()
		if seen[name] || !entry.IsDir() || name == ".git" {
			continue
		}
		p := filepath.Join(sourceDir, name)
		if _, ok := walks[0].Follow.Resolve(p); ok && install.IsGitRepo(p) {
			repos = append(repos, name)
			seen[name] = true
			added = true
		}
	}
	if added {
		slices.Sort(repos)
	}
	return repos, nil
}

// filterOutRepos removes any skill path that matches a repository in repos so a
// followed checkout with a root SKILL.md and metadata is handled once as a repo.
func filterOutRepos(skills, repos []string) []string {
	if len(repos) == 0 || len(skills) == 0 {
		return skills
	}
	repoSet := make(map[string]bool, len(repos))
	for _, r := range repos {
		repoSet[filepath.ToSlash(r)] = true
	}
	filtered := make([]string, 0, len(skills))
	for _, s := range skills {
		if !repoSet[filepath.ToSlash(s)] {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

func printSkippedSourceLinkWarnings(walk sourcewalk.Options, jsonOutput bool) {
	printWarningLines(ssync.SourceLinkWarnings(walk, false), jsonOutput)
}

func printWarningLines(warnings []string, jsonOutput bool) {
	for _, warning := range warnings {
		if jsonOutput {
			fmt.Fprintf(os.Stderr, "! %s\n", warning)
		} else {
			ui.Warning("%s", warning)
		}
	}
}
