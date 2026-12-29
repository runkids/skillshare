package config

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// ProjectTargetSep joins a project name and a tool into a target name. User-defined
// target names cannot contain it, so a project target never shadows one.
const ProjectTargetSep = "@"

// ManagedProject is a project folder the global config syncs skills and agents into,
// using each tool's project paths from targets.yaml. The folder needs no .skillshare/.
// Its MCP servers live under mcp.projects, keyed by the same root.
type ManagedProject struct {
	// Name labels the project's targets. Defaults to the folder's base name.
	Name    string   `yaml:"name,omitempty"`
	Targets []string `yaml:"targets,omitempty"`
	// Skills and Agents turn that resource on when present; an empty value syncs all.
	Skills *ResourceTargetConfig `yaml:"skills,omitempty"`
	Agents *ResourceTargetConfig `yaml:"agents,omitempty"`
	// GitExclude lists what sync delivers into the folder in its Git
	// info/exclude. nil takes projects_git_exclude.
	GitExclude *bool `yaml:"git_exclude,omitempty"`
	// Extras sync into the folder like top-level extras. source defaults to
	// projects/<name> under the extras source and a relative one resolves
	// against it; targets default to the folder, and a relative path resolves
	// against it.
	Extras []ExtraConfig `yaml:"extras,omitempty"`
}

// ProjectGitExclude reports whether sync keeps the project declared under root
// out of its checkout's git status.
func (c *Config) ProjectGitExclude(root string) bool {
	if p, ok := c.Projects[root]; ok && p.GitExclude != nil {
		return *p.GitExclude
	}
	return c.ProjectsGitExclude
}

// EffectiveExtras returns the extras sync works on: the top-level ones, then
// those of each existing project folder, named <project>@<extra>, with their
// source and target paths absolute. Commands that edit extras use c.Extras.
func (c *Config) EffectiveExtras() []ExtraConfig {
	return append(slices.Clone(c.Extras), c.projectExtras...)
}

// ProjectExtras returns the extras of project p, declared under root, as
// EffectiveExtras lists them, whether or not its folder exists.
func (c *Config) ProjectExtras(root string, p ManagedProject) ([]ExtraConfig, error) {
	return c.resolveProjectExtras(root, expandPath(root), p.ProjectName(root), p.Extras)
}

// DefaultProjectExtraSource returns the folder relative to the extras source.
func DefaultProjectExtraSource(name string) string {
	return filepath.ToSlash(filepath.Join("projects", name))
}

// resolveProjectExtras checks the extras of the project named name, whose
// folder is abs, and returns them ready to sync.
func (c *Config) resolveProjectExtras(root, abs, name string, extras []ExtraConfig) ([]ExtraConfig, error) {
	var out []ExtraConfig
	for i, extra := range extras {
		if err := ValidateExtraName(extra.Name); err != nil {
			return nil, fmt.Errorf("projects: %s: extras: %w", root, err)
		}
		if err := ValidateExtraNameUnique(extra.Name, extras[:i]); err != nil {
			return nil, fmt.Errorf("projects: %s: extras: %w", root, err)
		}
		if err := ValidateExtraConfig(extra); err != nil {
			return nil, fmt.Errorf("projects: %s: extras: %w", root, err)
		}
		resolved := extra
		resolved.Name = ProjectTargetName(name, extra.Name)
		switch source := expandPath(extra.Source); {
		case source == "":
			resolved.Source = filepath.Join(c.EffectiveExtrasSource(), DefaultProjectExtraSource(name))
		case filepath.IsAbs(source):
			resolved.Source = source
		default:
			resolved.Source = filepath.Join(c.EffectiveExtrasSource(), source)
		}
		resolved.Targets = nil
		if len(extra.Targets) == 0 {
			resolved.Targets = []ExtraTargetConfig{{Path: abs}}
		}
		for _, target := range extra.Targets {
			path := expandPath(target.Path)
			if !filepath.IsAbs(path) {
				if !filepath.IsLocal(path) && filepath.Clean(path) != "." {
					return nil, fmt.Errorf("projects: %s: extra %q target %s must stay inside the project folder", root, extra.Name, target.Path)
				}
				path = filepath.Join(abs, path)
			}
			// A directory extra in symlink mode replaces its target with a
			// link, which here would be the project folder itself.
			if extra.File == "" && target.Mode == "symlink" && filepath.Clean(path) == filepath.Clean(abs) {
				return nil, fmt.Errorf("projects: %s: directory extra %q cannot use symlink mode on the project folder", root, extra.Name)
			}
			target.Path = path
			target.Include = slices.Clone(target.Include)
			target.Exclude = slices.Clone(target.Exclude)
			resolved.Targets = append(resolved.Targets, target)
		}
		out = append(out, resolved)
	}
	return out, nil
}

// ProjectTargetName returns the target name of one tool in a project.
func ProjectTargetName(project, tool string) string {
	return project + ProjectTargetSep + tool
}

// SplitProjectTarget splits a project target name. ok is false for an ordinary target.
func SplitProjectTarget(name string) (project, tool string, ok bool) {
	i := strings.LastIndex(name, ProjectTargetSep)
	if i < 0 {
		return "", name, false
	}
	return name[:i], name[i+1:], true
}

// ProjectRoot is the folder a project target writes into, or "" for an ordinary target.
func (tc TargetConfig) ProjectRoot() string { return tc.projectRoot }

// ProjectName returns the effective name of the project declared under root.
func (p ManagedProject) ProjectName(root string) string {
	if p.Name != "" {
		return p.Name
	}
	return filepath.Base(expandPath(root))
}

// ProjectToolGroup is the tools of one project that write skills to the same folder.
type ProjectToolGroup struct {
	Tools      []string
	SkillsPath string // absolute
	AgentsPath string // absolute; "" when no tool in the group has a project agents path
}

// Target is the tool the group's target is named after: the one that takes agents,
// else the first listed.
func (g ProjectToolGroup) Target() string {
	for _, tool := range g.Tools {
		if _, ok := LookupProjectAgentTarget(tool); ok {
			return tool
		}
	}
	return g.Tools[0]
}

// ToolGroups resolves the project's tools to folders under root, merging tools that
// share a skills folder such as .agents/skills so it is written once.
func (p ManagedProject) ToolGroups(root string) ([]ProjectToolGroup, error) {
	root = expandPath(root)
	var groups []ProjectToolGroup
	byPath := map[string]int{}
	for _, tool := range p.Targets {
		skills, ok := LookupProjectTarget(tool)
		if !ok {
			return nil, fmt.Errorf("unknown target %q", tool)
		}
		path := filepath.Join(root, skills.Path)
		i, seen := byPath[path]
		if !seen {
			i = len(groups)
			byPath[path] = i
			groups = append(groups, ProjectToolGroup{SkillsPath: path})
		}
		groups[i].Tools = append(groups[i].Tools, tool)
		// For tools sharing a skills folder, the first tool with a project agents folder supplies it.
		if agents, ok := LookupProjectAgentTarget(tool); ok && groups[i].AgentsPath == "" {
			groups[i].AgentsPath = filepath.Join(root, agents.Path)
		}
	}
	return groups, nil
}

// ToolsWithoutAgents lists the project's tools that have no project agents folder,
// when the project syncs agents. Sync leaves them out; none reports that no tool
// takes agents, so the project's agents go nowhere.
func (p ManagedProject) ToolsWithoutAgents() (tools []string, none bool) {
	if p.Agents == nil || !p.Agents.IsEnabled() {
		return nil, false
	}
	for _, tool := range p.Targets {
		if _, ok := LookupProjectAgentTarget(tool); !ok {
			tools = append(tools, tool)
		}
	}
	return tools, len(tools) > 0 && len(tools) == len(p.Targets)
}

// MissingProjects lists declared roots that are not folders. They get no targets, so a
// sync never creates a project that was moved or deleted.
func (c *Config) MissingProjects() []string {
	var missing []string
	for root := range c.Projects {
		if info, err := os.Stat(expandPath(root)); err != nil || !info.IsDir() {
			missing = append(missing, root)
		}
	}
	sort.Strings(missing)
	return missing
}

// ProjectRoots lists the absolute folders of the projects this config names.
func (c *Config) ProjectRoots() []string {
	roots := make([]string, 0, len(c.Projects))
	for root := range c.Projects {
		roots = append(roots, expandPath(root))
	}
	slices.Sort(roots)
	return roots
}

// expandProjects adds each project's targets to c.Targets, where sync, status, diff and
// doctor find them like any other. Save leaves them out again.
func (c *Config) expandProjects() error {
	c.projectExtras = nil
	names := map[string]string{}
	originsByName := map[string]map[string]bool{}
	if c.projectOverlay != nil {
		for root, project := range c.Projects {
			name := project.ProjectName(root)
			if originsByName[name] == nil {
				originsByName[name] = map[string]bool{}
			}
			originsByName[name][c.projectOverlay.origins[root]] = true
		}
	}
	for root, project := range c.Projects {
		abs := expandPath(root)
		if !filepath.IsAbs(abs) {
			return fmt.Errorf("projects: %s must be an absolute path or start with ~", root)
		}
		name := project.ProjectName(root)
		if originsByName[name]["local"] && originsByName[name]["shared"] {
			if info, err := os.Stat(abs); err != nil || !info.IsDir() {
				continue
			}
		}
		if strings.ContainsAny(name, ProjectTargetSep+`/\`) {
			return fmt.Errorf("projects: %s: name %q cannot contain %s, / or \\", root, name, ProjectTargetSep)
		}
		if other, taken := names[name]; taken {
			return fmt.Errorf("projects: %s and %s are both named %q; set name on one of them", other, root, name)
		}
		names[name] = root
		for _, rc := range []*ResourceTargetConfig{project.Skills, project.Agents} {
			if rc != nil && rc.Path != "" {
				return fmt.Errorf("projects: %s: path is not allowed; each target's project path is used", root)
			}
		}
		groups, err := project.ToolGroups(root)
		if err != nil {
			return fmt.Errorf("projects: %s: %w", root, err)
		}
		extras, err := c.resolveProjectExtras(root, abs, name, project.Extras)
		if err != nil {
			return err
		}
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			continue
		}
		c.projectExtras = append(c.projectExtras, extras...)
		if project.Skills == nil && project.Agents == nil {
			continue
		}
		for _, group := range groups {
			if project.Skills == nil && group.AgentsPath == "" {
				continue
			}
			// ponytail: every target syncs skills, so an agents-only project excludes
			// them all and is left with an empty skills folder. Teach the sync loops
			// to skip skills if that folder ever matters.
			// It syncs no skill, so it takes a naming every mode accepts rather than inherit one.
			skills := ResourceTargetConfig{Exclude: []string{"*"}, TargetNaming: "flat"}
			if project.Skills != nil {
				skills = *project.Skills
			}
			skills.Path = group.SkillsPath
			// One project's tools differ in their listing unit, and the Agent's
			// user-wide setting decides the limit, so a project sets none.
			skills.ListingBudget = nil
			target := TargetConfig{Skills: &skills, projectRoot: abs, noSkills: project.Skills == nil, defaultTargetNaming: c.TargetNaming}
			if len(group.Tools) > 1 {
				for _, tool := range group.Tools {
					target.sharedSkillTargets = append(target.sharedSkillTargets, SkillTargetIdentity{Name: ProjectTargetName(name, tool)})
				}
			}
			if project.Agents != nil && group.AgentsPath != "" {
				agents := *project.Agents
				agents.Path = group.AgentsPath
				target.Agents = &agents
			}
			if c.Targets == nil {
				c.Targets = map[string]TargetConfig{}
			}
			c.Targets[ProjectTargetName(name, group.Target())] = target
		}
	}
	slices.SortFunc(c.projectExtras, func(a, b ExtraConfig) int { return strings.Compare(a.Name, b.Name) })
	return nil
}

// OwnTargets returns the targets declared under targets, without the project ones.
func (c *Config) OwnTargets() map[string]TargetConfig {
	own := make(map[string]TargetConfig, len(c.Targets))
	for name, target := range c.Targets {
		if target.projectRoot == "" {
			own[name] = target
		}
	}
	return own
}

// withoutProjectTargets returns c as it should be written: project targets come from
// projects, never from targets, and inferred resource paths stay derived.
func (c *Config) withoutProjectTargets() *Config {
	out := *c
	out.Targets = c.OwnTargets()
	out.Projects = c.sharedProjectDeclarations()
	skills, agents := c.DefaultTargets(), c.DefaultAgentTargets()
	for name, target := range out.Targets {
		out.Targets[name] = target.withoutDerivedPaths().withoutMovedDefaults(name, skills[name].Path, agents[name].Path)
	}
	return &out
}

// LoadWithoutProjects loads the config for commands that edit or collect from targets.
// Project targets are edited under projects, and a project's own skills stay in it.
func LoadWithoutProjects() (*Config, error) {
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	cfg.Targets = cfg.OwnTargets()
	return cfg, nil
}

// ValidateProjects reports whether projects could replace c.Projects, without changing c.
func (c *Config) ValidateProjects(projects map[string]ManagedProject) error {
	probe := Config{Targets: c.OwnTargets(), Projects: projects, TargetNaming: c.TargetNaming, projectOverlay: c.projectOverlay}
	for _, project := range projects {
		for _, rc := range []*ResourceTargetConfig{project.Skills, project.Agents} {
			if rc != nil && !IsValidSyncMode(rc.Mode) {
				return fmt.Errorf("invalid sync mode %q (valid: %s)", rc.Mode, strings.Join(ValidSyncModes, ", "))
			}
		}
		if sk := project.Skills; sk != nil && !IsValidTargetNaming(sk.TargetNaming) {
			return fmt.Errorf("invalid target naming %q (valid: %s)", sk.TargetNaming, strings.Join(ValidTargetNamings, ", "))
		}
		if project.Agents != nil && project.Agents.Enabled != nil {
			return errors.New(errAgentsEnabled)
		}
	}
	if err := c.ProjectNamingError(projects, c.Mode); err != nil {
		return err
	}
	if err := ProjectFilterError(projects); err != nil {
		return err
	}
	return probe.expandProjects()
}

// ProjectFilterError rejects invalid patterns and filters that keep nothing
// (FilterExcludesAllError). Like ProjectNamingError, it covers projects whose
// folder is missing, which expand into no target yet.
func ProjectFilterError(projects map[string]ManagedProject) error {
	for _, root := range slices.Sorted(maps.Keys(projects)) {
		var skills, agents ResourceTargetConfig
		if p := projects[root].Skills; p != nil {
			skills = *p
		}
		if p := projects[root].Agents; p != nil {
			agents = *p
		}
		for _, filter := range []struct {
			resource, kind string
			patterns       []string
		}{
			{"skills", "include", skills.Include},
			{"skills", "exclude", skills.Exclude},
			{"agents", "include", agents.Include},
			{"agents", "exclude", agents.Exclude},
		} {
			for _, pattern := range filter.patterns {
				pattern = strings.TrimSpace(pattern)
				if pattern == "" {
					continue
				}
				if _, err := filepath.Match(pattern, ""); err != nil {
					return fmt.Errorf("projects: %s: %s: invalid %s pattern: %q: %w", root, filter.resource, filter.kind, pattern, err)
				}
			}
		}
		if problems := filterProblems(skills, agents); len(problems) > 0 {
			return fmt.Errorf("projects: %s: %s", root, strings.Join(problems, "; "))
		}
	}
	return nil
}

// ProjectNamingError checks each project's effective skills naming against its
// effective mode under global mode, which the targets it expands into will inherit.
// It covers projects whose folder is missing, which expand into no target yet.
func (c *Config) ProjectNamingError(projects map[string]ManagedProject, mode string) error {
	for _, root := range slices.Sorted(maps.Keys(projects)) {
		if sk := projects[root].Skills; sk != nil && sk.IsEnabled() {
			if err := TargetNamingModeConfigError(cmp.Or(sk.TargetNaming, c.TargetNaming), cmp.Or(sk.Mode, mode), root); err != nil {
				return fmt.Errorf("projects: %s: %w", root, err)
			}
		}
	}
	return nil
}

// ConvertibleProject is a group of ordinary targets whose folders are the tool paths of
// one project folder, so projects can declare them instead.
type ConvertibleProject struct {
	Root    string
	Targets []string // target names, sorted
	Project ManagedProject
}

// ConvertibleProjects finds targets with a custom path such as ~/work/app/.claude/skills.
// A folder is offered only when its targets agree on mode and filters, because a project
// has one set of each.
func (c *Config) ConvertibleProjects() []ConvertibleProject {
	specs, err := loadTargetSpecs()
	if err != nil {
		return nil
	}
	home, _ := os.UserHomeDir()
	homeID, _ := projectRootIdentity(home)
	declared := map[string]bool{}
	for _, root := range c.SharedProjectRoots() {
		id, _ := projectRootIdentity(root)
		declared[id] = true
	}
	for root := range c.Projects {
		id, _ := projectRootIdentity(root)
		declared[id] = true
	}
	withoutPath := func(rc ResourceTargetConfig) ResourceTargetConfig {
		rc.Path = ""
		rc.Agent = ""
		rc.SharedTargets = nil
		return rc
	}

	byRoot := map[string]*ConvertibleProject{}
	mixed := map[string]bool{}
	for _, name := range sortedTargetNames(c.OwnTargets()) {
		target := c.Targets[name]
		skills := target.SkillsConfig()
		root, tool := projectToolForPath(specs, name, skills.Path)
		id, _ := projectRootIdentity(root)
		if root == "" || id == homeID || declared[id] || c.HasLocalProject(root) {
			continue
		}
		var agents *ResourceTargetConfig
		if ac := target.AgentsConfig(); ac.Path != "" {
			known, ok := LookupProjectAgentTarget(tool)
			if !ok || ac.Path != filepath.Join(root, known.Path) {
				mixed[root] = true
				continue
			}
			rc := withoutPath(ac)
			agents = &rc
		}
		sk := withoutPath(skills)
		sk.TargetNaming = ""
		if target.Skills != nil {
			sk.TargetNaming = target.Skills.TargetNaming
		}
		found := byRoot[root]
		if found == nil {
			byRoot[root] = &ConvertibleProject{Root: root, Targets: []string{name}, Project: ManagedProject{Targets: []string{tool}, Skills: &sk, Agents: agents}}
			continue
		}
		if !reflect.DeepEqual(*found.Project.Skills, sk) || (agents != nil && found.Project.Agents != nil && !reflect.DeepEqual(*found.Project.Agents, *agents)) {
			mixed[root] = true
			continue
		}
		found.Targets = append(found.Targets, name)
		found.Project.Targets = append(found.Project.Targets, tool)
		if found.Project.Agents == nil {
			found.Project.Agents = agents
		}
	}

	var out []ConvertibleProject
	for root, found := range byRoot {
		if !mixed[root] {
			out = append(out, *found)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Root < out[j].Root })
	return out
}

func sortedTargetNames(targets map[string]TargetConfig) []string {
	names := make([]string, 0, len(targets))
	for name := range targets {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// projectToolForPath reads a skills folder as <root>/<a tool's project path>. The longest
// project path wins; among tools sharing it, the one named like the target, then
// universal, then the first listed.
func projectToolForPath(specs []targetSpec, targetName, path string) (root, tool string) {
	longest := 0
	for _, spec := range specs {
		rel := normalizeTargetPath(spec.Skills.Project)
		// ponytail: a bare folder name such as "skills" would match almost any custom
		// path, so only tool paths with a parent folder are recognised.
		if !strings.ContainsRune(rel, filepath.Separator) || !strings.HasSuffix(path, string(filepath.Separator)+rel) {
			continue
		}
		better := len(rel) > longest
		if len(rel) == longest {
			better = tool != targetName && (targetSpecMatchesName(spec, targetName) || (spec.Name == "universal" && !strings.EqualFold(tool, "universal")))
		}
		if better {
			longest = len(rel)
			root, tool = strings.TrimSuffix(path, string(filepath.Separator)+rel), spec.Name
		}
	}
	return root, tool
}
