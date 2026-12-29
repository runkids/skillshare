package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"skillshare/internal/skillignore"
	"skillshare/internal/toggle"
)

// The --json documents of disable and enable share the dashboard's result
// shape (batchToggleItemResult in internal/server/handler_toggle_batch.go).
// The text output renders the same toggleArg values, so both report the same
// matches and the same outcome for each argument.

// toggleItemResult is one command-line argument and what toggling it did.
type toggleItemResult struct {
	Name     string    `json:"name"`
	Success  bool      `json:"success"`
	Disabled bool      `json:"disabled"`
	Error    string    `json:"error,omitempty"`
	Matched  *int      `json:"matched,omitempty"`
	Matches  *[]string `json:"matches,omitempty"`
}

type toggleSummary struct {
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Failed    int `json:"failed"`
}

type toggleDocument struct {
	Results    []toggleItemResult `json:"results"`
	Summary    toggleSummary      `json:"summary"`
	IgnoreFile string             `json:"ignore_file"`
	DryRun     bool               `json:"dry_run"`
}

// toggleArg is one argument, exactly as typed, and the lines and items it
// names. After Apply it holds one outcome per item, or whether one of its lines
// changed when it names no item (a glob or a folder).
type toggleArg struct {
	name     string
	lines    []string
	items    []toggle.Item
	outcomes []toggle.Outcome
	changed  bool
	wrote    map[string]bool // the lines this argument wrote that no earlier argument wrote, from claimToggleWrites
	matched  *int
	matches  []string
}

// toggleJSONError keeps --json failures machine-readable, including errors
// raised before --json is parsed.
func toggleJSONError(err error, args []string) error {
	var silent *jsonSilentError
	if err != nil && hasFlag(args, "--json") && !errors.As(err, &silent) {
		return writeJSONError(err)
	}
	return err
}

// collectToggleArgs resolves each argument the way the text output always has:
// a plain name that matches no item fails the whole command, unless enable has
// a line of that name to remove, and a disable glob that is not negated records
// the count the text output prints.
func collectToggleArgs(set *toggle.Set, ignorePath string, patterns []string, enable bool, noun string) ([]toggleArg, error) {
	// removable reports whether the ignore file has a line that enabling name removes.
	removable := func(name string) bool {
		lines, _ := set.Lines(name, true)
		return slices.ContainsFunc(lines, func(line string) bool {
			return line != "" && skillignore.HasPattern(ignorePath, line)
		})
	}
	args := make([]toggleArg, len(patterns))
	for i, pattern := range patterns {
		a := toggleArg{name: pattern}
		// Shell completion ends a folder name with "/". Disable keeps it, since
		// it is part of the rule, and enable removes a line written with it.
		if enable && strings.HasSuffix(pattern, "/") && !isGlobPattern(pattern) && !removable(pattern) {
			pattern = strings.TrimRight(pattern, "/")
		}
		if err := set.ValidateName(pattern); err != nil {
			return nil, err
		}
		a.lines, a.items = set.Lines(pattern, enable)
		if len(a.items) == 0 {
			switch {
			case isGlobPattern(pattern):
				if !enable && !strings.HasPrefix(pattern, "!") {
					matches := set.MatchingPaths(pattern)
					count := len(matches)
					a.matched, a.matches = &count, matches
				}
			case len(set.MatchingPaths(pattern)) == 0 && !(enable && removable(pattern)):
				return nil, fmt.Errorf("no %s matches %q", noun, a.name)
			}
		}
		args[i] = a
	}
	return args, nil
}

// attachToggleResults records what Apply did for each argument.
func attachToggleResults(args []toggleArg, res toggle.Result) {
	next := 0 // res.Items follows the arguments' items, argument by argument
	for i := range args {
		if len(args[i].items) == 0 {
			args[i].changed = slices.ContainsFunc(args[i].lines, func(line string) bool { return res.Changed[line] })
			continue
		}
		args[i].outcomes = make([]toggle.Outcome, 0, len(args[i].items))
		for range args[i].items {
			args[i].outcomes = append(args[i].outcomes, res.Items[next])
			next++
		}
	}
}

// claimToggleWrites decides which argument wrote each ignore line: a line
// belongs to the first argument whose own lines (toggleArg.lines) contain it
// and that Apply actually wrote. An argument's outcomes cannot decide this,
// because every outcome lists every changed batch line that names its item.
// A repeated line is claimed once, just as the text output prints one row per
// line. A blocked outcome is left out: the text output reports it as a failure,
// not as an update. It returns the owning argument of each line and the number
// of distinct lines written, and records the lines each argument wrote in
// toggleArg.wrote for the per-argument results.
func claimToggleWrites(args []toggleArg, changed map[string]bool) (map[string]int, int) {
	owners := make(map[string]int)
	applied := 0
	for i := range args {
		a := &args[i]
		effective := make(map[string]bool)
		if len(a.items) == 0 {
			for _, line := range a.lines {
				effective[line] = changed[line]
			}
		} else {
			for _, out := range a.outcomes {
				if out.Blocked != "" {
					continue
				}
				for _, line := range out.Lines {
					effective[line] = true
				}
			}
		}
		for _, line := range a.lines {
			if !effective[line] {
				continue
			}
			if _, ok := owners[line]; ok {
				continue
			}
			owners[line] = i
			if a.wrote == nil {
				a.wrote = make(map[string]bool)
			}
			a.wrote[line] = true
			applied++
		}
	}
	return owners, applied
}

// buildToggleDocument reports one result per argument. An argument naming
// several items fails when any of them is blocked, and updated counts it only
// when no item failed, so every argument lands in exactly one summary count.
func buildToggleDocument(args []toggleArg, enable bool, ignorePath string) toggleDocument {
	doc := toggleDocument{IgnoreFile: ignorePath, Results: make([]toggleItemResult, len(args))}
	for i, a := range args {
		r, updated := toggleArgResult(a, enable)
		doc.Results[i] = r
		switch {
		case !r.Success:
			doc.Summary.Failed++
		case updated:
			doc.Summary.Updated++
		default:
			doc.Summary.Unchanged++
		}
	}
	return doc
}

// toggleArgResult is the result of one argument. Disabled is the state the
// argument leaves its items in: the requested state when it succeeds, the
// previous one when another rule blocks it.
func toggleArgResult(a toggleArg, enable bool) (toggleItemResult, bool) {
	if len(a.items) == 0 {
		return toggleItemResult{Name: a.name, Success: true, Disabled: patternToggleState(a.name, enable), Matched: a.matched}, len(a.wrote) > 0
	}
	applied := 0
	var blocked []string
	for _, out := range a.outcomes {
		switch {
		case out.Blocked != "":
			if len(a.items) > 1 {
				blocked = append(blocked, out.RelPath+": "+out.Blocked)
			} else {
				blocked = append(blocked, out.Blocked)
			}
		case a.wroteLine(out.Lines):
			applied++
		}
	}
	if len(blocked) > 0 {
		msg := strings.Join(blocked, "; ")
		// A name can cover several items; report the ones that did change
		// rather than presenting the whole argument as blocked.
		if applied > 0 && applied < len(a.items) {
			msg = fmt.Sprintf("applied to %d of %d; %s", applied, len(a.items), msg)
		}
		return toggleItemResult{Name: a.name, Disabled: enable, Matched: a.matched, Error: msg}, false
	}
	return toggleItemResult{Name: a.name, Success: true, Disabled: !enable, Matched: a.matched}, len(a.wrote) > 0
}

// wroteLine reports whether out.Lines holds a line this argument wrote. Every
// outcome lists every changed batch line that names its item, including lines
// an earlier argument supplied, so the partial count must use this argument's
// own writes instead of any line in the outcome.
func (a toggleArg) wroteLine(outcomeLines []string) bool {
	for _, line := range outcomeLines {
		if a.wrote[line] {
			return true
		}
	}
	return false
}

// patternToggleState is the state a pattern argument leaves its matches in. A
// "!" pattern writes a re-inclusion rule, so under disable it leaves the
// resources enabled and under enable it disables them again; any other pattern
// writes the requested state. Like the text output, this describes the rule,
// not the state of each matching resource.
func patternToggleState(name string, enable bool) bool {
	if strings.HasPrefix(name, "!") {
		return enable
	}
	return !enable
}

// buildToggleDryRunDocument reports what the run would: the same results and
// summary, worked out by Preview, and for a glob the paths it would hit.
func buildToggleDryRunDocument(args []toggleArg, enable bool, ignorePath string) toggleDocument {
	doc := buildToggleDocument(args, enable, ignorePath)
	doc.DryRun = true
	for i, a := range args {
		if a.matched != nil {
			matches := append([]string{}, a.matches...)
			doc.Results[i].Matches = &matches
		}
	}
	return doc
}

// toggleJSONCmdError names the arguments that failed, so writeJSONResult exits
// non-zero after printing the document.
func toggleJSONCmdError(action string, results []toggleItemResult) error {
	var failed []toggleItemResult
	for _, r := range results {
		if !r.Success {
			failed = append(failed, r)
		}
	}
	switch len(failed) {
	case 0:
		return nil
	case 1:
		return fmt.Errorf("could not %s %s: %s", action, failed[0].Name, failed[0].Error)
	default:
		names := make([]string, len(failed))
		for i, r := range failed {
			names[i] = r.Name
		}
		return fmt.Errorf("could not %s %s", action, strings.Join(names, ", "))
	}
}
