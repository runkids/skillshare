package sync

import (
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	gosync "sync"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

//go:embed lint_rules.yaml
var lintRulesData []byte

// LintSeverity represents the severity level of a lint issue.
type LintSeverity string

const (
	LintError   LintSeverity = "error"
	LintWarning LintSeverity = "warning"
)

// Lint check types (match YAML check field values).
const (
	checkFieldEmpty       = "field-empty"
	checkBodyEmpty        = "body-empty"
	checkFieldLengthMin   = "field-length-min"
	checkFieldLengthMax   = "field-length-max"
	checkFieldLengthRange = "field-length-range"
	checkFieldNotMatches  = "field-not-matches"
	checkFieldMatches     = "field-matches"
	checkBodyLinesMax     = "body-lines-max"
	checkDescTokensMax    = "description-tokens-max"
	checkBodyTokensMax    = "body-tokens-max"
	checkHiddenFiles      = "hidden-files"
	checkSymlinks         = "symlinks"
)

// LintIssue represents a single lint finding for a skill.
type LintIssue struct {
	Rule     string       `json:"rule"`
	Severity LintSeverity `json:"severity"`
	Category string       `json:"category"`
	Message  string       `json:"message"`
}

// lintRule is the YAML deserialization type for a single lint rule.
type lintRule struct {
	ID        string   `yaml:"id"`
	Severity  string   `yaml:"severity"`
	Category  string   `yaml:"category"`
	Check     string   `yaml:"check"`
	Field     string   `yaml:"field,omitempty"`
	Threshold int      `yaml:"threshold,omitempty"`
	Min       int      `yaml:"min,omitempty"`
	Max       int      `yaml:"max,omitempty"`
	Patterns  []string `yaml:"patterns,omitempty"`
	Message   string   `yaml:"message"`
}

type lintRulesFile struct {
	Rules []lintRule `yaml:"rules"`
}

// compiledLintRule is a lint rule with its regex pre-compiled.
type compiledLintRule struct {
	lintRule
	compiledPatterns []*regexp.Regexp
}

var (
	compiledLintRules []compiledLintRule
	lintOnce          gosync.Once
	lintLoadErr       error
)

func loadLintRules() ([]compiledLintRule, error) {
	lintOnce.Do(func() {
		var f lintRulesFile
		if err := yaml.Unmarshal(lintRulesData, &f); err != nil {
			lintLoadErr = fmt.Errorf("lint: embedded rules YAML is invalid: %w", err)
			return
		}
		for _, r := range f.Rules {
			cr := compiledLintRule{lintRule: r}
			for _, p := range r.Patterns {
				re, err := regexp.Compile(p)
				if err != nil {
					lintLoadErr = fmt.Errorf("lint: invalid regex in rule %s: %w", r.ID, err)
					return
				}
				cr.compiledPatterns = append(cr.compiledPatterns, re)
			}
			compiledLintRules = append(compiledLintRules, cr)
		}
	})
	return compiledLintRules, lintLoadErr
}

// LintInput is what the lint rules read about one skill.
type LintInput struct {
	Name        string   // frontmatter name
	Description string   // frontmatter description
	BodyChars   int      // rune count of the body after the frontmatter
	BodyLines   int      // line count of the body after the frontmatter
	DescTokens  int      // estimated tokens of name + description
	BodyTokens  int      // estimated tokens of the body
	HiddenFiles []string // dot-prefixed entries directly in the skill folder
	Symlinks    []string // links directly in the skill folder
}

// LintSkill runs all lint rules against one skill.
func LintSkill(in LintInput) ([]LintIssue, error) {
	rules, err := loadLintRules()
	if err != nil {
		return nil, err
	}

	var issues []LintIssue
	for _, r := range rules {
		if issue, ok := evalLintRule(r, in); ok {
			issues = append(issues, issue)
		}
	}
	return issues, nil
}

func evalLintRule(r compiledLintRule, in LintInput) (LintIssue, bool) {
	fieldValue := resolveField(r.Field, in.Name, in.Description)
	charCount := utf8.RuneCountInString(fieldValue)
	var tokens int
	var names []string

	var triggered bool
	switch r.Check {
	case checkFieldEmpty:
		triggered = strings.TrimSpace(fieldValue) == ""
	case checkBodyEmpty:
		triggered = in.BodyChars == 0
	case checkBodyLinesMax:
		triggered = in.BodyLines > r.Threshold
	case checkDescTokensMax:
		tokens = in.DescTokens
		triggered = tokens > r.Threshold
	case checkBodyTokensMax:
		tokens = in.BodyTokens
		triggered = tokens > r.Threshold
	case checkHiddenFiles:
		names = in.HiddenFiles
		triggered = len(names) > 0
	case checkSymlinks:
		names = in.Symlinks
		triggered = len(names) > 0
	case checkFieldLengthMin:
		triggered = charCount > 0 && weightedLength(fieldValue) < r.Threshold
	case checkFieldLengthMax:
		triggered = charCount > r.Threshold
	case checkFieldLengthRange:
		triggered = charCount >= r.Min && charCount <= r.Max
	case checkFieldNotMatches:
		if len(r.compiledPatterns) > 0 && strings.TrimSpace(fieldValue) != "" {
			triggered = !matchesAny(r.compiledPatterns, fieldValue)
		}
	case checkFieldMatches:
		if len(r.compiledPatterns) > 0 {
			triggered = matchesAny(r.compiledPatterns, fieldValue)
		}
	}

	if !triggered {
		return LintIssue{}, false
	}

	msg := strings.NewReplacer(
		"{chars}", strconv.Itoa(charCount),
		"{lines}", strconv.Itoa(in.BodyLines),
		"{tokens}", strconv.Itoa(tokens),
		"{names}", strings.Join(names, ", "),
	).Replace(r.Message)

	return LintIssue{
		Rule:     r.ID,
		Severity: LintSeverity(r.Severity),
		Category: r.Category,
		Message:  msg,
	}, true
}

// LintSeverityAtLeast reports whether severity is min or worse.
func LintSeverityAtLeast(severity, min LintSeverity) bool {
	return severity == LintError || min == LintWarning
}

// weightedLength computes an effective length for minimum-length checks by
// weighing CJK characters (Han, Hiragana, Katakana, Hangul) at 3 units each,
// reflecting their higher information density compared to Latin characters.
func weightedLength(s string) int {
	n := 0
	for _, r := range s {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			n += 3
		} else {
			n++
		}
	}
	return n
}

func matchesAny(patterns []*regexp.Regexp, s string) bool {
	for _, re := range patterns {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

func resolveField(field, name, description string) string {
	switch field {
	case "name":
		return name
	case "description":
		return description
	default:
		return ""
	}
}
