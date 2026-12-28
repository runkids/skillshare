package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

// prunePlugins previews the OMP identities nothing uses and removes them: at once without a
// terminal, after a confirmation with one.
func prunePlugins(ctx context.Context, s *plugin.Service, o pluginOptions) error {
	if len(o.request.Targets) == 0 {
		return prunePluginCopies(ctx, s, o)
	}
	target := o.request.Targets[0]
	interactive := mcpInteractive(mcpOptions{json: o.json, noTUI: o.noTUI})
	if o.dryRun || interactive {
		p, err := s.PruneOMP(ctx, target, true)
		if err != nil {
			return err
		}
		if o.json {
			return json.NewEncoder(os.Stdout).Encode(p)
		}
		printPluginPrune(p, 0)
		if o.dryRun || len(p.Removed) == 0 {
			if o.dryRun {
				fmt.Println()
				ui.DryRun()
			}
			return nil
		}
		ok, err := ui.ConfirmAction(fmt.Sprintf("Remove %s (%s)?", plural(len(p.Removed), "unused OMP marketplace"), formatBytes(p.Bytes)), false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}
	start := time.Now()
	p, err := s.PruneOMP(ctx, target, false)
	entry := oplog.NewEntry("plugin prune", statusFromErr(err), time.Since(start))
	if p != nil {
		entry.Args = map[string]any{"target": target, "removed": len(p.Removed), "bytes": p.Bytes}
	}
	if logErr := oplog.Write(s.ConfigPath, oplog.OpsFile, entry); logErr != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not write plugin operation log")
	}
	if p == nil {
		return err
	}
	if o.json {
		if outErr := json.NewEncoder(os.Stdout).Encode(p); outErr != nil {
			return outErr
		}
		return pluginJSONWritten(o, err)
	}
	printPluginPrune(p, time.Since(start))
	return err
}

func printPluginPrune(p *plugin.OMPPrune, took time.Duration) {
	labels := []string{}
	for _, e := range append(append([]plugin.OMPPruneEntry{}, p.Removed...), p.Kept...) {
		labels = append(labels, e.Marketplace)
	}
	width := ui.RowWidth(labels...)
	for _, e := range p.Removed {
		value := plural(len(e.Caches), "cache folder") + " · " + formatBytes(e.Bytes)
		switch {
		case e.Error != "":
			ui.Row(ui.MarkFail, e.Marketplace, e.Error, width)
		case p.DryRun:
			ui.Row(ui.MarkNone, e.Marketplace, "would remove · "+value, width)
		default:
			ui.Row(ui.MarkOK, e.Marketplace, "removed · "+value, width)
		}
	}
	for _, e := range p.Kept {
		ui.Row(ui.MarkNone, e.Marketplace, ui.DimText("kept · "+e.Reason), width)
	}
	removed := 0
	for _, e := range p.Removed {
		if e.Error == "" {
			removed++
		}
	}
	fmt.Println()
	switch {
	case len(p.Removed) == 0:
		ui.Done(ui.MarkNone, "Nothing to prune", took)
	case p.DryRun:
		ui.Done(ui.MarkNone, fmt.Sprintf("Would remove %s · %s", plural(removed, "unused marketplace"), formatBytes(p.Bytes)), took)
	case removed < len(p.Removed):
		ui.Done(ui.MarkWarn, fmt.Sprintf("Removed %d of %s · %s", removed, plural(len(p.Removed), "unused marketplace"), formatBytes(p.Bytes)), took)
	default:
		ui.Done(ui.MarkOK, fmt.Sprintf("Removed %s · %s", plural(removed, "unused marketplace"), formatBytes(p.Bytes)), took)
	}
}

// prunePluginCopies previews the plugin copies nothing uses and moves them to the trash: at
// once without a terminal, after a confirmation with one.
func prunePluginCopies(ctx context.Context, s *plugin.Service, o pluginOptions) error {
	mode := modeGlobal
	if s.ProjectRoot != "" {
		mode = modeProject
	} else if cfg, err := config.Load(); err == nil {
		s.ProjectRoots = cfg.ProjectRoots()
	} else if _, statErr := os.Lstat(config.ConfigPath()); !os.IsNotExist(statErr) {
		// Its accounts and projects may use a copy.
		return fmt.Errorf("%w; nothing was removed", err)
	}
	trashBase := resolveTrashBase(mode, s.ProjectRoot, kindSkills)
	var only []string
	interactive := mcpInteractive(mcpOptions{json: o.json, noTUI: o.noTUI})
	if o.dryRun || interactive {
		p, err := s.PruneCopies(ctx, trashBase, true, nil)
		if err != nil {
			return err
		}
		if o.json {
			return json.NewEncoder(os.Stdout).Encode(p)
		}
		printPluginCopies(p, 0)
		if o.dryRun || len(p.Removed) == 0 {
			if o.dryRun {
				fmt.Println()
				ui.DryRun()
			}
			return nil
		}
		ok, err := ui.ConfirmAction(fmt.Sprintf("Move %s (%s) to the trash?", plural(len(p.Removed), "unused plugin copy"), formatBytes(p.Bytes)), false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("moved")
			return nil
		}
		for _, e := range p.Removed {
			only = append(only, e.Name)
		}
	}
	start := time.Now()
	p, err := s.PruneCopies(ctx, trashBase, false, only)
	entry := oplog.NewEntry("plugin prune", statusFromErr(err), time.Since(start))
	if err != nil {
		entry.Message = err.Error()
	}
	if p != nil {
		entry.Args = map[string]any{"copies": p.Moved(), "bytes": p.Bytes}
	}
	if logErr := oplog.Write(s.ConfigPath, oplog.OpsFile, entry); logErr != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not write plugin operation log")
	}
	if p == nil {
		return err
	}
	if o.json {
		if outErr := json.NewEncoder(os.Stdout).Encode(p); outErr != nil {
			return outErr
		}
		return pluginJSONWritten(o, err)
	}
	printPluginCopies(p, time.Since(start))
	if p.Moved() > 0 {
		scope := " -g"
		if mode == modeProject {
			scope = " -p"
		}
		ui.Note("The trash keeps them for at least 7 days; the next skillshare sync after that deletes them and frees the space.")
		ui.Next("skillshare trash list"+scope, "see them; restore one by the name shown there")
	}
	return err
}

func printPluginCopies(p *plugin.CopiesPrune, took time.Duration) {
	label := func(e plugin.CopyEntry) string {
		if e.Plugin == "" {
			return e.Name
		}
		return e.Plugin
	}
	labels := []string{}
	for _, e := range append(append([]plugin.CopyEntry{}, p.Removed...), p.Kept...) {
		labels = append(labels, label(e))
	}
	width := ui.RowWidth(labels...)
	for _, e := range p.Removed {
		value := formatBytes(e.Bytes) + ui.DimText(" · "+e.Name)
		switch {
		case e.Error != "":
			ui.Row(ui.MarkFail, label(e), e.Error, width)
		case p.DryRun:
			ui.Row(ui.MarkNone, label(e), "unused · "+value, width)
		default:
			ui.Row(ui.MarkOK, label(e), "moved to the trash · "+value, width)
		}
	}
	for _, e := range p.Kept {
		ui.Row(ui.MarkNone, label(e), ui.DimText("kept · "+copyReasonText(e)+" · "+e.Name), width)
	}
	fmt.Println()
	copies := plural(len(p.Removed), "unused plugin copy")
	switch {
	case len(p.Removed) == 0:
		ui.Done(ui.MarkNone, "No unused plugin copies", took)
	case p.DryRun:
		ui.Done(ui.MarkNone, fmt.Sprintf("%s · %s", copies, formatBytes(p.Bytes)), took)
	case p.Moved() < len(p.Removed):
		ui.Done(ui.MarkWarn, fmt.Sprintf("Moved %d of %s to the trash · %s", p.Moved(), copies, formatBytes(p.Bytes)), took)
	default:
		ui.Done(ui.MarkOK, fmt.Sprintf("Moved %s to the trash · %s", copies, formatBytes(p.Bytes)), took)
	}
}

// copyReasonText says why a copy stays.
func copyReasonText(e plugin.CopyEntry) string {
	switch e.Reason {
	case plugin.CopyInUse:
		return "in use"
	case plugin.CopyReferenced:
		return "still named in " + shortenPath(e.Detail)
	case plugin.CopyOMP:
		return "Oh My Pi still keeps it in " + shortenPath(e.Detail) + "; skillshare plugin prune --target " + e.Target + " may remove it"
	case plugin.CopyInstalled:
		return "installed in " + e.Detail
	case plugin.CopyUnreadable:
		return "cannot check whether " + shortenPath(e.Detail) + " uses it"
	case plugin.CopyUnfinished:
		return "an update of it did not finish"
	default:
		return "its files were changed"
	}
}
