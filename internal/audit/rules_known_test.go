package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Regression for #1811: an entry for an unknown id or a check without a regex
// was written and reported as done; a severity one then broke every scan.
func TestCheckRules_RefuseWhatHasNoEffect(t *testing.T) {
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	custom := "rules:\n  - id: mine\n    severity: HIGH\n    pattern: my-group\n    message: m\n    regex: secret\n  - id: stale-typo\n    enabled: false\n"
	if err := os.WriteFile(GlobalAuditRulesPath(), []byte(custom), 0644); err != nil {
		t.Fatal(err)
	}
	rules, err := ListRules()
	if err != nil {
		t.Fatal(err)
	}

	ids := []struct {
		id                        string
		severity, disable, enable bool
	}{
		{"prompt-injection-0", true, true, true},
		{"credential-access-env-file", true, true, true},
		{"bundled-remote-post", true, true, true},
		{ruleWhitespacePadding, true, true, true},
		{"mine", true, true, true},
		{"tier-interpreter", false, true, true},
		{patternDataflowTaint, false, true, true},
		{rulePublisherMismatch, false, true, true},
		{ruleAuthorityLanguage, false, true, true},
		{"disguised-executable", false, true, true},
		{"python-bytecode", false, true, true},
		{"executable-artifact", false, true, true},
		{"archive-artifact", false, true, true},
		{"uncertain-header", false, true, true},
		{"low-analyzability", false, false, false},
		{"content-tampered", false, false, false},
		{"stale-typo", false, false, true},
		{"prompt-injection-O", false, false, false},
	}
	for _, tt := range ids {
		if err := CheckRuleSeverityIDs(rules, []string{"mine", tt.id}); (err == nil) != tt.severity {
			t.Errorf("severity %s: err = %v, want allowed %v", tt.id, err, tt.severity)
		}
		if err := CheckRuleIDs(rules, []string{"mine", tt.id}, false); (err == nil) != tt.disable {
			t.Errorf("disable %s: err = %v, want allowed %v", tt.id, err, tt.disable)
		}
		if err := CheckRuleIDs(rules, []string{"mine", tt.id}, true); (err == nil) != tt.enable {
			t.Errorf("enable %s: err = %v, want allowed %v", tt.id, err, tt.enable)
		}
	}
	for pattern, want := range map[string]bool{
		"destructive-commands": true, "my-group": true, "destructive-command": false, "tier-interpreter": false,
	} {
		if err := CheckRulePattern(rules, pattern); (err == nil) != want {
			t.Errorf("pattern %s: err = %v, want allowed %v", pattern, err, want)
		}
	}
}

// Scans fail on an entry that has a severity and no regex. Every command that
// takes the entry away has to stay open, and enabling must not leave one behind.
func TestCheckRules_AnEntryThatBreaksScansCanBeRemoved(t *testing.T) {
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	path := GlobalAuditRulesPath()
	write := func(content string) []CompiledRule {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		rules, err := ListRules()
		if err != nil {
			t.Fatal(err)
		}
		return rules
	}

	broken := write("rules:\n  - id: tier-interpreter\n    severity: HIGH\n  - id: old-typo\n    severity: HIGH\n")
	if err := CheckRuleIDs(broken, []string{"tier-interpreter", "old-typo"}, false); err != nil {
		t.Errorf("disabling the broken entries: %v", err)
	}

	write("rules:\n  - id: tier-interpreter\n    severity: HIGH\n    enabled: false\n")
	if err := ToggleRule(path, "tier-interpreter", true); err != nil {
		t.Fatal(err)
	}
	if _, err := Rules(); err != nil {
		t.Errorf("rules do not load after enabling the check: %v", err)
	}

	write("rules:\n  - pattern: old-group\n    enabled: false\n")
	if !HasPatternEntry(path, "old-group") || HasPatternEntry(path, "other") {
		t.Error("the entry of a whole pattern was not recognised")
	}
}

// A finding's id is not always the id that turns its check off.
func TestCheckRules_NamesTheCheckOfAFinding(t *testing.T) {
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	rules, err := ListRules()
	if err != nil {
		t.Fatal(err)
	}
	for id, check := range map[string]string{"content-tampered": "content-integrity", "dataflow-taint-var": "dataflow-taint"} {
		if err := CheckRuleIDs(rules, []string{id}, false); err == nil || !strings.Contains(err.Error(), `check "`+check+`"`) {
			t.Errorf("%s: err = %v, want it to name %s", id, err, check)
		}
	}
}
