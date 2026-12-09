package main

import (
	"fmt"
	"os"
	"path/filepath"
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
		if o.action == "add" || (o.action == "init" && o.move) {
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
			err = change.Apply(plan.Apply, func() error {
				if o.action != "add" && o.action != "init" && o.action != "localize" {
					return nil
				}
				for _, c := range change.Copies {
					if c.Extra.File != "" {
						restoreStarted = true
						_, e := syncer.RestoreExtraFileTargets(c.Extra, c.From, func(p string) string { return canonicalExtraTargetPath(modeGlobal, "", p) })
						if e != nil {
							return e
						}
					}
				}
				return nil
			})
			if err == nil && restoreStarted {
				err = syncMovedSingleFiles(local, change.Copies)
			}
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
		e.Args = map[string]any{"kind": "extras", "name": o.name, "copies": []config.SharedCopy{}}
		if o.action == "init" {
			e.Args["path"] = sharedPath
			e.Args["move"] = o.move
		}
		if plan != nil {
			e.Args["copies"] = plan.Copies()
		}
		if err != nil {
			e.Message = err.Error()
		}
		limit := logMaxEntries()
		_ = oplog.WriteWithLimit(local, oplog.OpsFile, e, limit)
	}
	return err
}

// syncMovedSingleFiles places only the extras whose old deliveries were restored.
func syncMovedSingleFiles(local string, copies []config.SharedCopy) error {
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
	for _, c := range copies {
		if c.Extra.File == "" {
			continue
		}
		found := false
		for _, extra := range cfg.EffectiveExtras() {
			if !strings.EqualFold(extra.Name, c.Extra.Name) {
				continue
			}
			found = true
			if _, err := os.Stat(c.To); err != nil {
				return err
			}
			entries, err := runExtrasSyncEntries([]config.ExtraConfig{extra}, func(config.ExtraConfig) string { return c.To }, false, false, "", collectAgentTargetPathsGlobal(cfg), placements)
			if err != nil {
				return err
			}
			for _, target := range entries[0].Targets {
				if target.Skipped > 0 || target.SkippedBy != "" {
					return fmt.Errorf("could not place extra %q at %s: target was skipped", extra.Name, target.Path)
				}
			}
			break
		}
		if !found {
			return fmt.Errorf("moved extra %q not found", c.Extra.Name)
		}
	}
	return nil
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
	for _, e := range entries {
		ui.Row(ui.MarkNone, e.Name, e.Origin, ui.RowWidth(e.Name))
	}
	for _, warning := range extensionWarnings {
		ui.Warning("%s", warning)
	}
	return nil
}
