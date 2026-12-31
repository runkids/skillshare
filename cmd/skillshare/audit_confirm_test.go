package main

import (
	"testing"

	xansi "github.com/charmbracelet/x/ansi"

	"skillshare/internal/audit"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

func TestInteractiveAuditConfirm_AsksOnlyOnATerminalWithoutJSON(t *testing.T) {
	for _, tc := range []struct {
		tty, json, asks bool
	}{
		{tty: true, json: false, asks: true},
		{tty: true, json: true, asks: false},
		{tty: false, json: false, asks: false},
	} {
		prev := canAsk
		canAsk = func() bool { return tc.tty }
		got := interactiveAuditConfirm(tc.json, "Apply anyway?", "rejected")
		canAsk = prev

		if (got != nil) != tc.asks {
			t.Errorf("tty=%v json=%v: asks=%v, want %v", tc.tty, tc.json, got != nil, tc.asks)
		}
	}
}

func TestParseInstallArgs_ConfirmationFollowsTheTerminal(t *testing.T) {
	for _, tc := range []struct {
		name string
		tty  bool
		args []string
		asks bool
	}{
		{"terminal", true, []string{"owner/repo", "--all"}, true},
		{"no terminal", false, []string{"owner/repo", "--all"}, false},
		{"json", true, []string{"owner/repo", "--all", "--json"}, false},
		// --frozen refuses --force, and a yes would be the same override.
		{"frozen", true, []string{"--frozen"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prev := canAsk
			canAsk = func() bool { return tc.tty }
			defer func() { canAsk = prev }()

			parsed, _, err := parseInstallArgs(tc.args)
			if err != nil {
				t.Fatal(err)
			}
			if got := parsed.opts.AuditConfirm != nil; got != tc.asks {
				t.Errorf("install asks = %v, want %v", got, tc.asks)
			}
		})
	}
}

func TestPrintBlockingFindings_NamesTheResourceAboveItsFindings(t *testing.T) {
	res := &audit.Result{Findings: []audit.Finding{
		{Severity: "HIGH", Message: "Remote code execution", File: "scripts/setup.sh", Line: 2},
		{Severity: "MEDIUM", Message: "below the threshold", File: "SKILL.md", Line: 1},
		{Severity: "CRITICAL", Message: "accepted earlier", File: "SKILL.md", Line: 3, Acknowledged: true},
	}}

	got := xansi.Strip(captureStdout(t, func() { printBlockingFindings(res, 1, "HIGH", "notes-helper") }))

	want := "\n! notes-helper: 1 finding at HIGH or above\n" +
		"  [HIGH] Remote code execution (scripts/setup.sh:2)\n" +
		"  1 previously accepted finding skipped\n"
	if got != want {
		t.Errorf("output =\n%s\nwant\n%s", got, want)
	}
}

func TestPrintBlockingFindings_PrintsNoHeaderWhenNothingBlocks(t *testing.T) {
	res := &audit.Result{Findings: []audit.Finding{{Severity: "MEDIUM", Message: "below", File: "a.sh", Line: 1}}}

	got := xansi.Strip(captureStdout(t, func() { printBlockingFindings(res, 1, "HIGH", "") }))

	if want := "  1 previously accepted finding skipped\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestPrintBlockingFindings_ShowsRelatedUsage(t *testing.T) {
	res := &audit.Result{Findings: []audit.Finding{{
		Severity: "CRITICAL", Message: "Cloud metadata host reference",
		File: "guard.py", Line: 2,
		RelatedLocations: []audit.RelatedLocation{{
			File: "guard.py", Line: 6, Kind: "membership-check",
			Snippet: "return host not in _BLOCKED_METADATA_HOSTS",
		}},
	}}}

	got := xansi.Strip(captureStdout(t, func() { printBlockingFindings(res, 0, "CRITICAL", "review") }))

	want := "\n! review: 1 finding at CRITICAL or above\n" +
		"  [CRITICAL] Cloud metadata host reference (guard.py:2)\n" +
		`    related membership-check at guard.py:6: "return host not in _BLOCKED_METADATA_HOSTS"` + "\n"
	if got != want {
		t.Errorf("output =\n%s\nwant\n%s", got, want)
	}
}

func TestInteractiveAuditConfirm_LeavingIsNotAnAnswer(t *testing.T) {
	tty, ask := canAsk, askConfirm
	t.Cleanup(func() { canAsk, askConfirm = tty, ask })
	canAsk = func() bool { return true }
	for _, tc := range []struct {
		err        error
		unanswered bool
	}{{nil, false}, {ui.ErrCancelled, true}} {
		askConfirm = func(string, bool) (bool, error) { return false, tc.err }
		gate := &install.AuditGateResult{Audit: &audit.Result{}, Threshold: audit.SeverityHigh}
		ok, err := interactiveAuditConfirm(false, "Install anyway?", "installed")(gate)
		if ok || err != nil || gate.Unanswered != tc.unanswered {
			t.Errorf("prompt error %v: got %v, %v, unanswered %v; want unanswered %v", tc.err, ok, err, gate.Unanswered, tc.unanswered)
		}
	}
}
