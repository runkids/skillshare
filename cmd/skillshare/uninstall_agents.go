package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/resource"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/uninstall"
)

// uninstallProjectAgents is cmdUninstallAgents for a project.
func uninstallProjectAgents(root, agentsDir string, opts *uninstallOptions, start time.Time) error {
	release, err := lockProjectChange(root, opts.dryRun, opts.jsonOutput)
	if err != nil {
		logBusyAgentOp(root, "uninstall", start, err)
		if opts.jsonOutput {
			return writeJSONError(err)
		}
		return err
	}
	defer release()
	return cmdUninstallAgents(agentsDir, opts, config.ProjectConfigPath(root), trash.ProjectAgentTrashDir(root), start)
}

// cmdUninstallAgents removes agents from the source directory by moving them to agent trash.
func cmdUninstallAgents(agentsDir string, opts *uninstallOptions, cfgPath string, trashBase string, start time.Time) error {
	// In JSON mode the UI goes to /dev/null and every outcome is one JSON object.
	jsonUI := newJSONUISuppressor(opts.jsonOutput)
	defer jsonUI.Flush()
	fail := func(err error) error {
		if !opts.jsonOutput {
			return err
		}
		jsonUI.Flush()
		return writeJSONError(err)
	}

	// A missing folder has no agents: init leaves it for the first agent.
	if _, err := os.Stat(agentsDir); err != nil && !os.IsNotExist(err) {
		return fail(fmt.Errorf("cannot access agents source: %w", err))
	}

	// Names and --group can reach agents in .agentignore'd folders, which list shows.
	discover := resource.AgentKind{}.DiscoverAll
	if opts.all {
		discover = resource.AgentKind{}.Discover
	}
	discovered, discErr := discover(agentsDir)
	if discErr != nil {
		return fail(fmt.Errorf("failed to discover agents: %w", discErr))
	}

	// Resolve targets
	var targets []resource.DiscoveredResource
	if opts.all {
		// Like skills, --all leaves .agentignore'd agents alone; name them to remove them.
		targets = resource.ActiveAgents(discovered)
		if len(targets) == 0 {
			if opts.jsonOutput {
				jsonUI.Flush()
				return uninstallOutputJSON(nil, nil, nil, 0, opts.dryRun, start, nil)
			}
			ui.Done(ui.MarkNone, "No agents found", 0)
			return nil
		}
	} else {
		for _, input := range opts.skillNames {
			d, found := resource.FindAgent(discovered, input)
			if !found {
				return fail(fmt.Errorf("agent %q not found in %s", input, agentsDir))
			}
			targets = append(targets, d)
		}

		// Resolve --group targets
		if len(opts.groups) > 0 {
			groupFiltered, err := filterDiscoveredAgentsByGroups(discovered, opts.groups, agentsDir)
			if err != nil {
				return fail(err)
			}
			if len(groupFiltered) == 0 {
				return fail(fmt.Errorf("no agents found in group(s): %s", strings.Join(opts.groups, ", ")))
			}
			// Deduplicate against already-resolved name targets
			seen := make(map[string]bool, len(targets))
			for _, t := range targets {
				seen[t.RelPath] = true
			}
			for _, d := range groupFiltered {
				if !seen[d.RelPath] {
					targets = append(targets, d)
				}
			}
		}
	}

	if len(targets) == 0 {
		return fail(fmt.Errorf("specify agent name(s), --group, or --all"))
	}

	store, err := install.LoadMetadata(agentsDir)
	if err != nil {
		return fail(err)
	}

	// Confirmation (unless --force or --json)
	if !opts.force && !opts.jsonOutput {
		const maxDisplay = 20
		display := targets
		if len(display) > maxDisplay {
			display = display[:maxDisplay]
		}
		for _, t := range display {
			fmt.Printf("  %s\n", strings.TrimSuffix(t.RelPath, ".md"))
		}
		if len(targets) > maxDisplay {
			ui.Note(fmt.Sprintf("… and %d more", len(targets)-maxDisplay))
		}
		question := "Uninstall " + plural(len(targets), "agent") + "?"
		if len(targets) == 1 {
			question = "Uninstall " + strings.TrimSuffix(targets[0].RelPath, ".md") + "?"
		}
		ok, err := ui.ConfirmAction(question+" "+uninstallTrashHint(), false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}

	var removed []string
	var failed []string
	var reasons []string
	width := 0
	for _, t := range targets {
		width = max(width, ui.RowWidth(strings.TrimSuffix(t.RelPath, ".md")))
	}

	var errs []error
	if !opts.dryRun {
		agents := make([]uninstall.Agent, len(targets))
		for i, t := range targets {
			agents[i] = uninstall.Agent{Name: strings.TrimSuffix(t.RelPath, ".md"), File: filepath.Join(agentsDir, t.RelPath)}
		}
		errs, _ = uninstall.Agents(agents, agentsDir, trashBase, store)
	}

	for i, t := range targets {
		displayName := strings.TrimSuffix(t.RelPath, ".md")
		if opts.dryRun {
			ui.Row(ui.MarkNone, displayName, "would move to trash", width)
			removed = append(removed, displayName)
			continue
		}
		if errs[i] != nil {
			ui.Row(ui.MarkFail, displayName, errs[i].Error(), width)
			failed = append(failed, displayName)
			reasons = append(reasons, displayName+": "+errs[i].Error())
			continue
		}
		ui.Row(ui.MarkOK, displayName, ui.DimText("→ trash, kept 7 days"), width)
		removed = append(removed, displayName)
	}

	logUninstallAgentOp(cfgPath, removed, len(removed), len(failed), opts.dryRun, start)

	// JSON output
	if opts.jsonOutput {
		var jsonErr error
		if len(failed) > 0 {
			jsonErr = fmt.Errorf("%d agent(s) failed to uninstall: %s", len(failed), strings.Join(reasons, "; "))
		}
		jsonUI.Flush()
		return uninstallOutputJSON(removed, nil, failed, 0, opts.dryRun, start, jsonErr)
	}

	// Summary
	fmt.Println()
	switch {
	case opts.dryRun:
		ui.DryRun()
	case len(failed) > 0:
		mark := ui.MarkWarn
		if len(removed) == 0 {
			mark = ui.MarkFail
		}
		ui.Done(mark, fmt.Sprintf("Uninstalled %s, %d failed", plural(len(removed), "agent"), len(failed)), time.Since(start))
	default:
		ui.Done(ui.MarkOK, "Uninstalled "+plural(len(removed), "agent"), time.Since(start))
	}
	if !opts.dryRun && len(removed) > 0 {
		// Project agents go to the project's trash.
		flags := " -g"
		if trashBase != trash.AgentTrashDir() {
			flags = " -p"
		}
		restore := "skillshare trash agents list" + flags
		if len(removed) == 1 {
			restore = "skillshare trash agents restore " + removed[0] + flags
		}
		ui.Next("skillshare sync agents"+flags, "remove them from your targets", restore, "undo")
	}

	if len(failed) > 0 {
		return fmt.Errorf("%d agent(s) failed to uninstall", len(failed))
	}
	return nil
}

func logUninstallAgentOp(cfgPath string, names []string, removed, failed int, dryRun bool, start time.Time) {
	status := "ok"
	if failed > 0 && removed > 0 {
		status = "partial"
	} else if failed > 0 {
		status = "error"
	}
	e := oplog.NewEntry("uninstall", status, time.Since(start))
	e.Args = map[string]any{
		"resource_kind": "agent",
		"names":         names,
		"removed":       removed,
		"failed":        failed,
		"dry_run":       dryRun,
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}
