package main

import (
	"context"
	"fmt"

	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

// syncPluginsJSON is the plugins part of `sync --all --plugins --json`: the plan
// plugin sync reviewed, and what applying it did (absent on a dry run).
type syncPluginsJSON struct {
	Plan   *plugin.Plan   `json:"plan,omitempty"`
	Result *plugin.Result `json:"result,omitempty"`
	Error  string         `json:"error,omitempty"`
}

// runSyncPlugins is `sync plugins` with no target, run as the last step of
// `sync --all --plugins`. It never opens the plugin TUI and has no review prompt
// to answer: plugin sync applies the plan it just previewed. --force and --quiet
// do not apply to plugin sync and are ignored for this step.
func runSyncPlugins(mode runMode, dryRun, jsonOutput bool, preview *plugin.Plan) (*syncPluginsJSON, error) {
	// Earlier sync steps may have changed the config; apply only a fresh plan.
	if !dryRun {
		preview = nil
	}
	scope := "-g"
	if mode == modeProject {
		scope = "-p"
	}
	s, _, err := pluginContext([]string{scope})
	if err != nil {
		return &syncPluginsJSON{Error: err.Error()}, err
	}
	if !jsonOutput {
		ui.Section("Plugins")
		o := pluginOptions{sharedPlan: preview, request: plugin.Request{Action: "sync"}, noTUI: true, dryRun: dryRun}
		return nil, s.WithDiscoveryCache(func() error { return executePlugin(s, o) })
	}
	out := &syncPluginsJSON{}
	err = s.WithDiscoveryCache(func() error {
		ctx := context.Background()
		r := plugin.Request{Action: "sync"}
		p := preview
		var err error
		if p == nil {
			p, err = s.Preview(ctx, r)
		}
		if err != nil {
			return err
		}
		out.Plan = p
		if p.Blocked {
			return fmt.Errorf("plugin changes are blocked")
		}
		if dryRun {
			for _, c := range p.Changes {
				if c.Failed {
					return fmt.Errorf("some plugin changes failed")
				}
			}
			return nil
		}
		out.Result, err = applyPluginPlan(ctx, s, r, p.Revision)
		return err
	})
	if err != nil {
		out.Error = err.Error()
	}
	return out, err
}
