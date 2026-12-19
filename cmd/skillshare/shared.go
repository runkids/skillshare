package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/shared"
	"skillshare/internal/ui"
)

func cmdShared(args []string) error {
	if wantsHelp(args) || len(args) == 0 {
		printHelp("skillshare shared <command> [-g]", "Manage .skillshare.json at the global Git root.",
			helpGroup{title: "Commands", rows: []helpRow{
				{"list [--json]", "Show shared definitions and their status on this machine"},
				{"publish KIND NAME", "Share an existing local definition"},
				{"disable KIND NAME", "Stop applying this definition on this machine"},
				{"enable KIND NAME", "Resume applying this definition on this machine"},
				{"review KIND NAME", "Inspect and approve this revision for the next sync"},
			}},
			helpGroup{title: "Kinds", rows: []helpRow{{"extras, mcp, hooks, plugins", "Use the name shown by shared list"}}},
			helpExamples(helpRow{"skillshare shared publish extras rules -g", "Share an existing extra"}, helpRow{"skillshare shared review mcp docs -g", "Review a server"}))
		return nil
	}
	mode, rest, err := parseModeArgs(args)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if resolveAutoMode(mode, cwd) == modeProject {
		return fmt.Errorf("shared is global only, use -g")
	}
	cfg, err := config.LoadReadOnly()
	if err != nil {
		return err
	}
	if slices.Equal(rest, []string{"list"}) || slices.Equal(rest, []string{"list", "--json"}) {
		entries, err := shared.List(cfg)
		if len(rest) == 2 {
			if err != nil {
				return writeJSONError(err)
			}
			return writeJSON(entries)
		}
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			ui.Note("No shared definitions")
		}
		for _, entry := range entries {
			ui.Row(ui.MarkNone, entry.Kind+" "+entry.Name, entry.Status, 24)
		}
		return nil
	}
	if len(rest) != 3 || !slices.Contains([]string{"publish", "disable", "enable", "review"}, rest[0]) || strings.HasPrefix(rest[2], "-") {
		return fmt.Errorf("expected shared list or shared <publish|disable|enable|review> KIND NAME")
	}
	action, kind, name := rest[0], rest[1], rest[2]
	start := time.Now()
	changed, err := shared.Change(cfg, action, kind, name, func(raw json.RawMessage) (bool, error) {
		data, err := json.MarshalIndent(raw, "", "  ")
		if err != nil {
			return false, err
		}
		// Show otherwise invisible formatting characters (including bidi controls).
		var preview strings.Builder
		for _, r := range string(data) {
			if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) {
				fmt.Fprintf(&preview, "%+q", r)
			} else {
				preview.WriteRune(r)
			}
		}
		fmt.Println(preview.String())
		if !runningInInteractiveTTY() {
			return false, fmt.Errorf("approval requires an interactive terminal")
		}
		return ui.ConfirmAction("Approve this definition for the next global sync?", false)
	})
	if err == nil && !changed {
		ui.Cancelled("approved")
		return nil
	}
	e := oplog.NewEntry("shared "+action, statusFromErr(err), time.Since(start))
	e.Args = map[string]any{"kind": kind, "name": name}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
	if err == nil {
		ui.Row(ui.MarkOK, kind+" "+name, "saved", 24)
		ui.Next("skillshare sync -g", "refresh local definitions")
	}
	return err
}

func refreshSharedNative(kind string, dryRun, jsonOutput bool, preflight func([]byte) error) error {
	cfg, err := config.LoadReadOnly()
	if err != nil {
		return err
	}
	notes, err := shared.ReconcileNative(cfg, dryRun, kind, preflight)
	if err != nil {
		return err
	}
	for _, n := range notes {
		if jsonOutput {
			fmt.Fprintln(os.Stderr, n)
		} else {
			ui.Note(n)
		}
	}
	return err
}
