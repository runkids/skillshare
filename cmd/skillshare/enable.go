package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/toggle"
	"skillshare/internal/ui"
)

func cmdDisable(args []string) error {
	return toggleJSONError(cmdToggleSkill(args, false), args)
}

func cmdEnable(args []string) error {
	return toggleJSONError(cmdToggleSkill(args, true), args)
}

func cmdToggleSkill(args []string, enable bool) error {
	start := time.Now()
	action := "disable"
	if enable {
		action = "enable"
	}

	mode, rest, err := parseModeArgs(args, "--kind")
	if err != nil {
		return err
	}

	// Extract --kind flag before parsing other args
	kind, rest, err := parseKindFlag(rest)
	if err != nil {
		return err
	}

	var dryRun, jsonMode bool
	var patterns []string
	for _, arg := range rest {
		switch arg {
		case "--dry-run", "-n":
			dryRun = true
		case "--json":
			jsonMode = true
		case "--help", "-h":
			printToggleHelp(action)
			return nil
		default:
			if len(arg) > 0 && arg[0] == '-' {
				return fmt.Errorf("unknown flag: %s", arg)
			}
			patterns = append(patterns, arg)
		}
	}

	if len(patterns) == 0 {
		return fmt.Errorf("usage: skillshare %s <name|pattern>", action)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	defer useHintScope(mode)()
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	jsonUI := newJSONUISuppressor(jsonMode)
	defer jsonUI.Flush()

	isAgent := kind == kindAgents

	src := toggle.Source{Agent: isAgent}
	var cfgPath string
	if mode == modeProject {
		projectCfg, loadErr := config.LoadProject(cwd)
		if loadErr != nil {
			return fmt.Errorf("failed to load project config: %w", loadErr)
		}
		if isAgent {
			src.Root = projectCfg.EffectiveAgentsSource(cwd)
		} else {
			src.Root, src.Walk = projectCfg.EffectiveSkillsSource(cwd), projectSkillsWalk(cwd, projectCfg)
		}
		cfgPath = config.ProjectConfigPath(cwd)
	} else {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		if isAgent {
			src.Root = cfg.EffectiveAgentsSource()
		} else {
			src.Root, src.Walk = cfg.EffectiveSkillsSource(), cfg.SkillsWalk()
		}
		cfgPath = config.ConfigPath()
	}
	ignorePath := src.IgnorePath()
	ignoreLabel := filepath.Base(ignorePath)

	set, err := src.Discover()
	if err != nil {
		return err
	}
	toggleArgs, err := collectToggleArgs(set, ignorePath, patterns, enable, kind.SingularNoun())
	if err != nil {
		return err
	}
	var lines, relPaths []string
	for _, a := range toggleArgs {
		lines = append(lines, a.lines...)
		for _, it := range a.items {
			relPaths = append(relPaths, it.RelPath)
		}
	}

	type row struct{ mark, label, value string }
	resultRow := func(a *toggleArg, mark, line, value string) row {
		if a.matched != nil {
			count := *a.matched
			if count == 0 {
				mark = ui.MarkWarn
			}
			value += fmt.Sprintf(" (%d %s matched)", count, kind.Noun(count))
		}
		return row{mark, line, value}
	}

	done, unchanged := "added to "+ignoreLabel, "already disabled"
	if enable {
		done, unchanged = "removed from "+ignoreLabel, "not disabled"
	}

	// A preview works out the same result without writing, and reads the same.
	var res toggle.Result
	if dryRun {
		res = src.Preview(set, enable, lines, relPaths)
		done = "would be added to " + shortenPath(ignorePath)
		if enable {
			done = "would be removed from " + shortenPath(ignorePath)
		}
	} else if res, err = src.Apply(enable, lines, relPaths); err != nil {
		return err
	}
	attachToggleResults(toggleArgs, res)

	owners, applied := claimToggleWrites(toggleArgs, res.Changed)
	if dryRun && jsonMode {
		jsonUI.Flush()
		return writeJSON(buildToggleDryRunDocument(toggleArgs, enable, ignorePath))
	}
	var rows []row
	printRows := func() {
		labels := make([]string, len(rows))
		for i, r := range rows {
			labels[i] = r.label
		}
		width := ui.RowWidth(labels...)
		for _, r := range rows {
			ui.Row(r.mark, r.label, r.value, width)
		}
	}
	var failed []row
	// Arguments that name the same skill report it once when it did not change.
	reported := map[row]bool{}
	report := func(r row) bool {
		if reported[r] {
			return false
		}
		reported[r] = true
		rows = append(rows, r)
		return true
	}
	// A preview has no mark on a change, and lists the paths a glob matches.
	wrote := func(a *toggleArg, line string) {
		if !dryRun {
			rows = append(rows, resultRow(a, ui.MarkOK, line, done))
			return
		}
		rows = append(rows, resultRow(a, ui.MarkNone, line, done))
		for _, rel := range a.matches {
			rows = append(rows, row{ui.MarkNone, rel, "matches " + line})
		}
	}
	for i := range toggleArgs {
		a := &toggleArgs[i]
		if len(a.items) == 0 {
			if !a.changed {
				report(resultRow(a, ui.MarkWarn, a.lines[0], unchanged))
			}
			for _, line := range a.lines {
				if a.wrote[line] {
					wrote(a, line)
				}
			}
			continue
		}
		seen := map[string]bool{}
		for _, out := range a.outcomes {
			switch {
			case out.Blocked != "":
				if r := (row{ui.MarkFail, out.RelPath, out.Blocked}); report(r) {
					failed = append(failed, r)
				}
			case len(out.Lines) > 0:
				for _, line := range out.Lines {
					if owners[line] != i || seen[line] {
						continue
					}
					seen[line] = true
					wrote(a, line)
				}
			default:
				report(row{ui.MarkWarn, out.RelPath, unchanged})
			}
		}
	}

	if dryRun {
		printRows()
		fmt.Println()
		ui.DryRun()
		return nil
	}

	// A single failure is reported once, by the final error line, which Herdr reads.
	var cmdErr error
	switch len(failed) {
	case 0:
	case 1:
		cmdErr = fmt.Errorf("could not %s %s: %s", action, failed[0].label, failed[0].value)
		rows = slices.DeleteFunc(rows, func(r row) bool { return r == failed[0] })
	default:
		names := make([]string, len(failed))
		for i, r := range failed {
			names[i] = r.label
		}
		cmdErr = fmt.Errorf("could not %s %s", action, strings.Join(names, ", "))
	}

	if applied > 0 || cmdErr != nil {
		status := statusFromErr(cmdErr)
		if cmdErr != nil && applied > 0 {
			status = "partial"
		}
		e := oplog.NewEntry(action, status, time.Since(start))
		e.Args = map[string]any{
			"patterns": patterns,
			"kind":     kind.String(),
		}
		if cmdErr != nil {
			e.Message = cmdErr.Error()
		}
		oplog.Write(cfgPath, oplog.OpsFile, e)
	}

	if jsonMode {
		jsonUI.Flush()
		doc := buildToggleDocument(toggleArgs, enable, ignorePath)
		return writeJSONResult(doc, toggleJSONCmdError(action, doc.Results))
	}

	printRows()

	if applied > 0 {
		scopedNext("skillshare sync", "apply the change")
	}
	return cmdErr
}

func printToggleHelp(action string) {
	opposite := "enable"
	if action == "enable" {
		opposite = "disable"
	}
	printHelp("skillshare "+action+" <name|pattern> [options]",
		strings.ToUpper(action[:1])+action[1:]+" skills by adding/removing patterns from .skillignore.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"<name|pattern>", "Skill name or glob pattern (e.g. \"my-skill\", \"draft-*\")"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"-p, --project", "Use project-mode .skillignore"},
			{"-g, --global", "Use global-mode .skillignore"},
			{"-n, --dry-run", "Preview changes without writing"},
			{"--json", "Output results as JSON"},
		}},
		helpNotes("See also", "skillshare "+opposite),
	)
}
