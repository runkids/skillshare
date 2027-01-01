package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/targetsummary"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

func targetAddProject(args []string, root string) error {
	args, noSkills := stripNoSkillsFlag(args)
	if slices.ContainsFunc(args, isAccountTargetFlag) {
		return fmt.Errorf("agent account targets (--agent, --config-dir, --cli, --data-dir) are global only; use -g")
	}
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("usage: skillshare target add <name> [path]")
	}

	name := args[0]
	path := ""
	if len(args) == 2 {
		path = args[1]
	}

	if err := validate.TargetName(name); err != nil {
		return fmt.Errorf("invalid target name: %w", err)
	}

	if err := ensureProjectConfig(root); err != nil {
		return err
	}

	name = config.TargetKey(name)
	knownPath := ""
	if known, ok := config.LookupProjectTarget(name); ok {
		knownPath = filepath.ToSlash(known.Path)
	}

	if path == "" {
		if knownPath == "" {
			return fmt.Errorf("usage: skillshare target add <name> <path>")
		}
		path = knownPath
	}

	if utils.HasTildePrefix(path) {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cannot expand path: %w", err)
		}
		path = filepath.Join(home, path[1:])
	}

	path = filepath.ToSlash(path)

	if err := validate.Path(path); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	absPath := path
	if !filepath.IsAbs(path) {
		absPath = filepath.Join(root, filepath.FromSlash(path))
	}

	if !validate.IsLikelySkillsPath(absPath) {
		ui.Warning("Path doesn't appear to be a skills directory")
		ok, err := ui.ConfirmAction("Continue anyway?", false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("added")
			return nil
		}
	}

	cfg, err := config.LoadProject(root)
	if err != nil {
		return err
	}

	for _, entry := range cfg.Targets {
		if config.TargetKey(entry.Name) == name {
			return fmt.Errorf("target '%s' already exists", name)
		}
	}

	entry := config.ProjectTargetEntry{Name: name}
	if pathProvidedRequiresStorage(path, knownPath) {
		entry.Skills = &config.ResourceTargetConfig{Path: path}
	}
	if noSkills {
		entry.EnsureSkills().SetEnabled(false)
	}
	mode := config.NewTargetSkillsMode(cfg.TargetNaming, "")
	if mode != "" {
		entry.EnsureSkills().Mode = mode // a project target defaults to merge
	}

	cfg.Targets = append(cfg.Targets, entry)
	if err := cfg.Save(root); err != nil {
		return err
	}

	if !noSkills {
		if err := os.MkdirAll(absPath, 0755); err != nil {
			return fmt.Errorf("failed to create target directory: %w", err)
		}
	}

	reportTargetAdded(name, path, noSkills, mode != "")
	return nil
}

func pathProvidedRequiresStorage(path, knownPath string) bool {
	if path == "" {
		return false
	}
	if knownPath == "" {
		return true
	}
	normalized := strings.TrimSuffix(filepath.ToSlash(path), "/")
	known := strings.TrimSuffix(knownPath, "/")
	return normalized != known
}

func isAccountTargetFlag(arg string) bool {
	flag, _, _ := strings.Cut(arg, "=")
	switch flag {
	case "--agent", "--config-dir", "--cli", "--data-dir":
		return true
	}
	return false
}

func targetRemoveProject(args []string, root string) error {
	opts, err := parseTargetRemoveArgs(args)
	if err != nil {
		return err
	}

	if err := ensureProjectConfigFor(root, opts.dryRun); err != nil {
		return err
	}

	cfg, err := config.LoadProject(root)
	if err != nil {
		return err
	}

	toRemove, err := resolveProjectTargetsToRemove(cfg, opts)
	if err != nil {
		return err
	}

	targets, err := config.ResolveProjectTargets(root, cfg)
	if err != nil {
		return err
	}

	sourcePath := cfg.EffectiveSkillsSource(root)

	if opts.dryRun {
		return targetRemoveProjectDryRun(toRemove, targets, sourcePath, cfg.EffectiveAgentsSource(root), root, opts.force)
	}

	width := ui.RowWidth(toRemove...)
	leaving := make(map[string]bool, len(toRemove))
	for _, name := range toRemove {
		leaving[name] = true
	}
	var copiedFolders []string
	var removed []string
	agents := removeAgents(targets, toRemove, leaving, cfg.EffectiveAgentsSource(root), true, opts.force)
	defer agents.discard()
	failed := len(toRemove) - len(agents.names)
	for _, name := range agents.names {
		if target, ok := targets[name]; ok && target.SkillsConfig().IsEnabled() {
			if keeper := sync.SkillsFolderKeptBy(targets, name, leaving, sourcePath); keeper != "" {
				ui.Row(ui.MarkNone, name, fmt.Sprintf("skills kept, %s uses the same folder", keeper), width)
			} else {
				path := target.SkillsConfig().Path
				left := leavesSkillCopies(path, sourcePath)
				done, err := unlinkTarget(target, sourcePath, opts.force)
				if err != nil {
					ui.Row(ui.MarkFail, name, err.Error(), width)
					failed++
					continue
				}
				if strings.HasPrefix(done, unlinkedWithoutCopies) {
					ui.Row(ui.MarkOK, name, done, width)
				}
				if left {
					copiedFolders = append(copiedFolders, path)
				}
			}
		}
		delete(targets, name)
		removed = append(removed, name)
	}

	if len(removed) > 0 {
		cfg.Targets = filterProjectTargets(cfg.Targets, removed)
		if err := cfg.Save(root); err != nil {
			return err
		}
	}
	err = agents.finish(targets)
	for _, path := range copiedFolders {
		if warning := sync.CopiesAlsoReadWarning(targets, path, root, nil); warning != "" {
			ui.Warning("%s", warning)
		}
	}

	if len(removed) > 0 {
		ui.Done(ui.MarkOK, "Removed "+plural(len(removed), "target"), 0)
		scopedNext("skillshare sync", "update target links")
	}
	if failed > 0 {
		return errors.Join(err, fmt.Errorf("failed to remove %s", plural(failed, "target")))
	}
	return err
}

func targetRemoveProjectDryRun(toRemove []string, targets map[string]config.TargetConfig, sourcePath, agentsSource, root string, force bool) error {
	width := ui.RowWidth(toRemove...)
	leaving := make(map[string]bool, len(toRemove))
	for _, name := range toRemove {
		leaving[name] = true
	}
	var warnings []string
	if err := previewAgentRemoval(targets, toRemove, leaving, agentsSource, true, force, width); err != nil {
		return err
	}
	for _, name := range toRemove {
		target, ok := targets[name]
		if !ok {
			ui.Row(ui.MarkNone, name, "would remove from config · target missing", width)
			continue
		}

		sc := target.SkillsConfig()
		if !sc.IsEnabled() {
			ui.Row(ui.MarkNone, name, "would remove from config · skills off, folder left as is", width)
			continue
		}
		if keeper := sync.SkillsFolderKeptBy(targets, name, leaving, sourcePath); keeper != "" {
			ui.Row(ui.MarkNone, name, fmt.Sprintf("would remove from config · skills kept, %s uses the same folder", keeper), width)
			continue
		}
		if _, err := os.Lstat(sc.Path); err != nil {
			if folderMissing(err) {
				ui.Row(ui.MarkNone, name, "would remove from config · folder not found", width)
				continue
			}
			ui.Row(ui.MarkWarn, name, err.Error(), width)
			continue
		}

		if action := previewUnavailable(sc.Path, sourcePath, force); action != "" {
			ui.Row(ui.MarkWarn, name, action, width)
			continue
		}

		switch skillsUnlinkKind(sc.Path, sourcePath) {
		case unlinkFolderLink:
			ui.Row(ui.MarkNone, name, "would unlink and restore contents, and remove from config", width)
		case unlinkSkillLinks:
			ui.Row(ui.MarkNone, name, "would remove skill symlinks and remove from config", width)
		default:
			ui.Row(ui.MarkNone, name, "would remove from config", width)
		}
		// Targets sharing a folder give the same warning; the real run prints it once.
		if warning := copiesLeftWarning(targets, target, sourcePath, root, leaving); warning != "" && !slices.Contains(warnings, warning) {
			warnings = append(warnings, warning)
		}
	}
	for _, warning := range warnings {
		ui.Warning("%s", warning)
	}

	fmt.Println()
	ui.DryRun()
	return nil
}

func resolveProjectTargetsToRemove(cfg *config.ProjectConfig, opts *targetRemoveOptions) ([]string, error) {
	if opts.removeAll {
		var toRemove []string
		for _, entry := range cfg.Targets {
			toRemove = append(toRemove, entry.Name)
		}
		return toRemove, nil
	}

	opts.name = cfg.ResolveTargetKey(opts.name)
	for _, entry := range cfg.Targets {
		if entry.Name == opts.name {
			return []string{opts.name}, nil
		}
	}
	return nil, fmt.Errorf("target '%s' not found", opts.name)
}

func filterProjectTargets(targets []config.ProjectTargetEntry, remove []string) []config.ProjectTargetEntry {
	if len(remove) == 0 {
		return targets
	}

	removeSet := map[string]bool{}
	for _, name := range remove {
		removeSet[name] = true
	}

	filtered := make([]config.ProjectTargetEntry, 0, len(targets))
	for _, target := range targets {
		if !removeSet[target.Name] {
			filtered = append(filtered, target)
		}
	}
	return filtered
}

func targetListProject(root string) error {
	return targetListProjectWithJSON(root, false)
}

func targetListProjectWithJSON(root string, jsonOutput bool) error {
	if jsonOutput {
		items, err := buildTargetTUIItems(true, root)
		if err != nil {
			return err
		}

		outputItems := make([]targetListJSONItem, 0, len(items))
		for _, item := range items {
			outputItems = append(outputItems, newTargetListJSONItem(item))
		}
		output := struct {
			Targets []targetListJSONItem `json:"targets"`
		}{Targets: outputItems}
		return writeJSON(&output)
	}

	items, err := buildTargetTUIItems(true, root)
	if err != nil {
		return err
	}

	printTargetListPlain(items)

	return nil
}

func targetInfoProject(name string, args []string, root string) error {
	// Parse filter flags first, pass remaining to mode parsing
	filterOpts, remaining, err := parseFilterFlags(args)
	if err != nil {
		return err
	}
	settings, err := parseTargetSettingFlags(remaining)
	if err != nil {
		return err
	}
	if err := checkTargetFlagCombination(settings, filterOpts); err != nil {
		return err
	}

	// --dry-run only previews --skills, so it reads like any other view.
	if !settings.DryRun && (filterOpts.hasUpdates() || settings.Skills != nil || settings.changesTarget()) {
		if err := ensureProjectConfig(root); err != nil {
			return err
		}
	} else if err := requireProjectConfig(root, hasFlag(args, "--json")); err != nil {
		return err
	}

	cfg, err := config.LoadProject(root)
	if err != nil {
		return err
	}

	name = cfg.ResolveTargetKey(name)
	var targetIdx int = -1
	for i := range cfg.Targets {
		if cfg.Targets[i].Name == name {
			targetIdx = i
			break
		}
	}

	if targetIdx < 0 {
		return fmt.Errorf("target '%s' not found. Use 'skillshare target list%s' to see available targets", name, hintFlag)
	}

	// Apply filter updates if any
	if filterOpts.hasUpdates() {
		start := time.Now()
		entry := &cfg.Targets[targetIdx]
		var changes, warnings []string
		mutated := false

		if filterOpts.Skills.hasUpdates() {
			s := entry.EnsureSkills()
			warnings = append(warnings, missingFilterRemovals("skills", s.Include, s.Exclude, filterOpts.Skills)...)
			skillChanges, fErr := applyTargetFilterUpdates("skills", &s.Include, &s.Exclude, filterOpts.Skills)
			if fErr != nil {
				return fErr
			}
			changes = append(changes, skillChanges...)
			mutated = true
		}

		if filterOpts.Agents.hasUpdates() {
			agentBuilder, buildErr := targetsummary.NewProjectBuilder(cfg.EffectiveAgentsSource(root), root)
			if buildErr != nil {
				return buildErr
			}
			agentSummary, buildErr := agentBuilder.ProjectTarget(*entry)
			if buildErr != nil {
				return buildErr
			}
			if agentSummary == nil {
				return fmt.Errorf("target '%s' does not have an agents path", name)
			}
			if agentSummary.Mode == "symlink" {
				return fmt.Errorf("target '%s' agent include/exclude filters are ignored in symlink mode; use --agent-mode merge or --agent-mode copy first", name)
			}

			ac := entry.AgentsConfig()
			include := append([]string(nil), ac.Include...)
			exclude := append([]string(nil), ac.Exclude...)
			warnings = append(warnings, missingFilterRemovals("agents", include, exclude, filterOpts.Agents)...)
			agentChanges, fErr := applyTargetFilterUpdates("agents", &include, &exclude, filterOpts.Agents)
			if fErr != nil {
				return fErr
			}
			if len(agentChanges) > 0 {
				a := entry.EnsureAgents()
				a.Include = include
				a.Exclude = exclude
				mutated = true
			}
			changes = append(changes, scopeFilterChanges("agents", agentChanges)...)
		}

		if mutated {
			if err := cfg.Save(root); err != nil {
				return err
			}
		}
		printTargetFilterChanges(name, changes, warnings...)

		e := oplog.NewEntry("target", statusFromErr(nil), time.Since(start))
		e.Args = map[string]any{
			"action":  "filter",
			"name":    name,
			"changes": changes,
		}
		oplog.WriteWithLimit(config.ProjectConfigPath(root), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
		return nil
	}

	if settings.Skills != nil {
		return setTargetSkillsProject(cfg, targetIdx, *settings.Skills, settings.DryRun, root)
	}

	if settings.changesTarget() {
		return updateTargetSettingsProject(cfg, targetIdx, settings, root)
	}

	targets, err := config.ResolveProjectTargets(root, cfg)
	if err != nil {
		return err
	}

	target, ok := targets[name]
	if !ok {
		return fmt.Errorf("target '%s' not resolved", name)
	}

	targetEntry := cfg.Targets[targetIdx]
	sourcePath := cfg.EffectiveSkillsSource(root)
	agentBuilder, err := targetsummary.NewProjectBuilder(cfg.EffectiveAgentsSource(root), root)
	if err != nil {
		return err
	}
	agentSummary, err := agentBuilder.ProjectTarget(targetEntry)
	if err != nil {
		return err
	}

	sc := targetEntry.SkillsConfig()
	mode := sc.Mode
	displayMode := mode
	if mode == "" {
		displayMode = "merge" + ui.DimText(" (default)")
		mode = "merge"
	}

	namingDisplay := config.EffectiveTargetNaming(sc.TargetNaming)
	if sc.TargetNaming == "" {
		namingDisplay += ui.DimText(" (default)")
	}

	var statusLine string
	resolvedSC := target.SkillsConfig()
	switch {
	case !resolvedSC.IsEnabled():
		statusLine = skillsOffSummary
	case mode == "symlink":
		statusLine = sync.CheckStatus(resolvedSC.Path, sourcePath).String()
	case mode == "copy":
		status, managed, local := sync.CheckStatusCopy(resolvedSC.Path, sourcePath)
		statusLine = statusWithCounts(status, managed, "managed", local)
	default:
		status, linked, local := sync.CheckStatusMerge(resolvedSC.Path, sourcePath, sync.EffectiveFileIgnorePatterns(cfg.Ignore)...)
		statusLine = statusWithCounts(status, linked, "linked", local)
	}

	fmt.Println(theme.Primary().Bold(true).Render(name))
	printTargetSkillsSection(projectTargetDisplayPath(targetEntry), displayMode, namingDisplay, statusLine, sc.Include, sc.Exclude)
	printTargetAgentSection(agentSummary)

	return nil
}

func updateTargetSettingsProject(cfg *config.ProjectConfig, idx int, settings parsedTargetSettingFlags, root string) error {
	entry := &cfg.Targets[idx]
	sc := entry.SkillsConfig()
	u := targetSettingsUpdate{name: entry.Name, oldMode: cmp.Or(sc.Mode, "merge"), oldNaming: sc.TargetNaming,
		ensureSkills: entry.EnsureSkills, ensureAgents: entry.EnsureAgents, save: func() error { return cfg.Save(root) }}
	if settings.AgentMode != "" {
		agentBuilder, err := targetsummary.NewProjectBuilder(cfg.EffectiveAgentsSource(root), root)
		if err != nil {
			return err
		}
		if u.agent, err = agentBuilder.ProjectTarget(*entry); err != nil {
			return err
		}
	}
	return u.apply(settings)
}
