package audit

import (
	"regexp"
	"strings"
	"sync"
)

const secretRulePrefix = "hardcoded-secret-"

// secretRules are the built-in credential rules as they ship. What a user
// turned off or changed for scans does not apply here.
var secretRules = sync.OnceValues(loadSecretRules)

func loadSecretRules() ([]rule, error) {
	all, err := loadBuiltinRules()
	if err != nil {
		return nil, err
	}
	var found []rule
	for _, r := range all {
		if strings.HasPrefix(r.ID, secretRulePrefix) {
			found = append(found, r)
		}
	}
	return found, nil
}

// plainForms are ways a credential is written without a shape of its own. Scans
// do not use them: a skill explains such lines more often than it leaks one. The
// group is the value, which looksRandom then judges.
var plainForms = []*regexp.Regexp{
	regexp.MustCompile("(?i)(?:(?:api|secret|access|private|signing|encryption)[_-]?key|token|secret|password|passwd|passphrase)[\"'`*]*[ \\t]*(?:[:=]{1,2}>?|：)[ \\t]*[\"'`]?([a-z0-9+/_.=~!#%&@^*-]{20,})(?:[^(a-z0-9]|$)"),
	regexp.MustCompile("(?i)\\b(?:bearer|basic|authorization[\"'`]?[ \\t]*[:=][ \\t]*[\"'`]?token)[ \\t]+([a-z0-9+/_.=~-]{20,})"),
	regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s/:@]*:([^\s/:@]{8,})@`),
	// Without a colon it is most often only a user name.
	regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://([^\s/:@]{20,})@`),
}

var (
	placeholder = regexp.MustCompile("(?i)your|example|placeholder|change.?me|replace|redacted|removed|dummy|sample|insert|x{4}|\\*{3}|\\.{3}|[$<>{}]")
	wordBreaks  = regexp.MustCompile(`[^A-Za-z0-9]+`)

	keyEnd  = regexp.MustCompile(`-----END [A-Z ]*PRIVATE KEY`)
	keyLine = regexp.MustCompile(`[A-Za-z0-9+/=]{16,}`)
	quoted  = regexp.MustCompile(`["'][^"']*["']$`)
	// exampleWords are all that a value may be made of to pass as an example in
	// a quoted assignment. One other word or a digit makes it a value.
	exampleWords = regexp.MustCompile(`(?i)^["'](?:(?:your|my|the|an?|own|actual|real|here|goes|go|put|insert|enter|add|replace|change|me|this|that|with|example|sample|dummy|fake|placeholder|redacted|removed|not|api|key|secret|access|auth|token|password|value|x+)(?:[_-]+|["']$))+$`)
	exampleMark  = regexp.MustCompile(`(?i)your|insert|enter|replace|change|example|sample|dummy|fake|placeholder|redacted|removed|x{4}`)
)

// isExample tells an assignment that only shows where a value goes.
func isExample(assignment string) bool {
	value := quoted.FindString(assignment)
	return exampleWords.MatchString(value) && exampleMark.MatchString(value)
}

// looksRandom tells a value from a placeholder, a path, or words joined by
// dashes, underscores or capitals: only the value mixes digits into its letters,
// or runs on for longer than a word does.
func looksRandom(value string) bool {
	if placeholder.MatchString(value) {
		return false
	}
	for _, part := range wordBreaks.Split(value, -1) {
		digits := 0
		for _, r := range part {
			if r <= '9' {
				digits++
			}
		}
		if len(part) >= 32 || len(part) >= 8 && digits >= 2 && digits < len(part) {
			return true
		}
	}
	return false
}

// The shortest token in the built-in rules is 15 characters (xox?- and ten
// characters). Plain assignments and auth headers need at least 20. URL
// credentials and private key headers have their own mandatory literals.
// Only split on characters absent from all those token alphabets. In particular,
// non-ASCII bytes may participate in Unicode case folding.
func possibleCredential(text string) bool {
	if strings.Contains(text, "-----BEGIN ") || (strings.Contains(text, "://") && strings.Contains(text, "@")) {
		return true
	}
	run := 0
	for _, ch := range text {
		switch ch {
		case ' ', '\n', '\t', '\r', '(', ')', '[', ']', '<', '>', '"', ':', ',':
			run = 0
		default:
			run++
			if run >= 15 {
				return true
			}
		}
	}
	return false
}

// credentials counts each value found in text.
func credentials(rules []rule, text string) map[string]int {
	found := map[string]int{}
	for _, r := range rules {
		at := r.Regex.FindAllStringIndex(text, -1)
		for i, m := range at {
			value := text[m[0]:m[1]]
			if isExample(value) {
				continue
			}
			found[value]++
			if !strings.HasPrefix(value, "-----BEGIN ") {
				continue
			}
			// The rule sees only the first line of a key, so its other lines
			// are values of their own: a key put in place of another adds some.
			body := text[m[1]:]
			if i+1 < len(at) {
				body = text[m[1]:at[i+1][0]]
			}
			if end := keyEnd.FindStringIndex(body); end != nil {
				body = body[:end[0]]
			}
			for _, line := range keyLine.FindAllString(body, -1) {
				found[line]++
			}
		}
	}
	for _, form := range plainForms {
		for _, m := range form.FindAllStringSubmatch(text, -1) {
			if looksRandom(m[1]) {
				found[m[1]]++
			}
		}
	}
	return found
}

// AddsSecret reports whether after holds a credential that before does not, or
// holds one more often. Taking one out is never an addition. It says neither
// which nor where, so an answer built from it cannot repeat the value.
//
// It knows common forms only. Text that passes is not proven to be harmless.
func AddsSecret(before, after string) bool {
	rules, err := secretRules()
	if err != nil {
		return true
	}
	// Fall back to the full scan if the set of shipped rules grows.
	if len(rules) == 10 && len(plainForms) == 4 && !possibleCredential(after) {
		return false
	}
	found := credentials(rules, after)
	if len(found) == 0 {
		return false
	}
	had := credentials(rules, before)
	for value, n := range found {
		if n > had[value] {
			return true
		}
	}
	return false
}
