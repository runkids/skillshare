package audit

import (
	"path/filepath"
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
	usageScopeRe      = regexp.MustCompile(`^\s*(async\s+def|def|class|func|function)\b`)
	usageInSetRe      = regexp.MustCompile(`\b(?:not\s+)?in\s*[\{\[\(]`)
	usageCompareRe    = regexp.MustCompile(`===?|!==?`)
	usageIdentRe      = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
)

// usageScope is one def/class/func/function block found by indentation.
// Scope 0 is the module. This is a line heuristic, not a language parser:
// it exists so a local variable that shadows a module name is not mistaken
// for a reassignment of it, and references to the local are not attached
// to the module binding (or vice versa).
type usageScope struct {
	parent int
	class  bool
}

// usageIndex is built once per file so tracing many findings stays linear
// in the file size instead of rescanning the whole file per finding.
type usageIndex struct {
	lines       []string
	scopeOf     []int // innermost scope containing each line
	headerScope []int // scope a header line opens, or -1
	scopes      []usageScope
	assignName  []string
	assignRHS   []int
	assignOK    []bool
	bracket     []int // per-line bracket delta
	depthBefore []int // cumulative bracket delta before each line
	occurrences map[string][]int
	// binders[name] holds the scopes that bind name locally: a function
	// that assigns to it (or takes it as a parameter), or a class body
	// that assigns to it.
	binders map[string]map[int]bool
	// outer[name] holds function scopes declaring name global/nonlocal,
	// where an assignment rebinds an outer variable instead of shadowing.
	outer map[string]map[int]bool
	// declarationLang is true where a bare `name =` inside a function
	// assigns an outer variable and only a declaration (const/let/var,
	// `:=`) creates a local. Elsewhere (Python, PHP, Ruby, unknown) a
	// bare assignment inside a function is a local binding.
	declarationLang bool
	visits          int
	visitBudget     int
}

func newUsageIndex(lines []string, filename string) *usageIndex {
	ix := &usageIndex{
		lines:           lines,
		scopeOf:         make([]int, len(lines)),
		headerScope:     make([]int, len(lines)),
		scopes:          []usageScope{{parent: -1}},
		assignName:      make([]string, len(lines)),
		assignRHS:       make([]int, len(lines)),
		assignOK:        make([]bool, len(lines)),
		bracket:         make([]int, len(lines)),
		depthBefore:     make([]int, len(lines)+1),
		occurrences:     map[string][]int{},
		binders:         map[string]map[int]bool{},
		outer:           map[string]map[int]bool{},
		declarationLang: declarationLanguage(filename),
		visitBudget:     8192 + 8*len(lines),
	}
	type openScope struct{ id, indent int }
	var stack []openScope
	for i, line := range lines {
		ix.headerScope[i] = -1
		ix.bracket[i] = bracketDepth(line)
		ix.depthBefore[i+1] = ix.depthBefore[i] + ix.bracket[i]
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			indent := lineIndent(line)
			for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
				stack = stack[:len(stack)-1]
			}
			parent := 0
			if len(stack) > 0 {
				parent = stack[len(stack)-1].id
			}
			ix.scopeOf[i] = parent
			if m := usageScopeRe.FindStringSubmatch(line); m != nil {
				id := len(ix.scopes)
				ix.scopes = append(ix.scopes, usageScope{parent: parent, class: m[1] == "class"})
				ix.headerScope[i] = id
				stack = append(stack, openScope{id, indent})
				if m[1] != "class" {
					for _, param := range headerParams(line) {
						ix.bind(param, id)
					}
				}
			}
		} else if len(stack) > 0 {
			ix.scopeOf[i] = stack[len(stack)-1].id
		}
		if name, rhs, ok := assignmentTarget(line); ok {
			ix.assignName[i], ix.assignRHS[i], ix.assignOK[i] = name, rhs, true
		}
		seen := map[string]bool{}
		for _, ident := range usageIdentRe.FindAllString(line, -1) {
			if !seen[ident] {
				seen[ident] = true
				ix.occurrences[ident] = append(ix.occurrences[ident], i)
			}
		}
		if fields := strings.Fields(trimmed); len(fields) > 1 &&
			(fields[0] == "global" || fields[0] == "nonlocal") && ix.scopeOf[i] != 0 {
			for _, name := range usageIdentRe.FindAllString(strings.Join(fields[1:], " "), -1) {
				if ix.outer[name] == nil {
					ix.outer[name] = map[int]bool{}
				}
				ix.outer[name][ix.scopeOf[i]] = true
			}
		}
	}
	for i := range lines {
		if !ix.assignOK[i] || ix.scopeOf[i] == 0 {
			continue
		}
		if ix.scopes[ix.scopeOf[i]].class || !ix.declarationLang || isDeclaration(lines[i], ix.assignRHS[i]) {
			ix.bind(ix.assignName[i], ix.scopeOf[i])
		}
	}
	return ix
}

func (ix *usageIndex) bind(name string, scope int) {
	if ix.binders[name] == nil {
		ix.binders[name] = map[int]bool{}
	}
	ix.binders[name][scope] = true
}

func declarationLanguage(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".go", ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".java",
		".cs", ".c", ".h", ".cpp", ".cc", ".rs", ".swift", ".kt", ".scala",
		".sh", ".bash", ".zsh":
		return true
	}
	return false
}

// isDeclaration reports whether an assignment line declares a new local
// (`const NAME =`, `NAME :=`) rather than assigning an existing variable.
func isDeclaration(line string, rhs int) bool {
	trimmed := strings.TrimSpace(line)
	for _, kw := range []string{"const ", "let ", "var ", "final ", "static ", "local "} {
		if strings.HasPrefix(trimmed, kw) {
			return true
		}
	}
	return strings.Contains(line[:rhs], ":=")
}

func lineIndent(line string) int {
	indent := 0
	for _, c := range line {
		switch c {
		case ' ':
			indent++
		case '\t':
			indent += 4
		default:
			return indent
		}
	}
	return indent
}

// headerParams returns the parameter names of a def/func/function header:
// the first identifier of each comma-separated segment inside parentheses,
// which covers `def f(host, n=1)`, `func f(host string)` and receivers.
func headerParams(line string) []string {
	var params []string
	for i := 0; i < len(line); i++ {
		if line[i] != '(' {
			continue
		}
		depth, j := 0, i
		for ; j < len(line); j++ {
			if line[j] == '(' {
				depth++
			} else if line[j] == ')' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(line) {
			break
		}
		for _, segment := range strings.Split(line[i+1:j], ",") {
			segment = strings.TrimLeft(strings.TrimSpace(segment), "*&.")
			if name := usageIdentRe.FindString(segment); name != "" &&
				strings.HasPrefix(segment, name) {
				params = append(params, name)
			}
		}
		i = j
	}
	return params
}

// attachMetadataUsage points each ssrf-metadata-0 finding at the places in
// the same file where the matched value is used, so a reviewer tracing a
// blocklist constant does not have to find the check by hand.
func attachMetadataUsage(findings []Finding, text string) []Finding {
	var ix *usageIndex
	for i := range findings {
		if findings[i].RuleID != "ssrf-metadata-0" {
			continue
		}
		if ix == nil {
			ix = newUsageIndex(strings.Split(text, "\n"), findings[i].File)
		}
		findings[i].RelatedLocations = ix.metadataUsage(findings[i])
	}
	return findings
}

func (ix *usageIndex) metadataUsage(f Finding) []RelatedLocation {
	lines := ix.lines
	if f.Line < 1 || f.Line > len(lines) {
		return nil
	}
	literal := f.Line - 1
	name, defStart, defEnd := ix.assignedVariable(literal)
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

	defScope := ix.scopeOf[defStart]
	var related []RelatedLocation
	for _, i := range ix.occurrences[name] {
		ix.visits++
		if ix.visits > ix.visitBudget {
			// Pathological files (tens of thousands of findings sharing
			// one name) get partial context rather than quadratic work.
			break
		}
		if i >= defStart && i <= defEnd {
			continue
		}
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if hs := ix.headerScope[i]; hs > 0 && ix.binders[name][hs] {
			continue // the name is this function's parameter, not a use
		}
		candScope := ix.scopeOf[i]
		if ix.shadowed(name, candScope, defScope) {
			continue
		}
		if defScope == 0 {
			// Module and class bodies run in order: a use above the
			// definition cannot see this binding. A function body can,
			// because it runs after the module loads.
			if i < defStart && (candScope == 0 || ix.scopes[candScope].class) {
				continue
			}
		} else {
			if !ix.visibleLocal(candScope, defScope) {
				continue // outside the defining function
			}
			if i < defStart && candScope == defScope {
				continue
			}
		}
		if ix.assignOK[i] && ix.assignName[i] == name {
			if i > defEnd && ix.rebinds(name, candScope, defScope, line, ix.assignRHS[i]) {
				// A reassignment ends the link between the literal and
				// any later use of the name.
				break
			}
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

// shadowed reports whether the use in candScope resolves to a local
// binding of name rather than to the definition in defScope. A class body
// only shadows uses directly inside it: methods do not resolve bare names
// through the class.
func (ix *usageIndex) shadowed(name string, candScope, defScope int) bool {
	for s := candScope; s > 0; s = ix.scopes[s].parent {
		if s == defScope {
			return false
		}
		if ix.scopes[s].class && s != candScope {
			continue
		}
		if ix.binders[name][s] && !ix.outer[name][s] {
			return true
		}
	}
	return false
}

// visibleLocal reports whether a use in candScope can resolve to a
// definition in defScope (a function or class body): the use must be in
// that scope or nested inside it, without crossing a class boundary,
// because methods resolve bare names neither through their class nor
// through an enclosing function.
func (ix *usageIndex) visibleLocal(candScope, defScope int) bool {
	for s := candScope; s > 0; s = ix.scopes[s].parent {
		if s == defScope {
			return s == candScope || !ix.scopes[s].class
		}
		if ix.scopes[s].class && s != candScope {
			return false
		}
	}
	return false
}

// rebinds reports whether an assignment to name in candScope reassigns
// the variable defined in defScope, as opposed to binding a local.
func (ix *usageIndex) rebinds(name string, candScope, defScope int, line string, rhs int) bool {
	if candScope == defScope || ix.outer[name][candScope] {
		return true
	}
	// In declaration languages a bare assignment inside a function
	// assigns the outer variable it resolves to.
	return ix.declarationLang && !ix.scopes[candScope].class &&
		!isDeclaration(line, rhs)
}

// usageKind classifies one use of name on a line. Subscripting
// (`HOSTS[0]`) retrieves a value, so it is a reference, not a
// membership check.
func usageKind(line, name string) string {
	kind := "reference"
	for start := 0; start < len(line); {
		at := strings.Index(line[start:], name)
		if at < 0 {
			break
		}
		at += start
		end := at + len(name)
		start = end
		if (at > 0 && isIdentByte(line[at-1])) || (end < len(line) && isIdentByte(line[end])) {
			continue
		}
		before := strings.TrimRight(line[:at], " \t($")
		after := strings.TrimLeft(line[end:], " \t")
		if hasWordSuffix(before, "in") || hasMemberCall(after) {
			return "membership-check"
		}
		if strings.HasSuffix(before, "==") || strings.HasSuffix(before, "!=") ||
			strings.HasPrefix(after, "==") || strings.HasPrefix(after, "!=") {
			kind = "comparison"
		}
	}
	return kind
}

func isIdentByte(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func hasWordSuffix(s, word string) bool {
	if !strings.HasSuffix(s, word) {
		return false
	}
	at := len(s) - len(word)
	return at == 0 || !isIdentByte(s[at-1])
}

func hasMemberCall(after string) bool {
	if !strings.HasPrefix(after, ".") {
		return false
	}
	after = strings.TrimLeft(after[1:], " \t")
	for _, method := range []string{"contains", "has", "includes"} {
		if strings.HasPrefix(after, method) &&
			strings.HasPrefix(strings.TrimLeft(after[len(method):], " \t"), "(") {
			return true
		}
	}
	return false
}

// assignedVariable finds the assignment whose right-hand side contains the
// literal on line literal: either on that line, or opened above it and not
// yet closed. It returns the variable name and the definition's line span.
func (ix *usageIndex) assignedVariable(literal int) (string, int, int) {
	for i := literal; i >= 0 && literal-i <= 100; i-- {
		if !ix.assignOK[i] {
			if i < literal && ix.headerScope[i] > 0 {
				return "", 0, 0
			}
			continue
		}
		if i < literal {
			open := bracketDepth(ix.lines[i][ix.assignRHS[i]:]) +
				ix.depthBefore[literal] - ix.depthBefore[i+1]
			if open <= 0 {
				// That statement closed before the literal; the literal
				// is not part of it, nor of anything above it.
				return "", 0, 0
			}
		}
		return ix.assignName[i], i, ix.definitionEnd(i, literal)
	}
	return "", 0, 0
}

// definitionEnd is the line where the assignment opened at start closes.
func (ix *usageIndex) definitionEnd(start, literal int) int {
	depth := bracketDepth(ix.lines[start][ix.assignRHS[start]:])
	if depth <= 0 {
		return start
	}
	for i := start + 1; i < len(ix.lines) && i-start <= 200; i++ {
		depth += ix.bracket[i]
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
