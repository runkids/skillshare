package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/ui"
)

func restorePulledSkills(cfg *config.Config, dryRun bool, width int) (install.ConfigInstallResult, error) {
	var result install.ConfigInstallResult
	if !config.ScopeHoldsSkills(cfg.GitRoot) {
		return result, nil
	}
	start := time.Now()
	var store *install.MetadataStore
	var err error
	if dryRun {
		var legacy bool
		store, legacy, err = install.ReadMetadata(cfg.EffectiveSkillsSource())
		if err != nil {
			return result, fmt.Errorf("failed to load metadata: %w", err)
		}
		ctx := &globalInstallContext{cfg: cfg, store: store}
		missing, err := config.MissingGlobalSkills(cfg, ctx, store)
		if err != nil {
			return result, err
		}
		if len(missing) > 0 {
			names := make([]string, 0, len(missing))
			for _, m := range missing {
				names = append(names, m.FullName())
			}
			ui.Row(ui.MarkNone, "Install", fmt.Sprintf("would install %s: %s", plural(len(names), "missing record"), strings.Join(names, ", ")), width)
			ui.Note("records the pull brings in are not listed until it runs")
		}
		if legacy {
			ui.Note("legacy registry records will be listed after the pull migrates them")
		}
		return result, nil
	}
	store, err = install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
	if err != nil {
		return result, fmt.Errorf("failed to load metadata: %w", err)
	}
	ctx := &globalInstallContext{cfg: cfg, store: store}
	opts := install.InstallOptions{Quiet: true, AuditThreshold: cfg.Audit.BlockThreshold, SourceFollow: cfg.SkillsWalk().Follow, AuditConfirm: interactiveAuditConfirm(false, "Install anyway?", "installed")}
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
	result, err = config.RestoreGlobalSkills(cfg, ctx, store, opts)
	if spinner != nil {
		spinner.Stop()
	}
	if len(result.InstalledSkills) > 0 || len(result.Failures) > 0 {
		mark := ui.MarkOK
		if err != nil || len(result.Failures) > 0 {
			mark = ui.MarkWarn
		}
		ui.Row(mark, "Install", buildConfigInstallSummary(result)+ui.Took(time.Since(start)), width)
		for _, failure := range result.Failures {
			ui.StepFail(failure.Name, firstWarningLine(failure.Err.Error()))
		}
	}
	return result, errors.Join(err, allSkillsFailedError(len(result.InstalledSkills)+result.Skipped, result.Failures))
}

// installRetryHint is the Next pair that retries failed restores, empty when
// none failed.
func installRetryHint(res install.ConfigInstallResult) []string {
	if len(res.Failures) == 0 {
		return nil
	}
	return []string{"skillshare install -g", "retry the failed ones"}
}

// syncAfterRestore syncs the pulled scope, then prints the install retry hint
// so it closes the output instead of sitting above the sync rows. A caller that
// prints its own retry block when the sync fails passes ownRetry and folds the
// install hint into that block.
func syncAfterRestore(cfg *config.Config, restored install.ConfigInstallResult, ownRetry bool) error {
	err := syncPulledScope(cfg)
	if err == nil || !ownRetry {
		ui.Next(installRetryHint(restored)...)
	}
	return err
}

func addRestoreLog(e *oplog.Entry, res install.ConfigInstallResult) {
	if len(res.InstalledSkills) == 0 && len(res.FailedSkills) == 0 {
		return
	}
	if e.Args == nil {
		e.Args = map[string]any{}
	}
	if len(res.InstalledSkills) > 0 {
		e.Args["installed_skills"] = res.InstalledSkills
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
