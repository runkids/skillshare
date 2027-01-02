package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"skillshare/internal/bundle"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

type pluginOptions struct {
	request                       plugin.Request
	json, dryRun, noTUI, noPlace  bool
	force, skipAudit, acceptAudit bool
	yes                           bool
	auditThreshold                string
	revision                      string
}

func parsePluginOptions(args []string) (pluginOptions, error) {
	o := pluginOptions{request: plugin.Request{Action: "list"}}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		o.request.Action = args[0]
		args = args[1:]
	}
	positional := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json":
			o.json = true
		case "--dry-run", "-n":
			o.dryRun = true
		case "--no-tui":
			o.noTUI = true
		case "--all", "-a":
			o.request.All = true
		case "--force", "-f":
			o.force = true
		case "--skip-audit":
			o.skipAudit = true
		case "--accept-audit":
			o.acceptAudit = true
		case "--yes", "-y":
			o.yes = true
		case "--share":
			o.request.Share = true
		case "--machine-local":
			o.request.MachineLocal = true
		case "--accept-native":
			o.request.AcceptNative = true
		case "--place":
			o.request.HerdrPanel = true
		case "--no-place":
			o.noPlace = true
		case "--target", "--from", "--plugin", "--name", "--revision", "--source-ref", "--entry", "--audit-threshold", "--threshold", "-T":
			if i+1 == len(args) {
				return o, fmt.Errorf("%s requires a value", a)
			}
			i++
			v := args[i]
			if v == "" || strings.HasPrefix(v, "--") {
				return o, fmt.Errorf("%s requires a value", a)
			}
			switch a {
			case "--target":
				o.request.Targets = append(o.request.Targets, config.SupportedTargetName(plugin.NormalizeTarget(v), plugin.Targets))
			case "--from":
				o.request.From = config.SupportedTargetName(plugin.NormalizeTarget(v), plugin.Targets)
			case "--plugin":
				o.request.Plugin = v
			case "--name":
				o.request.Name = v
			case "--entry":
				o.request.Entry = v
			case "--source-ref":
				o.request.SourceRef = v
			case "--revision":
				o.revision = v
			case "--audit-threshold", "--threshold", "-T":
				t, err := normalizeInstallAuditThreshold(v)
				if err != nil {
					return o, err
				}
				o.auditThreshold = t
			}
		default:
			if strings.HasPrefix(a, "-") || positional != "" {
				return o, fmt.Errorf("unknown plugin argument %q", a)
			}
			positional = a
		}
	}
	if o.noPlace && (o.request.Action != "add" || o.request.HerdrPanel) {
		return o, fmt.Errorf("--no-place is only for add, without --place")
	}
	if (o.force || o.skipAudit || o.auditThreshold != "") && o.request.Action != "update" && o.request.Action != "remove" {
		return o, fmt.Errorf("--force, --skip-audit and --audit-threshold are only supported for update or remove")
	}
	if (o.acceptAudit || o.yes) && o.request.Action != "update" {
		return o, fmt.Errorf("--accept-audit and --yes are only supported for update")
	}
	// Bundle commands return before the plugin service validates the request.
	if o.request.MachineLocal && o.request.Action != "enable" && o.request.Action != "disable" {
		return o, fmt.Errorf("--machine-local is only supported for enable or disable")
	}
	// A Herdr mod's panel goes into the layout in use when the mod can show one.
	o.request.HerdrAuto = o.request.Action == "add" && !o.noPlace
	switch o.request.Action {
	case "add", "discover":
		o.request.Source = positional
	case "import":
		o.request.Plugin = positional
	case "prune":
		r := o.request
		if positional != "" || r.Name != "" || r.Plugin != "" || r.From != "" || r.Entry != "" || r.SourceRef != "" || r.All || r.HerdrPanel || o.noPlace || o.revision != "" {
			return o, fmt.Errorf("prune takes only --target, --dry-run, --json and --no-tui")
		}
		if len(r.Targets) > 1 {
			return o, fmt.Errorf("prune takes one target, omp or an OMP account; without one it covers the unused plugin copies of every tool")
		}
		if len(r.Targets) == 1 {
			target := r.Targets[0]
			builtinOther := slices.ContainsFunc(plugin.TargetDefinitions(), func(d plugin.TargetDefinition) bool {
				return d.Target == target && target != "omp"
			})
			if target == "" || builtinOther {
				return o, fmt.Errorf("prune takes one target, omp or an OMP account; without one it covers the unused plugin copies of every tool")
			}
		}
	case "retry", "list", "sync", "check", "inspect", "unimport", "remove", "update", "enable", "disable":
		if positional != "" {
			if o.request.Name != "" {
				return o, fmt.Errorf("specify one package name")
			}
			o.request.Name = positional
		}
	default:
		return o, fmt.Errorf("unknown plugin command %q; run skillshare plugin --help", o.request.Action)
	}
	if o.request.All {
		if o.request.Action != "update" {
			return o, fmt.Errorf("--all is only supported for update")
		}
		if o.request.Name != "" {
			return o, fmt.Errorf("--all cannot be combined with a package name")
		}
		if o.request.SourceRef != "" {
			return o, fmt.Errorf("--source-ref cannot be combined with --all")
		}
	}
	return o, nil
}

// pluginAccounts are the configured targets that are another config directory of an
// Agent, such as a second Claude account. They are plugin targets of their own.
func pluginAccounts(cfg *config.Config) map[string]plugin.Account {
	accounts := map[string]plugin.Account{}
	for name, target := range cfg.Targets {
		if target.Agent != "" && target.ConfigDir != "" {
			accounts[name] = plugin.Account{Agent: target.Agent, Dir: target.ConfigDir, CLI: target.CLI, DataDir: target.DataDir}
		}
	}
	return accounts
}

func pluginContext(args []string) (*plugin.Service, []string, error) {
	mode, rest, err := parseModeArgs(args, "--target", "--from", "--plugin", "--name", "--revision", "--source-ref", "--entry", "--audit-threshold", "--threshold", "-T")
	if err != nil {
		return nil, nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, nil, err
	}
	if mode == modeAuto {
		mode = modeGlobal
		if projectConfigExists(cwd) {
			mode = modeProject
		}
	}
	s := &plugin.Service{ConfigPath: config.ConfigPath(), StateDir: config.StateDir()}
	if mode == modeProject {
		s.ConfigPath = config.ProjectConfigPath(cwd)
		s.ProjectRoot = cwd
	} else if slices.Contains(rest, "pi-roam") {
		if _, err := os.Stat(s.ConfigPath); err == nil {
			cfg, err := config.LoadReadOnlyPath(s.ConfigPath)
			if err != nil {
				return nil, nil, err
			}
			s.Accounts = pluginAccounts(cfg)
		} else if !os.IsNotExist(err) {
			return nil, nil, err
		}
	} else if cfg, err := loadGlobalConfigIfAny(); err != nil {
		return nil, nil, err
	} else if cfg != nil {
		s.Accounts = pluginAccounts(cfg)
	}
	applyModeLabel(mode)
	return s, rest, nil
}

func cmdPlugin(args []string) error {
	err := runPluginCommand(args)
	if errors.Is(err, errMCPCancelled) {
		return nil
	}
	// With --json every failure is a JSON object on stdout, unless the plan or
	// result was already written there.
	var silent *jsonSilentError
	if err != nil && isStructuredOutput(args) && !errors.As(err, &silent) {
		return writeJSONError(err)
	}
	return err
}

func runPluginCommand(args []string) error {
	if wantsHelp(args) {
		printPluginHelp()
		return nil
	}
	if isUnpack, unpackArgs := isPluginUnpackInvocation(args); isUnpack {
		return runPluginUnpack(unpackArgs)
	}
	s, rest, err := pluginContext(args)
	if err != nil {
		return err
	}
	o, err := parsePluginOptions(rest)
	if err != nil {
		return err
	}
	if slices.Contains(o.request.Targets, "pi-roam") || o.request.From == "pi-roam" {
		return runRoamPlugin(s, o)
	}
	if o.request.Action == "retry" {
		return fmt.Errorf("retry requires --target pi-roam")
	}
	if o.request.Action == "sync" && s.ProjectRoot != "" {
		if err := prepareProject(s.ProjectRoot, o.json, !o.dryRun); err != nil {
			return err
		}
	}
	interactive := mcpInteractive(mcpOptions{json: o.json, noTUI: o.noTUI})
	isBundleTarget, _ := pluginBundleTarget(s, bundleServiceFromPluginService(s), o.request)
	if interactive && !o.dryRun && !isBundleTarget {
		if o.request.Action == "list" {
			return runPluginManager(s)
		}
		if o.request.Action == "add" || o.request.Action == "import" || o.request.Action == "unimport" || o.request.Action == "remove" || o.request.Action == "update" || o.request.Action == "enable" || o.request.Action == "disable" || o.request.Action == "sync" {
			return pluginWizard(s, o)
		}
	}
	return s.WithDiscoveryCache(func() error { return executePlugin(s, o) })
}

func pluginBundleTarget(s *plugin.Service, bundles *bundle.Service, r plugin.Request) (bool, error) {
	if r.Name == "" {
		return false, nil
	}
	has, err := bundles.HasBundle(r.Name)
	if err != nil || !has || len(r.Targets) == 0 || (r.Action != "update" && r.Action != "check") {
		return has, err
	}
	inv, err := s.Packages()
	if err != nil {
		return false, err
	}
	// Removing a native plugin from its last target leaves an entry with no bindings.
	return len(inv.Packages[r.Name].Bindings) == 0, nil
}

func executePlugin(s *plugin.Service, o pluginOptions) error {
	ctx := context.Background()
	r := o.request
	bundleSvc := bundleServiceFromPluginService(s)
	// check and update include the unpacked bundles. An invalid bundles: entry or
	// an unreadable state file fails them here, instead of the bundle branches
	// below skipping the bundles.
	var namedBundle bool
	if r.Action == "check" || r.Action == "update" {
		_, err := bundleSvc.List()
		if err != nil {
			return fmt.Errorf("unpacked plugin bundles: %w", err)
		}
		// A targeted revision belongs to the native preview, even after removal.
		if len(r.Targets) == 0 || o.revision == "" {
			namedBundle, err = pluginBundleTarget(s, bundleSvc, r)
			if err != nil {
				return err
			}
		}
	}
	switch r.Action {
	case "discover":
		d, err := s.Discover(ctx, r.Source, r.SourceRef, r.Entry)
		if err != nil {
			return err
		}
		if o.json {
			return json.NewEncoder(os.Stdout).Encode(d)
		}
		printPluginDiscovery(d)
		if bd, bErr := bundleSvc.Discover(ctx, r.Source, r.SourceRef); bErr == nil {
			var unpackable []string
			for _, p := range bd.Plugins {
				if p.Problem == "" {
					unpackable = append(unpackable, fmt.Sprintf("%s (%d skills, %d MCP)", p.Name, len(p.Skills), len(p.MCPServers)))
				}
			}
			if len(unpackable) > 0 {
				ui.Note("Unpackable Agent Plugins: " + strings.Join(unpackable, ", "))
				ui.Next("skillshare plugin unpack "+r.Source, "unpack selected skills and MCP servers")
			}
		}
		return nil
	case "prune":
		return prunePlugins(ctx, s, o)
	case "list", "inspect":
		inventory, err := s.Inventory(ctx)
		if err != nil {
			return err
		}
		bundles, bundleErr := bundleSvc.List()
		if bundleErr != nil {
			// Native plugins still list; the broken bundles: entry is named, not hidden.
			fmt.Fprintf(os.Stderr, "Warning: unpacked plugin bundles: %v\n", bundleErr)
			bundles = nil
		}
		if r.Name != "" {
			p, ok := inventory.Packages[r.Name]
			if !ok {
				if it, bErr := bundleSvc.Inspect(r.Name); bErr == nil {
					if o.json {
						return json.NewEncoder(os.Stdout).Encode(it)
					}
					printBundleInspect(it)
					return nil
				}
				return fmt.Errorf("plugin package %q not found", r.Name)
			}
			inventory.Packages = map[string]plugin.Package{r.Name: p}
			bundles = nil
		}
		if o.json {
			if len(bundles) == 0 {
				return json.NewEncoder(os.Stdout).Encode(inventory)
			}
			return json.NewEncoder(os.Stdout).Encode(struct {
				TargetDefinitions []plugin.TargetDefinition `json:"targetDefinitions"`
				Packages          map[string]plugin.Package `json:"packages"`
				Hosts             []plugin.Host             `json:"hosts"`
				Bundles           []bundle.ListItem         `json:"bundles,omitempty"`
			}{
				TargetDefinitions: inventory.TargetDefinitions,
				Packages:          inventory.Packages,
				Hosts:             inventory.Hosts,
				Bundles:           bundles,
			})
		}
		width := ui.RowWidth(slices.Collect(maps.Keys(inventory.Packages))...)
		for _, name := range slices.Sorted(maps.Keys(inventory.Packages)) {
			p := inventory.Packages[name]
			if len(p.Bindings) == 0 {
				ui.Row(ui.MarkNone, name, "no targets"+ui.DimText(" · "+p.Source), width)
			}
			for _, definition := range inventory.TargetDefinitions {
				target := definition.Target
				if b, ok := p.Bindings[target]; ok {
					mark, state := ui.MarkWarn, "not installed"
					for _, h := range inventory.Hosts {
						if h.Target != target {
							continue
						}
						if h.Error != "" {
							mark, state = ui.MarkFail, h.Error
						}
						for _, i := range h.Installed {
							if i.ID == b.ID {
								mark, state = ui.MarkOK, "registered (loading unverified)"
								if i.EnabledKnown && !i.Enabled {
									mark, state = ui.MarkNone, "disabled"
								}
							}
						}
					}
					if b.ImportRetained {
						mark, state = ui.MarkWarn, "shared recipe changed; local import retained"
					}
					if b.RefChanged {
						mark, state = ui.MarkWarn, "shared ref changed; sync to reconcile"
					}
					if b.Pending != "" {
						mark, state = ui.MarkWarn, "pending "+b.Pending
					}
					if b.Imported && b.ID == "" {
						mark, state = ui.MarkWarn, "Import required on this machine"
						if b.Native != "" {
							mark, state = ui.MarkWarn, "native install required; run skillshare plugin sync"
						}
					}
					if b.Cleanup {
						mark, state = ui.MarkWarn, "local cleanup required"
					}
					if b.ContextChanged {
						mark, state = ui.MarkWarn, "native account changed; restore its previous settings to resolve local state"
					}
					if b.MachineLocal {
						word := "disabled"
						if b.Selected() {
							word = "enabled"
						}
						state += " · " + word + " on this machine only"
					}
					id := b.ID
					if id == "" {
						id = b.Native
					}
					ui.Row(mark, name, target+" · "+state+ui.DimText(" · "+id), width)
				}
			}
		}
		for _, h := range inventory.Hosts {
			if h.Error != "" {
				ui.Warning("%s: %s", h.Target, h.Error)
			}
		}
		if len(bundles) > 0 {
			printBundleList(bundles)
		}
		if len(inventory.Packages) == 0 && len(bundles) == 0 {
			fmt.Println()
			ui.Done(ui.MarkNone, "No plugins managed yet", 0)
			ui.Next("skillshare plugin add", "add one", "skillshare plugin unpack", "unpack a plugin into skills and MCP servers")
		}
		return nil
	case "check":
		if r.Name != "" {
			if namedBundle {
				results, err := bundleSvc.Check(ctx, r.Name)
				if err != nil {
					return err
				}
				if o.json {
					return json.NewEncoder(os.Stdout).Encode(map[string]any{"bundles": results})
				}
				printBundleCheckResults(results)
				return nil
			}
		} else if bundles, bErr := bundleSvc.List(); bErr == nil && len(bundles) > 0 {
			bResults, bCheckErr := bundleSvc.Check(ctx)
			if bCheckErr != nil {
				return bCheckErr
			}
			p, pErr := s.Preview(ctx, r)
			if pErr != nil {
				return pErr
			}
			if o.json {
				if err := json.NewEncoder(os.Stdout).Encode(struct {
					*plugin.Plan
					Bundles []bundle.CheckResult `json:"bundles,omitempty"`
				}{Plan: p, Bundles: bResults}); err != nil {
					return err
				}
			} else {
				if len(p.Changes) > 0 {
					printPluginPlan(p)
				}
				ui.Section("Unpacked plugins (bundles)")
				printBundleCheckResults(bResults)
			}
			if slices.ContainsFunc(bResults, func(b bundle.CheckResult) bool { return b.Status == "error" }) {
				return pluginJSONWritten(o, fmt.Errorf("some unpacked plugins could not be checked"))
			}
			return pluginJSONWritten(o, pluginPlanError(p))
		}
	case "update":
		if r.Name != "" {
			if namedBundle {
				start := time.Now()
				results, err := updateBundlesConfirming(ctx, bundleSvc, o.json, bundle.UpdateOptions{
					Names:          []string{r.Name},
					SourceRef:      r.SourceRef,
					DryRun:         o.dryRun,
					Force:          o.force,
					SkipAudit:      o.skipAudit,
					AcceptAudit:    o.acceptAudit,
					ConfirmMCP:     o.yes,
					AuditThreshold: o.auditThreshold,
				})
				if !o.dryRun {
					_ = oplog.Write(s.ConfigPath, oplog.OpsFile, oplog.NewEntry("plugin update", statusFromErr(err), time.Since(start)))
				}
				if err != nil {
					return err
				}
				if o.json {
					if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"bundles": results}); err != nil {
						return err
					}
					// A bundle that did not update still fails the command, after its JSON.
					return pluginJSONWritten(o, bundleUpdateFailure(results))
				}
				printBundleUpdateResults(results, o.dryRun)
				if o.dryRun {
					fmt.Println()
					ui.DryRun()
				}
				if err := bundleUpdateFailure(results); err != nil {
					return err
				}
				return nil
			}
		} else if r.All {
			if bundles, bErr := bundleSvc.List(); bErr == nil && len(bundles) > 0 {
				packages, packagesErr := s.BoundPackages(ctx)
				hasNative := packagesErr == nil && len(packages) > 0
				if !hasNative {
					start := time.Now()
					results, err := updateBundlesConfirming(ctx, bundleSvc, o.json, bundle.UpdateOptions{
						All:            true,
						DryRun:         o.dryRun,
						Force:          o.force,
						SkipAudit:      o.skipAudit,
						AcceptAudit:    o.acceptAudit,
						ConfirmMCP:     o.yes,
						AuditThreshold: o.auditThreshold,
					})
					if !o.dryRun {
						_ = oplog.Write(s.ConfigPath, oplog.OpsFile, oplog.NewEntry("plugin update", statusFromErr(err), time.Since(start)))
					}
					if err != nil {
						return err
					}
					if o.json {
						if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"bundles": results}); err != nil {
							return err
						}
						// A bundle that did not update still fails the command, after its JSON.
						return pluginJSONWritten(o, bundleUpdateFailure(results))
					}
					printBundleUpdateResults(results, o.dryRun)
					if o.dryRun {
						fmt.Println()
						ui.DryRun()
					}
					if err := bundleUpdateFailure(results); err != nil {
						return err
					}
					return nil
				}
			}
		}
	case "remove":
		if r.Name != "" && len(r.Targets) == 0 {
			if has, _ := bundleSvc.HasBundle(r.Name); has {
				packages, err := s.BoundPackagesFor(ctx, r)
				if err != nil {
					return err
				}
				if packages[r.Name].Source == "" && len(packages[r.Name].Bindings) == 0 {
					start := time.Now()
					release, err := lockBundleProject(bundleSvc, o.dryRun, o.json)
					if err != nil {
						logPluginOperation(s, "remove", err, start)
						return err
					}
					defer release()
					res, err := bundleSvc.Remove(r.Name, o.dryRun, o.force)
					if !o.dryRun {
						_ = oplog.Write(s.ConfigPath, oplog.OpsFile, oplog.NewEntry("plugin remove", statusFromErr(err), time.Since(start)))
					}
					if err != nil {
						return err
					}
					if o.json {
						return json.NewEncoder(os.Stdout).Encode(res)
					}
					printBundleRemoveResult(res)
					return nil
				}
			}
		}
	}
	// updateBundles runs `update --all` for unpacked bundles alongside native
	// plugins. It runs only after the native preview and the --revision check
	// pass, so a stale revision or a failed preview leaves the bundles
	// untouched. A real run updates them after Apply: writing config.yaml
	// first would change the revision Apply verifies.
	var bundleUpdateAll []bundle.UpdateResult
	var bundleUpdateErr error
	updateBundles := func() {
		if r.Action != "update" || !r.All {
			return
		}
		if bundles, bErr := bundleSvc.List(); bErr == nil && len(bundles) > 0 {
			bundleUpdateAll, bundleUpdateErr = updateBundlesConfirming(ctx, bundleSvc, o.json, bundle.UpdateOptions{
				All:            true,
				DryRun:         o.dryRun,
				Force:          o.force,
				SkipAudit:      o.skipAudit,
				AcceptAudit:    o.acceptAudit,
				ConfirmMCP:     o.yes,
				AuditThreshold: o.auditThreshold,
			})
		}
	}
	p, err := s.Preview(ctx, r)
	if err != nil {
		return err
	}
	if o.revision != "" && o.revision != p.Revision {
		return fmt.Errorf("plugin state changed; preview again")
	}
	if o.dryRun || r.Action == "check" {
		if o.dryRun {
			updateBundles()
			if bundleUpdateErr == nil {
				bundleUpdateErr = bundleUpdateFailure(bundleUpdateAll)
			}
		}
		if o.json {
			if len(bundleUpdateAll) > 0 {
				err = json.NewEncoder(os.Stdout).Encode(struct {
					*plugin.Plan
					Bundles []bundle.UpdateResult `json:"bundles,omitempty"`
				}{Plan: p, Bundles: bundleUpdateAll})
			} else {
				err = json.NewEncoder(os.Stdout).Encode(p)
			}
		} else {
			printPluginPlan(p)
			if len(bundleUpdateAll) > 0 {
				ui.Section("Unpacked plugins (bundles)")
				printBundleUpdateResults(bundleUpdateAll, o.dryRun)
			}
			if o.dryRun {
				fmt.Println()
				ui.DryRun()
			}
		}
		if err != nil {
			return err
		}
		if bundleUpdateErr != nil {
			return pluginJSONWritten(o, bundleUpdateErr)
		}
		return pluginJSONWritten(o, pluginPlanError(p))
	}
	if p.Blocked && !o.json {
		// Say which targets block and why; applying would only say that something does.
		printPluginPlan(p)
		return fmt.Errorf("plugin changes are blocked")
	}
	start := time.Now()
	result, err := s.Apply(ctx, r, p.Revision)
	updateBundles()
	if err == nil {
		err = bundleUpdateErr
	}
	if err == nil {
		err = bundleUpdateFailure(bundleUpdateAll)
	}
	logPluginOperation(s, r.Action, err, start)
	if result != nil {
		if o.json {
			if len(bundleUpdateAll) > 0 {
				if outErr := json.NewEncoder(os.Stdout).Encode(struct {
					*plugin.Result
					Bundles []bundle.UpdateResult `json:"bundles,omitempty"`
				}{Result: result, Bundles: bundleUpdateAll}); outErr != nil {
					return outErr
				}
			} else if outErr := json.NewEncoder(os.Stdout).Encode(result); outErr != nil {
				return outErr
			}
		} else {
			names := make([]string, len(result.Results))
			for i, r := range result.Results {
				names[i] = r.Name
			}
			width := ui.RowWidth(names...)
			for _, r := range result.Results {
				if r.MessageKey == plugin.SkipCLIMissingKey {
					continue
				}
				mark := ui.MarkNone
				switch r.Status {
				case "installed", "saved":
					mark = ui.MarkOK
				case "skipped":
					mark = ui.MarkWarn
				case "failed":
					mark = ui.MarkFail
				}
				ui.Row(mark, r.Name, pluginTargetLabel(r.Target)+" · "+r.Status, width)
				if r.Message != "" {
					ui.Note(r.Message)
				}
				for _, c := range p.Changes {
					if r.Status == "installed" && c.Name == r.Name && c.Target == r.Target {
						noteAddedComponents(c)
					}
				}
			}
			printPluginSkippedTargets(result.SkippedTargets)
			if len(bundleUpdateAll) > 0 {
				ui.Section("Unpacked plugins (bundles)")
				printBundleUpdateResults(bundleUpdateAll, false)
			}
		}
		return pluginJSONWritten(o, err)
	}
	if len(bundleUpdateAll) > 0 {
		if o.json {
			if outErr := json.NewEncoder(os.Stdout).Encode(map[string]any{"bundles": bundleUpdateAll}); outErr != nil {
				return outErr
			}
		} else {
			ui.Section("Unpacked plugins (bundles)")
			printBundleUpdateResults(bundleUpdateAll, false)
		}
		return pluginJSONWritten(o, err)
	}
	return err
}

func pluginPlanError(p *plugin.Plan) error {
	if p.Blocked {
		return fmt.Errorf("plugin changes are blocked")
	}
	for _, c := range p.Changes {
		if c.Failed {
			return fmt.Errorf("some plugin changes failed")
		}
	}
	return nil
}

// pluginJSONWritten keeps an error from adding a line after the plan or result
// written with --json; the error goes to stderr, since an apply can stop for a
// reason no result names.
func pluginJSONWritten(o pluginOptions, err error) error {
	if err != nil && o.json {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		return &jsonSilentError{cause: err}
	}
	return err
}

// applyPluginPlan applies a previewed plan and records it in the operation log.
func applyPluginPlan(ctx context.Context, s *plugin.Service, r plugin.Request, revision string) (*plugin.Result, error) {
	start := time.Now()
	result, err := s.Apply(ctx, r, revision)
	logPluginOperation(s, r.Action, err, start)
	return result, err
}

// logPluginOperation records a plugin command in the operation log. update
// --all calls it itself after updating unpacked bundles, so their failures
// count toward the logged status.
func logPluginOperation(s *plugin.Service, action string, err error, start time.Time) {
	entry := oplog.NewEntry("plugin "+action, statusFromErr(err), time.Since(start))
	if logErr := oplog.Write(s.ConfigPath, oplog.OpsFile, entry); logErr != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not write plugin operation log")
	}
}

func noteAddedComponents(c plugin.Change) {
	if len(c.AddedComponents) > 0 {
		ui.Note("new since the installed version: " + strings.Join(c.AddedComponents, ", "))
	}
}

// printPluginPlan prints one row per change, marking blocked ones as
// failures, with what each includes and why beneath.
func printPluginPlan(p *plugin.Plan) {
	names := make([]string, 0, len(p.Changes))
	for _, c := range p.Changes {
		if c.MessageKey != plugin.SkipCLIMissingKey {
			names = append(names, c.Name)
		}
	}
	width := ui.RowWidth(names...)
	for _, c := range p.Changes {
		if c.MessageKey == plugin.SkipCLIMissingKey {
			continue
		}
		mark := ui.MarkNone
		action := c.Action
		if c.Action == "blocked" || c.Failed {
			mark = ui.MarkFail
		}
		if c.Failed {
			action = "failed"
		}
		value := pluginTargetLabel(c.Target) + " · " + action
		if c.ID != "" {
			value += ui.DimText(" · " + c.ID)
		}
		ui.Row(mark, c.Name, value, width)
		if len(c.Components) > 0 {
			ui.Note("includes " + strings.Join(c.Components, ", "))
		}
		noteAddedComponents(c)
		if c.Message != "" {
			ui.Note(c.Message)
		}
	}
	if h := p.HerdrPanel; h != nil {
		if h.Clone {
			ui.Note("Herdr layout: copy " + h.From + " (Herdr replaces its own layouts) as " + h.Name + ", add the panel there and switch to it")
		} else if h.Switch {
			ui.Note("Herdr layout: add the panel to " + h.Name + ", the copy of " + h.From + " Skillshare made, and switch to it")
		} else {
			ui.Note("Herdr layout: add the panel to " + h.Name + "; the window stays on it")
		}
	}
	if p.HerdrNote != "" {
		ui.Note(p.HerdrNote)
	}
	printPluginSkippedTargets(p.SkippedTargets)
	ui.Note("revision " + p.Revision)
}

// printPluginSkippedTargets names the Agents a sync left alone because their CLI is
// not installed here: one line per Agent, however many packages are bound to it.
func printPluginSkippedTargets(targets []string) {
	for _, target := range targets {
		ui.Warning("skipped: %s (not installed here)", target)
	}
}

// pluginTargetLabel names package-level changes, which apply to Skillshare rather than an Agent.
func pluginTargetLabel(target string) string {
	if target == "" {
		return "skillshare"
	}
	return target
}
