package shared

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/utils"
)

type extraDefinition struct {
	Source  string        `json:"source"`
	File    string        `json:"file,omitempty"`
	Targets []extraTarget `json:"targets"`
}

type extraTarget struct {
	Tool    string   `json:"tool,omitempty"`
	Path    string   `json:"path"`
	Mode    string   `json:"mode,omitempty"`
	As      string   `json:"as,omitempty"`
	Flatten bool     `json:"flatten,omitempty"`
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
}

// NeedsExtraReview limits automatic delivery to tool instruction locations.
// Home-relative targets and other tool settings require local consent.
func NeedsExtraReview(raw json.RawMessage) bool {
	var d extraDefinition
	if json.Unmarshal(raw, &d) != nil {
		return true
	}
	for _, t := range d.Targets {
		if t.Tool == "" {
			return true
		}
		switch t.Path {
		case "rules", "commands", "agents":
			continue
		case ".":
			if d.File != "" && slices.Contains([]string{"AGENTS.md", "CLAUDE.md", "GEMINI.md"}, cmp.Or(t.As, d.File)) {
				continue
			}
		}
		return true
	}
	return false
}

func extraScope(cfg *config.Config) bool { return cfg.GitRoot == "extras" || cfg.GitRoot == "root" }

func relativeTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return ""
	}
	return filepath.ToSlash(rel)
}

func portablePath(p string) bool {
	if strings.ContainsAny(p, "\\:\x00\r\n") || strings.HasPrefix(p, "~") {
		return false
	}
	_, err := filepath.Localize(p)
	return err == nil && !slices.Contains(strings.Split(strings.ToLower(p), "/"), ".git")
}

func resolvedExtra(cfg *config.Config, e config.ExtraConfig) config.ExtraConfig {
	e.Source = config.ExpandPath(config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource()))
	e.Targets = slices.Clone(e.Targets)
	for i, t := range e.Targets {
		e.Targets[i].Path = config.ExpandPath(t.Path)
	}
	if len(e.Targets) == 0 {
		e.Targets = nil
	}
	return e
}

func toolRoot(cfg *config.Config, tool string) string {
	if tc, ok := cfg.Targets[tool]; ok {
		root, _ := config.TargetFileRoot(tool, tc, false, "")
		return root
	}
	return ""
}

func encodeExtra(cfg *config.Config, e config.ExtraConfig) (extraDefinition, error) {
	d := extraDefinition{Source: relativeTo(cfg.EffectiveGitRoot(), e.Source), File: e.File, Targets: []extraTarget{}}
	if !extraScope(cfg) || d.Source == "" || d.Source == "." {
		return d, fmt.Errorf("sharing extras requires a source inside git_root extras or root")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return d, err
	}
	for _, t := range e.Targets {
		if t.Extension != "" {
			return d, fmt.Errorf("transform extensions must stay machine-local")
		}
		out := extraTarget{Path: relativeTo(home, t.Path), Mode: t.Mode, As: t.As, Flatten: t.Flatten, Include: t.Include, Exclude: t.Exclude}
		best := 0
		for _, tool := range slices.Sorted(maps.Keys(cfg.Targets)) {
			root := toolRoot(cfg, tool)
			if len(root) <= best {
				continue
			}
			if rel := relativeTo(root, t.Path); rel != "" {
				best = len(root)
				out.Tool = tool
				out.Path = rel
			}
		}
		if out.Path == "" {
			return d, fmt.Errorf("target is outside home and configured tools")
		}
		d.Targets = append(d.Targets, out)
	}
	return d, nil
}

func decodeExtra(cfg *config.Config, name string, raw json.RawMessage) (config.ExtraConfig, []extraTarget, error) {
	e := config.ExtraConfig{Name: name}
	var d extraDefinition
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return e, nil, err
	}
	if err := config.ValidateExtraName(name); err != nil {
		return e, nil, err
	}
	if !extraScope(cfg) || !portablePath(d.Source) || d.Source == "." || d.Targets == nil || (d.File != "" && !portablePath(d.File)) {
		return e, nil, fmt.Errorf("invalid shared source or targets (requires git_root extras or root)")
	}
	e.Source = filepath.Join(cfg.EffectiveGitRoot(), filepath.FromSlash(d.Source))
	e.File = d.File
	if err := config.ValidateExtraConfig(e); err != nil {
		return e, nil, err
	}
	if err := sync.CheckSharedParents(filepath.Join(e.Source, e.File)); err != nil {
		return e, nil, err
	}
	if utils.IsSymlinkOrJunction(filepath.Join(e.Source, e.File)) {
		return e, nil, fmt.Errorf("shared source must not be a link")
	}
	var missing []extraTarget
	for _, t := range d.Targets {
		if !portablePath(t.Path) || (t.As != "" && !portablePath(t.As)) || strings.ContainsAny(t.Tool, "/\\:\x00\r\n") {
			return e, nil, fmt.Errorf("invalid shared target path")
		}
		et := config.ExtraTargetConfig{Path: t.Path, Mode: t.Mode, As: t.As, Flatten: t.Flatten, Include: t.Include, Exclude: t.Exclude}
		if err := config.ValidateExtraConfig(config.ExtraConfig{Name: name, File: e.File, Targets: []config.ExtraTargetConfig{et}}); err != nil {
			return e, nil, err
		}
		var root string
		if t.Tool != "" {
			root = toolRoot(cfg, t.Tool)
			if root == "" {
				missing = append(missing, t)
				continue
			}
		} else {
			var err error
			root, err = os.UserHomeDir()
			if err != nil {
				return e, nil, err
			}
		}
		et.Path = filepath.Join(root, filepath.FromSlash(t.Path))
		dest := et.Path
		if e.File != "" {
			dest = filepath.Join(dest, cmp.Or(t.As, e.File))
		}
		for _, protected := range []string{config.StateDir(), config.ProjectStateDir(), config.ConfigPath(), filepath.Join(cfg.EffectiveGitRoot(), filename), e.Source} {
			if relativeTo(protected, dest) != "" || e.File == "" && relativeTo(dest, protected) != "" {
				return e, nil, fmt.Errorf("shared target overlaps private state, configuration or source")
			}
		}
		if err := sync.CheckSharedParents(dest); err != nil {
			return e, nil, err
		}
		e.Targets = append(e.Targets, et)
	}
	return e, missing, nil
}

// A source change is checked before the old delivery is detached. Accept
// that link only when the private receipt still matches its destination.
func checkExtraDelivery(e config.ExtraConfig, records map[string]string) error {
	if err := sync.CheckSharedSource(e.Source, e.File); err != nil {
		return err
	}
	for _, t := range e.Targets {
		dest := t.Path
		if e.File != "" {
			dest = filepath.Join(dest, cmp.Or(t.As, e.File))
		}
		if !utils.IsSymlinkOrJunction(dest) || sync.LinksTo(dest, filepath.Join(e.Source, e.File)) {
			continue
		}
		if src, ok := strings.CutPrefix(records[dest], "link:"); !ok || !sync.LinksTo(dest, src) {
			return fmt.Errorf("refusing linked shared target %s", dest)
		}
	}
	return nil
}

func validateExtras(cfg *config.Config, m *Manifest) error {
	seen := map[string]bool{}
	for name, raw := range m.Extras {
		lower := strings.ToLower(name)
		if seen[lower] {
			return fmt.Errorf("duplicate shared extra %q", name)
		}
		seen[lower] = true
		if _, _, err := decodeExtra(cfg, name, raw); err != nil {
			return fmt.Errorf("shared extra %q: %w", name, err)
		}
	}
	return nil
}

func extraIndex(cfg *config.Config, name string) int {
	return slices.IndexFunc(cfg.Extras, func(e config.ExtraConfig) bool { return strings.EqualFold(e.Name, name) })
}

func publishExtra(cfg *config.Config, m *Manifest, s *State, name string) error {
	idx := extraIndex(cfg, name)
	if idx < 0 || cfg.Extras[idx].Name != name {
		return fmt.Errorf("unknown extra %q", name)
	}
	e := resolvedExtra(cfg, cfg.Extras[idx])
	var missing []extraTarget
	key := "extras/" + name
	if prev := m.Extras[name]; prev != nil {
		if s.Applied[key] != digest(prev) {
			return fmt.Errorf("shared extra %q changed or belongs to another machine; sync first", name)
		}
		resolved, skipped, err := decodeExtra(cfg, name, prev)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(resolved.Targets, s.Extras[name].Targets) {
			return fmt.Errorf("configured tools for shared extra %q changed; sync first", name)
		}
		missing = skipped
	}
	d, err := encodeExtra(cfg, e)
	if err != nil {
		return err
	}
	d.Targets = append(d.Targets, missing...)
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if _, _, err := decodeExtra(cfg, name, raw); err != nil {
		return err
	}
	if err := checkExtraDelivery(e, s.Placements[name]); err != nil {
		return err
	}
	if e.File != "" {
		for _, t := range e.Targets {
			f := sync.NewExtraFile(e.Source, e.File, t.Path, t.As, t.Mode)
			if err := rememberInstruction(s, name, f); err != nil {
				return err
			}
		}
	}
	m.Section("extras")[name] = raw
	s.Extras[name] = e
	s.Approved[key] = digest(raw)
	s.Applied[key] = digest(raw)
	return nil
}

// RecordInstruction refreshes a placement after an explicit dashboard
// write that did not change the extra definition.
func RecordInstruction(cfg *config.Config, name string, f sync.ExtraFile) error {
	if !extraScope(cfg) {
		return nil
	}
	return Update(cfg, func(_ *Manifest, s *State) error {
		if _, ok := s.Extras[name]; !ok {
			return nil
		}
		return rememberInstruction(s, name, f)
	})
}

func rememberInstruction(s *State, name string, f sync.ExtraFile) error {
	if s.Placements[name] == nil {
		s.Placements[name] = map[string]string{}
	}
	return sync.RecordInstructionPlacement(f, s.Placements[name])
}

// SaveExtra persists one global edit. An empty old name denotes creation.
// Only new portable extras opt in automatically, never unrelated local entries.
func SaveExtra(cfg *config.Config, old, name string, machineLocal bool) error {
	if !extraScope(cfg) {
		return cfg.Save()
	}
	if old == "" {
		if machineLocal {
			return cfg.Save()
		}
		idx := extraIndex(cfg, name)
		if idx < 0 {
			return fmt.Errorf("unknown extra %q", name)
		}
		if _, err := encodeExtra(cfg, resolvedExtra(cfg, cfg.Extras[idx])); err != nil {
			return cfg.Save()
		}
	}
	candidate, err := config.PrepareSave(config.ConfigPath(), cfg)
	if err != nil {
		return err
	}
	return update(cfg, false, func(m *Manifest, s *State) error {
		if old != "" {
			if _, owned := s.Extras[old]; !owned {
				return nil
			}
			key := "extras/" + old
			if s.Applied[key] != digest(m.Extras[old]) {
				return fmt.Errorf("shared extra %q changed; sync first", old)
			}
			if old != name || machineLocal {
				if name != "" && !machineLocal {
					if m.Extras[name] != nil {
						return fmt.Errorf("shared extra %q already exists", name)
					}
					m.Section("extras")[name] = m.Extras[old]
					s.Applied["extras/"+name] = s.Applied[key]
					s.Placements[name] = s.Placements[old]
					s.Extras[name] = s.Extras[old]
				}
				if !machineLocal {
					delete(m.Extras, old)
				}
				delete(s.Extras, old)
				delete(s.Placements, old)
				delete(s.Applied, key)
				delete(s.Approved, key)
			}
		}
		if name != "" && !machineLocal {
			if err := publishExtra(cfg, m, s, name); err != nil {
				return err
			}
		}
		return nil
	}, candidate.Write)
}

// SaveInstructionTargets handles assignment of several single-file extras
// at once. Compare only changed attachments against their prior local values.
func SaveInstructionTargets(cfg *config.Config) error {
	if !extraScope(cfg) {
		return cfg.Save()
	}
	previous, err := config.LoadReadOnly()
	if err != nil {
		return err
	}
	candidate, err := config.PrepareSave(config.ConfigPath(), cfg)
	if err != nil {
		return err
	}
	return update(cfg, false, func(m *Manifest, s *State) error {
		for _, e := range cfg.Extras {
			old, owned := s.Extras[e.Name]
			idx := extraIndex(previous, e.Name)
			if e.File == "" || !owned || idx < 0 || !reflect.DeepEqual(old, resolvedExtra(previous, previous.Extras[idx])) || reflect.DeepEqual(old, resolvedExtra(cfg, e)) {
				continue
			}
			if err := publishExtra(cfg, m, s, e.Name); err != nil {
				return err
			}
		}
		return nil
	}, candidate.Write)
}

func reconcileExtras(cfg *config.Config, m *Manifest, s *State, dryRun bool, selected ...string) ([]string, error) {
	var notices []string

	// A case-only rename shares a single local config slot. Release old
	// names first so the new spelling cannot look like a local conflict.
	var withdrawn []string
	for name := range s.Extras {
		if m.Extras[name] == nil {
			withdrawn = append(withdrawn, name)
		}
	}
	slices.Sort(withdrawn)
	cfg.Extras = slices.Clone(cfg.Extras)
	for _, name := range append(withdrawn, slices.Sorted(maps.Keys(m.Extras))...) {
		if len(selected) > 0 && selected[0] != "" && !strings.EqualFold(selected[0], name) {
			continue
		}
		raw, key := m.Extras[name], "extras/"+name
		old, owned := s.Extras[name]
		idx := extraIndex(cfg, name)
		if idx >= 0 && (!owned || !reflect.DeepEqual(old, resolvedExtra(cfg, cfg.Extras[idx]))) {
			notices = append(notices, key+": kept local definition")
			delete(s.Extras, name)
			delete(s.Applied, key)
			delete(s.Placements, name)
			continue
		}
		if raw == nil || s.Off[key] {
			if idx >= 0 {
				cfg.Extras = slices.Delete(cfg.Extras, idx, idx+1)
				notices = append(notices, key+": removed")
			}
			delete(s.Extras, name)
			delete(s.Applied, key)
			if raw == nil {
				delete(s.Approved, key)
			}
			continue
		}
		if NeedsExtraReview(raw) && s.Approved[key] != digest(raw) {
			notices = append(notices, key+": pending review (skillshare shared review extras "+name+")")
			continue
		}
		e, missing, err := decodeExtra(cfg, name, raw)
		if err != nil {
			return nil, err
		}
		if err := checkExtraDelivery(e, s.Placements[name]); err != nil {
			return nil, err
		}
		for _, t := range missing {
			notices = append(notices, key+": skipped missing tool "+t.Tool)
		}
		if len(e.Targets) == 0 && len(missing) > 0 {
			if idx >= 0 {
				cfg.Extras = slices.Delete(cfg.Extras, idx, idx+1)
			}
			delete(s.Extras, name)
			delete(s.Applied, key)
			continue
		}
		if idx < 0 {
			cfg.Extras = append(cfg.Extras, e)
			notices = append(notices, key+": added")
		} else if !reflect.DeepEqual(old, e) {
			cfg.Extras[idx] = e
			notices = append(notices, key+": updated")
		}
		s.Extras[name] = e
		s.Applied[key] = digest(raw)
	}
	if err := cfg.ValidateExtras(); err != nil {
		return nil, err
	}
	return notices, nil
}

func cleanupExtras(cfg *config.Config, s *State, before map[string]config.ExtraConfig) error {
	for name, e := range before {
		// A dashboard rename changes only the key. Keep the original hashes,
		// including those of copies edited locally since delivery.
		if _, present := s.Extras[name]; !present && len(s.Placements[name]) > 0 {
			for next, after := range s.Extras {
				if _, existing := before[next]; existing {
					continue
				}
				after.Name = name
				if reflect.DeepEqual(e, after) {
					s.Placements[next] = s.Placements[name]
					delete(s.Placements, name)
					break
				}
			}
		}
		if reflect.DeepEqual(e, s.Extras[name]) || len(s.Placements[name]) == 0 {
			continue
		}
		if err := sync.ClearSharedExtra(cfg, e, s.Placements[name]); err != nil {
			return err
		}
		if _, ok := s.Extras[name]; !ok {
			delete(s.Placements, name)
		}
	}
	return nil
}

// RunExtraTargets gives the existing runner private placement records only
// for entries actually materialized on this machine.
func RunExtraTargets(cfg *config.Config, extra config.ExtraConfig, source string, opts sync.ExtraRunOptions) sync.ExtraRun {
	var run sync.ExtraRun
	if cfg == nil || opts.ProjectRoot != "" || !extraScope(cfg) {
		return sync.RunExtraTargets(extra, source, opts)
	}
	path, err := statePath(cfg)
	if err == nil {
		if _, err := os.Stat(path); os.IsNotExist(err) && !opts.DryRun {
			return sync.RunExtraTargets(extra, source, opts)
		}
		err = update(cfg, opts.DryRun, func(m *Manifest, s *State) error {
			if _, owned := s.Extras[extra.Name]; !owned && !(opts.DryRun && m.Extras[extra.Name] != nil) {
				return nil
			}
			if err := sync.CheckSharedSource(source, extra.File); err != nil {
				return err
			}
			if s.Placements[extra.Name] == nil {
				s.Placements[extra.Name] = map[string]string{}
			}
			opts.Placements = s.Placements[extra.Name]
			run = sync.RunExtraTargets(extra, source, opts)
			return nil
		}, nil)
		if err == nil && opts.Placements == nil {
			return sync.RunExtraTargets(extra, source, opts)
		}
	}
	if err != nil {
		run.Targets = append(run.Targets, sync.ExtraTargetRun{Err: err})
	}
	return run
}
