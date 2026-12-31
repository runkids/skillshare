package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/oplog"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

type collectOptions struct {
	dryRun     bool
	force      bool
	collectAll bool
	jsonOutput bool
	targetName string
}

type collectLogSummary struct {
	Kind    string
	Scope   string
	Pulled  int
	Skipped int
	Failed  int
	Partial bool // the run finished, but a target or an item failed
	DryRun  bool
	Force   bool
}

type collectDisplayItem struct {
	Name       string
	TargetName string
	Path       string
}

// collectJSONOutput is the JSON representation for collect --json output.
type collectJSONOutput struct {
	Pulled   []string          `json:"pulled"`
	Skipped  []string          `json:"skipped"`
	Warnings map[string]string `json:"warnings,omitempty"`
	Failed   map[string]string `json:"failed"`
	// ScanErrors holds the targets that could not be read, by target name.
	ScanErrors map[string]string `json:"scan_errors,omitempty"`
	DryRun     bool              `json:"dry_run"`
	Duration   string            `json:"duration"`
}

func parseCollectOptions(args []string) (collectOptions, error) {
	opts := collectOptions{}
	for _, arg := range args {
		switch arg {
		case "--dry-run", "-n":
			opts.dryRun = true
		case "--force", "-f":
			opts.force = true
		case "--all", "-a":
			opts.collectAll = true
		case "--json":
			opts.jsonOutput = true
		default:
			if opts.targetName != "" || strings.HasPrefix(arg, "-") {
				return opts, unknownArg(arg)
			}
			opts.targetName = arg
		}
	}
	return opts, nil
}

func newCollectLogSummary(kind resourceKindFilter, scope string, opts collectOptions) collectLogSummary {
	return collectLogSummary{
		Kind:   kind.String(),
		Scope:  scope,
		DryRun: opts.dryRun,
		Force:  opts.force,
	}
}

func updateCollectLogSummary(summary collectLogSummary, result *sync.PullResult) collectLogSummary {
	if result == nil {
		return summary
	}
	summary.Pulled = len(result.Pulled)
	summary.Skipped = len(result.Skipped)
	summary.Failed = len(result.Failed)
	return summary
}

func collectCommandError(err error, jsonOutput bool) error {
	if err == nil {
		return nil
	}
	if jsonOutput {
		return writeJSONError(err)
	}
	return err
}

// collectPlan describes what to collect (kind + source) and how to scan for it.
// The scan callback is called lazily so the spinner wraps the actual I/O.
type collectPlan struct {
	kind   resourceKindFilter
	source string
	walk   sourcewalk.Options
	scan   func() collectResources
}

// collectResources holds the results of scanning a target for local resources.
type collectResources struct {
	items []collectDisplayItem
	names []string
	// scanErrs holds the error of each target that could not be read.
	scanErrs map[string]error
	pull     func(sync.PullOptions) (*sync.PullResult, error)
}

// toCollectResources converts a typed slice into collectResources.
// toDisplay maps each item to a collectDisplayItem; pull is the batch pull function.
func toCollectResources[T any](
	items []T,
	scanErrs map[string]error,
	source string,
	toDisplay func(T) collectDisplayItem,
	pull func([]T, string, sync.PullOptions) (*sync.PullResult, error),
) collectResources {
	display := make([]collectDisplayItem, len(items))
	names := make([]string, len(items))
	for i, item := range items {
		d := toDisplay(item)
		display[i] = d
		names[i] = d.Name
	}
	return collectResources{
		items:    display,
		names:    names,
		scanErrs: scanErrs,
		pull: func(opts sync.PullOptions) (*sync.PullResult, error) {
			return pull(items, source, opts)
		},
	}
}

// runCollectPlan is the unified collection flow for both skills and agents.
func runCollectPlan(plan collectPlan, opts collectOptions, start time.Time, scope string) (collectLogSummary, error) {
	label := plan.kind.String()
	summary := newCollectLogSummary(plan.kind, scope, opts)

	var sp *ui.Spinner
	if !opts.jsonOutput {
		sp = ui.StartSpinner(fmt.Sprintf("Scanning for local %s...", label))
	}

	res := plan.scan()
	if sp != nil {
		sp.Stop()
	}
	if !opts.jsonOutput {
		for _, name := range slices.Sorted(maps.Keys(res.scanErrs)) {
			ui.Warning("%s: %v", name, res.scanErrs[name])
		}
	}

	incomplete := collectIncompleteError(label, res.scanErrs, nil)
	summary.Partial = incomplete != nil

	if len(res.items) == 0 {
		if opts.jsonOutput {
			return summary, collectOutputJSON(nil, res.scanErrs, opts.dryRun, start, incomplete)
		}
		if incomplete == nil {
			ui.Done(ui.MarkNone, fmt.Sprintf("No local %s found", label), time.Since(start))
		}
		return summary, incomplete
	}

	if !opts.jsonOutput {
		displayLocalCollectItems(fmt.Sprintf("Local %s in targets", label), res.items)
	}

	if !opts.dryRun && !opts.force && !opts.jsonOutput {
		ok, err := confirmCollect(label)
		if err != nil {
			summary.Partial = false
			return summary, err
		}
		if !ok {
			ui.Cancelled("collected")
			return summary, incomplete
		}
	}

	// A preview takes the same pull path as apply, so already-in-source and
	// self-collect entries are reported as skipped with their reason, not
	// predicted as pulled.
	result, err := res.pull(sync.PullOptions{DryRun: opts.dryRun, Force: opts.force, Walk: plan.walk})
	summary = updateCollectLogSummary(summary, result)
	if err == nil {
		incomplete = collectIncompleteError(label, res.scanErrs, result.Failed)
	}
	summary.Partial = err == nil && incomplete != nil
	if opts.jsonOutput {
		return summary, collectOutputJSON(result, res.scanErrs, opts.dryRun, start, cmp.Or(err, incomplete))
	}
	if err != nil {
		return summary, err
	}
	if opts.dryRun {
		renderCollectPreview(label, result)
	} else {
		renderCollectResult(label, result, plan.source, start)
	}
	return summary, incomplete
}

func renderCollectPreview(resourceLabel string, result *sync.PullResult) {
	failed := slices.Sorted(maps.Keys(result.Failed))
	width := ui.RowWidth(append(failed, result.Skipped...)...)
	fmt.Println()
	for _, name := range result.Skipped {
		reason := result.Warnings[name]
		if reason == "" {
			reason = "already exists in source " + ui.DimText("· use --force to overwrite")
		}
		ui.Row(ui.MarkWarn, name, reason, width)
	}
	for _, name := range failed {
		ui.Row(ui.MarkFail, name, result.Failed[name].Error(), width)
	}
	ui.Done(ui.MarkNone, "Would collect "+plural(len(result.Pulled), strings.TrimSuffix(resourceLabel, "s")), 0)
	ui.DryRun()
}

// collectIncompleteError is the error of a run that finished without some of
// its targets or items, or nil. The details are in the output already.
func collectIncompleteError(resourceLabel string, scanErrs, failed map[string]error) error {
	var parts []string
	if len(scanErrs) > 0 {
		names := slices.Sorted(maps.Keys(scanErrs))
		parts = append(parts, fmt.Sprintf("could not read %s: %s", plural(len(names), "target"), strings.Join(names, ", ")))
	}
	if len(failed) > 0 {
		names := slices.Sorted(maps.Keys(failed))
		parts = append(parts, fmt.Sprintf("%s failed to collect: %s", plural(len(names), strings.TrimSuffix(resourceLabel, "s")), strings.Join(names, ", ")))
	}
	if len(parts) == 0 {
		return nil
	}
	return errors.New(strings.Join(parts, "; "))
}

func displayLocalCollectItems(title string, items []collectDisplayItem) {
	fmt.Println(theme.Primary().Bold(true).Render(title))
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = item.Name
	}
	width := ui.RowWidth(names...)
	for _, item := range items {
		ui.Row(ui.MarkNone, item.Name, item.TargetName+ui.DimText(" · "+utils.FoldHomePath(item.Path)), width)
	}
}

func confirmCollect(resourceLabel string) (bool, error) {
	return ui.ConfirmAction(fmt.Sprintf("Collect these %s to source?", resourceLabel), false)
}

func renderCollectResult(resourceLabel string, result *sync.PullResult, source string, start time.Time) {
	var names []string
	names = append(names, result.Pulled...)
	names = append(names, result.Skipped...)
	for name := range result.Failed {
		names = append(names, name)
	}
	width := ui.RowWidth(names...)

	fmt.Println()
	for _, name := range result.Pulled {
		ui.Row(ui.MarkOK, name, "copied to source", width)
	}
	for _, name := range result.Skipped {
		reason := result.Warnings[name]
		if reason == "" {
			reason = "already exists in source " + ui.DimText("· use --force to overwrite")
		}
		ui.Row(ui.MarkWarn, name, reason, width)
	}
	for name, err := range result.Failed {
		ui.Row(ui.MarkFail, name, err.Error(), width)
	}

	mark, text := ui.MarkOK, "Collected "+plural(len(result.Pulled), strings.TrimSuffix(resourceLabel, "s"))
	if len(result.Skipped) > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d skipped", text, len(result.Skipped))
	}
	if len(result.Failed) > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d failed", text, len(result.Failed))
		if len(result.Pulled) == 0 {
			mark = ui.MarkFail
		}
	}
	fmt.Println()
	ui.Done(mark, text, time.Since(start))

	if len(result.Pulled) > 0 {
		showCollectNextSteps(resourceLabel, source)
	}
}

// collectOutputJSON converts a collect result to JSON and writes to stdout.
func collectOutputJSON(result *sync.PullResult, scanErrs map[string]error, dryRun bool, start time.Time, collectErr error) error {
	output := collectJSONOutput{
		DryRun:   dryRun,
		Duration: formatDuration(start),
		Failed:   make(map[string]string),
	}
	if result != nil {
		output.Pulled = result.Pulled
		output.Skipped = result.Skipped
		output.Warnings = result.Warnings
		for k, v := range result.Failed {
			output.Failed[k] = v.Error()
		}
	}
	if len(scanErrs) > 0 {
		output.ScanErrors = make(map[string]string, len(scanErrs))
		for name, err := range scanErrs {
			output.ScanErrors[name] = err.Error()
		}
	}
	return writeJSONResult(&output, collectErr)
}

func showCollectNextSteps(resourceLabel, source string) {
	syncCmd := "skillshare sync"
	if ui.ModeLabel == "project" {
		syncCmd += " -p"
	}
	if resourceLabel == "agents" {
		syncCmd += " agents"
	}
	next := []string{syncCmd, "link them into every target"}

	// commit works on the global source repository only
	gitDir := filepath.Join(source, ".git")
	if _, err := os.Stat(gitDir); err == nil && ui.ModeLabel != "project" {
		next = append(next, "skillshare commit", "save them in git")
	}
	ui.Next(next...)
}

func logCollectOp(cfgPath string, start time.Time, cmdErr error, summary collectLogSummary) {
	status := statusFromErr(cmdErr)
	if summary.Partial {
		status = "partial"
	}

	e := oplog.NewEntry("collect", status, time.Since(start))
	e.Args = map[string]any{
		"kind":    summary.Kind,
		"scope":   summary.Scope,
		"pulled":  summary.Pulled,
		"skipped": summary.Skipped,
		"failed":  summary.Failed,
		"dry_run": summary.DryRun,
		"force":   summary.Force,
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}
