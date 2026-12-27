package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/projects"
	"skillshare/internal/ui"
)

// An extra declared inside a project is addressed as <project>@<extra>. The
// commands below edit it through projects.Service.EditExtras, the same layer
// the dashboard uses, so it is saved where its project is declared and checked
// like any project edit. Target paths are relative to the project folder.

// parseProjectExtra reports whether name addresses an extra of a project.
// Project extras live in the global config, so project mode refuses them.
func parseProjectExtra(mode runMode, name string) (project, extra string, ok bool, err error) {
	project, extra, ok = config.SplitProjectTarget(name)
	if ok && mode == modeProject {
		return "", "", false, fmt.Errorf("%s is an extra of project %s, which is managed from the global config; run the command with -g", name, project)
	}
	return project, extra, ok, nil
}

// editProjectExtras runs edit under the project config lock.
func editProjectExtras(project string, opts projects.ExtrasOptions, edit projects.ExtrasEdit) (projects.ExtrasResult, error) {
	path := config.ReadOnlyConfigPath()
	release, err := projects.LockConfig(context.Background(), path)
	if err != nil {
		return projects.ExtrasResult{}, err
	}
	defer release()
	cfg, err := config.LoadReadOnlyPath(path)
	if err != nil {
		return projects.ExtrasResult{}, err
	}
	return projects.NewService(path, func() (*config.Config, error) { return cfg, nil }).EditExtras(project, opts, edit)
}

// lookupProjectExtra returns an extra of a project as sync sees it.
func lookupProjectExtra(project, extra string) (config.ExtraConfig, error) {
	cfg, err := config.LoadReadOnlyPath(config.ReadOnlyConfigPath())
	if err != nil {
		return config.ExtraConfig{}, err
	}
	_, found, err := projects.LookupExtra(cfg, project, extra)
	return found, err
}

// logProjectExtra writes the oplog entry of an operation on a project extra.
func logProjectExtra(op, project string, start time.Time, opErr error, args map[string]any) {
	e := oplog.NewEntry(op, statusFromErr(opErr), time.Since(start))
	args["project"] = project
	args["scope"] = "global"
	e.Args = args
	if opErr != nil {
		e.Message = opErr.Error()
	}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

// removeProjectExtra drops an extra from its project. With prune, what it
// delivered into the project folder is taken out first. It prints nothing, so
// the list view can use it too.
func removeProjectExtra(project, extra string, prune bool) (projects.ExtrasResult, error) {
	start := time.Now()
	res, err := editProjectExtras(project, projects.ExtrasOptions{Prune: prune, Extra: extra}, projects.RemoveExtra(extra))
	logProjectExtra("extras-remove", project, start, err, map[string]any{"name": config.ProjectTargetName(project, extra), "prune": prune})
	if err != nil {
		return res, err
	}
	// The source folder goes only when nothing is left in it.
	for _, e := range res.Before {
		if e.Name == config.ProjectTargetName(project, extra) {
			cleanEmptyExtrasDirQuiet(e.Source)
		}
	}
	return res, nil
}

// setProjectExtraTarget changes one target of a project extra, given by its
// path in the project folder or its absolute path. It prints nothing.
func setProjectExtraTarget(project, extra, target string, fn func(config.ExtraConfig, *config.ExtraTargetConfig) error) error {
	start := time.Now()
	_, err := editProjectExtras(project, projects.ExtrasOptions{Extra: extra}, projects.UpdateTarget(extra, target, fn))
	logProjectExtra("extras-mode", project, start, err, map[string]any{"name": config.ProjectTargetName(project, extra), "target": target})
	return err
}

// extrasInitProjectExtra creates <project>@<extra>.
func extrasInitProjectExtra(project string, o extrasInitOptions, start time.Time) error {
	extra := o.extra()
	add := projects.AddExtra(extra)
	if o.force {
		add = func(c projects.ExtrasContext, extras []config.ExtraConfig) ([]config.ExtraConfig, error) {
			if i := slices.IndexFunc(extras, func(e config.ExtraConfig) bool { return e.Name == o.name }); i >= 0 {
				extras = slices.Delete(extras, i, i+1)
			}
			return projects.AddExtra(extra)(c, extras)
		}
	}
	res, err := editProjectExtras(project, projects.ExtrasOptions{Extra: o.name, CreateSource: true}, add)
	logProjectExtra("extras-init", project, start, err, map[string]any{"name": config.ProjectTargetName(project, o.name), "targets": len(o.targets)})
	if err != nil {
		return err
	}
	full := config.ProjectTargetName(project, o.name)
	for _, e := range res.After {
		if e.Name != full {
			continue
		}
		width := ui.RowWidth("Source", "Target")
		ui.Row(ui.MarkNone, "Source", shortenPath(e.Source), width)
		for _, t := range e.Targets {
			ui.Row(ui.MarkNone, "Target", shortenPath(t.Path), width)
		}
		fmt.Println()
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Created extra %s", full), 0)
	ui.Next("skillshare sync extras -g", "sync it")
	for _, old := range res.Before {
		for _, e := range res.After {
			if old.Name == full && e.Name == full && e.File == "" {
				noteOldExtraLinks(oldExtraLinkDirs(old, old.Source, e.Source), "-g")
			}
		}
	}
	return nil
}

// extrasRemoveProjectExtra implements `extras remove <project>@<extra>`.
func extrasRemoveProjectExtra(project, extra string, force, prune bool) error {
	full := config.ProjectTargetName(project, extra)
	found, err := lookupProjectExtra(project, extra)
	if err != nil {
		return err
	}
	if !force {
		ui.Warning("This removes %q from project %s", full, project)
		ui.Note(fmt.Sprintf("Source files in %s stay", shortenPath(found.Source)))
		if prune {
			ui.Note("Files it delivered into the project folder are taken out")
		} else {
			ui.Note("Files it delivered into the project folder stay; add --prune to take them out")
		}
		fmt.Println()
		ok, err := ui.ConfirmAction("Remove?", false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}
	res, err := removeProjectExtra(project, extra, prune)
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Removed %q from project %s", full, project), 0)
	if prune && res.Detach != nil && len(res.Detach.Removed) > 0 {
		ui.Note(fmt.Sprintf("Cleared %s from the project folder", plural(len(res.Detach.Removed), "file")))
	}
	if prune && res.Detach != nil {
		warnExtraFilesKept(res.Detach.Retained)
	}
	return nil
}

// extrasAddTargetProjectExtra implements `extras <project>@<extra> --add-target`.
func extrasAddTargetProjectExtra(project, extra, path, syncMode, as string, flatten bool, start time.Time) error {
	target := config.ExtraTargetConfig{Path: path, Mode: syncMode, Flatten: flatten, As: as}
	res, err := editProjectExtras(project, projects.ExtrasOptions{Extra: extra}, projects.AddTarget(extra, target))
	logProjectExtra("extras-target", project, start, err, map[string]any{"name": config.ProjectTargetName(project, extra), "target": path, "action": "add", "mode": syncMode})
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Added target %s to %s", shortenPath(projects.TargetPath(res.Folder, path)), config.ProjectTargetName(project, extra)), 0)
	ui.Next("skillshare sync extras -g", "sync the new target")
	return nil
}

// extrasRemoveTargetProjectExtra implements `extras <project>@<extra> --remove-target`.
func extrasRemoveTargetProjectExtra(project, extra, path string, prune bool, start time.Time) error {
	res, err := editProjectExtras(project, projects.ExtrasOptions{Extra: extra, Prune: prune}, projects.RemoveTarget(extra, path))
	logProjectExtra("extras-target", project, start, err, map[string]any{"name": config.ProjectTargetName(project, extra), "target": path, "action": "remove", "prune": prune})
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Removed target %s from %s", shortenPath(projects.TargetPath(res.Folder, path)), config.ProjectTargetName(project, extra)), 0)
	if prune {
		ui.Note(fmt.Sprintf("Pruned %s", plural(len(res.Detach.Removed), "file")))
		warnExtraFilesKept(res.Detach.Retained)
	} else {
		ui.Note("Synced files left in place; add --prune to take them out")
	}
	return nil
}

// extrasModeProjectExtra implements the mode, flatten and filter flags for a project extra.
func extrasModeProjectExtra(project, extra, target, syncMode string, flattenSet, flatten bool, filters filterUpdateOpts, start time.Time) error {
	var changes []string
	apply := func(e config.ExtraConfig, t *config.ExtraTargetConfig) error {
		changes = nil
		if syncMode != "" {
			t.Mode = syncMode
		}
		if flattenSet {
			t.Flatten = flatten
		}
		if filters.hasUpdates() {
			filterChanges, err := applyFilterUpdates(&t.Include, &t.Exclude, filters)
			if err != nil {
				return err
			}
			changes = filterChanges
		}
		return config.ValidateExtraFlatten(t.Flatten, t.Mode)
	}
	var edit projects.ExtrasEdit
	if target == "" && flattenSet && syncMode == "" && !filters.hasUpdates() {
		// Flatten alone applies to every target.
		edit = projects.UpdateTargets(extra, apply)
	} else {
		edit = projects.UpdateTarget(extra, target, apply)
	}
	res, err := editProjectExtras(project, projects.ExtrasOptions{Extra: extra}, edit)
	logProjectExtra("extras-mode", project, start, err, map[string]any{"name": config.ProjectTargetName(project, extra), "target": target, "mode": syncMode, "flatten": flatten})
	if err != nil {
		return err
	}
	var parts []string
	if syncMode != "" {
		parts = append(parts, "mode="+syncMode)
	}
	if flattenSet {
		parts = append(parts, fmt.Sprintf("flatten=%v", flatten))
	}
	parts = append(parts, changes...)
	where := "targets"
	if target != "" {
		where = "target " + shortenPath(projects.TargetPath(res.Folder, target))
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Updated %s %s: %s", config.ProjectTargetName(project, extra), where, strings.Join(parts, ", ")), 0)
	return nil
}

// extrasCollectProjectExtra implements `extras collect <project>@<extra>`.
func extrasCollectProjectExtra(project, extra, fromPath string, dryRun, force bool, start time.Time) error {
	cfg, err := config.LoadReadOnlyPath(config.ReadOnlyConfigPath())
	if err != nil {
		return err
	}
	root, found, err := projects.LookupExtra(cfg, project, extra)
	if err != nil {
		return err
	}
	folder := config.ExpandPath(root)
	if fromPath != "" {
		fromPath = projects.TargetPath(folder, fromPath)
	}
	resolved, target, err := resolveCollectExtra([]config.ExtraConfig{found}, found.Name, fromPath, modeGlobal, "")
	if err != nil {
		return err
	}
	if target.Extension != "" {
		ui.Warning("Skipping %s — managed by extension %q (one-way; collect not supported)", shortenPath(target.Path), target.Extension)
		return nil
	}
	return runCollect(resolved.Source, target.Path, found.Name, target, dryRun, force, "global", config.ConfigPath(), start, "")
}
