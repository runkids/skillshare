package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"skillshare/internal/hooks"
	"skillshare/internal/oplog"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// hooks external: the hooks.external rules, which set hooks skillshare should neither
// import nor change aside, such as those another tool installs and rewrites.

type hooksExternalOptions struct {
	rule         hooks.External
	dryRun, json bool
}

const hooksExternalRuleUsage = "give --command <pattern> or --file <name>"

func parseHooksExternalOptions(args []string) (hooksExternalOptions, error) {
	var o hooksExternalOptions
	rules := 0
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--command", "--file":
			// A flag right after it, such as --json, is not a pattern.
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				return o, fmt.Errorf("%s requires a value", a)
			}
			i++
			rules++
			if a == "--command" {
				o.rule.Command = args[i]
			} else {
				o.rule.File = args[i]
			}
		case "--dry-run", "-n":
			o.dryRun = true
		case "--json":
			o.json = true
		default:
			if strings.HasPrefix(a, "-") {
				return o, fmt.Errorf("unknown hooks external argument %q", a)
			}
			if a == "list" || a == "add" || a == "remove" {
				return o, fmt.Errorf("put %q right after 'external', such as skillshare hooks external %s --json", a, a)
			}
			// An unquoted * is expanded by the shell into the files it matches.
			return o, fmt.Errorf("unexpected %q: quote the pattern so the shell passes it as written, such as --command '*/tool-hook *'", a)
		}
	}
	if rules > 1 {
		return o, fmt.Errorf("%s, not both", hooksExternalRuleUsage)
	}
	return o, nil
}

func cmdHooksExternal(args []string) error {
	// An error is JSON wherever --json stands, also after the argument it is about.
	return hooksJSONError(runHooksExternalArgs(args), hooksOptions{json: slices.Contains(args, "--json")})
}

func runHooksExternalArgs(args []string) error {
	// Scope flags can come before the subcommand: hooks external -g add ...
	service, rest, err := hooksContext(args)
	if err != nil {
		return err
	}
	sub := "list"
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		sub, rest = rest[0], rest[1:]
	}
	o, err := parseHooksExternalOptions(rest)
	if err != nil {
		return err
	}
	return runHooksExternal(service, sub, o)
}

func runHooksExternal(service *hooks.Service, sub string, o hooksExternalOptions) error {
	switch sub {
	case "list":
		if o.rule != (hooks.External{}) || o.dryRun {
			return fmt.Errorf("hooks external list accepts only --json and scope flags")
		}
		return runHooksExternalList(service, o)
	case "add", "remove":
		if o.rule == (hooks.External{}) {
			return fmt.Errorf("%s", hooksExternalRuleUsage)
		}
		return runHooksExternalEdit(service, sub == "add", o)
	}
	return fmt.Errorf("unknown hooks external command %q; use list, add or remove", sub)
}

type hooksExternalRule struct {
	hooks.External
	Hooks []hooks.Unmanaged `json:"hooks"`
}

func runHooksExternalList(service *hooks.Service, o hooksExternalOptions) error {
	inv, err := service.List()
	if err != nil {
		return err
	}
	rules := inv.Source.External
	matches := make([][]hooks.Unmanaged, len(rules))
	if len(rules) > 0 {
		if matches, err = service.MatchExternal(rules); err != nil {
			return err
		}
	}
	if o.json {
		out := make([]hooksExternalRule, len(rules))
		for i, rule := range rules {
			out[i] = hooksExternalRule{rule, append([]hooks.Unmanaged{}, matches[i]...)}
		}
		return writeJSON(map[string]any{"rules": out})
	}
	printHooksSource(inv.Source.Path)
	if len(rules) == 0 {
		fmt.Println()
		ui.Done(ui.MarkNone, "No ignored hooks", 0)
		ui.Next("skillshare hooks external add --command '*/tool-hook *'", "ignore the hooks a tool installs")
		return nil
	}
	for i, rule := range rules {
		ui.Section(hooksExternalLabel(rule))
		printHooksExternalHooks(matches[i])
	}
	return nil
}

func runHooksExternalEdit(service *hooks.Service, add bool, o hooksExternalOptions) error {
	start := time.Now()
	matches, err := service.MatchExternal([]hooks.External{o.rule})
	if err != nil {
		return err
	}
	inv, err := service.List()
	if err != nil {
		return err
	}
	listed := slices.Contains(inv.Source.External, o.rule)
	if !add && !listed {
		return fmt.Errorf("%s is not in hooks.external; run 'skillshare hooks external list'", hooksExternalLabel(o.rule))
	}
	shown, kept := matches[0], false
	if !add {
		// What another rule still ignores stays ignored after this one goes.
		var others []hooks.External
		for _, r := range inv.Source.External {
			if r != o.rule {
				others = append(others, r)
			}
		}
		if len(others) > 0 {
			om, err := service.MatchExternal(others)
			if err != nil {
				return err
			}
			shown, kept = withoutIgnored(shown, om)
		}
	}
	write := !o.dryRun && add != listed
	if write {
		if add {
			err = service.AddExternal(o.rule)
		} else {
			err = service.RemoveExternal(o.rule)
		}
		logHooksExternalOp(service, add, o.rule, start, err)
		if err != nil {
			return err
		}
	}
	if o.json {
		return writeJSON(map[string]any{
			"rule":    o.rule,
			"action":  hooksExternalAction(add),
			"changed": write,
			"dryRun":  o.dryRun,
			"hooks":   append([]hooks.Unmanaged{}, shown...),
		})
	}
	printHooksSource(service.ConfigPath)
	if add {
		ui.Section("Ignores")
	} else {
		ui.Section("Listed again as not managed")
	}
	switch {
	case kept && len(shown) == 0:
		ui.Note("Another rule still ignores the hooks it matches.")
	case kept:
		printHooksExternalHooks(shown)
		ui.Note("Another rule still ignores the rest.")
	default:
		printHooksExternalHooks(shown)
	}
	if add && len(shown) == 0 {
		// The config can be shared with machines where the tool is installed.
		ui.Note("The rule still applies where the tool is installed.")
	}
	fmt.Println()
	label := hooksExternalLabel(o.rule)
	switch {
	case o.dryRun:
		ui.DryRun()
	case add && !write:
		ui.Done(ui.MarkNone, label+" is already in hooks.external", 0)
	case add:
		ui.Done(ui.MarkOK, "Added "+label+" to hooks.external", time.Since(start))
	default:
		ui.Done(ui.MarkOK, "Removed "+label+" from hooks.external", time.Since(start))
		if len(shown) > 0 {
			ui.Next("skillshare hooks import --from <agent>", "import them, or add the rule again")
		}
	}
	return nil
}

// withoutIgnored drops from list the events and files another rule ignores too: a file
// another rule names, or an event whose every matched command another rule matches.
// kept reports whether it dropped any.
func withoutIgnored(list []hooks.Unmanaged, others [][]hooks.Unmanaged) (out []hooks.Unmanaged, kept bool) {
	for _, u := range list {
		v := u
		v.Names, v.Commands = nil, nil
		for _, name := range u.Names {
			if ignoredElsewhere(u, name, others) {
				kept = true
				continue
			}
			v.Names = append(v.Names, name)
			if commands, ok := u.Commands[name]; ok {
				if v.Commands == nil {
					v.Commands = map[string][]string{}
				}
				v.Commands[name] = commands
			}
		}
		if len(v.Names) > 0 {
			out = append(out, v)
		}
	}
	return out, kept
}

func ignoredElsewhere(u hooks.Unmanaged, name string, others [][]hooks.Unmanaged) bool {
	found := false
	var commands []string
	for _, list := range others {
		for _, o := range list {
			if o.Project == u.Project && o.Target == u.Target && o.Path == u.Path && slices.Contains(o.Names, name) {
				found = true
				commands = append(commands, o.Commands[name]...)
			}
		}
	}
	if !found {
		return false
	}
	for _, c := range u.Commands[name] {
		if !slices.Contains(commands, c) {
			return false
		}
	}
	return true
}

func hooksExternalAction(add bool) string {
	if add {
		return "add"
	}
	return "remove"
}

// hooksExternalLabel names a rule as written in the config, such as command '*/tool-hook *'.
func hooksExternalLabel(rule hooks.External) string {
	if rule.File != "" {
		return "file '" + rule.File + "'"
	}
	return "command '" + rule.Command + "'"
}

// printHooksExternalHooks lists hooks a rule names: Agent, file and events, then each
// event's matched commands, so it is clear what is set aside.
func printHooksExternalHooks(list []hooks.Unmanaged) {
	if len(list) == 0 {
		ui.Note("Matches no hook here.")
		return
	}
	labels := make([]string, len(list))
	for i, u := range list {
		labels[i] = u.Target
	}
	width := ui.RowWidth(labels...)
	for _, u := range list {
		ui.Row(ui.MarkNone, u.Target, utils.FoldHomePath(u.Path)+": "+strings.Join(u.Names, ", "), width)
		for _, name := range u.Names {
			if commands := u.Commands[name]; len(commands) > 0 {
				ui.Note(strings.Repeat(" ", width+2) + name + ": " + strings.Join(commands, " · "))
			}
		}
	}
}

func logHooksExternalOp(service *hooks.Service, add bool, rule hooks.External, start time.Time, err error) {
	entry := oplog.NewEntry("hooks external", statusFromErr(err), time.Since(start))
	entry.Args = map[string]any{"action": hooksExternalAction(add)}
	if rule.File != "" {
		entry.Args["file"] = rule.File
	} else {
		entry.Args["command"] = rule.Command
	}
	if logErr := oplog.Write(service.ConfigPath, oplog.OpsFile, entry); logErr != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not write hooks operation log")
	}
}
