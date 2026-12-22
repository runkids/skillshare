package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"skillshare/internal/bundle"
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

func pluginReleaseSummary(b plugin.Binding) string {
	prefix := "v"
	if b.TagPrefix != nil {
		prefix = *b.TagPrefix
	}
	summary := fmt.Sprintf("track release · prefix %q", prefix)
	if b.ReleaseTag != "" {
		summary += " · " + b.ReleaseTag
	}
	if b.Commit != "" {
		summary += " · " + b.Commit
	}
	return summary
}

// Include the reviewed plan for release operations. The result alone reports
// outcomes, which do not identify the selected tag or commit.
func writePluginResult(result *plugin.Result, p *plugin.Plan, bundles []bundle.UpdateResult) error {
	var plan *plugin.Plan
	for _, c := range p.Changes {
		if c.Binding.Track == "release" {
			plan = p
			break
		}
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		*plugin.Result
		Plan    *plugin.Plan          `json:"plan,omitempty"`
		Bundles []bundle.UpdateResult `json:"bundles,omitempty"`
	}{Result: result, Plan: plan, Bundles: bundles})
}
