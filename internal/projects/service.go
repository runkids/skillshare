package projects

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/config"
	"skillshare/internal/gitexclude"
	"skillshare/internal/projectdir"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

var ErrExists = errors.New("project is already declared")
var ErrFolderNotFound = errors.New("folder not found")
var ErrSave = errors.New("failed to save config")
var ErrDetach = errors.New("failed to detach skills")

// PutOptions controls creation and preparation without persistence.
// Detach also detaches the skills of project targets the edit removes or
// turns off; the dashboard leaves it unset, so its saves never detach.
// Storage picks the layer of a new project (OriginShared or OriginLocal); empty
// uses projects_storage. An edit always stays in the layer that declares it.
type PutOptions struct {
	Create  bool
	DryRun  bool
	Detach  bool
	Force   bool // also remove links into a source that is not available
	Storage string
	// Before runs once the candidate has validated and before anything is
	// detached or written, with the config as it is and as it would become. An
	// error stops the write.
	Before func(before, after *config.Config) error
}

// RemoveOptions requests a detach and candidate preview when DryRun is set.
// Removing a project this machine overrides drops only the local copy, so the
// config.yaml declaration applies again, unless Shared removes it as well.
// Force also removes links into a source that is not available.
type RemoveOptions struct{ DryRun, Shared, Force bool }
type DetachReport = ssync.DetachReport

// Result retains prepared state and any completed work, including on failure.
type Result struct {
	Item         *Item
	Affected     []string
	Detach       *DetachReport
	Registration string
	Expanded     *config.Config
	Warnings     []string
	// Remaining is the config.yaml declaration that applies after Remove
	// dropped only this machine's copy.
	Remaining *Item
}

// Service owns project operations. Exact declared keys identify entries after
// adapter lookup; unmatched tokens fall back to shared name/root matching.
// Callers install Expanded only on success.
// The loader must return the selected config without writing it.
type Service struct {
	path string
	load func() (*config.Config, error)
	// DetachSkillsTarget permits adapters to retain their detach failure seam.
	DetachSkillsTarget func(string, ssync.DetachOptions) (ssync.DetachReport, error)
}

// NewService binds operations to one config path and its read-only loader.
func NewService(path string, load func() (*config.Config, error)) *Service {
	return &Service{path: path, load: load, DetachSkillsTarget: ssync.DetachSkillsTarget}
}
func resource(rc *config.ResourceTargetConfig) *Resource {
	if rc == nil {
		return nil
	}
	return &Resource{Disabled: !rc.IsEnabled(), Mode: rc.Mode, TargetNaming: rc.TargetNaming, Include: append([]string{}, rc.Include...), Exclude: append([]string{}, rc.Exclude...)}
}
func item(root string, p config.ManagedProject) Item {
	abs := config.ExpandPath(root)
	_, own := projectdir.Find(abs)
	v := Item{Root: root, Path: abs, Name: p.ProjectName(root), CustomName: p.Name, Targets: append([]string{}, p.Targets...), Skills: resource(p.Skills), Agents: resource(p.Agents), GitExclude: p.GitExclude, Groups: []Group{}, Extras: []Extra{}, HasOwnConfig: own}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		v.Missing = true
	}
	groups, _ := p.ToolGroups(root)
	for _, g := range groups {
		v.Groups = append(v.Groups, Group{Target: config.ProjectTargetName(v.Name, g.Target()), Tools: g.Tools, SkillsPath: g.SkillsPath, AgentsPath: g.AgentsPath})
	}
	return v
}

// List returns the dashboard project DTOs, ordered by name and declared key.
func (s *Service) List() ([]Item, error) {
	cfg, err := s.load()
	if err != nil {
		return nil, err
	}
	items := []Item{}
	for root, p := range cfg.Projects {
		items = append(items, configItem(cfg, root, p))
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Name == items[j].Name {
			return items[i].Root < items[j].Root
		}
		return items[i].Name < items[j].Name
	})
	return items, nil
}
func lookup(cfg *config.Config, key string, rootOnly bool) (string, error) {
	// Exact declared keys are internal IDs already resolved by an adapter.
	if !rootOnly {
		if _, exists := cfg.Projects[key]; exists {
			return key, nil
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if rootOnly {
		return FindRoot(cfg.Projects, key, cwd, home)
	}
	return Find(cfg.Projects, key, cwd, home)
}

// Show returns one registered project.
func (s *Service) Show(key string) (Item, error) {
	cfg, err := s.load()
	if err != nil {
		return Item{}, err
	}
	root, err := lookup(cfg, key, false)
	if err != nil {
		return Item{}, err
	}
	return configItem(cfg, root, cfg.Projects[root]), nil
}

// Put replaces a full project value and validates its effective YAML candidate.
// Like the dashboard on main, it detaches skills only when opts.Detach is set.
// An unchanged value and a dry run never write the config.
func (s *Service) Put(root string, entry config.ManagedProject, opts PutOptions) (Result, error) {
	cfg, err := s.load()
	if err != nil {
		return Result{}, err
	}
	root = utils.SlashTildePath(root)
	// An adapter may already have selected one declaration by its unique name.
	// Preserve that exact key; HTTP resolves roots before calling Put.
	found := root
	if _, exists := cfg.Projects[root]; opts.Create || !exists {
		found, err = lookup(cfg, root, true)
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Result{}, err
	}
	if err == nil {
		root = found
		if opts.Create {
			return Result{}, fmt.Errorf("%w: %s", ErrExists, root)
		}
	} else if !opts.Create {
		return Result{}, fmt.Errorf("%w: %s", ErrNotFound, root)
	}
	if opts.Create {
		if info, err := os.Stat(config.ExpandPath(root)); err != nil || !info.IsDir() {
			return Result{}, fmt.Errorf("%w: %s", ErrFolderNotFound, root)
		}
	}
	storage := opts.Storage
	if !opts.Create {
		storage, _ = cfg.ProjectOrigin(root)
		// Keep implicit extras sources pointing at the same folder after a rename.
		if oldName := cfg.Projects[root].ProjectName(root); oldName != entry.ProjectName(root) {
			entry.Extras = slices.Clone(entry.Extras)
			for i := range entry.Extras {
				if entry.Extras[i].Source == "" {
					entry.Extras[i].Source = config.DefaultProjectExtraSource(oldName)
				}
			}
		}
	} else if storage == "" {
		storage = cfg.NewProjectOrigin()
	}
	if err := checkStorage(storage); err != nil {
		return Result{}, err
	}
	c, err := layerEntries(s.path, cfg, map[string]config.ManagedProject{root: entry}, storage)
	if err != nil {
		return Result{}, err
	}
	old := configItem(cfg, root, cfg.Projects[root])
	result := Result{Item: &old, Affected: c.Affected, Expanded: cfg, Registration: "kept"}
	if err := c.Save.Check(); err != nil {
		return result, err
	}
	if !opts.Create && old.Name != entry.ProjectName(root) {
		if err := checkProjectRename(cfg, root, old.Name, entry); err != nil {
			return result, err
		}
	}
	if opts.Before != nil {
		if err := opts.Before(cfg, c.Save.Expanded); err != nil {
			return result, err
		}
	}
	if opts.Detach {
		report, warnings, err := s.detachDeparting(cfg, c.Save.Expanded, c.Affected, opts.DryRun, opts.Force)
		result.Detach = &report
		result.Warnings = append(result.Warnings, warnings...)
		if err != nil {
			return result, err
		}
	}
	if err := commit(c, opts.DryRun, &result, "updated"); err != nil {
		return result, err
	}
	if !opts.DryRun {
		// A changed git_exclude, or a changed set of targets, applies to the
		// checkout's info/exclude now, not at the next sync.
		result.Warnings = append(result.Warnings, gitexclude.Warnings(c.Save.Expanded, []string{root})...)
	}
	v := resultItem(c.Save.Expanded, root)
	result.Item = &v
	result.Expanded = c.Save.Expanded
	return result, nil
}

func checkStorage(storage string) error {
	if storage != OriginShared && storage != OriginLocal {
		return fmt.Errorf("invalid project storage %q (valid: %s, %s)", storage, OriginShared, OriginLocal)
	}
	return nil
}

// layerEntries saves each entry in storage. An entry saved in config.yaml is
// no longer hidden on this machine.
func layerEntries(path string, cfg *config.Config, entries map[string]config.ManagedProject, storage string) (*Candidate, error) {
	return PrepareLayers(path, cfg, func(l *config.ProjectLayers) error {
		for root, entry := range entries {
			if storage == OriginLocal {
				l.SetLocal(root, entry)
			} else {
				l.SetShared(root, entry)
				l.ClearLocal(root)
			}
		}
		return nil
	})
}

// SourceUnavailableError is ErrSourceUnavailable with the source folders that are
// not available and the project's folders whose links lead into them.
type SourceUnavailableError struct{ Sources, Folders []string }

func (e *SourceUnavailableError) Error() string {
	return fmt.Sprintf("%v (not available or empty: %s; links in %s)", ssync.ErrSourceUnavailable, strings.Join(e.Sources, ", "), strings.Join(e.Folders, ", "))
}

func (e *SourceUnavailableError) Unwrap() error { return ssync.ErrSourceUnavailable }

// detachDeparting compares paths, rather than target names, so renamed and
// shared destinations stay owned. Effective candidates include alias changes.
// Its warnings name the targets that stay and read a folder where copies of
// synced skills are left. Skill links into a source that is not available have
// no content to copy back, so without force they stop it before any change.
func (s *Service) detachDeparting(before, after *config.Config, affected []string, dryRun, force bool) (DetachReport, []string, error) {
	report := DetachReport{}
	var warnings []string
	survivors := enabledSkillTargets(after)
	source := before.EffectiveSkillsSource()
	seen := []string{}
	departing := map[string]string{}
	for _, root := range affected {
		project := before.Projects[root]
		groups, err := project.ToolGroups(root)
		if err != nil {
			return report, warnings, fmt.Errorf("%w: %w", ErrDetach, err)
		}
		// Declared groups retain their paths even when both resources are off.
		for _, group := range groups {
			departing[config.ProjectTargetName(project.ProjectName(root), group.Target())] = group.SkillsPath
		}
	}
	type folder struct{ name, path string }
	var leaving []folder
	var refusal SourceUnavailableError
	for _, name := range slices.Sorted(maps.Keys(departing)) {
		path := filepath.Clean(config.ExpandPath(departing[name]))
		if slices.ContainsFunc(seen, func(p string) bool { return utils.PathsEqual(p, path) }) {
			continue
		}
		seen = append(seen, path)
		// A synthetic probe lets the existing ownership helper compare all survivors,
		// including a target with the same name after an edit.
		probe := maps.Clone(survivors)
		probe["@departing"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: path}}
		if ssync.SkillsFolderKeptBy(probe, "@departing", nil, source) != "" {
			report.Retained = append(report.Retained, path)
			continue
		}
		leaving = append(leaving, folder{name, path})
		// A whole-folder link is never copied back, so its source does not matter.
		if ssync.ClassifyTargetRoot(path, source) != ssync.TargetRootSourceLink {
			if missing := ssync.UnavailableSources(path, source); len(missing) > 0 {
				refusal.Folders = append(refusal.Folders, path)
				refusal.Sources = append(refusal.Sources, missing...)
			}
		}
	}
	if len(refusal.Folders) > 0 {
		slices.Sort(refusal.Sources)
		refusal.Sources = slices.Compact(refusal.Sources)
		if !force {
			return report, warnings, &refusal
		}
		warnings = append(warnings, fmt.Sprintf("not available or empty: %s; the skills there are not copied back to %s", strings.Join(refusal.Sources, ", "), strings.Join(refusal.Folders, ", ")))
	}
	for _, f := range leaving {
		name, path := f.name, f.path
		kept := ssync.ManagedCopies(path)
		detached, err := s.DetachSkillsTarget(path, ssync.DetachOptions{Source: source, DryRun: dryRun})
		report.Removed = append(report.Removed, detached.Removed...)
		report.CopiedBack = append(report.CopiedBack, detached.CopiedBack...)
		report.Retained = append(report.Retained, detached.Retained...)
		if err != nil {
			return report, warnings, fmt.Errorf("%w: %s: %w", ErrDetach, name, err)
		}
		if len(kept) > 0 || len(detached.CopiedBack) > 0 {
			if warning := ssync.CopiesAlsoReadWarning(after.Targets, path, "", nil); warning != "" {
				warnings = append(warnings, warning)
			}
		}
	}
	return report, warnings, nil
}

func enabledSkillTargets(cfg *config.Config) map[string]config.TargetConfig {
	targets := map[string]config.TargetConfig{}
	for name, target := range cfg.Targets {
		if !target.SkillsConfig().IsEnabled() {
			continue
		}
		if target.ProjectRoot() != "" {
			enabled := false
			for root, p := range cfg.Projects {
				if utils.PathsEqual(filepath.Clean(config.ExpandPath(root)), filepath.Clean(target.ProjectRoot())) && strings.HasPrefix(name, p.ProjectName(root)+config.ProjectTargetSep) {
					enabled = p.Skills != nil && p.Skills.IsEnabled()
					break
				}
			}
			if !enabled {
				continue
			}
		}
		targets[name] = target
	}
	return targets
}

// clearDepartingExtras takes out what the extras of the project named name
// put in its folder, for each one the remaining declaration no longer has, as
// extras remove-target --prune does: a single file goes back to how it was, a
// directory loses the files sync placed. It runs before the config is
// written, so a failure leaves the project declared. What another remaining
// extra still delivers to the same place stays. A dry run lists each target
// that exists.
func clearDepartingExtras(before, after *config.Config, name string, dryRun bool, report *DetachReport) error {
	remaining := after.EffectiveExtras()
	kept := map[string]bool{}
	for _, extra := range remaining {
		kept[extra.Name] = true
	}
	var departed []config.ExtraConfig
	for _, extra := range before.EffectiveExtras() {
		if strings.HasPrefix(extra.Name, config.ProjectTargetName(name, "")) && !kept[extra.Name] {
			departed = append(departed, extra)
		}
	}
	return clearDepartingDeliveries(departed, remaining, dryRun, report)
}

// clearExtraDelivery takes out what one target of an extra put in its folder
// and adds it to report, returning each failure. A dry run only lists the
// targets that exist.
func clearExtraDelivery(extra config.ExtraConfig, target config.ExtraTargetConfig, dryRun bool, report *DetachReport) []string {
	if dryRun {
		path := target.Path
		if extra.File != "" {
			path = filepath.Join(target.Path, cmp.Or(target.As, extra.File))
		}
		if _, err := os.Lstat(path); err == nil {
			report.Removed = append(report.Removed, path)
		}
		return nil
	}
	mode := target.Mode
	if target.Extension != "" {
		// An extension implies copy mode, as sync resolves it.
		var err error
		if mode, err = ssync.ResolveExtensionMode(mode); err != nil {
			return []string{fmt.Sprintf("%s: %v", target.Path, err)}
		}
	}
	var managed map[string]bool
	if extra.File == "" && ssync.EffectiveMode(mode) == "copy" {
		extensionsDir := filepath.Join(filepath.Dir(config.ConfigPath()), "extensions")
		files, changed, err := ssync.ManagedExtraTargetFiles(target, extra.Source, target.Path, extensionsDir)
		if err != nil {
			return []string{err.Error()}
		}
		managed = files
		for _, rel := range changed {
			report.Retained = append(report.Retained, filepath.Join(target.Path, rel))
		}
	}
	pruned, retained, errs := ssync.ClearExtraTarget(extra, extra.Source, target.Path, target.As, mode, managed, func(p string) string { return p })
	switch {
	case retained:
		report.Retained = append(report.Retained, target.Path)
	case pruned > 0 && extra.File != "":
		report.Removed = append(report.Removed, filepath.Join(target.Path, cmp.Or(target.As, extra.File)))
	case pruned > 0:
		report.Removed = append(report.Removed, target.Path)
	}
	return errs
}

// clearGitExclude drops the removed project's lines from its checkout's
// info/exclude, or rewrites them from the declaration that remains.
func clearGitExclude(after *config.Config, root string, remains bool) []string {
	if remains {
		return gitexclude.Warnings(after, []string{root})
	}
	if err := gitexclude.Clear(config.ExpandPath(root)); err != nil {
		return []string{fmt.Sprintf("git exclude for %s not cleared: %v", root, err)}
	}
	return nil
}

// Remove validates before detaching skills, then persists the registration change.
// Agents stay in place; a failure preserves the completed detach report.
func (s *Service) Remove(key string, opts RemoveOptions) (Result, error) {
	cfg, err := s.load()
	if err != nil {
		return Result{}, err
	}
	root, err := lookup(cfg, key, false)
	if err != nil {
		return Result{}, err
	}
	v := configItem(cfg, root, cfg.Projects[root])
	result := Result{Item: &v, Registration: "kept"}
	keepShared := v.SharedCopy && !opts.Shared
	c, err := PrepareLayers(s.path, cfg, func(l *config.ProjectLayers) error {
		if v.Origin == OriginLocal {
			l.ClearLocal(root)
		}
		if !keepShared {
			l.DeleteShared(root)
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	if err := c.Save.Check(); err != nil {
		return result, err
	}
	report, detachWarnings, err := s.detachDeparting(cfg, c.Save.Expanded, c.Affected, opts.DryRun, opts.Force)
	result.Detach = &report
	if err != nil {
		return result, err
	}
	if err := clearDepartingExtras(cfg, c.Save.Expanded, v.Name, opts.DryRun, &report); err != nil {
		return result, err
	}
	if !opts.DryRun {
		if err := c.Save.Write(); err != nil {
			return result, fmt.Errorf("%w: %w", ErrSave, err)
		}
		result.Registration = "removed"
	}
	result.Affected = c.Affected
	result.Expanded = c.Save.Expanded
	if keepShared {
		remaining := resultItem(c.Save.Expanded, root)
		result.Remaining = &remaining
	} else {
		result.Warnings = leftoverWarnings(cfg, root)
	}
	result.Warnings = append(result.Warnings, detachWarnings...)
	if !opts.DryRun {
		result.Warnings = append(result.Warnings, clearGitExclude(c.Save.Expanded, root, keepShared)...)
	}
	return result, nil
}
func field(node *yaml.Node, key string) *yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		return field(node.Content[0], key)
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// leftoverWarnings names the MCP and hook settings a removed project leaves behind.
// They are separate lists that no project command edits, so each says where to remove them.
func leftoverWarnings(cfg *config.Config, root string) []string {
	normalizedRoot := filepath.Clean(config.ExpandPath(root))
	var mcpProjects *yaml.Node
	if cfg.MCP != nil {
		mcpProjects = cfg.MCP.Projects
	}
	sections := []struct {
		name, what string
		node       *yaml.Node
	}{
		{"mcp.projects", "MCP settings", mcpProjects},
		{"hooks.projects", "Hook settings", field(&cfg.Hooks, "projects")},
	}
	var warnings []string
	for _, section := range sections {
		node := section.node
		if node == nil {
			continue
		}
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if utils.PathsEqual(filepath.Clean(config.ExpandPath(key)), normalizedRoot) {
				warnings = append(warnings, fmt.Sprintf("%s for %s stay in %s; remove them on the dashboard's Projects page or in config.yaml", section.what, key, section.name))
			}
		}
	}
	return warnings
}
