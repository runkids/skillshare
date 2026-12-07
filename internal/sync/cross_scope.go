package sync

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

// ScopedTargets is one scope's skills and the targets that sync them. Root is
// the project folder, which a tool's project scan paths are relative to.
type ScopedTargets struct {
	Skills      []DiscoveredSkill
	Targets     map[string]config.TargetConfig
	DefaultMode string
	Root        string
}

// CrossScopeName is a project skill that a tool sees under the same name as a
// different global skill, because the tool reads both folders.
type CrossScopeName struct {
	Tool          string `json:"tool"`
	Name          string `json:"name"`
	ProjectTarget string `json:"project_target"`
	ProjectSkill  string `json:"project_skill"`
	GlobalTarget  string `json:"global_target"`
	GlobalSkill   string `json:"global_skill"`
}

// Warning renders the shared name as one line of CLI output.
func (c CrossScopeName) Warning() string {
	return fmt.Sprintf("%s: project skill %s and global skill %s (%s) share the name %s; %s reads both folders and may load only one of them",
		c.ProjectTarget, c.ProjectSkill, c.GlobalSkill, c.GlobalTarget, c.Name, c.Tool)
}

type scopedSkill struct {
	target string
	skill  ResolvedTargetSkill
}

// CrossScopeNames returns the project skills that share a name with a
// different global skill, where one tool reads both: a project folder among
// its project scan paths and a global folder among its global ones. Only the
// tools a target in either scope is for are checked. A skill synced to both scopes, or an
// identical copy, is not reported. Symlink-mode targets are skipped, as in
// SharedNames.
func CrossScopeNames(global, project ScopedTargets) []CrossScopeName {
	globalByPath, globalTools := skillsByPath(global, "")
	projectByPath, projectTools := skillsByPath(project, project.Root)
	if len(globalByPath) == 0 || len(projectByPath) == 0 {
		return nil
	}

	names := map[string]string{} // SourcePath -> name:, for flat naming
	// keys are the names a tool sees a synced skill under: its entry name and
	// the name: of the copy.
	keys := func(s ResolvedTargetSkill) []string {
		name := cmp.Or(s.CopyName(), s.SkillName)
		if name == "" {
			var ok bool
			if name, ok = names[s.Skill.SourcePath]; !ok {
				name, _ = utils.ParseSkillName(s.Skill.SourcePath)
				names[s.Skill.SourcePath] = name
			}
		}
		if name == "" || name == s.TargetName {
			return []string{s.TargetName}
		}
		return []string{s.TargetName, name}
	}
	sums := map[string]string{} // SourcePath -> checksum
	same := func(a, b string) bool {
		for _, p := range []string{a, b} {
			if _, ok := sums[p]; !ok {
				sums[p], _ = DirChecksum(p)
			}
		}
		return sums[a] != "" && sums[a] == sums[b]
	}

	seen := map[CrossScopeName]bool{}
	var out []CrossScopeName
	maps.Copy(globalTools, projectTools)
	for _, r := range readers(globalTools, PerSkillTargets(global.Targets, global.DefaultMode)) {
		byKey := map[string][]scopedSkill{}
		visible := map[string]bool{} // SourcePath of every global skill the tool sees
		for _, g := range scanned(globalByPath, r.global, "") {
			visible[g.skill.Skill.SourcePath] = true
			for _, k := range keys(g.skill) {
				byKey[k] = append(byKey[k], g)
			}
		}
		for _, p := range scanned(projectByPath, r.project, project.Root) {
			// The same skill in both scopes: any name it shares with another
			// global skill is a clash within the global folder already.
			if visible[p.skill.Skill.SourcePath] {
				continue
			}
		match:
			for _, k := range keys(p.skill) {
				for _, g := range byKey[k] {
					if same(g.skill.Skill.SourcePath, p.skill.Skill.SourcePath) {
						continue
					}
					c := CrossScopeName{Tool: r.name, Name: k, ProjectTarget: p.target, ProjectSkill: p.skill.Skill.RelPath, GlobalTarget: g.target, GlobalSkill: g.skill.Skill.RelPath}
					if !seen[c] {
						seen[c] = true
						out = append(out, c)
					}
					break match
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b CrossScopeName) int {
		return cmp.Or(cmp.Compare(a.ProjectTarget, b.ProjectTarget), cmp.Compare(a.Tool, b.Tool), cmp.Compare(a.ProjectSkill, b.ProjectSkill), cmp.Compare(a.GlobalSkill, b.GlobalSkill))
	})
	return out
}

// resolvedSkills returns the skills a target with skills on syncs, or none
// when its filters cannot be applied.
func resolvedSkills(name string, t config.TargetConfig, skills []DiscoveredSkill) []scopedSkill {
	sc := t.SkillsConfig()
	if sc.Path == "" || !sc.IsEnabled() {
		return nil
	}
	res, err := ResolveTargetSkillsForTarget(name, sc, skills)
	if err != nil {
		return nil
	}
	out := make([]scopedSkill, 0, len(res.Skills))
	for _, s := range res.Skills {
		out = append(out, scopedSkill{target: name, skill: s})
	}
	return out
}

// skillsByPath resolves each per-skill target's skills by the absolute folder
// it writes, relative paths against root, and returns the tools the targets
// are for: each target's agent, or every tool sharing a project folder. An
// account target is not a tool here; readers adds it under its own name.
func skillsByPath(scope ScopedTargets, root string) (map[string][]scopedSkill, map[string]bool) {
	byPath := map[string][]scopedSkill{}
	tools := map[string]bool{}
	targets := PerSkillTargets(scope.Targets, scope.DefaultMode)
	for _, name := range slices.Sorted(maps.Keys(targets)) {
		t := targets[name]
		sc := t.SkillsConfig()
		var ids []string
		if sc.Agent == "" {
			ids = append(ids, name)
		}
		for _, shared := range sc.SharedTargets {
			ids = append(ids, shared.Name)
		}
		for _, id := range ids {
			if tool := config.CanonicalTargetName(id); tool != "" {
				tools[tool] = true
			}
		}
		path := absPath(sc.Path, root)
		byPath[path] = append(byPath[path], resolvedSkills(name, t, scope.Skills)...)
	}
	return byPath, tools
}

// reader is a tool, or an account target of one, and the folders it reads in
// each scope.
type reader struct {
	name            string
	global, project []string
}

// readers returns each tool with its scan paths, then each global account
// target that is not in symlink mode: it reads its Agent's folders, with the ones in the Agent's config
// directory moved into its own, and the same project files as its Agent.
func readers(tools map[string]bool, global map[string]config.TargetConfig) []reader {
	var out []reader
	for _, tool := range slices.Sorted(maps.Keys(tools)) {
		out = append(out, reader{tool, config.RuntimeScanPaths(tool, false), config.RuntimeScanPaths(tool, true)})
	}
	for _, name := range slices.Sorted(maps.Keys(global)) {
		if tc := global[name]; tc.Agent != "" {
			// Project scan paths are kept under the Agent's own name, not an alias such as oh-my-pi.
			agent := cmp.Or(config.CanonicalTargetName(tc.Agent), tc.Agent)
			out = append(out, reader{name, config.TargetScanPaths(name, tc, false), config.RuntimeScanPaths(agent, true)})
		}
	}
	return out
}

// scanned returns the skills in the folders paths names in one scope.
func scanned(byPath map[string][]scopedSkill, paths []string, root string) []scopedSkill {
	var out []scopedSkill
	for _, p := range paths {
		out = append(out, byPath[absPath(p, root)]...)
	}
	return out
}

func absPath(path, root string) string {
	path = config.ExpandPath(path)
	if root != "" && !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return filepath.Clean(path)
}
