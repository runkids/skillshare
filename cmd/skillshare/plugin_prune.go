package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"skillshare/internal/oplog"
	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

// prunePlugins previews the OMP identities nothing uses and removes them: at once without a
// terminal, after a confirmation with one.
func prunePlugins(ctx context.Context, s *plugin.Service, o pluginOptions) error {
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
