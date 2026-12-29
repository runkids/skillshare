package main

import (
	"errors"
	"fmt"

	"skillshare/internal/audit"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// printBlockingFindings prints one block for the findings the audit gate
// stopped on: a blank line, a header naming the resource, then each finding
// indented under it. With nothing at or above the threshold it prints no header.
func printBlockingFindings(res *audit.Result, acceptedSkipped int, threshold, name string) {
	if res == nil {
		return
	}
	var blocking []audit.Finding
	for _, f := range res.Findings {
		if !f.Acknowledged && audit.SeverityRank(f.Severity) <= audit.SeverityRank(threshold) {
			blocking = append(blocking, f)
		}
	}
	if len(blocking) == 0 {
		if acceptedSkipped > 0 {
			ui.Note(plural(acceptedSkipped, "previously accepted finding") + " skipped")
		}
		return
	}
	subject := ""
	if name != "" {
		subject = name + ": "
	}
	fmt.Println() // one block per resource, also between the skills of --all
	ui.Warning("%s%s at %s or above", subject, plural(len(blocking), "finding"), threshold)
	for _, f := range blocking {
		fmt.Printf("  %s %s (%s:%d)\n", "["+formatSeverity(f.Severity)+"]", f.ExplainedMessage(), f.File, f.Line)
		for _, rel := range f.RelatedLocations {
			fmt.Printf("    related %s at %s:%d: %s\n", rel.Kind, rel.File, rel.Line, audit.QuoteSnippet(rel.Snippet))
		}
	}
	if acceptedSkipped > 0 {
		ui.Note(plural(acceptedSkipped, "previously accepted finding") + " skipped")
	}
}

// canAsk reports whether both stdin and stdout are terminals, so a piped answer
// never stands in for the user. Tests replace it.
var canAsk = runningInInteractiveTTY

// askConfirm asks an audit question. Tests replace it.
var askConfirm = ui.Confirm

// interactiveAuditConfirm is install.InstallOptions.AuditConfirm for a command
// that may ask: it lists the findings, then asks question. It returns nil
// without a terminal or with --json, so the audit blocks as it always has. A
// no prints ui.Cancelled(nothingWas). Any running spinner or progress bar is
// cleared while the question is open.
func interactiveAuditConfirm(jsonOutput bool, question, nothingWas string) func(*install.AuditGateResult) (bool, error) {
	if jsonOutput || !canAsk() {
		return nil
	}
	return func(g *install.AuditGateResult) (bool, error) {
		var apply bool
		var err error
		ui.WithLivePaused(func() {
			printBlockingFindings(g.Audit, g.AcceptedSkipped, g.Threshold, g.Name)
			apply, err = askConfirm(question, false)
			if errors.Is(err, ui.ErrCancelled) {
				g.Unanswered, err = true, nil
			}
			if err == nil && !apply {
				ui.Cancelled(nothingWas)
			}
		})
		return apply, err
	}
}
