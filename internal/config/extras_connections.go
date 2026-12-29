package config

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ExtraTargetConflict identifies another shared file holding the target.
type ExtraTargetConflict struct {
	Name   string
	Target string
}

func (e *ExtraTargetConflict) Error() string {
	return fmt.Sprintf("%s uses shared file %q; only import can hold more than one shared file", e.Target, e.Name)
}

// ValidateImportMode is shared by CLI configuration and instruction API changes.
func ValidateImportMode(mode, name string, supportsImport bool) error {
	if mode == "import" && !supportsImport {
		return fmt.Errorf("%s does not read @import lines", name)
	}
	return nil
}

// ExtraDirectoryCheck guards both configured targets and nested output
// folders. A directory link can be created earlier in the same sync.
// With replaceDir, the entire directory tree would be replaced.
type ExtraDirectoryCheck func(name, dir string, replaceDir bool) error

// NewExtraDirectoryCheck records each protected directory once per pass.
// File identity also catches aliases on case-insensitive volumes.
func NewExtraDirectoryCheck(extras []ExtraConfig, sourceDir func(ExtraConfig) string, targetDir func(string) string) ExtraDirectoryCheck {
	if len(extras) < 2 {
		return func(string, string, bool) error { return nil }
	}
	type root struct {
		name, path string
		info       os.FileInfo
	}
	var roots []root
	add := func(name, path string) {
		info, _ := os.Stat(path)
		roots = append(roots, root{name, sourcewalk.Canonical(path), info})
	}
	for _, e := range extras {
		if e.File != "" {
			continue
		}
		add(e.Name, sourceDir(e))
		for _, t := range e.Targets {
			if t.EffectiveMode() == "symlink" {
				add(e.Name, targetDir(t.Path))
			}
		}
	}
	return func(name, dir string, replaceDir bool) error {
		if len(roots) == 0 {
			return nil
		}
		// Follow a dangling link too: another extra may create its destination.
		dest, err := utils.ProjectWritePath(dir, "")
		if err != nil {
			return err
		}
		if replaceDir {
			for _, r := range roots {
				if r.name != name && within(r.path, dest) {
					return fmt.Errorf("extra %q: cannot replace %s containing the source or directory link of extra %q", name, dir, r.name)
				}
			}
		}
		for path := sourcewalk.Canonical(dest); ; path = filepath.Dir(path) {
			info, _ := os.Stat(path)
			for _, r := range roots {
				if r.name != name && (utils.PathsEqual(path, r.path) || info != nil && r.info != nil && os.SameFile(info, r.info)) {
					return fmt.Errorf("extra %q: target %s points into the source of extra %q; choose a different target folder", name, dir, r.name)
				}
			}
			if path == filepath.Dir(path) {
				return nil
			}
		}
	}
}

// ValidateExtraConnections checks ownership before any target is written. A
// link/copy owns the whole file; imports may share only with other imports.
func ValidateExtraConnections(extras []ExtraConfig, sourceDir func(ExtraConfig) string, targetDir func(string) string, focus ...string) error {
	type owner struct{ name, mode string }
	owners := map[string]owner{}
	for _, extra := range extras {
		if !needsExtraValidation(extra) {
			continue
		}
		if err := ValidateExtraConfig(extra); err != nil {
			return err
		}
		if extra.File == "" {
			continue
		}
		for _, target := range extra.Targets {
			as := target.As
			if as == "" {
				as = extra.File
			}
			dir := targetDir(target.Path)
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				dir = real
			}
			file := filepath.Clean(filepath.Join(dir, as))
			if old, ok := owners[file]; ok && old.name != extra.Name && (!ManagedExtraMode(old.mode) || !ManagedExtraMode(target.Mode)) {
				name := old.name
				if len(focus) > 0 && name == focus[0] {
					name = extra.Name
				}
				return &ExtraTargetConflict{Name: name, Target: file}
			}
			owners[file] = owner{extra.Name, target.Mode}
			// Modes that edit the target in place would write through a link into
			// another extra's source.
			if ManagedExtraMode(target.Mode) {
				if name := ExtraSourceAt(extras, file, sourceDir); name != "" && name != extra.Name {
					return &ExtraTargetConflict{Name: name, Target: file}
				}
			}
		}
	}
	check := NewExtraDirectoryCheck(extras, sourceDir, targetDir)
	for _, e := range extras {
		for _, t := range e.Targets {
			if err := check(e.Name, targetDir(t.Path), false); err != nil {
				return err
			}
		}
	}
	return nil
}

// ExtraSourceAt names the shared source a target resolves to, including chains
// of user-created links and custom extra sources.
func ExtraSourceAt(extras []ExtraConfig, file string, sourceDir func(ExtraConfig) string) string {
	dest, err := filepath.EvalSymlinks(file)
	if err != nil {
		return ""
	}
	for _, extra := range extras {
		if extra.File == "" {
			continue
		}
		src, err := filepath.EvalSymlinks(filepath.Join(sourceDir(extra), extra.File))
		if err == nil && filepath.Clean(src) == filepath.Clean(dest) {
			return extra.Name
		}
	}
	return ""
}

// ValidateExtras checks file ownership and import support in global mode,
// across top-level extras and those declared in projects.
func (c *Config) ValidateExtras(focus ...string) error {
	for _, extra := range c.Extras {
		if err := ValidateGlobalExtraSource(extra); err != nil {
			return err
		}
	}
	source := func(e ExtraConfig) string {
		return ResolveExtrasSourceDir(e, c.EffectiveExtrasSource(), c.EffectiveSkillsSource())
	}
	extras := c.EffectiveExtras()
	if err := ValidateExtraConnections(extras, source, ExpandPath, focus...); err != nil {
		return err
	}
	if err := c.validateProjectExtraSources(source, focus...); err != nil {
		return err
	}
	if err := validateExtrasImportSupport(c.Extras, c.Targets, false, "", ExpandPath, c.savedImports); err != nil {
		return err
	}
	// A project's extras land in its folder, so they meet its project-relative
	// instruction paths, not the global ones.
	for _, root := range slices.Sorted(maps.Keys(c.Projects)) {
		inner, _ := c.ProjectExtras(root, c.Projects[root])
		if err := validateExtrasImportSupport(inner, nil, true, ExpandPath(root), ExpandPath, nil); err != nil {
			return err
		}
	}
	return nil
}

// validateProjectExtraSources refuses a top-level directory extra whose
// source folder holds a project extra's source, since syncing it would deliver
// that project's files too. Every declared project counts, its folder present
// or not, so the check agrees across machines.
func (c *Config) validateProjectExtraSources(source func(ExtraConfig) string, focus ...string) error {
	for _, root := range slices.Sorted(maps.Keys(c.Projects)) {
		// A project that does not resolve fails the load on its own.
		inner, _ := c.ProjectExtras(root, c.Projects[root])
		for _, pe := range inner {
			for _, top := range c.Extras {
				if top.File != "" || len(focus) > 0 && !slices.Contains(focus, top.Name) && !slices.Contains(focus, pe.Name) {
					continue
				}
				outer := filepath.Clean(source(top))
				if dir := filepath.Clean(source(pe)); utils.PathsEqual(dir, outer) || utils.PathHasPrefix(dir, outer+string(filepath.Separator)) {
					return fmt.Errorf("extra %q: its source %s holds %s, the source of %s; rename the extra or set its source", top.Name, outer, dir, pe.Name)
				}
			}
		}
	}
	return nil
}

// ValidateExtras checks file ownership and import support in project mode.
func (c *ProjectConfig) ValidateExtras(root string, focus ...string) error {
	for _, e := range c.Extras {
		if err := ValidateProjectExtraSource(e.Source); err != nil {
			return fmt.Errorf("extra %q: %w", e.Name, err)
		}
	}
	source := func(e ExtraConfig) string {
		return ResolveExtrasSourceDirProject(e, c.EffectiveExtrasSource(root), root)
	}
	target := func(p string) string {
		p = ExpandPath(p)
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(root, p)
	}
	if err := ValidateExtraConnections(c.Extras, source, target, focus...); err != nil {
		return err
	}
	targets := map[string]TargetConfig{}
	for _, t := range c.Targets {
		targets[t.Name] = TargetConfig{Instructions: t.Instructions}
	}
	return validateExtrasImportSupport(c.Extras, targets, true, root, target, nil)
}

// extraTargetFile is the file a single-file extra writes at a target.
func extraTargetFile(extra ExtraConfig, target ExtraTargetConfig, targetDir func(string) string) string {
	as := target.As
	if as == "" {
		as = extra.File
	}
	return filepath.Clean(filepath.Join(targetDir(target.Path), as))
}

// importFiles are the files that extras already fill in import mode.
func importFiles(extras []ExtraConfig) map[string]bool {
	files := map[string]bool{}
	for _, extra := range extras {
		for _, target := range extra.Targets {
			if extra.File != "" && target.Mode == "import" {
				files[extraTargetFile(extra, target, ExpandPath)] = true
			}
		}
	}
	return files
}

// validateExtrasImportSupport refuses import mode for a file whose tool does not read
// @import lines. A tool's folder variable must not stop a saved config from syncing, so
// with the variable set neither its folder nor the tool's own one refuses an import that
// is saved. An import that is not in saved, so being added, is refused in both folders.
func validateExtrasImportSupport(extras []ExtraConfig, targets map[string]TargetConfig, project bool, root string, targetDir func(string) string, saved map[string]bool) error {
	// Include known tools even when their skills target is not configured.
	known := DefaultTargets()
	for name, tc := range targets {
		known[name] = tc
	}
	// PI_CODING_AGENT_DIR gives Pi and OMP one file, and only OMP reads imports there. The
	// one that is not configured must not refuse for the other, and adding it later must not
	// stop an import saved until then.
	readsImports := map[string]bool{}
	for name, tc := range known {
		if it, ok := TargetInstructions(name, tc, project); ok && it.Import && !project {
			readsImports[filepath.Clean(it.Path)] = true
		}
	}
	for name, tc := range known {
		it, ok := TargetInstructions(name, tc, project)
		if !ok {
			continue
		}
		_, configured := targets[name]
		file := it.Path
		if project && !filepath.IsAbs(file) {
			file = filepath.Join(root, file)
		}
		own := file
		if !project {
			own = ownInstructionsPath(name, tc, file)
		}
		for _, extra := range extras {
			if extra.File == "" {
				continue
			}
			for _, target := range extra.Targets {
				dest := extraTargetFile(extra, target, targetDir)
				if readsImports[dest] && (!configured || saved[dest]) {
					continue
				}
				inOwn, inCurrent := dest == filepath.Clean(own), dest == filepath.Clean(file)
				if inOwn && inCurrent || !saved[dest] && (inOwn || inCurrent) {
					if err := ValidateImportMode(target.Mode, name, it.Import); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// needsExtraValidation reports whether an extra sets anything beyond a plain
// folder sync (single-file settings or file filters), which ValidateExtraConfig
// must then check before sync.
func needsExtraValidation(extra ExtraConfig) bool {
	if extra.File != "" {
		return true
	}
	for _, target := range extra.Targets {
		if target.As != "" || ManagedExtraMode(target.Mode) || len(target.Include) > 0 || len(target.Exclude) > 0 {
			return true
		}
	}
	return false
}
