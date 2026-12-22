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

// Ask each account or tool once, all together, and list its answer under every name using it.
func startDoctorAgentCLIs(cfg *config.Config, root string) <-chan []doctorAgentCLI {
	accounts := pluginAccounts(cfg)
	asks := map[string][]string{} // account or canonical tool -> names of the rows showing it
	for name, target := range cfg.Targets {
		project, _, _ := config.SplitProjectTarget(name)
		for _, tool := range config.ScanTools(name, target) {
			row, ask := name, config.CanonicalTargetName(tool)
			if target.ProjectRoot() != "" {
				row = config.ProjectTargetName(project, tool)
			} else if a, ok := accounts[name]; ok {
				ask, a.Agent = name, tool
				accounts[name] = a
			}
			asks[ask] = append(asks[ask], row)
		}
	}
	service := &plugin.Service{ProjectRoot: root, Accounts: accounts}
	done := make(chan []doctorAgentCLI, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), doctorPluginTimeout)
		defer cancel()
		found := map[string]doctorAgentCLI{} // by row name, so a repeated name is listed once
		var mu sync.Mutex
		var wg sync.WaitGroup
		for ask, names := range asks {
			wg.Go(func() {
				if version, installed, known := service.CLIVersion(ctx, ask); known {
					mu.Lock()
					defer mu.Unlock()
					for _, name := range names {
						found[name] = doctorAgentCLI{Target: name, Installed: installed, Version: version}
					}
				}
			})
		}
		wg.Wait()
		done <- slices.SortedFunc(maps.Values(found), func(a, b doctorAgentCLI) int { return cmp.Compare(a.Target, b.Target) })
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
