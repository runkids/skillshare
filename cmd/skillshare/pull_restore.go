package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/ui"
)

// legacyRestoreNote tells a pull that met an unmigrated registry.yaml how to
// get its tracked repos. A pull never migrates it, which would dirty the tree.
const legacyRestoreNote = "registry.yaml is legacy: run skillshare install -g to migrate it and restore tracked repos, then push"

// restorePulledSkills clones the tracked repos whose checkout is missing, or
// in a dry run lists them. It writes no committed file, so the next pull finds
// the source repo clean.
func restorePulledSkills(cfg *config.Config, dryRun bool, width int) (config.TrackedRestore, error) {
	var result config.TrackedRestore
	if dryRun {
		names, legacy, err := config.PreviewTrackedRestore(cfg)
		if err != nil {
			return result, err
		}
		if len(names) > 0 {
			ui.Row(ui.MarkNone, "Install", fmt.Sprintf("would install %s: %s", plural(len(names), "missing tracked repo"), strings.Join(names, ", ")), width)
			ui.Note("tracked repos the pull brings in are not listed until it runs")
		}
		if legacy {
			ui.Note(legacyRestoreNote)
		}
		return result, nil
	}
	start := time.Now()
	opts := install.InstallOptions{Quiet: true, AuditThreshold: cfg.Audit.BlockThreshold, SourceFollow: cfg.SkillsWalk().Follow}
	var spinner *ui.Spinner
	if ui.IsTTY() {
		opts.OnProgress = func(line string) {
			if msg := parseGitProgressLine(line); msg != "" {
				if spinner == nil {
					spinner = ui.StartSpinner(msg)
				} else {
					spinner.Update(msg)
				}
			}
		}
	}
	result, err := config.RestoreTrackedRepos(cfg, &globalInstallContext{cfg: cfg}, opts)
	if spinner != nil {
		spinner.Stop()
	}
	if result.Legacy {
		ui.Note(legacyRestoreNote)
	}
	if len(result.Repos) > 0 || len(result.Failures) > 0 {
		mark, summary := ui.MarkOK, buildConfigInstallSummary(result.ConfigInstallResult)
		if err != nil || len(result.Failures) > 0 {
			mark = ui.MarkWarn
		}
		if result.InstalledRepos == 0 {
			summary = plural(len(result.Failures), "tracked repo") + " failed"
		}
		ui.Row(mark, "Install", summary+ui.Took(time.Since(start)), width)
		for _, failure := range result.Failures {
			reason, _ := installFailureReason(failure.Err)
			ui.StepFail(failure.Name, reason)
		}
	}
	if len(result.Moved) > 0 {
		names := strings.Join(result.Moved, " ")
		ui.Note(fmt.Sprintf("%s changed upstream since it was recorded; audit reports the difference until skillshare update %s -g records it and you push", names, names))
	}
	return result, errors.Join(err, allFailedError(len(result.Repos)+result.Skipped, result.Failures, "tracked repo"))
}

// restoreRetryHint is the Next block for failed restores, empty when none
// failed. A pull retries the missing tracked repos and prunes nothing, but it
// cannot override the audit: a tracked install never asks, and accepting would
// write the records. So a blocked repo gets the install that overrides it,
// whose record change is then pushed. The block keeps to three commands.
func restoreRetryHint(res config.TrackedRestore) []string {
	var hint []string
	retry := false
	for _, f := range res.Failures {
		if !errors.Is(f.Err, audit.ErrBlocked) {
			retry = true
			continue
		}
		if cmd := res.InstallCommand(f.Name); cmd != "" {
			hint = append(hint, cmd, "install "+f.Name+" despite the audit, then push")
		}
	}
	if retry {
		hint = append([]string{"skillshare pull", "retry the failed tracked repos"}, hint...)
	}
	return hint[:min(len(hint), 6)]
}

// syncAfterRestore syncs the pulled scope, then prints the restore retry hint
// so it closes the output instead of sitting above the sync rows. A caller that
// prints its own retry block when the sync fails passes ownRetry and folds the
// restore hint into that block.
func syncAfterRestore(cfg *config.Config, restored config.TrackedRestore, ownRetry bool) error {
	err := syncPulledScope(cfg)
	if err == nil || !ownRetry {
		ui.Next(restoreRetryHint(restored)...)
	}
	return err
}

// addRestoreLog names the restored and failed tracked repos in a pull or push
// entry; the keys keep the install command's names.
func addRestoreLog(e *oplog.Entry, res config.TrackedRestore) {
	if len(res.Repos) == 0 && len(res.FailedSkills) == 0 {
		return
	}
	if e.Args == nil {
		e.Args = map[string]any{}
	}
	if len(res.Repos) > 0 {
		e.Args["installed_skills"] = res.Repos
	}
	if len(res.FailedSkills) > 0 {
		e.Args["failed_skills"] = res.FailedSkills
		if e.Status == "ok" {
			e.Status = "partial"
		}
	}
}

func loadPullPushConfig(dryRun bool) (*config.Config, error) {
	if dryRun {
		return config.LoadReadOnly()
	}
	return config.Load()
}
