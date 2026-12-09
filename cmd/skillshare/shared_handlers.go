package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	syncer "skillshare/internal/sync"
	"skillshare/internal/ui"
)

func runShared(o sharedOptions) error {
	local := config.ReadOnlyConfigPath()
	start := time.Now()
	if o.action == "status" {
		cfg, err := config.LoadReadOnlyPath(local)
		if err != nil {
			return err
		}
		return renderSharedStatus(cfg, o.json)
	}
	var err error
	var change *config.SharedChange
	sharedPath := ""
	switch o.action {
	case "init":
		sharedPath = o.path
		change, err = config.PrepareSharedInit(local, sharedPath, o.move)
	case "add":
		change, err = config.PrepareSharedAdd(local, o.name)
	case "localize":
		change, err = config.PrepareSharedLocalize(local, o.name)
	case "skip":
		change, err = config.PrepareSharedSkip(local, o.name, false)
	case "unskip":
		change, err = config.PrepareSharedSkip(local, o.name, true)
	}
	var plan *syncer.SharedCopyPlan
	if err == nil {
		plan, err = syncer.PlanSharedCopies(change.Copies)
	}
	if err == nil {
		if o.action == "init" {
			inside, e := config.PathInGitRoot(change.GitRoot, change.SharedPath)
			if e != nil || !inside {
				ui.Warning("files do not travel: %s", change.SharedPath)
			}
		}
		if o.action == "add" || o.action == "init" {
			root, _ := filepath.Abs(change.GitRoot)
			for _, source := range change.MovedSources {
				inside, e := config.PathInGitRoot(root, source)
				if e != nil || !inside {
					ui.Warning("files do not travel: %s", source)
				}
			}
		}
		for _, warning := range change.Warnings {
			ui.Warning("%s", warning)
		}
		for _, line := range plan.Lines() {
			fmt.Println(line)
		}
		sharedPath = change.SharedPath
		if sharedPath != "" {
			fmt.Printf("Shared file: %s\n", sharedPath)
		}
		fmt.Printf("Config: %s\n", local)
		if !o.dryRun {
			restoreStarted := false
			err = applySharedChange(local, o, change, plan, &restoreStarted)
			if err != nil && restoreStarted {
				err = fmt.Errorf("%w; run skillshare sync extras to restore deliveries", err)
			}
		} else {
			ui.DryRun()
		}
		if err == nil && !o.dryRun {
			ui.Next("skillshare sync extras", "Sync extras")
		}
	}
	if !o.dryRun {
		e := oplog.NewEntry("shared-"+o.action, statusFromErr(err), time.Since(start))
		e.Args = map[string]any{"kind": "extras", "name": o.name}
		if o.action == "init" {
			e.Args["path"] = sharedPath
			e.Args["move"] = o.move
		}
		if err != nil {
			e.Message = err.Error()
		}
		limit := logMaxEntries()
		_ = oplog.WriteWithLimit(local, oplog.OpsFile, e, limit)
	}
	return err
}

// applySharedChange places the moved extras so their deliveries are recorded
// before the command returns.
func applySharedChange(local string, o sharedOptions, change *config.SharedChange, plan *syncer.SharedCopyPlan, restoreStarted *bool) error {
	names := change.Moved
	err := change.Apply(plan.Apply, func() error {
		return restoreSharedDeliveries(local, o, change.Restores, &names, restoreStarted)
	})
	if err != nil || len(names) == 0 {
		return err
	}
	cfg, err := config.LoadReadOnlyPath(local)
	if err != nil {
		return err
	}
	if err := cfg.SharedFileErr(); err != nil {
		return err
	}
	placements, err := syncer.LoadSharedPlacements(cfg)
	if err != nil {
		return err
	}
	var extras []config.ExtraConfig
	for _, extra := range cfg.EffectiveExtras() {
		if slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, extra.Name) }) {
			extras = append(extras, extra)
		}
	}
	_, err = runExtrasSyncEntries(extras, func(e config.ExtraConfig) string {
		return config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
	}, false, false, "", collectAgentTargetPathsGlobal(cfg), placements, true)
	return err
}

func renderSharedStatus(cfg *config.Config, jsonOutput bool) error {
	status := cfg.SharedFileStatus()
	entries := cfg.SharedEntries()
	if entries == nil {
		entries = []config.SharedEntry{}
	}
	warnings := []string{}
	skips := []string{}
	pathname := ""
	var unavailable *config.SharedFileUnavailable
	if status != nil {
		pathname = status.Path
		unavailable = status.Unavailable
		warnings = append(warnings, status.Warnings...)
	}
	if cfg.Shared != nil {
		skips = append(skips, cfg.Shared.Skip.Extras...)
	}
	extensionWarnings := []string{}
	seen := map[string]bool{}
	applied := map[string]bool{}
	for _, entry := range entries {
		if entry.Origin != "skipped" {
			applied[strings.ToLower(entry.Name)] = true
		}
	}
	for _, e := range append(append([]config.ExtraConfig{}, cfg.Extras...), cfg.SharedDeclarations()...) {
		name := strings.ToLower(e.Name)
		if seen[name] || !applied[name] {
			continue
		}
		seen[name] = true
		for _, t := range e.Targets {
			if t.Extension != "" && !config.IsExtensionPath(t.Extension) {
				if _, err := os.Stat(filepath.Join(globalExtensionsDir(), t.Extension)); err != nil {
					extensionWarnings = append(extensionWarnings, fmt.Sprintf("extension %q not found for extra %s", t.Extension, e.Name))
				}
			}
		}
	}
	warnings = append(warnings, extensionWarnings...)
	if jsonOutput {
		return writeJSON(struct {
			Path        string                        `json:"path"`
			Unavailable *config.SharedFileUnavailable `json:"unavailable,omitempty"`
			Entries     []config.SharedEntry          `json:"entries"`
			Skip        []string                      `json:"skip"`
			Warnings    []string                      `json:"warnings"`
		}{pathname, unavailable, entries, skips, warnings})
	}
	printSharedFileStatus(cfg)
	if status == nil && len(entries) == 0 {
		ui.Info("No shared file; run skillshare shared init")
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name)
	}
	width := ui.RowWidth(names...)
	for _, e := range entries {
		ui.Row(ui.MarkNone, e.Name, e.Origin, width)
	}
	for _, warning := range extensionWarnings {
		ui.Warning("%s", warning)
	}
	return nil
}

// restoreSharedDeliveries preserves targets owned by native agents sync.
func restoreSharedDeliveries(local string, o sharedOptions, restores []config.SharedCopy, names *[]string, started *bool) error {
	cfg, err := config.LoadReadOnlyPath(local)
	if err != nil {
		return err
	}
	agents := collectAgentTargetPathsGlobal(cfg)
	for _, c := range restores {
		if c.Extra.Name == "" {
			continue
		}
		*started = true
		if o.action == "localize" {
			*names = append(*names, c.Extra.Name)
		}
		extra := c.Extra
		extra.Targets = slices.DeleteFunc(slices.Clone(extra.Targets), func(t config.ExtraTargetConfig) bool {
			return extra.Name == config.AgentsExtraName && agents[filepath.Clean(canonicalExtraTargetPath(modeGlobal, "", t.Path))]
		})
		if extra.File != "" {
			if _, err := syncer.RestoreExtraFileTargets(extra, c.From, func(p string) string { return canonicalExtraTargetPath(modeGlobal, "", p) }); err != nil {
				return err
			}
		} else {
			for _, target := range extra.Targets {
				if target.Extension != "" || (target.Mode != "" && target.Mode != "merge" && target.Mode != "symlink") {
					continue
				}
				_, _, errs := syncer.ClearExtraTarget("", c.From, canonicalExtraTargetPath(modeGlobal, "", target.Path), "", target.Mode, nil)
				if len(errs) > 0 {
					return fmt.Errorf("%s", strings.Join(errs, "; "))
				}
			}
		}
	}
	return nil
}
