package main

import "testing"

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
