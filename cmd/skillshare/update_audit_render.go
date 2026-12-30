package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// updateResult tracks the result of an update operation
type updateResult struct {
	resolveWarnings     []string
	updated             int
	upToDate            int // grouped skills already at the upstream commit
	skipped             int
	securityFailed      int
	newBlocked          int // new skills `--discover` left out for the audit; reported with securityFailed in --json
	pruned              int
	items               []updateJSONItem
	missingTrackedRepos []string        // names of tracked repos declared in metadata but absent on disk
	newSkills           []checkNewSkill // new upstream skills the update left uninstalled; see newSkillsLeft
}

// batchBlockedEntry records a skill that was blocked by security audit during batch update.
type batchBlockedEntry struct {
	name   string
	errMsg string
}

// batchAuditEntry holds per-item audit info for post-batch summary.
type batchAuditEntry struct {
	name      string
	risk      string // e.g. "CLEAN", "MEDIUM (42/100)"
	warnings  []string
	riskScore int
	skipped   bool
	result    *install.InstallResult // nil for tracked repos
}

// batchAuditEntryFromAuditResult builds a batchAuditEntry from an audit.Result
// (used for tracked repos where we only have the raw audit scan result).
func batchAuditEntryFromAuditResult(name string, ar *audit.Result, skipAudit bool) batchAuditEntry {
	entry := batchAuditEntry{
		name:      name,
		riskScore: ar.RiskScore,
		skipped:   skipAudit,
	}
	label := strings.ToUpper(ar.RiskLabel)
	if label == "" && len(ar.Findings) == 0 {
		label = "CLEAN"
	}
	if ar.RiskScore > 0 {
		entry.risk = fmt.Sprintf("%s (%d/100)", label, ar.RiskScore)
	} else {
		entry.risk = label
	}
	// Convert findings to warning strings (same format as install_audit.go)
	for _, f := range ar.Findings {
		msg := fmt.Sprintf("audit %s: %s (%s:%d)", f.Severity, f.ExplainedMessage(), f.File, f.Line)
		if f.Snippet != "" {
			msg += "\n       " + audit.QuoteSnippet(f.Snippet)
		}
		entry.warnings = append(entry.warnings, msg)
	}
	return entry
}

// batchAuditEntryFromInstallResult builds a batchAuditEntry from an InstallResult
// (used for grouped and standalone skills).
func batchAuditEntryFromInstallResult(name string, res *install.InstallResult) batchAuditEntry {
	return batchAuditEntry{
		name:      name,
		risk:      formatRiskLabel(res),
		warnings:  res.Warnings,
		riskScore: res.AuditRiskScore,
		skipped:   res.AuditSkipped,
		result:    res,
	}
}

// displayUpdateAuditResults renders the audit findings section for batch updates.
// Non-verbose: CLEAN count + compact severity breakdown (matches install --all output).
// Verbose: adds per-skill risk lines and detailed findings.
func displayUpdateAuditResults(entries []batchAuditEntry, auditVerbose bool) {
	if len(entries) == 0 {
		return
	}

	// Convert batchAuditEntry → skillInstallResult for reuse of install rendering
	results := make([]skillInstallResult, 0, len(entries))
	for _, e := range entries {
		sir := skillInstallResult{
			skill:          install.SkillInfo{Name: e.name},
			success:        true,
			warnings:       e.warnings,
			auditRiskLabel: e.risk,
			auditRiskScore: e.riskScore,
			auditSkipped:   e.skipped,
			result:         e.result,
		}
		results = append(results, sir)
	}

	// Categorize entries
	clean := 0
	var notable []batchAuditEntry
	for _, e := range entries {
		if e.risk == "CLEAN" || e.risk == "" {
			clean++
		} else {
			notable = append(notable, e)
		}
	}

	// Count total warnings across all entries
	totalWarnings := 0
	for _, r := range results {
		totalWarnings += len(r.warnings)
	}

	if len(notable) == 0 && totalWarnings == 0 {
		fmt.Println()
		ui.Row(ui.MarkOK, "Audit", plural(clean, "skill")+", no findings", ui.RowWidth("Audit"))
		return
	}
	ui.Section("Audit")

	if auditVerbose {
		// Verbose: per-skill risk lines + detailed findings
		for _, e := range notable {
			ui.Warning("risk: %s — %s", e.risk, e.name)
		}
		if clean > 0 {
			ui.Note(plural(clean, "skill") + " with no findings")
		}
		if totalWarnings > 0 {
			skillsWithWarnings := countSkillsWithWarnings(results)
			if skillsWithWarnings <= 20 {
				for _, e := range entries {
					if len(e.warnings) > 0 {
						renderInstallWarningsWithResult(e.name, e.warnings, true, e.result)
					}
				}
			} else {
				// Large batch verbose: compact summary + top HIGH/CRITICAL detail
				renderBatchInstallWarningsCompact(results, totalWarnings,
					"%s across all skills; HIGH/CRITICAL detail expanded below")
				fmt.Println()
				ui.Warning("HIGH/CRITICAL detail (top skills):")
				shown := 0
				for _, r := range sortResultsByHighCritical(results) {
					if shown >= 20 || !hasHighCriticalWarnings(r) {
						break
					}
					renderInstallWarningsHighCriticalOnly(r.skill.Name, r.warnings)
					shown++
				}
			}
		}
	} else {
		// Non-verbose: compact summary only (matches install --all output)
		if clean > 0 {
			ui.Note(plural(clean, "skill") + " with no findings")
		}
		if totalWarnings > 0 {
			if len(entries) > 100 {
				renderUltraCompactAuditSummary(results, totalWarnings)
			} else {
				renderBatchInstallWarningsCompact(results, totalWarnings,
					"suppressed %s; re-run with --audit-verbose for full details")
			}
		}
	}
}

// displayUpdateBlockedSection lists the skills the security audit blocked
// during a batch update; tracked candidates were never published.
func displayUpdateBlockedSection(blocked []batchBlockedEntry) {
	if len(blocked) == 0 {
		return
	}
	ui.Section("Blocked by security audit")
	for _, b := range blocked {
		digest := parseAuditBlockedFailure(b.errMsg)
		label := blockedSkillLabel(b.name, digest.threshold)
		ui.StepFail(label, compactBlockedUpdateMessage(b.errMsg))
	}
	ui.Note("Use --force to override findings or --skip-audit to bypass scanning")
}

// compactBlockedUpdateMessage extracts a compact message from a blocked update error.
func compactBlockedUpdateMessage(errMsg string) string {
	digest := parseAuditBlockedFailure(errMsg)
	parts := []string{"blocked by security audit"}
	if digest.threshold != "" && digest.findingCount > 0 {
		suffix := "findings"
		if digest.findingCount == 1 {
			suffix = "finding"
		}
		parts = append(parts, fmt.Sprintf("(%s, %d %s)", digest.threshold, digest.findingCount, suffix))
	} else if digest.threshold != "" {
		parts = append(parts, "("+digest.threshold+")")
	} else {
		// No findings: the audit itself failed, so show why.
		return firstWarningLine(errMsg)
	}
	return strings.Join(parts, " ")
}

// formatRiskLabel builds a display string from install result audit info.
func formatRiskLabel(result *install.InstallResult) string {
	if result == nil || result.AuditSkipped || result.AuditRiskLabel == "" {
		return ""
	}
	label := strings.ToUpper(result.AuditRiskLabel)
	if result.AuditRiskScore > 0 {
		return fmt.Sprintf("%s (%d/100)", label, result.AuditRiskScore)
	}
	return label
}

// displayPrunedSection shows the list of pruned (stale) skills after batch update.
func displayPrunedSection(pruned []string) {
	if len(pruned) == 0 {
		return
	}
	ui.Section("Pruned")
	width := ui.RowWidth(pruned...)
	for _, name := range pruned {
		ui.Row(ui.MarkWarn, name, "removed — deleted upstream", width)
	}
}

// displayStaleWarning shows a warning for stale skills when --prune is not used.
func displayStaleWarning(stale []string) {
	if len(stale) == 0 {
		return
	}
	ui.Section("Deleted upstream")
	width := ui.RowWidth(stale...)
	for _, name := range stale {
		ui.Row(ui.MarkWarn, name, "stale — no longer in the upstream repository", width)
	}
	ui.Note("Run with --prune to remove them")
}

// modifiedSkillReason is why update skips a skill edited since install.
const modifiedSkillReason = "local changes since install"

// displayModifiedWarning lists skills skipped because their files changed
// since install.
func displayModifiedWarning(modified []string) {
	if len(modified) == 0 {
		return
	}
	ui.Section("Modified locally")
	width := ui.RowWidth(modified...)
	for _, name := range modified {
		ui.Row(ui.MarkWarn, name, modifiedSkillReason, width)
	}
	ui.Note("Run 'skillshare check <name> --diff" + hintFlag + "' to see the changes. Use --force to discard them and reinstall. For Git skills, use --merge to keep them and merge upstream changes")
}

// displayNotMergedSection lists skills an update --merge left unchanged: a
// conflict, or a base that could not be rebuilt.
func displayNotMergedSection(entries []batchBlockedEntry) {
	if len(entries) == 0 {
		return
	}
	ui.Section("Not merged")
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.name
	}
	width := ui.RowWidth(names...)
	for _, e := range entries {
		ui.Row(ui.MarkFail, e.name, e.errMsg, width)
	}
	ui.Note("Kept the local versions. Run 'skillshare check <name> --diff" + hintFlag + "' to see your changes, or update with --force to discard them and reinstall")
}

// displayMissingTrackedReposWarning warns about tracked repos declared in
// metadata whose clone directories are absent on disk (issue #212).
func displayMissingTrackedReposWarning(source string, missing []string, isProject bool) {
	if len(missing) == 0 {
		return
	}
	fmt.Println()
	ui.Warning("%s with Git data missing on disk", plural(len(missing), "tracked repo"))
	width := ui.RowWidth(missing...)
	for _, name := range missing {
		ui.Row(ui.MarkWarn, name, missingTrackedRepoReason(filepath.Join(source, name)), width)
	}
	ui.Note(missingTrackedRepoHint(isProject))
}

func (r *updateResult) record(item updateJSONItem) {
	r.items = append(r.items, item)
	if item.Status == "updated" {
		r.updated++
	} else {
		r.skipped++
	}
}

func (r *updateResult) addSingleItem(name, kind string, err error) {
	if len(r.items) > 0 || (r.updated == 0 && r.skipped == 0) {
		return
	}
	item := updateJSONItem{Name: name, Type: kind, Status: "skipped"}
	if r.updated > 0 {
		item.Status = "updated"
	} else if err != nil {
		item.Status = "failed"
		item.Error = err.Error()
	}
	r.items = append(r.items, item)
}
