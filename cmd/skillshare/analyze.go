package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/listing"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/usage"
)

type analyzeOptions struct {
	targetName string
	verbose    bool
	json       bool
	noTUI      bool
	filter     string
	failOn     ssync.LintSeverity // exit 1 on lint issues at or above it; empty means never
}

type analyzeSkillEntry struct {
	Name              string            `json:"name"`
	DescriptionChars  int               `json:"description_chars"`
	DescriptionTokens int               `json:"description_tokens"`
	BodyChars         int               `json:"body_chars"`
	BodyTokens        int               `json:"body_tokens"`
	LintIssues        []ssync.LintIssue `json:"lint_issues,omitempty"`
	Local             bool              `json:"local,omitempty"`    // lives in the target folder, not the source
	Disabled          bool              `json:"disabled,omitempty"` // .skillignore'd but still exposed by a symlink-mode target
	Usage             *usage.SkillUsage `json:"usage,omitempty"`    // set when the target's agent has usage data

	// TUI-only fields (unexported, excluded from JSON)
	relPath     string
	path        string // the skill's folder, in the source or a target
	folder      string // the name of its folder in the target
	isTracked   bool
	targetNames []string
	description string
	displayName string // see ssync.SkillLabel; empty means Name
	manualOnly  bool   // disable-model-invocation: true, which some Agents leave out of the listing
}

// label is the name text output shows; Name stays the identity in JSON.
func (s analyzeSkillEntry) label() string {
	if s.displayName != "" {
		return s.displayName
	}
	return s.Name
}

type analyzeCharTokens struct {
	Chars           int `json:"chars"`
	EstimatedTokens int `json:"estimated_tokens"`
}

type analyzeTargetEntry struct {
	Name         string              `json:"name"`
	SkillCount   int                 `json:"skill_count"`
	AlwaysLoaded analyzeCharTokens   `json:"always_loaded"`
	OnDemandMax  analyzeCharTokens   `json:"on_demand_max"`
	Skills       []analyzeSkillEntry `json:"skills"`
	Usage        *usage.TargetUsage  `json:"usage,omitempty"` // nil when the agent keeps no usage data
}

type analyzeOutput struct {
	Targets []analyzeTargetEntry `json:"targets"`
	// SkillListing names the targets whose listing is over their Agent's own limit.
	SkillListing []listing.Warning `json:"skill_listing,omitempty"`
	// MCP is per MCP target, a list separate from the skill targets above.
	MCP *mcpToolCostsJSON `json:"mcp,omitempty"`
}

type analyzeLoadResult struct {
	targets []analyzeTargetEntry
	listing []listing.Warning // targets over their Agent's listing limit
	err     error
}

type analyzeFilteredOutput struct {
	Filter          string               `json:"filter"`
	MatchedCount    int                  `json:"matched_count"`
	TotalCount      int                  `json:"total_count"`
	FilteredSummary analyzeFilterSummary `json:"filtered_summary"`
	Skills          []analyzeSkillEntry  `json:"skills"`
	// Usage sums up the matched skills, when the target's agent has usage data.
	Usage *usage.TargetUsage `json:"usage,omitempty"`
}

type analyzeFilterSummary struct {
	AlwaysLoaded analyzeFilterTokens `json:"always_loaded"`
	OnDemand     analyzeFilterTokens `json:"on_demand"`
	Total        analyzeFilterTokens `json:"total"`
}

type analyzeFilterTokens struct {
	Chars  int `json:"chars"`
	Tokens int `json:"tokens"`
}

func skillMatchesFilter(e analyzeSkillEntry, lowerFilter string) bool {
	return strings.Contains(strings.ToLower(e.Name), lowerFilter) ||
		strings.Contains(strings.ToLower(e.relPath), lowerFilter)
}

func filterAnalyzeSkills(skills []analyzeSkillEntry, filter string, loaded map[string]bool) (matched []analyzeSkillEntry, summary analyzeFilterSummary) {
	lower := strings.ToLower(filter)
	for _, s := range skills {
		if skillMatchesFilter(s, lower) {
			matched = append(matched, s)
			if loaded != nil && !s.Local && !loaded[s.Name] {
				continue
			}
			summary.AlwaysLoaded.Chars += s.DescriptionChars
			summary.AlwaysLoaded.Tokens += s.DescriptionTokens
			summary.OnDemand.Chars += s.BodyChars
			summary.OnDemand.Tokens += s.BodyTokens
		}
	}
	summary.Total.Chars = summary.AlwaysLoaded.Chars + summary.OnDemand.Chars
	summary.Total.Tokens = summary.AlwaysLoaded.Tokens + summary.OnDemand.Tokens
	return
}

func parseAnalyzeArgs(args []string) (*analyzeOptions, bool, error) {
	opts := &analyzeOptions{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--verbose" || arg == "-v":
			opts.verbose = true
		case arg == "--json":
			opts.json = true
		case arg == "--no-tui":
			opts.noTUI = true
		case arg == "--filter":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--filter requires a value")
			}
			i++
			opts.filter = args[i]
		case strings.HasPrefix(arg, "--filter="):
			opts.filter = strings.TrimPrefix(arg, "--filter=")
			if opts.filter == "" {
				return nil, false, fmt.Errorf("--filter requires a non-empty value")
			}
		case arg == "--fail-on":
			if i+1 >= len(args) {
				return nil, false, fmt.Errorf("--fail-on requires a value")
			}
			i++
			if err := setAnalyzeFailOn(opts, args[i]); err != nil {
				return nil, false, err
			}
		case strings.HasPrefix(arg, "--fail-on="):
			if err := setAnalyzeFailOn(opts, strings.TrimPrefix(arg, "--fail-on=")); err != nil {
				return nil, false, err
			}
		case arg == "--help" || arg == "-h":
			return nil, true, nil
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			if opts.targetName != "" {
				return nil, false, fmt.Errorf("unexpected argument: %s (only one target name allowed)", arg)
			}
			opts.targetName = arg
		}
	}
	if opts.targetName != "" {
		opts.verbose = true
	}
	if opts.failOn != "" {
		opts.noTUI = true // a gate reports and exits
	}
	return opts, false, nil
}

func setAnalyzeFailOn(opts *analyzeOptions, raw string) error {
	switch severity := ssync.LintSeverity(raw); severity {
	case ssync.LintError, ssync.LintWarning:
		opts.failOn = severity
		return nil
	}
	return fmt.Errorf("--fail-on must be error or warning")
}

// lintFailure is one skill that fails the --fail-on gate.
type lintFailure struct {
	name   string
	issues []ssync.LintIssue
}

// lintFailures lists the skills --fail-on rejects. It checks every skill in
// the source, so a skill that reaches no target still counts; with a target
// named it checks that target's skills. --filter narrows both.
func lintFailures(discovered []ssync.DiscoveredSkill, entries []analyzeTargetEntry, opts *analyzeOptions) []lintFailure {
	if opts.failOn == "" {
		return nil
	}
	lower := strings.ToLower(opts.filter)
	var failures []lintFailure
	add := func(name string, issues []ssync.LintIssue) {
		var failing []ssync.LintIssue
		for _, issue := range issues {
			if ssync.LintSeverityAtLeast(issue.Severity, opts.failOn) {
				failing = append(failing, issue)
			}
		}
		if len(failing) > 0 {
			failures = append(failures, lintFailure{name: name, issues: failing})
		}
	}
	if opts.targetName != "" {
		for _, entry := range entries {
			for _, s := range entry.Skills {
				if skillMatchesFilter(s, lower) {
					add(s.label(), s.LintIssues)
				}
			}
		}
	} else {
		for _, s := range discovered {
			if !s.Disabled && skillMatchesFilter(newAnalyzeSkillEntry(s), lower) {
				add(s.RelPath, s.LintIssues)
			}
		}
	}
	slices.SortFunc(failures, func(a, b lintFailure) int { return cmp.Compare(a.name, b.name) })
	return failures
}

// lintGateError is the error --fail-on exits with, or nil when the gate passes.
func lintGateError(failures []lintFailure, opts *analyzeOptions) error {
	if len(failures) == 0 {
		return nil
	}
	level := "errors"
	if opts.failOn == ssync.LintWarning {
		level = "warnings or errors"
	}
	verb := "have"
	if len(failures) == 1 {
		verb = "has"
	}
	return fmt.Errorf("%s %s lint %s (--fail-on %s)", plural(len(failures), "skill"), verb, level, opts.failOn)
}

// reportLintFailures prints the issues behind a failed gate and returns its error.
func reportLintFailures(failures []lintFailure, opts *analyzeOptions) error {
	err := lintGateError(failures, opts)
	if err == nil {
		return nil
	}
	ui.Section("Lint issues")
	labels := make([]string, len(failures))
	for i, f := range failures {
		labels[i] = f.name
	}
	width := ui.RowWidth(labels...)
	for _, f := range failures {
		for i, issue := range f.issues {
			mark, label := ui.MarkWarn, ""
			if issue.Severity == ssync.LintError {
				mark = ui.MarkFail
			}
			if i == 0 {
				label = f.name
			}
			ui.Row(mark, label, issue.Message, width)
		}
	}
	return err
}

func cmdAnalyze(args []string) error {
	mode, rest, err := parseModeArgs(args, "--filter", "--fail-on")
	if err != nil {
		return err
	}
	opts, showHelp, err := parseAnalyzeArgs(rest)
	if err != nil {
		return err
	}
	if showHelp {
		printAnalyzeHelp()
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)
	if mode == modeProject {
		return cmdAnalyzeProject(cwd, opts)
	}
	return runAnalyze(opts)
}

func printAnalyzeHelp() {
	printHelp("skillshare analyze [target] [options]", "Analyze context window usage for each target's skills.\n\nShows two layers of context cost:\n  - Always loaded: frontmatter name + description (loaded every request)\n  - On-demand: skill body (loaded only when triggered)",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"target", "Show details for a single target (optional)"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"-v, --verbose", "Show top 10 largest descriptions per target"},
			{"-p, --project", "Analyze project-level skills (.skillshare/)"},
			{"-g, --global", "Analyze global skills (~/.config/skillshare)"},
			{"--json", "Output results as JSON"},
			{"--filter <text>", "Filter skills by name/path (case-insensitive substring)"},
			{"--fail-on <severity>", "Exit 1 when a skill has lint issues at or above error or warning"},
			{"--no-tui", "Disable interactive TUI"},
		}},
		helpExamples(
			helpRow{"skillshare analyze", "Summary table for all targets"},
			helpRow{"skillshare analyze --verbose", "Top 10 descriptions per target"},
			helpRow{"skillshare analyze claude", "Details for claude target"},
			helpRow{"skillshare analyze --json", "JSON output"},
			helpRow{"skillshare analyze --filter api", "Show only skills matching \"api\""},
			helpRow{"skillshare analyze --fail-on error", "Fail a CI check on lint errors"},
			helpRow{"skillshare analyze -p", "Project mode"},
		),
	)
}

// runAnalyze runs the analyze command in global mode.
func runAnalyze(opts *analyzeOptions) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if opts.targetName == "" && !opts.json && shouldLaunchTUI(opts.noTUI, cfg) {
		loadFn := func() analyzeLoadResult {
			discovered, err := ssync.DiscoverSourceSkillsForAnalyze(cfg.EffectiveSkillsSource(), ssync.EffectiveFileIgnorePatterns(cfg.Ignore), cfg.SkillsWalk())
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			entries, err := buildAnalyzeEntries(discovered, cfg.Targets, cfg.Mode, cfg.EffectiveSkillsSource(), "")
			if err != nil {
				return analyzeLoadResult{err: err}
			}
			attachUsage(entries, cfg.Targets, "", false)
			return analyzeLoadResult{targets: entries, listing: checkListing(entries, cfg.Targets, false, nil)}
		}
		return runAnalyzeTUI(loadFn, "global", opts.filter)
	}
	return runAnalyzeCore(cfg.EffectiveSkillsSource(), "", cfg.SkillsWalk(), ssync.EffectiveFileIgnorePatterns(cfg.Ignore), cfg.Targets, cfg.Mode, cfg.ContextBudget, "-g", opts)
}

// runAnalyzeCore reports the skill targets and, for a whole-source run, the MCP targets of
// the config mcpScope ("-g" or "-p") selects.
func runAnalyzeCore(sourcePath, projectRoot string, walk sourcewalk.Options, ignorePatterns []string, targets map[string]config.TargetConfig, defaultMode string, budget config.ContextBudgetConfig, mcpScope string, opts *analyzeOptions) error {
	var sp *ui.Spinner
	if !opts.json {
		sp = ui.StartSpinner("Analyzing skills...")
	}

	discovered, err := ssync.DiscoverSourceSkillsForAnalyze(sourcePath, ignorePatterns, walk)
	if err != nil {
		if sp != nil {
			sp.Fail("Analysis failed")
		}
		if opts.json {
			return writeJSONError(err)
		}
		return err
	}

	// A whole-source run also reports the MCP targets, which need no skill.
	wantMCP := opts.targetName == "" && opts.filter == ""
	mcpJSON := func() *mcpToolCostsJSON {
		if costs, err := loadMCPToolCosts(mcpScope); err == nil && costs != nil {
			return &mcpToolCostsJSON{Budget: budget.MCPToolThreshold(), Groups: costs.Groups}
		}
		return nil
	}
	// A target folder can hold skills of its own, so an empty source does not
	// mean there is nothing to report or lint.
	entries, err := buildAnalyzeEntries(discovered, targets, defaultMode, sourcePath, opts.targetName)
	if sp != nil {
		sp.Stop()
	}
	if err != nil {
		if opts.json {
			return writeJSONError(err)
		}
		return err
	}
	if len(discovered) == 0 && len(entries) == 0 && !(opts.json && opts.filter != "") {
		if opts.json {
			out := &analyzeOutput{}
			if wantMCP {
				out.MCP = mcpJSON()
			}
			return writeJSON(out)
		}
		ui.Done(ui.MarkNone, "No skills to analyze", 0)
		if wantMCP {
			printAnalyzeMCP(mcpScope, budget.MCPToolThreshold())
		}
		return nil
	}
	// A named target is counted with the targets that read the same logs, so it can
	// name those that counted the same loads. One whose skills cannot be listed, or
	// that has none, counts nothing.
	counted := entries
	if opts.targetName != "" {
		for _, other := range usage.SharingLogs(opts.targetName, targets, projectRoot) {
			if other == opts.targetName {
				continue
			}
			if more, err := buildAnalyzeEntries(discovered, targets, defaultMode, sourcePath, other); err == nil {
				counted = append(counted, more...)
			}
		}
	}
	attachUsage(counted, targets, projectRoot, false)
	entries = counted[:len(entries)]
	failures := lintFailures(discovered, entries, opts)

	if opts.json {
		gateErr := lintGateError(failures, opts)
		if opts.filter != "" {
			skills, loaded := analyzedSkills(discovered, entries, opts.targetName)
			matched, summary := filterAnalyzeSkills(skills, opts.filter, loaded)
			entry := analyzeTargetEntry{Skills: matched}
			if len(entries) == 1 {
				entry.Usage = entries[0].Usage
			}
			summarizeUsage(&entry)
			return writeJSONResult(&analyzeFilteredOutput{
				Usage:           entry.Usage,
				Filter:          opts.filter,
				MatchedCount:    len(matched),
				TotalCount:      len(skills),
				FilteredSummary: summary,
				Skills:          matched,
			}, gateErr)
		}
		out := &analyzeOutput{Targets: entries, SkillListing: checkListing(entries, targets, projectRoot != "", nil)}
		if wantMCP {
			out.MCP = mcpJSON()
		}
		return writeJSONResult(out, gateErr)
	}

	if opts.filter != "" {
		for i, entry := range entries {
			matched, summary := filterAnalyzeSkills(entry.Skills, opts.filter, nil)
			entries[i].Skills = matched
			entries[i].SkillCount = len(matched)
			entries[i].AlwaysLoaded = analyzeCharTokens{Chars: summary.AlwaysLoaded.Chars, EstimatedTokens: summary.AlwaysLoaded.Tokens}
			entries[i].OnDemandMax = analyzeCharTokens{Chars: summary.OnDemand.Chars, EstimatedTokens: summary.OnDemand.Tokens}
			summarizeUsage(&entries[i])
		}
	}

	if len(entries) == 0 {
		if len(targets) == 0 {
			ui.Done(ui.MarkNone, "No targets configured", 0)
			ui.Next("skillshare target add <name> <path>", "add one")
		} else {
			ui.Done(ui.MarkNone, "No skills reach any target", 0)
		}
		if wantMCP {
			printAnalyzeMCP(mcpScope, budget.MCPToolThreshold())
		}
		return reportLintFailures(failures, opts)
	}
	printAnalyze(entries, opts.verbose)

	if violations := checkBudget(entries, budget); len(violations) > 0 {
		fmt.Println()
		printBudgetWarning(violations, false)
	}
	if opts.filter == "" {
		if listingWarnings := checkListing(entries, targets, projectRoot != "", nil); len(listingWarnings) > 0 {
			fmt.Println()
			printListingWarning(listingWarnings)
		}
	}

	if wantMCP {
		printAnalyzeMCP(mcpScope, budget.MCPToolThreshold())
	}
	return reportLintFailures(failures, opts)
}

// printAnalyzeMCP lists the MCP targets' tool definitions after the skill targets.
func printAnalyzeMCP(scope string, budget int) {
	costs, err := loadMCPToolCosts(scope)
	if err != nil {
		fmt.Println()
		ui.Note("MCP tool definitions were not counted: " + err.Error())
		return
	}
	if costs == nil {
		return
	}
	fmt.Println()
	if !printMCPToolCosts(costs, budget) {
		ui.Note("MCP tool definitions have not been counted yet; run skillshare mcp check --live")
	}
}

func newAnalyzeSkillEntry(s ssync.DiscoveredSkill) analyzeSkillEntry {
	return analyzeSkillEntry{
		Name:              s.FlatName,
		DescriptionChars:  s.DescChars,
		DescriptionTokens: s.DescTokens,
		BodyChars:         s.BodyChars,
		BodyTokens:        s.BodyTokens,
		LintIssues:        s.LintIssues,
		Local:             s.Local,
		Disabled:          s.Disabled,
		relPath:           s.RelPath,
		path:              s.SourcePath,
		isTracked:         s.IsInRepo,
		targetNames:       s.Targets,
		description:       s.Description,
		manualOnly:        s.ManualOnly,
	}
}

// Include skills shown by any target and enabled source skills checked by the gate.
func analyzedSkills(discovered []ssync.DiscoveredSkill, entries []analyzeTargetEntry, targetName string) ([]analyzeSkillEntry, map[string]bool) {
	if targetName != "" {
		return entries[0].Skills, nil
	}
	seen := make(map[string]bool)
	for _, s := range discovered {
		seen[s.SourcePath] = false
	}
	loaded := make(map[string]bool)
	var skills []analyzeSkillEntry
	add := func(skill analyzeSkillEntry) {
		if seen[skill.path] {
			return
		}
		seen[skill.path] = true
		if len(entries) > 1 {
			skill.Usage = nil
		}
		skills = append(skills, skill)
	}
	for _, entry := range entries {
		for _, skill := range entry.Skills {
			if !skill.Local {
				loaded[skill.Name] = true
				// A leftover managed copy loads the skill but has its own path.
				if _, source := seen[skill.path]; !source {
					continue
				}
			}
			add(skill)
		}
	}
	for _, s := range discovered {
		if !s.Disabled {
			add(newAnalyzeSkillEntry(s))
		}
	}
	slices.SortFunc(skills, func(a, b analyzeSkillEntry) int {
		return cmp.Or(cmp.Compare(b.DescriptionChars, a.DescriptionChars), cmp.Compare(a.Name, b.Name))
	})
	return skills, loaded
}

func buildAnalyzeEntries(
	discovered []ssync.DiscoveredSkill,
	targets map[string]config.TargetConfig,
	defaultMode string,
	sourcePath string,
	filterTarget string,
) ([]analyzeTargetEntry, error) {
	var entries []analyzeTargetEntry

	for name, target := range targets {
		if filterTarget != "" && name != filterTarget {
			continue
		}

		filtered, err := ssync.TargetSkills(name, target, getTargetMode("", defaultMode), sourcePath, discovered)
		if err != nil {
			return nil, fmt.Errorf("target %s: %w", name, err)
		}

		if len(filtered) == 0 {
			continue
		}

		entryNames := ssync.TargetEntryNames(name, target, discovered)
		skills := make([]analyzeSkillEntry, 0, len(filtered))
		var totalDescChars, totalBodyChars, totalDescTokens, totalBodyTokens int
		for _, s := range filtered {
			totalDescChars += s.DescChars
			totalBodyChars += s.BodyChars
			totalDescTokens += s.DescTokens
			totalBodyTokens += s.BodyTokens
			skill := newAnalyzeSkillEntry(s)
			skill.folder = ssync.TargetEntryName(entryNames, s)
			skill.displayName = ssync.SkillLabel(name, target, s)
			skills = append(skills, skill)
		}

		slices.SortFunc(skills, func(a, b analyzeSkillEntry) int {
			return cmp.Compare(b.DescriptionChars, a.DescriptionChars)
		})

		entries = append(entries, analyzeTargetEntry{
			Name:       name,
			SkillCount: len(skills),
			AlwaysLoaded: analyzeCharTokens{
				Chars:           totalDescChars,
				EstimatedTokens: totalDescTokens,
			},
			OnDemandMax: analyzeCharTokens{
				Chars:           totalBodyChars,
				EstimatedTokens: totalBodyTokens,
			},
			Skills: skills,
		})
	}

	if filterTarget != "" && len(entries) == 0 {
		return nil, fmt.Errorf("target %q not configured", filterTarget)
	}

	slices.SortFunc(entries, func(a, b analyzeTargetEntry) int {
		return cmp.Compare(b.AlwaysLoaded.Chars, a.AlwaysLoaded.Chars)
	})

	return entries, nil
}

func formatTokensStr(tokens int) string { return "~" + formatTokenComma(tokens) }

const analyzeTopN = 10
const analyzeNameMaxLen = 30

func truncateName(name string, maxLen int) string {
	runes := []rune(name)
	if len(runes) <= maxLen {
		return name
	}
	return string(runes[:maxLen-1]) + "…"
}

func allTargetsIdentical(entries []analyzeTargetEntry) bool {
	if len(entries) <= 1 {
		return false
	}
	first := entries[0]
	for _, e := range entries[1:] {
		if e.SkillCount != first.SkillCount ||
			e.AlwaysLoaded.Chars != first.AlwaysLoaded.Chars ||
			e.OnDemandMax.Chars != first.OnDemandMax.Chars ||
			usageKey(e) != usageKey(first) {
			return false
		}
	}
	return true
}

// printAnalyzeSection prints one target, or several with identical
// numbers, as a section: token rows and, when showTopN is set, the
// largest descriptions.
func printAnalyzeSection(names []string, e analyzeTargetEntry, showTopN, first bool) {
	if !first {
		fmt.Println()
	}
	title := ui.Bold + strings.Join(names, ", ") + ui.Reset + ui.DimText(" · "+plural(e.SkillCount, "skill"))
	if ui.ModeLabel == "project" {
		title += ui.DimText(" · project")
	}
	fmt.Println(title)
	unused, unusedLabel := unusedLine(e.Usage), ""
	if unused != "" {
		unusedLabel = fmt.Sprintf("Not used in %d days", e.Usage.Days)
	}
	sharedLabel := ""
	if e.Usage != nil && len(e.Usage.Shared) > 0 {
		sharedLabel = "Also counted for"
	}
	width := ui.RowWidth("Always loaded", "On-demand max", unusedLabel, sharedLabel)
	ui.Row(ui.MarkNone, "Always loaded", formatTokensStr(e.AlwaysLoaded.EstimatedTokens)+" tokens", width)
	ui.Row(ui.MarkNone, "On-demand max", formatTokensStr(e.OnDemandMax.EstimatedTokens)+" tokens", width)
	if unused != "" {
		ui.Row(ui.MarkNone, unusedLabel, unused, width)
	}
	if sharedLabel != "" {
		ui.Row(ui.MarkNone, sharedLabel, strings.Join(e.Usage.Shared, ", "), width)
	}
	if !showTopN || len(e.Skills) == 0 {
		return
	}
	limit := min(analyzeTopN, len(e.Skills))
	labels := make([]string, limit)
	for i, s := range e.Skills[:limit] {
		labels[i] = "  " + truncateName(s.label(), analyzeNameMaxLen)
	}
	fmt.Println()
	fmt.Println("  " + ui.DimText("Largest descriptions"))
	nameWidth := ui.RowWidth(labels...)
	for i, s := range e.Skills[:limit] {
		ui.Row(ui.MarkNone, labels[i], formatTokensStr(s.DescriptionTokens)+" tokens"+usageSuffix(s.Usage), nameWidth)
	}
	if remaining := len(e.Skills) - limit; remaining > 0 {
		ui.Note("  … " + plural(remaining, "more skill"))
	}
}

// printAnalyze prints every target, folding targets with identical numbers
// into one section.
func printAnalyze(entries []analyzeTargetEntry, verbose bool) {
	if allTargetsIdentical(entries) {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name
		}
		printAnalyzeSection(names, entries[0], verbose, true)
	} else {
		for i, e := range entries {
			printAnalyzeSection([]string{e.Name}, e, verbose, i == 0)
		}
	}
	if !verbose {
		fmt.Println()
		ui.Note(fmt.Sprintf("Add -v for the %d largest descriptions", analyzeTopN))
	}
}
