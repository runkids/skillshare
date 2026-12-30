package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

func runRoamPlugin(s *plugin.Service, o pluginOptions) error {
	r := o.request
	if s.ProjectRoot != "" || len(r.Targets) != 1 || r.Targets[0] != "pi-roam" || r.From != "" || r.All || r.Share || r.MachineLocal || r.AcceptNative || r.HerdrPanel || o.noPlace || o.force || o.skipAudit || o.acceptAudit || o.yes || o.auditThreshold != "" || o.revision != "" || r.SourceRef != "" || r.Entry != "" {
		return fmt.Errorf("use global mode with --target pi-roam alone and one exact argument; bulk, bypass and package flags are unavailable")
	}
	arg := r.Name
	if r.Action == "import" {
		arg = r.Plugin
	} else if r.Action == "add" {
		arg = r.Source
	}
	if (r.Action == "import" || r.Action == "add") && r.Name != "" || r.Action != "import" && r.Plugin != "" {
		return fmt.Errorf("use one Roam argument")
	}
	ctx := context.Background()
	inv, err := s.RoamList(ctx, false)
	if err != nil {
		return err
	}
	plan, err := inv.Plan(r.Action, arg)
	if err != nil {
		return err
	}
	read := r.Action == "list" || r.Action == "inspect" || r.Action == "check"
	if r.Action == "check" && !o.dryRun {
		inv, err = s.RoamList(ctx, true)
		if err != nil {
			return err
		}
	}
	if o.json {
		if !read && !o.dryRun {
			return fmt.Errorf("Roam writes require an interactive terminal; use --dry-run --json to preview")
		}
		if r.Action == "list" || r.Action == "check" {
			return writeJSON(inv)
		}
		return writeJSON(map[string]any{"plan": plan, "inventory": inv})
	}
	fmt.Printf("Pi Roam %s · %s · %s %s\n", inv.Version, inv.Instance, plan.Action, plan.Argument)
	if len(plan.Affected) > 0 {
		fmt.Println("Affected plugins:", strings.Join(plan.Affected, ", "))
	}
	if read || o.dryRun {
		printRoam(inv)
		return nil
	}
	if !runningInInteractiveTTY() || o.noTUI {
		return fmt.Errorf("Roam writes require an interactive terminal")
	}
	ok, err := ui.ConfirmAction("Apply this change to the default Pi Roam instance?", false)
	if err != nil || !ok {
		return err
	}
	start := time.Now()
	after, err := s.ApplyRoam(ctx, inv, plan)
	logPluginOperation(s, "pi-roam "+r.Action, err, start)
	if after.Instance != "" {
		printRoam(after)
		for _, previous := range inv.Sources {
			for _, current := range after.Sources {
				if current.Source == previous.Source {
					for _, change := range plugin.RoamChanges(inv, after, previous, current) {
						fmt.Println(change)
					}
				}
			}
		}
	}
	if err == nil && r.Action == "add" {
		fmt.Println("Review the installed source key, then run skillshare plugin import <key> --target pi-roam -g")
	}
	return err
}
func printRoam(inv plugin.RoamInventory) {
	for _, s := range inv.Sources {
		fmt.Printf("%s · %s · managed=%t · %s", s.Source, s.State.Kind, s.Managed, strings.Join(s.Plugins, ", "))
		if len(s.Changes) > 0 {
			fmt.Printf(" · %s", strings.Join(s.Changes, ", "))
		}
		if s.Running != nil {
			fmt.Printf(" %s %s", s.Running.Version, s.Running.Commit)
		}
		if s.Update != nil {
			fmt.Printf(" · %s", s.Update.Result.Kind)
		}
		fmt.Println()
	}
	for _, p := range inv.Plugins {
		state := "unavailable"
		if p.Switch != nil {
			state = p.Switch.Kind
			if state == "locked" {
				state = fmt.Sprintf("locked on=%t", p.Switch.On)
				if p.Switch.By != nil {
					state += " " + p.Switch.By.Kind
				}
			}
			if state == "free" {
				if p.Switch.On {
					state = "on"
				} else {
					state = "off"
				}
			}
		}
		fmt.Printf("  %s  %s  %s  %s\n", p.Name, p.Origin, p.State, state)
	}
}
