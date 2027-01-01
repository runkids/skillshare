package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/bundle"
	"skillshare/internal/config"
	"skillshare/internal/mcp"
	"skillshare/internal/oplog"
	"skillshare/internal/plugin"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
)

type pluginUnpackOptions struct {
	source         string
	sourceRef      string
	plugin         string
	name           string
	into           string
	includeSkills  []string
	excludeSkills  []string
	allSkills      bool
	noSkills       bool
	includeMCP     []string
	excludeMCP     []string
	allMCP         bool
	noMCP          bool
	mcpTargets     []string
	dryRun         bool
	force          bool
	skipAudit      bool
	acceptAudit    bool
	yes            bool
	auditThreshold string
	json           bool
	noTUI          bool
}

func splitCSV(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parsePluginUnpackOptions(args []string) (pluginUnpackOptions, error) {
	var o pluginUnpackOptions
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json":
			o.json = true
		case "--dry-run", "-n":
			o.dryRun = true
		case "--force", "-f":
			o.force = true
		case "--skip-audit":
			o.skipAudit = true
		case "--accept-audit":
			o.acceptAudit = true
		case "--yes", "-y":
			o.yes = true
		case "--no-tui":
			o.noTUI = true
		case "--all-skills":
			o.allSkills = true
		case "--no-skills":
			o.noSkills = true
		case "--all-mcp":
			o.allMCP = true
		case "--no-mcp":
			o.noMCP = true
		case "--plugin", "--name", "--source-ref", "--into",
			"--skills", "--include-skills", "--exclude-skills",
			"--mcp", "--include-mcp", "--exclude-mcp",
			"--target", "--mcp-target",
			"--audit-threshold", "--threshold", "-T":
			if i+1 == len(args) {
				return o, fmt.Errorf("%s requires a value", a)
			}
			i++
			v := args[i]
			if v == "" || strings.HasPrefix(v, "--") {
				return o, fmt.Errorf("%s requires a value", a)
			}
			switch a {
			case "--plugin":
				o.plugin = v
			case "--name":
				o.name = v
			case "--source-ref":
				o.sourceRef = v
			case "--into":
				o.into = v
			case "--skills", "--include-skills":
				o.includeSkills = append(o.includeSkills, splitCSV(v)...)
			case "--exclude-skills":
				o.excludeSkills = append(o.excludeSkills, splitCSV(v)...)
			case "--mcp", "--include-mcp":
				o.includeMCP = append(o.includeMCP, splitCSV(v)...)
			case "--exclude-mcp":
				o.excludeMCP = append(o.excludeMCP, splitCSV(v)...)
			case "--target", "--mcp-target":
				for _, t := range splitCSV(v) {
					o.mcpTargets = append(o.mcpTargets, mcpClientName(t))
				}
			case "--audit-threshold", "--threshold", "-T":
				t, err := normalizeInstallAuditThreshold(v)
				if err != nil {
					return o, err
				}
				o.auditThreshold = t
			}
		default:
			if strings.HasPrefix(a, "-") || o.source != "" {
				return o, fmt.Errorf("unknown plugin unpack argument %q", a)
			}
			o.source = a
		}
	}

	if o.source == "" {
		return o, fmt.Errorf("plugin unpack requires a source (owner/repo, HTTPS Git URL, or local directory)")
	}
	skillModes := 0
	if len(o.includeSkills) > 0 {
		skillModes++
	}
	if len(o.excludeSkills) > 0 {
		skillModes++
	}
	if o.allSkills {
		skillModes++
	}
	if o.noSkills {
		skillModes++
	}
	if skillModes > 1 {
		return o, fmt.Errorf("choose at most one of --skills, --exclude-skills, --all-skills, or --no-skills")
	}

	mcpModes := 0
	if len(o.includeMCP) > 0 {
		mcpModes++
	}
	if len(o.excludeMCP) > 0 {
		mcpModes++
	}
	if o.allMCP {
		mcpModes++
	}
	if o.noMCP {
		mcpModes++
	}
	if mcpModes > 1 {
		return o, fmt.Errorf("choose at most one of --mcp, --exclude-mcp, --all-mcp, or --no-mcp")
	}
	if slices.Contains(o.mcpTargets, "none") {
		if len(o.mcpTargets) > 1 {
			return o, fmt.Errorf("--target none cannot be combined with a client")
		}
		o.mcpTargets = []string{}
	}
	return o, nil
}

func (o pluginUnpackOptions) hasExplicitSelection() bool {
	return len(o.includeSkills) > 0 || len(o.excludeSkills) > 0 || o.allSkills || o.noSkills ||
		len(o.includeMCP) > 0 || len(o.excludeMCP) > 0 || o.allMCP || o.noMCP
}

func (o pluginUnpackOptions) buildSelections() (*bundle.SkillSelection, *bundle.MCPSelection) {
	var skills *bundle.SkillSelection
	switch {
	case len(o.includeSkills) > 0:
		skills = &bundle.SkillSelection{Include: bundle.StringList(slices.Clone(o.includeSkills))}
	case len(o.excludeSkills) > 0:
		skills = &bundle.SkillSelection{Exclude: bundle.StringList(slices.Clone(o.excludeSkills))}
	case o.allSkills:
		skills = &bundle.SkillSelection{Exclude: bundle.StringList{}}
	case o.noSkills:
		skills = nil
	}

	var mcpTargets mcp.TargetList
	if o.mcpTargets != nil {
		mcpTargets = mcp.TargetList(slices.Clone(o.mcpTargets))
	}
	var mcpSel *bundle.MCPSelection
	switch {
	case len(o.includeMCP) > 0:
		mcpSel = &bundle.MCPSelection{Include: bundle.StringList(slices.Clone(o.includeMCP)), Targets: mcpTargets}
	case len(o.excludeMCP) > 0:
		mcpSel = &bundle.MCPSelection{Exclude: bundle.StringList(slices.Clone(o.excludeMCP)), Targets: mcpTargets}
	case o.allMCP:
		mcpSel = &bundle.MCPSelection{Exclude: bundle.StringList{}, Targets: mcpTargets}
	case o.noMCP:
		mcpSel = nil
	}
	return skills, mcpSel
}

func bundleServiceFromScope(mode runMode, cwd string) (*bundle.Service, error) {
	if mode == modeProject {
		pcfg, err := config.LoadProject(cwd)
		if err != nil {
			return nil, err
		}
		cfgPath := config.ProjectConfigPath(cwd)
		return &bundle.Service{
			ConfigPath:     cfgPath,
			StateDir:       config.StateDir(),
			SkillsSource:   pcfg.EffectiveSkillsSource(cwd),
			ProjectRoot:    cwd,
			TrashDir:       trash.ProjectTrashDir(cwd),
			AuditThreshold: resolveAuditPolicy(projectAuditConfig(pcfg), auditOptions{}).Threshold,
			MCPService:     &mcp.Service{ConfigPath: cfgPath, StateDir: config.StateDir(), ProjectRoot: cwd},
		}, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	cfgPath := config.ConfigPath()
	return &bundle.Service{
		ConfigPath:     cfgPath,
		StateDir:       config.StateDir(),
		SkillsSource:   cfg.EffectiveSkillsSource(),
		TrashDir:       trash.TrashDir(),
		AuditThreshold: resolveAuditPolicy(cfg.Audit, auditOptions{}).Threshold,
		MCPService:     &mcp.Service{ConfigPath: cfgPath, StateDir: config.StateDir()},
	}, nil
}

// lockBundleProject takes the project lock for a bundle command: in project
// mode it changes the project's install records. Global mode has no such lock.
func lockBundleProject(svc *bundle.Service, dryRun, jsonOutput bool) (func(), error) {
	if svc.ProjectRoot == "" {
		return func() {}, nil
	}
	return lockProjectChange(svc.ProjectRoot, dryRun, jsonOutput)
}

// bundleServiceFromPluginService builds a bundle.Service matching an existing plugin.Service.
func bundleServiceFromPluginService(ps *plugin.Service) *bundle.Service {
	skillsSource := ""
	auditThreshold := ""
	trashDir := trash.TrashDir()
	if ps.ProjectRoot != "" {
		trashDir = trash.ProjectTrashDir(ps.ProjectRoot)
		if pcfg, err := config.LoadProject(ps.ProjectRoot); err == nil {
			skillsSource = pcfg.EffectiveSkillsSource(ps.ProjectRoot)
			auditThreshold = resolveAuditPolicy(projectAuditConfig(pcfg), auditOptions{}).Threshold
		} else {
			skillsSource = filepath.Join(filepath.Dir(ps.ConfigPath), "skills")
		}
	} else {
		if cfg, err := config.Load(); err == nil && filepath.Clean(config.ConfigPath()) == filepath.Clean(ps.ConfigPath) {
			skillsSource = cfg.EffectiveSkillsSource()
			auditThreshold = resolveAuditPolicy(cfg.Audit, auditOptions{}).Threshold
		} else {
			skillsSource = filepath.Join(filepath.Dir(ps.ConfigPath), "skills")
		}
	}
	return &bundle.Service{
		ConfigPath:     ps.ConfigPath,
		StateDir:       ps.StateDir,
		SkillsSource:   skillsSource,
		ProjectRoot:    ps.ProjectRoot,
		TrashDir:       trashDir,
		AuditThreshold: auditThreshold,
		MCPService:     &mcp.Service{ConfigPath: ps.ConfigPath, StateDir: ps.StateDir, ProjectRoot: ps.ProjectRoot},
	}
}

func runPluginUnpack(args []string) error {
	mode, rest, err := parseModeArgs(args,
		"--plugin", "--name", "--source-ref", "--into",
		"--skills", "--include-skills", "--exclude-skills",
		"--mcp", "--include-mcp", "--exclude-mcp",
		"--target", "--mcp-target",
		"--audit-threshold", "--threshold", "-T",
	)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if mode == modeAuto {
		mode = modeGlobal
		if projectConfigExists(cwd) {
			mode = modeProject
		}
	}
	applyModeLabel(mode)

	o, err := parsePluginUnpackOptions(rest)
	if err != nil {
		return err
	}
	svc, err := bundleServiceFromScope(mode, cwd)
	if err != nil {
		return err
	}
	ctx := context.Background()

	skillsSel, mcpSel := o.buildSelections()
	interactive := mcpInteractive(mcpOptions{json: o.json, noTUI: o.noTUI})

	if !o.hasExplicitSelection() {
		disc, discErr := svc.Discover(ctx, o.source, o.sourceRef)
		if discErr != nil {
			return discErr
		}
		if o.dryRun && !interactive {
			if o.plugin != "" {
				var filtered []bundle.PluginInfo
				for _, p := range disc.Plugins {
					if p.Name == o.plugin {
						filtered = append(filtered, p)
					}
				}
				if len(filtered) == 0 {
					_, err := bundle.SelectPlugin(disc.Plugins, o.plugin)
					return err
				}
				disc.Plugins = filtered
			}
			if o.json {
				return json.NewEncoder(os.Stdout).Encode(disc)
			}
			printBundleDiscovery(disc)
			return nil
		}
		if !interactive {
			if o.plugin != "" {
				if _, err := bundle.SelectPlugin(disc.Plugins, o.plugin); err != nil {
					return err
				}
			}
			return formatSelectionRequiredError(disc, o.plugin)
		}
		pluginName, sSel, mSel, cancelled, pickErr := interactiveUnpackSelection(disc, o.plugin, o.mcpTargets)
		if pickErr != nil {
			return pickErr
		}
		if cancelled {
			return errMCPCancelled
		}
		o.plugin = pluginName
		skillsSel = sSel
		mcpSel = mSel
	}

	req := bundle.UnpackRequest{
		Source:         o.source,
		SourceRef:      o.sourceRef,
		Plugin:         o.plugin,
		Name:           o.name,
		Into:           o.into,
		Skills:         skillsSel,
		MCP:            mcpSel,
		DryRun:         o.dryRun,
		Force:          o.force,
		SkipAudit:      o.skipAudit,
		AcceptAudit:    o.acceptAudit,
		ConfirmMCP:     o.yes,
		AuditThreshold: o.auditThreshold,
	}

	start := time.Now()
	release, err := lockBundleProject(svc, o.dryRun, o.json)
	if err != nil {
		_ = oplog.Write(svc.ConfigPath, oplog.OpsFile, oplog.NewEntry("plugin unpack", statusFromErr(err), time.Since(start)))
		return err
	}
	defer release()
	res, err := svc.Unpack(ctx, req)
	if errors.Is(err, bundle.ErrMCPChangeUnconfirmed) && res != nil {
		ok, askErr := askBundleMCPChanges(res.Bundle.EffectiveName(), res.Items, o.json)
		switch {
		case askErr != nil:
			err = askErr
		case ok:
			// Bound to the commit just shown, so a source that moved is refused.
			req.ConfirmMCP, req.Commit = true, res.Commit
			res, err = svc.Unpack(ctx, req)
		default:
			err = fmt.Errorf("%w; rerun with --yes to apply it", err)
		}
	}
	if errors.Is(err, audit.ErrBlocked) {
		err = fmt.Errorf("%w\nreview the findings; --accept-audit accepts them", err)
	}
	if !o.dryRun {
		entry := oplog.NewEntry("plugin unpack", statusFromErr(err), time.Since(start))
		_ = oplog.Write(svc.ConfigPath, oplog.OpsFile, entry)
	}
	if err != nil {
		if o.json && res != nil {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"error": err.Error(), "result": res})
			return &jsonSilentError{cause: err}
		}
		return err
	}
	if o.json {
		return json.NewEncoder(os.Stdout).Encode(res)
	}
	printBundleUnpackResult(res)
	return nil
}

func interactiveUnpackSelection(disc *bundle.Discovery, requestedPlugin string, mcpTargets []string) (string, *bundle.SkillSelection, *bundle.MCPSelection, bool, error) {
	var candidates []bundle.PluginInfo
	for _, p := range disc.Plugins {
		if p.Problem == "" {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return "", nil, nil, false, fmt.Errorf("no unpackable Agent Plugins found in %s", disc.Source)
	}

	var chosen bundle.PluginInfo
	if requestedPlugin != "" {
		p, err := bundle.SelectPlugin(disc.Plugins, requestedPlugin)
		if err != nil {
			return "", nil, nil, false, err
		}
		chosen = *p
	} else if len(candidates) == 1 {
		chosen = candidates[0]
	} else {
		items := make([]checklistItemData, len(candidates))
		for i, p := range candidates {
			items[i] = checklistItemData{
				label: p.Name,
				desc:  fmt.Sprintf("%d skills, %d MCP", len(p.Skills), len(p.MCPServers)),
			}
		}
		idxs, err := runChecklistTUI(checklistConfig{
			title:        "Select plugin to unpack",
			items:        items,
			singleSelect: true,
			itemName:     "plugin",
		})
		if err != nil || len(idxs) == 0 {
			return "", nil, nil, err == nil, err
		}
		chosen = candidates[idxs[0]]
	}

	var skillsSel *bundle.SkillSelection
	if len(chosen.Skills) > 0 {
		items := make([]checklistItemData, len(chosen.Skills))
		for i, sk := range chosen.Skills {
			items[i] = checklistItemData{label: sk.Name, desc: sk.Description}
		}
		idxs, err := runChecklistTUI(checklistConfig{
			title:    fmt.Sprintf("Select skills from %s", chosen.Name),
			items:    items,
			itemName: "skill",
		})
		if err != nil {
			return "", nil, nil, false, err
		}
		if idxs == nil {
			return "", nil, nil, true, nil
		}
		if len(idxs) == len(chosen.Skills) {
			skillsSel = &bundle.SkillSelection{Exclude: bundle.StringList{}}
		} else if len(idxs) > 0 {
			picked := make([]string, len(idxs))
			for i, idx := range idxs {
				picked[i] = chosen.Skills[idx].Name
			}
			skillsSel = &bundle.SkillSelection{Include: bundle.StringList(picked)}
		}
	}

	var mcpSel *bundle.MCPSelection
	if len(chosen.MCPServers) > 0 {
		items := make([]checklistItemData, len(chosen.MCPServers))
		for i, m := range chosen.MCPServers {
			items[i] = checklistItemData{label: m.Name, desc: m.Server.Command + m.Server.URL, preSelected: true}
		}
		idxs, err := runChecklistTUI(checklistConfig{
			title:    fmt.Sprintf("Select MCP servers from %s", chosen.Name),
			items:    items,
			itemName: "MCP server",
		})
		if err != nil {
			return "", nil, nil, false, err
		}
		if idxs == nil {
			return "", nil, nil, true, nil
		}
		if len(idxs) > 0 {
			picked := make([]string, len(idxs))
			for i, idx := range idxs {
				picked[i] = chosen.MCPServers[idx].Name
			}
			mcpSel = &bundle.MCPSelection{Include: bundle.StringList(picked), Targets: slices.Clone(mcpTargets)}
		}
	}

	if skillsSel == nil && mcpSel == nil {
		return "", nil, nil, false, fmt.Errorf("no skills or MCP servers selected")
	}
	return chosen.Name, skillsSel, mcpSel, false, nil
}

func formatSelectionRequiredError(disc *bundle.Discovery, pluginName string) error {
	var b strings.Builder
	b.WriteString("specify what to unpack with --skills / --exclude-skills / --all-skills and/or --mcp / --exclude-mcp / --all-mcp\n")
	for _, p := range disc.Plugins {
		if pluginName != "" && p.Name != pluginName {
			continue
		}
		if p.Problem != "" {
			fmt.Fprintf(&b, "  plugin %s: unavailable (%s)\n", p.Name, p.Problem)
			continue
		}
		skillNames := make([]string, len(p.Skills))
		for i, s := range p.Skills {
			skillNames[i] = s.Name
		}
		mcpNames := make([]string, len(p.MCPServers))
		for i, m := range p.MCPServers {
			mcpNames[i] = m.Name
		}
		fmt.Fprintf(&b, "  plugin %s (%d skills, %d MCP servers)\n", p.Name, len(p.Skills), len(p.MCPServers))
		if len(skillNames) > 0 {
			fmt.Fprintf(&b, "    skills: %s\n", strings.Join(skillNames, ", "))
		}
		if len(mcpNames) > 0 {
			fmt.Fprintf(&b, "    mcp:    %s\n", strings.Join(mcpNames, ", "))
		}
		for _, sk := range p.Skipped {
			fmt.Fprintf(&b, "    skipped (%s): %s — %s\n", sk.Kind, sk.Name, sk.Reason)
		}
	}
	return fmt.Errorf("%s", strings.TrimRight(b.String(), "\n"))
}

func printBundleDiscovery(disc *bundle.Discovery) {
	for _, w := range disc.Warnings {
		ui.Warning("%s", w)
	}
	for _, p := range disc.Plugins {
		if p.Problem != "" {
			ui.Row(ui.MarkFail, p.Name, p.Problem, ui.RowWidth(p.Name))
			continue
		}
		ver := ""
		if p.Version != "" {
			ver = " v" + p.Version
		}
		ui.Row(ui.MarkOK, p.Name, fmt.Sprintf("%d skills, %d MCP%s", len(p.Skills), len(p.MCPServers), ui.DimText(ver)), ui.RowWidth(p.Name))
		for _, s := range p.Skills {
			ui.Note("skill  " + s.Name)
		}
		for _, m := range p.MCPServers {
			ui.Note("mcp    " + m.Name)
		}
		for _, sk := range p.Skipped {
			ui.Note(fmt.Sprintf("skip   %s (%s) — %s", sk.Name, sk.Kind, sk.Reason))
		}
	}
}

func printBundleUnpackResult(res *bundle.UnpackResult) {
	header := res.Bundle.EffectiveName()
	if res.Version != "" {
		header += " v" + res.Version
	}
	if len(res.Commit) >= 7 {
		header += " (" + res.Commit[:7] + ")"
	}
	ui.Section("Unpacked plugin: " + header)

	names := make([]string, len(res.Items))
	for i, it := range res.Items {
		names[i] = it.Kind + ":" + it.Name
	}
	width := ui.RowWidth(names...)
	for _, it := range res.Items {
		mark := ui.MarkOK
		switch it.Action {
		case "up_to_date":
			mark = ui.MarkNone
		case "modified", "skipped", "conflict":
			mark = ui.MarkWarn
		case "blocked":
			mark = ui.MarkFail
		}
		ui.Row(mark, it.Kind+":"+it.Name, it.Action, width)
		for _, d := range it.Details {
			ui.Note(d)
		}
		if it.Reason != "" {
			ui.Note(it.Reason)
		}
	}
	for _, sk := range res.Skipped {
		ui.Note(fmt.Sprintf("skipped %s (%s): %s", sk.Name, sk.Kind, sk.Reason))
	}
	for _, w := range res.Warnings {
		ui.Warning("%s", w)
	}
	if res.DryRun {
		fmt.Println()
		ui.DryRun()
		return
	}
	fmt.Println()
	ui.Next("skillshare sync --all", "sync unpacked skills and MCP servers to every agent")
}

func printBundleList(items []bundle.ListItem) {
	if len(items) == 0 {
		return
	}
	ui.Section("Unpacked plugins (bundles)")
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.Bundle.EffectiveName()
	}
	width := ui.RowWidth(names...)
	for _, it := range items {
		mark := ui.MarkOK
		if it.NativeCoexists {
			mark = ui.MarkWarn
		}
		summary := fmt.Sprintf("%d skills (%s), %d MCP (%s)",
			len(it.InstalledSkills), it.Bundle.Skills.Mode(),
			len(it.InstalledMCPs), it.Bundle.MCP.Mode())
		if it.State.Version != "" {
			summary += ui.DimText(" · v" + it.State.Version)
		} else if len(it.State.Commit) >= 7 {
			summary += ui.DimText(" · " + it.State.Commit[:7])
		}
		summary += ui.DimText(" · " + it.Bundle.Source)
		ui.Row(mark, it.Bundle.EffectiveName(), summary, width)
		if it.NativeCoexists {
			ui.Note("also installed natively under plugins:; agents may load duplicates")
		}
	}
}

func printBundleInspect(it *bundle.ListItem) {
	name := it.Bundle.EffectiveName()
	ui.Section("Bundle: " + name)
	ui.Row(ui.MarkNone, "source", it.Bundle.Source, 12)
	if it.Bundle.Plugin != "" {
		ui.Row(ui.MarkNone, "plugin", it.Bundle.Plugin, 12)
	}
	if it.Bundle.SourceRef != "" {
		ui.Row(ui.MarkNone, "ref", it.Bundle.SourceRef, 12)
	}
	if it.Bundle.Into != "" {
		ui.Row(ui.MarkNone, "into", it.Bundle.Into, 12)
	}
	if it.State.Version != "" {
		ui.Row(ui.MarkNone, "version", it.State.Version, 12)
	}
	if len(it.State.Commit) >= 7 {
		ui.Row(ui.MarkNone, "commit", it.State.Commit[:7], 12)
	}
	ui.Row(ui.MarkNone, "skills", fmt.Sprintf("%d installed (%s)", len(it.InstalledSkills), it.Bundle.Skills.Mode()), 12)
	for _, sk := range it.InstalledSkills {
		ui.Note("  " + sk)
	}
	mcpInfo := fmt.Sprintf("%d installed (%s)", len(it.InstalledMCPs), it.Bundle.MCP.Mode())
	if it.Bundle.MCP != nil && len(it.Bundle.MCP.Targets) > 0 {
		mcpInfo += " · targets: " + strings.Join(it.Bundle.MCP.Targets, ", ")
	}
	ui.Row(ui.MarkNone, "mcp", mcpInfo, 12)
	for _, m := range it.InstalledMCPs {
		ui.Note("  " + m)
	}
	if it.NativeCoexists {
		ui.Warning("also installed natively under plugins:; agents may load duplicates")
	}
}

func printBundleCheckResults(results []bundle.CheckResult) {
	if len(results) == 0 {
		return
	}
	names := make([]string, len(results))
	for i, r := range results {
		names[i] = r.Name
	}
	width := ui.RowWidth(names...)
	for _, r := range results {
		switch r.Status {
		case "up_to_date":
			ver := ""
			if r.CurrentVer != "" {
				ver = " · v" + r.CurrentVer
			} else if len(r.CurrentCommit) >= 7 {
				ver = " · " + r.CurrentCommit[:7]
			}
			ui.Row(ui.MarkOK, r.Name, "up to date"+ui.DimText(ver), width)
		case "update_available":
			detail := "update available"
			if r.CurrentVer != "" && r.LatestVer != "" && r.CurrentVer != r.LatestVer {
				detail += fmt.Sprintf(" (v%s -> v%s)", r.CurrentVer, r.LatestVer)
			} else if len(r.CurrentCommit) >= 7 && len(r.LatestCommit) >= 7 && r.CurrentCommit != r.LatestCommit {
				detail += fmt.Sprintf(" (%s -> %s)", r.CurrentCommit[:7], r.LatestCommit[:7])
			}
			ui.Row(ui.MarkWarn, r.Name, detail, width)
			for _, it := range r.Items {
				if it.Action == "up_to_date" {
					continue
				}
				note := fmt.Sprintf("%s %s: %s", it.Kind, it.Name, it.Action)
				if len(it.Details) > 0 {
					note += " (" + strings.Join(it.Details, "; ") + ")"
				}
				if it.Reason != "" {
					note += " — " + it.Reason
				}
				ui.Note(note)
			}
		case "conflict":
			ui.Row(ui.MarkWarn, r.Name, "name already in use", width)
			for _, it := range r.Items {
				if it.Action == "conflict" {
					ui.Note(fmt.Sprintf("%s %s: %s", it.Kind, it.Name, it.Reason))
				}
			}
		case "modified":
			ui.Row(ui.MarkWarn, r.Name, "locally modified", width)
			for _, it := range r.Items {
				if it.Action == "modified" {
					ui.Note(fmt.Sprintf("%s %s: %s", it.Kind, it.Name, it.Reason))
				}
			}
		case "error":
			ui.Row(ui.MarkFail, r.Name, r.Error, width)
		}
		if len(r.NewSkills) > 0 {
			ui.Note("new upstream skills (not selected): " + strings.Join(r.NewSkills, ", "))
		}
		if len(r.NewMCPs) > 0 {
			ui.Note("new upstream MCP servers (not selected): " + strings.Join(r.NewMCPs, ", "))
		}
		for _, w := range r.Warnings {
			ui.Warning("%s: %s", r.Name, w)
		}
	}
}

// updateBundlesConfirming updates bundles, then asks about each one that
// stopped because servers would be added or changed, and updates the ones the
// user confirms again, bound to the commit shown. Without a terminal or with
// --json it asks nothing and the results stay needs_confirm. A dry run never
// stops there: it lists the changes it would make.
func updateBundlesConfirming(ctx context.Context, svc *bundle.Service, jsonOut bool, opts bundle.UpdateOptions) ([]bundle.UpdateResult, error) {
	release, err := lockBundleProject(svc, opts.DryRun, jsonOut)
	if err != nil {
		return nil, err
	}
	defer release()
	results, err := svc.Update(ctx, opts)
	if err != nil || opts.DryRun || opts.ConfirmMCP {
		return results, err
	}
	for i, r := range results {
		if r.Status != "needs_confirm" {
			continue
		}
		ok, askErr := askBundleMCPChanges(r.Name, r.Items, jsonOut)
		if askErr != nil {
			return results, askErr
		}
		if !ok {
			continue
		}
		again := opts
		again.Names, again.All = []string{r.Name}, false
		again.ConfirmMCP, again.Commit = true, r.LatestCommit
		redone, err := svc.Update(ctx, again)
		if err != nil {
			return results, err
		}
		if len(redone) == 1 {
			results[i] = redone[0]
		}
	}
	return results, nil
}

// askBundleMCPChanges lists the servers the bundle would add or change and asks
// to apply it. It answers no without a terminal or with --json.
func askBundleMCPChanges(name string, items []bundle.ItemAction, jsonOut bool) (bool, error) {
	if jsonOut || !canAsk() {
		return false, nil
	}
	var ok bool
	var err error
	ui.WithLivePaused(func() {
		fmt.Println()
		ui.Warning("%s: MCP servers would be added or changed", name)
		for _, it := range items {
			if it.Confirm {
				label := it.Name
				if it.Action == "install" {
					label += " (new)"
				}
				fmt.Printf("  %s\n", label)
				for _, d := range it.Details {
					fmt.Printf("    %s\n", d)
				}
			}
		}
		ok, err = ui.ConfirmAction("Apply these changes?", false)
		if err == nil && !ok {
			ui.Cancelled("changed")
		}
	})
	return ok, err
}

// bundleUpdateFailure is the error for the first bundle that did not update.
func bundleUpdateFailure(results []bundle.UpdateResult) error {
	for _, r := range results {
		switch r.Status {
		case "needs_confirm":
			return fmt.Errorf("%s: %s; rerun with --yes to apply it", r.Name, r.Error)
		case "security_blocked":
			return fmt.Errorf("%s: %s\nreview the findings; --accept-audit accepts them", r.Name, r.Error)
		case "failed":
			return fmt.Errorf("%s: %s", r.Name, r.Error)
		}
	}
	return nil
}

func printBundleUpdateResults(results []bundle.UpdateResult, dryRun bool) {
	if len(results) == 0 {
		return
	}
	names := make([]string, len(results))
	for i, r := range results {
		names[i] = r.Name
	}
	width := ui.RowWidth(names...)
	for _, r := range results {
		mark := ui.MarkNone
		switch r.Status {
		case "updated":
			mark = ui.MarkOK
		case "skipped", "needs_confirm":
			mark = ui.MarkWarn
		case "security_blocked", "failed":
			mark = ui.MarkFail
		}
		label := r.Status
		if dryRun && r.Status == "updated" {
			label = "would update"
		}
		ui.Row(mark, r.Name, label, width)
		for _, it := range r.Items {
			if it.Action == "up_to_date" {
				continue
			}
			note := fmt.Sprintf("%s %s: %s", it.Kind, it.Name, it.Action)
			if len(it.Details) > 0 {
				note += " (" + strings.Join(it.Details, "; ") + ")"
			}
			if it.Reason != "" {
				note += " — " + it.Reason
			}
			ui.Note(note)
		}
		if len(r.NewSkills) > 0 {
			ui.Note("new upstream skills (not selected): " + strings.Join(r.NewSkills, ", "))
		}
		if len(r.NewMCPs) > 0 {
			ui.Note("new upstream MCP servers (not selected): " + strings.Join(r.NewMCPs, ", "))
		}
		if r.Error != "" {
			ui.Note(r.Error)
		}
		for _, w := range r.Warnings {
			ui.Warning("%s: %s", r.Name, w)
		}
	}
}

func printBundleRemoveResult(res *bundle.RemoveResult) {
	names := make([]string, len(res.Items))
	for i, it := range res.Items {
		names[i] = it.Kind + ":" + it.Name
	}
	width := ui.RowWidth(names...)
	for _, it := range res.Items {
		mark := ui.MarkOK
		if it.Action == "modified" {
			mark = ui.MarkWarn
		}
		ui.Row(mark, it.Kind+":"+it.Name, it.Action, width)
		if it.Reason != "" {
			ui.Note(it.Reason)
		}
	}
	for _, w := range res.Warnings {
		ui.Warning("%s", w)
	}
	if res.DryRun {
		fmt.Println()
		ui.DryRun()
		return
	}
	ui.Success("Removed unpacked plugin bundle %s", res.Name)
	ui.Next("skillshare sync --all", "remove synced skills and MCP servers from agents")
}

// isPluginUnpackInvocation reports whether args invoke `skillshare plugin unpack`.
func isPluginUnpackInvocation(args []string) (bool, []string) {
	for i, a := range args {
		if a == "unpack" {
			rest := make([]string, 0, len(args)-1)
			rest = append(rest, args[:i]...)
			rest = append(rest, args[i+1:]...)
			return true, rest
		}
		if !strings.HasPrefix(a, "-") {
			return false, nil
		}
	}
	return false, nil
}

func bundleServiceForProjectRoot(projectRoot string) (*bundle.Service, error) {
	if projectRoot != "" {
		return bundleServiceFromScope(modeProject, projectRoot)
	}
	return bundleServiceFromScope(modeGlobal, "")
}

// mcpBundleOwnerForScope names the unpacked plugin bundle that owns an MCP
// server in the scope (global for an empty projectRoot), or "" when none does.
// An unreadable bundles section or state owns nothing, so removing a server it
// could not name still works.
func mcpBundleOwnerForScope(projectRoot string) func(string) string {
	return func(name string) string {
		svc, err := bundleServiceForProjectRoot(projectRoot)
		if err != nil {
			return ""
		}
		return svc.MCPServerOwner(name)
	}
}

// listBundlesForScope returns the unpacked plugin bundles declared for the
// scope. A scope without bundles: returns none and no error; an invalid
// bundles: entry or an unreadable state file returns the error.
func listBundlesForScope(projectRoot string) ([]bundle.ListItem, error) {
	svc, err := bundleServiceForProjectRoot(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("unpacked plugin bundles: %w", err)
	}
	items, err := svc.List()
	if err != nil {
		return nil, fmt.Errorf("unpacked plugin bundles: %w", err)
	}
	return items, nil
}

// configuredBundleNames names the unpacked plugins declared for the scope, so
// skill commands can point a plugin's name at the plugin command. A listing
// error becomes a warning.
func configuredBundleNames(projectRoot string, warnings *[]string) map[string]bool {
	items, err := listBundlesForScope(projectRoot)
	if err != nil {
		*warnings = append(*warnings, err.Error())
	}
	names := make(map[string]bool, len(items))
	for _, item := range items {
		names[item.Bundle.EffectiveName()] = true
	}
	return names
}

// notFoundOrBundleHint explains a name update or check could not resolve: an
// unpacked plugin's name points at `plugin <verb>`, anything else keeps
// notFound. A skill, group or repo of the same name resolves first.
func notFoundOrBundleHint(verb, name, notFound string, bundleNames map[string]bool) string {
	if bundleNames[name] {
		return fmt.Sprintf("%s is an unpacked plugin; %s it with: skillshare plugin %s %s", name, verb, verb, name)
	}
	return notFound
}
