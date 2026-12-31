package install

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

var errNotFetched = errors.New("the files of this repository were listed, not downloaded")

// ListFromGit is DiscoverFromGit without the download of the whole repository:
// it fetches the folder tree and only the files discovery reads, so a large
// repository lists in about a second. Pass the result through FetchSelected
// before installing from it. When a repository or its server does not allow
// that, it is cloned whole, as DiscoverFromGit does. A source that names a
// folder goes to DiscoverFromGitSubdir, which downloads that folder.
func ListFromGit(source *Source) (*DiscoveryResult, error) {
	if !isGitInstalled() {
		return nil, fmt.Errorf("git is not installed or not in PATH")
	}
	if err := resolveWebRef(source); err != nil {
		return nil, err
	}
	if source.HasSubdir() {
		return DiscoverFromGitSubdir(source)
	}
	if discovery := listFromTree(source); discovery != nil {
		return discovery, nil
	}
	return DiscoverFromGit(source)
}

// listFromTree returns nil when the repository needs a whole clone.
func listFromTree(source *Source) *DiscoveryResult {
	tempDir, err := os.MkdirTemp("", "skillshare-discover-*")
	if err != nil {
		return nil
	}
	repoPath, env := filepath.Join(tempDir, "repo"), source.authEnv()
	discovery, err := func() (*DiscoveryResult, error) {
		if err := cloneTrees(source.CloneURL, repoPath, source.ref(), env, nil); err != nil {
			return nil, err
		}
		entries, err := gitLsTree(repoPath, env)
		if err != nil {
			return nil, err
		}
		patterns, ok := listingPatterns(entries)
		if ok {
			if err := checkoutPatterns(repoPath, patterns, env); err != nil {
				return nil, err
			}
			discovery, err := scanClone(source, tempDir)
			// Without skills, discovery looks for agents in every .md file.
			if err == nil && discovery.HasSkills() {
				discovery.listing = true
				return discovery, nil
			}
		}
		if err := checkoutPatterns(repoPath, wholeRepo, env); err != nil {
			return nil, err
		}
		return scanClone(source, tempDir)
	}()
	if err != nil {
		cleanupTempRepo(tempDir)
		return nil
	}
	source.recordCommit(repoPath)
	return discovery
}

// listingPatterns selects what scanClone reads of a repository with skills:
// every SKILL.md, the ignore files, the agent files, and every link, since a
// link to a folder can lead to more skills. It reports false when those files
// are not enough to tell.
func listingPatterns(entries []gitTreeEntry) ([]string, bool) {
	patterns := []string{"SKILL.md"}
	skills := false
	for _, e := range entries {
		name := path.Base(e.path)
		// A file system that ignores case finds these names in any spelling.
		skill, ignore := strings.EqualFold(name, "SKILL.md"), slices.Contains(skillIgnoreFiles, e.path)
		dir, _, nested := strings.Cut(e.path, "/")
		agent := nested && strings.EqualFold(dir, "agents") && strings.EqualFold(path.Ext(name), ".md")
		link := e.mode == "120000"
		if link && (skill || ignore) {
			return nil, false // its text is in a file that may not be here
		}
		skills = skills || skill
		if name == "SKILL.md" || !(skill || ignore || agent || link) {
			continue
		}
		pattern, ok := exactPattern(e.path)
		if !ok {
			return nil, false
		}
		patterns = append(patterns, pattern)
	}
	return patterns, skills
}

// FetchSelected returns discovery with every file of the skills and agents at
// paths in its clone, ready to install. It downloads them only for a clone
// ListFromGit made, and leaves discovery itself as it was, so another
// selection can be fetched from it later.
func FetchSelected(discovery *DiscoveryResult, paths []string) (*DiscoveryResult, error) {
	if !discovery.listing {
		return discovery, nil
	}
	repoPath, env := discoverySourceRoot(discovery), discovery.Source.authEnv()
	discovery.gitTreeIndex() // built once, for the copy as well
	fetched := *discovery
	fetched.listing = false
	if patterns, selected, ok := selectedPatterns(discovery, paths); ok {
		if err := checkoutPatterns(repoPath, patterns, env); err != nil {
			return nil, err
		}
		if selectionFetched(repoPath, selected, discovery.gitTreeIndex(), env) {
			return &fetched, nil
		}
	}
	if err := checkoutPatterns(repoPath, wholeRepo, env); err != nil {
		return nil, err
	}
	return &fetched, nil
}

// selectedPatterns selects the files of the skills and agents at paths, and
// returns where in the tree they are once links on the way are followed. It
// reports false when one needs the whole repository, as a lone root skill does.
func selectedPatterns(discovery *DiscoveryResult, paths []string) (patterns []string, selected map[string]bool, ok bool) {
	idx := discovery.gitTreeIndex()
	if idx == nil {
		return nil, nil, false
	}
	selected = map[string]bool{}
	for _, p := range paths {
		p = path.Clean(filepath.ToSlash(p))
		if p == "." && descendantSkillPaths(discovery, SkillInfo{Path: "."}) != nil {
			p = "SKILL.md" // all that copyDiscoveredSkill takes of it
		}
		p, ok := ResolveTreeLinks(p, idx.linkLookup)
		_, isFile := idx.blobs[p]
		_, isDir := idx.trees[p]
		if !ok || !isFile && !isDir {
			return nil, nil, false
		}
		selected[p] = true
	}
	// The links stay, since a path may lead through them, and so does every
	// SKILL.md, since a root skill's record depends on the names of the others.
	patterns = []string{"SKILL.md"}
	for _, p := range slices.Concat(slices.Collect(maps.Keys(selected)), slices.Collect(maps.Keys(idx.links))) {
		pattern, ok := exactPattern(p)
		if !ok {
			return nil, nil, false
		}
		patterns = append(patterns, pattern)
	}
	return patterns, selected, len(selected) > 0
}

// selectionFetched reports whether every file at or under the selected paths
// is in the checkout, along with what their links lead to.
func selectionFetched(repoPath string, selected map[string]bool, idx *repoTreeIndex, extraEnv []string) bool {
	for _, e := range parseLsTreeEntries(idx.raw) {
		if e.kind != "blob" {
			continue
		}
		for p := e.path; p != "."; p = path.Dir(p) {
			if !selected[p] {
				continue
			}
			if _, err := os.Lstat(filepath.Join(repoPath, filepath.FromSlash(e.path))); err != nil {
				return false
			}
			break
		}
	}
	for p := range selected {
		if idx.hasSymlink[p] && sparseLinksFetched(repoPath, p, extraEnv) != nil {
			return false
		}
	}
	return true
}

var wholeRepo = []string{"/*"}

// exactPattern is the sparse-checkout pattern for one file or folder. A path
// with a line break has none.
func exactPattern(p string) (string, bool) {
	if strings.ContainsAny(p, "\r\n") {
		return "", false
	}
	return "/" + strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`, ` `, `\ `).Replace(p), true
}

// checkoutPatterns makes the working tree of a cloneTrees clone hold the files
// patterns select and no others, and downloads the missing ones together.
// checkoutFolders cannot do this: git sparse-checkout takes only folders by
// default, and that default depends on the git version.
func checkoutPatterns(repoPath string, patterns, extraEnv []string) error {
	info := filepath.Join(repoPath, ".git", "info")
	if err := os.MkdirAll(info, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(info, "sparse-checkout"), []byte(strings.Join(patterns, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return runGitCommandEnv([]string{"-c", "core.sparseCheckout=true", "-c", "core.sparseCheckoutCone=false", "read-tree", "-mu", "HEAD"}, repoPath, extraEnv)
}
