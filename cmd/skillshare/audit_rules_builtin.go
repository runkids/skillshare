package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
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
	if newState.Enabled != state.Enabled || err != nil {
		e := oplog.NewEntry("audit-builtin", statusFromErr(err), time.Since(start))
		e.Args = map[string]any{"builtin": opts.Action}
		if err != nil {
			e.Message = err.Error()
		}
		oplog.Write(auditConfigPath(mode, cwd), oplog.OpsFile, e) //nolint:errcheck
	}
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

// auditConfigPath is the config.yaml whose folder keeps the operation log.
func auditConfigPath(mode runMode, cwd string) string {
	if mode == modeProject {
		return config.ProjectConfigPath(cwd)
	}
	return config.ConfigPath()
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
