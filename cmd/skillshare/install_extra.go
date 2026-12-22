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
	"skillshare/internal/utils"
)

func checkExtraSourceCollision(name, root, projectRoot string, declared []config.ExtraConfig) error {
	dest := filepath.Join(root, name)
	idx, _ := findExtraByName(declared, name)
	for _, e := range declared {
		// Single-file extras only read installed files. Collect can write into folder sources.
		if e.Name == name || (e.File != "" && idx >= 0) {
			continue
		}
		dir := config.ResolveExtrasSourceDir(e, root, "")
		if projectRoot != "" {
			dir = config.ResolveExtrasSourceDirProject(e, root, projectRoot)
		}
		if utils.PathsEqual(dir, dest) || utils.PathHasPrefix(dir, dest+string(filepath.Separator)) {
			return fmt.Errorf("extra %q would replace the source of extra %q", name, e.Name)
		}
	}
	return nil
}

func installExtra(raw string, opts install.InstallOptions, root, projectRoot string, extras *[]config.ExtraConfig, declared []config.ExtraConfig, save func() error, parseOpts install.ParseOptions) (installLogSummary, error) {
	summary := installLogSummary{
		Source: raw, DryRun: opts.DryRun,
		SkipAudit: opts.SkipAudit, AuditVerbose: opts.AuditVerbose, AuditThreshold: opts.AuditThreshold,
	}
	source, err := config.ParseRemoteExtra(config.ExtraConfig{Name: opts.Name, Remote: raw}, parseOpts)
	if err != nil {
		return summary, err
	}
	name := source.Name
	dest := filepath.Join(root, name)
	for _, e := range declared {
		if strings.EqualFold(e.Name, name) && (e.Name != name || e.Remote != raw) {
			return summary, fmt.Errorf("extra %q already exists in config", name)
		}
		if e.Name == name && opts.Branch == "" && e.Branch != "" {
			source.ApplyRecordedBranch(e.Branch)
		}
	}
	if err := checkExtraSourceCollision(name, root, projectRoot, declared); err != nil {
		return summary, err
	}
	var lock *install.ExtrasLock
	if projectRoot != "" {
		lock, err = install.LoadExtrasLock(projectdir.Resolve(projectRoot))
		if err != nil {
			return summary, err
		}
	}
	if opts.Branch != "" {
		source.Branch = opts.Branch
	}
	if opts.Update && !opts.Force {
		store, _, err := install.ReadMetadata(root)
		if err != nil {
			return summary, err
		}
		if extraHasLocalChanges(dest, store.GetByPath(name)) {
			return summary, fmt.Errorf("extra %q has local edits or is unrecorded; use --force to replace it", name)
		}
	}
	opts.SourceDir, opts.SourceFollow = root, nil
	start := time.Now()
	result, err := install.Install(source, dest, opts)
	skipped := errors.Is(err, install.ErrSkipSameRepo)
	if err != nil && !skipped {
		return summary, err
	}
	if skipped {
		idx, existing := findExtraByName(*extras, name)
		mismatch := existing.Branch != source.Branch
		if idx < 0 {
			store, _, err := install.ReadMetadata(root)
			if err != nil {
				return summary, err
			}
			entry := store.GetByPath(name)
			mismatch = entry != nil && entry.Branch != source.Branch
		}
		if mismatch {
			return summary, fmt.Errorf("extra %q is installed with a different branch; use --update to change it", name)
		}
		if lock != nil && lock.PinFor(name, raw) != "" {
			lock = nil
		}
		summary.SkippedSkills = append(summary.SkippedSkills, name)
	} else {
		renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, result)
		printInstallRow(name, dest, opts.DryRun, start)
		summary.InstalledExtras = append(summary.InstalledExtras, name)
	}
	if opts.DryRun {
		return summary, nil
	}
	idx, _ := findExtraByName(*extras, name)
	if idx < 0 {
		*extras = append(*extras, config.ExtraConfig{Name: name, Remote: raw, Branch: source.Branch})
	} else if !skipped {
		(*extras)[idx].Branch = source.Branch
	}
	if err := save(); err != nil {
		return summary, err
	}
	if err := recordInstalledExtra(lock, name, raw, root, projectRoot); err != nil {
		return summary, err
	}

	if skipped {
		ui.Note(fmt.Sprintf("Extra %s already installed", name))
		hint := "skillshare install " + raw + " --kind extra --name " + name + " --update"
		if source.Branch != "" {
			hint += " --branch " + source.Branch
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

// recordInstalledExtra verifies the commit and records project pins and ignore entries.
func recordInstalledExtra(lock *install.ExtrasLock, name, remote, root, projectRoot string) error {
	store, _, err := install.ReadMetadata(root)
	if err != nil {
		return err
	}
	commit := install.InstalledCommit(filepath.Join(root, name), store.GetByPath(name))
	if !install.IsFullCommitSHA(commit) {
		return fmt.Errorf("extra %q installed but its commit could not be recorded", name)
	}
	if lock != nil {
		lock.Set(name, remote, commit)
		if err := lock.Save(projectdir.Resolve(projectRoot)); err != nil {
			return err
		}
	}
	if projectRoot == "" {
		return nil
	}
	if dir, prefix := config.ProjectGitignoreTarget(projectRoot, root); dir != "" {
		if err := install.UpdateGitIgnore(dir, path.Join(prefix, name)+"/"); err != nil {
			ui.Warning("Failed to update .gitignore; fetched files may be tracked: %v", err)
		}
		if err := install.UpdateGitIgnoreFiles(dir, []string{path.Join(prefix, ".metadata.json")}); err != nil {
			ui.Warning("Failed to update .gitignore; fetched files may be tracked: %v", err)
		}
	}
	return nil
}

func restoreMissingExtras(extras, declared []config.ExtraConfig, root, projectRoot string, opts install.InstallOptions, parseOpts install.ParseOptions) ([]string, []string, error) {
	var lock *install.ExtrasLock
	var err error
	if projectRoot != "" {
		lock, err = install.LoadExtrasLock(projectdir.Resolve(projectRoot))
		if err != nil {
			return nil, nil, err
		}
	}
	var restored, failed []string
	for i, e := range extras {
		ok, itemErr := restoreOneExtra(e, extras[:i], declared, root, projectRoot, opts, parseOpts, lock)
		if itemErr != nil {
			failed = append(failed, e.Name)
			err = errors.Join(err, fmt.Errorf("extra %s: %w", e.Name, itemErr))
		} else if ok {
			restored = append(restored, e.Name)
		}
	}
	return restored, failed, err
}

func restoreOneExtra(e config.ExtraConfig, previous, declared []config.ExtraConfig, root, projectRoot string, opts install.InstallOptions, parseOpts install.ParseOptions, lock *install.ExtrasLock) (bool, error) {
	if e.Remote == "" {
		return false, nil
	}
	if e.Name == "" {
		return false, config.ValidateExtraName(e.Name)
	}
	if err := config.ValidateExtraNameUnique(e.Name, previous); err != nil {
		return false, err
	}
	source, err := config.ParseRemoteExtra(e, parseOpts)
	if err != nil {
		return false, err
	}
	if e.Branch != "" {
		source.ApplyRecordedBranch(e.Branch)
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
		if !opts.Force && (!opts.Update || pin == "" || install.InstalledCommit(dest, entry) == pin) {
			return false, nil
		}
		if !opts.Force && extraHasLocalChanges(dest, entry) {
			ui.Warning("%s has local edits; skipped", e.Name)
			return false, nil
		}
	} else if !os.IsNotExist(err) {
		return false, err
	}
	if err := checkExtraSourceCollision(e.Name, root, projectRoot, declared); err != nil {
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
		if err := recordInstalledExtra(lock, e.Name, e.Remote, root, projectRoot); err != nil {
			return false, err
		}
		ui.StepDone(e.Name, "installed")
	} else {
		ui.StepDone(e.Name, "would install")
	}
	return true, nil
}
