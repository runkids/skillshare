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
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

func installExtra(raw string, opts install.InstallOptions, root, projectRoot string, extras *[]config.ExtraConfig, save func() error, parseOpts install.ParseOptions) (installLogSummary, error) {
	summary := installLogSummary{Source: raw, DryRun: opts.DryRun}
	source, err := install.ParseSourceWithOptions(raw, parseOpts)
	if err != nil {
		return summary, err
	}
	if source == nil || !source.IsGit() {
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
	source.Name, source.RequireCommit = name, true
	if opts.Branch != "" {
		source.Branch = opts.Branch
	}
	if opts.Update && !opts.Force {
		store, _, err := install.ReadMetadata(root)
		if err != nil {
			return summary, err
		}
		if extraHasLocalChanges(filepath.Join(root, name), store.GetByPath(name)) {
			return summary, fmt.Errorf("extra %q has local edits or is unrecorded; use --force to replace it", name)
		}
	}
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
	if err := recordInstalledExtra(lock, name, raw, root, projectRoot); err != nil {
		return summary, err
	}

	if result != nil && result.Action == "skipped" {
		ui.Note(fmt.Sprintf("Extra %s already installed", name))
		store, _, readErr := install.ReadMetadata(root)
		if readErr == nil {
			current := install.InstalledCommit(filepath.Join(root, name), store.GetByPath(name))
			latest, remoteErr := git.GetRemoteRefHashWithAuth(source.CloneURL, source.Branch, parseOpts)
			if remoteErr == nil && current != "" && latest != "" && current != latest {
				ui.Next("skillshare update extras "+name, "update to the latest revision")
			}
		}
	} else {
		ui.Note(fmt.Sprintf("Extra %s installed", name))
		ui.Next("skillshare extras "+name+" --add-target <path>", "add a target")
	}
	return summary, nil
}

func extraHasLocalChanges(dest string, entry *install.MetadataEntry) bool {
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		return false
	}
	return entry == nil || entry.LocallyModified(dest)
}

func recordInstalledExtra(lock *install.ExtrasLock, name, remote, root, projectRoot string) error {
	if lock == nil {
		return nil
	}
	store, _, err := install.ReadMetadata(root)
	if err != nil {
		return err
	}
	commit := install.InstalledCommit(filepath.Join(root, name), store.GetByPath(name))
	if (len(commit) != 40 && len(commit) != 64) || !install.IsCommitSHA(commit) {
		return fmt.Errorf("extra %q installed but its commit could not be recorded", name)
	}
	lock.Set(name, remote, commit)
	if err := lock.Save(projectdir.Resolve(projectRoot)); err != nil {
		return err
	}
	if dir, prefix := config.ProjectGitignoreTarget(projectRoot, root); dir != "" {
		if err := install.UpdateGitIgnore(dir, path.Join(prefix, name)+"/"); err != nil {
			return err
		}
		if err := install.UpdateGitIgnoreFiles(dir, []string{path.Join(prefix, ".metadata.json")}); err != nil {
			return err
		}
	}
	return nil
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
	for i, e := range extras {
		if e.Remote == "" {
			continue
		}
		if err := config.ValidateExtraNameUnique(e.Name, extras[:i]); err != nil {
			return restored, err
		}
		if err := config.ValidateExtraConfig(e); err != nil {
			return restored, err
		}
		if err := config.ValidateExtraName(e.Name); err != nil {
			return restored, err
		}
		dest := filepath.Join(root, e.Name)
		pin := ""
		if lock != nil {
			pin = lock.PinFor(e.Name, e.Remote)
		}
		exists := false
		if _, err := os.Stat(dest); err == nil {
			exists = true
			store, _, err := install.ReadMetadata(root)
			if err != nil {
				return restored, err
			}
			entry := store.GetByPath(e.Name)
			if (!opts.Force && !opts.Update) || pin == "" || install.InstalledCommit(dest, entry) == pin {
				continue
			}
			if !opts.Force && extraHasLocalChanges(dest, entry) {
				ui.Warning("%s has local edits; skipped", e.Name)
				continue
			}
		} else if !os.IsNotExist(err) {
			return restored, err
		}
		source, err := install.ParseSourceWithOptions(e.Remote, parseOpts)
		if err != nil || source == nil || !source.IsGit() {
			return restored, fmt.Errorf("invalid remote for extra %q", e.Name)
		}
		source.Name, source.RequireCommit = e.Name, true
		if e.Branch != "" {
			source.Branch = e.Branch
		}
		if lock != nil {
			source.Commit = lock.PinFor(e.Name, e.Remote)
			source.Locked = source.Commit != ""
		}
		extraOpts := opts
		extraOpts.SourceDir = root
		extraOpts.SourceFollow = nil
		extraOpts.Kind = "extra"
		extraOpts.Update = exists
		result, err := install.Install(source, dest, extraOpts)
		if err != nil {
			return restored, err
		}
		if result != nil {
			renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, result)
		}
		if !opts.DryRun {
			if err := recordInstalledExtra(lock, e.Name, e.Remote, root, projectRoot); err != nil {
				return restored, err
			}
		}
		restored = append(restored, e.Name)
	}
	return restored, nil
}
