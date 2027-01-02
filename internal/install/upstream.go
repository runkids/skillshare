package install

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/skillignore"
)

// SourceBaseline is the set of skills a repository held the last time the user
// installed or updated from it. A skill that is in the repository now, is not
// installed, and is not in the baseline was added upstream since: it is new.
type SourceBaseline struct {
	RepoURL string `json:"repo_url"`
	Branch  string `json:"branch,omitempty"`
	// Skills are repository-relative folders with a SKILL.md, sorted; "."
	// is a SKILL.md at the repository root.
	Skills []string `json:"skills"`
}

// NewUpstreamSkill is a skill added to a source repository since the user
// last installed or updated from it, and not installed.
type NewUpstreamSkill struct {
	RepoURL string
	Branch  string
	// Path is the skill folder in the repository, "." for the root.
	Path string
}

// UpstreamSkillSource is the source that installs the skill at path of the
// repository at repoURL, in the form its source type takes for a subdirectory.
func UpstreamSkillSource(source *Source, path string) string {
	return buildDiscoverySkillSource(source, path)
}

// Baseline returns the baseline recorded for repoURL and branch, or nil when
// the source has none (it was installed before baselines existed).
func (s *MetadataStore) Baseline(repoURL, branch string) *SourceBaseline {
	if s == nil {
		return nil
	}
	for _, b := range s.Baselines {
		if b.Branch == branch && repoURLsMatch(b.RepoURL, repoURL) {
			return b
		}
	}
	return nil
}

// SetBaseline records skills as what the repository holds now and reports
// whether that changed the store, so an unchanged source leaves the file alone.
func (s *MetadataStore) SetBaseline(repoURL, branch string, skills []string) bool {
	skills = slices.Clone(skills)
	sort.Strings(skills)
	skills = slices.Compact(skills)
	if skills == nil {
		skills = []string{}
	}
	if b := s.Baseline(repoURL, branch); b != nil {
		if slices.Equal(b.Skills, skills) {
			return false
		}
		b.Skills = skills
		return true
	}
	s.Baselines = append(s.Baselines, &SourceBaseline{RepoURL: repoURL, Branch: branch, Skills: skills})
	return true
}

// addBaseline copies b into s unless s has a baseline for that source.
func (s *MetadataStore) addBaseline(b *SourceBaseline) {
	if s.Baseline(b.RepoURL, b.Branch) == nil {
		s.SetBaseline(b.RepoURL, b.Branch, b.Skills)
	}
}

// installedFrom returns the repository paths of the skills installed from
// repoURL and branch. Tracked repositories are not part of it.
func (s *MetadataStore) installedFrom(repoURL, branch string) map[string]bool {
	installed := map[string]bool{}
	for _, e := range s.Entries {
		if e == nil || e.Tracked || e.EffectiveKind() != "skill" || e.Branch != branch || !repoURLsMatch(e.RepoURL, repoURL) {
			continue
		}
		p := strings.Trim(e.Subdir, "/")
		if p == "" {
			p = "."
		}
		installed[p] = true
	}
	return installed
}

// InstalledGroups returns the groups of the skills installed from repoURL and
// branch, so a skill added upstream can be installed beside them.
func (s *MetadataStore) InstalledGroups(repoURL, branch string) []string {
	var groups []string
	for _, e := range s.Entries {
		if e == nil || e.Tracked || e.EffectiveKind() != "skill" || e.Branch != branch || !repoURLsMatch(e.RepoURL, repoURL) {
			continue
		}
		if !slices.Contains(groups, e.Group) {
			groups = append(groups, e.Group)
		}
	}
	sort.Strings(groups)
	return groups
}

// NewUpstreamPaths returns the skills of current that are new: not installed
// and not in the baseline. A source without a baseline has none; a baseline is
// recorded by the next install or update from it.
func (s *MetadataStore) NewUpstreamPaths(repoURL, branch string, current []string) []string {
	baseline := s.Baseline(repoURL, branch)
	if baseline == nil {
		return nil
	}
	installed := s.installedFrom(repoURL, branch)
	var fresh []string
	for _, p := range current {
		if !installed[p] && !slices.Contains(baseline.Skills, p) {
			fresh = append(fresh, p)
		}
	}
	sort.Strings(fresh)
	return fresh
}

// RecordUpstream makes current the baseline of repoURL and branch in the
// store at sourceDir. It returns the skills that were new before it moved the
// baseline, so a caller can report what the move absorbed.
func RecordUpstream(sourceDir, repoURL, branch string, current []string) ([]NewUpstreamSkill, error) {
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		return nil, err
	}
	var fresh []NewUpstreamSkill
	for _, p := range store.NewUpstreamPaths(repoURL, branch, current) {
		fresh = append(fresh, NewUpstreamSkill{RepoURL: repoURL, Branch: branch, Path: p})
	}
	changed := store.SetBaseline(repoURL, branch, current)
	if store.dropReplacedBaselines(repoURL) || changed {
		if err := store.Save(sourceDir); err != nil {
			return fresh, err
		}
	}
	return fresh, nil
}

// dropReplacedBaselines drops the baselines of the same repository under another
// URL that no installed skill belongs to. One may hold a login that the user
// replaced by installing again from repoURL.
func (s *MetadataStore) dropReplacedBaselines(repoURL string) bool {
	had := len(s.Baselines)
	s.Baselines = slices.DeleteFunc(s.Baselines, func(b *SourceBaseline) bool {
		return sameCloneURL(b.RepoURL, repoURL) && !repoURLsMatch(b.RepoURL, repoURL) &&
			len(s.installedFrom(b.RepoURL, b.Branch)) == 0
	})
	return len(s.Baselines) != had
}

// pruneBaselines drops the baselines no installed skill belongs to, so a
// source installed again later does not inherit an old one.
func (s *MetadataStore) pruneBaselines() {
	s.Baselines = slices.DeleteFunc(s.Baselines, func(b *SourceBaseline) bool {
		for _, e := range s.Entries {
			if e != nil && !e.Tracked && e.Branch == b.Branch && repoURLsMatch(e.RepoURL, b.RepoURL) {
				return false
			}
		}
		return true
	})
	if len(s.Baselines) == 0 {
		s.Baselines = nil
	}
}

// skillIgnoreFiles names the files that hide skills from discovery, in the
// order discovery reads them.
var skillIgnoreFiles = []string{".skillignore", ".skillignore.local"}

// skillDependencyPath applies the checkout's node_modules rule to slash
// paths in a Git tree or a local file manifest. The root is ".".
func skillDependencyPath(dir string, hasSkill func(string) bool) bool {
	if !strings.Contains(dir, "node_modules") {
		return false
	}
	inModules := false
	for dir != "." {
		inModules = inModules || path.Base(dir) == "node_modules"
		dir = path.Dir(dir)
		if inModules && hasSkill(dir) {
			return true
		}
	}
	return false
}

// SkillPathsInTree lists the skill folders of a repository from the output of
// `git ls-tree -r -t -z`, by the rule skill discovery applies to a checkout
// without following links: a folder with a SKILL.md, except under .git or a
// target dot-dir or in a skill's node_modules; the root counts; with none found, the skills under
// .agents/skills; then what .skillignore hides is dropped. check applies it to
// a repository it has not downloaded, and install records it as the baseline,
// so both sides agree on what the repository holds.
//
// The .skillignore files are blobs: when the tree has them, readIgnore gets
// their object ids by file name and returns their text by file name.
func SkillPathsInTree(lsTree []byte, readIgnore func(oids map[string]string) (map[string]string, error)) ([]string, error) {
	var dirs []string
	ignoreOids := map[string]string{}
	for _, e := range parseLsTreeEntries(lsTree) {
		if e.kind == "tree" {
			continue
		}
		if path.Base(e.path) == "SKILL.md" {
			dirs = append(dirs, path.Dir(e.path))
		}
		if slices.Contains(skillIgnoreFiles, e.path) {
			ignoreOids[e.path] = e.oid
		}
	}

	// Match the checkout walk before .skillignore or the .agents fallback.
	skills := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		skills[dir] = true
	}
	dirs = slices.DeleteFunc(dirs, func(dir string) bool {
		return skillDependencyPath(dir, func(parent string) bool { return skills[parent] })
	})

	found := slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool { return skippedDir(dir) })
	if len(found) == 0 && TargetDotDirs[".agents"] {
		const fallback = ".agents/skills"
		for _, dir := range dirs {
			if dir == fallback {
				found = append(found, dir)
			} else if rest, ok := strings.CutPrefix(dir, fallback+"/"); ok && !skippedDir(rest) {
				found = append(found, dir)
			}
		}
	}

	if len(found) > 0 && len(ignoreOids) > 0 && readIgnore != nil {
		texts, err := readIgnore(ignoreOids)
		if err != nil {
			return nil, err
		}
		var lines []string
		for _, name := range skillIgnoreFiles {
			if text, ok := texts[name]; ok {
				lines = append(lines, strings.Split(text, "\n")...)
			}
		}
		if len(lines) > 0 {
			if matcher := skillignore.Compile(lines); matcher.HasRules() {
				found = slices.DeleteFunc(found, func(dir string) bool { return matcher.Match(dir, true) })
			}
		}
	}

	sort.Strings(found)
	return slices.Compact(found), nil
}

// skippedDir reports whether discovery never walks into dir: a folder at or
// under .git or a target dot-dir. The root is never skipped.
func skippedDir(dir string) bool {
	if dir == "." {
		return false
	}
	for part := range strings.SplitSeq(dir, "/") {
		if part == ".git" || TargetDotDirs[part] {
			return true
		}
	}
	return false
}

// skillPathsInClone is SkillPathsInTree for the repository checked out at
// repoPath, which may be a partial clone: it lists every folder of HEAD, not
// only the ones checked out.
func skillPathsInClone(repoPath string, extraEnv []string) ([]string, error) {
	out, err := gitBytesOutput(repoPath, extraEnv, "ls-tree", "-r", "-t", "-z", "HEAD")
	if err != nil {
		return nil, err
	}
	return SkillPathsInTree(out, func(oids map[string]string) (map[string]string, error) {
		return LinkTexts(repoPath, oids, extraEnv)
	})
}

// recordUpstreamListing makes a listing taken during an install the baseline
// of its source, and returns the skills that were new before.
func recordUpstreamListing(sourceDir string, l *upstreamListing) []NewUpstreamSkill {
	if sourceDir == "" || l == nil || l.source == nil || l.source.CloneURL == "" {
		return nil
	}
	fresh, _ := RecordUpstream(sourceDir, l.source.CloneURL, l.source.Branch, l.paths)
	return fresh
}

// listUpstream lists the skills of the repository cloned at cloneRoot for a
// later recordUpstreamListing; nil when the clone has no git history.
func listUpstream(source *Source, cloneRoot string) *upstreamListing {
	if source == nil || !source.IsGit() || source.CloneURL == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(cloneRoot, ".git")); err != nil {
		return nil
	}
	paths, err := skillPathsInClone(cloneRoot, source.authEnv())
	if err != nil {
		return nil
	}
	return &upstreamListing{source: source, paths: paths}
}

// upstreamPaths is the skill list of the repository a discovery cloned, listed
// once per discovery; nil when it cannot be listed.
func (d *DiscoveryResult) upstreamPaths() ([]string, bool) {
	if !d.upstreamDone {
		d.upstreamDone = true
		if d.Source != nil && d.Source.IsGit() && d.Source.CloneURL != "" {
			cloneRoot := discoverySourceRoot(d)
			if _, err := os.Stat(filepath.Join(cloneRoot, ".git")); err == nil {
				if idx := d.gitTreeIndex(); idx != nil {
					if paths, err := SkillPathsInTree(idx.raw, func(oids map[string]string) (map[string]string, error) {
						return LinkTexts(cloneRoot, oids, d.Source.authEnv())
					}); err == nil {
						d.upstream = paths
						if d.upstream == nil {
							d.upstream = []string{}
						}
					}
				}
			}
		}
	}
	return d.upstream, d.upstream != nil
}
