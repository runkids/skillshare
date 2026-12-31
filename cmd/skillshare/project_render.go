package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
)

// Keep the CLI contract explicit: ExecuteResult also contains an internal
// discovery snapshot that is neither a stable API nor useful machine output.
type projectSyncJSON struct {
	Results         []ssync.TargetResult           `json:"results"`
	Warnings        []string                       `json:"warnings"`
	Unmatched       []ssync.TargetUnmatchedInclude `json:"unmatched"`
	Failed          []ssync.TargetFailure          `json:"failed"`
	FolderConflicts []config.SkillsFolderConflict  `json:"folder_conflicts"`
	PathOverlap     int                            `json:"path_overlap"`
	PathOverlaps    []ssync.PathOverlap            `json:"path_overlaps"`
	Extras          []syncExtrasJSONEntry          `json:"extras"`
	ssync.IgnoreReport
}
type projectResultJSON struct {
	Action       string                 `json:"action"`
	Project      *projects.Item         `json:"project"`
	Applied      *bool                  `json:"applied,omitempty"`
	Unchanged    bool                   `json:"unchanged,omitempty"`
	Affected     []string               `json:"affected"`
	Warnings     []string               `json:"warnings"`
	Sync         *projectSyncJSON       `json:"sync,omitempty"`
	Detach       *projects.DetachReport `json:"detach,omitempty"`
	Registration string                 `json:"registration,omitempty"`
	Remaining    *projects.Item         `json:"remaining,omitempty"`
	Error        string                 `json:"error,omitempty"`
}

// projectJSONItem preserves the CLI's explicit off state without changing the
// dashboard DTO's existing representation of disabled resource settings.
func projectJSONItem(item projects.Item) projects.Item {
	if item.Skills != nil && item.Skills.Disabled {
		item.Skills = nil
	}
	if item.Agents != nil && item.Agents.Disabled {
		item.Agents = nil
	}
	return item
}

func projectSlice[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
func projectSyncPayload(r *projectSyncRun, agentsSource string) *projectSyncJSON {
	if r == nil {
		return nil
	}
	// Mirror the dashboard sync envelope from the agents the sync discovered.
	p := &projectSyncJSON{Results: projectSlice(r.Results), Warnings: projectSlice(r.Warnings), Unmatched: projectSlice(r.Unmatched), Failed: projectSlice(r.Failed), FolderConflicts: projectSlice(r.FolderConflicts), PathOverlap: r.PathOverlap, PathOverlaps: projectSlice(r.PathOverlaps), Extras: projectSlice(r.Extras), IgnoreReport: ssync.NewIgnoreReport(r.IgnoreStats, agentsSource, r.AllAgents)}
	for i := range p.Results {
		row := &p.Results[i]
		row.Linked = projectSlice(row.Linked)
		row.Updated = projectSlice(row.Updated)
		row.Skipped = projectSlice(row.Skipped)
		row.Pruned = projectSlice(row.Pruned)
	}
	return p
}
func renderProjectResult(o projectOptions, r projectResult, err error, start time.Time) error {
	unchanged := (o.action == "edit" || o.action == "add" || o.action == "localize" || o.action == "share") && len(r.Affected) == 0
	applied := !o.dryRun && r.Registration == "updated"
	if o.action == "remove" {
		applied = r.Registration == "removed"
	}
	p := projectResultJSON{Action: o.action, Project: r.Item, Applied: &applied, Unchanged: unchanged, Affected: projectSlice(r.Affected), Warnings: projectSlice(r.Warnings), Registration: r.Registration, Remaining: r.Remaining}
	if r.Sync != nil {
		agentsSource := ""
		if r.Expanded != nil {
			agentsSource = r.Expanded.EffectiveAgentsSource()
		}
		p.Sync = projectSyncPayload(r.Sync, agentsSource)
	}
	if p.Project != nil {
		item := projectJSONItem(*p.Project)
		p.Project = &item
	}
	if o.action == "sync" && !o.dryRun {
		p.Applied = nil
	}
	if r.Detach != nil {
		d := *r.Detach
		d.Removed = projectSlice(d.Removed)
		d.CopiedBack = projectSlice(d.CopiedBack)
		d.Retained = projectSlice(d.Retained)
		p.Detach = &d
	}
	if err != nil {
		p.Error = err.Error()
	}
	if o.json {
		return writeJSONResult(p, err)
	}
	if r.Item != nil {
		renderProjectItem(*r.Item)
	}
	// A failed sync does not undo the saved change.
	if applied || (o.dryRun && !unchanged) {
		mark, label := ui.MarkOK, "Changed"
		if o.dryRun {
			mark, label = ui.MarkNone, "Would change"
		}
		for _, change := range r.FilterChanges {
			ui.Row(mark, label, change, ui.RowWidth(label))
		}
	}
	for _, root := range r.Affected {
		ui.Row(ui.MarkNone, "Affected", root, ui.RowWidth("Affected"))
	}
	if r.Detach != nil {
		removeMark, removeLabel, copyBackLabel := ui.MarkOK, "Removed", "Copied back"
		if o.dryRun {
			removeMark, removeLabel, copyBackLabel = ui.MarkNone, "Would remove", "Would copy back"
		}
		width := ui.RowWidth(copyBackLabel)
		for _, path := range r.Detach.Removed {
			ui.Row(removeMark, removeLabel, path, width)
		}
		for _, path := range r.Detach.CopiedBack {
			ui.Row(removeMark, copyBackLabel, path, width)
		}
		for _, path := range r.Detach.Retained {
			ui.Row(ui.MarkNone, "Retained", path, width)
		}
		// A preview leaves the registration alone, so its result says kept.
		registration := r.Registration
		if o.dryRun && err == nil && len(r.Affected) > 0 {
			registration = "would be updated"
			if o.action == "remove" {
				registration = "would be removed"
			}
		}
		ui.Row(ui.MarkNone, "Registration", registration, ui.RowWidth("Registration"))
	}
	if r.Sync != nil {
		renderProjectSync(r.Sync, r.Expanded)
	}
	for _, warning := range r.Warnings {
		ui.Warning("%s", warning)
	}
	if r.Remaining != nil {
		ui.Note("config.yaml still declares " + r.Remaining.Root + "; its settings apply again.")
	}
	if o.dryRun {
		ui.DryRun()
	} else if unchanged {
		ui.Done(ui.MarkNone, "Project unchanged", time.Since(start))
	} else if err == nil {
		ui.Done(ui.MarkOK, "Project "+o.action+" complete", time.Since(start))
	}
	if err == nil && !o.dryRun {
		ui.Next("skillshare project list", "Inspect registered projects")
	}
	return err
}

// renderProjectSync prints one project's sync, as project sync does.
func renderProjectSync(synced *projectSyncRun, expanded *config.Config) {
	for _, unmatched := range synced.Unmatched {
		for _, pattern := range unmatched.Patterns {
			ui.Warning("%s: %s", unmatched.Target, (ssync.UnmatchedInclude{Pattern: pattern, Suggestions: unmatched.Suggestions}).Warning())
		}
	}
	var targets map[string]config.TargetConfig
	var managed map[string]config.ManagedProject
	if expanded != nil {
		targets = expanded.Targets
		managed = expanded.Projects
	}
	printSyncFolderConflicts(synced.FolderConflicts, synced.PathOverlap, false, targets, managed)
	for _, row := range synced.Results {
		ui.Row(ui.MarkOK, row.Target, fmt.Sprintf("%d %s, %d updated, %d skipped, %d pruned", len(row.Linked), projectSyncVerb(expanded, row.Target), len(row.Updated), len(row.Skipped), len(row.Pruned)), ui.RowWidth(row.Target))
	}
	for _, failure := range synced.Failed {
		ui.Row(ui.MarkFail, failure.Target, failure.Error, ui.RowWidth(failure.Target))
	}
	if len(synced.NoAgentsFolder) > 0 {
		ui.Note(noAgentsFolder(synced.NoAgentsFolder))
	}
	for _, extra := range synced.Extras {
		for _, t := range extra.Targets {
			if t.Error != "" {
				ui.Row(ui.MarkFail, extra.Name, shortenPath(t.Path)+" "+t.Error, ui.RowWidth(extra.Name))
				continue
			}
			ui.Row(ui.MarkOK, extra.Name, fmt.Sprintf("%s %d synced, %d skipped, %d pruned", shortenPath(t.Path), t.Synced, t.Skipped, t.Pruned), ui.RowWidth(extra.Name))
		}
	}
}

// projectSyncVerb is the word for what a target got in the project sync summary.
// The row counts skills and agents together, so only the kinds synced there
// decide it: "copied" when they all copy, "linked" when none does, and "synced"
// when they differ.
func projectSyncVerb(expanded *config.Config, target string) string {
	if expanded == nil {
		return "linked"
	}
	tc := expanded.Targets[target]
	var copies []bool
	if tc.WritesSkills() {
		copies = append(copies, getTargetMode(tc.SkillsConfig().Mode, expanded.Mode) == "copy")
	}
	if ac := tc.AgentsConfig(); ac.Path != "" {
		copies = append(copies, ssync.EffectiveAgentMode(ac.Mode) == "copy")
	}
	switch {
	case !slices.Contains(copies, true):
		return "linked"
	case !slices.Contains(copies, false):
		return "copied"
	default:
		return "synced"
	}
}

func renderProjectItem(item projects.Item) {
	width := ui.RowWidth("Project", "Root", "Origin", "Origin file", "Targets", "Skills", "Agents", "Git exclude", "Extra")
	ui.Row(ui.MarkNone, "Project", item.Name, width)
	ui.Row(ui.MarkNone, "Root", item.Root, width)
	origin := item.Origin
	if item.SharedCopy {
		origin += " (config.yaml also declares it)"
	}
	ui.Row(ui.MarkNone, "Origin", origin, width)
	ui.Row(ui.MarkNone, "Origin file", item.OriginPath, width)
	ui.Row(ui.MarkNone, "Targets", strings.Join(item.Targets, ", "), width)
	for _, kind := range []string{"Skills", "Agents"} {
		r := item.Skills
		if kind == "Agents" {
			r = item.Agents
		}
		value := "off"
		if r != nil && !r.Disabled {
			value = "on"
			if r.Mode != "" {
				value += " (" + r.Mode + ")"
			}
		}
		ui.Row(ui.MarkNone, kind, value, width)
	}
	gitExclude := map[bool]string{true: "on", false: "off"}[item.GitExcludeOn]
	if item.GitExclude == nil {
		gitExclude += " (projects_git_exclude)"
	}
	ui.Row(ui.MarkNone, "Git exclude", gitExclude, width)
	for _, extra := range item.Extras {
		what := extra.Name
		if extra.File != "" {
			what += " (" + extra.File + ")"
		}
		ui.Row(ui.MarkNone, "Extra", what+" → "+strings.Join(extra.Targets, ", "), width)
	}
	if item.Missing {
		ui.Warning("Project folder is missing: %s", item.Path)
	}
}
