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
		if strings.EqualFold(e.Name, name) && (e.Name != name || e.Remote != raw) {
			return summary, fmt.Errorf("extra %q already exists in config", name)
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
	source.Name = name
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
	result, err := installExtraWithRetainedSource(source, filepath.Join(root, name), root, opts, *extras)
	skipped := errors.Is(err, install.ErrSkipSameRepo)
	if err != nil && !skipped {
		return summary, err
	}
	if skipped {
		if idx, existing := findExtraByName(*extras, name); idx >= 0 && existing.Branch != opts.Branch {
			return summary, fmt.Errorf("extra %q is installed with a different branch; use --update to change it", name)
		}
		summary.SkippedExtras = append(summary.SkippedExtras, name)
	} else {
		renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, result)
		printInstallRow(name, filepath.Join(root, name), opts.DryRun, start)
		summary.InstalledExtras = append(summary.InstalledExtras, name)
	}
	if opts.DryRun {
		return summary, nil
	}
	idx, _ := findExtraByName(*extras, name)
	if idx < 0 {
		*extras = append(*extras, config.ExtraConfig{Name: name, Remote: raw, Branch: opts.Branch})
	} else if !skipped {
		(*extras)[idx].Branch = opts.Branch
	}
	if err := save(); err != nil {
		return summary, err
	}
	if _, err := recordInstalledExtra(lock, name, raw, root, projectRoot); err != nil {
		return summary, err
	}

	if skipped {
		ui.Note(fmt.Sprintf("Extra %s already installed", name))
		hint := "skillshare install " + raw + " --kind extra --name " + name + " --update"
		if opts.Branch != "" {
			hint += " --branch " + opts.Branch
		}
		ui.Next(hint, "update to the latest revision")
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
	return entry == nil || entry.RepoURL == "" || len(entry.FileHashes) == 0 || entry.LocallyModified(dest)
}

// recordInstalledExtra returns the full commit an installed extra is at and,
// in a project, pins it and ignores the fetched files.
func recordInstalledExtra(lock *install.ExtrasLock, name, remote, root, projectRoot string) (string, error) {
	store, _, err := install.ReadMetadata(root)
	if err != nil {
		return "", err
	}
	commit := install.InstalledCommit(filepath.Join(root, name), store.GetByPath(name))
	if (len(commit) != 40 && len(commit) != 64) || !install.IsCommitSHA(commit) {
		return "", fmt.Errorf("extra %q installed but its commit could not be recorded", name)
	}
	if lock == nil {
		return commit, nil
	}
	lock.Set(name, remote, commit)
	if err := lock.Save(projectdir.Resolve(projectRoot)); err != nil {
		return "", err
	}
	if dir, prefix := config.ProjectGitignoreTarget(projectRoot, root); dir != "" {
		if err := install.UpdateGitIgnore(dir, path.Join(prefix, name)+"/"); err != nil {
			ui.Warning("Failed to update .gitignore; fetched files may be tracked: %v", err)
		}
		if err := install.UpdateGitIgnoreFiles(dir, []string{path.Join(prefix, ".metadata.json")}); err != nil {
			ui.Warning("Failed to update .gitignore; fetched files may be tracked: %v", err)
		}
	}
	return commit, nil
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
		ok, itemErr := restoreOneExtra(e, extras[:i], root, projectRoot, opts, parseOpts, lock)
		if itemErr != nil {
			err = errors.Join(err, fmt.Errorf("extra %s: %w", e.Name, itemErr))
		} else if ok {
			restored = append(restored, e.Name)
		}
	}
	return restored, err
}

func restoreOneExtra(e config.ExtraConfig, previous []config.ExtraConfig, root, projectRoot string, opts install.InstallOptions, parseOpts install.ParseOptions, lock *install.ExtrasLock) (bool, error) {
	if e.Remote == "" {
		return false, nil
	}
	if err := config.ValidateExtraNameUnique(e.Name, previous); err != nil {
		return false, err
	}
	source, err := remoteExtraSource(e, parseOpts)
	if err != nil {
		return false, err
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
			return false, err
		}
		entry := store.GetByPath(e.Name)
		if !opts.Force && (pin == "" || install.InstalledCommit(dest, entry) == pin) {
			return false, nil
		}
		if !opts.Force && extraHasLocalChanges(dest, entry) {
			ui.Warning("%s has local edits; skipped", e.Name)
			return false, nil
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	source.Commit, source.Locked = pin, pin != ""
	opts.SourceDir, opts.SourceFollow, opts.Kind, opts.Update = root, nil, "extra", exists
	result, err := install.Install(source, dest, opts)
	if err != nil {
		return false, err
	}
	if result != nil {
		renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, result)
	}
	if !opts.DryRun {
		if _, err := recordInstalledExtra(lock, e.Name, e.Remote, root, projectRoot); err != nil {
			return false, err
		}
	}
	return true, nil
}

// remoteExtraSource validates a declared remote extra and parses its source.
func remoteExtraSource(e config.ExtraConfig, parseOpts install.ParseOptions) (*install.Source, error) {
	if err := config.ValidateExtraConfig(e); err != nil {
		return nil, err
	}
	if err := config.ValidateExtraName(e.Name); err != nil {
		return nil, err
	}
	source, err := install.ParseSourceWithOptions(e.Remote, parseOpts)
	if err != nil || source == nil || !source.IsGit() {
		return nil, fmt.Errorf("invalid remote for extra %q", e.Name)
	}
	source.Name = e.Name
	if e.Branch != "" {
		source.Branch = e.Branch
	}
	return source, nil
}

// A removed declaration leaves its source on disk. Reuse it only after the
// installer confirms its origin and the recorded content is still unchanged.
func installExtraWithRetainedSource(source *install.Source, dest, root string, opts install.InstallOptions, extras []config.ExtraConfig) (*install.InstallResult, error) {
	result, err := install.Install(source, dest, opts)
	if !errors.Is(err, install.ErrSkipSameRepo) {
		return result, err
	}
	if idx, _ := findExtraByName(extras, source.Name); idx >= 0 {
		return result, err
	}
	store, _, readErr := install.ReadMetadata(root)
	if readErr != nil {
		return nil, readErr
	}
	if extraHasLocalChanges(dest, store.GetByPath(source.Name)) {
		return nil, fmt.Errorf("extra %q has local edits or is unrecorded; use --force to replace it", source.Name)
	}
	opts.Update = true
	return install.Install(source, dest, opts)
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
