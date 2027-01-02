package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/check"
	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/resource"
	"skillshare/internal/ui"
	"skillshare/internal/update"
)

// cmdUpdateAgents handles "skillshare update agents [name|--all]".
func cmdUpdateAgents(args []string, cfg *config.Config, start time.Time) error {
	jsonRequested := hasFlag(args, "--json")
	opts, showHelp, parseErr := parseUpdateAgentArgs(args)
	if showHelp {
		printUpdateHelp()
		return nil
	}
	if parseErr != nil {
		if jsonRequested {
			return writeJSONError(parseErr)
		}
		return parseErr
	}
	if opts.threshold == "" {
		opts.threshold = resolveAuditPolicy(cfg.Audit, auditOptions{}).Threshold
	}

	jsonUI := newJSONUISuppressor(opts.jsonOutput)
	defer jsonUI.Flush()

	jsonWriteResult := func(items []agentUpdateItem, cmdErr error) error {
		jsonUI.Flush()
		return updateAgentsOutputJSON(items, opts.dryRun, start, cmdErr)
	}
	failJSON := func(err error) error {
		if opts.jsonOutput {
			jsonUI.Flush()
			return writeJSONError(err)
		}
		return err
	}

	agentsDir := cfg.EffectiveAgentsSource()
	if _, err := os.Stat(agentsDir); err != nil && !os.IsNotExist(err) {
		return failJSON(fmt.Errorf("cannot access agents source: %w", err))
	}

	results, err := selectAgentCheckResults(agentsDir, nil, opts.names, opts.groups)
	if err != nil {
		return failJSON(err)
	}
	if len(results) == 0 {
		if opts.jsonOutput {
			return jsonWriteResult(nil, nil)
		}
		ui.Done(ui.MarkNone, "No agents found", 0)
		return nil
	}

	if !opts.dryRun {
		// Repos an older release installed get the record `install -g` restores from.
		if err := install.AdoptTrackedAgentRepos(agentsDir); err != nil {
			ui.Warning("Failed to record tracked agent repos: %v", err)
		}
	}

	return runAgentUpdates(agentUpdateScope{
		agentsDir:  agentsDir,
		configPath: config.ConfigPath(),
		noun:       "agents",
		parseOpts:  parseOptsFromConfig(cfg),
	}, results, opts, start, jsonWriteResult)
}

// agentRepoKey groups agents by clone URL + branch + repo subdir so agents
// from the same scope share a single git clone.
type agentRepoKey struct {
	cloneURL   string
	branch     string
	repoSubdir string
}

type agentRepoGroup struct {
	source  *install.Source
	members []check.AgentCheckResult
}

type agentUpdateItem struct {
	Name    string `json:"name"`
	Source  string `json:"source,omitempty"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// A force update resets a whole checkout, even when the caller named one agent.
// Untracked files make a repo dirty but are not edits that a reset restores.
func checkAgentDiscard(agentsDir, repoPath string, members []check.AgentCheckResult) (map[string]bool, error) {
	changes, err := git.LocalChanges(repoPath)
	if err != nil {
		return nil, err
	}
	selected := make(map[string]string, len(members))
	for _, m := range members {
		selected[filepath.Join(agentsDir, m.TrackedRelPath)] = m.Name
	}
	edited := make(map[string]bool)
	for _, change := range changes {
		if change.Code == "??" {
			continue
		}
		name, ok := selected[filepath.Join(repoPath, change.Path)]
		if !ok {
			return nil, fmt.Errorf("%s has changes outside the selected agents; commit or stash them first", change.Path)
		}
		edited[name] = true
	}
	return edited, nil
}

// batchUpdateAgents groups agents by repo URL and clones once per group.
// Agents with no RepoURL fall back to per-agent reinstallAgent.
func batchUpdateAgents(agentsDir string, agents []check.AgentCheckResult, opts *updateAgentArgs, projectRoot string, verbose bool, parseOpts install.ParseOptions) ([]agentUpdateItem, int, int) {
	store := install.LoadMetadataOrNew(agentsDir)
	trackedRepos := map[string][]check.AgentCheckResult{}
	// Each group keeps the first member's parsed source: discovery and the
	// metadata written back need its Raw and Type, not only the key.
	groups := map[agentRepoKey]*agentRepoGroup{}
	var noRepo []check.AgentCheckResult
	var items []agentUpdateItem
	updated, failed := 0, 0

	for _, r := range agents {
		if r.RepoPath != "" {
			trackedRepos[r.RepoPath] = append(trackedRepos[r.RepoPath], r)
			continue
		}
		if r.RepoURL == "" {
			noRepo = append(noRepo, r)
			continue
		}
		entry := store.GetByPath(r.Name)
		if entry == nil || entry.Source == "" {
			noRepo = append(noRepo, r)
			continue
		}

		source, parseErr := install.AgentRepoSource(entry, parseOpts)
		if parseErr != nil {
			noRepo = append(noRepo, r)
			continue
		}

		key := agentRepoKey{
			cloneURL:   source.CloneURL,
			branch:     source.Branch,
			repoSubdir: source.Subdir,
		}
		if groups[key] == nil {
			groups[key] = &agentRepoGroup{source: source}
		}
		groups[key].members = append(groups[key].members, r)
	}

	for repoPath, members := range trackedRepos {
		uc := &updateContext{
			sourcePath:  agentsDir,
			projectRoot: projectRoot,
			parseOpts:   parseOpts,
			opts: &updateOptions{
				force:     opts.force,
				skipAudit: opts.skipAudit,
				threshold: opts.threshold,
			},
		}
		if opts.force {
			uc.checkReset = func(candidate string) error {
				if _, err := checkAgentDiscard(agentsDir, repoPath, members); err != nil {
					return err
				}
				return git.CheckUntrackedReset(repoPath, candidate)
			}
		}
		ok, _, err := updateTrackedRepoQuick(uc, repoPath)
		// Agent batches have historically counted failed pulls and discards as skips.
		var opErr *update.Error
		if !opts.force && errors.As(err, &opErr) && opErr.Stage != update.StageFolders && opErr.Stage != update.StageBranch && !errors.Is(err, install.ErrLinkOutside) {
			err = nil
		}
		var dirtyRepo *dirtyRepoError
		if errors.As(err, &dirtyRepo) {
			for _, m := range members {
				items = append(items, agentUpdateItem{Name: m.Name, Source: m.Source, Status: "skipped", Message: err.Error()})
				if verbose {
					ui.Warning("%s: %v", m.Name, err)
				}
			}
			continue
		}
		if err != nil {
			for _, m := range members {
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  "failed",
					Message: "tracked repo update failed",
					Error:   err.Error(),
				})
				if verbose {
					ui.StepFail(m.Name, err.Error())
				}
				failed++
			}
			continue
		}
		if !ok {
			for _, m := range members {
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  "skipped",
					Message: "up-to-date",
				})
			}
			continue
		}
		for _, m := range members {
			items = append(items, agentUpdateItem{
				Name:    m.Name,
				Source:  m.Source,
				Status:  "updated",
				Message: "tracked repo updated",
			})
			if verbose {
				ui.StepDone(m.Name, "updated")
			}
			updated++
		}
	}

	// Batch: one clone per repo group
	for _, group := range groups {
		source, members := group.source, group.members

		var discovery *install.DiscoveryResult
		var discErr error
		if source.HasSubdir() {
			discovery, discErr = install.DiscoverFromGitSubdir(source)
		} else {
			discovery, discErr = install.DiscoverFromGit(source)
		}
		if discErr != nil {
			for _, m := range members {
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  "failed",
					Message: "discovery failed",
					Error:   "discovery failed: " + discErr.Error(),
				})
				if verbose {
					ui.StepFail(m.Name, "discovery failed: "+discErr.Error())
				}
				failed++
			}
			continue
		}

		for _, m := range members {
			installOpts := install.InstallOptions{
				Kind:             "agent",
				Force:            opts.force,
				AuditOverride:    opts.force,
				Update:           true,
				SkipAudit:        opts.skipAudit,
				AuditThreshold:   opts.threshold,
				AuditProjectRoot: projectRoot,
				ParseOptions:     parseOpts,
				AuditConfirm:     interactiveAuditConfirm(opts.jsonOutput, "Apply anyway?", "applied"),
			}
			if m.UpstreamChanged && !opts.force {
				installOpts.MergeBase = store.GetByPath(m.Name)
			}
			res, err := install.UpdateInstalledAgent(discovery, store, agentsDir, m.Name, installOpts)
			var conflict *install.MergeConflictError
			switch {
			case errors.As(err, &conflict):
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  "conflict",
					Message: "conflicting changes; kept the local version",
					Error:   err.Error(),
				})
				if verbose {
					ui.StepFail(m.Name, "conflicting changes · kept the local version")
				}
				failed++
			case err != nil:
				message := "update failed"
				if errors.Is(err, install.ErrAgentNotInRepository) {
					message = err.Error()
				}
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  "failed",
					Message: message,
					Error:   err.Error(),
				})
				if verbose {
					ui.StepFail(m.Name, err.Error())
				}
				failed++
			case res.Action == "up-to-date":
				items = append(items, agentUpdateItem{Name: m.Name, Source: m.Source, Status: "up_to_date", Message: "no upstream changes to merge"})
				if verbose {
					ui.StepDone(m.Name, "no upstream changes to merge")
				}
			default:
				status, message := "updated", "updated"
				if res.Action == "merged" {
					status, message = "merged", "merged local changes"
				}
				items = append(items, agentUpdateItem{
					Name:    m.Name,
					Source:  m.Source,
					Status:  status,
					Message: message,
				})
				if verbose {
					ui.StepDone(m.Name, message)
				}
				updated++
			}
		}

		install.CleanupDiscovery(discovery)
	}

	// Fallback: agents without RepoURL
	for _, r := range noRepo {
		if err := reinstallAgent(agentsDir, r, store, opts, projectRoot, parseOpts); err != nil {
			items = append(items, agentUpdateItem{
				Name:    r.Name,
				Source:  r.Source,
				Status:  "failed",
				Message: "update failed",
				Error:   err.Error(),
			})
			if verbose {
				ui.StepFail(r.Name, err.Error())
			}
			failed++
		} else {
			items = append(items, agentUpdateItem{
				Name:    r.Name,
				Source:  r.Source,
				Status:  "updated",
				Message: "updated",
			})
			if verbose {
				ui.StepDone(r.Name, "updated")
			}
			updated++
		}
	}

	return items, updated, failed
}

// reinstallAgent re-installs an agent from its recorded source using
// discovery + UpdateInstalledAgent (single-file copy), not the
// directory-based skill installer.
// Used as fallback for agents without RepoURL in the batch path.
func reinstallAgent(agentsDir string, r check.AgentCheckResult, store *install.MetadataStore, opts *updateAgentArgs, projectRoot string, parseOpts install.ParseOptions) error {
	entry := store.GetByPath(r.Name)
	if entry == nil || entry.Source == "" {
		return fmt.Errorf("no source metadata for agent %q", r.Name)
	}

	discovery, discErr := install.DiscoverAgentSource(entry, projectRoot, parseOpts)
	if discErr != nil {
		return fmt.Errorf("discovery failed: %w", discErr)
	}
	defer install.CleanupDiscovery(discovery)

	installOpts := install.InstallOptions{
		Kind:             "agent",
		Force:            opts.force,
		AuditOverride:    opts.force,
		Update:           true,
		SkipAudit:        opts.skipAudit,
		AuditThreshold:   opts.threshold,
		AuditProjectRoot: projectRoot,
		ParseOptions:     parseOpts,
		AuditConfirm:     interactiveAuditConfirm(opts.jsonOutput, "Apply anyway?", "applied"),
	}
	_, installErr := install.UpdateInstalledAgent(discovery, store, agentsDir, r.Name, installOpts)
	return installErr
}

// updateAgentArgs holds parsed arguments for agent update.
type updateAgentArgs struct {
	names      []string
	groups     []string
	all        bool
	dryRun     bool
	force      bool
	merge      bool
	skipAudit  bool
	threshold  string
	jsonOutput bool
}

func parseUpdateAgentArgs(args []string) (*updateAgentArgs, bool, error) {
	opts := &updateAgentArgs{}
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
	if opts.merge && opts.force {
		return nil, false, fmt.Errorf("--merge cannot be used with --force")
	}

	if !opts.all && len(opts.names) == 0 && len(opts.groups) == 0 {
		return nil, false, fmt.Errorf("specify agent name(s), --group, or --all")
	}
	if opts.all && (len(opts.names) > 0 || len(opts.groups) > 0) {
		return nil, false, fmt.Errorf("--all cannot be used with agent names or --group")
	}

	return opts, false, nil
}

func collectTrackedAgentResults(results []check.AgentCheckResult) []check.AgentCheckResult {
	tracked := make([]check.AgentCheckResult, 0, len(results))
	for _, r := range results {
		if r.Source != "" {
			tracked = append(tracked, r)
		}
	}
	return tracked
}

func mergeTrackedAgentResults(results, tracked []check.AgentCheckResult) {
	indexByName := make(map[string]int, len(results))
	for i, r := range results {
		indexByName[r.Name] = i
	}
	for _, r := range tracked {
		if idx, ok := indexByName[r.Name]; ok {
			results[idx] = r
		}
	}
}

// selectAgentCheckResults resolves each selector independently before any remote work.
// Only explicit names can include agents in ignored folders.
// store holds the agents' records, nil to read them from dir.
func selectAgentCheckResults(dir string, store *install.MetadataStore, names, groups []string) ([]check.AgentCheckResult, error) {
	if len(names) == 0 && len(groups) == 0 {
		return check.CheckAgents(dir, store), nil
	}
	normalized, err := validateAgentGroups(groups, dir)
	if err != nil {
		return nil, err
	}
	var selected []resource.DiscoveredResource
	seen := make(map[string]bool)
	add := func(r resource.DiscoveredResource) {
		if !seen[r.RelPath] {
			selected = append(selected, r)
			seen[r.RelPath] = true
		}
	}
	if len(names) > 0 {
		all, err := resource.AgentKind{}.DiscoverAll(dir)
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			stem := strings.TrimSuffix(name, ".md")
			found := false
			for _, r := range all {
				key := r.RelPath[:len(r.RelPath)-len(".md")]
				base := filepath.Base(key)
				if key == name || key == stem || base == name || base == stem {
					found = true
					add(r)
				}
			}
			if !found {
				return nil, fmt.Errorf("no matching agents found: %s", name)
			}
		}
	}
	if len(normalized) > 0 {
		visible, err := resource.AgentKind{}.Discover(dir)
		if err != nil {
			return nil, err
		}
		for i, group := range normalized {
			found := false
			for _, r := range visible {
				if matchesAnyGroup(strings.TrimSuffix(r.RelPath, ".md"), []string{group}) {
					found = true
					add(r)
				}
			}
			if !found {
				return nil, fmt.Errorf("no agents found in group(s): %s", groups[i])
			}
		}
	}
	return check.CheckDiscoveredAgents(dir, store, selected), nil
}

// validateAgentGroups checks that each group name corresponds to a subdirectory
// under agentsDir. Returns normalized group names (trailing "/" stripped).
func validateAgentGroups(groups []string, agentsDir string) ([]string, error) {
	normalized := make([]string, len(groups))
	for i, group := range groups {
		group = strings.TrimSuffix(group, "/")
		info, err := os.Stat(filepath.Join(agentsDir, group))
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("agent group %q not found in %s", groups[i], agentsDir)
		}
		normalized[i] = group
	}
	return normalized, nil
}

func matchesAnyGroup(name string, groups []string) bool {
	for _, group := range groups {
		if strings.HasPrefix(name, group+"/") {
			return true
		}
	}
	return false
}

func logUpdateAgentOp(cfgPath string, total, updated, failed int, opts *updateAgentArgs, start time.Time) {
	status := "ok"
	if failed > 0 && updated > 0 {
		status = "partial"
	} else if failed > 0 {
		status = "error"
	}
	e := oplog.NewEntry("update", status, time.Since(start))
	e.Args = map[string]any{
		"resource_kind":  "agent",
		"agents_total":   total,
		"agents_updated": updated,
		"agents_failed":  failed,
		"dry_run":        opts.dryRun,
		"merge":          opts.merge,
		"force":          opts.force,
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}

func agentUpdateItemsFromCheckResults(results []check.AgentCheckResult) []agentUpdateItem {
	items := make([]agentUpdateItem, 0, len(results))
	for _, r := range results {
		item := agentUpdateItem{
			Name:    r.Name,
			Source:  r.Source,
			Status:  r.Status,
			Message: r.Message,
		}
		if r.Status == "error" {
			item.Error = r.Message
		}
		items = append(items, item)
	}
	return items
}

func mergeAgentUpdateItems(base, updates []agentUpdateItem) []agentUpdateItem {
	if len(updates) == 0 {
		return base
	}

	merged := append([]agentUpdateItem(nil), base...)
	indexByName := make(map[string]int, len(merged))
	for i, item := range merged {
		indexByName[item.Name] = i
	}

	for _, item := range updates {
		if idx, ok := indexByName[item.Name]; ok {
			merged[idx] = item
			continue
		}
		indexByName[item.Name] = len(merged)
		merged = append(merged, item)
	}

	return merged
}

func updateAgentsOutputJSON(items []agentUpdateItem, dryRun bool, start time.Time, err error) error {
	output := struct {
		Agents   []agentUpdateItem `json:"agents"`
		DryRun   bool              `json:"dry_run"`
		Duration string            `json:"duration"`
		Error    string            `json:"error,omitempty"`
	}{
		Agents:   items,
		DryRun:   dryRun,
		Duration: formatDuration(start),
	}
	if err != nil {
		output.Error = err.Error()
	}
	return writeJSONResult(&output, err)
}

// cmdUpdateAgentsProject handles "skillshare update -p agents [name|--all]".
func cmdUpdateAgentsProject(args []string, projectRoot string, start time.Time) error {
	jsonRequested := hasFlag(args, "--json")
	opts, showHelp, parseErr := parseUpdateAgentArgs(args)
	if showHelp {
		printUpdateHelp()
		return nil
	}
	if parseErr != nil {
		if jsonRequested {
			return writeJSONError(parseErr)
		}
		return parseErr
	}
	jsonUI := newJSONUISuppressor(opts.jsonOutput)
	defer jsonUI.Flush()

	jsonWriteResult := func(items []agentUpdateItem, cmdErr error) error {
		jsonUI.Flush()
		return updateAgentsOutputJSON(items, opts.dryRun, start, cmdErr)
	}
	failJSON := func(err error) error {
		if opts.jsonOutput {
			jsonUI.Flush()
			return writeJSONError(err)
		}
		return err
	}

	release, err := lockProjectChange(projectRoot, opts.dryRun, opts.jsonOutput)
	if err != nil {
		logBusyAgentOp(projectRoot, "update", start, err)
		return failJSON(err)
	}
	defer release()
	if err := ensureProjectConfigFor(projectRoot, opts.dryRun); err != nil {
		return failJSON(err)
	}

	runtime, err := loadProjectRuntime(projectRoot)
	if err != nil {
		return failJSON(err)
	}
	if opts.threshold == "" {
		opts.threshold = resolveAuditPolicy(projectAuditConfig(runtime.config), auditOptions{}).Threshold
	}

	agentsDir := runtime.agentsSourcePath
	if _, err := os.Stat(agentsDir); err != nil && !os.IsNotExist(err) {
		return failJSON(fmt.Errorf("cannot access project agents: %w", err))
	}

	agents, store, err := openProjectAgents(projectRoot, runtime.config, opts.dryRun)
	if err != nil {
		return failJSON(err)
	}
	results, err := selectAgentCheckResults(agentsDir, store, opts.names, opts.groups)
	if err != nil {
		return failJSON(err)
	}
	if len(results) == 0 {
		if opts.jsonOutput {
			return jsonWriteResult(nil, nil)
		}
		ui.Done(ui.MarkNone, "No project agents found", 0)
		return nil
	}

	scope := agentUpdateScope{
		agentsDir:   agentsDir,
		projectRoot: projectRoot,
		configPath:  config.ProjectConfigPath(projectRoot),
		noun:        "project agents",
		parseOpts:   parseOptsFromProjectConfig(runtime.config),
	}
	if !opts.dryRun {
		scope.finish = func() error { return reconcileProjectAgents(agents, opts.jsonOutput) }
	}
	return runAgentUpdates(scope, results, opts, start, jsonWriteResult)
}

// agentUpdateScope is what differs between global and project agent updates.
type agentUpdateScope struct {
	agentsDir   string
	projectRoot string // "" in global mode
	configPath  string // where the operation log is written
	noun        string // "agents" or "project agents", for messages
	parseOpts   install.ParseOptions
	finish      func() error // runs before the outcome is reported, nil for none
}

// runAgentUpdates checks the filtered agents against their remotes, updates
// those with updates available, and reports the outcome. Agents that could
// not be checked are listed and make the command fail.
func runAgentUpdates(scope agentUpdateScope, results []check.AgentCheckResult, opts *updateAgentArgs, start time.Time, writeJSON func([]agentUpdateItem, error) error) error {
	finish := func(items []agentUpdateItem, err error) error {
		if scope.finish != nil {
			err = errors.Join(err, scope.finish())
		}
		if opts.jsonOutput {
			return writeJSON(items, err)
		}
		return err
	}

	check.CompareLocalAgentSources(results, scope.projectRoot)
	tracked := collectTrackedAgentResults(results)
	if len(tracked) == 0 {
		if err := agentUpdateError(0, reportUncheckedAgents(results, !opts.jsonOutput)); err != nil || opts.jsonOutput {
			return finish(agentUpdateItemsFromCheckResults(results), err)
		}
		printUnknownAgents(results)
		ui.Done(ui.MarkNone, "No tracked "+scope.noun+" to update (all are local)", 0)
		return finish(nil, nil)
	}

	if opts.jsonOutput {
		check.EnrichAgentResultsWithRemote(tracked, nil, scope.parseOpts)
	} else {
		// Stopped after the check, not per remote: agents with nothing to
		// ask a remote about never call back.
		sp := ui.StartSpinner("Checking " + plural(len(tracked), "agent") + " for updates...")
		check.EnrichAgentResultsWithRemote(tracked, nil, scope.parseOpts)
		sp.Stop()
	}
	discard := make(map[string]map[string]bool)
	if opts.force {
		byRepo := map[string][]check.AgentCheckResult{}
		for _, r := range tracked {
			if r.Status == "dirty" {
				byRepo[r.RepoPath] = append(byRepo[r.RepoPath], r)
			}
		}
		for path, members := range byRepo {
			edited, err := checkAgentDiscard(scope.agentsDir, path, members)
			if err != nil {
				return finish(agentUpdateItemsFromCheckResults(results), err)
			}
			discard[path] = edited
		}
	}
	var updatable, modified, dirty []check.AgentCheckResult
	edited := 0 // changed locally, with nothing new to update to
	seenDirtyRepos := map[string]bool{}
	for i, r := range tracked {
		switch {
		case opts.force && (r.Status == "drifted" || len(discard[r.RepoPath]) > 0):
			if opts.dryRun {
				if r.Status == "dirty" && !discard[r.RepoPath][r.Name] {
					r.Message = "would update tracked repository from " + sourceLabel(r.Source)
				} else {
					r.Message = "would discard local changes for the version from " + sourceLabel(r.Source)
				}
				tracked[i] = r
			}
			// --force discards local changes, whether upstream moved or not.
			updatable = append(updatable, r)
		case r.Status == "dirty":
			key := r.RepoPath
			if key == "" {
				key = r.Name
			}
			if !seenDirtyRepos[key] {
				seenDirtyRepos[key] = true
				dirty = append(dirty, r)
			}
		case r.Status == "update_available":
			updatable = append(updatable, r)
		case r.UpstreamChanged && opts.merge:
			updatable = append(updatable, r)
		case r.UpstreamChanged || r.LocalSourceChanged:
			modified = append(modified, r)
		case r.Status == "drifted":
			edited++
		}
	}
	mergeTrackedAgentResults(results, tracked)
	items := agentUpdateItemsFromCheckResults(results)
	unchecked := reportUncheckedAgents(results, !opts.jsonOutput)
	unknown := 0
	if !opts.jsonOutput {
		unknown = printUnknownAgents(results)
		printModifiedAgents(modified)
		printDirtyAgentRepos(scope.agentsDir, dirty)
	}

	if len(updatable) == 0 {
		if err := agentUpdateError(0, unchecked); err != nil || opts.jsonOutput {
			return finish(items, err)
		}
		mark, msg := agentUpdateNoChangesSummary(scope.noun, len(modified), len(dirty), unknown)
		if edited > 0 && mark == ui.MarkOK {
			msg = "No updates; " + plural(edited, "agent") + " modified locally"
		}
		ui.Done(mark, msg, time.Since(start))
		if edited > 0 {
			ui.Note("Discard the changes with --force")
		}
		return finish(items, nil)
	}

	updated, failed := 0, 0
	if opts.dryRun {
		if !opts.jsonOutput {
			printAgentUpdatesAvailable(updatable, opts.force)
		}
	} else {
		var updatedItems []agentUpdateItem
		updatedItems, updated, failed = batchUpdateAgents(scope.agentsDir, updatable, opts, scope.projectRoot, !opts.jsonOutput, scope.parseOpts)
		items = mergeAgentUpdateItems(items, updatedItems)
		if !opts.jsonOutput {
			printAgentUpdateDone(updated, failed, start)
		}
	}

	logUpdateAgentOp(scope.configPath, len(updatable), updated, failed, opts, start)
	return finish(items, agentUpdateError(failed, unchecked))
}

// printUnknownAgents lists the agents that have a source and no recorded
// version, which an update leaves alone, and returns how many there were.
func printUnknownAgents(results []check.AgentCheckResult) (count int) {
	for _, r := range results {
		if r.Status == "local" && r.Message != "" {
			ui.Row(ui.MarkWarn, r.Name, r.Message, ui.RowWidth(r.Name))
			count++
		}
	}
	return count
}

// reportUncheckedAgents lists the agents whose update status could not be
// determined, so a failed check is not reported as up to date, and returns
// how many there were.
func reportUncheckedAgents(results []check.AgentCheckResult, verbose bool) int {
	n := 0
	for _, r := range results {
		if r.Status != "error" {
			continue
		}
		n++
		if verbose {
			ui.StepFail(r.Name, r.Message)
		}
	}
	return n
}

// agentUpdateError reports agents that failed to update and agents whose
// status could not be checked, or nil when there were none.
func agentUpdateError(failed, unchecked int) error {
	var parts []string
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d agent(s) failed to update", failed))
	}
	if unchecked > 0 {
		parts = append(parts, fmt.Sprintf("%d agent(s) could not be checked", unchecked))
	}
	if len(parts) == 0 {
		return nil
	}
	return errors.New(strings.Join(parts, "; "))
}

// agentUpdateNoChangesSummary returns the closing mark and message when no
// agents can be updated, avoiding "up to date" if modified agents, dirty
// tracked repositories or agents of unknown version were skipped.
func agentUpdateNoChangesSummary(noun string, modifiedCount, dirtyCount, unknownCount int) (string, string) {
	var parts []string
	if modifiedCount > 0 {
		parts = append(parts, plural(modifiedCount, "agent")+" skipped due to local changes")
	}
	if dirtyCount > 0 {
		parts = append(parts, plural(dirtyCount, "tracked repo")+" skipped due to uncommitted changes")
	}
	if unknownCount > 0 {
		parts = append(parts, plural(unknownCount, "agent")+" of unknown version skipped")
	}
	if len(parts) > 0 {
		return ui.MarkWarn, fmt.Sprintf("No %s updated (%s)", noun, strings.Join(parts, ", "))
	}
	return ui.MarkOK, "All " + noun + " are up to date"
}

func dirtyAgentRepoName(agentsDir string, r check.AgentCheckResult) string {
	if r.RepoPath == "" {
		return r.Name
	}
	if agentsDir != "" {
		if rel, err := filepath.Rel(agentsDir, r.RepoPath); err == nil && rel != "" && rel != "." && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.Base(r.RepoPath)
}

// printDirtyAgentRepos lists tracked agent repositories skipped because of
// uncommitted changes.
func printDirtyAgentRepos(agentsDir string, dirty []check.AgentCheckResult) {
	if len(dirty) == 0 {
		return
	}
	ui.Section("Skipped repositories")
	names := make([]string, len(dirty))
	for i, r := range dirty {
		names[i] = dirtyAgentRepoName(agentsDir, r)
	}
	width := ui.RowWidth(names...)
	for i, r := range dirty {
		reason := r.Message
		if reason == "" {
			reason = "tracked repo has uncommitted changes"
		}
		ui.Row(ui.MarkWarn, names[i], reason, width)
	}
}

// printModifiedAgents lists agents with an upstream update that update
// leaves alone because they were edited since install.
func printModifiedAgents(modified []check.AgentCheckResult) {
	if len(modified) == 0 {
		return
	}
	ui.Section("Modified locally")
	names := make([]string, len(modified))
	for i, r := range modified {
		names[i] = r.Name
	}
	width := ui.RowWidth(names...)
	mergeable := false
	for _, r := range modified {
		ui.Row(ui.MarkWarn, r.Name, r.Message, width)
		mergeable = mergeable || r.UpstreamChanged
	}
	if !mergeable {
		return
	}
	ui.Note("Update with --merge to keep the changes and merge upstream changes into them")
}

// printAgentUpdatesAvailable lists what a dry run would update.
func printAgentUpdatesAvailable(updatable []check.AgentCheckResult, force bool) {
	names := make([]string, len(updatable))
	for i, r := range updatable {
		names[i] = r.Name
	}
	width := ui.RowWidth(names...)
	for _, r := range updatable {
		action := "update available from " + sourceLabel(r.Source)
		if force && (r.Status == "drifted" || r.Status == "dirty") {
			action = r.Message
		} else if r.UpstreamChanged {
			action = "would merge upstream changes from " + sourceLabel(r.Source)
		}
		ui.Row(ui.MarkNone, r.Name, action, width)
	}
	fmt.Println()
	ui.DryRun()
}

// printAgentUpdateDone closes an agent update with what changed.
func printAgentUpdateDone(updated, failed int, start time.Time) {
	mark, text := ui.MarkOK, "Updated "+plural(updated, "agent")
	if failed > 0 {
		mark, text = ui.MarkWarn, fmt.Sprintf("%s, %d failed", text, failed)
		if updated == 0 {
			mark = ui.MarkFail
		}
	}
	fmt.Println()
	ui.Done(mark, text, time.Since(start))
	if updated > 0 {
		scopedNext("skillshare sync agents", "link the changes into your targets")
	}
}
