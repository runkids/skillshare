package audit

import (
	"errors"
	"strings"
	"testing"
)

func TestSharedLineMatcherAndSecretScan(t *testing.T) {
	rules, err := loadBuiltinRules()
	if err != nil {
		t.Fatal(err)
	}
	secret := "gh" + "p_" + strings.Repeat("z", 36)
	line := "# " + secret
	var ids []string
	matchingRules(line, rules, func(r rule) {
		if r.Pattern == "hardcoded-secret" {
			ids = append(ids, r.ID)
		}
	})
	matches, err := SecretMatches([]byte("\ufeffsafe\n" + line))
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) == 0 || len(matches) != len(ids) {
		t.Fatalf("rule matches %v, secrets %v", ids, matches)
	}
	for i, match := range matches {
		if match.Line != 2 || match.RuleID != ids[i] {
			t.Fatalf("match %+v", match)
		}
	}
	if _, err := secretMatches(nil, func() ([]rule, error) { return nil, errors.New("unavailable") }); err == nil {
		t.Fatal("rule loading failure accepted")
	}
}
