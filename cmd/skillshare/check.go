package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/check"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/ui"
)

// checkRepoResult holds the check result for a tracked repo
type checkRepoResult struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // "up_to_date", "behind", "dirty", "local", "error"
	Behind  int    `json:"behind"`
	Branch  string `json:"branch,omitempty"`
	Message string `json:"message,omitempty"`
}

// checkSkillResult holds the check result for a regular skill
type checkSkillResult struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Version     string `json:"version"`
	Status      string `json:"status"` // "up_to_date", "update_available", "stale", "modified", "local", "error"
	InstalledAt string `json:"installed_at,omitempty"`
	Message     string `json:"message,omitempty"`
	// UpstreamChanged marks a modified skill that update --merge can merge.
	UpstreamChanged bool `json:"upstream_changed,omitempty"`
}

// checkNewSkill is a skill added to a source repository since the user last
// installed or updated from it, and not installed.
type checkNewSkill struct {
	Name string `json:"name"`
	// Source is the repository's clone URL, with Branch when it is not the default.
	Source string `json:"source"`
	Branch string `json:"branch,omitempty"`
	// Path is the skill's folder in the repository, "." for its root.
	Path string `json:"path"`
}

// checkOutput is the JSON output structure
type checkOutput struct {
	TrackedRepos []checkRepoResult  `json:"tracked_repos"`
	Skills       []checkSkillResult `json:"skills"`
	// NewSkills are the skills added upstream that are not installed.
	NewSkills []checkNewSkill `json:"new_skills"`
	// Agents is set only by --all, so check --json keeps its shape.
	Agents *[]check.AgentCheckResult `json:"agents,omitempty"`
	// Warnings names the requested names and groups that were skipped.
	Warnings []string `json:"warnings,omitempty"`
}

// checkOptions holds parsed arguments for check command
type checkOptions struct {
	names  []string // positional (0+ = all)
	groups []string // --group/-G
	json   bool
	diff   bool // --diff: show each skill's changes since install

	// exitCode (--exit-code) makes a check that found anything not up to date
	// exit 1, so CI can gate on it without parsing --json.
	exitCode bool
	// allKinds (--all) checks agents as well as skills.
	allKinds bool

	parseOpts   install.ParseOptions   // source parsing and remote credential authorization
	agentsStore *install.MetadataStore // a project's agent records, nil to read them from disk
}

// collectCheckItems reads metadata and partitions items for parallel checking.
// Returns: tracked repo inputs and the planned skill check, in which skills
// without a remote are already resolved (no network needed).
// projectRoot is the base of relative local sources; "" in global mode.
// follow resolves linked skill directories before they are hashed.
func collectCheckItems(sourceDir, projectRoot string, repos []string, skills []string, follow *sourcewalk.Follow, parseOpts install.ParseOptions) ([]check.RepoCheckInput, *check.Resolution) {
	var repoInputs []check.RepoCheckInput
	for _, repo := range repos {
		repoInputs = append(repoInputs, check.RepoCheckInput{
			Name:         repo,
			RepoPath:     filepath.Join(sourceDir, repo),
			SourceDir:    sourceDir,
			Follow:       follow,
			ParseOptions: parseOpts,
		})
	}

	// Load centralized metadata store once for all skills.
	store := install.LoadMetadataOrNew(sourceDir)

	checkSkills := make([]check.Skill, len(skills))
	for i, skill := range skills {
		checkSkills[i] = check.Skill{Name: skill, Entry: store.GetByPath(skill), Dir: filepath.Join(sourceDir, skill), Follow: follow}
	}

	plan := check.Plan(checkSkills, projectRoot)
	plan.FindNew(store)
	return repoInputs, plan
}

// resolveCheckSkills asks the remotes of a planned skill check in parallel,
// reporting the skill count of each finished remote to progressBar (may be nil).
// It also returns the skills found added upstream.
func resolveCheckSkills(plan *check.Resolution, progressBar *ui.ProgressBar, parseOpts install.ParseOptions) ([]checkSkillResult, []checkNewSkill) {
	// Without a context the check runs to completion, so the error is always nil.
	resolved, _ := plan.Run(context.Background(), check.Options{
		ParseOptions: parseOpts,
		Parallel:     true,
		OnRemoteDone: func(skills int) {
			if progressBar != nil {
				progressBar.Add(skills)
			}
		},
	})
	var results []checkSkillResult
	for _, r := range resolved {
		results = append(results, checkSkillResult{
			Name:            r.Name,
			Source:          r.Source,
			Version:         r.Version,
			Status:          r.Status,
			InstalledAt:     r.InstalledAt,
			Message:         r.Message,
			UpstreamChanged: r.UpstreamChanged,
		})
	}
	var fresh []checkNewSkill
	for _, n := range plan.NewSkills() {
		fresh = append(fresh, checkNewSkill{Name: n.Name, Source: n.RepoURL, Branch: n.Branch, Path: n.Path})
	}
	return results, fresh
}

// parseCheckArgs parses command line arguments for the check command.
// Returns (opts, showHelp, error).
func parseCheckArgs(args []string) (*checkOptions, bool, error) {
	opts := &checkOptions{}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			opts.json = true
		case arg == "--diff":
			opts.diff = true
		case arg == "--exit-code":
			opts.exitCode = true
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
	if opts.diff && opts.json {
		return nil, false, fmt.Errorf("--diff cannot be combined with --json")
	}
	if opts.diff && opts.exitCode {
		return nil, false, fmt.Errorf("--exit-code cannot be combined with --diff")
	}
	if opts.diff && len(opts.names) == 0 && len(opts.groups) == 0 {
		return nil, false, fmt.Errorf("--diff needs a skill name or --group")
	}

	return opts, false, nil
}

// urlBranchSep separates URL and branch in composite grouping keys.
// Tab is used because it cannot appear in URLs (unlike "@" which appears in SSH URLs).
const urlBranchSep = "\t"

// urlBranchKey creates a composite grouping key from a URL and optional branch.
func urlBranchKey(url, branch string) string {
	if branch != "" {
		return url + urlBranchSep + branch
	}
	return url
}

// splitURLBranch splits a composite key back into URL and branch.
func splitURLBranch(key string) (url, branch string) {
	if idx := strings.Index(key, urlBranchSep); idx >= 0 {
		return key[:idx], key[idx+1:]
	}
	return key, ""
}

func cmdCheck(args []string) error {
	err := runCheckCommand(args)
	// With --json every failure is a JSON object on stdout, including the
	// ones found before any check ran (bad flags, missing config).
	var silent *jsonSilentError
	if err != nil && isStructuredOutput(args) && !errors.As(err, &silent) {
		return writeJSONError(err)
	}
	return err
}

func runCheckCommand(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--group", "-G")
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

	// Extract kind filter (e.g. "skillshare check agents" or "--all").
	kind, rest := parseKindArgWithAll(rest)

	scope := "global"
	if mode == modeProject {
		scope = "project"
	}

	opts, showHelp, parseErr := parseCheckArgs(rest)
	if showHelp {
		printCheckHelp()
		return nil
	}
	if parseErr != nil {
		return parseErr
	}

	if opts.diff && kind == kindAgents {
		return fmt.Errorf("--diff compares skills only")
	}
	opts.allKinds = kind == kindAll
	if opts.allKinds && (len(opts.names) > 0 || len(opts.groups) > 0) {
		return fmt.Errorf("--all cannot be combined with names or --group; it checks every skill and agent")
	}

	cfgPath := config.ConfigPath()
	if mode == modeProject {
		cfgPath = config.ProjectConfigPath(cwd)
		if kind == kindAgents {
			projectCfg, loadErr := config.LoadProject(cwd)
			if loadErr != nil {
				err := fmt.Errorf("failed to load project config: %w", loadErr)
				logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, err)
				return err
			}
			_, store, cmdErr := openProjectAgents(cwd, projectCfg, true)
			if cmdErr != nil {
				cmdErr = checkFailure(opts, cmdErr)
			} else {
				cmdErr = renderAgentCheck(projectCfg.EffectiveAgentsSource(cwd), store, cwd, opts, parseOptsFromProjectConfig(projectCfg))
			}
			logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, cmdErr)
			return cmdErr
		}
		cmdErr := cmdCheckProject(cwd, opts)
		logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, cmdErr)
		return cmdErr
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Agent-only check: scan agents source directory and skip repo checks.
	if kind == kindAgents {
		agentsDir := cfg.EffectiveAgentsSource()
		cmdErr := renderAgentCheck(agentsDir, nil, "", opts, parseOptsFromConfig(cfg))
		logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, cmdErr)
		return cmdErr
	}

	opts.parseOpts = parseOptsFromConfig(cfg)

	// No names and no groups → check all (existing behavior)
	if len(opts.names) == 0 && len(opts.groups) == 0 {
		agentsDir := ""
		if opts.allKinds {
			agentsDir = cfg.EffectiveAgentsSource()
		}
		cmdErr := runCheck(cfg.EffectiveSkillsSource(), agentsDir, "", opts, targetNamesFromConfig(cfg.Targets), cfg.SkillsWalk())
		logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, cmdErr)
		return cmdErr
	}

	// Filtered check: resolve targets then check only those
	cmdErr := runCheckFiltered(cfg.EffectiveSkillsSource(), "", opts, cfg.SkillsWalk())
	logCheckOp(cfgPath, 0, 0, 0, 0, scope, start, cmdErr)
	return cmdErr
}

func logCheckOp(cfgPath string, repos, skills, updatesAvailable, errors int, scope string, start time.Time, cmdErr error) {
	// --exit-code reporting outdated items is a finding, not a failed check.
	if isCheckOutdated(cmdErr) {
		cmdErr = nil
	}
	e := oplog.NewEntry("check", statusFromErr(cmdErr), time.Since(start))
	e.Args = map[string]any{
		"repos_checked":     repos,
		"skills_checked":    skills,
		"updates_available": updatesAvailable,
		"errors":            errors,
		"scope":             scope,
	}
	if cmdErr != nil {
		e.Message = cmdErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

// checkFailure returns err, as JSON when --json asks for it.
func checkFailure(opts *checkOptions, err error) error {
	if opts.json {
		return writeJSONError(err)
	}
	return err
}

// runCheck checks every tracked repo and updatable skill in sourceDir, and
// every agent in agentsDir when it is set (--all).
func runCheck(sourceDir, agentsDir, projectRoot string, opts *checkOptions, extraTargetNames []string, walk sourcewalk.Options) error {
	start := time.Now()
	jsonOutput, parseOpts := opts.json, opts.parseOpts
	if err := install.CheckMetadata(sourceDir); err != nil {
		return checkFailure(opts, err)
	}
	if agentsDir != "" && !jsonOutput {
		ui.Section("Skills")
	}

	var scanSpinner *ui.Spinner
	if !jsonOutput {
		scanSpinner = ui.StartSpinner("Scanning skills...")
	}

	repos, err := updatableRepos(sourceDir, walk)
	if err != nil {
		repos = nil
	}
	missingRepos, err := install.GetMissingTrackedRepos(sourceDir, walk)
	if err != nil {
		missingRepos = nil
	}

	skills, err := install.GetUpdatableSkills(sourceDir)
	if err != nil {
		skills = nil
	}
	skills = filterOutRepos(skills, repos)

	if len(repos) == 0 && len(missingRepos) == 0 && len(skills) == 0 {
		if scanSpinner != nil {
			scanSpinner.Stop()
		}
		if !jsonOutput {
			ui.Done(ui.MarkNone, "No tracked repositories or updatable skills found", 0)
			scopedNext("skillshare install <repo> --track", "add a tracked repository")
		}
		return finishCheck(nil, nil, nil, agentsDir, projectRoot, opts)
	}

	// Collect & group
	repoInputs, plan := collectCheckItems(sourceDir, projectRoot, repos, skills, walk.Follow, parseOpts)

	if scanSpinner != nil {
		scanSpinner.Stop()
	}

	// Count total items for meaningful progress (skill count, not URL count)
	total := len(repoInputs) + plan.RemoteSkills()

	// Parallel check with progress bar
	var progressBar *ui.ProgressBar
	if !jsonOutput && total > 0 {
		progressBar = ui.StartProgress("Checking for updates", total)
	}

	repoOnDone := func() {
		if progressBar != nil {
			progressBar.Increment()
		}
	}

	repoOutputs := check.ParallelCheckRepos(repoInputs, repoOnDone)
	skillResults, newSkills := resolveCheckSkills(plan, progressBar, parseOpts)

	if progressBar != nil {
		progressBar.Stop()
	}

	// Convert repo outputs
	repoResults := toRepoResults(repoOutputs)
	for _, repo := range missingRepos {
		repoResults = append(repoResults, checkRepoResult{
			Name:    repo.Name,
			Status:  "missing",
			Message: missingTrackedRepoMessage(sourceDir, repo.Name, projectRoot != ""),
		})
	}

	if !jsonOutput {
		// Display results + summary, with unknown target names in skill-level
		// targets fields among the warnings
		warnings := unknownSkillTargetWarnings(sourceDir, extraTargetNames, walk)
		renderCheckResults(repoResults, skillResults, newSkills, false, warnings, start)
	}
	return finishCheck(repoResults, skillResults, newSkills, agentsDir, projectRoot, opts)
}

// finishCheck closes a whole-source check: it checks the agents when agentsDir
// is set (--all), writes the JSON result, and decides the exit status from
// everything that was checked.
func finishCheck(repos []checkRepoResult, skills []checkSkillResult, newSkills []checkNewSkill, agentsDir, projectRoot string, opts *checkOptions) error {
	tally := tallyCheck(repos, skills)
	output := checkOutput{TrackedRepos: repos, Skills: skills, NewSkills: newSkills}
	if output.NewSkills == nil {
		output.NewSkills = []checkNewSkill{}
	}
	if output.TrackedRepos == nil {
		output.TrackedRepos = []checkRepoResult{}
	}
	if output.Skills == nil {
		output.Skills = []checkSkillResult{}
	}

	if agentsDir != "" {
		if !opts.json {
			ui.Section("Agents")
		}
		agents, err := collectAgentCheck(agentsDir, opts.agentsStore, projectRoot, nil, nil, opts.json, opts.parseOpts)
		if err != nil {
			return err
		}
		for _, a := range agents {
			tally.add(a.Status)
		}
		if opts.json {
			if agents == nil {
				agents = []check.AgentCheckResult{}
			}
			output.Agents = &agents
		} else {
			renderAgentResults(agents)
		}
	}

	if opts.json {
		return writeJSONResult(output, tally.err(opts.exitCode))
	}
	return tally.err(opts.exitCode)
}

// renderCheckResults lists the repos and skills that need attention, then
// closes with what was found. up_to_date items are counted, not listed;
// local skills get their own rows only when showDetails is true (filtered
// check). Skills added upstream follow in their own section.
func renderCheckResults(repoResults []checkRepoResult, skillResults []checkSkillResult, newSkills []checkNewSkill, showDetails bool, warnings []string, start time.Time) {
	type checkRow struct{ mark, name, value string }
	var rows []checkRow
	uncheckedRepos := 0
	dirtyRepos := 0
	upToDateRepos, upToDateSkills, updatableRepos, updatableSkills, local, stale, modified, failed := 0, 0, 0, 0, 0, 0, 0, 0
	mergeable := 0 // modified skills whose upstream also changed

	for _, r := range repoResults {
		switch r.Status {
		case "up_to_date":
			upToDateRepos++
		case "behind":
			updatableRepos++
			rows = append(rows, checkRow{ui.MarkWarn, r.Name, plural(r.Behind, "commit") + " behind"})
		case "local":
			uncheckedRepos++
			rows = append(rows, checkRow{ui.MarkNone, r.Name, r.Message})
		case "dirty":
			dirtyRepos++
			rows = append(rows, checkRow{ui.MarkWarn, r.Name, dirtyRepoText(r)})
		case "error":
			failed++
			rows = append(rows, checkRow{ui.MarkFail, r.Name, r.Message})
		case "missing":
			rows = append(rows, checkRow{ui.MarkWarn, r.Name, r.Message})
		}
	}
	for _, s := range skillResults {
		switch s.Status {
		case "up_to_date":
			upToDateSkills++
		case "local":
			local++
			if showDetails {
				rows = append(rows, checkRow{ui.MarkNone, s.Name, cmp.Or(s.Message, "local source")})
			}
		case "update_available":
			updatableSkills++
			rows = append(rows, checkRow{ui.MarkWarn, s.Name, updateAvailableText(s.Source)})
		case "stale":
			stale++
			rows = append(rows, checkRow{ui.MarkWarn, s.Name, "stale — no longer in the upstream repository"})
		case "modified":
			modified++
			if s.UpstreamChanged {
				mergeable++
			}
			rows = append(rows, checkRow{ui.MarkWarn, s.Name, s.Message})
		case "error":
			failed++
			rows = append(rows, checkRow{ui.MarkFail, s.Name, skillErrorMessage(s)})
		}
	}

	names := make([]string, len(rows))
	for i, r := range rows {
		names[i] = r.name
	}
	width := ui.RowWidth(names...)
	for _, r := range rows {
		ui.Row(r.mark, r.name, r.value, width)
	}
	for _, w := range warnings {
		ui.Warning("Skill targets: %s", w)
	}
	if len(rows)+len(warnings) > 0 {
		fmt.Println()
	}
	renderNewUpstream(newSkills)

	upToDate := upToDateRepos + upToDateSkills
	var mark, text string
	switch {
	case updatableRepos+updatableSkills > 0:
		mark, text = ui.MarkWarn, "Updates available for "+repoSkillCounts(updatableRepos, updatableSkills)
		if upToDate > 0 {
			text += fmt.Sprintf(", %d up to date", upToDate)
		}
	case upToDate > 0:
		mark, text = ui.MarkOK, repoSkillCounts(upToDateRepos, upToDateSkills)+" up to date"
	case stale > 0:
		mark, text = ui.MarkWarn, plural(stale, "skill")+" stale"
	case modified > 0:
		mark, text = ui.MarkWarn, plural(modified, "skill")+" modified locally"
	case dirtyRepos > 0:
		mark, text = ui.MarkWarn, plural(dirtyRepos, "repo")+" with uncommitted changes"
	case uncheckedRepos > 0:
		mark, text = ui.MarkNone, plural(uncheckedRepos, "repo")+" not checked"
		uncheckedRepos = 0
	case local > 0:
		mark, text = ui.MarkNone, plural(local, "local skill")+" skipped"
		local = 0
	default:
		mark, text = ui.MarkNone, "Nothing checked"
	}
	if uncheckedRepos > 0 {
		text += ", " + plural(uncheckedRepos, "repo") + " not checked"
	}
	if local > 0 {
		text += fmt.Sprintf(", %d local skipped", local)
	}
	if stale > 0 && updatableRepos+updatableSkills+upToDate > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d stale", text, stale)
	}
	if modified > 0 && updatableRepos+updatableSkills+upToDate+stale > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d modified locally", text, modified)
	}
	if dirtyRepos > 0 && updatableRepos+updatableSkills+upToDate+stale+modified > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %s with uncommitted changes", text, plural(dirtyRepos, "repo"))
	}
	if failed > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d failed to check", text, failed)
	}
	if len(newSkills) > 0 {
		text += fmt.Sprintf(", %d new upstream", len(newSkills))
	}
	ui.Done(mark, text, time.Since(start))

	var next []string
	if updatableRepos+updatableSkills > 0 {
		next = append(next, "skillshare update --all", "pull the updates")
	}
	if stale > 0 {
		next = append(next, "skillshare update --all --prune", "remove stale skills")
	}
	if mergeable > 0 {
		next = append(next, "skillshare update <name> --merge", "keep local changes and merge upstream changes")
	}
	if len(newSkills) > 0 {
		next = append(next, "skillshare update --all --discover", fmt.Sprintf("also install the %s", plural(len(newSkills), "new skill")))
	}
	if modified > 0 {
		next = append(next, "skillshare check <name> --diff", "see the local changes")
		if mergeable == 0 {
			next = append(next, "skillshare update <name> --force", "discard local changes and reinstall")
		}
	}
	if len(next) > 0 {
		scopedNext(next...)
	}
}

// renderNewUpstream lists the skills added upstream, each with its repository
// and folder dim beside the name. It prints nothing when there are none.
func renderNewUpstream(newSkills []checkNewSkill) {
	if len(newSkills) == 0 {
		return
	}
	ui.Section("New upstream")
	names := make([]string, len(newSkills))
	for i, n := range newSkills {
		names[i] = n.Name
	}
	width := ui.RowWidth(names...)
	for _, n := range newSkills {
		ui.Row(ui.MarkNone, n.Name, ui.DimText(check.RepoLabel(n.Source)+" · "+n.Path), width)
	}
	fmt.Println()
}

// repoSkillCounts names how many repos and skills, leaving out zeros.
func repoSkillCounts(repos, skills int) string {
	var parts []string
	if repos > 0 {
		parts = append(parts, plural(repos, "repo"))
	}
	if skills > 0 {
		parts = append(parts, plural(skills, "skill"))
	}
	return strings.Join(parts, ", ")
}

// updateAvailableText says an update is available, with its source in dim.
func updateAvailableText(source string) string {
	if source == "" {
		return "update available"
	}
	return "update available " + ui.DimText("· "+formatSourceShort(sourceLabel(source)))
}

func toRepoResults(outputs []check.RepoCheckOutput) []checkRepoResult {
	results := make([]checkRepoResult, len(outputs))
	for i, o := range outputs {
		results[i] = checkRepoResult{
			Name:    o.Name,
			Status:  o.Status,
			Behind:  o.Behind,
			Branch:  o.Branch,
			Message: o.Message,
		}
	}
	return results
}

// runCheckFiltered checks only the specified targets (resolved from names/groups).
// Note: unlike runCheck, this intentionally skips warnUnknownSkillTargets because
// filtered checks only verify update status for explicitly named skills/groups.
func runCheckFiltered(sourceDir, projectRoot string, opts *checkOptions, walks ...sourcewalk.Options) error {
	start := time.Now()

	// --- Resolve targets ---
	var resolveSpinner *ui.Spinner
	if !opts.json {
		resolveSpinner = ui.StartSpinner("Resolving skills...")
	}

	checkStore, err := install.LoadMetadata(sourceDir)
	if err != nil {
		if resolveSpinner != nil {
			resolveSpinner.Stop()
		}
		return checkFailure(opts, err)
	}
	var targets []updateTarget
	seen := map[string]bool{}
	var resolveWarnings []string
	bundleNames := configuredBundleNames(projectRoot, &resolveWarnings)
	items := &updatableItems{sourceDir: sourceDir, walks: walks, store: checkStore}
	var follow *sourcewalk.Follow
	if len(walks) > 0 {
		follow = walks[0].Follow
	}

	for _, name := range opts.names {
		// Check group directory first (same logic as update)
		if isGroupDir(name, sourceDir, checkStore, follow) {
			groupMatches, groupErr := resolveGroupWithStore(name, sourceDir, checkStore, walks...)
			if groupErr != nil {
				resolveWarnings = append(resolveWarnings, fmt.Sprintf("%s: %v", name, groupErr))
				continue
			}
			if len(groupMatches) == 0 {
				resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("check", name, fmt.Sprintf("%s: no updatable skills in group", name), bundleNames))
				continue
			}
			if !opts.json {
				ui.Note(fmt.Sprintf("'%s' is a group — expanding to %s", name, plural(len(groupMatches), "updatable skill")))
			}
			for _, m := range groupMatches {
				if !seen[m.name] {
					seen[m.name] = true
					targets = append(targets, m)
				}
			}
			continue
		}

		// A bundle skill is checked with its unpacked plugin.
		clean, _ := install.ExplicitRootName(name)
		if bErr := install.BundleSkillCheckError(clean, checkStore.GetByPath(clean)); bErr != nil {
			resolveWarnings = append(resolveWarnings, bErr.Error())
			continue
		}

		match, err := items.byBasename(name)
		if err != nil {
			resolveWarnings = append(resolveWarnings, notFoundOrBundleHint("check", name, fmt.Sprintf("%s: %v", name, err), bundleNames))
			continue
		}
		if !seen[match.name] {
			seen[match.name] = true
			targets = append(targets, match)
		}
	}

	for _, group := range opts.groups {
		groupMatches, err := resolveGroupWithStore(group, sourceDir, checkStore, walks...)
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

	if resolveSpinner != nil {
		resolveSpinner.Stop()
	}

	// With --json stdout carries the result only: skipped names go in its
	// warnings field, or in the error when nothing is left to check.
	if !opts.json {
		for _, w := range resolveWarnings {
			ui.Warning("%s", w)
		}
	}

	if len(targets) == 0 {
		err := fmt.Errorf("no skills found")
		if len(resolveWarnings) > 0 {
			err = fmt.Errorf("no valid skills to check")
		}
		if opts.json {
			// An empty result would read as "all clear".
			if len(resolveWarnings) > 0 {
				err = fmt.Errorf("%w: %s", err, strings.Join(resolveWarnings, "; "))
			}
			return writeJSONError(err)
		}
		return err
	}

	if opts.diff {
		return runCheckDiff(sourceDir, targets, opts.parseOpts, follow)
	}

	// --- Partition targets for parallel check ---
	var missing []checkRepoResult
	var repoNames []string
	var skillNames []string
	for _, t := range targets {
		if t.isRepo {
			if !install.IsGitRepo(t.path) {
				missing = append(missing, checkRepoResult{Name: t.name, Status: "missing", Message: missingTrackedRepoMessage(sourceDir, t.name, projectRoot != "")})
				continue
			}
			repoNames = append(repoNames, t.name)
		} else {
			skillNames = append(skillNames, t.name)
		}
	}

	repoInputs, plan := collectCheckItems(sourceDir, projectRoot, repoNames, skillNames, follow, opts.parseOpts)

	total := len(repoInputs) + plan.RemoteSkills()
	isSingle := len(targets) == 1

	// Single target: spinner; multiple targets: progress bar
	var progressBar *ui.ProgressBar
	var spinner *ui.Spinner
	if !opts.json && total > 0 {
		if isSingle {
			spinner = ui.StartSpinner("Checking...")
		} else {
			progressBar = ui.StartProgress("Checking targets", total)
		}
	}

	repoOnDone := func() {
		if progressBar != nil {
			progressBar.Increment()
		}
	}

	repoOutputs := check.ParallelCheckRepos(repoInputs, repoOnDone)
	skillResults, newSkills := resolveCheckSkills(plan, progressBar, opts.parseOpts)

	if progressBar != nil {
		progressBar.Stop()
	}
	if spinner != nil {
		spinner.Stop()
	}

	repoResults := append(toRepoResults(repoOutputs), missing...)

	if opts.json {
		output := checkOutput{
			TrackedRepos: repoResults,
			Skills:       skillResults,
			NewSkills:    newSkills,
			Warnings:     resolveWarnings,
		}
		if output.NewSkills == nil {
			output.NewSkills = []checkNewSkill{}
		}
		if output.TrackedRepos == nil {
			output.TrackedRepos = []checkRepoResult{}
		}
		if output.Skills == nil {
			output.Skills = []checkSkillResult{}
		}
		return writeJSONResult(output, checkResultsError(repoResults, skillResults, opts.exitCode))
	}

	// Single target: one row, like update
	if isSingle {
		r := singleCheckStatus(repoResults, skillResults, func(name string) string { return suggestedName(sourceDir, name, follow) })
		ui.Row(r.mark, targets[0].name, r.text+ui.Took(time.Since(start)), ui.RowWidth(targets[0].name))
		if r.next != "" {
			scopedNext(r.next, r.why)
		}
		return checkResultsError(repoResults, skillResults, opts.exitCode)
	}

	// Display results + summary (filtered: show local skills individually)
	renderCheckResults(repoResults, skillResults, newSkills, true, nil, start)

	return checkResultsError(repoResults, skillResults, opts.exitCode)
}

func checkResultsError(repos []checkRepoResult, skills []checkSkillResult, exitCode bool) error {
	return tallyCheck(repos, skills).err(exitCode)
}

func tallyCheck(repos []checkRepoResult, skills []checkSkillResult) checkTally {
	var tally checkTally
	for _, r := range repos {
		tally.add(r.Status)
	}
	for _, s := range skills {
		tally.add(s.Status)
	}
	return tally
}

// checkOutdatedError is what --exit-code returns when every item could be
// checked but some are not up to date.
type checkOutdatedError struct{ count int }

func (e *checkOutdatedError) Error() string {
	return plural(e.count, "item") + " not up to date"
}

func isCheckOutdated(err error) bool {
	var outdated *checkOutdatedError
	return errors.As(err, &outdated)
}

// checkTally counts check statuses for the exit code.
type checkTally struct{ failed, outdated int }

func (c *checkTally) add(status string) {
	switch status {
	case "error":
		c.failed++
	case "up_to_date", "local":
	default:
		c.outdated++
	}
}

// err reports items that failed to check; with exitCode it also reports
// items that are not up to date.
func (c checkTally) err(exitCode bool) error {
	if c.failed > 0 {
		return fmt.Errorf("%s failed to check", plural(c.failed, "item"))
	}
	if exitCode && c.outdated > 0 {
		return &checkOutdatedError{count: c.outdated}
	}
	return nil
}

// skillErrorMessage returns the reason for an "error" skill result, falling
// back to the remote probe for a result that carries none.
func skillErrorMessage(s checkSkillResult) string {
	if s.Message != "" {
		return s.Message
	}
	return "cannot reach remote"
}

// singleCheckResult is the row for a single-target check and the command
// that acts on it, if any.
type singleCheckResult struct {
	mark, text string
	next, why  string
}

// dirtyRepoText is the row of a tracked repo with uncommitted changes.
func dirtyRepoText(r checkRepoResult) string {
	if r.Behind > 0 {
		return "uncommitted changes · " + plural(r.Behind, "commit") + " behind"
	}
	return "uncommitted changes"
}

// singleCheckStatus derives the row for a single-target check. suggested spells
// an item's name for the command in it.
func singleCheckStatus(repos []checkRepoResult, skills []checkSkillResult, suggested func(name string) string) singleCheckResult {
	// Repo results
	for _, r := range repos {
		switch r.Status {
		case "up_to_date":
			return singleCheckResult{mark: ui.MarkOK, text: "up to date"}
		case "behind":
			return singleCheckResult{ui.MarkWarn, plural(r.Behind, "commit") + " behind", "skillshare update " + suggested(r.Name), "pull them"}
		case "local":
			return singleCheckResult{mark: ui.MarkNone, text: r.Message}
		case "dirty":
			if r.Behind > 0 {
				return singleCheckResult{ui.MarkWarn, dirtyRepoText(r), "skillshare update " + suggested(r.Name), "works if the changes already match upstream; lists them if not"}
			}
			return singleCheckResult{mark: ui.MarkWarn, text: dirtyRepoText(r)}
		case "error":
			return singleCheckResult{mark: ui.MarkFail, text: r.Message}
		default:
			return singleCheckResult{mark: ui.MarkWarn, text: r.Message}
		}
	}
	// Skill results
	for _, s := range skills {
		switch s.Status {
		case "up_to_date":
			return singleCheckResult{mark: ui.MarkOK, text: "up to date"}
		case "update_available":
			return singleCheckResult{ui.MarkWarn, updateAvailableText(s.Source), "skillshare update " + suggested(s.Name), "pull the update"}
		case "stale":
			return singleCheckResult{ui.MarkWarn, "stale — no longer in the upstream repository", "skillshare update --all --prune", "remove stale skills"}
		case "modified":
			if s.UpstreamChanged {
				return singleCheckResult{ui.MarkWarn, s.Message, "skillshare update " + suggested(s.Name) + " --merge", "keep your changes and merge upstream's"}
			}
			return singleCheckResult{ui.MarkWarn, s.Message, "skillshare check " + suggested(s.Name) + " --diff", "see the changes; update --force discards them"}
		case "local":
			return singleCheckResult{mark: ui.MarkNone, text: cmp.Or(s.Message, "local source, nothing to compare")}
		case "error":
			return singleCheckResult{mark: ui.MarkFail, text: skillErrorMessage(s)}
		default:
			return singleCheckResult{mark: ui.MarkNone, text: s.Status}
		}
	}
	return singleCheckResult{mark: ui.MarkOK, text: "up to date"}
}

// unknownSkillTargetWarnings names skill-level targets that match no
// configured or known target.
func unknownSkillTargetWarnings(sourceDir string, extraTargetNames []string, walk sourcewalk.Options) []string {
	sp := ui.StartSpinner("Validating skill targets...")
	defer sp.Stop()
	discovered, err := ssync.DiscoverSourceSkills(sourceDir, walk)
	if err != nil {
		return nil
	}
	return findUnknownSkillTargets(discovered, extraTargetNames)
}

// formatSourceShort returns a shortened source for display
func formatSourceShort(source string) string {
	// Remove common prefixes for shorter display
	source = strings.TrimPrefix(source, "https://")
	source = strings.TrimPrefix(source, "http://")
	source = strings.TrimSuffix(source, ".git")
	return source
}

// renderAgentCheck checks the agents in agentsDir and displays the results
// (text or JSON).
func renderAgentCheck(agentsDir string, store *install.MetadataStore, projectRoot string, opts *checkOptions, parseOpts install.ParseOptions) error {
	agentResults, err := collectAgentCheck(agentsDir, store, projectRoot, opts.names, opts.groups, opts.json, parseOpts)
	if err != nil {
		if opts.json {
			return writeJSONError(err)
		}
		return err
	}

	var tally checkTally
	for _, r := range agentResults {
		tally.add(r.Status)
	}
	if opts.json {
		return writeJSONResult(agentResults, tally.err(opts.exitCode))
	}
	renderAgentResults(agentResults)
	return tally.err(opts.exitCode)
}

// collectAgentCheck checks the agents in agentsDir against their recorded
// sources.
func collectAgentCheck(agentsDir string, store *install.MetadataStore, projectRoot string, names, groups []string, quiet bool, parseOpts install.ParseOptions) ([]check.AgentCheckResult, error) {
	agentResults, err := selectAgentCheckResults(agentsDir, store, names, groups)
	if err != nil {
		return nil, err
	}

	check.CompareLocalAgentSources(agentResults, projectRoot)

	trackedIndices := make([]int, 0, len(agentResults))
	tracked := make([]check.AgentCheckResult, 0, len(agentResults))
	for i := range agentResults {
		if agentResults[i].Source != "" {
			trackedIndices = append(trackedIndices, i)
			tracked = append(tracked, agentResults[i])
		}
	}
	if len(tracked) > 0 {
		if quiet {
			check.EnrichAgentResultsWithRemote(tracked, nil, parseOpts)
		} else {
			sp := ui.StartSpinner(fmt.Sprintf("Checking %s...", plural(len(tracked), "tracked agent")))
			check.EnrichAgentResultsWithRemote(tracked, nil, parseOpts)
			sp.Stop()
		}
		for i, idx := range trackedIndices {
			agentResults[idx] = tracked[i]
		}
	}

	return agentResults, nil
}

// renderAgentResults prints one row per agent and the closing line.
func renderAgentResults(agentResults []check.AgentCheckResult) {
	if len(agentResults) == 0 {
		ui.Done(ui.MarkNone, "No agents found", 0)
		return
	}
	names := make([]string, len(agentResults))
	for i, r := range agentResults {
		names[i] = r.Name
	}
	width := ui.RowWidth(names...)
	upToDate, updates, attention, mergeable := 0, 0, 0, 0
	for _, r := range agentResults {
		if r.UpstreamChanged {
			mergeable++
		}
		switch r.Status {
		case "up_to_date":
			upToDate++
			ui.Row(ui.MarkOK, r.Name, "up to date", width)
		case "update_available":
			updates++
			ui.Row(ui.MarkWarn, r.Name, updateAvailableText(r.Source), width)
		case "drifted", "dirty":
			attention++
			ui.Row(ui.MarkWarn, r.Name, r.Message, width)
		case "local":
			text := "local agent"
			if r.Message != "" {
				text = r.Message
			}
			ui.Row(ui.MarkNone, r.Name, text, width)
		case "error":
			attention++
			ui.Row(ui.MarkFail, r.Name, r.Message, width)
		}
	}
	fmt.Println()
	switch {
	case updates > 0:
		ui.Done(ui.MarkWarn, "Updates available for "+plural(updates, "agent"), 0)
	case attention > 0:
		ui.Done(ui.MarkWarn, needVerb(attention, "agent")+" attention", 0)
	case upToDate > 0:
		ui.Done(ui.MarkOK, plural(upToDate, "agent")+" up to date", 0)
	default:
		ui.Done(ui.MarkNone, "No tracked agents to compare", 0)
	}
	var next []string
	if updates > 0 {
		next = append(next, "skillshare update agents --all", "pull the updates")
	}
	if mergeable > 0 {
		next = append(next, "skillshare update agents <name> --merge", "keep local changes and merge upstream changes")
	}
	scopedNext(next...)
}

func printCheckHelp() {
	printHelp("skillshare check [agents] [name...] [options]\n       skillshare check --group <group> [options]", "Check for available updates to tracked repositories and installed skills.\n\nFor tracked repos: fetches from origin and checks if behind\nFor regular skills: compares installed version with remote HEAD\n\nIf no names or groups are specified, all items are checked.\nIf a skill name matches a group directory, it is automatically expanded.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"name...", "Skill, agent, or tracked repo name(s) (optional)"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--all", "Check both skills and agents"},
			{"-G, --group <name>", "Check all agents or updatable skills in a group (repeatable)"},
			{"-p, --project", "Check project-level skills (.skillshare/)"},
			{"-g, --global", "Check global skills (~/.config/skillshare)"},
			{"--json", "Output results as JSON, with new_skills for skills added upstream"},
			{"--diff", "Show what changed in named skills since install"},
			{"--exit-code", "Exit 1 when anything is not up to date (for CI)"},
		}},
		helpExamples(
			helpRow{"skillshare check", "Check all items"},
			helpRow{"skillshare check my-skill", "Check a single skill"},
			helpRow{"skillshare check a b c", "Check multiple skills"},
			helpRow{"skillshare check --group frontend", "Check all skills in frontend/"},
			helpRow{"skillshare check x -G backend", "Mix names and groups"},
			helpRow{"skillshare check --json", "Output as JSON (for CI)"},
			helpRow{"skillshare check --exit-code", "Fail a CI job when updates are pending"},
			helpRow{"skillshare check my-skill --diff", "Show local edits to a skill"},
			helpRow{"skillshare check -p", "Check project skills"},
			helpRow{"skillshare check agents", "Check all agents"},
			helpRow{"skillshare check agents -G demo", "Check agents in demo/"},
			helpRow{"skillshare check --all", "Check skills + agents"},
		),
	)
}
