package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/ui"
)

type auditRulesOptions struct {
	Pattern  string
	Severity string
	Disabled bool
	Format   string
	NoTUI    bool
}

func cmdAuditRules(mode runMode, args []string) error {
	if wantsHelp(args) {
		printAuditRulesHelp()
		return nil
	}
	if len(args) > 0 {
		switch args[0] {
		case "disable":
			return cmdAuditRulesDisable(mode, args[1:])
		case "enable":
			return cmdAuditRulesEnable(mode, args[1:])
		case "severity":
			return cmdAuditRulesSeverity(mode, args[1:])
		case "reset":
			if len(args) > 1 {
				return unknownArg(args[1])
			}
			return cmdAuditRulesReset(mode)
		case "init":
			if len(args) > 1 {
				return unknownArg(args[1])
			}
			return cmdAuditRulesInit(mode)
		case "builtin":
			return cmdAuditRulesBuiltin(mode, args[1:])
		}
	}
	return cmdAuditRulesList(mode, args)
}

func cmdAuditRulesList(mode runMode, args []string) error {
	opts, err := parseAuditRulesListArgs(args)
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	var rules []audit.CompiledRule
	if mode == modeProject {
		rules, err = audit.ListRulesWithProject(cwd)
	} else {
		rules, err = audit.ListRules()
	}
	if err != nil {
		return fmt.Errorf("list rules: %w", err)
	}

	rules = filterCompiledRules(rules, opts)

	if opts.Format == "json" {
		builtin, err := audit.BuiltinRulesFor(auditProjectRoot(mode, cwd))
		if err != nil {
			return err
		}
		patterns := audit.PatternSummary(rules)
		out, _ := json.MarshalIndent(struct {
			Rules    []audit.CompiledRule    `json:"rules"`
			Patterns []audit.PatternGroup    `json:"patterns"`
			Builtin  audit.BuiltinRulesState `json:"builtin"`
		}{rules, patterns, builtin}, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	if shouldLaunchTUI(opts.NoTUI, nil) && len(rules) > 0 {
		return runAuditRulesTUI(rules, mode)
	}

	return printAuditRulesTable(rules)
}

func filterCompiledRules(rules []audit.CompiledRule, opts auditRulesOptions) []audit.CompiledRule {
	var filtered []audit.CompiledRule
	for _, r := range rules {
		if opts.Pattern != "" && r.Pattern != opts.Pattern {
			continue
		}
		if opts.Severity != "" && audit.SeverityRank(r.Severity) > audit.SeverityRank(strings.ToUpper(opts.Severity)) {
			continue
		}
		if opts.Disabled && r.Enabled {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered
}

func printAuditRulesTable(rules []audit.CompiledRule) error {
	if len(rules) == 0 {
		ui.Done(ui.MarkNone, "No rules match the filter", 0)
		return nil
	}

	ids := make([]string, len(rules))
	for i, r := range rules {
		ids[i] = r.ID
	}
	width := ui.RowWidth(ids...)
	disabledCount := 0
	builtinOff := false
	for _, r := range rules {
		builtinOff = builtinOff || r.BuiltinOff
		pad := strings.Repeat(" ", max(0, len("CRITICAL")-len(r.Severity)))
		value := formatSeverity(r.Severity) + pad + "  " + ui.DimText(r.Pattern)
		if !r.Enabled {
			disabledCount++
			value = ui.DimText(r.Severity + pad + "  " + r.Pattern + " · disabled")
		}
		if len(r.Files) > 0 {
			value += "  " + ui.DimText(strings.Join(r.Files, ", "))
		}
		if note := audit.RuleContextNote(r.SeverityContext); note != "" {
			value += "  " + ui.DimText(note)
		}
		ui.Row(ui.MarkNone, r.ID, value, width)
	}
	text := plural(len(rules), "rule")
	if disabledCount > 0 {
		text += fmt.Sprintf(", %d disabled", disabledCount)
	}
	fmt.Println()
	ui.Done(ui.MarkNone, text, 0)
	if builtinOff {
		ui.Note(builtinOffHint)
	}
	return nil
}

func parseAuditRulesListArgs(args []string) (auditRulesOptions, error) {
	var opts auditRulesOptions
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pattern":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--pattern requires a value")
			}
			i++
			opts.Pattern = args[i]
		case "--severity":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--severity requires a value")
			}
			i++
			opts.Severity = args[i]
		case "--disabled":
			opts.Disabled = true
		case "--format":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--format requires a value")
			}
			i++
			opts.Format = args[i]
		case "--no-tui":
			opts.NoTUI = true
		case "--help", "-h":
			printAuditRulesHelp()
			return opts, nil
		}
	}
	return opts, nil
}

func cmdAuditRulesDisable(mode runMode, args []string) error {
	return cmdAuditRulesToggle(mode, args, false)
}

func cmdAuditRulesEnable(mode runMode, args []string) error {
	return cmdAuditRulesToggle(mode, args, true)
}

func cmdAuditRulesToggle(mode runMode, args []string, enabled bool) error {
	start := time.Now()
	cwd, _ := os.Getwd()
	rulesPath := auditRulesPathForMode(mode, cwd)

	verb := "Enabled"
	action := "enable"
	if !enabled {
		verb = "Disabled"
		action = "disable"
	}

	var pattern string
	var ids []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pattern":
			if i+1 >= len(args) {
				return fmt.Errorf("--pattern requires a value")
			}
			i++
			pattern = args[i]
		default:
			if strings.HasPrefix(args[i], "-") {
				return unknownArg(args[i])
			}
			ids = append(ids, args[i])
		}
	}

	rules, err := auditRulesForMode(mode, cwd)
	if err != nil {
		return err
	}
	if pattern != "" {
		if err := audit.CheckRulePattern(rules, pattern); err != nil && !(enabled && audit.HasPatternEntry(rulesPath, pattern)) {
			return err
		}
		err = audit.TogglePattern(rulesPath, pattern, enabled)
		writeAuditRulesLog(mode, cwd, start, map[string]any{
			"action":  action,
			"pattern": pattern,
			"scope":   auditRulesScopeLabel(mode),
		}, err)
		if err != nil {
			return err
		}
		ui.Row(ui.MarkOK, verb, "all rules in "+pattern, ui.RowWidth(verb))
		noteBuiltinOff(mode, cwd, enabled)
		return nil
	}

	if len(ids) == 0 {
		return fmt.Errorf("specify a rule ID or --pattern <name>")
	}
	if err := audit.CheckRuleIDs(rules, ids, enabled); err != nil {
		return err
	}
	err = audit.ToggleRules(rulesPath, ids, enabled)
	writeAuditRulesLog(mode, cwd, start, map[string]any{
		"action": action,
		"ids":    ids,
		"scope":  auditRulesScopeLabel(mode),
	}, err)
	if err != nil {
		return err
	}
	for _, id := range ids {
		ui.Row(ui.MarkOK, verb, id, ui.RowWidth(verb))
	}
	noteBuiltinOff(mode, cwd, enabled)
	return nil
}

// noteBuiltinOff tells that an enable is saved, but built-in rules stay off
// until the built-in rules are turned back on.
func noteBuiltinOff(mode runMode, cwd string, enabled bool) {
	if !enabled {
		return
	}
	if state, err := audit.BuiltinRulesFor(auditProjectRoot(mode, cwd)); err == nil && !state.Enabled {
		ui.Note(builtinOffHint)
	}
}

func cmdAuditRulesSeverity(mode runMode, args []string) error {
	start := time.Now()
	cwd, _ := os.Getwd()
	rulesPath := auditRulesPathForMode(mode, cwd)

	var pattern string
	var ids []string
	var severity string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pattern":
			if i+1 >= len(args) {
				return fmt.Errorf("--pattern requires a value")
			}
			i++
			pattern = args[i]
		default:
			if strings.HasPrefix(args[i], "-") {
				return unknownArg(args[i])
			}
			// Last positional arg is the severity level
			ids = append(ids, args[i])
		}
	}

	rules, err := auditRulesForMode(mode, cwd)
	if err != nil {
		return err
	}
	// The last positional arg is the severity level
	if pattern != "" {
		if len(ids) < 1 {
			return fmt.Errorf("usage: audit rules severity --pattern <name> <level>")
		}
		severity = ids[len(ids)-1]
		if err := audit.CheckRulePattern(rules, pattern); err != nil {
			return err
		}
		err = audit.SetPatternSeverity(rulesPath, pattern, severity)
		writeAuditRulesLog(mode, cwd, start, map[string]any{
			"action":   "severity",
			"pattern":  pattern,
			"severity": severity,
			"scope":    auditRulesScopeLabel(mode),
		}, err)
		if err != nil {
			return err
		}
		ui.Row(ui.MarkOK, "Severity", "all rules in "+pattern+" → "+formatSeverity(severity), ui.RowWidth("Severity"))
		return nil
	}

	if len(ids) < 2 {
		return fmt.Errorf("usage: audit rules severity <id> <level>")
	}
	severity = ids[len(ids)-1]
	ruleIDs := ids[:len(ids)-1]
	if err := audit.CheckRuleSeverityIDs(rules, ruleIDs); err != nil {
		return err
	}
	err = audit.SetSeverityBatch(rulesPath, ruleIDs, severity)
	writeAuditRulesLog(mode, cwd, start, map[string]any{
		"action":   "severity",
		"ids":      ruleIDs,
		"severity": severity,
		"scope":    auditRulesScopeLabel(mode),
	}, err)
	if err != nil {
		return err
	}
	for _, id := range ruleIDs {
		ui.Row(ui.MarkOK, "Severity", id+" → "+formatSeverity(severity), ui.RowWidth("Severity"))
	}
	return nil
}

// auditRulesForMode lists the rules that apply in the mode, disabled ones included.
func auditRulesForMode(mode runMode, cwd string) ([]audit.CompiledRule, error) {
	if mode == modeProject {
		return audit.ListRulesWithProject(cwd)
	}
	return audit.ListRules()
}

func cmdAuditRulesReset(mode runMode) error {
	start := time.Now()
	cwd, _ := os.Getwd()
	rulesPath := auditRulesPathForMode(mode, cwd)

	err := audit.ResetRules(rulesPath)
	writeAuditRulesLog(mode, cwd, start, map[string]any{
		"action": "reset",
		"scope":  auditRulesScopeLabel(mode),
	}, err)
	if err != nil {
		return err
	}
	audit.ResetGlobalCache()
	ui.Done(ui.MarkOK, "Reset audit rules to the defaults", 0)
	return nil
}

func cmdAuditRulesInit(mode runMode) error {
	start := time.Now()
	cwd, _ := os.Getwd()
	path := auditRulesPathForMode(mode, cwd)
	err := initAuditRules(path)
	writeAuditRulesLog(mode, cwd, start, map[string]any{
		"action": "init",
		"scope":  auditRulesScopeLabel(mode),
	}, err)
	return err
}

func auditRulesScopeLabel(mode runMode) string {
	if mode == modeProject {
		return "project"
	}
	return "global"
}

func writeAuditRulesLog(mode runMode, cwd string, start time.Time, args map[string]any, err error) {
	cfgPath := config.ConfigPath()
	if mode == modeProject {
		cfgPath = config.ProjectConfigPath(cwd)
	}
	e := oplog.NewEntry("audit-rules", statusFromErr(err), time.Since(start))
	e.Args = args
	if err != nil {
		e.Message = err.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func auditRulesPathForMode(mode runMode, cwd string) string {
	if mode == modeProject {
		return audit.ProjectAuditRulesPath(cwd)
	}
	return audit.GlobalAuditRulesPath()
}

func printAuditRulesHelp() {
	printHelp("skillshare audit rules [action] [options]", "Browse, enable, disable, and configure audit rules.",
		helpGroup{title: "Actions", rows: []helpRow{
			{"(none)", "List all rules (default, opens TUI if available)"},
			{"disable <id>", "Disable a single rule by ID"},
			{"disable --pattern <p>", "Disable all rules in a pattern group"},
			{"enable <id>", "Re-enable a single rule"},
			{"enable --pattern <p>", "Re-enable all rules in a pattern group"},
			{"severity <id> <level>", "Override severity for a rule"},
			{"severity --pattern <p> <level>", "Override severity for a pattern group"},
			{"builtin", "Show whether the built-in rules run"},
			{"builtin off", "Turn off all built-in rules, also ones added later (asks first)"},
			{"builtin on", "Turn built-in rules back on, with their overrides"},
			{"reset", "Remove all custom rules (restore built-in defaults)"},
			{"init", "Create a starter audit-rules.yaml"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--pattern <name>", "Filter by pattern name"},
			{"--severity <level>", "Filter by minimum severity (critical/high/medium/low/info)"},
			{"--disabled", "Only show disabled rules"},
			{"--format json", "Output as JSON"},
			{"--no-tui", "Plain text table (no interactive TUI)"},
			{"-y, --yes", "Turn off built-in rules without asking"},
			{"-p, --project", "Use project-level rules"},
			{"-g, --global", "Use global rules"},
		}},
		helpNotes("Notes",
			"Severity levels: critical (c), high (h), medium (m), low (l), info (i)",
			"builtin off keeps your own rules; analyzers follow audit.enabled_analyzers",
		),
	)
}
