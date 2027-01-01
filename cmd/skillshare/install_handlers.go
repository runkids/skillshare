package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

func handleTrackedRepoInstall(source *install.Source, cfg *config.Config, opts install.InstallOptions) (installLogSummary, error) {
	trackedKind, err := install.InferTrackedKind(source, opts.Kind)
	if err != nil {
		return installLogSummary{}, err
	}
	opts.Kind = trackedKind

	trackSourceDir := cfg.EffectiveSkillsSource()
	if trackedKind == "agent" {
		_, opts, err = agentInstallDest(cfg, opts)
		if err != nil {
			return installLogSummary{}, err
		}
		trackSourceDir = opts.SourceDir
	} else if err := checkIntoFolder(trackSourceDir, opts); err != nil {
		return installLogSummary{}, err
	}

	logSummary := installLogSummary{
		Source:         source.Raw,
		DryRun:         opts.DryRun,
		Tracked:        true,
		TrackedAgents:  trackedKind == "agent",
		Into:           opts.Into,
		SkipAudit:      opts.SkipAudit,
		AuditVerbose:   opts.AuditVerbose,
		AuditThreshold: opts.AuditThreshold,
	}

	// Clone with a spinner; the Source row follows once it is done
	progressMsg := "Cloning " + sourceLabel(source.Raw) + "..."
	if source.HasSubdir() {
		progressMsg = "Sparse-checkout cloning subdirectory..."
	}
	treeSpinner := ui.StartTreeSpinner(progressMsg, false)
	if ui.IsTTY() {
		opts.OnProgress = func(line string) {
			treeSpinner.Update(line)
		}
	}

	result, err := install.InstallTrackedRepo(source, trackSourceDir, opts)
	if err != nil {
		if errors.Is(err, install.ErrSkipSameRepo) {
			treeSpinner.Warn(firstWarningLine(err.Error()))
			logSummary.SkippedSkills = append(logSummary.SkippedSkills, result.RepoName)
			logSummary.TrackedRepo = result.RepoName
			return logSummary, nil
		}
		if errors.Is(err, audit.ErrBlocked) {
			treeSpinner.Fail("Blocked by security audit")
			return logSummary, renderBlockedAuditError(err)
		}
		// Nothing failed: the repo holds another part, or not the requested kind.
		var part *install.TrackedPartMissingError
		var kind *install.TrackedKindMissingError
		if errors.As(err, &part) || errors.As(err, &kind) {
			treeSpinner.Fail("Not installed")
			return logSummary, err
		}
		treeSpinner.Fail("Failed to clone")
		return logSummary, err
	}

	treeSpinner.Stop()
	ui.StepDone("Source", sourceLabel(source.Raw))
	if opts.Into != "" {
		ui.StepContinue("Into", opts.Into)
	}

	// Show result
	if opts.DryRun {
		ui.StepEnd("Action", result.Action)
		fmt.Println()
		ui.DryRun()
	} else {
		if trackedKind == "agent" {
			ui.StepContinue("Found", plural(result.AgentCount, "agent"))
			renderTrackedRepoMeta("Agents", result.Agents)
		} else {
			counts := sync.SkillCounts{Skills: result.SkillCount, Variants: result.SkillCount}
			if discovered, err := sync.DiscoverSourceSkills(trackSourceDir, cfg.SkillsWalk()); err == nil {
				_, repos := sync.CountSkillsByRepo(discovered)
				rel, _ := filepath.Rel(trackSourceDir, result.RepoPath)
				counts = repos[filepath.ToSlash(rel)]
			}
			ui.StepContinue("Found", sourceSkillCountText(counts.Skills, counts.Variants))
			renderTrackedRepoMeta("Skills", result.Skills)
		}
	}

	// Display warnings and risk info
	res := &install.InstallResult{
		AuditRiskScore: result.AuditRiskScore,
		AuditRiskLabel: result.AuditRiskLabel,
		AuditSkipped:   result.AuditSkipped,
		Warnings:       result.Warnings,
	}
	renderInstallWarningsWithResult("", result.Warnings, opts.AuditVerbose, res)

	if !opts.DryRun {
		printInstallRow(result.RepoName, result.RepoPath, false, treeSpinner.Started())
		logSummary.SkillCount = result.SkillCount
		logSummary.InstalledSkills = append(logSummary.InstalledSkills, result.Skills...)
		logSummary.TrackedRepo = result.RepoName
	}

	// Show next steps. Skip the sync hint when the tracked repo had nothing
	// to discover — suggesting "Run sync to distribute skills" when no skill
	// was found is misleading.
	if !opts.DryRun {
		var next []string
		if trackedKind == "agent" {
			if result.AgentCount > 0 {
				next = append(next, "skillshare sync agents", "link them into your targets")
			}
			next = append(next, "skillshare update agents --all", "update tracked agent repos later")
		} else {
			if result.SkillCount > 0 {
				next = append(next, "skillshare sync", "link them into your targets")
			}
			// --into places the repo in a folder; update takes the path from the source root.
			next = append(next, "skillshare update "+suggestedName(trackSourceDir, filepath.ToSlash(filepath.Join(opts.Into, result.RepoName)), cfg.SkillsWalk().Follow), "update this repo later")
		}
		ui.Next(next...)
	}

	return logSummary, nil
}

// discoverSource lists what a repository, an archive or a local folder holds.
func discoverSource(source *install.Source, commands *install.CommandRunner, onProgress install.ProgressCallback) (*install.DiscoveryResult, error) {
	switch {
	case source.Type.IsPackage():
		return install.DiscoverPackage(source, commands, onProgress)
	case source.Type == install.SourceTypeLocalPath:
		return install.DiscoverLocal(source)
	case source.HasSubdir():
		return install.DiscoverFromGitSubdirWithProgress(source, onProgress)
	default:
		return install.DiscoverFromGitWithProgress(source, onProgress)
	}
}

// handleGitInstall installs what discovery finds in a repository, an archive,
// or a local folder the flags pick something out of.
func handleGitInstall(source *install.Source, cfg *config.Config, opts install.InstallOptions) (installLogSummary, error) {
	logSummary := installLogSummary{
		Source:         source.Raw,
		DryRun:         opts.DryRun,
		Into:           opts.Into,
		SkipAudit:      opts.SkipAudit,
		AuditVerbose:   opts.AuditVerbose,
		AuditThreshold: opts.AuditThreshold,
	}

	if command, ok := install.SourceCommand(source.Raw); ok && opts.DryRun {
		ui.Row(ui.MarkNone, "Command", command, ui.RowWidth("Command"))
		ui.Note("A preview does not run the command, so the skills it provides are not known.")
		ui.DryRun()
		return logSummary, nil
	}

	// Clone with a spinner; the Source row follows once it is done
	progressMsg := "Cloning " + sourceLabel(source.Raw) + "..."
	if source.Type == install.SourceTypeArchive {
		progressMsg = "Downloading archive..."
	} else if source.Type == install.SourceTypeCommand {
		progressMsg = "Running " + sourceLabel(source.Raw) + "..."
	} else if source.Type == install.SourceTypeLocalPath {
		progressMsg = "Reading " + sourceLabel(source.Raw) + "..."
	} else if source.HasSubdir() && source.GitHubOwner() != "" && source.GitHubRepo() != "" {
		progressMsg = "Downloading via GitHub API..."
	}
	treeSpinner := ui.StartTreeSpinner(progressMsg, false)
	if ui.IsTTY() {
		opts.OnProgress = func(line string) {
			treeSpinner.Update(line)
		}
	}

	discovery, err := discoverSource(source, opts.Commands, opts.OnProgress)
	if err != nil {
		treeSpinner.Fail("Failed to prepare source")
		return logSummary, err
	}
	defer install.CleanupDiscovery(discovery)
	logSummary.planSkills(source, nil)

	treeSpinner.Stop()
	ui.StepDone("Source", sourceLabel(source.Raw))
	if source.HasSubdir() {
		ui.StepContinue("Subdir", source.Subdir)
	}
	if opts.Into != "" {
		ui.StepContinue("Into", opts.Into)
	}

	// Show discovery warnings (API fallback notices, skipped submodules)
	for _, w := range discovery.Warnings {
		ui.Warning("%s", w)
	}

	// Cross-path duplicate detection: block if same repo is already installed
	// at a different location (e.g. user forgot they used --into before).
	// It looks at skills, so an install of agents alone is no duplicate.
	agentsOnly := !opts.HasSkillFilter() && (opts.HasAgentFilter() || opts.IsAgentMode())
	if !agentsOnly && !opts.Force && !opts.DryRun && source.CloneURL != "" {
		if err := install.CheckCrossPathDuplicate(cfg.EffectiveSkillsSource(), source.CloneURL, opts.Into); err != nil {
			return logSummary, err
		}
	}

	// Validate -a/--agent names up front so an unknown agent fails before any
	// skill is installed, instead of leaving a half-success (skill installed,
	// agent filter silently dropped). Applies even when the repo has no agents
	// at all — -a asserts the agent exists. (issue #183)
	if opts.HasAgentFilter() {
		if _, notFound := filterAgentsByName(discovery.Agents, opts.AgentNames); len(notFound) > 0 {
			return logSummary, fmt.Errorf("agents not found: %s", strings.Join(notFound, ", "))
		}
	}

	// The same for -s/--skill, which selectSkills checks only when there are skills.
	if opts.HasSkillFilter() && len(discovery.Skills) == 0 {
		return logSummary, fmt.Errorf("skills not found: %s", strings.Join(opts.Skills, ", "))
	}

	// Only agents were asked for: leave the skills out, so none is installed
	// and no skill prompt opens.
	if agentsOnly {
		if len(discovery.Agents) == 0 {
			return logSummary, fmt.Errorf("no agents found in %s", sourceLabel(source.Raw))
		}
		if opts.Name != "" {
			return logSummary, errors.New("--name renames a skill and cannot be used when only agents are installed")
		}
		if len(opts.Exclude) > 0 {
			ui.Warning("--exclude applies to skills only; ignored for agents")
		}
		discovery.Skills = nil
	}

	// Subdir mode handles single skill before empty check (shows "1 skill: name")
	if source.HasSubdir() && len(discovery.Skills) == 1 {
		if len(opts.Exclude) > 0 {
			warning := "--exclude is ignored for a direct single-skill URL"
			ui.Warning("%s", warning)
			logSummary.Warnings = append(logSummary.Warnings, warning)
		}
		if err := resolveSkillUpdateNames(discovery.Skills, source, cfg, opts); err != nil {
			return logSummary, err
		}
		skill := discovery.Skills[0]
		if opts.Name != "" {
			if err := validate.SkillName(opts.Name); err != nil {
				return logSummary, fmt.Errorf("invalid skill name '%s': %w", opts.Name, err)
			}
			skill.Name = opts.Name
		}
		ui.StepContinue("Found", fmt.Sprintf("1 skill: %s", skill.Name))
		logSummary.planSkills(source, []install.SkillInfo{skill})

		renderSkillMeta(skill)

		destPath := destWithInto(cfg.EffectiveSkillsSource(), opts, skill.Name)
		if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
			return logSummary, fmt.Errorf("failed to create --into directory: %w", err)
		}

		installStart := time.Now()
		installSpinner := ui.StartSpinner("Installing " + skill.Name + "...")
		result, err := install.InstallFromDiscovery(discovery, skill, destPath, opts)
		if err != nil {
			installSpinner.Stop()
			if errors.Is(err, install.ErrSkipSameRepo) {
				ui.Warning("%s: %s", skill.Name, firstWarningLine(err.Error()))
				logSummary.SkippedSkills = append(logSummary.SkippedSkills, skill.Name)
				agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
				return logSummary, agentErr
			}
			if errors.Is(err, audit.ErrBlocked) {
				return logSummary, renderBlockedAuditError(err)
			}
			ui.StepFail("Install", skill.Name)
			return logSummary, err
		}

		installSpinner.Stop()
		logSummary.finishSkillInstall(skill.Name, destPath, installStart, result)
		agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
		return logSummary, agentErr
	}

	// Step 3: Show found resources
	if len(discovery.Skills) == 0 && len(discovery.Agents) == 0 {
		ui.StepEnd("Found", "No skills or agents found")
		return logSummary, nil
	}

	// Pure agent repo — no skills, only agents
	if len(discovery.Skills) == 0 && len(discovery.Agents) > 0 {
		ui.StepEnd("Found", plural(len(discovery.Agents), "agent"))
		agentsDir, agentOpts, err := agentInstallDest(cfg, opts)
		if err != nil {
			return logSummary, err
		}
		return handleAgentInstall(discovery, agentsDir, agentOpts, logSummary)
	}

	foundMsg := plural(len(discovery.Skills), "skill")
	if len(discovery.Agents) > 0 {
		foundMsg += ", " + plural(len(discovery.Agents), "agent")
	}
	ui.StepEnd("Found", foundMsg)

	// Apply -s/--skill before --exclude and --name so:
	// 1) --skill a,b,docs --exclude docs excludes docs instead of failing "not found",
	// 2) --name and single-skill handling see the resolved selection.
	// discovery.Skills stays complete: copying a skill leaves out the other
	// discovered skills nested inside it, selected or not.
	skills := discovery.Skills
	if opts.HasSkillFilter() {
		selected, err := selectSkills(skills, opts)
		if err != nil {
			return logSummary, err
		}
		skills = selected
	}

	// Apply --exclude after --skill so excluded skills never appear in prompts
	if len(opts.Exclude) > 0 {
		skills = logSummary.applyExclude(skills, discovery.Skills, opts.Exclude)
		if len(skills) == 0 {
			ui.Done(ui.MarkNone, "All skills were excluded", 0)
			if opts.HasAgentFilter() {
				err := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
				return logSummary, err
			}
			return logSummary, nil
		}
	}

	if opts.Name != "" && len(skills) != 1 {
		return logSummary, fmt.Errorf("--name can only be used when exactly one skill is discovered")
	}

	// Single skill (non-subdir): show detailed box and install directly.
	// One skill picked from several with --skill takes the batch path below, which
	// records a failed skill and still installs the selected agents.
	if len(skills) == 1 && !(opts.HasSkillFilter() && len(discovery.Skills) > 1) {
		if err := resolveSkillUpdateNames(skills, source, cfg, opts); err != nil {
			return logSummary, err
		}
		skill := skills[0]
		if opts.Name != "" {
			if err := validate.SkillName(opts.Name); err != nil {
				return logSummary, fmt.Errorf("invalid skill name '%s': %w", opts.Name, err)
			}
			skill.Name = opts.Name
		}
		logSummary.planSkills(source, []install.SkillInfo{skill})

		renderSkillMeta(skill)

		destPath := destWithInto(cfg.EffectiveSkillsSource(), opts, skill.Name)
		if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
			return logSummary, fmt.Errorf("failed to create --into directory: %w", err)
		}
		installStart := time.Now()
		installSpinner := ui.StartSpinner("Installing " + skill.Name + "...")
		result, err := install.InstallFromDiscovery(discovery, skill, destPath, opts)
		if err != nil {
			installSpinner.Stop()
			if errors.Is(err, install.ErrSkipSameRepo) {
				ui.Warning("%s: %s", skill.Name, firstWarningLine(err.Error()))
				logSummary.SkippedSkills = append(logSummary.SkippedSkills, skill.Name)
				agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
				return logSummary, agentErr
			}
			if errors.Is(err, audit.ErrBlocked) {
				return logSummary, renderBlockedAuditError(err)
			}
			ui.StepFail("Install", skill.Name)
			return logSummary, err
		}

		installSpinner.Stop()
		logSummary.finishSkillInstall(skill.Name, destPath, installStart, result)
		agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
		return logSummary, agentErr
	}

	// Non-interactive path: --skill or --all/--yes
	if opts.HasSkillFilter() || opts.ShouldInstallAll() {
		selected := skills
		if err := resolveSkillUpdateNames(selected, source, cfg, opts); err != nil {
			return logSummary, err
		}
		if opts.Name != "" && len(selected) == 1 {
			if err := validate.SkillName(opts.Name); err != nil {
				return logSummary, fmt.Errorf("invalid skill name '%s': %w", opts.Name, err)
			}
			selected[0].Name = opts.Name
		}

		if opts.DryRun {
			logSummary.planSkills(source, selected)
			if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
				return logSummary, err
			}
			if opts.Update && (source.IsGit() || source.Type == install.SourceTypeLocalPath) {
				for _, skill := range selected {
					dest := destWithInto(cfg.EffectiveSkillsSource(), opts, skill.Name)
					if _, err := install.InstallFromDiscovery(discovery, skill, dest, opts); err != nil {
						return logSummary, err
					}
				}
			}
			fmt.Println()
			printSkillListCompact(selected)
			fmt.Println()
			ui.Done(ui.MarkNone, "Would install "+plural(len(selected), "skill"), 0)
			err := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
			ui.DryRun()
			return logSummary, err
		}

		batchSummary := installSelectedSkills(selected, discovery, cfg, opts)
		logSummary.InstalledSkills = append(logSummary.InstalledSkills, batchSummary.InstalledSkills...)
		logSummary.FailedSkills = append(logSummary.FailedSkills, batchSummary.FailedSkills...)
		logSummary.SkippedSkills = append(logSummary.SkippedSkills, batchSummary.SkippedSkills...)
		logSummary.SkillCount = len(logSummary.InstalledSkills)
		if batchSummary.Err != nil {
			return logSummary, batchSummary.Err
		}
		agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)
		return logSummary, firstError(allSkillsFailedError(len(batchSummary.InstalledSkills)+len(batchSummary.SkippedSkills), batchSummary.Failures), agentErr)
	}

	if opts.DryRun {
		if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
			return logSummary, err
		}
		// Show skill list in dry-run mode
		fmt.Println()
		printSkillListCompact(skills)
		fmt.Println()
		ui.Done(ui.MarkNone, "Would ask which skills to install", 0)
		ui.DryRun()
		return logSummary, nil
	}

	// Non-TTY with large repo: require explicit flags
	if !ui.IsTTY() && len(skills) >= largeRepoThreshold {
		ui.Note(fmt.Sprintf("Found %d skills. Non-interactive mode requires --all, --yes, or --skill <names>", len(skills)))
		return logSummary, fmt.Errorf("interactive selection not available in non-TTY mode")
	}

	batchSummary, err := askAndInstallSkills(skills, discovery, cfg, opts, &logSummary)
	if batchSummary == nil || err != nil {
		return logSummary, err
	}
	agentErr := installDiscoveredAgents(discovery, cfg, opts, &logSummary)

	return logSummary, firstError(allSkillsFailedError(len(batchSummary.InstalledSkills)+len(batchSummary.SkippedSkills), batchSummary.Failures), agentErr)
}

// askAndInstallSkills lets the user choose from skills, installs those, and adds
// them to summary. It returns nil when nothing was chosen, and both the skills
// and an error when the batch stopped early.
func askAndInstallSkills(skills []install.SkillInfo, discovery *install.DiscoveryResult, cfg *config.Config, opts install.InstallOptions, summary *installLogSummary) (*installBatchSummary, error) {
	fmt.Println()

	selected, err := askWhichSkills(skills)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		ui.Done(ui.MarkNone, "No skills selected", 0)
		return nil, nil
	}
	if err := resolveSkillUpdateNames(selected, discovery.Source, cfg, opts); err != nil {
		return nil, err
	}

	batch := installSelectedSkills(selected, discovery, cfg, opts)
	summary.InstalledSkills = append(summary.InstalledSkills, batch.InstalledSkills...)
	summary.FailedSkills = append(summary.FailedSkills, batch.FailedSkills...)
	summary.SkippedSkills = append(summary.SkippedSkills, batch.SkippedSkills...)
	summary.SkillCount = len(summary.InstalledSkills)
	return &batch, batch.Err
}

func resolveSkillUpdateNames(skills []install.SkillInfo, source *install.Source, cfg *config.Config, opts install.InstallOptions) error {
	if !opts.Update && !source.Type.IsPackage() {
		return nil
	}
	if len(skills) > 1 {
		opts = install.NewMetadataBatch(cfg.EffectiveSkillsSource(), install.MetadataBatchOptions{}).ReadOnlyOptions(opts)
	}
	names := make(map[string]bool)
	for i := range skills {
		name, err := install.ExistingSkillInstallName(cfg.EffectiveSkillsSource(), source, skills[i], opts)
		if err != nil {
			return err
		}
		key := strings.ToLower(name)
		if names[key] {
			if source.Type.IsPackage() {
				return fmt.Errorf("selected skills share the install name %q; select each member separately with --name", name)
			}
			return fmt.Errorf("skill name collision after resolving installed names: %s; update each installed skill by name instead", name)
		}
		names[key] = true
		skills[i].Name = name
	}
	return nil
}

// largeBatchProgressThreshold is the skill count above which a progress bar
// is used instead of a step spinner during batch install.
const largeBatchProgressThreshold = 20

// installSelectedSkills installs multiple skills with progress display
func installSelectedSkills(selected []install.SkillInfo, discovery *install.DiscoveryResult, cfg *config.Config, opts install.InstallOptions) installBatchSummary {
	results := make([]skillInstallResult, 0, len(selected))

	// Choose progress indicator: progress bar for large batches, spinner otherwise
	var installSpinner *ui.Spinner
	var progressBar *ui.ProgressBar
	usePB := len(selected) > largeBatchProgressThreshold
	if usePB {
		progressBar = ui.StartProgress("Installing skills", len(selected))
	} else {
		installSpinner = ui.StartSpinnerWithSteps("Installing...", len(selected))
	}

	// Ensure Into directory exists for batch installs
	if opts.Into != "" {
		if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
			if installSpinner != nil {
				installSpinner.Fail("Failed to create --into directory")
			}
			if progressBar != nil {
				progressBar.Stop()
			}
			return installBatchSummary{Err: fmt.Errorf("failed to create --into directory: %w", err)}
		}
	}

	saved := 0
	batch := newMetadataBatch(cfg.EffectiveSkillsSource(), install.MetadataBatchOptions{
		CatchSignals: !opts.DryRun,
		OnFlush:      func() { saved = len(results) },
		Discovery:    discovery,
	})
	defer func() { _ = batch.Close() }()
	batchOpts := batch.InstallOptions(opts)

	// Skills of one source can share a name; the second must not replace the first.
	installedFrom := make(map[string]string, len(selected))
	for i, skill := range selected {
		if batch.Halted() {
			break
		}
		if installSpinner != nil {
			installSpinner.NextStep(fmt.Sprintf("Installing %s...", skill.Name))
			if i == 0 {
				installSpinner.Update(fmt.Sprintf("Installing %s...", skill.Name))
			}
		}
		if progressBar != nil {
			progressBar.UpdateTitle(fmt.Sprintf("Installing %s", skill.Name))
		}

		// Determine destination path. Each skill installs independently
		// at the top level (or under --into if specified). Root orchestrator
		// skills (Path=".") get only their SKILL.md copied (handled in
		// install_apply.go), so no nesting is needed.
		destPath := destWithInto(cfg.EffectiveSkillsSource(), opts, skill.Name)
		skillOpts := batchOpts

		var installResult *install.InstallResult
		var err error
		if first, taken := installedFrom[destPath]; taken {
			err = fmt.Errorf("the source has another skill with this name, and %s is installed. To add this one too, install it with -s %s --name <new-name>",
				first, shellArg(skill.Path))
		} else {
			installResult, err = install.InstallFromDiscovery(discovery, skill, destPath, skillOpts)
		}
		if err != nil {
			r := skillInstallResult{skill: skill, success: false, message: err.Error(), err: err}
			if errors.Is(err, install.ErrSkipSameRepo) {
				r.skipped = true
				installedFrom[destPath] = skill.Path
			}
			results = append(results, r)
			if progressBar != nil {
				progressBar.Increment()
			}
			continue
		}

		installedFrom[destPath] = skill.Path
		results = append(results, skillInstallResult{
			skill:          skill,
			success:        installResult.Action != "up-to-date",
			skipped:        installResult.Action == "up-to-date",
			warnings:       installResult.Warnings,
			auditRiskLabel: installResult.AuditRiskLabel,
			auditRiskScore: installResult.AuditRiskScore,
			auditSkipped:   installResult.AuditSkipped,
			result:         installResult,
		})
		if progressBar != nil {
			progressBar.Increment()
		}
		_ = batch.FlushIfFull()
	}

	batchErr := batch.Close()
	if batchErr != nil {
		// Preserve earlier flushes, skipped items and individual errors.
		for i := saved; i < len(results); i++ {
			if results[i].success {
				results[i].success = false
				results[i].message = batchErr.Error()
				results[i].err = batchErr
			}
		}
		err := install.NotAttempted(batchErr)
		for _, skill := range selected[len(results):] {
			results = append(results, skillInstallResult{skill: skill, message: err.Error(), err: err})
		}
	}

	if progressBar != nil {
		progressBar.Stop()
	}

	// Extract repo label for skipped display (e.g. "runkids/feature-radar")
	repoLabel := repoLabelFromSource(discovery.Source)
	displayInstallResults(results, installSpinner, opts.AuditVerbose, repoLabel)

	summary := installBatchSummary{
		InstalledSkills: make([]string, 0, len(results)),
		FailedSkills:    make([]string, 0, len(results)),
		Err:             batchErr,
	}
	for _, r := range results {
		switch {
		case r.success:
			summary.InstalledSkills = append(summary.InstalledSkills, r.skill.Name)
		case r.skipped:
			// Same-repo skips are not failures; exclude from FailedSkills.
			summary.SkippedSkills = append(summary.SkippedSkills, r.skill.Name)
		default:
			summary.FailedSkills = append(summary.FailedSkills, r.skill.Name)
			summary.Failures = append(summary.Failures, install.SkillFailure{Name: r.skill.Name, Err: r.err})
		}
	}
	return summary
}

// repoLabelFromSource extracts a short "owner/repo" label from a Source's
// CloneURL for display purposes. Falls back to Source.Raw if unparsable.
func repoLabelFromSource(source *install.Source) string {
	if source == nil {
		return ""
	}
	if owner, repo := source.GitHubOwner(), source.GitHubRepo(); owner != "" && repo != "" {
		return owner + "/" + repo
	}
	// Generic: use normalised clone URL and take last two segments
	norm := source.CloneURL
	if norm == "" {
		norm = source.Raw
	}
	norm = strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(norm), "/"), ".git")
	if i := strings.LastIndex(norm, "/"); i >= 0 {
		if j := strings.LastIndex(norm[:i], "/"); j >= 0 {
			return norm[j+1:]
		}
		return norm[i+1:]
	}
	return norm
}

// newMetadataBatch is replaced in tests.
var newMetadataBatch = install.NewMetadataBatch

// printNotAttempted lists the items a stopped batch never started. There can be
// hundreds, so only the first ones are named; --json names them all.
func printNotAttempted(names []string, kind string) {
	const limit = 10
	if len(names) == 0 {
		return
	}
	list := strings.Join(names[:min(limit, len(names))], ", ")
	if len(names) > limit {
		list += fmt.Sprintf(", +%d more", len(names)-limit)
	}
	ui.Warning("%s not attempted: %s", plural(len(names), kind), list)
}

// displayInstallResults shows the final install results.
// repoLabel is used in the Skipped section header (e.g. "owner/repo").
func displayInstallResults(results []skillInstallResult, spinner *ui.Spinner, auditVerbose bool, repoLabel string) {
	var successes, skipped, failures []skillInstallResult
	totalWarnings := 0
	for _, r := range results {
		switch {
		case r.success:
			successes = append(successes, r)
		case r.skipped:
			skipped = append(skipped, r)
		default:
			failures = append(failures, r)
		}
		totalWarnings += len(r.warnings)
	}

	installed := len(successes)
	failed := len(failures)
	skippedCount := len(skipped)

	var took time.Duration
	if spinner != nil {
		spinner.Stop()
		took = time.Since(spinner.Started())
	}

	// Show failures first with details
	if failed > 0 {
		var blockedFailures, otherFailures []skillInstallResult
		var notAttempted []string
		for _, r := range failures {
			if errors.Is(r.err, install.ErrNotAttempted) {
				notAttempted = append(notAttempted, r.skill.Name)
				continue
			}
			if r.err != nil && errors.Is(r.err, audit.ErrBlocked) {
				blockedFailures = append(blockedFailures, r)
				continue
			}
			otherFailures = append(otherFailures, r)
		}

		ui.SectionLabel("Blocked / Failed")
		if len(blockedFailures) > 0 && !auditVerbose {
			threshold := summarizeBlockedThreshold(blockedFailures)
			ui.Warning("%s blocked by security audit (%s threshold)", plural(len(blockedFailures), "skill"), formatBlockedThresholdLabel(threshold))
			ui.Note("Use --force to continue blocked installs, or --skip-audit to bypass scanning for this run")
		}

		const blockedVerboseLimit = 20
		if auditVerbose && len(blockedFailures) > blockedVerboseLimit {
			// Large batch: summary line + first N verbose + rest compact
			threshold := summarizeBlockedThreshold(blockedFailures)
			ui.Warning("%s blocked by security audit (%s threshold)", plural(len(blockedFailures), "skill"), formatBlockedThresholdLabel(threshold))
			ui.Note("Use --force to continue blocked installs, or --skip-audit to bypass scanning for this run")
			for i, r := range blockedFailures {
				digest := parseAuditBlockedFailure(r.message)
				if i < blockedVerboseLimit {
					ui.StepFail(blockedSkillLabel(r.skill.Name, digest.threshold), r.message)
				} else {
					ui.StepFail(blockedSkillLabel(r.skill.Name, digest.threshold), compactInstallFailureMessage(r))
				}
			}
			remaining := len(blockedFailures) - blockedVerboseLimit
			if remaining > 0 {
				ui.Note(fmt.Sprintf("%d more blocked skill%s shown in compact form above", remaining, pluralS(remaining)))
			}
		} else {
			for _, r := range blockedFailures {
				digest := parseAuditBlockedFailure(r.message)
				msg := r.message
				if !auditVerbose {
					msg = compactInstallFailureMessage(r)
				}
				ui.StepFail(blockedSkillLabel(r.skill.Name, digest.threshold), msg)
			}
		}
		for _, r := range otherFailures {
			msg := r.message
			if !auditVerbose {
				msg = compactInstallFailureMessage(r)
			}
			ui.StepFail(r.skill.Name, msg)
		}
		printNotAttempted(notAttempted, "skill")
	}

	// Show skipped (same-repo) — grouped by directory with repo label
	if skippedCount > 0 {
		label := "Skipped (same repo)"
		if repoLabel != "" {
			label = fmt.Sprintf("Skipped (%s)", repoLabel)
		}
		ui.SectionLabel(label)
		renderSkippedByGroup(skipped)
		ui.Note("Use 'skillshare update' to refresh, or --force to overwrite")
	}

	// Show successes — condensed when many
	if installed > 0 {
		ui.SectionLabel("Installed")
		switch {
		case installed > 50:
			ui.StepDone(fmt.Sprintf("%d skills installed", installed), "")
		case installed > 10:
			maxShown := 10
			names := make([]string, 0, maxShown)
			for i, r := range successes {
				if i >= maxShown {
					break
				}
				names = append(names, r.skill.Name)
			}
			detail := strings.Join(names, ", ")
			if installed > maxShown {
				detail = fmt.Sprintf("%s ... +%d more", detail, installed-maxShown)
			}
			ui.StepDone(fmt.Sprintf("%d skills installed", installed), detail)
		default:
			for _, r := range successes {
				note := ""
				if n := len(r.warnings); n > 0 {
					note = ui.DimText(plural(n, "warning"))
				}
				ui.StepDone(r.skill.Name, note)
				if installed == 1 {
					// Single skill: show its full audit
					renderInstallWarningsWithResult("", r.warnings, auditVerbose, r.result)
				}
			}
		}
	}

	if totalWarnings > 0 {
		ui.SectionLabel("Audit Warnings")
		if auditVerbose {
			skillsWithWarnings := countSkillsWithWarnings(results)
			if skillsWithWarnings <= 20 {
				// Small batch: show full verbose detail per skill
				ui.Warning("%s during install", plural(totalWarnings, "warning"))
				for _, r := range results {
					renderInstallWarnings(r.skill.Name, r.warnings, true)
				}
			} else {
				// Large batch: compact summary + only HIGH/CRITICAL findings from top skills
				renderBatchInstallWarningsCompact(results, totalWarnings,
					"%s across all skills; HIGH/CRITICAL detail expanded below")
				fmt.Println()
				ui.Warning("HIGH/CRITICAL detail (top skills):")
				shown := 0
				for _, r := range sortResultsByHighCritical(results) {
					if shown >= 20 || !hasHighCriticalWarnings(r) {
						break
					}
					renderInstallWarningsHighCriticalOnly(r.skill.Name, r.warnings)
					shown++
				}
				remaining := skillsWithWarnings - shown
				if remaining > 0 {
					ui.Note(fmt.Sprintf("%s more with findings — run skillshare check <name> for details", plural(remaining, "skill")))
				}
			}
		} else if len(results) > 100 {
			renderUltraCompactAuditSummary(results, totalWarnings)
		} else {
			renderBatchInstallWarningsCompact(results, totalWarnings)
		}
	}

	// Closing line — skipped does not count as failure.
	mark := ui.MarkOK
	switch {
	case failed > 0 && installed == 0:
		mark = ui.MarkFail
	case failed > 0:
		mark = ui.MarkWarn
	}
	fmt.Println()
	ui.Done(mark, buildInstallSummary(installed, failed, skippedCount, "skill"), took)
	if installed > 0 {
		ui.Next("skillshare sync", "link them into your targets")
	}
}

// renderSkippedByGroup prints skipped skills grouped by their parent directory.
// Flat repos (all skills at root) print a single line; nested repos show one
// line per directory group.
func renderSkippedByGroup(skipped []skillInstallResult) {
	// Build ordered groups keyed by parent directory.
	type group struct {
		dir   string
		names []string
	}
	groupIndex := map[string]int{}
	var groups []group

	for _, r := range skipped {
		dir := filepath.Dir(r.skill.Path) // e.g. "." for root, "frontend" for "frontend/skill-a"
		if dir == "." {
			dir = ""
		}
		if idx, ok := groupIndex[dir]; ok {
			groups[idx].names = append(groups[idx].names, r.skill.Name)
		} else {
			groupIndex[dir] = len(groups)
			groups = append(groups, group{dir: dir, names: []string{r.skill.Name}})
		}
	}

	if len(groups) == 1 {
		// Single group (flat repo or all under one dir) — compact one-liner.
		prefix := ""
		if groups[0].dir != "" {
			prefix = groups[0].dir + "/ "
		}
		ui.StepSkip(prefix+strings.Join(groups[0].names, ", "), "")
		return
	}

	// Multiple groups — one line per directory.
	for _, g := range groups {
		label := strings.Join(g.names, ", ")
		if g.dir != "" {
			label = g.dir + "/ " + label
		}
		ui.StepSkip(label, "")
	}
}

// buildInstallSummary formats the one-line summary for batch install results;
// noun is "skill" or "agent".
func buildInstallSummary(installed, failed, skipped int, noun string) string {
	parts := make([]string, 0, 3)
	if installed > 0 {
		parts = append(parts, "Installed "+plural(installed, noun))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", failed))
	}
	if skipped > 0 {
		parts = append(parts, fmt.Sprintf("%d skipped", skipped))
	}
	if len(parts) == 0 {
		return "No " + noun + "s installed"
	}
	return strings.Join(parts, ", ")
}

// buildConfigInstallSummary formats the summary for installing from config,
// counting tracked repos apart from single skills.
func buildConfigInstallSummary(r install.ConfigInstallResult) string {
	var parts []string
	plainInstalled := r.Installed - r.InstalledRepos
	if r.InstalledRepos > 0 {
		parts = append(parts, fmt.Sprintf("Installed %s (%s)",
			plural(r.InstalledRepos, "tracked repo"), plural(r.InstalledRepoSkills, "skill")))
		if plainInstalled > 0 {
			parts = append(parts, plural(plainInstalled, "skill"))
		}
	} else {
		parts = append(parts, "Installed "+plural(plainInstalled, "skill"))
	}
	n := r.Skipped
	if len(r.MovedSkills) > 0 {
		parts = append(parts, fmt.Sprintf("%d moved", len(r.MovedSkills)))
		for _, name := range r.MovedSkills {
			if slices.Contains(r.SkippedSkills, name) { // counted as moved
				n--
			}
		}
	}
	if n > 0 {
		skipped := fmt.Sprintf("%d skipped", n)
		if r.SkippedRepos > 0 {
			kinds := []string{plural(r.SkippedRepos, "repo")}
			if n -= r.SkippedRepos; n > 0 {
				kinds = append(kinds, plural(n, "skill"))
			}
			skipped += " (" + strings.Join(kinds, ", ") + ")"
		}
		parts = append(parts, skipped)
	}
	if len(r.FailedSkills) > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", len(r.FailedSkills)))
	}
	return strings.Join(parts, ", ")
}

func handleDirectInstall(source *install.Source, cfg *config.Config, opts install.InstallOptions) (installLogSummary, error) {
	logSummary := installLogSummary{
		Source:         source.Raw,
		DryRun:         opts.DryRun,
		Into:           opts.Into,
		SkipAudit:      opts.SkipAudit,
		AuditVerbose:   opts.AuditVerbose,
		AuditThreshold: opts.AuditThreshold,
	}

	if opts.IsAgentMode() || opts.HasAgentFilter() {
		return logSummary, errors.New("an installed skill's name does not support --kind agent or --agent, because it updates that one skill; to install agents, give the repository or folder they are in")
	}

	// Warn about inapplicable flags
	if len(opts.Exclude) > 0 {
		ui.Warning("--exclude is only supported for multi-skill repos; ignored for direct install")
	}

	// Determine skill name
	skillName := source.Name
	if opts.Name != "" {
		skillName = opts.Name
	}

	// Validate skill name
	if err := validate.SkillName(skillName); err != nil {
		return logSummary, fmt.Errorf("invalid skill name '%s': %w", skillName, err)
	}

	// Set the name in source for display
	source.Name = skillName
	logSummary.planSkills(source, []install.SkillInfo{{Name: skillName, Path: "."}})

	// Determine destination path
	destPath := destWithInto(cfg.EffectiveSkillsSource(), opts, skillName)
	if opts.Update && !opts.Force {
		if err := install.CheckUpdateDestination(cfg.EffectiveSkillsSource(), destPath, source, parseOptsFromConfig(cfg)); err != nil {
			return logSummary, err
		}
	}

	// Ensure Into directory exists
	if err := ensureIntoDirExists(cfg.EffectiveSkillsSource(), opts); err != nil {
		return logSummary, fmt.Errorf("failed to create --into directory: %w", err)
	}

	// Cross-path duplicate detection (same as handleGitInstall)
	if !opts.Force && !opts.DryRun && source.CloneURL != "" {
		if err := install.CheckCrossPathDuplicate(cfg.EffectiveSkillsSource(), source.CloneURL, opts.Into); err != nil {
			return logSummary, err
		}
	}

	// Clone or copy with a spinner; the Source row follows once it is done
	actionMsg := "Copying"
	if source.IsGit() {
		actionMsg = "Cloning"
	}
	treeSpinner := ui.StartTreeSpinner(actionMsg+" "+skillName, true)
	if source.IsGit() && ui.IsTTY() {
		opts.OnProgress = func(line string) {
			treeSpinner.Update(line)
		}
	}

	// Execute installation
	result, err := install.Install(source, destPath, opts)
	if err != nil {
		if errors.Is(err, install.ErrSkipSameRepo) {
			treeSpinner.Warn(firstWarningLine(err.Error()))
			logSummary.SkippedSkills = append(logSummary.SkippedSkills, skillName)
			return logSummary, nil
		}
		treeSpinner.Fail("Failed to install")
		if errors.Is(err, audit.ErrBlocked) {
			return logSummary, renderBlockedAuditError(err)
		}
		return logSummary, err
	}

	treeSpinner.Stop()
	ui.StepDone("Source", sourceLabel(source.Raw))
	if opts.Into != "" {
		ui.StepContinue("Into", opts.Into)
	}
	if source.HasSubdir() {
		ui.StepContinue("Subdir", source.Subdir)
	}
	logSummary.finishSkillInstall(skillName, destPath, treeSpinner.Started(), result)

	return logSummary, nil
}

func installFromGlobalConfig(cfg *config.Config, opts install.InstallOptions) (installLogSummary, error) {
	summary := installLogSummary{
		Mode:         "global",
		Source:       "global-config",
		DryRun:       opts.DryRun,
		AuditVerbose: opts.AuditVerbose,
	}

	store, storeErr := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
	if storeErr != nil {
		return summary, fmt.Errorf("failed to load metadata: %w", storeErr)
	}
	ctx := &globalInstallContext{cfg: cfg, store: store}

	agents, agentsErr := recordedGlobalAgents(cfg, opts.DryRun)
	if agentsErr != nil {
		agentsErr = fmt.Errorf("failed to load agent metadata: %w", agentsErr)
	}
	if agentsErr == nil && len(ctx.ConfigSkills()) == 0 && len(agents) == 0 {
		ui.Done(ui.MarkNone, "No remote skills defined in metadata", 0)
		ui.Next("skillshare install <source>", "install a skill first")
		return summary, nil
	}
	if len(ctx.ConfigSkills()) == 0 {
		if agentsErr == nil {
			agentsErr = restoreGlobalAgents(cfg, 0, agents, opts, &summary)
		}
		return summary, agentsErr
	}
	err := installSkillsFromGlobalConfig(ctx, opts, &summary)
	if agentsErr != nil {
		// Their records cannot be read, so nobody knows what is missing.
		return summary, errors.Join(err, agentsErr)
	}
	if !slices.ContainsFunc(agents, func(a install.AgentDeclaration) bool { return !a.Present }) {
		return summary, err
	}
	// The skills decide the exit code; agents that failed are listed.
	agentsErr = restoreGlobalAgents(cfg, len(ctx.ConfigSkills()), agents, opts, &summary)
	if err != nil && agentsErr != nil {
		err = fmt.Errorf("%w; %w", err, agentsErr)
	}
	return summary, err
}

func installSkillsFromGlobalConfig(ctx *globalInstallContext, opts install.InstallOptions, summary *installLogSummary) error {
	total := len(ctx.ConfigSkills())
	installStart := time.Now()

	// Use quiet mode + TreeSpinner: suppress per-skill output, show summary
	opts.Quiet = true
	treeSpinner := ui.StartTreeSpinner(fmt.Sprintf("Installing %s from config...", plural(total, "skill")), false)
	if ui.IsTTY() {
		opts.OnProgress = func(line string) {
			if text := parseGitProgressLine(line); text != "" {
				treeSpinner.Update(text)
			}
		}
	}

	result, err := install.InstallFromConfig(ctx, opts)

	summary.InstalledSkills = result.InstalledSkills
	summary.FailedSkills = result.FailedSkills
	summary.SkippedSkills = result.SkippedSkills
	summary.MovedSkills = result.MovedSkills
	summary.SkillCount = len(result.InstalledSkills)

	if err != nil {
		treeSpinner.Stop()
		elapsed := time.Since(installStart)
		parts := []string{"Installed " + plural(len(result.InstalledSkills), "skill")}
		if len(result.FailedSkills) > 0 {
			parts = append(parts, fmt.Sprintf("%d failed", len(result.FailedSkills)))
		}
		ui.StepResult("error", strings.Join(parts, ", "), elapsed)
		return err
	}

	treeSpinner.Stop()
	if opts.DryRun {
		ui.DryRun()
		return configSkillsFailedError(len(ctx.ConfigSkills())-len(result.Failures), result.Failures)
	}

	elapsed := time.Since(installStart)
	status := "success"
	if len(result.FailedSkills) > 0 {
		status = "error"
	}
	ui.StepResult(status, buildConfigInstallSummary(result), elapsed)

	// Show failed details
	if len(result.FailedSkills) > 0 {
		fmt.Println()
		for _, f := range result.Failures {
			ui.StepFail(f.Name, firstWarningLine(f.Err.Error()))
		}
	}

	if result.Installed > 0 {
		ui.Next("skillshare sync", "link them into your targets")
	}

	return configSkillsFailedError(len(result.InstalledSkills)+result.Skipped, result.Failures)
}

// renderSkillMeta prints the skill's description and license; the Install
// row that follows names where it goes.
func renderSkillMeta(skill install.SkillInfo) {
	if skill.Description != "" {
		ui.StepContinue("Desc", truncateDesc(skill.Description, 100))
	}
	if skill.License != "" {
		ui.StepContinue("License", skill.License)
	}
}

// sourceLabel is an install source for display, with the home folder as ~.
func sourceLabel(raw string) string {
	if command, ok := install.SourceCommand(raw); ok {
		return command
	}
	if rest, ok := strings.CutPrefix(raw, "file://"); ok {
		return "file://" + utils.FoldHomePath(rest)
	}
	return utils.FoldHomePath(raw)
}

// finishSkillInstall renders a single result and counts only applied installs.
func (s *installLogSummary) finishSkillInstall(name, dest string, start time.Time, result *install.InstallResult) {
	if result.Action == "up-to-date" {
		s.SkippedSkills = append(s.SkippedSkills, name)
		ui.StepSkip(name, "up to date")
		return
	}
	renderInstallWarningsWithResult("", result.Warnings, s.AuditVerbose, result)
	printInstallRow(name, dest, s.DryRun, start)
	if !s.DryRun {
		ui.Next("skillshare sync", "link it into your targets")
		s.InstalledSkills = append(s.InstalledSkills, name)
		s.SkillCount = len(s.InstalledSkills)
	}
}

// printInstallRow reports a skill installed into destPath, or one a dry run
// would install there.
func printInstallRow(name, destPath string, dryRun bool, start time.Time) {
	value := name + " " + ui.DimText("→ "+utils.FoldHomePath(destPath))
	if dryRun {
		ui.Row(ui.MarkNone, "Install", value, ui.RowWidth("Install"))
		fmt.Println()
		ui.DryRun()
		return
	}
	ui.Row(ui.MarkOK, "Install", value+ui.Took(time.Since(start)), ui.RowWidth("Install"))
}

// renderTrackedRepoMeta names what a tracked repo holds, when the list is
// short enough to read; label is "Skills" or "Agents".
func renderTrackedRepoMeta(label string, names []string) {
	if len(names) > 0 && len(names) <= 10 {
		ui.StepContinue(label, strings.Join(names, ", "))
	}
}

// truncateDesc truncates a description string to max runes, appending " ..." if truncated.
func truncateDesc(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + " ..."
}

// agentInstallDest returns where a repo's agents land and the options that
// install them there. A dry run returns before the install looks at the group,
// so the group is validated here. Agents follow no source links.
func agentInstallDest(cfg *config.Config, opts install.InstallOptions) (string, install.InstallOptions, error) {
	agentOpts := opts
	agentOpts.SourceDir = cfg.EffectiveAgentsSource()
	agentOpts.SourceFollow = nil
	if opts.Into != "" {
		if err := validate.AgentGroup(opts.Into); err != nil {
			return "", agentOpts, fmt.Errorf("invalid agent group: %w", err)
		}
	}
	var err error
	if opts.DryRun && opts.Into != "" {
		err = sourcefs.EnsureDirIn(agentOpts.SourceDir, opts.Into, true, nil)
	}
	return agentsDirWithInto(agentOpts.SourceDir, opts), agentOpts, err
}

// handleAgentInstall installs agents from a pure-agent repo.
// Matches the skill install flow: single→direct, multi→TUI/flags, batch progress.
func handleAgentInstall(discovery *install.DiscoveryResult, agentsDir string, opts install.InstallOptions, logSummary installLogSummary) (installLogSummary, error) {
	agents := discovery.Agents
	logSummary.agentsFollow()

	// Single agent: install directly (matches single-skill pattern)
	if len(agents) == 1 && !opts.HasAgentFilter() && !opts.ShouldInstallAll() {
		agent := agents[0]
		if opts.DryRun {
			ui.Row(ui.MarkNone, "Install", agent.Name+" "+ui.DimText("→ "+utils.FoldHomePath(filepath.Join(agentsDir, agent.FileName))), ui.RowWidth("Install"))
			fmt.Println()
			ui.DryRun()
			return logSummary, nil
		}
		spinner := ui.StartSpinner(fmt.Sprintf("Installing agent %s...", agent.Name))
		result, err := install.InstallAgentFromDiscovery(discovery, agent, agentsDir, opts)
		spinner.Stop()
		if err != nil {
			ui.StepFail("Install", agent.Name)
			return logSummary, err
		}
		if result.Action == "skipped" {
			ui.StepSkip(agent.Name, strings.Join(result.Warnings, "; "))
			logSummary.SkippedSkills = append(logSummary.SkippedSkills, agent.Name)
		} else {
			ui.Row(ui.MarkOK, "Install", agent.Name+" "+ui.DimText("→ "+utils.FoldHomePath(filepath.Join(agentsDir, agent.FileName)))+ui.Took(time.Since(spinner.Started())), ui.RowWidth("Install"))
			logSummary.SkillCount = 1
			logSummary.InstalledSkills = append(logSummary.InstalledSkills, agent.Name)
			ui.Next("skillshare sync agents", "link it into your targets")
		}
		return logSummary, nil
	}

	// Dry-run: show list and return
	if opts.DryRun {
		selected := agents
		if opts.HasAgentFilter() || opts.ShouldInstallAll() {
			var err error
			selected, err = selectAgents(agents, opts)
			if err != nil {
				return logSummary, err
			}
		}
		logSummary.planAgents(discovery.Source, selected)
		fmt.Println()
		for _, a := range selected {
			fmt.Printf("  %s  %s\n", a.Name, ui.DimText(a.FileName))
		}
		fmt.Println()
		ui.Done(ui.MarkNone, "Would install "+plural(len(selected), "agent"), 0)
		ui.DryRun()
		return logSummary, nil
	}

	// Non-interactive: --all/--yes or -a filter
	if opts.HasAgentFilter() || opts.ShouldInstallAll() {
		selected, err := selectAgents(agents, opts)
		if err != nil {
			return logSummary, err
		}
		fmt.Println()
		batchSummary := installSelectedAgents(selected, discovery, agentsDir, opts)
		logSummary.InstalledSkills = append(logSummary.InstalledSkills, batchSummary.InstalledSkills...)
		logSummary.FailedSkills = append(logSummary.FailedSkills, batchSummary.FailedSkills...)
		logSummary.SkippedSkills = append(logSummary.SkippedSkills, batchSummary.SkippedSkills...)
		logSummary.SkillCount = len(logSummary.InstalledSkills)
		if batchSummary.Err != nil {
			return logSummary, batchSummary.Err
		}
		return logSummary, agentsFailedError(batchSummary.Failures)
	}

	// Non-TTY fallback
	if !ui.IsTTY() {
		ui.Note(fmt.Sprintf("Found %d agents. Non-interactive mode requires --all, --yes, or -a <names>", len(agents)))
		return logSummary, fmt.Errorf("interactive selection not available in non-TTY mode")
	}

	// Interactive TUI selection
	fmt.Println()
	selected, err := selectAgents(agents, opts)
	if err != nil {
		return logSummary, err
	}
	if len(selected) == 0 {
		ui.Done(ui.MarkNone, "No agents selected", 0)
		return logSummary, nil
	}

	fmt.Println()
	batchSummary := installSelectedAgents(selected, discovery, agentsDir, opts)
	logSummary.InstalledSkills = append(logSummary.InstalledSkills, batchSummary.InstalledSkills...)
	logSummary.FailedSkills = append(logSummary.FailedSkills, batchSummary.FailedSkills...)
	logSummary.SkippedSkills = append(logSummary.SkippedSkills, batchSummary.SkippedSkills...)
	logSummary.SkillCount = len(logSummary.InstalledSkills)
	if batchSummary.Err != nil {
		return logSummary, batchSummary.Err
	}
	return logSummary, agentsFailedError(batchSummary.Failures)
}

// installDiscoveredAgents installs agents from a mixed repo after skills have been installed.
func installDiscoveredAgents(discovery *install.DiscoveryResult, cfg *config.Config, opts install.InstallOptions, summary *installLogSummary) error {
	if len(discovery.Agents) == 0 {
		return nil
	}
	// Don't auto-install the repo's agents when the user scoped the install to
	// specific skills (--kind skill or -s/--skill) without also requesting
	// agents via -a. Agents only come along on --all/--yes or an explicit
	// agent request. (issue #183)
	if opts.Kind == "skill" || (opts.HasSkillFilter() && !opts.HasAgentFilter()) {
		return nil
	}

	// Honor agent selection: -a/--agent installs only the named agents,
	// --all/--yes installs all, otherwise prompt. (issue #183)
	selected, err := selectAgents(discovery.Agents, opts)
	if err != nil {
		ui.ErrorMsg("%v", err)
		return err
	}
	if len(selected) == 0 {
		return nil
	}
	summary.agentsFollow()

	agentsDir, agentOpts, err := agentInstallDest(cfg, opts)
	if err != nil {
		return err
	}
	var pending []string
	saved := func() {
		for _, name := range pending {
			ui.StepDone(name, "installed")
		}
		summary.InstalledSkills = append(summary.InstalledSkills, pending...)
		pending = nil
	}
	batch := newMetadataBatch(agentOpts.SourceDir, install.MetadataBatchOptions{
		CatchSignals: !opts.DryRun,
		OnFlush:      saved,
	})
	defer func() { _ = batch.Close() }()
	agentOpts = batch.InstallOptions(agentOpts)
	ui.Section("Agents")
	var failures []install.SkillFailure
	attempted := 0
	for _, agent := range selected {
		if batch.Halted() {
			break
		}
		spinner := ui.StartSpinner(fmt.Sprintf("Installing agent %s...", agent.Name))
		result, err := install.InstallAgentFromDiscovery(discovery, agent, agentsDir, agentOpts)
		spinner.Stop()
		if errors.Is(err, install.ErrNotAttempted) {
			break // the batch stopped during its audit
		}
		attempted++
		switch {
		case err != nil:
			ui.StepFail(agent.Name, err.Error())
			summary.FailedSkills = append(summary.FailedSkills, agent.Name)
			failures = append(failures, install.SkillFailure{Name: agent.Name, Err: err})
		case result.Action == "skipped":
			summary.SkippedSkills = append(summary.SkippedSkills, agent.Name)
			ui.StepSkip(agent.Name, strings.Join(result.Warnings, "; "))
		case agentOpts.DryRun:
			summary.planAgents(discovery.Source, []install.AgentInfo{agent})
			ui.Row(ui.MarkNone, agent.Name, "would install", ui.RowWidth(agent.Name))
		default:
			pending = append(pending, agent.Name)
			_ = batch.FlushIfFull()
		}
	}
	if err := batch.Close(); err != nil {
		for _, name := range pending {
			ui.StepFail(name, err.Error())
			summary.FailedSkills = append(summary.FailedSkills, name)
		}
		var left []string
		for _, agent := range selected[attempted:] {
			left = append(left, agent.Name)
		}
		printNotAttempted(left, "agent")
		summary.FailedSkills = append(summary.FailedSkills, left...)
		return errors.Join(agentsFailedError(failures), err)
	}
	saved()
	return agentsFailedError(failures)
}

// agentInstallResult tracks the outcome of a single agent install.
type agentInstallResult struct {
	agent   install.AgentInfo
	success bool
	skipped bool
	message string
	err     error
}

// installSelectedAgents installs a batch of agents with progress display.
func installSelectedAgents(selected []install.AgentInfo, discovery *install.DiscoveryResult, agentsDir string, opts install.InstallOptions) installBatchSummary {
	results := make([]agentInstallResult, 0, len(selected))

	var installSpinner *ui.Spinner
	var progressBar *ui.ProgressBar
	if len(selected) > largeBatchProgressThreshold {
		progressBar = ui.StartProgress("Installing agents", len(selected))
	} else {
		installSpinner = ui.StartSpinnerWithSteps("Installing...", len(selected))
	}

	agentsRoot := opts.SourceDir
	if agentsRoot == "" && opts.Into == "" {
		agentsRoot = agentsDir
	}
	saved := 0
	batch := newMetadataBatch(agentsRoot, install.MetadataBatchOptions{
		CatchSignals: !opts.DryRun,
		OnFlush:      func() { saved = len(results) },
	})
	defer func() { _ = batch.Close() }()
	batchOpts := batch.InstallOptions(opts)

	for i, agent := range selected {
		if batch.Halted() {
			break
		}
		if installSpinner != nil {
			installSpinner.NextStep(fmt.Sprintf("Installing %s...", agent.Name))
			if i == 0 {
				installSpinner.Update(fmt.Sprintf("Installing %s...", agent.Name))
			}
		}
		if progressBar != nil {
			progressBar.UpdateTitle(fmt.Sprintf("Installing %s", agent.Name))
		}

		result, err := install.InstallAgentFromDiscovery(discovery, agent, agentsDir, batchOpts)
		if err != nil {
			results = append(results, agentInstallResult{agent: agent, message: err.Error(), err: err})
		} else if result.Action == "skipped" {
			results = append(results, agentInstallResult{agent: agent, skipped: true, message: strings.Join(result.Warnings, "; ")})
		} else {
			results = append(results, agentInstallResult{agent: agent, success: true})
		}

		if progressBar != nil {
			progressBar.Increment()
		}
		_ = batch.FlushIfFull()
	}

	batchErr := batch.Close()
	if batchErr != nil {
		// Preserve earlier flushes, skipped items and individual errors.
		for i := saved; i < len(results); i++ {
			if results[i].success {
				results[i].success = false
				results[i].message = batchErr.Error()
				results[i].err = batchErr
			}
		}
		err := install.NotAttempted(batchErr)
		for _, agent := range selected[len(results):] {
			results = append(results, agentInstallResult{agent: agent, message: err.Error(), err: err})
		}
	}

	if progressBar != nil {
		progressBar.Stop()
	}

	displayAgentInstallResults(results, installSpinner)

	summary := installBatchSummary{Err: batchErr}
	for _, r := range results {
		if r.success {
			summary.InstalledSkills = append(summary.InstalledSkills, r.agent.Name)
		} else if r.skipped {
			summary.SkippedSkills = append(summary.SkippedSkills, r.agent.Name)
		} else {
			summary.FailedSkills = append(summary.FailedSkills, r.agent.Name)
			summary.Failures = append(summary.Failures, install.SkillFailure{Name: r.agent.Name, Err: r.err})
		}
	}
	return summary
}

// displayAgentInstallResults renders the install outcome for a batch of agents.
func displayAgentInstallResults(results []agentInstallResult, spinner *ui.Spinner) {
	var installed, failed, skippedCount int
	for _, r := range results {
		switch {
		case r.success:
			installed++
		case r.skipped:
			skippedCount++
		default:
			failed++
		}
	}

	var took time.Duration
	if spinner != nil {
		spinner.Stop()
		took = time.Since(spinner.Started())
	}

	if failed > 0 {
		ui.SectionLabel("Failed")
		var notAttempted []string
		for _, r := range results {
			switch {
			case errors.Is(r.err, install.ErrNotAttempted):
				notAttempted = append(notAttempted, r.agent.Name)
			case !r.success && !r.skipped:
				ui.StepFail(r.agent.Name, r.message)
			}
		}
		printNotAttempted(notAttempted, "agent")
	}
	if skippedCount > 0 {
		ui.SectionLabel("Skipped")
		for _, r := range results {
			if r.skipped {
				ui.StepSkip(r.agent.Name, r.message)
			}
		}
	}
	if installed > 0 {
		ui.SectionLabel("Installed")
		for _, r := range results {
			if r.success {
				ui.StepDone(r.agent.Name, "")
			}
		}
	}

	mark := ui.MarkOK
	switch {
	case failed > 0 && installed == 0:
		mark = ui.MarkFail
	case failed > 0:
		mark = ui.MarkWarn
	}
	fmt.Println()
	ui.Done(mark, buildInstallSummary(installed, failed, skippedCount, "agent"), took)
	if installed > 0 {
		ui.Next("skillshare sync agents", "link them into your targets")
	}
}
