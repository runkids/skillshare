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

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

var (
	ErrExtraNotFound   = errors.New("extra not found")
	ErrExtraExists     = errors.New("extra already exists")
	ErrTargetNotFound  = errors.New("target not found")
	ErrTargetExists    = errors.New("target already exists")
	ErrLastTarget      = errors.New("cannot remove the last target")
	ErrTargetAmbiguous = errors.New("extra has several targets")
)

// kindError reports msg and matches kind through errors.Is.
type kindError struct {
	msg  string
	kind error
}

func (e *kindError) Error() string { return e.msg }
func (e *kindError) Unwrap() error { return e.kind }

// OutsideFolderError means a target path leaves the project folder.
type OutsideFolderError struct{ Path, Folder string }

func (e *OutsideFolderError) Error() string {
	return fmt.Sprintf("target %q leaves the project folder %s; use a path inside it, or a top-level extra to write elsewhere", e.Path, e.Folder)
}

// ExtrasContext tells an edit which project it works on.
type ExtrasContext struct {
	Project string // effective name
	Folder  string // absolute
	cfg     *config.Config
}

// ExtrasEdit changes the extras declared in one project. It receives a copy of
// the raw declaration, so a failed edit leaves the config untouched.
type ExtrasEdit func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error)

// ExtrasOptions controls EditExtras.
type ExtrasOptions struct {
	DryRun bool
	// Prune clears what the edit stops delivering into the project folder
	// before the change is written. Without it the files stay.
	Prune bool
	// Extra is the bare name of the extra the edit is about. It names the
	// extra in a conflict error and, with CreateSource, picks the folder made.
	Extra string
	// CreateSource makes the source folder of Extra after the write.
	CreateSource bool
}

// ExtrasResult is the outcome of EditExtras. Detach lists what Prune cleared.
type ExtrasResult struct {
	Result
	Project string
	Folder  string
	// Before and After are the project's extras as sync sees them, with
	// absolute paths.
	Before, After []config.ExtraConfig
	// Moved reports that something the extras delivered now lands elsewhere
	// or is gone: a target path, file name or source changed.
	Moved bool
}

// ProjectByName returns the declared key of the project whose effective name is name.
func ProjectByName(cfg *config.Config, name string) (string, error) {
	var found []string
	for root, p := range cfg.Projects {
		if p.ProjectName(root) == name {
			found = append(found, root)
		}
	}
	sort.Strings(found)
	switch len(found) {
	case 0:
		return "", fmt.Errorf("%w: %s", ErrNotFound, name)
	case 1:
		return found[0], nil
	default:
		return "", &AmbiguousError{Candidates: found}
	}
}

// LookupExtra returns extra of project as sync sees it, whether or not the
// project's folder exists, with the key the project is declared under.
func LookupExtra(cfg *config.Config, project, extra string) (string, config.ExtraConfig, error) {
	root, err := ProjectByName(cfg, project)
	if err != nil {
		return "", config.ExtraConfig{}, err
	}
	resolved, err := cfg.ProjectExtras(root, cfg.Projects[root])
	if err != nil {
		return root, config.ExtraConfig{}, err
	}
	want := config.ProjectTargetName(project, extra)
	if i := slices.IndexFunc(resolved, func(e config.ExtraConfig) bool { return e.Name == want }); i >= 0 {
		return root, resolved[i], nil
	}
	return root, config.ExtraConfig{}, extraNotFound(project, extra)
}

func extraNotFound(project, extra string) error {
	return &kindError{fmt.Sprintf("extra %q not found in project %s", extra, project), ErrExtraNotFound}
}

// FolderPath returns path as a project extra stores a target: relative to
// folder, with "." for the folder itself. An absolute path inside the folder
// becomes relative; one that leaves it is refused.
func FolderPath(folder, path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("target path is required")
	}
	p := config.ExpandPath(path)
	if filepath.IsAbs(p) {
		rel, err := filepath.Rel(folder, p)
		if err != nil || !filepath.IsLocal(rel) {
			return "", &OutsideFolderError{Path: path, Folder: folder}
		}
		return filepath.ToSlash(rel), nil
	}
	p = filepath.Clean(p)
	if !filepath.IsLocal(p) {
		return "", &OutsideFolderError{Path: path, Folder: folder}
	}
	return filepath.ToSlash(p), nil
}

// TargetPath returns the absolute path a stored or given target path means in folder.
func TargetPath(folder, path string) string {
	p := config.ExpandPath(path)
	if !filepath.IsAbs(p) {
		p = filepath.Join(folder, p)
	}
	return filepath.Clean(p)
}

func targetIndex(folder string, targets []config.ExtraTargetConfig, given string) int {
	want := TargetPath(folder, given)
	return slices.IndexFunc(targets, func(t config.ExtraTargetConfig) bool { return TargetPath(folder, t.Path) == want })
}

// cloneExtras copies extras deeply enough that an edit cannot reach the config.
func cloneExtras(extras []config.ExtraConfig) []config.ExtraConfig {
	out := make([]config.ExtraConfig, len(extras))
	for i, e := range extras {
		e.Targets = slices.Clone(e.Targets)
		for j := range e.Targets {
			e.Targets[j].Include = slices.Clone(e.Targets[j].Include)
			e.Targets[j].Exclude = slices.Clone(e.Targets[j].Exclude)
		}
		out[i] = e
	}
	return out
}

// editable returns the index of extra and gives it the folder target it
// delivers to when it declares none, so a target edit keeps that delivery.
func editable(c ExtrasContext, extras []config.ExtraConfig, name string) (int, error) {
	i := slices.IndexFunc(extras, func(e config.ExtraConfig) bool { return e.Name == name })
	if i < 0 {
		return -1, extraNotFound(c.Project, name)
	}
	if len(extras[i].Targets) == 0 {
		extras[i].Targets = []config.ExtraTargetConfig{{Path: "."}}
	}
	return i, nil
}

// AddExtra declares extra. A directory extra with no source gets its own
// folder under projects/<project>, so two of them never share the project's
// whole folder; a single-file extra keeps the project's default folder. A
// relative source resolves against the extras source.
func AddExtra(extra config.ExtraConfig) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		if err := config.ValidateExtraName(extra.Name); err != nil {
			return nil, err
		}
		if err := config.ValidateExtraNameUnique(extra.Name, extras); err != nil {
			return nil, &kindError{err.Error(), ErrExtraExists}
		}
		if err := c.defaultSource(&extra); err != nil {
			return nil, err
		}
		extra.Targets = slices.Clone(extra.Targets)
		for i := range extra.Targets {
			path, err := FolderPath(c.Folder, extra.Targets[i].Path)
			if err != nil {
				return nil, err
			}
			extra.Targets[i].Path = path
			extra.Targets[i].Normalize()
			if slices.ContainsFunc(extra.Targets[:i], func(t config.ExtraTargetConfig) bool {
				return TargetPath(c.Folder, t.Path) == TargetPath(c.Folder, path)
			}) {
				return nil, &kindError{fmt.Sprintf("target %q is listed twice", path), ErrTargetExists}
			}
		}
		if err := config.ValidateExtraConfig(extra); err != nil {
			return nil, err
		}
		return append(extras, extra), nil
	}
}

// defaultSource gives a new directory extra with no source its folder under
// projects/<project>. It refuses when another project's directory extra already
// reads that folder or one holding it, as a renamed project may.
func (c ExtrasContext) defaultSource(extra *config.ExtraConfig) error {
	if extra.File != "" || extra.Source != "" {
		return nil
	}
	extra.Source = filepath.ToSlash(filepath.Join(config.DefaultProjectExtraSource(c.Project), extra.Name))
	dir := filepath.Join(c.cfg.EffectiveExtrasSource(), extra.Source)
	for _, root := range slices.Sorted(maps.Keys(c.cfg.Projects)) {
		p := c.cfg.Projects[root]
		if p.ProjectName(root) == c.Project {
			continue
		}
		// A project that does not resolve fails the load on its own.
		others, _ := c.cfg.ProjectExtras(root, p)
		for _, other := range others {
			if other.File == "" && ssync.PathInside(other.Source, dir) {
				full := config.ProjectTargetName(c.Project, extra.Name)
				return fmt.Errorf("extra %q: its default source %s overlaps %s, the source of %s; choose another with: skillshare extras init %s --source <folder>", full, dir, other.Source, other.Name, full)
			}
		}
	}
	return nil
}

// RemoveExtra drops the declaration of the named extra.
func RemoveExtra(name string) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i := slices.IndexFunc(extras, func(e config.ExtraConfig) bool { return e.Name == name })
		if i < 0 {
			return nil, extraNotFound(c.Project, name)
		}
		return slices.Delete(extras, i, i+1), nil
	}
}

// RenameExtra changes the name of an extra. It moves nothing: the source and
// the files already delivered stay where they are.
func RenameExtra(from, to string) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i := slices.IndexFunc(extras, func(e config.ExtraConfig) bool { return e.Name == from })
		if i < 0 {
			return nil, extraNotFound(c.Project, from)
		}
		if err := config.ValidateExtraRename(from, to); err != nil {
			return nil, err
		}
		if err := config.ValidateExtraName(to); err != nil {
			return nil, err
		}
		others := slices.DeleteFunc(slices.Clone(extras), func(e config.ExtraConfig) bool { return e.Name == from })
		if err := config.ValidateExtraNameUnique(to, others); err != nil {
			return nil, &kindError{err.Error(), ErrExtraExists}
		}
		extras[i].Name = to
		return extras, nil
	}
}

// AddTarget adds a target to the named extra.
func AddTarget(name string, target config.ExtraTargetConfig) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i, err := editable(c, extras, name)
		if err != nil {
			return nil, err
		}
		path, err := FolderPath(c.Folder, target.Path)
		if err != nil {
			return nil, err
		}
		if targetIndex(c.Folder, extras[i].Targets, path) >= 0 {
			return nil, &kindError{fmt.Sprintf("target already exists: %s", path), ErrTargetExists}
		}
		target.Path = path
		target.Normalize()
		if err := config.ValidateExtraConfig(config.ExtraConfig{Name: name, File: extras[i].File, Targets: []config.ExtraTargetConfig{target}}); err != nil {
			return nil, err
		}
		extras[i].Targets = append(extras[i].Targets, target)
		return extras, nil
	}
}

// RemoveTarget drops one target, given as a path relative to the folder or an
// absolute one. The last target stays: an extra with none delivers to the
// folder itself.
func RemoveTarget(name, given string) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i, err := editable(c, extras, name)
		if err != nil {
			return nil, err
		}
		j := targetIndex(c.Folder, extras[i].Targets, given)
		if j < 0 {
			return nil, &kindError{"target not found: " + given, ErrTargetNotFound}
		}
		if len(extras[i].Targets) == 1 {
			return nil, &kindError{fmt.Sprintf("cannot remove the last target of %q; remove the extra instead", name), ErrLastTarget}
		}
		extras[i].Targets = slices.Delete(extras[i].Targets, j, j+1)
		return extras, nil
	}
}

// UpdateTarget changes one target in place through fn. An empty given means
// the extra's only target.
func UpdateTarget(name, given string, fn func(extra config.ExtraConfig, t *config.ExtraTargetConfig) error) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i, err := editable(c, extras, name)
		if err != nil {
			return nil, err
		}
		j := 0
		switch {
		case given != "":
			if j = targetIndex(c.Folder, extras[i].Targets, given); j < 0 {
				return nil, &kindError{"target not found: " + given, ErrTargetNotFound}
			}
		case len(extras[i].Targets) > 1:
			return nil, &kindError{fmt.Sprintf("extra %q has %d targets; say which one", name, len(extras[i].Targets)), ErrTargetAmbiguous}
		}
		if err := fn(extras[i], &extras[i].Targets[j]); err != nil {
			return nil, err
		}
		return extras, nil
	}
}

// UpdateTargets changes every target of the named extra through fn.
func UpdateTargets(name string, fn func(extra config.ExtraConfig, t *config.ExtraTargetConfig) error) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i, err := editable(c, extras, name)
		if err != nil {
			return nil, err
		}
		for j := range extras[i].Targets {
			if err := fn(extras[i], &extras[i].Targets[j]); err != nil {
				return nil, fmt.Errorf("target %s: %w", extras[i].Targets[j].Path, err)
			}
		}
		return extras, nil
	}
}

// ReplaceTarget swaps one target for next, which may point elsewhere.
func ReplaceTarget(name, given string, next config.ExtraTargetConfig) ExtrasEdit {
	return func(c ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
		i, err := editable(c, extras, name)
		if err != nil {
			return nil, err
		}
		j := targetIndex(c.Folder, extras[i].Targets, given)
		if j < 0 {
			return nil, &kindError{"target not found: " + given, ErrTargetNotFound}
		}
		path := next.Path
		// A path left as it was is not checked again: a target the project
		// already declares outside its folder stays editable.
		if TargetPath(c.Folder, path) != TargetPath(c.Folder, extras[i].Targets[j].Path) {
			if path, err = FolderPath(c.Folder, next.Path); err != nil {
				return nil, err
			}
		}
		for k, t := range extras[i].Targets {
			if k != j && TargetPath(c.Folder, t.Path) == TargetPath(c.Folder, path) {
				return nil, &kindError{"target already exists: " + path, ErrTargetExists}
			}
		}
		next.Path = path
		next.Normalize()
		if err := config.ValidateExtraConfig(config.ExtraConfig{Name: name, File: extras[i].File, Targets: []config.ExtraTargetConfig{next}}); err != nil {
			return nil, err
		}
		extras[i].Targets[j] = next
		return extras, nil
	}
}

// EditExtras changes the extras declared in the project named project and
// saves the project where it is declared, config.yaml or this machine's
// registry. The result is checked like any project edit, plus the ownership and
// import checks extras get; with opts.Prune, what the edit stops delivering is
// cleared from the folder before the change is written. A failed check leaves
// both as they were; a failed clear or save can leave some targets cleared
// while the declaration stays, and the next sync delivers them again.
func (s *Service) EditExtras(project string, opts ExtrasOptions, edit ExtrasEdit) (ExtrasResult, error) {
	cfg, err := s.load()
	if err != nil {
		return ExtrasResult{}, err
	}
	root, err := ProjectByName(cfg, project)
	if err != nil {
		return ExtrasResult{}, err
	}
	entry := cfg.Projects[root]
	out := ExtrasResult{Project: entry.ProjectName(root), Folder: config.ExpandPath(root)}
	if out.Before, err = cfg.ProjectExtras(root, entry); err != nil {
		return out, err
	}
	extras, err := edit(ExtrasContext{Project: out.Project, Folder: out.Folder, cfg: cfg}, cloneExtras(entry.Extras))
	if err != nil {
		return out, err
	}
	entry.Extras = extras
	if out.After, err = cfg.ProjectExtras(root, entry); err != nil {
		return out, err
	}
	out.Moved = len(departing(out.Before, out.After)) > 0

	var focus []string
	if opts.Extra != "" {
		focus = []string{config.ProjectTargetName(out.Project, opts.Extra)}
	}
	var report DetachReport
	out.Result, err = s.Put(root, entry, PutOptions{DryRun: opts.DryRun, Before: func(_, expanded *config.Config) error {
		if err := expanded.ValidateExtras(focus...); err != nil {
			return err
		}
		if opts.Prune {
			// Compared with every extra left, so what another extra still
			// delivers to the same place stays.
			return clearDepartingDeliveries(out.Before, expanded.EffectiveExtras(), opts.DryRun, &report)
		}
		return nil
	}})
	if opts.Prune {
		out.Detach = &report
	}
	if err != nil || opts.DryRun {
		return out, err
	}
	if !opts.Prune {
		forgetDepartingFiles(out.Before, out.Result.Expanded.EffectiveExtras())
	}
	if opts.CreateSource {
		want := config.ProjectTargetName(out.Project, opts.Extra)
		if i := slices.IndexFunc(out.After, func(e config.ExtraConfig) bool { return e.Name == want }); i >= 0 {
			if err := os.MkdirAll(out.After[i].Source, 0755); err != nil {
				return out, fmt.Errorf("failed to create extras source directory: %w", err)
			}
		}
	}
	return out, nil
}

type delivery struct {
	extra  config.ExtraConfig
	target config.ExtraTargetConfig
	key    string
}

// deliveries lists what each target puts in the folder. The key is the source
// it comes from and the path it lands on, so a rename that keeps both is no
// departure, and an extra sharing a folder with another is not mistaken for it.
func deliveries(extras []config.ExtraConfig) []delivery {
	var out []delivery
	for _, extra := range extras {
		for _, t := range extra.Targets {
			path := t.Path
			if extra.File != "" {
				path = filepath.Join(path, cmp.Or(t.As, extra.File))
			}
			out = append(out, delivery{extra, t, strings.Join([]string{filepath.Clean(extra.Source), extra.File, filepath.Clean(path)}, "\x00")})
		}
	}
	return out
}

func departing(before, after []config.ExtraConfig) []delivery {
	kept := map[string]bool{}
	for _, d := range deliveries(after) {
		kept[d.key] = true
	}
	var out []delivery
	for _, d := range deliveries(before) {
		if !kept[d.key] {
			out = append(out, d)
		}
	}
	return out
}

// clearDepartingDeliveries takes out what the extras in before delivered and
// no extra in after delivers, as extras remove-target --prune does.
func clearDepartingDeliveries(before, after []config.ExtraConfig, dryRun bool, report *DetachReport) error {
	var errs []string
	for _, d := range departing(before, after) {
		errs = append(errs, clearExtraDelivery(d.extra, d.target, dryRun, report)...)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: extras: %s", ErrDetach, strings.Join(errs, "; "))
	}
	return nil
}

// forgetDepartingFiles drops the restore point of each single-file target the
// edit detached without clearing, so a later attach records afresh.
func forgetDepartingFiles(before, after []config.ExtraConfig) {
	for _, d := range departing(before, after) {
		if d.extra.File != "" {
			ssync.ForgetExtraTarget(ssync.NewExtraFile(d.extra.Source, d.extra.File, d.target.Path, d.target.As, d.target.Mode))
		}
	}
}
