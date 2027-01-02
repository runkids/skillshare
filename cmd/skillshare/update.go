package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// updateOptions holds parsed arguments for update command
type updateOptions struct {
	names        []string // positional args (0+)
	groups       []string // --group/-G values (repeatable)
	all          bool
	dryRun       bool
	force        bool
	merge        bool // 3-way merge upstream changes into skills edited since install
	skipAudit    bool
	diff         bool
	threshold    string
	auditVerbose bool
	prune        bool
	discover     bool // --discover: also install skills added to their source since the last install or update
	jsonOutput   bool
}

// updateJSONOutput is the JSON representation for update --json output.
type updateJSONOutput struct {
	Warnings       []string         `json:"warnings,omitempty"`
	Updated        int              `json:"updated"`
	UpToDate       int              `json:"up_to_date,omitempty"`
	Skipped        int              `json:"skipped"`
	SecurityFailed int              `json:"security_failed"`
	Pruned         int              `json:"pruned"`
	DryRun         bool             `json:"dry_run"`
	Duration       string           `json:"duration"`
	Items          []updateJSONItem `json:"items"`
	// NewSkills are the skills added upstream that this update recorded as
	// seen without installing them, in the form check --json reports them.
	NewSkills           []checkNewSkill             `json:"new_skills"`
	MissingTrackedRepos *missingTrackedReposSummary `json:"missing_tracked_repos,omitempty"`
	Error               string                      `json:"error,omitempty"`
}

// missingTrackedReposSummary aggregates tracked repos declared in metadata whose
// clone directories are absent on disk, so the per-item error stays concise while
// the recovery hint is surfaced once. See issue #212.
type missingTrackedReposSummary struct {
	Names []string `json:"names"`
	Hint  string   `json:"hint"`
}

type updateJSONItem struct {
	Name   string `json:"name"`
	Type   string `json:"type"`   // "repo" or "skill"
	Status string `json:"status"` // "updated", "merged", "conflict", "skipped", "failed", "security_blocked", "installed" (--discover)
	Error  string `json:"error,omitempty"`
}

// parseUpdateArgs parses command line arguments for the update command.
// Returns (opts, showHelp, error).
func parseUpdateArgs(args []string) (*updateOptions, bool, error) {
	opts := &updateOptions{}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--all" || arg == "-a":
			opts.all = true
		case arg == "--dry-run" || arg == "-n":
			opts.dryRun = true
		case arg == "--force" || arg == "-f":
			opts.force = true
		case arg == "--merge":
			opts.merge = true
		case arg == "--skip-audit":
			opts.skipAudit = true
		case arg == "--audit-threshold" || arg == "--threshold" || arg == "-T":
			i++
			if i >= len(args) {
				return nil, false, fmt.Errorf("%s requires a value", arg)
			}
			threshold, err := normalizeInstallAuditThreshold(args[i])
			if err != nil {
				return nil, false, err
			}
			opts.threshold = threshold
		case arg == "--diff":
			opts.diff = true
		case arg == "--audit-verbose":
			opts.auditVerbose = true
		case arg == "--prune":
			opts.prune = true
		case arg == "--discover":
			opts.discover = true
		case arg == "--json":
			opts.jsonOutput = true
		case arg == "--group" || arg == "-G":
			i++
			if i >= len(args) {
				return nil, false, fmt.Errorf("--group requires a value")
			}
			opts.groups = append(opts.groups, args[i])
		case arg == "--help" || arg == "-h":
			return nil, true, nil
		case strings.HasPrefix(arg, "-"):
			return nil, false, fmt.Errorf("unknown option: %s", arg)
		default:
			opts.names = append(opts.names, arg)
		}
	}

	if opts.all && (len(opts.names) > 0 || len(opts.groups) > 0) {
		return nil, false, fmt.Errorf("--all cannot be used with skill names or --group")
	}
	if opts.merge && opts.force {
		return nil, false, fmt.Errorf("--merge cannot be used with --force")
	}
	if opts.discover && opts.dryRun {
		return nil, false, fmt.Errorf("--discover cannot be used with --dry-run")
	}

	if len(opts.names) == 0 && len(opts.groups) == 0 && !opts.all {
		return nil, true, fmt.Errorf("specify a skill or repo name, or use --all")
	}

	return opts, false, nil
}

func cmdUpdate(args []string) (cmdErr error) {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--audit-threshold", "--threshold", "-T", "--group", "-G")
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	defer useHintScope(mode)()
	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	// Extract kind filter (e.g. "skillshare update agents")
	kind, rest := parseKindArg(rest)

	// Agent-only update: dispatch to correct scope
	if kind == kindAgents {
		if mode == modeProject {
			return cmdUpdateAgentsProject(rest, cwd, start)
		}
		cfg, loadErr := config.Load()
		if loadErr != nil {
			if hasFlag(rest, "--json") {
				return writeJSONError(loadErr)
			}
			return loadErr
		}
		return cmdUpdateAgents(rest, cfg, start)
	}

	if mode == modeProject {
		// Parse opts for logging (cmdUpdateProject parses again internally)
		projOpts, _, _ := parseUpdateArgs(rest)
		if projOpts != nil && projOpts.jsonOutput {
			restore := suppressUIToDevnull()
			result, err := cmdUpdateProject(rest, cwd)
			restore()
			logUpdateOp(config.ProjectConfigPath(cwd), rest, projOpts, "project", start, err, result)
			return updateOutputJSON(result, projOpts.dryRun, true, start, err)
		}
		result, err := cmdUpdateProject(rest, cwd)
		logUpdateOp(config.ProjectConfigPath(cwd), rest, projOpts, "project", start, err, result)
		return err
	}

	opts, showHelp, parseErr := parseUpdateArgs(rest)
	if showHelp {
		printUpdateHelp()
		return parseErr
	}
	if parseErr != nil {
		return parseErr
	}

	cfg, err := config.Load()
	if err != nil {
		if opts.jsonOutput {
			return writeJSONError(err)
		}
		return err
	}
	if opts.threshold == "" {
		opts.threshold = resolveAuditPolicy(cfg.Audit, auditOptions{}).Threshold
	}
	sourcePath := utils.ResolveSymlink(cfg.EffectiveSkillsSource())
	walk := cfg.SkillsWalk()

	// In JSON mode, redirect all UI output to stderr early so the
	// header, step, spinner, and handler output don't corrupt stdout.
	jsonUI := newJSONUISuppressor(opts.jsonOutput)
	defer jsonUI.Flush()

	jsonWriteError := func(err error) error {
		jsonUI.Flush()
		return writeJSONError(err)
	}
	jsonWriteResult := func(result *updateResult, cmdErr error) error {
		jsonUI.Flush()
		return updateOutputJSON(result, opts.dryRun, false, start, cmdErr)
	}

	metaStore, err := install.LoadMetadataWithMigration(sourcePath, "")
	if err != nil {
		if opts.jsonOutput {
			return jsonWriteError(err)
		}
		return err
	}

	uc := &updateContext{sourcePath: sourcePath, registryDir: cfg.RegistryDir, opts: opts, parseOpts: parseOptsFromConfig(cfg), follow: walk.Follow}
	uc.reconcile = func(...string) error {
		store, err := install.LoadMetadataWithMigration(sourcePath, "")
		if err != nil {
			return err
		}
		return config.ReconcileGlobalSkills(cfg, store)
	}
	defer func() {
		uc.commands.Close()
		if uc.setUpErr != nil && !errors.Is(cmdErr, uc.setUpErr) {
			cmdErr = errors.Join(uc.setUpErr, cmdErr)
		}
	}()

	// --- Resolve targets ---
	var targets []updateTarget
	var refused refusedFolders
	seen := map[string]bool{}
	changed, resolveWarnings, err := setUpCLISkills(uc, metaStore, walk)
	if err == nil && changed {
		metaStore, err = install.LoadMetadataWithMigration(sourcePath, "")
	}
	if err != nil {
		logUpdateOp(config.ConfigPath(), opts.names, opts, "global", start, err, nil)
		if opts.jsonOutput {
			return jsonWriteError(err)
		}
		return err
	}

	if opts.all {
		// Recursive discovery for --all
		scanSpinner := ui.StartSpinner("Scanning skills...")
		walkRoot := sourcePath
		repos, _ := install.GetTrackedRepos(walkRoot, walk)
		nested := install.NestedInstalls(walkRoot, metaStore, repos)
		err := sourcewalk.Walk(walkRoot, walk, func(path string, info os.FileInfo, err error) error {
			if err != nil || path == walkRoot {
				return nil
			}
			if info.IsDir() && utils.IsHidden(info.Name()) {
				return filepath.SkipDir
			}

			// Followed checkouts are skipped whatever their name: a root SKILL.md
			// would otherwise schedule them as a regular update below.
			if info.IsDir() {
				if warning, skip := followedRepoSkipped(walk, walkRoot, path); skip {
					if warning != "" {
						resolveWarnings = append(resolveWarnings, warning)
					}
					return filepath.SkipDir
				}
				target, ok, warning := refused.updateTargetForDir(walkRoot, path, metaStore, nested, walk.Follow, parseOptsFromConfig(cfg))
				if warning != "" {
					resolveWarnings = append(resolveWarnings, warning)
				}
				if ok {
					seen[target.name] = true
					targets = append(targets, target)
					return filepath.SkipDir
				}
			}
			return nil
		})
		scanSpinner.Stop()
		if err != nil {
			if opts.jsonOutput {
				return jsonWriteError(err)
			}
			return fmt.Errorf("failed to scan skills: %w", err)
		}
		resolveWarnings = append(resolveWarnings, ssync.SourceLinkWarnings(walk, false)...)
		missingRepos, _ := install.GetMissingTrackedRepos(sourcePath, walk)
		for _, repo := range missingRepos {
			if !seen[repo.Name] {
				seen[repo.Name] = true
				targets = append(targets, updateTarget{name: repo.Name, path: filepath.Join(sourcePath, filepath.FromSlash(repo.Name)), isRepo: true})
			}
		}
	} else {
		bundleNames := configuredBundleNames("", &resolveWarnings)
		items := &updatableItems{sourceDir: sourcePath, walks: []sourcewalk.Options{walk}, store: metaStore}
		// Resolve by specific names/groups
		for _, name := range opts.names {
			clean, _ := install.ExplicitRootName(name)
			if bErr := install.BundleSkillError(clean, metaStore.GetByPath(clean)); bErr != nil {
				resolveWarnings = append(resolveWarnings, bErr.Error())
				continue
			}

			// Glob pattern matching (e.g. "core-*", "_team-?")
			if isGlobPattern(name) {
				for _, m := range items.expandUpdateGlob(name, &resolveWarnings) {
					if !seen[m.name] {
						seen[m.name] = true
						targets = append(targets, m)
					}
				}
				continue
			}

			if isGroupDir(name, sourcePath, metaStore, walk.Follow) {
				groupMatches, groupErr := resolveGroupWithStore(name, sourcePath, metaStore, walk)
				if groupErr != nil {
					resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: %v", name, groupErr))
					continue
				}
				if len(groupMatches) == 0 {
					resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("update", name, fmt.Sprintf("%s: no updatable skills in group", name), bundleNames))
					continue
				}
				ui.Note(fmt.Sprintf("'%s' is a group — expanding to %s", name, plural(len(groupMatches), "updatable skill")))
				for _, m := range groupMatches {
					if !seen[m.name] {
						seen[m.name] = true
						targets = append(targets, m)
					}
				}
				continue
			}

			match, err := items.byBasename(name)
			if err != nil {
				resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("update", name, fmt.Sprintf("%s: %v", name, err), bundleNames))
				continue
			}
			if !seen[match.name] {
				seen[match.name] = true
				targets = append(targets, match)
			}
		}

		for _, group := range opts.groups {
			groupMatches, err := resolveGroupWithStore(group, sourcePath, metaStore, walk)
			if err != nil {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("--group %s: %v", group, err))
				continue
			}
			if len(groupMatches) == 0 {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("--group %s: no updatable skills in group", group))
				continue
			}
			for _, m := range groupMatches {
				if !seen[m.name] {
					seen[m.name] = true
					targets = append(targets, m)
				}
			}
		}
	}

	printWarningLines(resolveWarnings, opts.jsonOutput)

	if len(targets) == 0 {
		if opts.all {
			if opts.jsonOutput {
				return jsonWriteResult(&updateResult{skipped: len(refused), items: refused, resolveWarnings: resolveWarnings}, nil)
			}
			ui.UpdateSummary(ui.UpdateStats{Skipped: len(refused)})
			return nil
		}
		noTargetsErr := fmt.Errorf("no valid skills to update")
		if len(resolveWarnings) == 0 {
			noTargetsErr = fmt.Errorf("no skills found")
		}
		if opts.jsonOutput {
			if len(resolveWarnings) > 0 {
				noTargetsErr = fmt.Errorf("%w: %s", noTargetsErr, strings.Join(resolveWarnings, "; "))
			}
			return jsonWriteError(noTargetsErr)
		}
		return noTargetsErr
	}

	// --- Execute ---
	if len(targets) == 1 {
		// Single target: verbose path
		t := targets[0]

		var r updateResult
		var updateErr error
		if t.isRepo {
			if mr, missing := missingTrackedRepoResult(t); missing {
				r = mr
			} else {
				r, updateErr = updateTrackedRepo(uc, t.name)
			}
		} else {
			r, updateErr = updateSingleSkill(uc, t.name)
		}

		refused.addTo(&r, updateErr, opts)
		var opNames []string
		if opts.all {
			opNames = []string{"--all"}
		} else {
			opNames = opts.names
		}
		logUpdateOp(config.ConfigPath(), opNames, opts, "global", start, cmp.Or(updateErr, uc.setUpErr), &r)
		if opts.jsonOutput {
			r.resolveWarnings = append(resolveWarnings, r.resolveWarnings...)
			return jsonWriteResult(&r, updateErr)
		}
		displayMissingTrackedReposWarning(sourcePath, r.missingTrackedRepos, false)
		return updateErr
	}

	// Multiple targets: batch path
	batchResult, batchErr := executeBatchUpdate(uc, targets, refused...)

	// Build oplog names
	var opNames []string
	if opts.all {
		opNames = []string{"--all"}
	} else {
		opNames = append(opNames, opts.names...)
		for _, g := range opts.groups {
			opNames = append(opNames, "--group="+g)
		}
	}
	logUpdateOp(config.ConfigPath(), opNames, opts, "global", start, cmp.Or(batchErr, uc.setUpErr), &batchResult)

	if opts.jsonOutput {
		batchResult.resolveWarnings = append(resolveWarnings, batchResult.resolveWarnings...)
		return jsonWriteResult(&batchResult, batchErr)
	}
	return batchErr
}

// updateOutputJSON converts an update result to JSON and writes to stdout.
func updateOutputJSON(result *updateResult, dryRun, isProject bool, start time.Time, updateErr error) error {
	// No result means the update never started, so there is nothing to count.
	if result == nil && updateErr != nil {
		return writeJSONError(updateErr)
	}
	output := updateJSONOutput{
		DryRun:    dryRun,
		Duration:  formatDuration(start),
		NewSkills: []checkNewSkill{},
	}
	if result != nil {
		output.Warnings = result.resolveWarnings
		output.Updated = result.updated
		output.UpToDate = result.upToDate
		output.Skipped = result.skipped
		output.SecurityFailed = result.securityFailed + result.newBlocked
		output.Pruned = result.pruned
		output.Items = result.items
		if result.newSkills != nil {
			output.NewSkills = result.newSkills
		}
		if len(result.missingTrackedRepos) > 0 {
			output.MissingTrackedRepos = &missingTrackedReposSummary{
				Names: result.missingTrackedRepos,
				Hint:  missingTrackedRepoHint(isProject),
			}
		}
	}
	if updateErr != nil {
		output.Error = updateErr.Error()
	}
	return writeJSONResult(&output, updateErr)
}

func logUpdateOp(cfgPath string, names []string, opts *updateOptions, mode string, start time.Time, cmdErr error, result *updateResult) {
	status := statusFromErr(cmdErr)
	if result != nil && result.updated > 0 && (result.securityFailed > 0 || cmdErr != nil) {
		status = "partial"
	}
	e := oplog.NewEntry("update", status, time.Since(start))
	a := map[string]any{"mode": mode}
	if opts != nil {
		if opts.all {
			a["all"] = true
		}
		if len(names) == 1 {
			a["name"] = names[0]
		} else if len(names) > 1 {
			a["names"] = names
		}
		if opts.force {
			a["force"] = true
		}
		if opts.merge {
			a["merge"] = true
		}
		if opts.dryRun {
			a["dry_run"] = true
		}
		if opts.skipAudit {
			a["skip_audit"] = true
		}
		if opts.threshold != "" {
			a["threshold"] = opts.threshold
		}
		if opts.diff {
			a["diff"] = true
		}
		if opts.prune {
			a["prune"] = true
		}
		if opts.discover {
			a["discover"] = true
		}
	} else if len(names) == 1 {
		a["name"] = names[0]
	} else if len(names) > 1 {
		a["names"] = names
	}
	if result != nil {
		if result.updated > 0 {
			a["updated"] = result.updated
		}
		if result.securityFailed > 0 {
			a["security_failed"] = result.securityFailed
		}
		if result.upToDate > 0 {
			a["up_to_date"] = result.upToDate
		}
		if result.skipped > 0 {
			a["skipped"] = result.skipped
		}
		if result.pruned > 0 {
			a["pruned"] = result.pruned
		}
	}
	e.Args = a
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func printUpdateHelp() {
	printHelp("skillshare update <name>... [options]\n       skillshare update [agents] <name|--all> [options]\n       skillshare update --group <group> [options]\n       skillshare update --all [options]", "Update one or more skills or tracked repositories.\n\nFor tracked repos (_repo-name): runs git pull\nFor regular skills: reinstalls from stored source metadata\n(--all, --group, and several names at once skip skills already at the\nupstream commit)\n\nIf a positional name matches a group directory (not a repo or skill), it is\nautomatically expanded to all updatable skills in that group.\n\nSafety: Tracked repos with uncommitted changes and skills edited since\ninstall are skipped by default, and updates with audit findings at/above\nthe block threshold are blocked before publication. Use --force to override\nboth, or --merge to keep a skill's edits and merge upstream changes into it;\n--skip-audit skips scanning entirely.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"name...", "Skill name(s) or tracked repo name(s)\nSupports glob patterns (e.g. \"core-*\", \"_team-?\")"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"-a, --all", "Update all tracked repos + skills with metadata"},
			{"-G, --group <name>", "Update all updatable skills in a group (repeatable)"},
			{"--merge", "Merge upstream changes into skills and agents edited since\ninstall, keeping the edits; a conflict leaves them unchanged.\nDoes not apply to tracked repos"},
			{"-f, --force", "Discard uncommitted changes and edits to skills or agents, proceed despite\naudit findings, and reinstall skills already at the upstream commit"},
			{"-n, --dry-run", "Preview without making changes"},
			{"--skip-audit", "Skip security audit"},
			{"-T, --audit-threshold, --threshold <t>", ""},
			{"", "Override update audit block threshold (critical|high|medium|low|info;\nshorthand: c|h|m|l|i, plus crit, med)"},
			{"--diff", "Show file-level change summary after update"},
			{"--audit-verbose", "Show detailed per-skill audit findings in batch mode"},
			{"--prune", "Remove stale skills (deleted upstream) instead of warning"},
			{"--discover", "Also install skills added to a source repository since\nyou last installed or updated from it, after the security audit"},
			{"--json", "Output results as JSON"},
			{"-p, --project", "Use project-level config in current directory"},
			{"-g, --global", "Use global config (~/.config/skillshare)"},
		}},
		helpExamples(
			helpRow{"skillshare update my-skill", "Update single skill from source"},
			helpRow{"skillshare update a b c", "Update multiple skills at once"},
			helpRow{"skillshare update \"core-*\"", "Update all matching a glob pattern"},
			helpRow{"skillshare update --group frontend", "Update all skills in frontend/"},
			helpRow{"skillshare update x -G backend", "Mix names and groups"},
			helpRow{"skillshare update _team-skills", "Update tracked repo (git pull)"},
			helpRow{"skillshare update team-skills", "_ prefix is optional for repos"},
			helpRow{"skillshare update --all", "Update all tracked repos + skills"},
			helpRow{"skillshare update --all -T high", "Use HIGH threshold for this run"},
			helpRow{"skillshare update --all --dry-run", "Preview updates"},
			helpRow{"skillshare update my-skill --merge", "Keep your edits and merge upstream"},
			helpRow{"skillshare update _team --force", "Discard uncommitted changes and update"},
			helpRow{"skillshare update --all --prune", "Update all + remove stale skills"},
			helpRow{"skillshare update --all --discover", "Update all + install skills added upstream"},
			helpRow{"skillshare update agents --all", "Update all agents"},
			helpRow{"skillshare update agents tutor", "Update a single agent"},
			helpRow{"skillshare update agents -G demo", "Update all agents in demo/"},
		),
	)
}

// expandUpdateGlob lists the item called exactly pattern, or else the items the
// pattern matches.
func (u *updatableItems) expandUpdateGlob(pattern string, warnings *[]string) []updateTarget {
	targets, err := exactOrGlob(pattern, u.exactly, func() ([]updateTarget, error) {
		matches := u.byGlob(pattern)
		if len(matches) == 0 {
			return nil, fmt.Errorf("%s: no skills match pattern", pattern)
		}
		ui.Note(fmt.Sprintf("Pattern '%s' matched %s", pattern, plural(len(matches), "item")))
		return matches, nil
	})
	if err != nil {
		*warnings = append(*warnings, err.Error())
	}
	return targets
}

// exactly returns the item called name, or nothing when there is none.
func (u *updatableItems) exactly(name string) ([]updateTarget, error) {
	if len(u.withName(name)) > 0 {
		match, err := u.byBasename(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return []updateTarget{match}, nil
	}
	if info, err := os.Stat(filepath.Join(u.sourceDir, name)); err == nil && info.IsDir() {
		return nil, fmt.Errorf("%s is a local skill, nothing to update", name)
	}
	var walk sourcewalk.Options
	if len(u.walks) > 0 {
		walk = u.walks[0]
	}
	_, err := resolveNestedSkillDir(u.sourceDir, name, "source", walk)
	var seen *nameSeenError
	if err == nil || errors.As(err, &seen) {
		return nil, fmt.Errorf("%s: '%s' not found as tracked repo or skill with metadata", name, name)
	}
	return nil, nil
}
