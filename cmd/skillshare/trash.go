package main

import (
	"cmp"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/plugin"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/theme"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/uninstall"
	"skillshare/internal/utils"
)

func cmdTrash(args []string) error {
	options := optionArgs(args)
	mode, rest, err := parseModeArgs(options)
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	// Extract kind filter (e.g. "skillshare trash agents list" or "--all").
	_, afterKind := parseKindArg(rest)
	kindNamed := len(afterKind) < len(rest)
	kind, rest := parseKindArgWithAll(rest)

	if len(rest) == 0 && len(options) < len(args) {
		printTrashHelp()
		return fmt.Errorf("unknown subcommand: --")
	}
	if len(rest) == 0 || wantsHelp(rest) {
		printTrashHelp()
		return nil
	}

	sub := rest[0]
	subArgs := rest[1:]

	// Parse --no-tui from subArgs for list command
	noTUI := false
	var filteredArgs []string
	for _, arg := range subArgs {
		if arg == "--no-tui" {
			noTUI = true
		} else {
			filteredArgs = append(filteredArgs, arg)
		}
	}

	filteredArgs = append(filteredArgs, args[len(options):]...)
	switch sub {
	case "restore", "delete", "rm", "empty":
		// "agents empty --all" can mean every agent, so do not empty the skills too.
		if kindNamed && kind == kindAll {
			return fmt.Errorf("use either --all or a kind ('skills' or 'agents') with trash %s, not both", sub)
		}
	}

	switch sub {
	case "list", "ls":
		if !kindNamed && len(filteredArgs) > 0 {
			k, after := parseKindArg(filteredArgs)
			if len(after) < len(filteredArgs) {
				if kind != kindAll {
					kind = k
				}
				filteredArgs = after
			}
		}
		if len(filteredArgs) > 0 {
			return unknownArg(filteredArgs[0])
		}
		return trashList(mode, cwd, noTUI, kind)
	case "restore":
		return trashRestore(mode, cwd, filteredArgs, kind)
	case "delete", "rm":
		return trashDelete(mode, cwd, filteredArgs, kind)
	case "empty":
		force := false
		for _, arg := range filteredArgs {
			switch arg {
			case "--force", "-f":
				force = true
			default:
				return fmt.Errorf("unknown option for trash empty: %s", arg)
			}
		}
		return trashEmpty(mode, cwd, kind, force)
	case "--help", "-h", "help":
		printTrashHelp()
		return nil
	default:
		printTrashHelp()
		return fmt.Errorf("unknown subcommand: %s", sub)
	}
}

// trashItems lists the trashed items of the kinds in kind, skills first.
func trashItems(mode runMode, cwd string, kind resourceKindFilter) []trash.TrashEntry {
	var items []trash.TrashEntry

	if kind.IncludesSkills() {
		skillBase := resolveTrashBase(mode, cwd, kindSkills)
		for _, e := range trash.List(skillBase) {
			e.Kind = "skill"
			items = append(items, e)
		}
	}
	if kind.IncludesAgents() {
		agentBase := resolveTrashBase(mode, cwd, kindAgents)
		for _, e := range trash.List(agentBase) {
			e.Kind = "agent"
			items = append(items, e)
		}
	}
	return items
}

// findTrashItem returns the newest trashed item called name and its kind. With
// --all, a name that a skill and an agent share is refused rather than guessed.
func findTrashItem(mode runMode, cwd, name string, kind resourceKindFilter) (*trash.TrashEntry, resourceKindFilter, error) {
	var found *trash.TrashEntry
	foundKind := kind
	for _, k := range []resourceKindFilter{kindSkills, kindAgents} {
		if kind != kindAll && kind != k {
			continue
		}
		entry := trash.FindByName(resolveTrashBase(mode, cwd, k), name)
		if entry == nil {
			continue
		}
		if found != nil {
			return nil, kind, fmt.Errorf("'%s' is in the trash as a skill and as an agent; pick one with 'trash skills' or 'trash agents' instead of --all", name)
		}
		found, foundKind = entry, k
	}
	if found == nil {
		return nil, kind, fmt.Errorf("'%s' not found in trash", name)
	}
	return found, foundKind, nil
}

func trashList(mode runMode, cwd string, noTUI bool, kind resourceKindFilter) error {
	items := trashItems(mode, cwd, kind)

	if len(items) == 0 {
		ui.Done(ui.MarkNone, "Trash is empty", 0)
		return nil
	}

	if kind == kindAll {
		// Sort merged list by date (newest first)
		sort.Slice(items, func(i, j int) bool {
			return items[i].Date.After(items[j].Date)
		})
	}

	if shouldLaunchTUI(noTUI, nil) {
		modeLabel := "global"
		if mode == modeProject {
			modeLabel = "project"
		}
		skillTrashBase := resolveTrashBase(mode, cwd, kindSkills)
		agentTrashBase := resolveTrashBase(mode, cwd, kindAgents)
		cfgPath := resolveTrashCfgPath(mode, cwd)
		destDir, err := resolveSourceDir(mode, cwd, kindSkills)
		if err != nil {
			return err
		}
		agentDestDir, err := resolveSourceDir(mode, cwd, kindAgents)
		if err != nil {
			return err
		}
		follow, err := resolveTrashFollow(mode, cwd)
		if err != nil {
			return err
		}
		return runTrashTUI(items, kind, skillTrashBase, agentTrashBase, destDir, agentDestDir, cfgPath, modeLabel, follow,
			func(restored []string) error { return reconcileRestoredSkills(mode, cwd, restored...) },
			func() (func() error, error) { return trackRestoredAgents(mode, cwd) })
	}

	var totalSize int64
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = item.Name
		totalSize += item.Size
	}
	width := ui.RowWidth(names...)
	fmt.Println(theme.Primary().Bold(true).Render("Trash"))
	for _, item := range items {
		value := formatBytes(item.Size) + ui.DimText(" · "+timeAgo(item.Date))
		if item.LinkTarget != "" {
			value = "link → " + utils.FoldHomePath(item.LinkTarget) + ui.DimText(" · "+timeAgo(item.Date))
		}
		if kind == kindAll && item.Kind == "agent" {
			value = "agent · " + value
		}
		if trash.IsPluginCopy(item.Name) {
			value = cmp.Or(plugin.CopyPlugin(item.Path), "plugin copy") + " · " + value
		}
		ui.Row(ui.MarkNone, item.Name, value, width)
	}

	fmt.Println()
	ui.Done(ui.MarkNone, fmt.Sprintf("%s, %s", plural(len(items), "item"), formatBytes(totalSize)), 0)
	ui.Note("Each item is removed for good 7 days after it was trashed")

	return nil
}

// Keep the undo command in the original scope even when run inside a project.
func trashRestoreCommand(name, flags string) string {
	if flags == "" {
		flags = " --global"
	}
	if strings.HasPrefix(name, "-") {
		return "skillshare trash restore" + flags + " -- " + shellArg(name)
	}
	return "skillshare trash restore " + shellArg(name) + flags
}

func trashRestore(mode runMode, cwd string, args []string, kind resourceKindFilter) error {
	start := time.Now()

	name, err := parseSingleName(args, "skill", printTrashHelp)
	if err != nil {
		return err
	}

	cfgPath := resolveTrashCfgPath(mode, cwd)
	if mode == modeProject {
		release, err := lockProjectChange(cwd, false, false)
		if err != nil {
			logTrashOp(cfgPath, "restore", 0, name, start, err)
			return err
		}
		defer release()
	}

	entry, kind, err := findTrashItem(mode, cwd, name, kind)
	if err != nil {
		logTrashOp(cfgPath, "restore", 0, name, start, err)
		return err
	}

	destDir, err := resolveSourceDir(mode, cwd, kind)
	if err != nil {
		logTrashOp(cfgPath, "restore", 0, name, start, err)
		return err
	}

	if kind == kindAgents {
		agents, err := trackRestoredAgents(mode, cwd)
		if err == nil {
			err = uninstall.RestoreAgent(entry, destDir, nil)
		}
		if err == nil {
			err = agents()
		}
		if err != nil {
			logTrashOp(cfgPath, "restore", 0, name, start, err)
			return err
		}
	} else {
		follow, err := resolveTrashFollow(mode, cwd)
		if err != nil {
			logTrashOp(cfgPath, "restore", 0, name, start, err)
			return err
		}
		if err := uninstall.Restore(entry, destDir, follow, nil); err != nil {
			logTrashOp(cfgPath, "restore", 0, name, start, err)
			return err
		}
		if mode != modeProject {
			if err := uninstall.IgnoreRestoredRepos(destDir, entry.Name); err != nil {
				logTrashOp(cfgPath, "restore", 0, name, start, err)
				return err
			}
		}
		if trash.IsPluginCopy(entry.Name) {
			ui.Row(ui.MarkOK, "Restore", name+ui.DimText(" → "+utils.FoldHomePath(trash.PluginCopiesDir())+" · trashed "+timeAgo(entry.Date)), ui.RowWidth("Restore"))
			logTrashOp(cfgPath, "restore", 1, name, start, nil)
			return nil
		}
		if err := reconcileRestoredSkills(mode, cwd, entry.Name); err != nil {
			logTrashOp(cfgPath, "restore", 0, name, start, err)
			return err
		}
	}

	ui.Row(ui.MarkOK, "Restore", name+ui.DimText(" → "+utils.FoldHomePath(destDir)+" · trashed "+timeAgo(entry.Date)), ui.RowWidth("Restore"))
	syncHint := "skillshare sync"
	if kind == kindAgents {
		syncHint = "skillshare sync agents"
	}
	ui.Next(syncHint, "link it into your targets again")

	logTrashOp(cfgPath, "restore", 1, name, start, nil)
	return nil
}

func trashDelete(mode runMode, cwd string, args []string, kind resourceKindFilter) error {
	start := time.Now()
	name, err := parseSingleName(args, "skill", printTrashHelp)
	if err != nil {
		return err
	}

	cfgPath := resolveTrashCfgPath(mode, cwd)

	entry, foundKind, err := findTrashItem(mode, cwd, name, kind)
	resourceKind := ""
	if foundKind != kindAll {
		resourceKind = trashKindName(trash.TrashEntry{Name: name, Kind: foundKind.SingularNoun()})
	}
	if err != nil {
		logTrashItemOp(cfgPath, "delete", 0, name, resourceKind, start, err)
		return err
	}

	if err := trash.Delete(entry.Path); err != nil {
		cmdErr := fmt.Errorf("failed to delete '%s': %w", name, err)
		logTrashItemOp(cfgPath, "delete", 0, name, resourceKind, start, cmdErr)
		return cmdErr
	}

	ui.Done(ui.MarkOK, "Permanently deleted "+name, time.Since(start))
	logTrashItemOp(cfgPath, "delete", 1, name, resourceKind, start, nil)
	return nil
}

func trashEmpty(mode runMode, cwd string, kind resourceKindFilter, force bool) error {
	start := time.Now()
	cfgPath := resolveTrashCfgPath(mode, cwd)

	items := trashItems(mode, cwd, kind)

	if len(items) == 0 {
		ui.Done(ui.MarkNone, "Trash is already empty", 0)
		return nil
	}

	if !force {
		count := plural(len(items), "item")
		if kind == kindAll {
			counts := map[string]int{}
			for _, item := range items {
				counts[trashKindName(item)]++
			}
			var kinds []string
			for _, kind := range []string{"skill", "agent", "plugin copy"} {
				if counts[kind] > 0 {
					kinds = append(kinds, plural(counts[kind], kind))
				}
			}
			count += " (" + strings.Join(kinds, ", ") + ")"
		}
		ui.Warning("This will permanently delete %s from trash", count)
		ok, err := ui.ConfirmAction("Continue?", false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("deleted")
			return nil
		}
	}

	removed := 0
	for _, item := range items {
		if err := trash.Delete(item.Path); err != nil {
			cmdErr := fmt.Errorf("failed to delete '%s': %w", item.Name, err)
			logTrashOp(cfgPath, "empty", removed, "", start, cmdErr)
			return cmdErr
		}
		removed++
	}

	ui.Done(ui.MarkOK, fmt.Sprintf("Emptied trash: %s permanently deleted", plural(removed, "item")), time.Since(start))
	logTrashOp(cfgPath, "empty", removed, "", start, nil)
	return nil
}

func resolveTrashBase(mode runMode, cwd string, kind resourceKindFilter) string {
	if kind == kindAgents {
		if mode == modeProject {
			return trash.ProjectAgentTrashDir(cwd)
		}
		return trash.AgentTrashDir()
	}
	if mode == modeProject {
		return trash.ProjectTrashDir(cwd)
	}
	return trash.TrashDir()
}

// reconcileRestoredSkills puts restored project skills back in the project
// config, lockfile and .gitignore, which uninstall dropped. Global mode keeps
// them only in the metadata that restore already put back.
func reconcileRestoredSkills(mode runMode, cwd string, restored ...string) error {
	if mode != modeProject {
		return nil
	}
	cfg, err := config.LoadProject(cwd)
	if err != nil {
		return fmt.Errorf("failed to load project config: %w", err)
	}
	source := cfg.EffectiveSkillsSource(cwd)
	store, err := install.LoadMetadata(source)
	if err != nil {
		return err
	}
	return config.ReconcileProjectSkills(cwd, cfg, store, source, restored...)
}

// trackRestoredAgents returns a function to call after agents were restored: it
// puts them back in a project's config and lockfile.
func trackRestoredAgents(mode runMode, cwd string) (func() error, error) {
	if mode != modeProject {
		return func() error { return nil }, nil
	}
	cfg, err := config.LoadProject(cwd)
	if err != nil {
		return nil, fmt.Errorf("failed to load project config: %w", err)
	}
	agents, _, err := openProjectAgents(cwd, cfg, false)
	if err != nil {
		return nil, err
	}
	return func() error { return agents.Reconcile() }, nil
}

func resolveTrashFollow(mode runMode, cwd string) (*sourcewalk.Follow, error) {
	if mode == modeProject {
		cfg, err := config.LoadProject(cwd)
		if err != nil {
			return nil, fmt.Errorf("failed to load project config: %w", err)
		}
		return projectSkillsWalk(cwd, cfg).Follow, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return cfg.SkillsWalk().Follow, nil
}

func resolveSourceDir(mode runMode, cwd string, kind resourceKindFilter) (string, error) {
	if mode == modeProject {
		projCfg, err := config.LoadProject(cwd)
		if err != nil {
			return "", fmt.Errorf("failed to load project config: %w", err)
		}
		if kind == kindAgents {
			return projCfg.EffectiveAgentsSource(cwd), nil
		}
		return projCfg.EffectiveSkillsSource(cwd), nil
	}
	if kind == kindAgents {
		cfg, err := config.Load()
		if err != nil {
			return "", fmt.Errorf("failed to load config: %w", err)
		}
		return cfg.EffectiveAgentsSource(), nil
	}
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}
	return cfg.EffectiveSkillsSource(), nil
}

// formatAge is an alias for the shared formatDurationShort.
func resolveTrashCfgPath(mode runMode, cwd string) string {
	if mode == modeProject {
		return config.ProjectConfigPath(cwd)
	}
	return config.ConfigPath()
}

func logTrashOp(cfgPath string, action string, count int, name string, start time.Time, cmdErr error) {
	logTrashItemOp(cfgPath, action, count, name, "", start, cmdErr)
}

func logTrashItemOp(cfgPath string, action string, count int, name, resourceKind string, start time.Time, cmdErr error) {
	e := oplog.NewEntry("trash", statusFromErr(cmdErr), time.Since(start))
	a := map[string]any{"action": action}
	if count > 0 {
		a["items"] = count
	}
	if name != "" {
		a["name"] = name
	}
	if resourceKind != "" {
		a["kind"] = resourceKind
	}
	e.Args = a
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

// trashKindName says what a trash entry holds.
func trashKindName(entry trash.TrashEntry) string {
	switch {
	case entry.Kind == "agent":
		return "agent"
	case trash.IsPluginCopy(entry.Name):
		return "plugin copy"
	}
	return "skill"
}

func printTrashHelp() {
	printHelp("skillshare trash [skills|agents] <command> [options]", "Manage uninstalled skills and agents, and pruned plugin copies, in the trash. Without a kind or --all, only skills and plugin copies.",
		helpGroup{title: "Commands", rows: []helpRow{
			{"list, ls", "List trashed items (interactive TUI in TTY); skills or agents can also follow list or ls"},
			{"restore <name>", "Restore most recent trashed version to where it was"},
			{"delete, rm <name>", "Permanently delete a single item from trash"},
			{"empty", "Permanently delete all items from trash"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--", "End options before a restore or delete name starting with -"},
			{"-f, --force", "empty: skip the confirmation"},
			{"--all", "Include both skills and agents"},
			{"--no-tui", "Disable interactive TUI, use plain text output"},
			{"-p, --project", "Use project-level trash"},
			{"-g, --global", "Use global trash"},
		}},
		helpExamples(
			helpRow{"skillshare trash list", "Interactive TUI (in TTY)"},
			helpRow{"skillshare trash list --no-tui", "Plain text output"},
			helpRow{"skillshare trash restore my-skill", "Restore from trash"},
			helpRow{"skillshare trash restore my-skill -p", "Restore in project mode"},
			helpRow{"skillshare trash delete my-skill", "Permanently delete from trash"},
			helpRow{"skillshare trash empty", "Empty the trash"},
			helpRow{"skillshare trash empty --force", "Empty without asking (scripts)"},
			helpRow{"skillshare trash agents list", "List trashed agents"},
			helpRow{"skillshare trash agents restore tutor", "Restore an agent from trash"},
			helpRow{"skillshare trash --all list", "List trashed skills + agents"},
			helpRow{"skillshare trash --all empty", "Empty both"},
		),
	)
}
