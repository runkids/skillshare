package skillignore

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// rule is a parsed .skillignore pattern.
type rule struct {
	segments []string // pattern split by "/"
	negated  bool     // starts with "!"
	anchored bool     // contains "/" (other than trailing) or starts with "/"
	dirOnly  bool     // ends with "/"
	literal  bool     // has no wildcard, so it only matches itself
}

// normalizePath converts backslashes to forward slashes and strips leading "/".
func normalizePath(p string) string {
	return strings.TrimPrefix(strings.ReplaceAll(p, "\\", "/"), "/")
}

// Matcher holds compiled .skillignore rules.
type Matcher struct {
	rules        []rule
	patterns     []string // original non-blank, non-comment pattern strings
	hasNegation  bool
	lastNegation int  // index of last negation rule, or -1 when none exists
	HasLocal     bool // true when .skillignore.local was found and merged
}

// parseRule parses a single .skillignore line into a rule.
// Returns the rule and true if valid, or zero value and false if the line
// should be skipped (blank or comment).
func parseRule(line string) (rule, bool) {
	line = strings.TrimRight(line, " \t\r")

	// Blank line
	if line == "" {
		return rule{}, false
	}

	// Comment (unless escaped)
	if strings.HasPrefix(line, "#") {
		return rule{}, false
	}

	var r rule

	// Negation
	if strings.HasPrefix(line, "!") {
		r.negated = true
		line = line[1:]
	}

	// Handle leading backslash escapes: \# or \!
	if strings.HasPrefix(line, "\\#") || strings.HasPrefix(line, "\\!") {
		line = line[1:]
	}

	// Trailing slash → directory-only match
	if strings.HasSuffix(line, "/") {
		r.dirOnly = true
		line = strings.TrimRight(line, "/")
	}

	// Leading slash → anchored, remove it
	if strings.HasPrefix(line, "/") {
		r.anchored = true
		line = strings.TrimPrefix(line, "/")
	}

	// If pattern contains "/" (after stripping leading/trailing), it's anchored
	if !r.anchored && strings.Contains(line, "/") {
		r.anchored = true
	}

	// Split into segments and convert [!x] → [^x] for path.Match compatibility.
	// Gitignore uses [!...] for negated character classes; Go's path.Match uses [^...].
	r.segments = strings.Split(line, "/")
	for i, seg := range r.segments {
		if strings.Contains(seg, "[!") {
			r.segments[i] = strings.ReplaceAll(seg, "[!", "[^")
		}
	}

	if line == "" {
		return rule{}, false
	}
	r.literal = !strings.ContainsAny(line, `*?[\`)

	return r, true
}

// Compile parses pattern lines into a Matcher.
func Compile(lines []string) *Matcher {
	m := &Matcher{lastNegation: -1}
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t\r")
		r, ok := parseRule(line)
		if !ok {
			continue
		}
		if r.negated {
			m.hasNegation = true
			m.lastNegation = len(m.rules)
		}
		m.rules = append(m.rules, r)
		m.patterns = append(m.patterns, trimmed)
	}
	return m
}

// FileLines splits one ignore file into patterns. A UTF-8 signature is only
// special at the start of a file, including a separately read .local override.
func FileLines(text string) []string {
	return strings.Split(utils.TrimBOM(text), "\n")
}

func readRegularFile(path string) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	data, err := os.ReadFile(path)
	return data, err == nil
}

// ReadMatcher reads .skillignore and .skillignore.local from dir, merges
// their patterns (local appended after base so negations can override),
// and compiles them into a single Matcher.
// Returns a non-nil Matcher even if neither file exists (no-op matcher).
func ReadMatcher(dir string) *Matcher {
	var lines []string
	var hasLocal bool

	if data, ok := readRegularFile(filepath.Join(dir, ".skillignore")); ok {
		lines = FileLines(string(data))
	}

	if localData, ok := readRegularFile(filepath.Join(dir, ".skillignore.local")); ok {
		hasLocal = true
		lines = append(lines, FileLines(string(localData))...)
	}

	if len(lines) == 0 {
		return &Matcher{}
	}
	m := Compile(lines)
	m.HasLocal = hasLocal
	return m
}

// ReadAgentIgnoreMatcher reads .agentignore (and .agentignore.local) from dir
// and returns a compiled Matcher. Same gitignore-style pattern format as .skillignore.
func ReadAgentIgnoreMatcher(dir string) *Matcher {
	var lines []string
	var hasLocal bool

	data, err := os.ReadFile(filepath.Join(dir, ".agentignore"))
	if err == nil {
		lines = FileLines(string(data))
	}

	localData, localErr := os.ReadFile(filepath.Join(dir, ".agentignore.local"))
	if localErr == nil {
		hasLocal = true
		lines = append(lines, FileLines(string(localData))...)
	}

	if len(lines) == 0 {
		return &Matcher{}
	}
	m := Compile(lines)
	m.HasLocal = hasLocal
	return m
}

// HasRules reports whether the matcher has any compiled rules.
func (m *Matcher) HasRules() bool {
	return m != nil && len(m.rules) > 0
}

// Patterns returns the original non-blank, non-comment pattern strings
// that were compiled into rules. Returns nil for a nil or empty matcher.
func (m *Matcher) Patterns() []string {
	if m == nil || len(m.patterns) == 0 {
		return nil
	}
	out := make([]string, len(m.patterns))
	copy(out, m.patterns)
	return out
}

// Match returns true if the given path should be ignored.
// isDir indicates whether the path is a directory.
// It checks parent directories too: if "vendor" is ignored, "vendor/foo/bar"
// is also ignored (unless a later negation rule un-ignores it).
func (m *Matcher) Match(skillPath string, isDir bool) bool {
	ignored, _ := m.matchWithRule(skillPath, isDir)
	return ignored
}

// matchWithRule reports whether skillPath is ignored and, when ignored, the
// index of the rule that caused it to be ignored (-1 otherwise).
func (m *Matcher) matchWithRule(skillPath string, isDir bool) (bool, int) {
	if m == nil || len(m.rules) == 0 {
		return false, -1
	}

	skillPath = normalizePath(skillPath)

	// Build list of prefixes to check (parent dirs + full path).
	// For "a/b/c": check "a" (dir), "a/b" (dir), "a/b/c" (isDir).
	parts := strings.Split(skillPath, "/")

	// Evaluate from outermost prefix inward: last matching rule wins, and an
	// earlier rule cannot override a later rule that already hid a parent dir.
	ignored := false
	ignoredBy := -1
	for i := range parts {
		prefix := parts[:i+1]
		cIsDir := i < len(parts)-1 || isDir
		for idx, r := range m.rules {
			if ignored && idx < ignoredBy {
				continue
			}
			if r.dirOnly && !cIsDir {
				continue
			}
			if matchRule(r, prefix) {
				if r.negated {
					ignored = false
					ignoredBy = -1
				} else {
					ignored = true
					ignoredBy = idx
				}
			}
		}

		// Early exit: if ignored and no later negation rule can un-ignore descendants.
		if ignored && ignoredBy >= m.lastNegation {
			return true, ignoredBy
		}
	}

	return ignored, ignoredBy
}

// CanSkipDir returns true if it's safe to skip this entire directory
// during a filesystem walk (e.g., with filepath.SkipDir).
// When negation patterns exist, it returns false if any negation pattern
// after the rule that hid this directory could potentially match a descendant.
func (m *Matcher) CanSkipDir(dirPath string) bool {
	if m == nil || len(m.rules) == 0 {
		return false
	}

	ignored, ignoredBy := m.matchWithRule(dirPath, true)
	if !ignored {
		return false
	}

	// If no negation rules follow the rule hiding dirPath, safe to skip.
	if !m.hasNegation || ignoredBy >= m.lastNegation {
		return true
	}

	// Check if any later negation rule could match inside this directory.
	// Path is already normalized by the matchWithRule call above, but normalize
	// for callers that bypass it in the future.
	dirPath = normalizePath(dirPath)

	dirSegments := strings.Split(dirPath, "/")
	for _, r := range m.rules[ignoredBy+1:] {
		if !r.negated {
			continue
		}
		// Non-anchored negation patterns can match anything inside.
		if !r.anchored {
			return false
		}
		// An anchored negation reaches inside when its pattern can match a path
		// under dirPath. Comparing path prefixes is not enough: "**/keep" and
		// "*/keep" reach inside "build" without spelling it out.
		if negationReachesUnder(r.segments, dirSegments) {
			return false
		}
	}

	return true
}

// negationReachesUnder reports whether pattern can match dir or a path under it, so
// skipping dir would hide a skill the negation re-enables. Segments match as in
// matchSegments. A "**" met before dir runs out can absorb the rest of dir.
func negationReachesUnder(pattern, dir []string) bool {
	for i, seg := range dir {
		if i == len(pattern) {
			return false
		}
		if pattern[i] == "**" {
			return true
		}
		if ok, _ := path.Match(pattern[i], seg); !ok {
			return false
		}
	}
	return true
}

// matchRule checks if a single rule matches a given path, split into segments.
func matchRule(r rule, pathSegs []string) bool {
	if r.literal {
		if r.anchored {
			return slices.Equal(r.segments, pathSegs)
		}
		return r.segments[0] == pathSegs[len(pathSegs)-1]
	}

	if r.anchored {
		// Anchored: match from root
		return matchSegments(r.segments, pathSegs)
	}

	// Non-anchored without "/": match basename at any depth
	if len(r.segments) == 1 {
		basename := pathSegs[len(pathSegs)-1]
		ok, _ := path.Match(r.segments[0], basename)
		return ok
	}

	// Non-anchored with multiple segments: slide pattern across path
	return matchSegments(r.segments, pathSegs)
}

// matchSegments recursively matches pattern segments against path segments.
// Handles ** (zero or more directories), and per-segment globs via path.Match.
// Uses memoization to avoid exponential backtracking on multiple consecutive ** segments.
func matchSegments(pat, p []string) bool {
	hasGlobstar := false
	for _, seg := range pat {
		if seg == "**" {
			hasGlobstar = true
			break
		}
	}

	if !hasGlobstar {
		if len(pat) != len(p) {
			return false
		}
		for i := range pat {
			matched, _ := path.Match(pat[i], p[i])
			if !matched {
				return false
			}
		}
		return true
	}

	type key struct {
		pi int
		pp int
	}
	memo := make(map[key]bool)

	var match func(pi, pp int) bool
	match = func(pi, pp int) bool {
		k := key{pi: pi, pp: pp}
		if v, ok := memo[k]; ok {
			return v
		}

		for pi < len(pat) && pp < len(p) {
			if pat[pi] == "**" {
				if pi == len(pat)-1 {
					memo[k] = true
					return true
				}
				for skip := pp; skip <= len(p); skip++ {
					if match(pi+1, skip) {
						memo[k] = true
						return true
					}
				}
				memo[k] = false
				return false
			}
			matched, _ := path.Match(pat[pi], p[pp])
			if !matched {
				memo[k] = false
				return false
			}
			pi++
			pp++
		}

		for pi < len(pat) && pat[pi] == "**" {
			pi++
		}

		res := pi == len(pat) && pp == len(p)
		memo[k] = res
		return res
	}

	return match(0, 0)
}

// --- Deprecated API (backward compatibility) ---

// ReadPatterns reads a .skillignore file from dir.
// Deprecated: Use ReadMatcher instead.
func ReadPatterns(dir string) []string {
	data, err := os.ReadFile(filepath.Join(dir, ".skillignore"))
	if err != nil {
		return nil
	}
	var patterns []string
	for _, line := range FileLines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, strings.TrimRight(line, "/"))
	}
	return patterns
}

// Match returns true if skillPath matches any pattern using the old matcher.
// Deprecated: Use Matcher.Match instead.
func Match(skillPath string, patterns []string) bool {
	for _, p := range patterns {
		if strings.HasSuffix(p, "*") {
			if strings.HasPrefix(skillPath, strings.TrimSuffix(p, "*")) {
				return true
			}
		} else if skillPath == p || strings.HasPrefix(skillPath, p+"/") {
			return true
		}
	}
	return false
}
