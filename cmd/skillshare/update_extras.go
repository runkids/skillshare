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
	store, _, err := install.ReadMetadata(sourceRoot)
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
		before := install.InstalledCommit(dest, entry)
		modified := extraHasLocalChanges(dest, entry)
		if !opts.force && modified {
			result.skipped++
			result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "skipped", Error: "local edits or unrecorded directory"})
			ui.Warning("%s has local edits; skipped", name)
			continue
		}
		source, e := install.ParseSourceWithOptions(extra.Remote, parseOpts)
		if e != nil {
			err = e
			break
		}
		source.Name, source.RequireCommit = name, true
		if extra.Branch != "" {
			source.Branch = extra.Branch
		}
		io := install.InstallOptions{Kind: "extra", SourceDir: sourceRoot, AuditProjectRoot: root, Update: true, Force: opts.force, AuditOverride: opts.force, Reinstall: opts.force, DryRun: opts.dryRun, SkipAudit: opts.skipAudit, AuditThreshold: opts.threshold, AuditConfirm: interactiveAuditConfirm(opts.jsonOutput, "Update anyway?", "updated")}
		installed, e := install.Install(source, dest, io)
		if e != nil {
			if isSecurityError(e) {
				result.securityFailed++
				result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "security_blocked", Error: e.Error()})
			}
			err = e
			break
		}
		if installed != nil {
			renderInstallWarningsWithResult("", installed.Warnings, opts.auditVerbose, installed)
		}
		if opts.dryRun {
			result.skipped++
		} else {
			fresh, _, e := install.ReadMetadata(sourceRoot)
			if e != nil {
				err = e
				break
			}
			commit := install.InstalledCommit(dest, fresh.GetByPath(name))
			if (len(commit) != 40 && len(commit) != 64) || !install.IsCommitSHA(commit) {
				err = fmt.Errorf("extra %q updated but its commit could not be recorded", name)
				break
			}
			if before != commit || modified {
				result.updated++
				result.items = append(result.items, updateJSONItem{Name: name, Type: "extra", Status: "updated"})
			} else {
				result.upToDate++
			}
			if lock != nil {
				lock.Set(name, extra.Remote, commit)
				if e = lock.Save(projectdir.Resolve(root)); e != nil {
					err = e
					break
				}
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
		count := result.updated
		if opts.dryRun {
			count = len(names)
		}
		ui.Done(ui.MarkOK, fmt.Sprintf("%s %d extra(s), skipped %d", verb, count, result.skipped), time.Since(start))
	}
	return err
}
