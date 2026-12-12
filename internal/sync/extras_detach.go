package sync

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
	"slices"
	"strings"
)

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

// ClearDepartingExtras takes out what the extras in before delivered and
// no extra in after delivers, as extras remove-target --prune does.
func ClearDepartingExtras(before, after []config.ExtraConfig, dryRun bool, report *DetachReport) error {
	var errs []string
	for _, d := range departing(before, after) {
		errs = append(errs, clearExtraDelivery(d.extra, d.target, dryRun, report)...)
	}
	if len(errs) > 0 {
		return fmt.Errorf("extras: %s", strings.Join(errs, "; "))
	}
	return nil
}

// clearExtraDelivery takes out what one target of an extra put in its folder
// and adds it to report, returning each failure. A dry run only lists the
// targets that exist.
func clearExtraDelivery(extra config.ExtraConfig, target config.ExtraTargetConfig, dryRun bool, report *DetachReport) []string {
	if dryRun {
		return previewExtraDelivery(extra, target, report)
	}
	mode := target.Mode
	if target.Extension != "" {
		// An extension implies copy mode, as sync resolves it.
		var err error
		if mode, err = ResolveExtensionMode(mode); err != nil {
			return []string{fmt.Sprintf("%s: %v", target.Path, err)}
		}
	}
	var managed map[string]bool
	if extra.File == "" && EffectiveMode(mode) == "copy" {
		extensionsDir := filepath.Join(filepath.Dir(config.ConfigPath()), "extensions")
		files, err := ManagedExtraTargetFiles(target, extra.Source, extensionsDir)
		if err != nil {
			return []string{err.Error()}
		}
		managed = files
	}
	pruned, retained, errs := ClearExtraTarget(extra.File, extra.Source, target.Path, target.As, mode, managed)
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

func previewExtraDelivery(extra config.ExtraConfig, target config.ExtraTargetConfig, report *DetachReport) []string {
	path := target.Path
	if extra.File != "" {
		path = filepath.Join(target.Path, cmp.Or(target.As, extra.File))
	}
	if info, err := os.Lstat(path); err == nil {
		if extra.File == "" && target.Mode == "symlink" && !LinksTo(path, extra.Source) {
			report.Retained = append(report.Retained, path)
			return nil
		}
		if extra.File != "" && !isContentBlockMode(target.Mode) && target.Mode != "import" {
			f := NewExtraFile(extra.Source, extra.File, target.Path, target.As, target.Mode)
			owned, drift := extraRestoreOwnership(f, info)
			if !owned && !drift {
				return nil
			}
		}
		if extra.File != "" && (isContentBlockMode(target.Mode) || target.Mode == "import") {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return []string{readErr.Error()}
			}
			f := NewExtraFile(extra.Source, extra.File, target.Path, target.As, target.Mode)
			if target.Mode == "import" && malformedImportBlock(string(data)) {
				return []string{fmt.Sprintf("%s has a damaged managed import block; restore or repair it before syncing", f.Target)}
			}
			if isContentBlockMode(target.Mode) {
				if _, err := f.findContentBlock(strings.Split(string(data), "\n")); err != nil {
					return []string{err.Error()}
				}
			}
		}
		report.Removed = append(report.Removed, path)
	}
	return nil
}

// DepartingExtraCount reports deliveries that no longer apply.
func DepartingExtraCount(before, after []config.ExtraConfig) int {
	return len(departing(before, after))
}

// ForgetDepartingExtras drops restore points for deliveries left in place.
func ForgetDepartingExtras(before, after []config.ExtraConfig) {
	for _, d := range departing(before, after) {
		if d.extra.File != "" {
			ForgetExtraTarget(NewExtraFile(d.extra.Source, d.extra.File, d.target.Path, d.target.As, d.target.Mode))
		}
	}
}

// DetachSharedExtras clears recorded shared deliveries that are no longer effective.
func DetachSharedExtras(cfg *config.Config, dryRun bool, selected ...string) (DetachReport, error) {
	var report DetachReport
	if err := cfg.SharedFileErr(); err != nil {
		return report, err
	}
	records, err := cfg.SharedPlacements()
	if err != nil {
		return report, err
	}
	var current []config.ExtraConfig
	for _, e := range cfg.EffectiveExtras() {
		e.Source, e.Targets = config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource()), slices.Clone(e.Targets)
		for i := range e.Targets {
			e.Targets[i].Path = config.ExpandPath(e.Targets[i].Path)
		}
		current = append(current, e)
	}
	var remaining []config.SharedPlacement
	var errs []error
	for _, record := range records {
		if (len(selected) > 0 && selected[0] != "" && record.Extra.Name != selected[0]) || len(record.Extra.Targets) != 1 || len(departing([]config.ExtraConfig{record.Extra}, current)) == 0 {
			remaining = append(remaining, record)
			continue
		}
		target := record.Extra.Targets[0]
		var failures []string
		if record.Extra.File == "" && EffectiveMode(target.Mode) != "symlink" {
			failures = detachPlaced(target.Path, record.Extra.Source, record.Placed, dryRun, &report)
		} else {
			var f ExtraFile
			var drift bool
			if record.Extra.File != "" {
				f = NewExtraFile(record.Extra.Source, record.Extra.File, target.Path, target.As, target.Mode)
				drift = PreviewRestoreExtraTarget(f).Drift
			}
			failures = clearExtraDelivery(record.Extra, target, dryRun, &report)
			if drift && len(failures) == 0 {
				report.Retained = append(report.Retained, retainedDriftPath(f, dryRun))
			}
		}
		if len(failures) != 0 {
			remaining = append(remaining, record)
			errs = append(errs, fmt.Errorf("extras: %s", strings.Join(failures, "; ")))
		}
	}
	if !dryRun && len(remaining) != len(records) {
		if err := cfg.SaveSharedPlacements(remaining); err != nil {
			errs = append(errs, err)
		}
	}
	return report, errors.Join(errs...)
}

func retainedDriftPath(f ExtraFile, dryRun bool) string {
	dir := filepath.Join(extraBackupDir(f.Target), "drift")
	if dryRun && freshExtraDrift(f) {
		return dir
	}
	names := extraBackupNames(dir)
	if len(names) > 0 {
		return filepath.Join(dir, names[len(names)-1])
	}
	return dir
}

func freshExtraDrift(f ExtraFile) bool {
	if isContentBlockMode(f.Mode) {
		data, _ := os.ReadFile(f.Target)
		block, _ := f.findContentBlock(strings.Split(string(data), "\n"))
		return block != nil && contentBlockHash(block.body) != block.hash
	}
	if f.Mode == "import" {
		return false
	}
	info, _ := os.Lstat(f.Target)
	_, fresh := extraRestoreOwnership(f, info)
	return fresh
}

func detachPlaced(path, source string, placed map[string]string, dryRun bool, report *DetachReport) []string {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return []string{err.Error()}
	}
	if !info.IsDir() {
		for name := range placed {
			report.Retained = append(report.Retained, filepath.Join(path, name))
		}
		return nil
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return []string{err.Error()}
	}
	defer root.Close()
	var failures []string
	for name, want := range placed {
		full := filepath.Join(path, name)
		// The root refuses a name that leaves the folder, also through a parent
		// replaced by a link, so such a name is kept and listed.
		info, e := root.Lstat(name)
		if os.IsNotExist(e) {
			continue
		}
		removable := e == nil && want == "" && info.Mode()&os.ModeSymlink != 0 && PrunableLink(full, source)
		if e == nil && want != "" && info.Mode().IsRegular() {
			hash, err := utils.FileHash(full)
			removable = err == nil && hash == want
		}
		if !removable {
			report.Retained = append(report.Retained, full)
			continue
		}
		if !dryRun {
			if e = root.Remove(name); e != nil {
				failures = append(failures, e.Error())
				continue
			}
			cleanEmptyParents(filepath.Dir(full), path)
		}
		report.Removed = append(report.Removed, full)
	}
	return failures
}

// SharedPlacements holds this machine's shared delivery inventory for a sync.
type SharedPlacements struct {
	cfg     *config.Config
	records []config.SharedPlacement
	shared  map[string]bool
}

// LoadSharedPlacements loads the inventory and effective shared names.
func LoadSharedPlacements(cfg *config.Config) (*SharedPlacements, error) {
	records, err := sharedRecords(cfg)
	if err != nil {
		return nil, err
	}
	p := &SharedPlacements{cfg: cfg, records: records, shared: make(map[string]bool)}
	for _, e := range cfg.SharedExtras() {
		p.shared[e.Name] = true
	}
	return p, nil
}

func sharedRecords(cfg *config.Config) ([]config.SharedPlacement, error) {
	if len(cfg.SharedExtras()) == 0 {
		return nil, nil
	}
	return cfg.SharedPlacements()
}

func (p *SharedPlacements) tracks(extra config.ExtraConfig) bool {
	return p != nil && p.shared[extra.Name]
}

// Record stores a target as actually placed, merging previously recorded entries.
func (p *SharedPlacements) Record(extra config.ExtraConfig, source string, tr ExtraTargetRun) error {
	if !p.tracks(extra) || tr.Result == nil {
		return nil
	}
	extra.Source = source
	target := tr.Target
	target.Path, target.Mode = tr.Path, tr.Mode
	extra.Targets = []config.ExtraTargetConfig{target}
	key := deliveries([]config.ExtraConfig{extra})[0].key
	index := slices.IndexFunc(p.records, func(record config.SharedPlacement) bool {
		ds := deliveries([]config.ExtraConfig{record.Extra})
		return len(ds) == 1 && ds[0].key == key
	})
	next := config.SharedPlacement{Extra: extra}
	if index >= 0 {
		next.Placed = maps.Clone(p.records[index].Placed)
	}
	for _, name := range tr.Result.Placed {
		path := filepath.Join(tr.Path, name)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		hash := ""
		if info.Mode().IsRegular() {
			hash, err = utils.FileHash(path)
			if err != nil {
				return err
			}
		} else if info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("placed path %s is neither a file nor a link", path)
		}
		if next.Placed == nil {
			next.Placed = make(map[string]string)
		}
		next.Placed[name] = hash
	}
	if index >= 0 && reflect.DeepEqual(p.records[index], next) {
		return nil
	}
	records := slices.Clone(p.records)
	if index < 0 {
		records = append(records, next)
	} else {
		records[index] = next
	}
	if err := p.cfg.SaveSharedPlacements(records); err != nil {
		return err
	}
	p.records = records
	return nil
}

// yieldToAgents marks tr as skipped because the agents sync manages its folder,
// and relinquishes the shared placements of the agents that sync delivers. A
// failure to save the relinquished records fails the target instead.
func (p *SharedPlacements) yieldToAgents(extra config.ExtraConfig, source string, tr ExtraTargetRun, dryRun bool) ExtraTargetRun {
	tr.SkippedBy = config.AgentsExtraName
	if err := p.relinquishAgents(extra, source, tr.Path, dryRun); err != nil {
		tr.SkippedBy, tr.Err = "", fmt.Errorf("failed to release shared placements: %w", err)
	}
	return tr
}

// relinquishAgents releases agent links to native sync. Copies remain recorded
// because native sync may skip them, leaving the extra responsible for detach.
func (p *SharedPlacements) relinquishAgents(extra config.ExtraConfig, source, path string, dryRun bool) error {
	if dryRun || !p.tracks(extra) {
		return nil
	}
	extra.Source, extra.Targets = source, []config.ExtraTargetConfig{{Path: path}}
	key := deliveries([]config.ExtraConfig{extra})[0].key
	index := slices.IndexFunc(p.records, func(record config.SharedPlacement) bool {
		ds := deliveries([]config.ExtraConfig{record.Extra})
		return len(ds) == 1 && ds[0].key == key
	})
	agents, err := (resource.AgentKind{}).Discover(source)
	if index < 0 || err != nil {
		return err
	}
	next := config.SharedPlacement{Extra: p.records[index].Extra, Placed: maps.Clone(p.records[index].Placed)}
	for _, agent := range agents {
		if next.Placed[agent.FlatName] == "" {
			delete(next.Placed, agent.FlatName)
		}
	}
	if len(next.Placed) == len(p.records[index].Placed) {
		return nil
	}
	records := slices.Clone(p.records)
	if len(next.Placed) == 0 {
		records = slices.Delete(records, index, index+1)
	} else {
		records[index] = next
	}
	if err := p.cfg.SaveSharedPlacements(records); err != nil {
		return err
	}
	p.records = records
	return nil
}
