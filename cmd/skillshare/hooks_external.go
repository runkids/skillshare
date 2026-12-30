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
// hooks blocked: the hooks.blocked rules, whose hooks a sync takes out of the Agents' files.

// hooksRuleList is one of the two rule lists and what its commands say.
type hooksRuleList struct {
	key                              string
	rules                            func(*hooks.Inventory) []hooks.External
	match                            func(*hooks.Service, []hooks.External) ([][]hooks.Unmanaged, error)
	add, remove                      func(*hooks.Service, hooks.External) error
	empty, example, exampleHint      string
	added, removed, still, stillRest string
	elsewhere                        string
}

var hooksRuleLists = map[string]hooksRuleList{
	"external": {
		key:     "external",
		rules:   func(inv *hooks.Inventory) []hooks.External { return inv.Source.External },
		match:   (*hooks.Service).MatchExternal,
		add:     (*hooks.Service).AddExternal,
		remove:  (*hooks.Service).RemoveExternal,
		empty:   "No ignored hooks",
		example: "skillshare hooks external add --command '*/tool-hook *'", exampleHint: "ignore the hooks a tool installs",
		added: "Ignores", removed: "Listed again as not managed",
		still: "Another rule still ignores the hooks it matches.", stillRest: "Another rule still ignores the rest.",
		elsewhere: "The rule still applies where the tool is installed.",
	},
	"blocked": {
		key:     "blocked",
		rules:   func(inv *hooks.Inventory) []hooks.External { return inv.Source.Blocked },
		match:   matchBlockedHooks,
		add:     (*hooks.Service).AddBlocked,
		remove:  (*hooks.Service).RemoveBlocked,
		empty:   "No blocked hooks",
		example: "skillshare hooks blocked add --command '*/tool-hook *'", exampleHint: "keep a tool's hooks out",
		added: "On the next sync", removed: "Stays when the tool writes it again",
		still: "Another rule still blocks the hooks it matches.", stillRest: "Another rule still blocks the rest.",
		elsewhere: "Hooks it matches later are removed by a sync.",
	},
}

// matchBlockedHooks lists what a sync does about each rule. When something else keeps the
// sync from being planned, a rule can still be listed and taken out by what it names.
func matchBlockedHooks(service *hooks.Service, rules []hooks.External) ([][]hooks.Unmanaged, error) {
	if matches, err := service.MatchBlocked(rules); err == nil {
		return matches, nil
	}
	return service.MatchExternal(rules)
}

type hooksExternalOptions struct {
	rule         hooks.External
	dryRun, json bool
}

const hooksExternalRuleUsage = "give --command <pattern> or --file <name>"

func parseHooksRuleOptions(key string, args []string) (hooksExternalOptions, error) {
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
				return o, fmt.Errorf("unknown hooks %s argument %q", key, a)
			}
			if a == "list" || a == "add" || a == "remove" {
				return o, fmt.Errorf("put %q right after '%s', such as skillshare hooks %s %s --json", a, key, key, a)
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

func cmdHooksRules(list hooksRuleList, args []string) error {
	// An error is JSON wherever --json stands, also after the argument it is about.
	return hooksJSONError(runHooksRulesArgs(list, args), hooksOptions{json: slices.Contains(args, "--json")})
}

func runHooksRulesArgs(list hooksRuleList, args []string) error {
	// Scope flags can come before the subcommand: hooks external -g add ...
	service, rest, err := hooksContext(args)
	if err != nil {
		return err
	}
	sub := "list"
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		sub, rest = rest[0], rest[1:]
	}
	o, err := parseHooksRuleOptions(list.key, rest)
	if err != nil {
		return err
	}
	return runHooksRules(list, service, sub, o)
}

func runHooksRules(list hooksRuleList, service *hooks.Service, sub string, o hooksExternalOptions) error {
	switch sub {
	case "list":
		if o.rule != (hooks.External{}) || o.dryRun {
			return fmt.Errorf("hooks %s list accepts only --json and scope flags", list.key)
		}
		return runHooksRulesList(list, service, o)
	case "add", "remove":
		if o.rule == (hooks.External{}) {
			return fmt.Errorf("%s", hooksExternalRuleUsage)
		}
		return runHooksRulesEdit(list, service, sub == "add", o)
	}
	return fmt.Errorf("unknown hooks %s command %q; use list, add or remove", list.key, sub)
}

type hooksExternalRule struct {
	hooks.External
	Hooks []hooks.Unmanaged `json:"hooks"`
}

func runHooksRulesList(list hooksRuleList, service *hooks.Service, o hooksExternalOptions) error {
	inv, err := service.List()
	if err != nil {
		return err
	}
	rules := list.rules(inv)
	matches := make([][]hooks.Unmanaged, len(rules))
	if len(rules) > 0 {
		if matches, err = list.match(service, rules); err != nil {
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
		ui.Done(ui.MarkNone, list.empty, 0)
		ui.Next(list.example, list.exampleHint)
		return nil
	}
	for i, rule := range rules {
		ui.Section(hooksExternalLabel(rule))
		printHooksExternalHooks(matches[i])
	}
	return nil
}

func runHooksRulesEdit(list hooksRuleList, service *hooks.Service, add bool, o hooksExternalOptions) error {
	start := time.Now()
	matches, err := list.match(service, []hooks.External{o.rule})
	if err != nil {
		return err
	}
	inv, err := service.List()
	if err != nil {
		return err
	}
	rules := list.rules(inv)
	listed := slices.Contains(rules, o.rule)
	if !add && !listed {
		return fmt.Errorf("%s is not in hooks.%s; run 'skillshare hooks %s list'", hooksExternalLabel(o.rule), list.key, list.key)
	}
	shown, kept := matches[0], false
	if !add {
		// What another rule still ignores stays ignored after this one goes.
		var others []hooks.External
		for _, r := range rules {
			if r != o.rule {
				others = append(others, r)
			}
		}
		if len(others) > 0 {
			om, err := list.match(service, others)
			if err != nil {
				return err
			}
			shown, kept = withoutIgnored(shown, om)
		}
	}
	write := !o.dryRun && add != listed
	if write {
		if add {
			err = list.add(service, o.rule)
		} else {
			err = list.remove(service, o.rule)
		}
		logHooksRuleOp(list.key, service, add, o.rule, start, err)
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
		ui.Section(list.added)
	} else {
		ui.Section(list.removed)
	}
	switch {
	case kept && len(shown) == 0:
		ui.Note(list.still)
	case kept:
		printHooksExternalHooks(shown)
		ui.Note(list.stillRest)
	default:
		printHooksExternalHooks(shown)
	}
	if add && len(shown) == 0 {
		// The config can be shared with machines where the tool is installed.
		ui.Note(list.elsewhere)
	}
	fmt.Println()
	label := hooksExternalLabel(o.rule)
	switch {
	case o.dryRun:
		ui.DryRun()
	case add && !write:
		ui.Done(ui.MarkNone, label+" is already in hooks."+list.key, 0)
	case add:
		ui.Done(ui.MarkOK, "Added "+label+" to hooks."+list.key, time.Since(start))
		if list.key == "blocked" {
			ui.Note("Skillshare v0.38.10 and earlier cannot read a config with hooks.blocked.")
		}
		if list.key == "blocked" && len(shown) > 0 {
			ui.Next("skillshare hooks sync --dry-run", "preview what goes; each file is backed up")
		}
	default:
		ui.Done(ui.MarkOK, "Removed "+label+" from hooks."+list.key, time.Since(start))
		if list.key == "external" && len(shown) > 0 {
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
		if u.Reason != "" {
			ui.Note(strings.Repeat(" ", width+2) + "stays: " + u.Reason)
		}
	}
}

func logHooksRuleOp(key string, service *hooks.Service, add bool, rule hooks.External, start time.Time, err error) {
	entry := oplog.NewEntry("hooks "+key, statusFromErr(err), time.Since(start))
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
