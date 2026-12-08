package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

func installExtra(raw string, opts install.InstallOptions, root, projectRoot string, extras *[]config.ExtraConfig, save func() error, parseOpts install.ParseOptions) (installLogSummary, error) {
	summary := installLogSummary{Source: raw, DryRun: opts.DryRun}
	source, err := install.ParseSourceWithOptions(raw, parseOpts)
	if err != nil || source == nil || !source.IsGit() {
		return summary, fmt.Errorf("extra source must be a git source")
	}
	name := opts.Name
	if name == "" {
		name = source.Name
	}
	if err := config.ValidateExtraName(name); err != nil {
		return summary, err
	}
	for _, e := range *extras {
		if strings.EqualFold(e.Name, name) {
			if e.Name != name || e.Remote == "" || e.Remote != raw {
				return summary, fmt.Errorf("extra %q already exists in config", name)
			}
			if e.Branch != opts.Branch && !opts.Update && !opts.Force {
				return summary, fmt.Errorf("extra %q follows a different branch; use --update to change it", name)
			}
		}
	}
	if err := config.ValidateExtraRemote(config.ExtraConfig{Name: name, Remote: raw, Branch: opts.Branch}); err != nil {
		return summary, err
	}
	var lock *install.ExtrasLock
	if projectRoot != "" {
		lock, err = install.LoadExtrasLock(projectdir.Resolve(projectRoot))
		if err != nil {
			return summary, err
		}
	}
	source.Name, source.Branch, source.RequireCommit = name, opts.Branch, true
	opts.SourceDir, opts.SourceFollow = root, nil
	start := time.Now()
	result, err := install.Install(source, filepath.Join(root, name), opts)
	if errors.Is(err, install.ErrSkipSameRepo) {
		err = nil
		result = &install.InstallResult{Action: "skipped"}
	}
	if err != nil {
		return summary, err
	}
	if result != nil && result.Action != "skipped" {
		renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, result)
		printInstallRow(name, filepath.Join(root, name), opts.DryRun, start)
	}
	if result != nil && result.Action == "skipped" {
		summary.SkippedSkills = append(summary.SkippedSkills, name)
	} else {
		summary.InstalledSkills = append(summary.InstalledSkills, name)
	}
	summary.SkillCount = len(summary.InstalledSkills)
	if opts.DryRun {
		return summary, nil
	}
	idx, _ := findExtraByName(*extras, name)
	if idx < 0 {
		*extras = append(*extras, config.ExtraConfig{Name: name, Remote: raw, Branch: opts.Branch})
	} else {
		(*extras)[idx].Branch = opts.Branch
	}
	if err := save(); err != nil {
		return summary, err
	}
	if lock != nil {
		store, err := install.LoadMetadata(root)
		if err != nil {
			return summary, err
		}
		commit := install.InstalledCommit(filepath.Join(root, name), store.GetByPath(name))
		if len(commit) != 40 || !install.IsCommitSHA(commit) {
			return summary, fmt.Errorf("extra %q installed but its commit could not be recorded", name)
		}
		lock.Set(name, raw, commit)
		if err := lock.Save(projectdir.Resolve(projectRoot)); err != nil {
			return summary, err
		}
		if dir, prefix := config.ProjectGitignoreTarget(projectRoot, root); dir != "" {
			if err := install.UpdateGitIgnore(dir, path.Join(prefix, name)+"/"); err != nil {
				return summary, err
			}
			if err := install.UpdateGitIgnoreFiles(dir, []string{path.Join(prefix, ".metadata.json")}); err != nil {
				return summary, err
			}
		}
	}
	if result != nil && result.Action == "skipped" {
		ui.Note(fmt.Sprintf("Extra %s already installed", name))
	} else {
		ui.Note(fmt.Sprintf("Extra %s installed", name))
	}
	return summary, nil
}

func restoreMissingExtras(extras []config.ExtraConfig, root, projectRoot string, opts install.InstallOptions, parseOpts install.ParseOptions) ([]string, error) {
	var lock *install.ExtrasLock
	var err error
	if projectRoot != "" {
		lock, err = install.LoadExtrasLock(projectdir.Resolve(projectRoot))
		if err != nil {
			return nil, err
		}
	}
	var restored []string
	for _, e := range extras {
		if e.Remote == "" {
			continue
		}
		if err := config.ValidateExtraConfig(e); err != nil {
			return restored, err
		}
		if err := config.ValidateExtraName(e.Name); err != nil {
			return restored, err
		}
		dest := filepath.Join(root, e.Name)
		if _, err := os.Stat(dest); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return restored, err
		}
		source, err := install.ParseSourceWithOptions(e.Remote, parseOpts)
		if err != nil || source == nil || !source.IsGit() {
			return restored, fmt.Errorf("invalid remote for extra %q", e.Name)
		}
		source.Name, source.Branch, source.RequireCommit = e.Name, e.Branch, true
		if lock != nil {
			source.Commit = lock.PinFor(e.Name, e.Remote)
			source.Locked = source.Commit != ""
		}
		extraOpts := opts
		extraOpts.SourceDir = root
		extraOpts.SourceFollow = nil
		extraOpts.Update = false
		if _, err := install.Install(source, dest, extraOpts); err != nil {
			return restored, err
		}
		restored = append(restored, e.Name)
	}
	return restored, nil
}
