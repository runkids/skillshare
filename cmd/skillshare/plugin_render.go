package main

import (
	"maps"
	"slices"
	"strings"

	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

func printPluginDiscovery(d *plugin.Discovery) {
	for _, warning := range d.Warnings {
		ui.Warning("%s", warning)
	}
	names := make([]string, len(d.Candidates))
	for i, c := range d.Candidates {
		names[i] = c.Name
	}
	width := ui.RowWidth(names...)
	for _, c := range d.Candidates {
		mark := ui.MarkNone
		if c.Problem != "" {
			mark = ui.MarkFail
		}
		groups := map[string][]string{}
		for _, target := range c.Targets {
			path := c.TargetInfo[target].Path
			if path == "" {
				path = c.Path
			}
			groups[path] = append(groups[path], target)
		}
		if len(groups) == 0 {
			groups[c.Path] = c.Targets
		}
		for _, path := range slices.Sorted(maps.Keys(groups)) {
			components := []string{}
			for _, target := range groups[path] {
				for _, component := range c.TargetInfo[target].Components {
					if !slices.Contains(components, component) {
						components = append(components, component)
					}
				}
			}
			slices.Sort(components)
			value := strings.Join(groups[path], ", ")
			if len(components) > 0 {
				value += ui.DimText(" · " + strings.Join(components, ", "))
			}
			if len(groups) > 1 {
				value += ui.DimText(" · " + path)
			}
			ui.Row(mark, c.Name, value, width)
		}
		if folder := c.TargetInfo["claude"].GitSubdir; folder != nil {
			ui.Note(folder.String())
		}
		if c.Problem != "" {
			ui.Note(c.Problem)
		}
	}
}

func t3DesktopLabel(d plugin.T3Desktop) string {
	version := d.Version
	if version == "" {
		version = "unknown"
	}
	return strings.TrimSpace("T3 " + version + " (" + d.OS + "/" + d.Arch + ") · saved frontend: " + d.Saved + " " + d.Directory)
}

func printT3(f *plugin.T3Frontend, source, ref, commit string) {
	if f == nil {
		return
	}
	if source != "" {
		ui.Note(strings.TrimSpace(source + " " + ref + " " + commit))
	}
	ui.Note(t3DesktopLabel(f.Desktop))
	ui.Note(f.Compatibility + " · " + f.Evidence)
	if f.Snapshot != "" {
		ui.Note("Managed source: " + f.Snapshot)
	}
	if f.Build != "" {
		ui.Note("Frontend directory: " + f.Build)
	}
	ui.Note("Review optional build and helper steps: " + f.Setup)
	ui.Note(f.Guidance)
	ui.Note("To undo: View → Restore Bundled Frontend.")
}
