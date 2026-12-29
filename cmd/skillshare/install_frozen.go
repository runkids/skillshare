package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

// frozenInstallContext is the project context for `install --frozen`: it
// reconciles like any install but leaves config.yaml and the lockfile as
// committed.
type frozenInstallContext struct {
	*projectInstallContext
}

func (f *frozenInstallContext) Reconcile() error {
	rt := f.runtime
	reloadProjectSkillsStore(rt)
	return config.ReconcileProjectSkillsFrozen(rt.root, rt.config, rt.skillsStore, rt.sourcePath)
}

// installFromProjectConfigFrozen installs the config's remote skills at their
// locked commits and fails, without writing the lockfile, when any of them
// does not match the lock.
func installFromProjectConfigFrozen(runtime *projectRuntime, opts install.InstallOptions) (installLogSummary, error) {
	start := time.Now()
	summary := installLogSummary{Mode: "project", Source: "project-config", FrozenMode: true}
	ctx := &frozenInstallContext{&projectInstallContext{runtime: runtime}}

	lock, err := install.LoadLock(projectdir.Resolve(runtime.root))
	if err != nil {
		return summary, err
	}
	opts.Lock = lock
	lockPath := filepath.ToSlash(filepath.Join(".skillshare", install.LockFileName))
	parseOpts := install.ParseOptions{
		GitLabHosts: ctx.GitLabHosts(), AzureHosts: ctx.AzureHosts(),
		CNBHosts: ctx.CNBHosts(), GiteaHosts: ctx.GiteaHosts(),
	}

	var checks []install.FrozenCheck
	pins := map[string]install.LockEntry{}
	tracked := map[string]bool{}
	for _, skill := range ctx.ConfigSkills() {
		if _, bare := skill.EffectiveParts(); bare == "" {
			continue
		}
		name := skill.FullName()
		if src, perr := install.ParseSourceWithOptions(skill.Source, parseOpts); perr == nil && src.Type == install.SourceTypeLocalPath {
			checks = append(checks, install.FrozenCheck{Name: name, Status: install.FrozenLocal})
			continue
		}
		pin, status := lock.Frozen(name, skill.Source)
		pins[name], tracked[name] = pin, skill.Tracked
		checks = append(checks, install.FrozenCheck{Name: name, Status: status, Commit: pin.Commit})
	}
	if len(checks) == 0 {
		ui.Done(ui.MarkNone, "No remote skills defined in .skillshare/config.yaml", 0)
		ui.Next(warnUndeclaredSkills(runtime)...)
		return summary, nil
	}

	// A lock that cannot be relied on fails before anything is installed.
	if frozenFailed(checks) > 0 {
		summary.Frozen, summary.FailedSkills = checks, frozenFailedNames(checks, false)
		return summary, renderFrozen(checks, lockPath, start, nil, nil, nil)
	}

	missing := map[string]bool{}
	for _, s := range install.MissingFromConfig(ctx) {
		missing[s.FullName()] = true
	}
	opts.Quiet = true // the rows below report each skill
	spinner := ui.StartSpinner(fmt.Sprintf("Installing %d skill(s) from config...", len(checks)))
	result, err := install.InstallFromConfig(ctx, opts)
	spinner.Stop()
	summary.InstalledSkills = result.InstalledSkills
	summary.SkippedSkills = result.SkippedSkills
	summary.FailedSkills = result.FailedSkills
	summary.SkillCount = len(result.InstalledSkills)
	if err != nil {
		return summary, err
	}
	store := install.LoadMetadataOrNew(runtime.sourcePath)
	reasons := map[string]string{}
	for _, f := range result.Failures {
		reasons[f.Name], _ = installFailureReason(f.Err)
	}
	for i, c := range checks {
		if _, bad := reasons[c.Name]; bad {
			checks[i].Status = install.FrozenInstallFailed
			continue
		}
		if c.Status == install.FrozenLocal {
			continue
		}
		dest := filepath.Join(runtime.sourcePath, filepath.FromSlash(c.Name))
		entry := store.GetExact(c.Name)
		checks[i].Status = install.VerifyFrozen(pins[c.Name], dest, entry, opts.SourceFollow)
		// install -p refuses such a folder, so do not suggest it.
		if checks[i].Status == install.FrozenCommitDiffers && install.IsUnrecordedFolder(dest, entry, tracked[c.Name]) {
			checks[i].Status = install.FrozenInstallFailed
			reasons[c.Name] = install.ErrUnrecordedFolder.Error()
			continue
		}
		// A git checkout is not covered by file hashes.
		if checks[i].Status == install.FrozenMatch && install.IsGitRepo(dest) {
			if dirty, err := git.IsDirty(dest); err != nil || dirty {
				checks[i].Status = install.FrozenTreeDiffers
			}
		}
	}
	summary.Frozen, summary.FailedSkills = checks, frozenFailedNames(checks, false)
	return summary, renderFrozen(checks, lockPath, start, missing, reasons, func() []string { return warnUndeclaredSkills(runtime) })
}

func frozenFailedNames(checks []install.FrozenCheck, lockOnly bool) []string {
	names := []string{}
	for _, c := range checks {
		if lockOnly && c.Status == install.FrozenInstallFailed && c.Commit == "" {
			continue
		}
		if c.Status != install.FrozenMatch && c.Status != install.FrozenLocal {
			names = append(names, c.Name)
		}
	}
	return names
}

func frozenFailed(checks []install.FrozenCheck) int { return len(frozenFailedNames(checks, false)) }

// renderFrozen prints one row per skill and the closing line, and returns the
// error that makes the exit code non-zero when any skill failed. installed
// names the skills this run installed; reasons says why an install failed.
func renderFrozen(checks []install.FrozenCheck, lockPath string, start time.Time, installed map[string]bool, reasons map[string]string, undeclared func() []string) error {
	labels := make([]string, len(checks))
	for i, c := range checks {
		labels[i] = c.Name
	}
	width := ui.RowWidth(labels...)
	fmt.Println()
	var localFailures []string
	var notLocked, repin, behind, treeDiffers string
	for _, c := range checks {
		short := c.Commit
		if len(short) > 7 {
			short = short[:7]
		}
		switch c.Status {
		case install.FrozenMatch:
			if installed[c.Name] {
				ui.Row(ui.MarkOK, c.Name, "installed at locked commit · "+short, width)
			} else {
				ui.Row(ui.MarkOK, c.Name, "matches lock · "+short, width)
			}
		case install.FrozenLocal:
			ui.Row(ui.MarkNone, c.Name, "local source, not locked", width)
		case install.FrozenInstallFailed:
			// Only remote installs that passed pin validation have a commit.
			if c.Commit == "" {
				localFailures = append(localFailures, c.Name+": "+reasons[c.Name])
				ui.Row(ui.MarkFail, c.Name, "could not install local source", width)
			} else {
				ui.Row(ui.MarkFail, c.Name, "could not install at the locked commit", width)
			}
			ui.Note(reasons[c.Name])
		case install.FrozenNotLocked:
			notLocked = c.Name
			ui.Row(ui.MarkFail, c.Name, "not in "+lockPath, width)
		case install.FrozenSourceDiffers:
			repin = c.Name
			ui.Row(ui.MarkFail, c.Name, "source differs from the lock", width)
			ui.Note("the config and the lock name different sources")
		case install.FrozenNoCommit:
			repin = c.Name
			ui.Row(ui.MarkFail, c.Name, "lock has no full commit to verify", width)
		case install.FrozenCommitDiffers:
			behind = c.Name
			ui.Row(ui.MarkFail, c.Name, "not at the locked commit · "+short, width)
		case install.FrozenTreeDiffers:
			treeDiffers = c.Name
			ui.Row(ui.MarkFail, c.Name, "files differ from the locked tree", width)
		}
	}

	failed := frozenFailed(checks)
	checked := 0
	for _, c := range checks {
		if c.Status != install.FrozenLocal {
			checked++
		}
	}
	took := time.Since(start)
	if failed == 0 {
		ui.Done(ui.MarkOK, "Lock verified · "+plural(checked, "skill"), took)
		ui.Note(lockPath + " unchanged")
		ui.Next(append([]string{"skillshare sync", "link them into your targets"}, undeclared()...)...)
		return nil
	}
	var msg string
	if len(localFailures) > 0 {
		msg = "Local install failed: " + strings.Join(localFailures, "; ")
		ui.Done(ui.MarkFail, msg, took)
		failed -= len(localFailures)
		checked -= len(localFailures)
		if failed == 0 {
			return fmt.Errorf("frozen install failed: %s", msg)
		}
		msg += "; "
	}
	ui.Done(ui.MarkFail, fmt.Sprintf("Lock mismatch · %d of %s", failed, plural(checked, "skill")), took)
	ui.Note(lockPath + " unchanged")
	var next []string
	switch {
	case notLocked != "" && behind != "":
		next = append(next, "skillshare install -p", "pin new skills and move copies to the locked commit")
	case notLocked != "":
		next = append(next, "skillshare install -p", "pin the new skills in the lock, then commit it")
	case behind != "":
		next = append(next, "skillshare install -p", "move the copies to the locked commit")
	}
	if repin != "" {
		next = append(next, "skillshare update -p "+repin, "move its pin, then commit the lock")
	}
	if treeDiffers != "" {
		next = append(next, "skillshare check -p "+treeDiffers+" --diff", "see the local changes")
	}
	ui.Next(next...)
	msg += fmt.Sprintf("%d of %s differ from %s", failed, plural(checked, "skill"), lockPath)
	return fmt.Errorf("frozen install failed: %s", msg)
}
