package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/ui"
)

// builtinOffHint is shown where a built-in rule cannot change while the
// switch keeps every built-in rule off.
const builtinOffHint = "Built-in rules are off; turn them on with 'skillshare audit rules builtin on'"

// builtinOffNotice heads an audit while the built-in rules are off, so a scan
// without findings does not read as a full audit.
const builtinOffNotice = "Built-in rules are off, so this is not a full audit"

type auditRulesBuiltinOptions struct {
	Action string // "", "on" or "off"
	Format string
	Yes    bool
}

// cmdAuditRulesBuiltin shows, turns off or turns back on every rule
// skillshare ships, in the global or the project audit-rules.yaml.
func cmdAuditRulesBuiltin(mode runMode, args []string) error {
	opts, err := parseAuditRulesBuiltinArgs(args)
	if err != nil {
		return err
	}
	cwd, _ := os.Getwd()
	projectRoot := auditProjectRoot(mode, cwd)
	path := auditRulesPathForMode(mode, cwd)

	state, err := audit.BuiltinRulesFor(projectRoot)
	if err != nil {
		return err
	}
	if opts.Action == "" {
		return printAuditBuiltinState(state, path, opts.Format)
	}

	enabled := opts.Action == "on"
	if state.Enabled && !enabled && !opts.Yes {
		if opts.Format == "json" {
			return fmt.Errorf("turning built-in rules off with --format json needs --yes")
		}
		ok, err := confirmBuiltinRulesOff(state, path)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("changed")
			return nil
		}
	}

	start := time.Now()
	newState, err := audit.SetBuiltinRulesFor(projectRoot, enabled)
	writeAuditRulesLog(mode, cwd, start, map[string]any{
		"action": "builtin",
		"state":  opts.Action,
		"scope":  auditRulesScopeLabel(mode),
	}, err)
	if err != nil {
		return err
	}
	return printAuditBuiltinState(newState, path, opts.Format)
}

// auditProjectRoot is the project root the audit rules of the mode follow,
// empty in global mode.
func auditProjectRoot(mode runMode, cwd string) string {
	if mode == modeProject {
		return cwd
	}
	return ""
}

func parseAuditRulesBuiltinArgs(args []string) (opts auditRulesBuiltinOptions, err error) {
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; arg {
		case "on", "off":
			if opts.Action != "" {
				return opts, fmt.Errorf("give either on or off")
			}
			opts.Action = arg
		case "--yes", "-y":
			opts.Yes = true
		case "--format":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--format requires a value")
			}
			i++
			opts.Format = args[i]
		default:
			return opts, fmt.Errorf("unknown argument %q (usage: audit rules builtin [on|off])", arg)
		}
	}
	if opts.Format != "" && opts.Format != "json" {
		return opts, fmt.Errorf("unsupported format %q (use json)", opts.Format)
	}
	return opts, nil
}

func confirmBuiltinRulesOff(state audit.BuiltinRulesState, path string) (bool, error) {
	ui.Warning("This turns off all %d built-in audit rules", state.Count)
	ui.Note("Rules a later release adds stay off too")
	ui.Note("Your own rules in " + shortenPath(path) + ", the bundled-* and whitespace-padding checks and the analyzers keep running")
	ui.Note("Turn them back on with 'skillshare audit rules builtin on'")
	fmt.Println()
	return ui.ConfirmAction("Turn off built-in rules?", false)
}

func printAuditBuiltinState(state audit.BuiltinRulesState, path, format string) error {
	if format == "json" {
		out, err := json.MarshalIndent(state, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
		return nil
	}
	label := "Built-in rules"
	width := ui.RowWidth(label)
	if state.Enabled {
		ui.Row(ui.MarkOK, label, fmt.Sprintf("on · %s", plural(state.Count, "rule")), width)
	} else {
		ui.Row(ui.MarkWarn, label, "off · your own rules, code-based checks and analyzers still run", width)
	}
	switch state.Source {
	case audit.BuiltinSourceDefault:
		ui.Note("Set by default")
	case audit.BuiltinSourceProject:
		ui.Note("Set in project " + shortenPath(path))
	default:
		ui.Note("Set in " + shortenPath(audit.GlobalAuditRulesPath()))
	}
	return nil
}
