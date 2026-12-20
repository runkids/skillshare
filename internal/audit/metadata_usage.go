package audit

import (
	"regexp"
	"strings"
)

// RelatedLocation is another place in the same file where a finding's
// matched value is used. It is reviewer context only: it never changes a
// finding's severity, because a membership check alone does not establish
// what the caller does with the result (issue #1371).
type RelatedLocation struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"` // membership-check|comparison|reference
	Snippet string `json:"snippet"`
}

const maxRelatedLocations = 5

var (
	// An assignment whose right-hand side may hold the matched literal, in
	// the languages skills are written in: `NAME =`, `NAME :=`,
	// `const NAME =`, `NAME: type =`, `$NAME =`.
	usageAssignmentRe = regexp.MustCompile(`^\s*(?:(?:const|let|var|final|static)\s+)?\$?([A-Za-z_][A-Za-z0-9_]*)\s*(?::=|:[^=\n]*=|=)`)
	usageScopeRe      = regexp.MustCompile(`^\s*(?:def|class|func|function)\b`)
	usageInSetRe      = regexp.MustCompile(`\b(?:not\s+)?in\s*[\{\[\(]`)
	usageCompareRe    = regexp.MustCompile(`===?|!==?`)
)

// attachMetadataUsage points each ssrf-metadata-0 finding at the places in
// the same file where the matched value is used, so a reviewer tracing a
// blocklist constant does not have to find the check by hand.
func attachMetadataUsage(findings []Finding, text string) []Finding {
	lines := strings.Split(text, "\n")
	for i := range findings {
		if findings[i].RuleID != "ssrf-metadata-0" {
			continue
		}
		findings[i].RelatedLocations = metadataUsage(lines, findings[i])
	}
	return findings
}

func metadataUsage(lines []string, f Finding) []RelatedLocation {
	if f.Line < 1 || f.Line > len(lines) {
		return nil
	}
	literal := f.Line - 1
	name, defStart, defEnd := assignedVariable(lines, literal)
	if name == "" {
		// No variable to trace: the literal may be checked inline, as in
		// `if host == "metadata.google.internal":` or
		// `return host not in {"169.254.169.254"}`.
		line := strings.TrimSpace(lines[literal])
		switch {
		case usageInSetRe.MatchString(line):
			return []RelatedLocation{{File: f.File, Line: f.Line, Kind: "membership-check", Snippet: line}}
		case usageCompareRe.MatchString(line):
			return []RelatedLocation{{File: f.File, Line: f.Line, Kind: "comparison", Snippet: line}}
		}
		return nil
	}

	word := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
	var related []RelatedLocation
	for i, line := range lines {
		if i >= defStart && i <= defEnd {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if assigned, _, ok := assignmentTarget(line); ok && assigned == name {
			// A reassignment ends the link between the literal and any
			// later use of the name.
			if i > defEnd {
				break
			}
			continue
		}
		if !word.MatchString(line) {
			continue
		}
		related = append(related, RelatedLocation{
			File: f.File, Line: i + 1, Kind: usageKind(line, name), Snippet: trimmed,
		})
		if len(related) == maxRelatedLocations {
			break
		}
	}
	return related
}

func usageKind(line, name string) string {
	quoted := regexp.QuoteMeta(name)
	membership := regexp.MustCompile(`\b(?:not\s+)?in\s+\(?\s*\$?` + quoted + `\b` +
		`|\$?` + quoted + `\s*(?:\.\s*(?:contains|has|includes)\s*\(|\[)`)
	if membership.MatchString(line) {
		return "membership-check"
	}
	comparison := regexp.MustCompile(`(?:===?|!==?)\s*\$?` + quoted + `\b` +
		`|\$?` + quoted + `\s*(?:===?|!==?)`)
	if comparison.MatchString(line) {
		return "comparison"
	}
	return "reference"
}

// assignedVariable finds the assignment whose right-hand side contains the
// literal on line literal: either on that line, or opened above it and not
// yet closed. It returns the variable name and the definition's line span.
func assignedVariable(lines []string, literal int) (string, int, int) {
	for i := literal; i >= 0 && literal-i <= 100; i-- {
		name, rhs, ok := assignmentTarget(lines[i])
		if !ok {
			if i < literal && usageScopeRe.MatchString(lines[i]) {
				return "", 0, 0
			}
			continue
		}
		if i < literal {
			open := lines[i][rhs:] + "\n" + strings.Join(lines[i+1:literal], "\n")
			if bracketDepth(open) <= 0 {
				// That statement closed before the literal; the literal
				// is not part of it, nor of anything above it.
				return "", 0, 0
			}
		}
		return name, i, definitionEnd(lines, i, rhs, literal)
	}
	return "", 0, 0
}

// definitionEnd is the line where the assignment opened at start closes.
func definitionEnd(lines []string, start, rhs, literal int) int {
	depth := bracketDepth(lines[start][rhs:])
	if depth <= 0 {
		return start
	}
	for i := start + 1; i < len(lines) && i-start <= 200; i++ {
		depth += bracketDepth(lines[i])
		if depth <= 0 {
			return i
		}
	}
	return literal
}

// bracketDepth counts unclosed ([{ in s, ignoring quoted strings and
// #-comments. It is a line heuristic, not a language parser.
func bracketDepth(s string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"', '`':
			quote = c
		case '#':
			if j := strings.IndexByte(s[i:], '\n'); j >= 0 {
				i += j
			} else {
				return depth
			}
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		}
	}
	return depth
}

// assignmentTarget reports the variable a line assigns to and where its
// right-hand side starts. `==` and `=>` are not assignments.
func assignmentTarget(line string) (string, int, bool) {
	m := usageAssignmentRe.FindStringSubmatchIndex(line)
	if m == nil {
		return "", 0, false
	}
	if rest := line[m[1]:]; strings.HasPrefix(rest, "=") || strings.HasPrefix(rest, ">") {
		return "", 0, false
	}
	return line[m[2]:m[3]], m[1], true
}
