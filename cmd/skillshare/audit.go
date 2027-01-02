package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	gitops "skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/resource"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	versionpkg "skillshare/internal/version"
)

const largeAuditThreshold = 1000

var errAuditDeclined = errors.New("audit declined by user")

// auditExecutionError preserves the audit exit code when another command,
// such as list, launches an audit and returns its error.
type auditExecutionError struct{ cause error }

func (e *auditExecutionError) Error() string { return e.cause.Error() }
func (e *auditExecutionError) Unwrap() error { return e.cause }

// Output format constants for --format flag.
const (
	formatText     = "text"
	formatJSON     = "json"
	formatSARIF    = "sarif"
	formatMarkdown = "markdown"
)

type auditOptions struct {
	Targets         []string
	Groups          []string
	InitRules       bool
	JSON            bool   // deprecated: use Format
	Format          string // formatText, formatJSON, or formatSARIF (default: formatText)
	Quiet           bool
	Yes             bool
	NoTUI           bool
	Threshold       string
	MinSeverity     string   // display-only; never used by policy or machine output
	Profile         string   // --profile: default/strict/permissive
	Dedupe          string   // --dedupe: legacy/global
	Analyzers       []string // --analyzer: repeatable allowlist
	PolicyLine      string   // computed: compact policy description for display
	PolicyProfile   string   // resolved profile name (for summary/TUI)
	PolicyDedupe    string   // resolved dedupe mode (for summary/TUI)
	PolicyAnalyzers []string // resolved enabled analyzers (for summary/TUI)
	BuiltinRulesOff bool     // audit-rules.yaml turns the built-in rules off
	RespectAccepted bool     // --respect-accepted: findings accepted earlier do not fail the audit
	skillsWalk      sourcewalk.Options
	acceptRoots     []string // skills and agents sources whose .metadata.json records acceptances
}

// markAccepted flags the findings accepted earlier when
// --respect-accepted is set, so they show as accepted and stop failing.
func (o auditOptions) markAccepted(r *audit.Result) {
	if !o.RespectAccepted {
		return
	}
	for _, root := range o.acceptRoots {
		if root != "" {
			install.ApplyAcceptedFindings(root, r.ScanTarget, r)
		}
	}
}

// isStructured returns true if the output format is machine-readable (json/sarif/markdown).
func (o auditOptions) isStructured() bool {
	return o.Format == formatJSON || o.Format == formatSARIF || o.Format == formatMarkdown
}

type auditRunSummary struct {
	Scope      string   `json:"scope,omitempty"`
	Skill      string   `json:"skill,omitempty"`
	Path       string   `json:"path,omitempty"`
	Scanned    int      `json:"scanned"`
	Passed     int      `json:"passed"`
	Warning    int      `json:"warning"`
	Failed     int      `json:"failed"`
	Critical   int      `json:"critical"`
	High       int      `json:"high"`
	Medium     int      `json:"medium"`
	Low        int      `json:"low"`
	Info       int      `json:"info"`
	Accepted   int      `json:"accepted,omitempty"` // findings --respect-accepted no longer fails
	WarnSkills []string `json:"warningSkills,omitempty"`
	FailSkills []string `json:"failedSkills,omitempty"`
	LowSkills  []string `json:"lowSkills,omitempty"`
	InfoSkills []string `json:"infoSkills,omitempty"`
	ScanErrors int      `json:"scanErrors"`
	// ScanFailures names each resource behind ScanErrors and why it was not scanned.
	ScanFailures     []audit.ScanFailure `json:"scanFailures,omitempty"`
	Mode             string              `json:"mode,omitempty"`
	Threshold        string              `json:"threshold,omitempty"`
	MaxSeverity      string              `json:"maxSeverity,omitempty"`
	RiskScore        int                 `json:"riskScore"`
	RiskLabel        string              `json:"riskLabel,omitempty"`
	AvgAnalyzability float64             `json:"avgAnalyzability"`
	BinaryFiles      int                 `json:"binaryFiles"`
	SkippedFiles     int                 `json:"skippedFiles"`
	OversizedFiles   int                 `json:"oversizedFiles"`
	ByCategory       map[string]int      `json:"byCategory,omitempty"`
	PolicyProfile    string              `json:"policyProfile,omitempty"`
	PolicyDedupe     string              `json:"policyDedupe,omitempty"`
	PolicyAnalyzers  []string            `json:"policyAnalyzers,omitempty"`
	BuiltinRulesOff  bool                `json:"builtinRulesOff,omitempty"`

	// SourceWarnings and Incomplete feed reports that show source-link
	// warnings beside the results; JSON carries them at the top level.
	SourceWarnings []string `json:"-"`
	Incomplete     bool     `json:"-"`
}

// setScanFailures records what could not be scanned. Without a finding the risk
// is then unknown, not clean.
func (s *auditRunSummary) setScanFailures(failures []audit.ScanFailure) {
	s.ScanErrors, s.ScanFailures = len(failures), failures
	if len(failures) > 0 && s.RiskLabel == "clean" {
		s.RiskLabel = "unknown"
	}
}

// addSourceLinkWarnings records the source links walk did not follow.
func (s *auditRunSummary) addSourceLinkWarnings(walk sourcewalk.Options) {
	s.SourceWarnings = sync.SourceLinkWarnings(walk, false)
	s.Incomplete = walk.Follow.Incomplete()
}

func (s auditRunSummary) toMarkdownOptions() audit.MarkdownOptions {
	return audit.MarkdownOptions{
		Scanned:          s.Scanned,
		Passed:           s.Passed,
		Warning:          s.Warning,
		Failed:           s.Failed,
		Critical:         s.Critical,
		High:             s.High,
		Medium:           s.Medium,
		Low:              s.Low,
		Info:             s.Info,
		Accepted:         s.Accepted,
		ScanErrors:       s.ScanErrors,
		ScanFailures:     s.ScanFailures,
		RiskScore:        s.RiskScore,
		RiskLabel:        s.RiskLabel,
		Threshold:        s.Threshold,
		Mode:             s.Mode,
		AvgAnalyzability: s.AvgAnalyzability,
		BinaryFiles:      s.BinaryFiles,
		SkippedFiles:     s.SkippedFiles,
		OversizedFiles:   s.OversizedFiles,
		Profile:          s.PolicyProfile,
		BuiltinRulesOff:  s.BuiltinRulesOff,
		ByCategory:       s.ByCategory,
		SourceWarnings:   s.SourceWarnings,
		Incomplete:       s.Incomplete,
	}
}

type auditJSONOutput struct {
	Results []*audit.Result `json:"results"`
	Summary auditRunSummary `json:"summary"`
	// Warnings names source links the scan did not follow. Incomplete is set
	// when one could not be read, so its skills went unscanned.
	Warnings   []string `json:"warnings,omitempty"`
	Incomplete bool     `json:"incomplete,omitempty"`
}

func cmdAudit(args []string) (err error) {
	defer func() {
		if err != nil {
			err = &auditExecutionError{cause: err}
		}
	}()
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--format", "--min-severity", "--threshold", "-T", "--group", "-G", "--profile", "--dedupe", "--analyzer", "--pattern", "--severity")
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	// Extract kind filter (e.g. "skillshare audit agents" or "--all").
	kind, rest := parseKindArg(rest)

	// Check for "rules" subcommand before standard audit arg parsing.
	if len(rest) > 0 && rest[0] == "rules" {
		return cmdAuditRules(mode, rest[1:])
	}

	opts, showHelp, err := parseAuditArgs(rest)
	if showHelp {
		return err
	}
	if err != nil {
		return err
	}

	// Reconcile legacy --json with --format.
	if opts.JSON {
		if opts.Format == "" {
			opts.Format = formatJSON
		}
	}
	if opts.Format == "" {
		opts.Format = formatText
	}
	if opts.InitRules {
		path := auditRulesPathForMode(mode, cwd)
		err := initAuditRules(path)
		writeAuditRulesLog(mode, cwd, start, map[string]any{
			"action": "init",
			"scope":  auditRulesScopeLabel(mode),
		}, err)
		return err
	}

	var (
		sourcePath       string
		agentsSourcePath string
		projectRoot      string
		ac               config.AuditConfig
		cfgPath          string
	)

	// Path mode: exactly 1 target that is an existing file/directory — no config needed.
	isSinglePath := len(opts.Targets) == 1 && len(opts.Groups) == 0 && pathExists(opts.Targets[0])
	if isSinglePath {
		if mode == modeProject {
			projectRoot = cwd
			cfgPath = config.ProjectConfigPath(cwd)
			if cfg, err := config.LoadProject(cwd); err == nil {
				ac = projectAuditConfig(cfg)
				opts.skillsWalk = projectSkillsWalk(cwd, cfg)
				opts.acceptRoots = []string{cfg.EffectiveSkillsSource(cwd), cfg.EffectiveAgentsSource(cwd)}
			}
		} else {
			cfgPath = config.ConfigPath()
			ac = config.GlobalAuditDefaults()
			if cfg, err := config.LoadReadOnly(); err == nil {
				opts.skillsWalk = cfg.SkillsWalk()
				opts.acceptRoots = []string{cfg.EffectiveSkillsSource(), cfg.EffectiveAgentsSource()}
			}
		}
	} else if mode == modeProject {
		if !projectConfigExists(cwd) {
			if opts.Format == formatJSON {
				return writeJSONError(errProjectNotInitialized)
			}
			return errProjectNotInitialized
		}
		rt, err := loadProjectRuntime(cwd)
		if err != nil {
			return err
		}
		sourcePath = rt.sourcePath
		agentsSourcePath = rt.agentsSourcePath
		opts.skillsWalk = rt.skillsWalk()
		projectRoot = cwd
		ac = projectAuditConfig(rt.config)
		cfgPath = config.ProjectConfigPath(cwd)
	} else {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		sourcePath = cfg.EffectiveSkillsSource()
		agentsSourcePath = cfg.EffectiveAgentsSource()
		opts.skillsWalk = cfg.SkillsWalk()
		ac = cfg.Audit
		cfgPath = config.ConfigPath()
	}
	if !isSinglePath {
		opts.acceptRoots = []string{sourcePath, agentsSourcePath}
	}

	policy := resolveAuditPolicy(ac, opts)
	threshold := policy.Threshold
	registry := audit.DefaultRegistry().ForPolicy(policy)
	opts.PolicyLine = formatPolicyLine(string(policy.Profile), string(policy.DedupeMode), policy.EnabledAnalyzers)
	opts.PolicyProfile = string(policy.Profile)
	opts.PolicyDedupe = string(policy.DedupeMode)
	opts.PolicyAnalyzers = policy.EnabledAnalyzers
	// A rules file that cannot be read makes the scan itself fail.
	if builtin, err := audit.BuiltinRulesFor(projectRoot); err == nil && !builtin.Enabled {
		opts.BuiltinRulesOff = true
		if !opts.isStructured() {
			ui.Warning(builtinOffNotice)
			ui.Note("Turn them on with 'skillshare audit rules builtin on'")
		}
	}

	var (
		results []*audit.Result
		summary auditRunSummary
	)

	hasTargets := len(opts.Targets) > 0 || len(opts.Groups) > 0
	isSingleName := len(opts.Targets) == 1 && len(opts.Groups) == 0 && !pathExists(opts.Targets[0])

	switch {
	case !hasTargets:
		results, summary, err = auditInstalled(sourcePath, agentsSourcePath, modeString(mode), projectRoot, threshold, kind, opts, registry)
	case isSinglePath:
		results, summary, err = auditPath(opts.Targets[0], modeString(mode), projectRoot, threshold, opts.Format, opts.PolicyLine, opts.MinSeverity, registry, opts.markAccepted, opts.skillsWalk.Follow)
	case isSingleName:
		results, summary, err = auditSkillByName(auditScanRoot(kind, sourcePath, agentsSourcePath), opts.Targets[0], modeString(mode), projectRoot, threshold, opts.Format, opts.PolicyLine, kind, registry, opts.skillsWalk, opts.MinSeverity, opts.markAccepted)
	default:
		results, summary, err = auditFiltered(sourcePath, agentsSourcePath, opts.Targets, opts.Groups, modeString(mode), projectRoot, threshold, kind, opts, registry)
	}
	if errors.Is(err, errAuditDeclined) {
		ui.Cancelled("scanned")
		return nil
	}
	if err != nil {
		logAuditOp(cfgPath, rest, summary, start, err, false)
		return err
	}

	// Apply global deduplication if policy requests it.
	if policy.DedupeMode == audit.DedupeGlobal {
		for _, r := range results {
			r.Findings = audit.DeduplicateGlobal(r.Findings)
			r.RiskScore = audit.CalculateRiskScore(r.Findings)
			r.RiskLabel = audit.RiskLabelFromScoreAndMaxSeverity(r.RiskScore, r.MaxSeverity())
			r.IsBlocked = r.HasSeverityAtOrAbove(threshold)
		}
		summary = recountSummary(results, threshold, summary)
	}

	applyPolicyToSummary(&summary, opts)

	blocked := summary.Failed > 0
	logAuditOp(cfgPath, rest, summary, start, nil, blocked)

	switch opts.Format {
	case formatSARIF:
		root := auditScanRoot(kind, sourcePath, agentsSourcePath)
		if isSinglePath {
			root = opts.Targets[0]
		}
		repoRoot := sarifRepoRoot(root)
		log := audit.ToSARIF(results, audit.SARIFOptions{ToolVersion: versionpkg.Version, ScanFailures: summary.ScanFailures, BuiltinRulesOff: summary.BuiltinRulesOff, RepoRoot: repoRoot})
		out, _ := json.MarshalIndent(log, "", "  ")
		fmt.Println(string(out))
	case formatJSON:
		out, _ := json.MarshalIndent(auditJSONOutput{
			Results:    results,
			Summary:    summary,
			Warnings:   sync.SourceLinkWarnings(opts.skillsWalk, false),
			Incomplete: opts.skillsWalk.Follow.Incomplete(),
		}, "", "  ")
		fmt.Println(string(out))
	case formatMarkdown:
		summary.addSourceLinkWarnings(opts.skillsWalk)
		mdOpts := summary.toMarkdownOptions()
		mdOpts.MinSeverity = opts.MinSeverity
		md := audit.ToMarkdown(results, mdOpts)
		fmt.Print(md)
	}

	if summary.ScanErrors > 0 {
		os.Exit(2)
	}
	if blocked {
		os.Exit(1)
	}
	return nil
}

// Resolve the scan root before looking inside it. The first result may belong
// to a tracked checkout nested in the repository being scanned.
func sarifRepoRoot(root string) string {
	if root == "" {
		return ""
	}
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		root = filepath.Dir(root)
	}
	top, _ := gitops.TopLevel(root)
	return top
}

func projectAuditConfig(project *config.ProjectConfig) config.AuditConfig {
	return project.Audit.WithFallback(config.GlobalAuditDefaults())
}

func resolveAuditPolicy(ac config.AuditConfig, opts auditOptions) audit.Policy {
	return audit.ResolvePolicy(audit.PolicyInputs{
		Profile:          opts.Profile,
		Threshold:        opts.Threshold,
		Dedupe:           opts.Dedupe,
		EnabledAnalyzers: opts.Analyzers,
		ConfigProfile:    ac.Profile,
		ConfigThreshold:  ac.BlockThreshold,
		ConfigDedupe:     ac.DedupeMode,
		ConfigAnalyzers:  ac.EnabledAnalyzers,
	})
}

func parseAuditArgs(args []string) (auditOptions, bool, error) {
	opts := auditOptions{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--help", "-h":
			printAuditHelp()
			return opts, true, nil
		case "--init-rules":
			opts.InitRules = true
		case "--json":
			opts.JSON = true
		case "--format":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value (text, json, sarif, markdown)", arg)
			}
			i++
			switch args[i] {
			case formatText, formatJSON, formatSARIF, formatMarkdown:
				opts.Format = args[i]
			default:
				return opts, false, fmt.Errorf("unknown format: %s (supported: text, json, sarif, markdown)", args[i])
			}
		case "--quiet", "-q":
			opts.Quiet = true
		case "--yes", "-y":
			opts.Yes = true
		case "--no-tui":
			opts.NoTUI = true
		case "--respect-accepted":
			opts.RespectAccepted = true
		case "--min-severity":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value", arg)
			}
			i++
			severity, err := audit.NormalizeSeverity(args[i])
			if err != nil {
				return opts, false, fmt.Errorf("--min-severity: %w", err)
			}
			opts.MinSeverity = severity
		case "--threshold", "-T":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value", arg)
			}
			i++
			threshold, err := normalizeInstallAuditThreshold(args[i])
			if err != nil {
				return opts, false, err
			}
			opts.Threshold = threshold
		case "--group", "-G":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("--group requires a value")
			}
			i++
			opts.Groups = append(opts.Groups, args[i])
		case "--profile":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value (default, strict, permissive)", arg)
			}
			i++
			switch args[i] {
			case "default", "strict", "permissive":
				opts.Profile = args[i]
			default:
				return opts, false, fmt.Errorf("unknown profile: %s (supported: default, strict, permissive)", args[i])
			}
		case "--dedupe":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value (legacy, global)", arg)
			}
			i++
			switch args[i] {
			case "legacy", "global":
				opts.Dedupe = args[i]
			default:
				return opts, false, fmt.Errorf("unknown dedupe mode: %s (supported: legacy, global)", args[i])
			}
		case "--analyzer":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("%s requires a value (static, dataflow, tier, integrity, metadata, structure, cross-skill)", arg)
			}
			i++
			switch args[i] {
			case "static", "dataflow", "tier", "integrity", "metadata", "structure", "cross-skill":
				opts.Analyzers = append(opts.Analyzers, args[i])
			default:
				return opts, false, fmt.Errorf("unknown analyzer: %s (supported: static, dataflow, tier, integrity, metadata, structure, cross-skill)", args[i])
			}
		default:
			if strings.HasPrefix(arg, "-") {
				return opts, false, fmt.Errorf("unknown option: %s", arg)
			}
			opts.Targets = append(opts.Targets, arg)
		}
	}
	return opts, false, nil
}

// auditSkillRef is a lightweight name+path pair used during audit discovery.
type auditSkillRef struct {
	inRepo bool
	name   string
	path   string
	rel    string
}

func collectInstalledSkillPaths(sourcePath string, walk sourcewalk.Options) ([]auditSkillRef, error) {
	// Audit does not need Targets (frontmatter parsing), saving ~2-5s on large
	// source directories (skips 100k SKILL.md reads).
	discovered, err := sync.DiscoverSourceSkillsForAudit(sourcePath, walk)
	if err != nil {
		return nil, fmt.Errorf("failed to discover skills: %w", err)
	}

	seen := make(map[string]bool)
	var skillPaths []auditSkillRef
	for _, d := range discovered {
		if seen[d.SourcePath] {
			continue
		}
		seen[d.SourcePath] = true
		skillPaths = append(skillPaths, auditSkillRef{inRepo: d.IsInRepo, name: d.FlatName, path: d.SourcePath, rel: filepath.ToSlash(d.RelPath)})
	}

	entries, _ := sourcewalk.ReadDir(sourcePath, walk)
	for _, e := range entries {
		if !e.IsDir() || utils.IsHidden(e.Name()) || utils.IsTrackedRepoDir(e.Name()) {
			// Tracked hub repos are already handled by DiscoverSourceSkillsForAudit.
			continue
		}
		p := filepath.Join(sourcePath, e.Name())
		if !seen[p] {
			seen[p] = true
			skillPaths = append(skillPaths, auditSkillRef{name: e.Name(), path: p, rel: e.Name()})
		}
	}

	return skillPaths, nil
}

// resolveSkillPath searches installed skills for a match by flat name or basename.
// Returns the full path if found, empty string otherwise.
func resolveSkillPath(sourcePath, name string, walk sourcewalk.Options) string {
	skills, err := collectInstalledSkillPaths(sourcePath, walk)
	if err != nil {
		return ""
	}
	for _, sp := range skills {
		if sp.name == name || filepath.Base(sp.path) == name {
			return sp.path
		}
	}
	return ""
}

// resolveAgentPath searches installed agents using the same name/path matching
// rules as list, disable, and uninstall (relative path with or without .md,
// flat name, or frontmatter/display name). Returns the logical SourcePath
// under agentsSourcePath so relative display names stay inside the agents folder
// even when agentsSourcePath is a symlink.
func resolveAgentPath(agentsSourcePath, name string) string {
	if agentsSourcePath == "" {
		return ""
	}
	discovered, err := resource.AgentKind{}.DiscoverAll(agentsSourcePath)
	if err != nil {
		return ""
	}
	if d, ok := resource.FindAgent(discovered, name); ok {
		return d.SourcePath
	}
	return ""
}

// crossSkillDisabledIDs returns the rule IDs disabled via audit-rules.yaml for
// the active mode, so cross-skill findings honour disabled rules.
func crossSkillDisabledIDs(projectRoot string) map[string]bool {
	if projectRoot != "" {
		return audit.DisabledRuleIDsForProject(projectRoot)
	}
	return audit.DisabledRuleIDs()
}

func scanSkillPath(skillPath, projectRoot string, registry *audit.Registry, follow ...*sourcewalk.Follow) (*audit.Result, error) {
	if registry != nil {
		if projectRoot != "" {
			return audit.ScanSkillFilteredForProject(skillPath, projectRoot, registry, follow...)
		}
		return audit.ScanSkillFiltered(skillPath, registry, follow...)
	}
	if projectRoot != "" {
		return audit.ScanSkillForProject(skillPath, projectRoot, follow...)
	}
	if len(follow) > 0 {
		return audit.ScanSkillWithFollow(skillPath, follow[0])
	}
	return audit.ScanSkill(skillPath)
}

func toAuditInputs(items []auditSkillRef, isFile bool) []audit.SkillInput {
	inputs := make([]audit.SkillInput, len(items))
	for i, item := range items {
		inputs[i] = audit.SkillInput{Name: item.name, Path: item.path, IsFile: isFile}
	}
	return inputs
}

func collectInstalledAgentPaths(agentsSourcePath string) ([]auditSkillRef, error) {
	if agentsSourcePath == "" {
		return nil, nil
	}
	if _, err := os.Stat(agentsSourcePath); os.IsNotExist(err) {
		return nil, nil
	}
	discovered, err := resource.AgentKind{}.Discover(agentsSourcePath)
	if err != nil {
		return nil, fmt.Errorf("failed to discover agents: %w", err)
	}
	return agentAuditRefs(discovered), nil
}

func agentAuditRefs(discovered []resource.DiscoveredResource) []auditSkillRef {
	var agentPaths []auditSkillRef
	// Audit scans ALL agents including disabled ones — security risks don't respect .agentignore.
	for _, d := range discovered {
		agentPaths = append(agentPaths, auditSkillRef{
			inRepo: d.IsInRepo,
			name:   d.FlatName,
			path:   d.SourcePath,
			rel:    filepath.ToSlash(d.RelPath),
		})
	}
	return agentPaths
}

// printAuditSourceLinkWarnings reports source links discovery did not follow,
// so a scan that missed an unavailable link does not read as complete.
func printAuditSourceLinkWarnings(walk sourcewalk.Options) {
	for _, w := range sync.SourceLinkWarnings(walk, false) {
		ui.Warning("%s", w)
	}
}

func discoverForKind(kind resourceKindFilter, sourcePath string, skillsWalk sourcewalk.Options) ([]auditSkillRef, error) {
	if kind == kindAgents {
		return collectInstalledAgentPaths(sourcePath)
	}
	return collectInstalledSkillPaths(sourcePath, skillsWalk)
}

// auditScanRoot picks the source a kind-filtered scan reads and relativizes
// against. The skills source is kept apart so the TUI can scan the other kind
// when switching tabs.
func auditScanRoot(kind resourceKindFilter, sourcePath, agentsSourcePath string) string {
	if kind == kindAgents {
		return agentsSourcePath
	}
	return sourcePath
}

func toInputsForKind(kind resourceKindFilter, items []auditSkillRef) []audit.SkillInput {
	return toAuditInputs(items, kind == kindAgents)
}

func scanPathTarget(targetPath, projectRoot string, registry *audit.Registry, follow ...*sourcewalk.Follow) (*audit.Result, error) {
	info, err := os.Stat(targetPath)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return scanSkillPath(targetPath, projectRoot, registry, follow...)
	}
	if projectRoot != "" {
		return audit.ScanFileForProject(targetPath, projectRoot)
	}
	return audit.ScanFile(targetPath)
}

func auditInstalled(sourcePath, agentsSourcePath, mode, projectRoot, threshold string, kind resourceKindFilter, opts auditOptions, reg *audit.Registry) ([]*audit.Result, auditRunSummary, error) {
	jsonOutput := opts.isStructured()
	base := auditRunSummary{
		Scope:     "all",
		Mode:      mode,
		Threshold: threshold,
	}

	// Phase 0: discover skills/agents.
	scanStart := time.Now()
	var spinner *ui.Spinner
	if !jsonOutput {
		spinner = ui.StartSpinner(fmt.Sprintf("Discovering %s...", kind.Noun(2)))
	}
	scanRoot := auditScanRoot(kind, sourcePath, agentsSourcePath)
	skillPaths, err := discoverForKind(kind, scanRoot, opts.skillsWalk)
	if err != nil {
		if spinner != nil {
			spinner.Fail("Discovery failed")
		}
		return nil, base, err
	}
	if spinner != nil {
		spinner.Stop()
		printAuditSourceLinkWarnings(opts.skillsWalk)
	}
	if len(skillPaths) == 0 {
		if spinner != nil {
			ui.Done(ui.MarkNone, fmt.Sprintf("No %s found", kind.Noun(2)), 0)
			printAuditDisplayCounts(nil, opts.MinSeverity)
		}
		return []*audit.Result{}, base, nil
	}

	// Phase 0.5: large audit confirmation prompt.
	if len(skillPaths) > largeAuditThreshold && !jsonOutput && !opts.Yes && ui.IsTTY() {
		ui.Warning("Found %d %s. This may take a while.", len(skillPaths), kind.Noun(len(skillPaths)))
		ui.Note(fmt.Sprintf("Use 'audit --group <dir>' or 'audit <name>' to scan specific %s", kind.Noun(2)))
		ok, err := ui.ConfirmAction("Continue?", false)
		if err != nil {
			return nil, base, err
		}
		if !ok {
			return nil, base, errAuditDeclined
		}
	}

	// Print the header before scan so user sees context while waiting.
	if !jsonOutput {
		printAuditHeader(mode, scanRoot, threshold, opts.PolicyLine)
	}

	// Phase 1: parallel scan with progress bar.
	var progressBar *ui.ProgressBar
	if !jsonOutput {
		progressBar = ui.StartProgress(fmt.Sprintf("Scanning %s", kind.Noun(2)), len(skillPaths))
	}
	onDone := func() {
		if progressBar != nil {
			progressBar.Increment()
		}
	}
	scanInputs := toInputsForKind(kind, skillPaths)
	scanResults := audit.ParallelScan(scanInputs, projectRoot, onDone, reg, opts.skillsWalk.Follow)
	if progressBar != nil {
		progressBar.Stop()
	}

	// Collect results and their elapsed times together.
	results := make([]*audit.Result, 0, len(skillPaths))
	elapsed := make([]time.Duration, 0, len(skillPaths))
	var failures []audit.ScanFailure
	for i, sp := range skillPaths {
		sr := scanResults[i]
		if sr.Err != nil {
			failures = append(failures, audit.ScanFailure{Name: sp.name, Error: sr.Err.Error()})
			if !jsonOutput {
				ui.Row(ui.MarkFail, sp.name, fmt.Sprintf("scan error: %v", sr.Err), ui.RowWidth(sp.name))
			}
			continue
		}
		sr.Result.Threshold = threshold
		opts.markAccepted(sr.Result)
		sr.Result.IsBlocked = sr.Result.HasSeverityAtOrAbove(threshold)
		sr.Result.InRepo = sp.inRepo
		sr.Result.Kind = kind.SingularNoun()
		// Use relative path so TUI shows group hierarchy (e.g. "frontend/vue/skill").
		if rel, err := filepath.Rel(scanRoot, sr.Result.ScanTarget); err == nil && rel != sr.Result.SkillName {
			sr.Result.SkillName = rel
		}
		results = append(results, sr.Result)
		elapsed = append(elapsed, sr.Elapsed)
	}

	summary := summarizeAuditResults(len(skillPaths), results, threshold)
	summary.Scope = "all"
	summary.Mode = mode
	summary.setScanFailures(failures)

	// Cross-skill analysis (after summary so counts are unaffected).
	if xr := audit.CrossSkillAnalysis(results, crossSkillDisabledIDs(projectRoot)); xr != nil {
		results = append(results, xr)
		elapsed = append(elapsed, 0) // synthetic result has no scan time
	}

	applyPolicyToSummary(&summary, opts)
	tuiCtx := &auditTUIContext{
		kind:             kind,
		sourcePath:       sourcePath,
		skillsWalk:       opts.skillsWalk,
		agentsSourcePath: agentsSourcePath,
		projectRoot:      projectRoot,
		threshold:        threshold,
		registry:         reg,
		mode:             mode,
		markAccepted:     opts.markAccepted,
	}
	if err := presentAuditResults(results, elapsed, scanResults, summary, jsonOutput, opts, time.Since(scanStart), tuiCtx); err != nil {
		return results, summary, err
	}

	return results, summary, nil
}

type auditGroupFilter struct {
	prefix string // normalized group path without trailing separators
	exact  bool   // true when the caller typed a path separator (/ or \)
}

// normalizeAuditGroup parses a --group filter, stripping trailing path
// separators while keeping leading and interior separators intact so invalid
// paths do not match real folders.
func normalizeAuditGroup(group string) auditGroupFilter {
	hasSep := strings.ContainsAny(group, `/\`)
	group = strings.ReplaceAll(group, `\`, "/")
	group = strings.TrimRight(group, "/")
	return auditGroupFilter{prefix: group, exact: hasSep}
}

func (f auditGroupFilter) matches(sp auditSkillRef) bool {
	if f.prefix == "" {
		return false
	}
	if strings.HasPrefix(sp.rel, f.prefix+"/") {
		return true
	}
	// Preserve legacy flat-prefix matching when no path separator was typed.
	if !f.exact {
		return strings.HasPrefix(sp.name, f.prefix+utils.NestedSeparator)
	}
	return false
}

func auditFiltered(sourcePath, agentsSourcePath string, names, groups []string, mode, projectRoot, threshold string, kind resourceKindFilter, opts auditOptions, reg *audit.Registry) ([]*audit.Result, auditRunSummary, error) {
	jsonOutput := opts.isStructured()
	base := auditRunSummary{
		Scope:     "filtered",
		Mode:      mode,
		Threshold: threshold,
	}

	scanRoot := auditScanRoot(kind, sourcePath, agentsSourcePath)
	var allSkills []auditSkillRef
	resolvedNames := make(map[string]bool)
	nameSet := make(map[string]bool, len(names))
	if kind == kindAgents && len(names) > 0 {
		// Resolve each name once, with the same path and display-name precedence
		// as a single-agent audit. A display name can also be another agent's path.
		agents, err := resource.AgentKind{}.DiscoverAll(scanRoot)
		if err != nil {
			return nil, base, fmt.Errorf("failed to discover agents: %w", err)
		}
		for _, n := range names {
			if agent, ok := resource.FindAgent(agents, n); ok {
				nameSet[agent.SourcePath] = true
				resolvedNames[n] = true
				continue
			}
			// Multi-name audits also accept a nested agent's basename.
			for _, agent := range agents {
				if filepath.Base(agent.SourcePath) == n {
					nameSet[agent.SourcePath] = true
					resolvedNames[n] = true
				}
			}
		}
		allSkills = agentAuditRefs(agents)
	} else {
		var err error
		allSkills, err = discoverForKind(kind, scanRoot, opts.skillsWalk)
		if err != nil {
			return nil, base, err
		}
		for _, n := range names {
			nameSet[n] = true
		}
	}
	if !jsonOutput {
		printAuditSourceLinkWarnings(opts.skillsWalk)
	}

	normGroups := make([]auditGroupFilter, 0, len(groups))
	for _, g := range groups {
		if ng := normalizeAuditGroup(g); ng.prefix != "" {
			normGroups = append(normGroups, ng)
		}
	}

	// Filter skills by names and groups.
	seen := make(map[string]bool)
	var matched []auditSkillRef

	for _, sp := range allSkills {
		nameMatched := nameSet[sp.path]
		if kind != kindAgents {
			nameMatched = nameSet[sp.name] || nameSet[filepath.Base(sp.path)]
			if nameMatched {
				resolvedNames[sp.name] = true
				resolvedNames[filepath.Base(sp.path)] = true
			}
		}
		if nameMatched {
			if !seen[sp.path] {
				seen[sp.path] = true
				matched = append(matched, sp)
			}
			continue
		}

		// Group match: source-relative path prefix (or legacy flat nested name).
		for _, g := range normGroups {
			if g.matches(sp) {
				if !seen[sp.path] {
					seen[sp.path] = true
					matched = append(matched, sp)
				}
				break
			}
		}
	}

	// Warn about unresolved names.
	var warnings []string
	for _, n := range names {
		if !resolvedNames[n] {
			warnings = append(warnings, n)
		}
	}
	for _, w := range warnings {
		if !jsonOutput {
			ui.Warning("%s not found: %s", kind.SingularNoun(), w)
		}
	}

	if len(matched) == 0 {
		return nil, base, fmt.Errorf("no %s matched the given names/groups", kind.Noun(2))
	}

	// Print the header before scan so user sees context while waiting.
	scanStart := time.Now()
	if !jsonOutput {
		printAuditHeader(mode, scanRoot, threshold, opts.PolicyLine)
	}

	// Phase 1: parallel scan with progress bar.
	var progressBar *ui.ProgressBar
	if !jsonOutput {
		progressBar = ui.StartProgress(fmt.Sprintf("Scanning %s", kind.Noun(2)), len(matched))
	}
	onDone := func() {
		if progressBar != nil {
			progressBar.Increment()
		}
	}
	scanInputs := toInputsForKind(kind, matched)
	scanResults := audit.ParallelScan(scanInputs, projectRoot, onDone, reg, opts.skillsWalk.Follow)
	if progressBar != nil {
		progressBar.Stop()
	}

	// Collect results and their elapsed times together.
	results := make([]*audit.Result, 0, len(matched))
	elapsed := make([]time.Duration, 0, len(matched))
	var failures []audit.ScanFailure
	for i, sp := range matched {
		sr := scanResults[i]
		if sr.Err != nil {
			failures = append(failures, audit.ScanFailure{Name: sp.name, Error: sr.Err.Error()})
			if !jsonOutput {
				ui.Row(ui.MarkFail, sp.name, fmt.Sprintf("scan error: %v", sr.Err), ui.RowWidth(sp.name))
			}
			continue
		}
		sr.Result.Threshold = threshold
		opts.markAccepted(sr.Result)
		sr.Result.IsBlocked = sr.Result.HasSeverityAtOrAbove(threshold)
		sr.Result.InRepo = sp.inRepo
		sr.Result.Kind = kind.SingularNoun()
		if rel, err := filepath.Rel(scanRoot, sr.Result.ScanTarget); err == nil && rel != sr.Result.SkillName {
			sr.Result.SkillName = rel
		}
		results = append(results, sr.Result)
		elapsed = append(elapsed, sr.Elapsed)
	}

	summary := summarizeAuditResults(len(matched), results, threshold)
	summary.Scope = "filtered"
	summary.Mode = mode
	summary.setScanFailures(failures)

	// Cross-skill analysis (after summary so counts are unaffected).
	if xr := audit.CrossSkillAnalysis(results, crossSkillDisabledIDs(projectRoot)); xr != nil {
		results = append(results, xr)
		elapsed = append(elapsed, 0) // synthetic result has no scan time
	}

	applyPolicyToSummary(&summary, opts)
	tuiCtx := &auditTUIContext{
		kind:             kind,
		sourcePath:       sourcePath,
		skillsWalk:       opts.skillsWalk,
		agentsSourcePath: agentsSourcePath,
		projectRoot:      projectRoot,
		threshold:        threshold,
		registry:         reg,
		mode:             mode,
		markAccepted:     opts.markAccepted,
	}
	if err := presentAuditResults(results, elapsed, scanResults, summary, jsonOutput, opts, time.Since(scanStart), tuiCtx); err != nil {
		return results, summary, err
	}

	return results, summary, nil
}

func auditSkillByName(sourcePath, name, mode, projectRoot, threshold, format, policyLine string, kind resourceKindFilter, reg *audit.Registry, skillsWalk sourcewalk.Options, minSeverity string, markAccepted func(*audit.Result)) ([]*audit.Result, auditRunSummary, error) {
	summary := auditRunSummary{
		Scope:     "single",
		Skill:     name,
		Mode:      mode,
		Threshold: threshold,
	}

	skillPath := filepath.Join(sourcePath, name)
	if info, err := os.Stat(skillPath); os.IsNotExist(err) || (kind == kindAgents && err == nil && info.IsDir()) {
		// Short-name fallback: search installed skills/agents by name, path, or flat name.
		var resolved string
		if kind == kindAgents {
			resolved = resolveAgentPath(sourcePath, name)
		} else {
			resolved = resolveSkillPath(sourcePath, name, skillsWalk)
		}
		if resolved == "" {
			return nil, summary, fmt.Errorf("%s not found: %s", kind.SingularNoun(), name)
		}
		skillPath = resolved
	}

	start := time.Now()
	result, err := scanPathTarget(skillPath, projectRoot, reg, skillsWalk.Follow)
	if err != nil {
		return nil, summary, fmt.Errorf("scan error: %w", err)
	}
	elapsed := time.Since(start)
	result.Threshold = threshold
	markAccepted(result)
	result.IsBlocked = result.HasSeverityAtOrAbove(threshold)
	result.Kind = kind.SingularNoun()
	if rel, err := filepath.Rel(sourcePath, result.ScanTarget); err == nil && rel != result.SkillName {
		result.SkillName = rel
	}

	summary = summarizeAuditResults(1, []*audit.Result{result}, threshold)
	summary.Scope = "single"
	summary.Skill = name
	summary.Mode = mode
	if format == formatText {
		printAuditHeader(mode, sourcePath, threshold, policyLine)
		printSkillResult(result, kind, elapsed, minSeverity)
	}

	return []*audit.Result{result}, summary, nil
}

func auditPath(rawPath, mode, projectRoot, threshold, format, policyLine, minSeverity string, reg *audit.Registry, markAccepted func(*audit.Result), follow ...*sourcewalk.Follow) ([]*audit.Result, auditRunSummary, error) {
	absPath, err := filepath.Abs(rawPath)
	if err != nil {
		absPath = rawPath
	}

	summary := auditRunSummary{
		Scope:     "path",
		Path:      absPath,
		Mode:      mode,
		Threshold: threshold,
	}

	start := time.Now()
	result, err := scanPathTarget(absPath, projectRoot, reg, follow...)
	if err != nil {
		return nil, summary, fmt.Errorf("scan error: %w", err)
	}
	elapsed := time.Since(start)
	result.ScanTarget = absPath
	result.Threshold = threshold
	markAccepted(result)
	result.IsBlocked = result.HasSeverityAtOrAbove(threshold)

	summary = summarizeAuditResults(1, []*audit.Result{result}, threshold)
	summary.Scope = "path"
	summary.Path = absPath
	summary.Mode = mode
	if format == formatText {
		printAuditHeader(mode, absPath, threshold, policyLine)
		printSkillResult(result, kindSkills, elapsed, minSeverity)
	}
	return []*audit.Result{result}, summary, nil
}

func logAuditOp(cfgPath string, args []string, summary auditRunSummary, start time.Time, cmdErr error, blocked bool) {
	status := statusFromErr(cmdErr)
	if blocked && cmdErr == nil {
		status = "blocked"
	}

	e := oplog.NewEntry("audit", status, time.Since(start))
	fields := map[string]any{}

	if summary.Scope != "" {
		fields["scope"] = summary.Scope
	}
	if summary.Skill != "" {
		fields["name"] = summary.Skill
	}
	if summary.Path != "" {
		fields["path"] = summary.Path
	}
	if summary.Mode != "" {
		fields["mode"] = summary.Mode
	}
	if summary.Threshold != "" {
		fields["threshold"] = summary.Threshold
	}
	if summary.MaxSeverity != "" {
		fields["max_severity"] = summary.MaxSeverity
	}
	if summary.Scanned > 0 {
		fields["scanned"] = summary.Scanned
		fields["passed"] = summary.Passed
		fields["warning"] = summary.Warning
		fields["failed"] = summary.Failed
		fields["critical"] = summary.Critical
		fields["high"] = summary.High
		fields["medium"] = summary.Medium
		fields["low"] = summary.Low
		fields["info"] = summary.Info
		if summary.Accepted > 0 {
			fields["accepted"] = summary.Accepted
		}
		fields["risk_score"] = summary.RiskScore
		fields["risk_label"] = summary.RiskLabel
		if len(summary.WarnSkills) > 0 {
			fields["warning_skills"] = summary.WarnSkills
		}
		if len(summary.FailSkills) > 0 {
			fields["failed_skills"] = summary.FailSkills
		}
		if len(summary.LowSkills) > 0 {
			fields["low_skills"] = summary.LowSkills
		}
		if len(summary.InfoSkills) > 0 {
			fields["info_skills"] = summary.InfoSkills
		}
	}
	if summary.ScanErrors > 0 {
		fields["scan_errors"] = summary.ScanErrors
	}
	if len(fields) == 0 && len(args) > 0 {
		fields["name"] = args[0]
	}
	if len(fields) > 0 {
		e.Args = fields
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	} else if blocked {
		e.Message = fmt.Sprintf("findings at/above %s detected", summary.Threshold)
	}
	oplog.WriteWithLimit(cfgPath, oplog.AuditFile, e, logMaxEntries()) //nolint:errcheck
}

func summarizeAuditResults(total int, results []*audit.Result, threshold string) auditRunSummary {
	summary := auditRunSummary{
		Scanned:   total,
		Threshold: threshold,
	}

	maxRisk := 0
	maxSeverity := ""
	sumAnalyzability := 0.0
	catCounts := make(map[string]int)
	for _, r := range results {
		c, h, m, l, i, accepted := r.CountOpenBySeverity()
		summary.Critical += c
		summary.High += h
		summary.Medium += m
		summary.Low += l
		summary.Info += i
		summary.Accepted += accepted

		for cat, n := range r.CountByCategory() {
			catCounts[cat] += n
		}

		if l > 0 {
			summary.LowSkills = append(summary.LowSkills, r.SkillName)
		}
		if i > 0 {
			summary.InfoSkills = append(summary.InfoSkills, r.SkillName)
		}

		if len(r.Findings) == 0 {
			summary.Passed++
		} else if r.HasSeverityAtOrAbove(threshold) {
			summary.Failed++
			summary.FailSkills = append(summary.FailSkills, r.SkillName)
		} else {
			summary.Warning++
			summary.WarnSkills = append(summary.WarnSkills, r.SkillName)
		}

		if r.RiskScore > maxRisk {
			maxRisk = r.RiskScore
		}
		if rs := r.MaxSeverity(); rs != "" {
			if maxSeverity == "" || audit.SeverityRank(rs) < audit.SeverityRank(maxSeverity) {
				maxSeverity = rs
			}
		}
		sumAnalyzability += r.Analyzability
		summary.BinaryFiles += r.BinaryFiles
		summary.SkippedFiles += r.SkippedFiles
		summary.OversizedFiles += r.OversizedFiles
	}
	summary.RiskScore = maxRisk
	summary.RiskLabel = audit.RiskLabelFromScoreAndMaxSeverity(maxRisk, maxSeverity)
	summary.MaxSeverity = maxSeverity
	if len(catCounts) > 0 {
		summary.ByCategory = catCounts
	}
	if len(results) > 0 {
		summary.AvgAnalyzability = sumAnalyzability / float64(len(results))
	}
	return summary
}

// recountSummary recalculates finding counts after deduplication.
// It preserves fields not affected by dedupe (Scope, Mode, Path, Skill, ScanFailures, AvgAnalyzability).
func recountSummary(results []*audit.Result, threshold string, prev auditRunSummary) auditRunSummary {
	s := auditRunSummary{
		Scanned:          prev.Scanned,
		Scope:            prev.Scope,
		Skill:            prev.Skill,
		Path:             prev.Path,
		Mode:             prev.Mode,
		Threshold:        threshold,
		AvgAnalyzability: prev.AvgAnalyzability,
		BinaryFiles:      prev.BinaryFiles,
		SkippedFiles:     prev.SkippedFiles,
		OversizedFiles:   prev.OversizedFiles,
		PolicyProfile:    prev.PolicyProfile,
		PolicyDedupe:     prev.PolicyDedupe,
		PolicyAnalyzers:  prev.PolicyAnalyzers,
	}
	maxRisk := 0
	maxSev := ""
	for _, r := range results {
		if r.IsBlocked {
			s.Failed++
			s.FailSkills = append(s.FailSkills, r.SkillName)
		} else if len(r.Findings) > 0 {
			s.Warning++
			s.WarnSkills = append(s.WarnSkills, r.SkillName)
		} else {
			s.Passed++
		}
		c, h, m, l, i, accepted := r.CountOpenBySeverity()
		s.Critical += c
		s.High += h
		s.Medium += m
		s.Low += l
		s.Info += i
		s.Accepted += accepted
		if r.RiskScore > maxRisk {
			maxRisk = r.RiskScore
		}
		ms := r.MaxSeverity()
		if ms != "" && (maxSev == "" || audit.SeverityRank(ms) < audit.SeverityRank(maxSev)) {
			maxSev = ms
		}
	}
	s.RiskScore = maxRisk
	s.MaxSeverity = maxSev
	s.RiskLabel = audit.RiskLabelFromScoreAndMaxSeverity(maxRisk, maxSev)
	s.setScanFailures(prev.ScanFailures)

	catCounts := make(map[string]int)
	for _, r := range results {
		for cat, n := range r.CountByCategory() {
			catCounts[cat] += n
		}
	}
	if len(catCounts) > 0 {
		s.ByCategory = catCounts
	}
	return s
}

func initAuditRules(path string) error {
	if err := audit.InitRulesFile(path); err != nil {
		return err
	}
	ui.Row(ui.MarkOK, "Created", utils.FoldHomePath(path), ui.RowWidth("Created"))
	return nil
}
