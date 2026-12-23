package audit

import (
	"os"
	"path/filepath"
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
