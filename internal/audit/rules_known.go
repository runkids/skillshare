package audit

import (
	"fmt"
	"slices"
	"strings"
)

// generatedChecks are the ids of findings that no rule in rules.yaml defines.
// The value tells whether disabling the id turns the check off. Their severity
// is fixed: a severity entry without a regex would make every scan fail.
var generatedChecks = map[string]bool{
	patternDataflowTaint:            true,
	"content-integrity":             true,
	"dangling-link":                 true,
	"reference-escapes-root":        true,
	"reference-check-incomplete":    true,
	ruleVendoredNodeModules:         true,
	ruleLargeHiddenFolder:           true,
	ruleTierStealth:                 true,
	"tier-destructive-network":      true,
	"tier-network-heavy":            true,
	"tier-interpreter":              true,
	"tier-interpreter-network":      true,
	"cross-skill-exfiltration":      true,
	"cross-skill-privilege-network": true,
	"cross-skill-stealth":           true,
	"cross-skill-cred-interpreter":  true,
	rulePublisherMismatch:           true,
	ruleAuthorityLanguage:           true,
	"disguised-executable":          true,
	"python-bytecode":               true,
	"executable-artifact":           true,
	"archive-artifact":              true,
	"uncertain-header":              true,

	"content-tampered":   false,
	"content-oversize":   false,
	"content-missing":    false,
	"content-unexpected": false,
	"low-analyzability":  false,
}

// matches reports whether the rule can find something itself, unlike an entry
// that only overrides an id no rule has.
func (r CompiledRule) matches() bool {
	return r.Regex != "" || r.ID == ruleWhitespacePadding
}

// CheckRuleIDs refuses ids whose entry in audit-rules.yaml would do nothing:
// ones that no rule or check has, and checks that cannot be turned off. An id
// that already has an entry may be enabled, which removes that entry, and may be
// disabled when the entry has no regex: scans fail on such an entry until then.
func CheckRuleIDs(rules []CompiledRule, ids []string, enabled bool) error {
	for _, id := range ids {
		if slices.ContainsFunc(rules, func(r CompiledRule) bool { return r.ID == id && (enabled || r.Enabled || r.matches()) }) {
			continue
		}
		canDisable, known := generatedChecks[id]
		switch {
		case strings.HasPrefix(id, patternDataflowTaint+"-"):
			return fmt.Errorf("%q is a finding of the check %q; use that name", id, patternDataflowTaint)
		case !known:
			return unknownRule(id)
		case strings.HasPrefix(id, "content-") && !canDisable:
			return fmt.Errorf("%q is a finding of the check %q; use that name", id, "content-integrity")
		case !canDisable:
			return fmt.Errorf("%q is a built-in check that cannot be turned off", id)
		}
	}
	return nil
}

// CheckRuleSeverityIDs refuses ids whose severity cannot be changed. An entry
// for one of them has no regex, and the loader rejects it on every scan.
func CheckRuleSeverityIDs(rules []CompiledRule, ids []string) error {
	for _, id := range ids {
		if slices.ContainsFunc(rules, func(r CompiledRule) bool { return r.ID == id && r.matches() }) {
			continue
		}
		if _, known := generatedChecks[id]; !known {
			return unknownRule(id)
		}
		return fmt.Errorf("the severity of %q is fixed: it is a built-in check without a rule of its own", id)
	}
	return nil
}

// IsSingleCheck reports whether pattern is the name of a built-in check, which
// is turned on and off by its id, and not a group of rules.
func IsSingleCheck(rules []CompiledRule, pattern string) bool {
	_, known := generatedChecks[pattern]
	return known && !slices.ContainsFunc(rules, func(r CompiledRule) bool { return r.Pattern == pattern && r.matches() })
}

// HasPatternEntry reports whether the rules file has an entry for the whole
// pattern, which can be removed also when no rule belongs to the pattern now.
func HasPatternEntry(path, pattern string) bool {
	rules, err := loadUserRules(path)
	return err == nil && slices.ContainsFunc(rules, func(r yamlRule) bool { return isPatternLevel(r) && r.Pattern == pattern })
}

// CheckRulePattern refuses a pattern that no rule belongs to.
func CheckRulePattern(rules []CompiledRule, pattern string) error {
	if slices.ContainsFunc(rules, func(r CompiledRule) bool { return r.Pattern == pattern && r.matches() }) {
		return nil
	}
	if IsSingleCheck(rules, pattern) {
		return fmt.Errorf("%q is a single check, not a pattern; name it without --pattern", pattern)
	}
	return fmt.Errorf("unknown pattern %q; list the patterns with: skillshare audit rules", pattern)
}

func unknownRule(id string) error {
	return fmt.Errorf("unknown rule %q; use the rule a finding names, or list the rules with: skillshare audit rules", id)
}
