package main

import (
	"encoding/json"
	"fmt"
	"os"

	"skillshare/internal/audit"
	"skillshare/internal/ui"
)

// builtinOffHint is shown where a built-in rule cannot change while the
// switch keeps every built-in rule off.
const builtinOffHint = "Built-in rules are off; turn them on with 'skillshare audit rules builtin on'"

type auditRulesBuiltinOptions struct {
	Action string // "", "on" or "off"
	Format string
	Yes    bool
}

// cmdAuditRulesBuiltin shows, turns off or turns back on every rule
// skillshare ships, in the global or the project audit-rules.yaml.
func cmdAuditRulesBuiltin(mode runMode, args []string) error {
	opts, help, err := parseAuditRulesBuiltinArgs(args)
	if err != nil || help {
		return err
	}
	cwd, _ := os.Getwd()
	path := auditRulesPathForMode(mode, cwd)

	state, err := auditBuiltinState(mode, cwd)
	if err != nil {
		return err
	}
	if opts.Action == "" {
		return printAuditBuiltinState(state, path, opts.Format)
	}

	enabled := opts.Action == "on"
	if state.Enabled != enabled && !enabled && !opts.Yes {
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

	if state.Enabled != enabled {
		inherited := true
		if mode == modeProject {
			global, err := audit.BuiltinRules()
			if err != nil {
				return err
			}
			inherited = global.Enabled
		}
		if err := audit.SetBuiltinRules(path, enabled, inherited); err != nil {
			return err
		}
		audit.ResetGlobalCache()
		if state, err = auditBuiltinState(mode, cwd); err != nil {
			return err
		}
	}
	return printAuditBuiltinState(state, path, opts.Format)
}

func parseAuditRulesBuiltinArgs(args []string) (opts auditRulesBuiltinOptions, help bool, err error) {
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; arg {
		case "on", "off":
			if opts.Action != "" {
				return opts, false, fmt.Errorf("give either on or off")
			}
			opts.Action = arg
		case "--yes", "-y":
			opts.Yes = true
		case "--format":
			if i+1 >= len(args) {
				return opts, false, fmt.Errorf("--format requires a value")
			}
			i++
			opts.Format = args[i]
		case "--help", "-h":
			printAuditRulesHelp()
			return opts, true, nil
		default:
			return opts, false, fmt.Errorf("unknown argument %q (usage: audit rules builtin [on|off])", arg)
		}
	}
	if opts.Format != "" && opts.Format != "json" {
		return opts, false, fmt.Errorf("unsupported format %q (use json)", opts.Format)
	}
	return opts, false, nil
}

func auditBuiltinState(mode runMode, cwd string) (audit.BuiltinRulesState, error) {
	if mode == modeProject {
		return audit.BuiltinRulesForProject(cwd)
	}
	return audit.BuiltinRules()
}

func confirmBuiltinRulesOff(state audit.BuiltinRulesState, path string) (bool, error) {
	ui.Warning("This turns off all %d built-in audit rules", state.Count)
	ui.Note("Only your own rules in " + shortenPath(path) + " run, and rules a later release adds stay off too")
	ui.Note("Analyzers keep running; limit them with audit.enabled_analyzers")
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
		ui.Row(ui.MarkWarn, label, "off · only your own rules run", width)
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
