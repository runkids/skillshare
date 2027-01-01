package main

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
)

// projectTargetChoices is every project tool, with what was found in the
// project filled in, so the picker can offer tools not set up yet.
func projectTargetChoices(detected []detectedProjectTarget) []detectedProjectTarget {
	found := make(map[string]detectedProjectTarget, len(detected))
	for _, d := range detected {
		found[d.name] = d
	}
	all := listAllProjectTargets()
	for i, t := range all {
		if d, ok := found[t.name]; ok {
			all[i] = d
		}
	}
	return all
}

// pickerOrder puts the tools found in the project first, then universal,
// since one folder serves many tools, then the rest as listed. huh opens
// the list scrolled to the first checked row, so universal goes right after
// the checked rows to stay on the first screen.
func pickerOrder(targets []detectedProjectTarget) []detectedProjectTarget {
	rank := func(t detectedProjectTarget) int {
		universal := t.name == "universal"
		switch {
		case t.found() && universal:
			return 0
		case t.found():
			return 1
		case universal:
			return 2
		}
		return 3
	}
	ordered := append([]detectedProjectTarget(nil), targets...)
	sort.SliceStable(ordered, func(i, j int) bool { return rank(ordered[i]) < rank(ordered[j]) })
	return ordered
}

// Pi CLI and Roam share skills but have different capabilities. Keep the
// existing Pi default for an ambiguous .pi folder and offer Roam separately.
func projectToolChoices(groups []detectedProjectTarget) []detectedProjectTarget {
	var choices []detectedProjectTarget
	for _, g := range groups {
		if g.name == "pi" && slices.Contains(g.members, "pi-roam") {
			g.members = nil
			choices = append(choices, g, detectedProjectTarget{name: "pi-roam", path: g.path})
		} else {
			choices = append(choices, g)
		}
	}
	return choices
}

// promptProjectTargets asks which tools to sync; detected ones start checked.
func promptProjectTargets(available []detectedProjectTarget) ([]config.ProjectTargetEntry, error) {
	available = pickerOrder(projectToolChoices(available))
	options := make([]ui.Option, len(available))
	var checked []string
	for i, t := range available {
		options[i] = ui.Option{Label: pickerLabel(t), Value: t.name, Name: t.name}
		if t.found() {
			checked = append(checked, t.name)
		}
	}
	names, err := ui.MultiSelectNote("Sync skills to which tools?", pickerNote(available), options, checked)
	if err != nil {
		return nil, err
	}
	ui.Answered("Targets", describeTools(names))
	selected := make([]config.ProjectTargetEntry, 0, len(names))
	for _, name := range names {
		selected = append(selected, config.ProjectTargetEntry{Name: name})
	}
	return selected, nil
}

// pickerLabel is one row: the name, its folder, and the tools sharing it.
// Universal's tools are too many for one row; pickerNote names them.
func pickerLabel(t detectedProjectTarget) string {
	name := t.name
	note := filepath.ToSlash(t.path)
	if !t.exists && t.parentExists {
		note += " · not set up yet"
	}
	note = theme.Dim().Render(note)
	switch {
	case t.name == "universal" && len(t.members) > 0:
		name = theme.Primary().Bold(true).Render(name)
		note += " · shared by " + plural(len(t.members), "tool")
	case len(t.members) > 0:
		note += theme.Dim().Render(" · " + strings.Join(t.members, ", "))
	}
	return name + " " + note
}

// pickerNote names every tool that reads universal's folder, so no one
// takes their tool for unsupported because the row was cut off.
func pickerNote(available []detectedProjectTarget) string {
	for _, t := range available {
		if t.name == "universal" && len(t.members) > 0 {
			return "universal (" + filepath.ToSlash(t.path) + ") is read by " + strings.Join(t.members, ", ")
		}
	}
	return ""
}
