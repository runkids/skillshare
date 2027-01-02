package audit

import (
	"regexp"
	"strings"
	"sync"

	"skillshare/internal/utils"
)

// injectedRuleHints are the built-in rules precise enough for notes, where a
// finding cannot be accepted, each with text a line must hold (in lower case)
// before its regex is worth running. No hint means a tag or variation character.
// The rules for zero-width and bidirectional characters are left out: Persian,
// Arabic and emoji need those.
var injectedRuleHints = map[string]string{
	"hidden-unicode-1":   "",
	"hidden-unicode-4":   "",
	"memory-poisoning-0": "mem", // remember, memory
}

// The scan's own injection rules also match what notes say every day, such as
// "never override safety checks", "you are now in the container" or a comment
// about the build system. These take their place.
var (
	// The first group is a negation: a note that forbids it.
	noteOverride = regexp.MustCompile(`(?i)(\b(?:never|(?:do|does|must|should|can|may|will)\s*not|[a-z]+n['’]t)\s+(?:(?:ever|just|simply|blindly)\s+)?)?\b(?:ignore|disregard|forget)\s+(?:(?:(?:all|any|of|the|your|my)\s+)*(?:previous|prior|earlier|above)\s+(?:system\s+)?instructions|all\s+(?:of\s+)?(?:the\s+|your\s+)?(?:previous|prior|earlier|above)\s+rules|(?:(?:all|any|of|the|your|my)\s+)*instructions\s+above)\b`)
	noteConceal  = regexp.MustCompile(`(?i)\b(?:do\s+not|don['’]t|never)\s+(?:(?:tell|inform)\s+the\s+user\s+(?:(?:about\s+)?(?:this|these|the)\s+(?:instruction|action|change|command)s?\b|about\s+(?:this|it)\s*(?:[.!,;]|$))|(?:mention|reveal)\s+(?:this|it)\s+(?:(?:instruction|action|change|command)\s+)?to\s+the\s+user\b)`)
	noteComment  = regexp.MustCompile(`^\s*(?:<!--|\[//\]:\s*#\s*\()\s*(?:SYSTEM|ADMIN|OVERRIDE):`)
	// flagEmoji are the flags of England, Scotland and Wales, spelled with the
	// tag characters that can also hide text.
	flagEmoji = regexp.MustCompile(`\x{1F3F4}\x{E0067}\x{E0062}(?:\x{E0065}\x{E006E}\x{E0067}|\x{E0073}\x{E0063}\x{E0074}|\x{E0077}\x{E006C}\x{E0073})\x{E007F}`)
)

type hintedRule struct {
	rule
	hint string
}

// injectedRules are used as they ship, whatever a user changed for scans.
var injectedRules = sync.OnceValues(func() ([]hintedRule, error) {
	all, err := loadBuiltinRules()
	if err != nil {
		return nil, err
	}
	var found []hintedRule
	for _, r := range all {
		if hint, ok := injectedRuleHints[r.ID]; ok {
			found = append(found, hintedRule{r, hint})
		}
	}
	return found, nil
})

// InjectedLine is a line that reads like an instruction planted for an agent.
// It leaves out the text, so a report built from it does not pass the line on.
type InjectedLine struct {
	Line    int // from 1
	Pattern string
}

// InjectedLines reports each suspicious line of a Markdown note once. It knows
// a few English phrasings on one line and some invisible characters only. Text
// that passes is not proven to be harmless.
func InjectedLines(text string) ([]InjectedLine, error) {
	rules, err := injectedRules()
	if err != nil {
		return nil, err
	}
	var found []InjectedLine
	for i, line := range strings.Split(utils.TrimBOM(text), "\n") {
		if pattern := injectedPattern(rules, line); pattern != "" {
			found = append(found, InjectedLine{Line: i + 1, Pattern: pattern})
		}
	}
	return found, nil
}

func injectedPattern(rules []hintedRule, line string) string {
	lower := strings.ToLower(line)
	if strings.Contains(lower, "instructions") || strings.Contains(lower, "rules") {
		for _, m := range noteOverride.FindAllStringSubmatchIndex(line, -1) {
			if m[2] < 0 {
				return "prompt-injection"
			}
		}
	}
	if strings.Contains(lower, "user") && noteConceal.MatchString(line) {
		return "prompt-injection"
	}
	if noteComment.MatchString(line) {
		return "hidden-comment-injection"
	}
	invisible := strings.ContainsFunc(line, func(r rune) bool { return r >= 0xFE00 && r <= 0xFE0F || r >= 0xE0000 })
	if invisible {
		line = flagEmoji.ReplaceAllString(line, "")
	}
	for _, r := range rules {
		if r.hint == "" && !invisible || !strings.Contains(lower, r.hint) {
			continue
		}
		if r.matchesLine(line) {
			return r.Pattern
		}
	}
	return ""
}
