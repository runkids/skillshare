package audit

import (
	"path/filepath"
	"regexp"
	"strings"

	"skillshare/internal/utils"
)

// ScanContent scans raw content for security issues and returns findings.
// filename is used for reporting (e.g. "SKILL.md").
func ScanContent(content []byte, filename string) []Finding {
	return ScanContentWithRules(content, filename, nil)
}

// ScanContentWithRules scans content using the given rules.
// If rules is nil, the default global rules are used.
func ScanContentWithRules(content []byte, filename string, activeRules []rule) []Finding {
	if activeRules == nil {
		var err error
		activeRules, err = Rules()
		if err != nil {
			return nil
		}
	}

	// A BOM at the very start is the file's encoding mark, not a hidden character.
	text := utils.TrimBOM(string(content))
	activeRules = rulesForFile(activeRules, filename, text)
	findings := scanWhitespacePadding(content, filename, activeRules)
	// Admitted scripts need not have an extension. A first-line shebang is
	// code evidence; extensionless notes without one retain prose severity.
	scriptContext := strings.HasPrefix(text, "#!")
	var inert []bool
	var blocks []markdownCodeBlock
	if strings.EqualFold(filepath.Ext(filename), ".md") {
		for _, r := range activeRules {
			if r.usesMetadataContext() {
				blocks = markdownCodeBlocks([]byte(text))
				break
			}
		}
	}
	blockIndex := 0
	lineNum := 0
	for start := 0; start <= len(text); {
		for blockIndex < len(blocks) && lineNum >= blocks[blockIndex].end {
			blockIndex++
		}
		codeContext := scriptContext || (blockIndex < len(blocks) && lineNum >= blocks[blockIndex].start && metadataCodeFence(blocks[blockIndex].language))
		lineNum++
		end := strings.IndexByte(text[start:], '\n')
		var line string
		if end == -1 {
			line = text[start:]
			start = len(text) + 1
		} else {
			line = text[start : start+end]
			start = start + end + 1
		}
		lineLower := ""
		lineLowerReady := false
		for _, r := range activeRules {
			if !rulePrefilterAllows(r, line, &lineLower, &lineLowerReady) {
				continue
			}
			if r.reportsLine(lineNum, line) {
				sev, sevContext := r.inertSeverity(r.findingSeverity(line, filename, codeContext), &inert, filename, text, lineNum)
				findings = append(findings, Finding{
					Severity:        sev,
					SeverityContext: sevContext,
					Pattern:         r.Pattern,
					Message:         r.Message,
					File:            filename,
					Line:            lineNum,
					Snippet:         strings.TrimSpace(line),
					RuleID:          r.ID,
					Analyzer:        AnalyzerStatic,
					Category:        categoryForPattern(r.Pattern),
					Confidence:      r.Confidence,

					acceptanceContext: r.acceptanceContext,
				})
			}
		}
	}

	return attachMetadataUsage(findings, text)
}

// ScanMarkdownContentWithRules scans markdown content, suppresses selected
// tutorial patterns, and downgrades SDK-style system parameters and
// root object properties and struct fields in code fences.
func ScanMarkdownContentWithRules(content []byte, filename string, activeRules []rule) []Finding {
	if activeRules == nil {
		var err error
		activeRules, err = Rules()
		if err != nil {
			return nil
		}
	}

	findings, _ := scanFileUnified(content, filename, true, activeRules, nil, true, false, false)
	return findings
}

// Match parameter values, not prose after a role label. Other injection rules
// still scan the entire line and retain their configured severity.
var mdSystemValueRe = regexp.MustCompile("^(?:[\"'`\\[]|[A-Za-z_][A-Za-z0-9_]*(?:\\.[A-Za-z_][A-Za-z0-9_]*)*\\(|[|>][+-]?$|[A-Za-z_][A-Za-z0-9_]*,[ \\t]*(?://.*)?$)")

// Match object-property and struct-field values for lowercase `root:` inside
// code fences: comma-terminated identifiers/members, comma-terminated generic
// types up to three levels deep (Rust `Option<Rc<OnceCell<T>>>,`) whose names
// are capitalized or primitive, so a list of words is not a type, or
// single-line calls whose arguments are quoted strings, identifiers/members,
// numbers, or one level of such calls (`Some(cell.clone())`). Bare words,
// commands, prose, regex/template literals, comments inside parens, and
// unclosed calls are rejected by construction.
const (
	mdRootIdentExpr      = `[A-Za-z_$][A-Za-z0-9_$]*(?:\??\.[A-Za-z_$][A-Za-z0-9_$]*)*`
	mdRootSimpleArgExpr  = `(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|-?[0-9]+(?:\.[0-9]+)?|` + mdRootIdentExpr + `)`
	mdRootSimpleArgsExpr = `\([ \t]*(?:` + mdRootSimpleArgExpr + `(?:[ \t]*,[ \t]*` + mdRootSimpleArgExpr + `)*(?:[ \t]*,)?)?[ \t]*\)`
	mdRootArgExpr        = `(?:` + mdRootIdentExpr + mdRootSimpleArgsExpr + `(?:` + mdRootSimpleArgsExpr + `|\??\.[A-Za-z_$][A-Za-z0-9_$]*)*|` + mdRootSimpleArgExpr + `)`
	mdRootArgsExpr       = `\([ \t]*(?:` + mdRootArgExpr + `(?:[ \t]*,[ \t]*` + mdRootArgExpr + `)*(?:[ \t]*,)?)?[ \t]*\)`
	mdRootTypeHead       = `[A-Z][A-Za-z0-9_]*`
	mdRootTypePrimitive  = `(?:[iu](?:8|16|32|64|128|size)|f32|f64|bool|char|str)`
)

// mdRootGenericExpr returns a type name with generic arguments nested up to
// depth levels; RE2 has no recursion, so each level is spelled out.
func mdRootGenericExpr(depth int) string {
	arg := `(?:` + mdRootTypeHead + `|` + mdRootTypePrimitive + `)`
	for i := 1; i < depth; i++ {
		arg = `(?:` + mdRootTypeHead + `(?:<` + arg + `(?:[ \t]*,[ \t]*` + arg + `)*>)?|` + mdRootTypePrimitive + `)`
	}
	return mdRootTypeHead + `<` + arg + `(?:[ \t]*,[ \t]*` + arg + `)*>`
}

var mdRootPropertyRe = regexp.MustCompile(
	`^(?:` +
		mdRootIdentExpr + `,` +
		`|` +
		mdRootGenericExpr(3) + `,` +
		`|` +
		mdRootIdentExpr + mdRootArgsExpr + `(?:` + mdRootArgsExpr + `|\??\.[A-Za-z_$][A-Za-z0-9_$]*)*,?` +
		`)$`,
)

func markdownFindingSeverity(r rule, line string, inCodeFence bool, nextLine string) string {
	if r.Pattern != "prompt-injection" || r.Severity != SeverityCritical || r.severityOverridden {
		return r.Severity
	}
	if !inCodeFence || r.ID != "prompt-injection-1" {
		return r.Severity
	}
	if isMarkdownSystemParameter(line, nextLine) || isMarkdownRootProperty(line) {
		return SeverityHigh
	}
	return r.Severity
}

func isMarkdownSystemParameter(line, nextLine string) bool {
	key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
	if !ok || (key != "system" && key != "System") {
		return false
	}
	value = strings.TrimSpace(value)
	if value == "" {
		// A split argument must continue with code, not a bare role directive.
		value = strings.TrimSpace(nextLine)
		return strings.HasPrefix(value, "\"") || strings.HasPrefix(value, "'") || strings.HasPrefix(value, "[")
	}
	return mdSystemValueRe.MatchString(value)
}

func isMarkdownRootProperty(line string) bool {
	key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
	if !ok || key != "root" {
		return false
	}
	return mdRootPropertyRe.MatchString(strings.TrimSpace(value))
}

var tutorialSuppressedPatterns = map[string]bool{
	"dynamic-code-exec":    true,
	"shell-execution":      true,
	"destructive-commands": true,
	"suspicious-fetch":     true,

	"insecure-http":      true,
	"escape-obfuscation": true,
	"hidden-unicode":     true,
	"fetch-with-pipe":    true,
	"untrusted-install":  true,
}

func shouldSuppressTutorialExample(pattern, line string, inCodeFence, tutorialPath bool) bool {
	if !tutorialSuppressedPatterns[pattern] {
		return false
	}
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	if inCodeFence || tutorialPath {
		return true
	}
	return mdTutorialMarkerRe.MatchString(trimmed)
}

func isLikelyTutorialPath(path string) bool {
	lower := strings.ToLower(filepath.ToSlash(path))
	parts := strings.Split(lower, "/")
	for _, p := range parts {
		switch p {
		case "reference", "references", "resource", "resources", "template", "templates", "example", "examples":
			return true
		}
	}
	return false
}
