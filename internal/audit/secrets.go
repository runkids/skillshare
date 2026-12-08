package audit

import (
	"strings"

	"skillshare/internal/utils"
)

// SecretMatch deliberately contains no matched text or snippets.
type SecretMatch struct {
	Line   int
	RuleID string
}

// SecretMatches scans exact text, including comments, using only built-in
// hardcoded-secret rules. User overrides cannot weaken publication checks.
func SecretMatches(content []byte) ([]SecretMatch, error) {
	return secretMatches(content, loadBuiltinRules)
}

func secretMatches(content []byte, load func() ([]rule, error)) ([]SecretMatch, error) {
	rules, err := load()
	if err != nil {
		return nil, err
	}
	var secretRules []rule
	for _, r := range rules {
		if r.Pattern == "hardcoded-secret" {
			secretRules = append(secretRules, r)
		}
	}
	var matches []SecretMatch
	for i, line := range strings.Split(utils.TrimBOM(string(content)), "\n") {
		matchingRules(line, secretRules, func(r rule) {
			matches = append(matches, SecretMatch{Line: i + 1, RuleID: r.ID})
		})
	}
	return matches, nil
}
