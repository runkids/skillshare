package main

import (
	"errors"
	"fmt"
	"strings"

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
// names. After Apply it holds one outcome per item, or whether its single line
// changed when it names no item (a glob).
type toggleArg struct {
	name     string
	lines    []string
	items    []toggle.Item
	outcomes []toggle.Outcome
	changed  bool
	updated  bool // this argument wrote at least one line no earlier argument wrote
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
// a plain name that matches no item fails the whole command (disable only, as
// enable of an unknown name is reported as unchanged), and a glob that is not
// negated records the count the text output prints.
func collectToggleArgs(set *toggle.Set, patterns []string, enable bool, noun string) ([]toggleArg, error) {
	args := make([]toggleArg, len(patterns))
	for i, pattern := range patterns {
		a := toggleArg{name: pattern}
		a.lines, a.items = set.Lines(pattern, enable)
		if !enable && len(a.items) == 0 {
			switch {
			case isGlobPattern(pattern):
				if !strings.HasPrefix(pattern, "!") {
					matches := set.MatchingPaths(pattern)
					count := len(matches)
					a.matched, a.matches = &count, matches
				}
			case len(set.MatchingPaths(pattern)) == 0:
				return nil, fmt.Errorf("no %s matches %q", noun, pattern)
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
			args[i].changed = res.Changed[args[i].lines[0]]
			continue
		}
		args[i].outcomes = make([]toggle.Outcome, 0, len(args[i].items))
		for range args[i].items {
			args[i].outcomes = append(args[i].outcomes, res.Items[next])
			next++
		}
	}
}

// claimToggleWrites decides which argument wrote each ignore line: a repeated
// argument names a line that is already written, so only the first occurrence
// counts as updated, just as the text output prints one row per line. It
// returns the owning argument of each line and the number of distinct lines
// written. A blocked outcome is left out: the text output reports it as a
// failure, not as an update.
func claimToggleWrites(args []toggleArg) (map[string]int, int) {
	owners := make(map[string]int)
	applied := 0
	for i := range args {
		a := &args[i]
		var lines []string
		if len(a.items) == 0 {
			if !a.changed || len(a.lines) == 0 {
				continue
			}
			lines = a.lines[:1]
		} else {
			for _, out := range a.outcomes {
				if out.Blocked == "" {
					lines = append(lines, out.Lines...)
				}
			}
		}
		for _, line := range lines {
			if _, ok := owners[line]; ok {
				continue
			}
			owners[line] = i
			a.updated = true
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
		return toggleItemResult{Name: a.name, Success: true, Disabled: !enable, Matched: a.matched}, a.updated
	}
	blocked := ""
	for _, out := range a.outcomes {
		if out.Blocked != "" {
			blocked = out.Blocked
			break
		}
	}
	if blocked != "" {
		return toggleItemResult{Name: a.name, Disabled: enable, Matched: a.matched, Error: blocked}, false
	}
	return toggleItemResult{Name: a.name, Success: true, Disabled: !enable, Matched: a.matched}, a.updated
}

// buildToggleDryRunDocument reports what each argument would do. Nothing was
// written, so the summary stays empty; a glob lists the paths it would hit.
func buildToggleDryRunDocument(args []toggleArg, enable bool, ignorePath string) toggleDocument {
	doc := toggleDocument{IgnoreFile: ignorePath, DryRun: true, Results: make([]toggleItemResult, len(args))}
	for i, a := range args {
		r := toggleItemResult{Name: a.name, Success: true, Disabled: !enable, Matched: a.matched}
		if a.matched != nil {
			matches := append([]string{}, a.matches...)
			r.Matches = &matches
		}
		doc.Results[i] = r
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
