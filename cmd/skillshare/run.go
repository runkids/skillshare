package main

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/launch"
	"skillshare/internal/ui"
)

// runOptions are run's own options, which come before the target. Everything after the target
// belongs to the Agent, whatever it looks like.
type runOptions struct {
	target string
	args   []string
	dryRun bool
	json   bool
	help   bool
}

func parseRunArgs(args []string) (runOptions, error) {
	var opts runOptions
	for i, arg := range args {
		switch arg {
		case "--dry-run", "-n":
			opts.dryRun = true
		case "--json":
			opts.json = true
		case "--help", "-h":
			opts.help = true
			return opts, nil
		default:
			if arg == "" || strings.HasPrefix(arg, "-") {
				opts.json = opts.json || slices.Contains(args[i:], "--json")
				return opts, fmt.Errorf("unknown option %q for run; options for the Agent go after the target", arg)
			}
			opts.target, opts.args = arg, args[i+1:]
			if opts.json {
				return opts, fmt.Errorf("--json lists targets and cannot be used with one; put it after '%s' to pass it to the Agent", arg)
			}
			return opts, nil
		}
	}
	if opts.dryRun {
		return opts, fmt.Errorf("--dry-run needs a target: skillshare run --dry-run <target>")
	}
	return opts, nil
}

// cmdRun starts a target's Agent in place of this process. It writes nothing, not even to the
// operation log, because the arguments can hold a prompt.
func cmdRun(args []string) (err error) {
	opts, err := parseRunArgs(args)
	starts := err == nil && opts.target != "" && !opts.dryRun
	if !starts {
		initTheme()
	}
	defer func() {
		if err == nil {
			return
		}
		if starts {
			initTheme()
		}
		if opts.json {
			err = writeJSONError(err)
		}
	}()
	if err != nil {
		return err
	}
	if opts.help {
		printRunHelp()
		return nil
	}
	cfg, err := config.LoadReadOnly()
	if err != nil {
		return err
	}
	targets := cfg.OwnTargets()
	if opts.target == "" {
		return listRunTargets(launch.List(targets), opts.json)
	}
	if _, own := targets[opts.target]; !own {
		if _, project := cfg.Targets[opts.target]; project {
			return fmt.Errorf("target '%s' belongs to a project folder; run its Agent's own target from that folder instead", opts.target)
		}
	}
	plan, err := launch.New(targets, opts.target, opts.args, os.Environ())
	if err != nil {
		return err
	}
	if opts.dryRun {
		printRunPlan(plan)
		return nil
	}
	return plan.Exec(os.Environ())
}

func listRunTargets(entries []launch.Entry, jsonOutput bool) error {
	if jsonOutput {
		return writeJSON(struct {
			Targets []launch.Entry `json:"targets"`
		}{entries})
	}
	if len(entries) == 0 {
		ui.Info("None of your targets has an Agent installed that can be started here")
		return nil
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	width := ui.RowWidth(names...)
	for _, entry := range entries {
		ui.Row(ui.MarkNone, entry.Name, entry.Agent, width)
	}
	ui.Next("skillshare run <target>", "Start one")
	return nil
}

// printRunPlan names the variables only: a value can be a secret.
func printRunPlan(plan *launch.Plan) {
	orNone := func(items []string) string {
		if len(items) == 0 {
			return "none"
		}
		return strings.Join(items, " ")
	}
	quoted := make([]string, 0, len(plan.Args))
	for _, arg := range plan.Args[1:] {
		quoted = append(quoted, quoteArg(arg))
	}
	width := ui.RowWidth("Arguments")
	ui.Row(ui.MarkNone, "Program", plan.Path, width)
	ui.Row(ui.MarkNone, "Arguments", orNone(quoted), width)
	ui.Row(ui.MarkNone, "Sets", orNone(slices.Sorted(maps.Keys(plan.Env.Set))), width)
	ui.Row(ui.MarkNone, "Removes", orNone(plan.Env.Unset), width)
}

var plainArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// quoteArg shows where an argument starts and ends, as a POSIX shell would take it.
func quoteArg(arg string) string {
	if plainArg.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

func printRunHelp() {
	printHelp("skillshare run [options] [<target> [args...]]",
		"Start a target's Agent in this folder, on that target's account. Everything after the target\ngoes to the Agent unchanged. Without a target, list the ones that can be started here.",
		helpGroup{title: "Options (before the target)", rows: []helpRow{
			{"-n, --dry-run", "Show the program, its arguments and the variables it would\nset or remove, without their values"},
			{"--json", "List the targets as JSON"},
			{"-h, --help", "Show help"},
		}},
		helpGroup{title: "Examples", examples: true, rows: []helpRow{
			{"skillshare run claude-work", "Start Claude Code on the claude-work account"},
			{"skillshare run claude-work -p \"hi\"", "Pass -p \"hi\" to Claude Code"},
			{"skillshare run --dry-run codex-work", "See what would be started"},
		}},
	)
}
