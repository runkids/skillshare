package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

func cmdUpdateExtras(args []string, root string, project bool, start time.Time) error {
	opts, help, err := parseUpdateArgs(args)
	if help && err == nil {
		printUpdateHelp()
		return nil
	}
	if err == nil && (opts.merge || opts.diff || opts.prune || opts.discover || len(opts.groups) > 0) {
		err = fmt.Errorf("unsupported option for update extras")
	}
	jsonUI := newJSONUISuppressor(hasFlag(args, "--json"))
	defer jsonUI.Flush()
	fail := func(err error) error {
		if hasFlag(args, "--json") {
			jsonUI.Flush()
			return writeJSONError(err)
		}
		return err
	}
	if err != nil {
		return fail(extraUpdateParseError(err))
	}
	var extras []config.ExtraConfig
	var sourceRoot, cfgPath, threshold string
	var parseOpts install.ParseOptions
	var lock *install.ExtrasLock
	if project {
		cfg, e := config.LoadProject(root)
		if e != nil {
			return fail(e)
		}
		extras, sourceRoot, cfgPath, parseOpts, threshold = cfg.Extras, cfg.EffectiveExtrasSource(root), config.ProjectConfigPath(root), parseOptsFromProjectConfig(cfg), cfg.Audit.BlockThreshold
		if lock, err = install.LoadExtrasLock(projectdir.Resolve(root)); err != nil {
			return fail(err)
		}
	} else {
		cfg, e := config.Load()
		if e != nil {
			return fail(e)
		}
		extras, sourceRoot, cfgPath, parseOpts, threshold = cfg.Extras, cfg.EffectiveExtrasSource(), config.ConfigPath(), parseOptsFromConfig(cfg), cfg.Audit.BlockThreshold
		root = ""
	}
	if opts.threshold == "" {
		opts.threshold = threshold
	}
	result := &updateResult{}
	store, _, err := install.ReadMetadata(sourceRoot)
	if err != nil {
		return fail(err)
	}
	names := opts.names
	if opts.all {
		for _, e := range extras {
			if e.Remote != "" {
				names = append(names, e.Name)
			}
		}
	}
	for _, name := range names {
		itemErr := updateOneExtra(name, extras, sourceRoot, root, parseOpts, opts, store, lock, result)
		if itemErr != nil {
			if !isSecurityError(itemErr) {
				result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "failed", Error: itemErr.Error()})
			}
			err = errors.Join(err, fmt.Errorf("extra %s: %w", name, itemErr))
		}
	}
	logUpdateOp(cfgPath, names, opts, map[bool]string{true: "project", false: "global"}[project], start, err, result)
	if opts.jsonOutput {
		jsonUI.Flush()
		return updateOutputJSON(result, opts.dryRun, project, start, err)
	}
	if err == nil {
		verb, count := "Updated", result.updated
		if opts.dryRun {
			verb, count = "Would update", len(names)
		}
		ui.Done(ui.MarkOK, fmt.Sprintf("%s %d extra(s), skipped %d", verb, count, result.skipped), time.Since(start))
	}
	return err
}

func extraUpdateParseError(err error) error {
	if err.Error() == "specify a skill or repo name, or use --all" {
		return fmt.Errorf("specify an extra name, or use --all")
	}
	return err
}

func missingExtraRestoreHint(extra config.ExtraConfig, project bool) string {
	if extra.Remote == "" {
		return ""
	}
	if project {
		return " · run skillshare install -p"
	}
	return " · run skillshare install -g"
}

func updateOneExtra(name string, extras []config.ExtraConfig, sourceRoot, root string, parseOpts install.ParseOptions, opts *updateOptions, store *install.MetadataStore, lock *install.ExtrasLock, result *updateResult) error {
	idx, extra := findExtraByName(extras, name)
	if idx < 0 || extra.Remote == "" {
		return fmt.Errorf("remote extra %q not found", name)
	}
	source, e := remoteExtraSource(extra, parseOpts)
	if e != nil {
		return e
	}
	dest := filepath.Join(sourceRoot, name)
	entry := store.GetByPath(name)
	before := install.InstalledCommit(dest, entry)
	modified := extraHasLocalChanges(dest, entry)
	if !opts.force && modified {
		result.skipped++
		result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "skipped", Error: "local edits or unrecorded directory"})
		ui.Warning("%s has local edits; skipped", name)
		return nil
	}
	io := install.InstallOptions{Kind: "extra", SourceDir: sourceRoot, AuditProjectRoot: root, Update: true, Force: opts.force, AuditOverride: opts.force, Reinstall: opts.force, DryRun: opts.dryRun, SkipAudit: opts.skipAudit, AuditThreshold: opts.threshold, AuditConfirm: interactiveAuditConfirm(opts.jsonOutput, "Update anyway?", "updated")}
	installed, e := install.Install(source, dest, io)
	if e != nil {
		if isSecurityError(e) {
			result.securityFailed++
			result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "security_blocked", Error: e.Error()})
		}
		return e
	}
	if installed != nil {
		renderInstallWarningsWithResult("", installed.Warnings, opts.auditVerbose, installed)
	}
	if opts.dryRun {
		result.skipped++
		return nil
	}
	commit, e := recordInstalledExtra(lock, name, extra.Remote, sourceRoot, root)
	if e != nil {
		return e
	}
	if before != commit || modified {
		result.updated++
		result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "updated"})
	} else {
		result.upToDate++
	}
	return nil
}
