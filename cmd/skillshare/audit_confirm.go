package main

import (
	"fmt"

	"skillshare/internal/audit"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// printBlockingFindings lists the findings the audit gate stopped on.
func printBlockingFindings(res *audit.Result, acceptedSkipped int, threshold string) {
	if res == nil {
		return
	}
	if acceptedSkipped > 0 {
		ui.Note(plural(acceptedSkipped, "previously accepted finding") + " skipped")
	}
	for _, f := range res.Findings {
		if !f.Acknowledged && audit.SeverityRank(f.Severity) <= audit.SeverityRank(threshold) {
			ui.Warning("[%s] %s (%s:%d)", f.Severity, f.ExplainedMessage(), f.File, f.Line)
		}
	}
}

// askOverrideFindings asks whether to let blocking findings through. name
// is the resource they belong to, or empty for a tracked repository. No is the
// default, and esc answers no.
func askOverrideFindings(threshold, name, question string) (bool, error) {
	subject := ""
	if name != "" {
		subject = " in " + name
	}
	fmt.Printf("\n  Security findings at %s or above detected%s.\n", threshold, subject)
	return ui.ConfirmAction(question, false)
}

// canAsk reports whether both stdin and stdout are terminals, so a piped answer
// never stands in for the user. Tests replace it.
var canAsk = runningInInteractiveTTY

// interactiveAuditConfirm is install.InstallOptions.AuditConfirm for a command
// that may ask: it lists the findings, then asks question. It returns nil
// without a terminal or with --json, so the audit blocks as it always has. A
// no prints declinedNote, which says what stays as it was. Any running spinner
// or progress bar is cleared while the question is open.
func interactiveAuditConfirm(jsonOutput bool, question, declinedNote string) func(*install.AuditGateResult) (bool, error) {
	if jsonOutput || !canAsk() {
		return nil
	}
	return func(g *install.AuditGateResult) (bool, error) {
		var apply bool
		var err error
		ui.WithLivePaused(func() {
			printBlockingFindings(g.Audit, g.AcceptedSkipped, g.Threshold)
			apply, err = askOverrideFindings(g.Threshold, g.Name, question)
			if err == nil && !apply {
				ui.Note(declinedNote)
			}
		})
		return apply, err
	}
}
