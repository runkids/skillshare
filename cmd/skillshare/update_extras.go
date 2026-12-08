package main

import (
	"fmt"
	"path/filepath"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

func cmdUpdateExtras(args []string, root string, project bool, start time.Time) error {
	jsonRequested := hasFlag(args, "--json")
	fail := func(err error) error {
		if jsonRequested {
			return writeJSONError(err)
		}
		return err
	}
	opts, help, err := parseUpdateArgs(args)
	if help {
		if err != nil {
			return fail(err)
		}
		printUpdateHelp()
		return nil
	}
	if err != nil {
		return fail(err)
	}
	if opts.merge || opts.diff || opts.prune || opts.discover || len(opts.groups) > 0 {
		return fail(fmt.Errorf("unsupported option for update extras"))
	}
	var extras []config.ExtraConfig
	var sourceRoot, cfgPath string
	var parseOpts install.ParseOptions
	if project {
		cfg, e := config.LoadProject(root)
		if e != nil {
			return fail(e)
		}
		extras, sourceRoot, cfgPath, parseOpts = cfg.Extras, cfg.EffectiveExtrasSource(root), config.ProjectConfigPath(root), parseOptsFromProjectConfig(cfg)
		if opts.threshold == "" {
			opts.threshold = cfg.Audit.BlockThreshold
		}
	} else {
		cfg, e := config.Load()
		if e != nil {
			return fail(e)
		}
		extras, sourceRoot, cfgPath, parseOpts = cfg.Extras, cfg.EffectiveExtrasSource(), config.ConfigPath(), parseOptsFromConfig(cfg)
		if opts.threshold == "" {
			opts.threshold = cfg.Audit.BlockThreshold
		}
	}
	if !project {
		root = ""
	}
	jsonUI := newJSONUISuppressor(opts.jsonOutput)
	defer jsonUI.Flush()
	fail = func(err error) error {
		if jsonRequested {
			jsonUI.Flush()
			return writeJSONError(err)
		}
		return err
	}
	result := &updateResult{}
	store, err := install.LoadMetadata(sourceRoot)
	if err != nil {
		return fail(err)
	}
	var lock *install.ExtrasLock
	if project {
		lock, err = install.LoadExtrasLock(projectdir.Resolve(root))
		if err != nil {
			return fail(err)
		}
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
		idx, extra := findExtraByName(extras, name)
		if idx < 0 || extra.Remote == "" {
			err = fmt.Errorf("remote extra %q not found", name)
			break
		}
		if e := config.ValidateExtraConfig(extra); e != nil {
			err = e
			break
		}
		if e := config.ValidateExtraName(name); e != nil {
			err = e
			break
		}
		dest := filepath.Join(sourceRoot, name)
		entry := store.GetByPath(name)
		if entry != nil && !opts.force && entry.LocallyModified(dest) {
			result.skipped++
			ui.Warning("%s has local edits; skipped", name)
			continue
		}
		source, e := install.ParseSourceWithOptions(extra.Remote, parseOpts)
		if e != nil {
			err = e
			break
		}
		source.Name, source.Branch, source.RequireCommit = name, extra.Branch, true
		io := install.InstallOptions{Kind: "extra", SourceDir: sourceRoot, AuditProjectRoot: root, Update: true, Force: opts.force, AuditOverride: opts.force, Reinstall: opts.force, DryRun: opts.dryRun, SkipAudit: opts.skipAudit, AuditThreshold: opts.threshold, AuditConfirm: interactiveAuditConfirm(opts.jsonOutput, "Update anyway?", "updated")}
		_, e = install.Install(source, dest, io)
		if e != nil {
			err = e
			break
		}
		result.updated++
		if lock != nil && !opts.dryRun {
			fresh, e := install.LoadMetadata(sourceRoot)
			if e != nil {
				err = e
				break
			}
			commit := install.InstalledCommit(dest, fresh.GetByPath(name))
			if len(commit) != 40 || !install.IsCommitSHA(commit) {
				err = fmt.Errorf("extra %q updated but its commit could not be recorded", name)
				break
			}
			lock.Set(name, extra.Remote, commit)
			if e = lock.Save(projectdir.Resolve(root)); e != nil {
				err = e
				break
			}
		}
	}
	logUpdateOp(cfgPath, names, opts, map[bool]string{true: "project", false: "global"}[project], start, err, result)
	if opts.jsonOutput {
		jsonUI.Flush()
		return updateOutputJSON(result, opts.dryRun, project, start, err)
	}
	if err == nil {
		verb := "Updated"
		if opts.dryRun {
			verb = "Would update"
		}
		ui.Done(ui.MarkOK, fmt.Sprintf("%s %d extra(s), skipped %d", verb, result.updated, result.skipped), time.Since(start))
	}
	return err
}
