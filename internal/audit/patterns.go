package audit

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
	"skillshare/internal/projectdir"
)

// auditRulesFileName is the per-project audit rule override file, resolved
// inside whichever project directory is active.
const auditRulesFileName = "audit-rules.yaml"

// Severity levels for audit findings.
const (
	SeverityCritical = "CRITICAL"
	SeverityHigh     = "HIGH"
	SeverityMedium   = "MEDIUM"
	SeverityLow      = "LOW"
	SeverityInfo     = "INFO"
)

// validSeverities is the set of accepted severity values.
var validSeverities = map[string]bool{
	SeverityCritical: true,
	SeverityHigh:     true,
	SeverityMedium:   true,
	SeverityLow:      true,
	SeverityInfo:     true,
}

var severityRank = map[string]int{
	SeverityCritical: 0,
	SeverityHigh:     1,
	SeverityMedium:   2,
	SeverityLow:      3,
	SeverityInfo:     4,
}

// DefaultThreshold returns the default block threshold.
func DefaultThreshold() string {
	return SeverityCritical
}

// severityAliases maps shorthand forms to canonical severity names.
var severityAliases = map[string]string{
	"CRIT": SeverityCritical,
	"C":    SeverityCritical,
	"H":    SeverityHigh,
	"MED":  SeverityMedium,
	"M":    SeverityMedium,
	"L":    SeverityLow,
	"I":    SeverityInfo,
}

// NormalizeSeverity normalizes and validates a severity-like value.
// Accepts full names (CRITICAL, HIGH, …) and shorthands (CRIT, C, H, MED, M, L, I).
func NormalizeSeverity(v string) (string, error) {
	sev := strings.ToUpper(strings.TrimSpace(v))
	if sev == "" {
		return "", fmt.Errorf("empty severity")
	}
	if validSeverities[sev] {
		return sev, nil
	}
	if canonical, ok := severityAliases[sev]; ok {
		return canonical, nil
	}
	return "", fmt.Errorf("invalid severity %q", v)
}

// NormalizeThreshold normalizes block threshold, defaulting to CRITICAL when empty.
func NormalizeThreshold(v string) (string, error) {
	if strings.TrimSpace(v) == "" {
		return DefaultThreshold(), nil
	}
	return NormalizeSeverity(v)
}

// SeverityRank returns the sort/block rank for a severity.
// Lower rank means higher severity.
func SeverityRank(sev string) int {
	if rank, ok := severityRank[sev]; ok {
		return rank
	}
	return 999
}

// rule defines a single compiled scanning pattern.
type rule struct {
	Files              []string
	matchKind          string
	requestRegex       *regexp.Regexp // embedded metadata request context
	ID                 string
	Severity           string
	Pattern            string // rule name
	Message            string
	Confidence         float64
	Regex              *regexp.Regexp
	Exclude            *regexp.Regexp // if non-nil, suppress match when this also matches
	severityOverridden bool
	excludePhrase      bool
	pythonInertContext bool // built-in credential rule; see inertSeverity
	upperLabelInSource bool // built-in prompt-injection-1; see rulesForFile
	regexReceivers     bool // built-in dynamic-code-exec-0; see rulesForFile
	packedCode         bool // built-in packed-code-exec-0; see rulesForFile
	runOnInstall       bool // built-in run-on-install-0; see rulesForFile
	// fileExclude is set per file by rulesForFile: exec on the file's RegExp constants.
	fileExclude    *regexp.Regexp
	upperLabelOnly bool         // set per file by rulesForFile
	skipLines      map[int]bool // set per file by rulesForFile
	// lines is set per file by rulesForFile and replaces the per-line match.
	lines map[int]bool
	// acceptanceContext is set per file by rulesForFile and copied to findings.
	acceptanceContext string
	// prefilter is a conservative literal that must appear in a candidate line
	// before running the full regex. Empty means no fast prefilter is available.
	prefilter     string
	prefilterFold bool
}

const defaultRuleConfidence = 0.95

// yamlRule is the YAML deserialization type for a single rule.
type yamlRule struct {
	Files                fileGlobs `yaml:"files,omitempty"`
	matchKind            string    `yaml:"-"`
	requestRegex         string    `yaml:"-"`
	ID                   string    `yaml:"id"`
	Severity             string    `yaml:"severity"`
	Pattern              string    `yaml:"pattern"`
	Message              string    `yaml:"message"`
	Confidence           *float64  `yaml:"confidence,omitempty"`
	Regex                string    `yaml:"regex"`
	Exclude              string    `yaml:"exclude,omitempty"`
	Enabled              *bool     `yaml:"enabled,omitempty"` // nil = true; false = disable
	severityOverridden   bool      `yaml:"-"`
	confidenceOverridden bool      `yaml:"-"`
	excludePhrase        bool      `yaml:"-"`
	upperLabelInSource   bool      `yaml:"-"`
	regexReceivers       bool      `yaml:"-"`
	packedCode           bool      `yaml:"-"`
	runOnInstall         bool      `yaml:"-"`
	pythonInertContext   bool      `yaml:"-"`
}

type rulesFile struct {
	// Builtin turns the rules skillshare ships off (false) or back on (true).
	// nil leaves the choice to the outer layer; see builtinState.
	Builtin *bool      `yaml:"builtin,omitempty"`
	Rules   []yamlRule `yaml:"rules"`
}

// reportsLine reports whether the rule applies to a line, counted from 1.
func (r rule) reportsLine(number int, line string) bool {
	if r.skipLines[number] {
		return false
	}
	if r.lines != nil {
		return r.lines[number]
	}
	return r.matchesLine(line)
}

func (r rule) matchesLine(line string) bool {
	if r.ID == ruleWhitespacePadding || !r.matchesSensitiveLine(line) {
		return false
	}
	if r.upperLabelOnly {
		if label := r.Regex.FindString(line); label != strings.ToUpper(label) {
			return false
		}
	}
	if !matchesAny(line, r.Exclude, r.fileExclude) {
		return true
	}
	if r.excludePhrase {
		line = removeExcludedSpans(r.Regex, r.Exclude, line)
		return r.Regex.MatchString(removeExcludedSpans(r.Regex, r.fileExclude, line))
	}
	return false
}

func matchesAny(line string, res ...*regexp.Regexp) bool {
	for _, re := range res {
		if re != nil && re.MatchString(line) {
			return true
		}
	}
	return false
}

// removeExcludedSpans blanks each exclude match, so another match on the line
// still reports. A `keep` group survives the removal. A span holding more than
// one rule match stays: it cannot be a single benign construct, such as a
// "regex literal" that opens inside a string and swallows a real call.
func removeExcludedSpans(match, exclude *regexp.Regexp, line string) string {
	if exclude == nil {
		return line
	}
	keep := exclude.SubexpIndex("keep")
	var b strings.Builder
	last := 0
	for _, m := range exclude.FindAllStringSubmatchIndex(line, -1) {
		if len(match.FindAllStringIndex(line[m[0]:m[1]], 2)) > 1 {
			continue
		}
		b.WriteString(line[last:m[0]])
		if keep > 0 && m[2*keep] >= 0 {
			b.WriteString(line[m[2*keep]:m[2*keep+1]])
		}
		b.WriteByte(' ')
		last = m[1]
	}
	b.WriteString(line[last:])
	return b.String()
}

//go:embed rules.yaml
var defaultRulesData []byte

var (
	builtinRules    []rule
	builtinRulesErr error
	builtinOnce     sync.Once

	builtinYAMLCache []yamlRule
	builtinYAMLOnce  sync.Once

	globalRules    []rule
	globalRulesErr error
	globalOnce     sync.Once
)

// loadBuiltinRules parses and compiles the embedded rules.yaml + table-driven credential rules.
func loadBuiltinRules() ([]rule, error) {
	builtinOnce.Do(func() {
		yr, err := parseBuiltinRulesYAML()
		if err != nil {
			builtinRulesErr = fmt.Errorf("builtin rules: %w", err)
			return
		}
		builtinRules, builtinRulesErr = compileRules(yr)
	})
	return builtinRules, builtinRulesErr
}

// Rules returns the compiled rules for global mode (builtin + global user overrides).
func Rules() ([]rule, error) {
	globalOnce.Do(func() {
		builtin, err := loadBuiltinRules()
		if err != nil {
			globalRulesErr = err
			return
		}

		path := globalAuditRulesPath()
		global, err := loadUserRulesFile(path)
		if err != nil {
			globalRulesErr = fmt.Errorf("global user rules: %w", err)
			return
		}

		if global == nil {
			globalRules = builtin
			return
		}

		merged, _ := mergeRuleLayers(builtinYAML(), global, nil)
		globalRules, err = compileRules(merged)
		if err != nil {
			globalRulesErr = fmt.Errorf("global user rules: %s: %w", path, err)
		}
	})
	return globalRules, globalRulesErr
}

// RulesWithProject returns compiled rules for project mode
// (builtin + global user + project user overrides).
func RulesWithProject(projectRoot string) ([]rule, error) {
	// Start from global rules' YAML (builtin + global user merged)
	builtin, err := loadBuiltinRules()
	if err != nil {
		return nil, err
	}

	global, err := loadUserRulesFile(globalAuditRulesPath())
	if err != nil {
		return nil, fmt.Errorf("global user rules: %w", err)
	}

	projectPath := filepath.Join(projectdir.Resolve(projectRoot), auditRulesFileName)
	project, err := loadUserRulesFile(projectPath)
	if err != nil {
		return nil, fmt.Errorf("project user rules: %w", err)
	}

	if project == nil && global == nil {
		return builtin, nil
	}
	if project == nil {
		// Only global overrides, no project overrides
		rules, err := Rules()
		if err != nil {
			return nil, err
		}
		return rules, nil
	}

	merged, _ := mergeRuleLayers(builtinYAML(), global, project)
	rules, err := compileRules(merged)
	if err != nil {
		// Blame the global file when its rules fail on their own.
		if global != nil {
			if _, globalErr := Rules(); globalErr != nil {
				return nil, globalErr
			}
		}
		return nil, fmt.Errorf("project user rules: %s: %w", projectPath, err)
	}
	return rules, nil
}

// builtinYAML returns the parsed (not compiled) builtin rules for merging.
// Includes both rules.yaml entries and table-driven credential rules.
// Result is cached; returns a copy to prevent mutation of the cache.
func builtinYAML() []yamlRule {
	builtinYAMLOnce.Do(func() {
		// Already validated in loadBuiltinRules, safe to ignore error
		builtinYAMLCache, _ = parseBuiltinRulesYAML()
	})
	result := make([]yamlRule, len(builtinYAMLCache))
	copy(result, builtinYAMLCache)
	return result
}

func parseBuiltinRulesYAML() ([]yamlRule, error) {
	rules, err := parseRulesYAML(defaultRulesData)
	if err != nil {
		return nil, err
	}
	rules = append(rules, credentialYAMLRules()...)
	rules = append(rules, bundledYAMLRules()...)
	var requestRegex string
	for _, r := range rules {
		if r.ID == "ssrf-internal-0" {
			requestRegex = r.Regex
		}
	}
	for i := range rules {
		switch rules[i].ID {
		case "prompt-injection-2", "prompt-injection-5", "dynamic-code-exec-0", "hidden-unicode-4":
			rules[i].excludePhrase = true
		}
		rules[i].upperLabelInSource = rules[i].ID == "prompt-injection-1"
		rules[i].regexReceivers = rules[i].ID == "dynamic-code-exec-0"
		rules[i].packedCode = rules[i].ID == rulePackedCode
		rules[i].runOnInstall = rules[i].ID == ruleRunOnInstall
		rules[i].pythonInertContext = rules[i].Pattern == "credential-access"
		switch rules[i].ID {
		case "ssrf-metadata-0":
			rules[i].matchKind = rules[i].ID
			rules[i].requestRegex = requestRegex
		case "ssrf-internal-0", "unsafe-deserialization-yaml", "unsafe-deserialization-torch", "unsafe-deserialization-php", "hidden-unicode-0":
			rules[i].matchKind = rules[i].ID
		}
	}
	return rules, nil
}

// parseRulesYAML parses YAML bytes into yamlRule slice.
func parseRulesYAML(data []byte) ([]yamlRule, error) {
	f, err := parseRulesFile(data)
	if err != nil {
		return nil, err
	}
	return f.Rules, nil
}

// parseRulesFile parses a whole audit-rules.yaml, the `builtin` key included.
func parseRulesFile(data []byte) (*rulesFile, error) {
	var f rulesFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	for _, r := range f.Rules {
		if err := validateRuleFiles(r.Files); err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.ID, err)
		}
		if r.ID == ruleWhitespacePadding && (r.Regex != "" || r.Exclude != "") {
			return nil, fmt.Errorf("rule %q: regex and exclude are not supported", r.ID)
		}
	}
	return &f, nil
}

// compileRules validates and compiles yamlRule slice into rule slice.
func compileRules(yr []yamlRule) ([]rule, error) {
	// Never nil: scanners read a nil rule set as "load the global rules", so a
	// project that switches every rule off must still get an empty set.
	rules := make([]rule, 0, len(yr))
	for _, y := range yr {
		if err := validateRuleFiles(y.Files); err != nil {
			return nil, fmt.Errorf("rule %q: %w", y.ID, err)
		}
		if y.Enabled != nil && !*y.Enabled {
			continue // disabled rule
		}
		sev, err := NormalizeSeverity(y.Severity)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", y.ID, err)
		}
		if y.Regex == "" && y.ID != ruleWhitespacePadding {
			return nil, fmt.Errorf("rule %q: empty regex", y.ID)
		}
		re, err := regexp.Compile(y.Regex)
		if err != nil {
			return nil, fmt.Errorf("rule %q: invalid regex: %w", y.ID, err)
		}

		confidence := defaultRuleConfidence
		if y.Confidence != nil {
			confidence = *y.Confidence
			if math.IsNaN(confidence) || confidence < 0 || confidence > 1 {
				return nil, fmt.Errorf("rule %q: confidence must be between 0 and 1", y.ID)
			}
		}

		r := rule{
			Files:              append([]string(nil), y.Files...),
			matchKind:          y.matchKind,
			ID:                 y.ID,
			Severity:           sev,
			Pattern:            y.Pattern,
			Message:            y.Message,
			Confidence:         confidence,
			Regex:              re,
			severityOverridden: y.severityOverridden,
			excludePhrase:      y.excludePhrase,
			upperLabelInSource: y.upperLabelInSource,
			regexReceivers:     y.regexReceivers,
			packedCode:         y.packedCode,
			runOnInstall:       y.runOnInstall,
			pythonInertContext: y.pythonInertContext,
		}
		r.prefilter, r.prefilterFold = deriveRulePrefilter(y.Regex, re)
		if y.requestRegex != "" {
			r.requestRegex, err = regexp.Compile(y.requestRegex)
			if err != nil {
				return nil, fmt.Errorf("rule %q: invalid request context: %w", y.ID, err)
			}
		}
		if y.Exclude != "" {
			excl, err := regexp.Compile(y.Exclude)
			if err != nil {
				return nil, fmt.Errorf("rule %q: invalid exclude regex: %w", y.ID, err)
			}
			r.Exclude = excl
		}
		rules = append(rules, r)
	}
	return rules, nil
}

// loadUserRules reads the rules of an optional user audit-rules.yaml file.
// Returns nil, nil if the file does not exist.
func loadUserRules(path string) ([]yamlRule, error) {
	f, err := loadUserRulesFile(path)
	return f.rules(), err
}

// loadUserRulesFile reads an optional user audit-rules.yaml file, the
// `builtin` key included. Returns nil, nil if the file does not exist.
func loadUserRulesFile(path string) (*rulesFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	f, err := parseRulesFile(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// isPatternLevel returns true when an overlay entry targets all rules
// sharing a pattern name rather than a single rule by ID.
func isPatternLevel(r yamlRule) bool {
	return r.ID == "" && r.Pattern != "" && r.Regex == ""
}

// mergeYAMLRules merges overlay rules into base rules.
//
// Overlay entries come in two flavours:
//  1. Pattern-level (no id, has pattern, no regex): applied to every base
//     rule whose Pattern field matches.
//  2. ID-level (has id): matched to a single base rule, or appended as new.
//
// Processing order:
//   - Phase 1: pattern-level overlays (bulk disable / severity override)
//   - Phase 2: id-level overlays (can override pattern-level, e.g. re-enable
//     an individual rule after a pattern-level disable)
func mergeYAMLRules(base, overlay []yamlRule) []yamlRule {
	// Separate overlay into pattern-level and id-level entries.
	var patternOverlays, idOverlays []yamlRule
	for _, o := range overlay {
		o.severityOverridden = o.severityOverridden || o.Severity != ""
		if isPatternLevel(o) {
			patternOverlays = append(patternOverlays, o)
		} else {
			idOverlays = append(idOverlays, o)
		}
	}

	// Index base rules by ID for fast lookup.
	idx := make(map[string]int, len(base))
	result := make([]yamlRule, len(base))
	copy(result, base)
	for i, r := range result {
		idx[r.ID] = i
	}

	// Phase 1: apply pattern-level overlays to every matching base rule.
	for _, po := range patternOverlays {
		for i := range result {
			if result[i].Pattern != po.Pattern {
				continue
			}
			if po.Enabled != nil && !*po.Enabled {
				result[i].Enabled = po.Enabled
			}
			if po.Files != nil {
				result[i].Files = po.Files
			}
			if po.Confidence != nil {
				result[i].Confidence = po.Confidence
				result[i].confidenceOverridden = true
			}
			if po.Severity != "" {
				result[i].Severity = po.Severity
				result[i].severityOverridden = true
			}
		}
	}

	// Phase 2: apply id-level overlays with field-level merge.
	for _, o := range idOverlays {
		if pos, exists := idx[o.ID]; exists {
			if o.Regex != "" {
				// Full custom rule (has regex) → replace entirely.
				result[pos] = o
				result[pos].confidenceOverridden = o.Confidence != nil
			} else {
				// Partial overlay (toggle / severity override) → merge fields.
				if o.Enabled != nil {
					if *o.Enabled {
						// Explicit enabled:true clears a disabled flag
						// (e.g. from pattern-level).
						result[pos].Enabled = nil
					} else {
						result[pos].Enabled = o.Enabled
					}
				}
				if o.Files != nil {
					result[pos].Files = o.Files
				}
				if o.Confidence != nil {
					result[pos].Confidence = o.Confidence
					result[pos].confidenceOverridden = true
				}
				if o.Severity != "" {
					result[pos].Severity = o.Severity
					result[pos].severityOverridden = true
				}
			}
		} else {
			// New rule — append.
			result = append(result, o)
		}
	}

	return result
}

// globalAuditRulesPath returns the path to the global user audit-rules.yaml,
// next to config.yaml, respecting SKILLSHARE_CONFIG.
func globalAuditRulesPath() string {
	return GlobalAuditRulesPath()
}

// GlobalAuditRulesPath returns the path to the global user audit-rules.yaml.
func GlobalAuditRulesPath() string {
	return filepath.Join(configDir(), "audit-rules.yaml")
}

// ProjectAuditRulesPath returns the path to a project's audit-rules.yaml.
func ProjectAuditRulesPath(projectRoot string) string {
	return filepath.Join(projectdir.Resolve(projectRoot), auditRulesFileName)
}

// configDir returns the skillshare config directory without importing
// internal/config (which would create an import cycle).
func configDir() string {
	if envPath := os.Getenv("SKILLSHARE_CONFIG"); envPath != "" {
		return filepath.Dir(envPath)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "skillshare")
}

// DefaultRulesTemplate returns the scaffold YAML content for a new audit-rules.yaml.
func DefaultRulesTemplate() string {
	return `# Custom audit rules for skillshare.
# Rules are merged on top of built-in rules in order:
#   built-in → global (~/.config/skillshare/audit-rules.yaml) → project (.skillshare/audit-rules.yaml)
#
# Each rule needs: id, severity (CRITICAL/HIGH/MEDIUM/LOW/INFO), pattern, message, regex.
# Optional: files (relative path.Match globs, e.g. ["*.py"]),
# exclude (suppress match when line also matches), enabled (false to disable).
#
# builtin: false turns off the regex rules skillshare ships, including rules
# added by later releases. The rules below, the bundled-* and whitespace-padding
# checks and the analyzers keep running. Remove it or set builtin: true to turn
# them back on with the overrides below. Analyzers are configured with
# audit.enabled_analyzers in config.yaml.
# builtin: false

rules:
  # Example: flag TODO comments as informational
  # - id: flag-todo
  #   severity: MEDIUM
  #   pattern: todo-comment
  #   message: "TODO comment found"
  #   regex: '(?i)\bTODO\b'

  # Example: disable a built-in rule by id
  # - id: insecure-http-0
  #   enabled: false

  # Example: disable the dangling-link structural check
  # - id: dangling-link
  #   enabled: false

  # Example: override a built-in rule (match by id, change severity)
  # - id: destructive-commands-2
  #   severity: MEDIUM
  #   pattern: destructive-commands
  #   message: "Sudo usage (downgraded)"
  #   regex: '(?i)\bsudo\s+'
`
}

// InitRulesFile creates a starter audit-rules.yaml at the given path.
// Returns an error if the file already exists.
func InitRulesFile(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("file already exists: %s", path)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(DefaultRulesTemplate()), 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}

// ValidateRulesYAML parses raw YAML and compiles all regex patterns.
// Returns the first error encountered, or nil if valid.
func ValidateRulesYAML(raw string) error {
	yr, err := parseRulesYAML([]byte(raw))
	if err != nil {
		return err
	}
	_, err = compileRules(yr)
	return err
}

// extractDisabledIDs returns the set of rule IDs explicitly disabled
// (enabled: false) in a merged yamlRule slice.
func extractDisabledIDs(yr []yamlRule) map[string]bool {
	m := make(map[string]bool)
	for _, r := range yr {
		if r.Enabled != nil && !*r.Enabled {
			m[r.ID] = true
		}
	}
	return m
}

var (
	disabledGlobalOnce   sync.Once
	disabledGlobalResult map[string]bool
)

// disabledIDsGlobal returns IDs disabled in global mode (builtin + global user overrides).
// Result is cached; call ResetGlobalCache() after mutating audit-rules.yaml.
func disabledIDsGlobal() map[string]bool {
	disabledGlobalOnce.Do(func() {
		// An unreadable file counts as no file, as in disabledIDsForProject.
		global, _ := loadUserRulesFile(globalAuditRulesPath())
		merged, _ := mergeRuleLayers(builtinYAML(), global, nil)
		disabledGlobalResult = extractDisabledIDs(merged)
	})
	return disabledGlobalResult
}

// DisabledRuleIDs returns the set of rule IDs disabled (enabled: false) in
// global mode. Used by callers (cmd, server) that build cross-skill findings
// outside the scan pipeline and must honour audit-rules.yaml.
func DisabledRuleIDs() map[string]bool { return disabledIDsGlobal() }

// DisabledRuleIDsForProject returns the set of rule IDs disabled in project
// mode (builtin + global user + project user overrides).
func DisabledRuleIDsForProject(projectRoot string) map[string]bool {
	return disabledIDsForProject(projectRoot)
}

// disabledIDsForProject returns IDs disabled in project mode
// (builtin + global user + project user overrides).
func disabledIDsForProject(projectRoot string) map[string]bool {
	global, _ := loadUserRulesFile(globalAuditRulesPath())
	project, _ := loadUserRulesFile(filepath.Join(projectdir.Resolve(projectRoot), auditRulesFileName))
	merged, _ := mergeRuleLayers(builtinYAML(), global, project)
	return extractDisabledIDs(merged)
}

// ResetGlobalCache resets cached global/builtin rules so the next call to
// Rules() or ListRules() re-reads from disk. Useful after ToggleRule/TogglePattern
// mutations that change audit-rules.yaml.
func ResetGlobalCache() {
	globalOnce = sync.Once{}
	globalRules = nil
	globalRulesErr = nil
	disabledGlobalOnce = sync.Once{}
	disabledGlobalResult = nil
	splitGlobalOnce = sync.Once{}
	splitGlobalContentRules = nil
	splitGlobalLinkRules = nil
}

// resetForTest resets cached state for testing.
func resetForTest() {
	builtinOnce = sync.Once{}
	builtinRules = nil
	builtinRulesErr = nil
	builtinYAMLOnce = sync.Once{}
	builtinYAMLCache = nil
	ResetGlobalCache()
}
