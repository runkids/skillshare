package main

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sync"

	"skillshare/internal/config"
	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

type doctorAgentCLI struct {
	Target    string `json:"target"`
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
}

// Start all version reads together, preserving target order regardless of response time.
func startDoctorAgentCLIs(cfg *config.Config, root string) <-chan []doctorAgentCLI {
	accounts := pluginAccounts(cfg)
	for name, a := range accounts {
		a.Agent = config.ScanAgent(name, cfg.Targets[name])
		accounts[name] = a
	}
	service := &plugin.Service{ProjectRoot: root, Accounts: accounts}
	names := slices.Sorted(maps.Keys(cfg.Targets))
	done := make(chan []doctorAgentCLI, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), doctorPluginTimeout)
		defer cancel()
		rows := make([]doctorAgentCLI, len(names))
		var wg sync.WaitGroup
		for i, name := range names {
			wg.Go(func() {
				target := name
				if _, ok := accounts[name]; !ok {
					target = config.CanonicalTargetName(name)
				}
				if version, installed, known := service.CLIVersion(ctx, target); known {
					rows[i] = doctorAgentCLI{Target: name, Installed: installed, Version: version}
				}
			})
		}
		wg.Wait()
		done <- slices.DeleteFunc(rows, func(row doctorAgentCLI) bool { return row.Target == "" })
	}()
	return done
}

func printDoctorAgentCLIs(rows []doctorAgentCLI) {
	if len(rows) == 0 {
		return
	}
	ui.Section("Agent CLIs")
	width := 0
	for _, row := range rows {
		width = max(width, ui.RowWidth(row.Target))
	}
	for _, row := range rows {
		value := cmp.Or(row.Version, "version unknown")
		if !row.Installed {
			value = "not installed"
		}
		ui.Row(ui.MarkNone, row.Target, value, width)
	}
}
