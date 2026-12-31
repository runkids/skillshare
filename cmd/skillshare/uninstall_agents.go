package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/resource"
	"skillshare/internal/skillignore"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/uninstall"
)

// uninstallProjectAgents is cmdUninstallAgents for a project.
func uninstallProjectAgents(root string, opts *uninstallOptions, start time.Time) error {
	fail := func(err error) error {
		if opts.jsonOutput {
			return writeJSONError(err)
		}
		return err
	}
	release, err := lockProjectChange(root, opts.dryRun, opts.jsonOutput)
	if err != nil {
		logBusyAgentOp(root, "uninstall", start, err)
		return fail(err)
	}
	defer release()
	cfg, err := config.LoadProject(root)
	if err != nil {
		return fail(fmt.Errorf("failed to load project config: %w", err))
	}
	agents, _, err := openProjectAgents(root, cfg, opts.dryRun)
	if err != nil {
		return fail(err)
	}
	return cmdUninstallAgents(cfg.EffectiveAgentsSource(root), agents, opts, config.ProjectConfigPath(root), trash.ProjectAgentTrashDir(root), start)
}

// cmdUninstallAgents removes agents from the source directory by moving them to
// agent trash. project is nil in global mode.
func cmdUninstallAgents(agentsDir string, project *config.ProjectAgents, opts *uninstallOptions, cfgPath string, trashBase string, start time.Time) error {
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

	// Project agents go to the project's trash.
	modeFlag := " -g"
	if trashBase != trash.AgentTrashDir() {
		modeFlag = " -p"
	}
	targets, err := resolveAgentTargets(agentsDir, project, modeFlag, opts)
	if err != nil {
		return fail(err)
	}
	if len(targets) == 0 && opts.all {
		if opts.jsonOutput {
			jsonUI.Flush()
			return uninstallOutputJSON(nil, nil, nil, 0, opts.dryRun, start, nil)
		}
		ui.Done(ui.MarkNone, "No agents found", 0)
		return nil
	}
	if len(targets) == 0 {
		return fail(fmt.Errorf("specify agent name(s), --group, or --all"))
	}

	// Refuse before asking. Like skills, a dry run reports no git state.
	refused := make([]error, len(targets))
	allRefused := true
	for i, t := range targets {
		refused[i] = agentUninstallError(uninstall.CheckAgent(t.Agent, agentsDir, opts.force || opts.dryRun))
		allRefused = allRefused && refused[i] != nil
	}
	if len(targets) == 1 && refused[0] != nil {
		return fail(fmt.Errorf("%s: %w", targets[0].Name, refused[0]))
	}

	store, err := install.LoadMetadata(agentsDir)
	if err != nil {
		return fail(err)
	}

	// Confirmation (unless --force or --json)
	if !opts.force && !opts.dryRun && !opts.jsonOutput && !allRefused {
		const maxDisplay = 20
		var display []agentRemoval
		for i, t := range targets {
			if refused[i] == nil {
				display = append(display, t)
			} else {
				ui.Warning("Skipping %s: %v", t.Name, refused[i])
			}
		}
		noun := agentRemovalNoun(display)
		question := "Uninstall " + plural(len(display), noun) + "?"
		if len(display) == 1 {
			question = "Uninstall " + display[0].Name + "?"
		}
		if slices.ContainsFunc(display, func(t agentRemoval) bool { return !t.Gone }) {
			question += " " + uninstallTrashHint()
		}
		for i, t := range display {
			if i == maxDisplay {
				ui.Note(fmt.Sprintf("… and %d more", len(display)-maxDisplay))
				break
			}
			if t.Gone {
				fmt.Printf("  %s  %s\n", t.Name, ui.DimText("already gone, only its record"))
				continue
			}
			if t.Repo {
				fmt.Printf("  %s  %s\n", t.Name, ui.DimText("tracked repository, "+plural(t.agents, "agent")))
				continue
			}
			fmt.Printf("  %s\n", t.Name)
		}
		ok, err := ui.ConfirmAction(question, false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}

	var removed, trashed, recordOnly []string
	var removedTargets []agentRemoval
	var failed []string
	var reasons []string
	width := 0
	for _, t := range targets {
		width = max(width, ui.RowWidth(t.Name))
	}

	var errs []error
	if !opts.dryRun {
		agents := make([]uninstall.Agent, len(targets))
		for i, t := range targets {
			agents[i] = t.Agent
		}
		var saveErr error
		errs, saveErr = uninstall.Agents(agents, agentsDir, trashBase, store, opts.force)
		if saveErr != nil {
			ui.Warning("Failed to update the agent records after uninstall: %v", saveErr)
		}
		if project != nil {
			var names []string
			for i, a := range agents {
				if errs[i] == nil {
					names = append(names, a.Name)
				}
			}
			if err := project.Forget(names); err != nil {
				ui.Warning("Failed to update the project config and %s: %v", install.AgentLockFileName, err)
			} else {
				noteRestoredAgents(project, opts.jsonOutput)
			}
		}
	}

	for i, t := range targets {
		displayName := t.Name
		if opts.dryRun {
			if refused[i] != nil {
				ui.Row(ui.MarkFail, displayName, refused[i].Error(), width)
				failed = append(failed, displayName)
				reasons = append(reasons, displayName+": "+refused[i].Error())
				continue
			}
			action := "would move to trash"
			if t.Gone {
				action = "would remove its record"
				recordOnly = append(recordOnly, displayName)
			}
			ui.Row(ui.MarkNone, displayName, action, width)
			removed = append(removed, displayName)
			continue
		}
		if err := agentUninstallError(errs[i]); err != nil {
			ui.Row(ui.MarkFail, displayName, err.Error(), width)
			failed = append(failed, displayName)
			reasons = append(reasons, displayName+": "+err.Error())
			continue
		}
		result := ui.DimText("→ trash, kept 7 days")
		if t.Gone {
			result = "already gone, record removed"
			recordOnly = append(recordOnly, displayName)
		} else {
			trashed = append(trashed, displayName)
		}
		ui.Row(ui.MarkOK, displayName, result, width)
		removed = append(removed, displayName)
		removedTargets = append(removedTargets, t)
	}

	logUninstallAgentOp(cfgPath, removed, recordOnly, len(removed), len(failed), opts.dryRun, start)

	// JSON output
	if opts.jsonOutput {
		var jsonErr error
		if len(failed) > 0 {
			jsonErr = fmt.Errorf("%d agent(s) failed to uninstall: %s", len(failed), strings.Join(reasons, "; "))
		}
		jsonUI.Flush()
		return uninstallOutputJSON(removed, recordOnly, failed, 0, opts.dryRun, start, jsonErr)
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
		ui.Done(mark, fmt.Sprintf("Uninstalled %s, %d failed", plural(len(removed), agentRemovalNoun(targets)), len(failed)), time.Since(start))
	default:
		ui.Done(ui.MarkOK, "Uninstalled "+plural(len(removed), agentRemovalNoun(removedTargets)), time.Since(start))
	}
	if !opts.dryRun && len(removed) > 0 {
		restore := "skillshare trash agents list" + modeFlag
		if len(trashed) == 1 {
			restore = "skillshare trash agents restore " + shellArg(trashed[0]) + modeFlag
		}
		next := []string{"skillshare sync agents" + modeFlag, "remove them from your targets"}
		if len(trashed) > 0 {
			next = append(next, restore, "undo")
		}
		ui.Next(next...)
	}

	if len(failed) > 0 {
		return fmt.Errorf("%s failed to uninstall", plural(len(failed), agentRemovalNoun(targets)))
	}
	return nil
}

// agentRemoval is what one uninstall moves: an agent file or a tracked repo.
type agentRemoval struct {
	uninstall.Agent
	agents int // agents a repo holds
}

func agentRemovalNoun(targets []agentRemoval) string {
	repos := 0
	for _, t := range targets {
		if t.Repo {
			repos++
		}
	}
	switch repos {
	case 0:
		return "agent"
	case len(targets):
		return "tracked repo"
	}
	return "item"
}

// agentUninstallError adds the way out to a refusal.
func agentUninstallError(err error) error {
	var statusErr *uninstall.StatusError
	if errors.Is(err, uninstall.ErrDirty) || errors.As(err, &statusErr) {
		return fmt.Errorf("%w; use --force to uninstall anyway", err)
	}
	return err
}

// resolveAgentTargets turns the names, groups or --all into agents and tracked
// repos. An agent inside a tracked repo is never a target of its own: taking it
// out would leave the checkout with an uncommitted deletion.
func resolveAgentTargets(agentsDir string, project *config.ProjectAgents, modeFlag string, opts *uninstallOptions) ([]agentRemoval, error) {
	// Names and --group can reach agents in .agentignore'd folders, which list shows.
	discovered, err := resource.AgentKind{}.DiscoverAll(agentsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to discover agents: %w", err)
	}
	repos, err := install.GetTrackedAgentRepos(agentsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to look for tracked repos: %w", err)
	}

	var targets []agentRemoval
	seen := map[string]bool{}
	add := func(t agentRemoval) {
		if !seen[t.File] {
			seen[t.File] = true
			targets = append(targets, t)
		}
	}
	addAgent := func(d resource.DiscoveredResource) {
		add(agentRemoval{Agent: uninstall.Agent{Name: strings.TrimSuffix(d.RelPath, ".md"), File: filepath.Join(agentsDir, d.RelPath)}})
	}
	inRepo := func(repo string) (total, active int) {
		for _, d := range discovered {
			if d.RepoRelPath == repo {
				total++
				if !d.Disabled {
					active++
				}
			}
		}
		return total, active
	}
	addRepo := func(repo string) {
		total, _ := inRepo(repo)
		add(agentRemoval{Agent: uninstall.Agent{Name: repo, File: filepath.Join(agentsDir, filepath.FromSlash(repo)), Repo: true}, agents: total})
	}

	gone, err := goneAgents(agentsDir, project)
	if err != nil {
		return nil, err
	}
	store, err := install.LoadMetadata(agentsDir)
	if err != nil {
		return nil, err
	}

	if opts.all {
		// Like skills, --all leaves .agentignore'd agents alone, but takes a repo
		// whole when any of its agents is active. A repo without agents, or in a
		// hidden folder, is not listed; name it to remove it.
		for _, repo := range repos {
			if _, active := inRepo(repo); active > 0 {
				addRepo(repo)
			}
		}
		for _, d := range resource.ActiveAgents(discovered) {
			if !d.IsInRepo {
				addAgent(d)
			}
		}
		ignored := skillignore.ReadAgentIgnoreMatcher(agentsDir)
		for _, g := range gone {
			rel, _ := filepath.Rel(agentsDir, g.File)
			if !ignored.Match(filepath.ToSlash(rel), g.Repo) {
				add(g)
			}
		}
		return targets, nil
	}

	for _, input := range opts.skillNames {
		name := path.Clean(filepath.ToSlash(input))
		if slices.Contains(repos, name) {
			addRepo(name)
			continue
		}
		// The path of a gone agent names its record. Another agent that shares
		// the name is left alone, but the same one, moved by hand, is taken.
		g := slices.IndexFunc(gone, func(g agentRemoval) bool {
			return g.Name == name || g.Name == path.Join(path.Dir(name), "_"+path.Base(name))
		})
		other := func(at string, repo bool) bool {
			return g >= 0 && at != name && store.MovedAgentRecord(agentsDir, at, repo) != gone[g].Name
		}
		if d, found := resource.FindAgent(discovered, input); found {
			at := strings.TrimSuffix(filepath.ToSlash(d.RelPath), ".md")
			if other(at, false) || g >= 0 && d.IsInRepo {
				add(gone[g])
				continue
			}
			if d.IsInRepo {
				return nil, agentInRepoError(input, d.RepoRelPath, modeFlag)
			}
			addAgent(d)
			continue
		}
		// As for skills, a repo also answers to its folder name, "_" optional.
		var matches []string
		for _, repo := range repos {
			if base := path.Base(repo); repo == path.Join(path.Dir(name), "_"+path.Base(name)) || base == name || base == "_"+name {
				if !other(repo, true) {
					matches = append(matches, repo)
				}
			}
		}
		switch len(matches) {
		case 0:
			if g < 0 {
				return nil, fmt.Errorf("agent %q not found in %s", input, agentsDir)
			}
			add(gone[g])
		case 1:
			addRepo(matches[0])
		default:
			return nil, fmt.Errorf("%q matches several tracked repos: %s; use the full path", input, strings.Join(matches, ", "))
		}
	}

	if len(opts.groups) == 0 {
		return targets, nil
	}
	before := len(seen)
	var onDisk []string // a group whose agents are all gone has no folder
	for _, group := range opts.groups {
		found := false
		for _, g := range gone {
			if group := path.Clean(group); g.Name == group && g.Repo || matchesAnyGroup(g.Name, []string{group}) {
				add(g)
				found = true
			}
		}
		if _, err := os.Stat(filepath.Join(agentsDir, group)); !found || err == nil {
			onDisk = append(onDisk, group)
		}
	}
	groups, err := validateAgentGroups(onDisk, agentsDir)
	if err != nil {
		return nil, err
	}
	for _, repo := range repos {
		if slices.Contains(groups, repo) || matchesAnyGroup(repo, groups) {
			addRepo(repo)
		}
	}
	matched := len(seen) > before
	for _, d := range discovered {
		if !matchesAnyGroup(d.RelPath, groups) {
			continue
		}
		matched = true
		if !d.IsInRepo {
			addAgent(d)
		} else if !seen[filepath.Join(agentsDir, filepath.FromSlash(d.RepoRelPath))] {
			return nil, agentInRepoError(strings.TrimSuffix(d.RelPath, ".md"), d.RepoRelPath, modeFlag)
		}
	}
	if !matched {
		return nil, fmt.Errorf("no agents found in group(s): %s", strings.Join(opts.groups, ", "))
	}
	return targets, nil
}

// goneAgents lists the recorded agents and repos that are no longer on disk.
// `install` installs those again, so they have to be removable, and so do the
// ones a project names that were never installed here.
func goneAgents(agentsDir string, project *config.ProjectAgents) ([]agentRemoval, error) {
	recorded, err := install.RecordedAgents(agentsDir)
	if err != nil {
		return nil, err
	}
	if project != nil {
		absent, err := project.Absent()
		if err != nil {
			return nil, err
		}
		recorded = append(recorded, absent...)
	}
	var gone []agentRemoval
	seen := map[string]bool{}
	for _, d := range recorded {
		if d.Present || seen[d.Name] {
			continue
		}
		seen[d.Name] = true
		file := filepath.Join(agentsDir, filepath.FromSlash(d.Name))
		if !d.Entry.Tracked {
			file += ".md"
		}
		gone = append(gone, agentRemoval{Agent: uninstall.Agent{Name: d.Name, File: file, Repo: d.Entry.Tracked, Gone: true}})
	}
	return gone, nil
}

func agentInRepoError(name, repo, modeFlag string) error {
	return fmt.Errorf("agent %q is inside a tracked repo; uninstall the repo instead: skillshare uninstall agents %s%s", name, shellArg(repo), modeFlag)
}

func logUninstallAgentOp(cfgPath string, names, recordOnly []string, removed, failed int, dryRun bool, start time.Time) {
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
	if len(recordOnly) > 0 {
		e.Args["record_only"] = recordOnly
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}
