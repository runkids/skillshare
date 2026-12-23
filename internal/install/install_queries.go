package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

func getUpdatableSkillsImpl(sourceDir string) ([]string, error) {
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return nil, err
	}

	return store.UpdatableSkills(sourceDir), nil
}

// UpdatableSkills returns the skill paths eligible for individual updates.
func (store *MetadataStore) UpdatableSkills(sourceDir string) []string {
	var skills []string
	for _, name := range store.List() {
		entry := store.Get(name)
		if entry == nil || entry.Source == "" {
			continue
		}
		// Skip tracked repos and unpacked plugin bundles (they are handled separately),
		// including an entry the old dashboard update rewrote as a regular install (#473).
		rel := KeyToRelPath(name, entry)
		if entry.Tracked || entry.Bundle != "" || IsTrackedCheckout(filepath.Join(sourceDir, rel)) {
			continue
		}
		skills = append(skills, rel)
	}
	return skills
}

// BundleSkillError refuses a per-skill update on a skill that an unpacked plugin
// bundle owns: the bundle is the unit that is updated. Returns nil when entry is
// nil or not bundle-owned.
func BundleSkillError(name string, entry *MetadataEntry) error {
	return bundleSkillError("update", name, entry)
}

// BundleSkillCheckError is BundleSkillError for check, which points at plugin check.
func BundleSkillCheckError(name string, entry *MetadataEntry) error {
	return bundleSkillError("check", name, entry)
}

func bundleSkillError(verb, name string, entry *MetadataEntry) error {
	if entry == nil || entry.Bundle == "" {
		return nil
	}
	return fmt.Errorf("skill %q comes from unpacked plugin %q; %s it with: skillshare plugin %s %s",
		name, entry.Bundle, verb, verb, entry.Bundle)
}

// BundleSkillMoveError refuses moving a skill that an unpacked plugin bundle owns.
// Returns nil when entry is nil or not bundle-owned.
func BundleSkillMoveError(name string, entry *MetadataEntry) error {
	if entry == nil || entry.Bundle == "" {
		return nil
	}
	return fmt.Errorf("skill %q comes from unpacked plugin bundle %q and cannot be moved; unpack the bundle elsewhere with: skillshare plugin unpack <source> --into <folder>",
		name, entry.Bundle)
}

// TrackedRepoMeta describes a tracked repository declared in metadata.
type TrackedRepoMeta struct {
	Name   string
	Source string
	Branch string
}

// getMissingTrackedReposImpl returns tracked repositories declared in .metadata.json
// whose clone directories are absent or no longer contain a git checkout.
func getMissingTrackedReposImpl(sourceDir string, walks ...sourcewalk.Options) ([]TrackedRepoMeta, error) {
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return nil, err
	}

	existingRepos, err := GetTrackedRepos(sourceDir, walks...)
	if err != nil {
		return nil, err
	}
	existing := make(map[string]bool, len(existingRepos))
	for _, repo := range existingRepos {
		existing[repo] = true
	}

	var missing []TrackedRepoMeta
	for _, key := range store.List() {
		entry := store.Get(key)
		if entry == nil || !entry.Tracked {
			continue
		}

		relPath := filepath.ToSlash(KeyToRelPath(key, entry))
		if !strings.HasPrefix(filepath.Base(relPath), "_") {
			continue
		}
		if existing[relPath] {
			continue
		}

		missing = append(missing, TrackedRepoMeta{
			Name:   relPath,
			Source: entry.Source,
			Branch: entry.Branch,
		})
	}
	return missing, nil
}

// splitTrackedRelPath splits a tracked repo's relative path into its parent
// group directory and base name (the base retains its leading "_").
func splitTrackedRelPath(relPath string) (group, name string) {
	relPath = strings.Trim(relPath, "/")
	if idx := strings.LastIndex(relPath, "/"); idx >= 0 {
		return relPath[:idx], relPath[idx+1:]
	}
	return "", relPath
}

// FindRepoInstalls scans sourceDir for skills whose meta repo_url matches
// cloneURL. Returns relative paths (e.g. "feature-radar/feature-radar-archive").
// Tracked repos (_-prefixed) are skipped.
func FindRepoInstalls(sourceDir, cloneURL string) []string {
	if cloneURL == "" {
		return nil
	}

	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return nil
	}

	var matches []string
	for _, name := range store.List() {
		entry := store.Get(name)
		if entry == nil || entry.Tracked {
			continue
		}
		if repoURLsMatch(entry.RepoURL, cloneURL) {
			matches = append(matches, KeyToRelPath(name, entry))
		}
	}
	return matches
}

// CheckCrossPathDuplicate checks if a repo is already installed at a different
// location in sourceDir. Returns a user-facing error when duplicates are found
// outside targetPrefix, or nil if safe to proceed.
// Callers should skip this check when force is true or cloneURL is empty.
func CheckCrossPathDuplicate(sourceDir, cloneURL, targetPrefix string) error {
	existing := FindRepoInstalls(sourceDir, cloneURL)
	if len(existing) == 0 {
		return nil
	}
	var elsewhere []string
	for _, rel := range existing {
		sameLocation := false
		if targetPrefix == "" {
			sameLocation = !strings.Contains(rel, "/")
		} else {
			sameLocation = rel == targetPrefix || strings.HasPrefix(rel, targetPrefix+"/")
		}
		if !sameLocation {
			elsewhere = append(elsewhere, rel)
		}
	}
	if len(elsewhere) == 0 {
		return nil
	}
	loc := elsewhere[0]
	if len(elsewhere) > 1 {
		loc = fmt.Sprintf("%s (and %d more)", loc, len(elsewhere)-1)
	}
	return fmt.Errorf(
		"this repo is already installed at skills/%s\n"+
			"Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates",
		loc)
}

// getTrackedReposImpl returns tracked repositories from the source directory.
// It walks subdirectories recursively so repos nested in organizational
// directories (e.g. category/_team-repo/) are found.

func getTrackedReposImpl(sourceDir string, walk sourcewalk.Options, strict bool) ([]string, error) {
	var repos []string

	walkRoot := utils.ResolveSymlink(sourceDir)
	err := sourcewalk.Walk(walkRoot, walk, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if strict && !os.IsNotExist(err) {
				return err
			}
			return nil
		}
		if path == walkRoot {
			return nil
		}
		// Skip .git directories
		if info.IsDir() && info.Name() == ".git" || sourcewalk.SkipStagingDir(walkRoot, path, info) {
			return filepath.SkipDir
		}
		// Look for _-prefixed directories that are git repos
		if info.IsDir() && IsTrackedCheckout(path) {
			relPath, relErr := filepath.Rel(walkRoot, path)
			if relErr == nil {
				repos = append(repos, filepath.ToSlash(relPath))
			}
			return filepath.SkipDir // Don't recurse into tracked repos
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return repos, nil
}
