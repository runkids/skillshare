package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

func cmdInstallProject(args []string, root string) (installLogSummary, error) {
	parsed, showHelp, err := parseInstallArgs(args)
	if showHelp {
		printInstallHelp()
		return installLogSummary{Mode: "project"}, nil
	}
	if err != nil {
		return installLogSummary{Mode: "project"}, err
	}
	applyInstallJSONDefaults(parsed)
	return cmdInstallProjectParsed(parsed, root)
}

func cmdInstallProjectParsed(parsed *installArgs, root string) (summary installLogSummary, err error) {
	summary = installLogSummary{
		Mode: "project",
	}
	summary.DryRun = parsed.opts.DryRun
	summary.Tracked = parsed.opts.Track
	summary.Source = parsed.sourceArg
	summary.Into = parsed.opts.Into
	summary.SkipAudit = parsed.opts.SkipAudit
	summary.FrozenMode = parsed.frozen

	// A check never creates the project it checks.
	hasConfig := projectConfigExists(root)
	if parsed.frozen && !hasConfig {
		return summary, projectSetupError{fmt.Errorf("no project config found: --frozen checks an existing project and does not create one")}
	}
	if !hasConfig && parsed.opts.Into != "" {
		if err := validate.IntoPath(parsed.opts.Into); err != nil {
			return summary, err
		}
	}
	// A preview writes only when it regenerates a missing gitignored config.
	if !parsed.opts.DryRun || regeneratesProjectConfig(root) {
		release, warning, err := lockProject(root)
		if err != nil {
			return summary, err
		}
		defer release()
		if warning != "" {
			ui.Warning("%s", warning)
			// Later steps replace the summary, so add it at the end.
			defer func() { summary.Warnings = append(summary.Warnings, warning) }()
		}
	}
	if err := ensureProjectConfigFor(root, parsed.opts.DryRun); err != nil {
		return summary, projectSetupError{err}
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return summary, err
	}
	if parsed.opts.AuditThreshold == "" {
		parsed.opts.AuditThreshold = resolveAuditPolicy(projectAuditConfig(runtime.config), auditOptions{}).Threshold
	}
	parsed.opts.Commands = newCommandRunner(parsed.jsonOutput)
	defer parsed.opts.Commands.Close()
	parsed.opts.KeepCopy = keepCopyInTrash(root)
	defer parsed.forgetReplacedCommands(runtime.sourcePath)()
	if err := parsed.approveCommand(); err != nil {
		return summary, err
	}
	parsed.opts.AuditProjectRoot = root
	parsed.opts.SourceFollow = runtime.skillsWalk().Follow
	summary.AuditThreshold = parsed.opts.AuditThreshold

	if parsed.sourceArg == "" {
		hasSourceFlags := parsed.opts.Name != "" || parsed.opts.Into != "" ||
			parsed.opts.Track || parsed.opts.HasSkillFilter() || parsed.opts.HasAgentFilter() ||
			len(parsed.opts.Exclude) > 0 || parsed.opts.Update || parsed.opts.Branch != "" ||
			parsed.opts.Kind != ""
		if hasSourceFlags || ((parsed.opts.All || parsed.opts.Yes) && !parsed.jsonOutput) {
			return summary, fmt.Errorf("flags --name, --into, --track, --skill, --agent, --kind, --exclude, --all, --yes, --branch, and --update require a source argument")
		}
		summary.Source = "project-config"
		// Ordinary config installs follow lock advances; JSON alone preserves
		// installed copies until the caller explicitly requests --force.
		if parsed.frozen {
			// Existing copies are verified, never moved.
			return installFromProjectConfigFrozen(runtime, parsed.opts)
		}
		if !parsed.jsonOutput {
			parsed.opts.Update = true
		}
		return installFromProjectConfig(runtime, parsed.opts)
	}

	if hasConfig && parsed.opts.Into != "" {
		if err := validate.InstallIntoPath(parsed.opts.Into, runtime.sourcePath, parsed.opts.SourceFollow); err != nil {
			return summary, err
		}
	}

	// A forced reinstall moves a skill that is already pinned.
	if !parsed.opts.DryRun {
		defer trackProjectLock(runtime)()
	}

	// Unreadable agents stop only an install that brings some; their files say nothing about skills.
	var agents *config.ProjectAgents
	var agentsErr error
	if !parsed.opts.DryRun {
		if agents, _, agentsErr = openProjectAgents(root, runtime.config, false); agentsErr != nil && (parsed.opts.IsAgentMode() || parsed.opts.HasAgentFilter()) {
			return summary, agentsErr
		}
	}

	cfg := configFromProjectRuntime(runtime)
	source, resolvedFromMeta, err := resolveInstallSource(parsed.sourceArg, parsed.opts, cfg)
	if err == nil && parsed.opts.Branch != "" {
		source.Branch = parsed.opts.Branch
	}
	if err != nil {
		return summary, err
	}
	if err := install.RejectProjectRootLocalInstall(source, root); err != nil {
		return summary, err
	}

	if resolvedFromMeta {
		useRecordedFolder(source, &parsed.opts)
		summary, err = handleDirectInstall(source, cfg, parsed.opts)
	} else {
		summary, err = dispatchInstall(source, cfg, parsed.opts)
	}
	summary.Mode = "project"
	if parsed.opts.DryRun || (err != nil && len(summary.InstalledSkills) == 0) {
		return summary, err
	}
	// Record what installed even when part of the install failed, such as an
	// agent, so another checkout can reproduce it.
	named := summary.namedPaths(parsed.opts.Into)
	if reconcileErr := reconcileProjectInstalledSkills(runtime, named...); reconcileErr != nil {
		return summary, errors.Join(err, reconcileErr)
	}
	summary.Warnings = append(summary.Warnings, noteHowSkillsAreShared(runtime, named)...)
	if agentsErr == nil {
		var warnings []string
		warnings, agentsErr = recordProjectAgents(runtime, agents, source, summary)
		summary.Warnings = append(summary.Warnings, warnings...)
	} else if len(summary.agentPaths()) == 0 {
		agentsErr = nil
	}
	return summary, errors.Join(err, agentsErr)
}

// noteHowSkillsAreShared tells the user what the skills just installed still need
// to reach teammates, and returns the warnings.
func noteHowSkillsAreShared(runtime *projectRuntime, named []string) []string {
	commit, warnings := config.SharingNotes(runtime.root, runtime.config, runtime.skillsStore, runtime.sourcePath, named)
	for _, warning := range warnings {
		ui.Warning("%s", warning)
	}
	if note := config.CommitNote(commit); note != "" {
		ui.Note(note)
	}
	return warnings
}

// agentsFollow notes which names are skills before agents join the same lists.
func (s *installLogSummary) agentsFollow() {
	s.SkillsOnly, s.WithAgents = slices.Concat(s.InstalledSkills, s.SkippedSkills), true
}

// namedPaths lists the source-relative paths the install was asked for, those
// that were there already included.
func (s installLogSummary) namedPaths(into string) []string {
	names := slices.Concat(s.InstalledSkills, s.SkippedSkills)
	if s.WithAgents { // an agent must not declare a skill of the same name
		names = s.SkillsOnly
	}
	if s.Tracked { // the skills are inside the repo, which has the record
		names = []string{s.TrackedRepo}
	}
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = path.Join(filepath.ToSlash(into), name)
	}
	return paths
}

// installFromProjectConfig installs what config.yaml declares: skills, then
// agents. The agents do not depend on the skills, so each is tried.
func installFromProjectConfig(runtime *projectRuntime, opts install.InstallOptions) (installLogSummary, error) {
	agents, store, agentsErr := openProjectAgents(runtime.root, runtime.config, opts.DryRun)
	if agentsErr != nil {
		agentsErr = fmt.Errorf("failed to read the project's agents: %w", agentsErr)
	}
	skills := len(runtime.config.Skills)
	summary := installLogSummary{Mode: "project", Source: "project-config", DryRun: opts.DryRun}
	var err error
	if skills > 0 || agents == nil || !agents.Any() {
		summary, err = installSkillsFromProjectConfig(runtime, opts)
	} else {
		ui.Next(warnUndeclaredSkills(runtime)...)
	}
	if agentsErr != nil {
		return summary, errors.Join(err, agentsErr)
	}
	// The skills decide the exit code when there are some; agents that failed are listed.
	agentsErr = restoreProjectAgents(runtime, agents, store, skills, opts, &summary)
	ui.Next(warnUndeclaredAgents(agents, &summary)...)
	return summary, errors.Join(err, agentsErr)
}

func installSkillsFromProjectConfig(runtime *projectRuntime, opts install.InstallOptions) (installLogSummary, error) {
	summary := installLogSummary{
		Mode:   "project",
		Source: "project-config",
		DryRun: opts.DryRun,
	}

	ctx := &projectInstallContext{runtime: runtime}

	lock, err := install.LoadLock(projectdir.Resolve(runtime.root))
	if err != nil {
		return summary, err
	}
	opts.Lock = lock
	opts.Committed = config.CommittedInProject(runtime.root, runtime.sourcePath)

	if len(ctx.ConfigSkills()) == 0 {
		rebuilt, err := rebuildSkillsFromMetadata(runtime)
		if err != nil {
			return summary, err
		}
		if rebuilt == 0 {
			ui.Done(ui.MarkNone, "No remote skills defined in .skillshare/config.yaml", 0)
			ui.Next(warnUndeclaredSkills(runtime)...)
			return summary, nil
		}
		ui.Note(fmt.Sprintf("config.yaml has no skills list, but .metadata.json names %d remote skill(s). The list was rebuilt from that record.", rebuilt))
	}

	opts.Moved, summary.Warnings, err = install.FollowTeamMoves(ctx, opts.DryRun)
	for _, warning := range summary.Warnings {
		ui.Warning("%s", warning)
	}
	if err != nil {
		summary.MovedSkills = slices.Sorted(maps.Keys(opts.Moved))
		return summary, err
	}
	total := len(ctx.ConfigSkills())
	spinner := ui.StartSpinner(fmt.Sprintf("Installing %d skill(s) from config...", total))

	result, err := install.InstallFromConfig(ctx, opts)
	if err != nil {
		spinner.Fail("Install failed")
		summary.InstalledSkills = result.InstalledSkills
		summary.FailedSkills = result.FailedSkills
		summary.SkippedSkills = result.SkippedSkills
		summary.MovedSkills = result.MovedSkills
		summary.SkillCount = len(result.InstalledSkills)
		return summary, err
	}

	summary.InstalledSkills = result.InstalledSkills
	summary.FailedSkills = result.FailedSkills
	summary.SkippedSkills = result.SkippedSkills
	summary.MovedSkills = result.MovedSkills
	summary.SkillCount = len(result.InstalledSkills)

	if opts.DryRun {
		spinner.Stop()
		// The skills that would move are not left over: do not advise to remove them.
		for to, from := range opts.Moved {
			runtime.skillsStore.MovePath(from, to)
		}
		ui.Next(warnUndeclaredSkills(runtime)...)
		return summary, configSkillsFailedError(total-len(result.Failures), result.Failures)
	}

	spinner.Stop()
	fmt.Println()
	if err := allSkillsFailedError(len(result.InstalledSkills)+result.Skipped, result.Failures); err != nil {
		return summary, err
	}
	ui.Done(ui.MarkOK, buildConfigInstallSummary(result), time.Since(spinner.Started()))
	next := []string{"skillshare sync", "link them into your targets"}
	ui.Next(append(next, warnUndeclaredSkills(runtime)...)...)

	return summary, configSkillsFailedError(len(result.InstalledSkills)+result.Skipped, result.Failures)
}

// remoteSkillsInMetadata counts remote skills the record names and the config
// does not. A folder from this machine does not count.
func remoteSkillsInMetadata(runtime *projectRuntime) int {
	if len(runtime.config.Skills) > 0 {
		return 0
	}
	n := 0
	for _, key := range runtime.skillsStore.List() {
		entry := runtime.skillsStore.Get(key)
		if entry == nil || entry.Source == "" || entry.Kind == "agent" || entry.Bundle != "" || entry.IsLocalSource() && filepath.IsAbs(entry.Source) {
			continue
		}
		n++
	}
	return n
}

// rebuildSkillsFromMetadata writes remote skills recorded in .metadata.json
// back into a config that lost its skills list (0.19.0 through 0.19.11).
// A skill from a folder on this machine stays out: teammates may not have it.
func rebuildSkillsFromMetadata(runtime *projectRuntime) (int, error) {
	var skills []config.SkillEntry
	for _, key := range runtime.skillsStore.List() {
		entry := runtime.skillsStore.Get(key)
		if entry == nil || entry.Source == "" || entry.Kind == "agent" || entry.Bundle != "" || entry.IsLocalSource() && filepath.IsAbs(entry.Source) {
			continue
		}
		name := filepath.ToSlash(install.KeyToRelPath(key, entry))
		skills = append(skills, config.SkillEntry{
			Name:    name,
			Source:  entry.Source,
			Tracked: entry.Tracked,
			Group:   entry.Group,
			Branch:  entry.Branch,
		})
	}
	if len(skills) == 0 {
		return 0, nil
	}
	slices.SortFunc(skills, func(a, b config.SkillEntry) int { return strings.Compare(a.Name, b.Name) })
	runtime.config.Skills = skills
	if err := runtime.config.Save(runtime.root); err != nil {
		return 0, fmt.Errorf("failed to write the skills list back to config.yaml: %w", err)
	}
	return len(skills), nil
}

// warnUndeclaredSkills names installed skills that config.yaml no longer lists,
// and returns the command that removes them as a pair for ui.Next. They may be
// the only copy of the user's edits, so removing them is left to the user.
func warnUndeclaredSkills(runtime *projectRuntime) []string {
	names := config.UndeclaredProjectSkills(runtime.root, runtime.config, runtime.skillsStore, runtime.sourcePath)
	if len(names) == 0 {
		return nil
	}
	ui.Warning("Installed here but not in config.yaml: %s", strings.Join(names, ", "))
	ui.Note("To keep one in the project, install it again from its source.")
	// v0.16 to v0.18 move the list out of config.yaml, so nobody may have removed anything.
	if reg, err := config.LoadRegistry(config.ProjectDir(runtime.root)); err == nil && len(reg.Skills) > 0 {
		ui.Note("registry.yaml is here too: a teammate with an older skillshare may have moved the list there.")
		return nil
	}
	// Uninstalling a folder also takes the skills below it, a teammate's included.
	var alone []string
	for _, name := range names {
		if holdsOtherSkills(runtime, name) {
			ui.Note(name + " also holds other skills. Uninstalling it removes them too.")
			continue
		}
		alone = append(alone, name)
	}
	if len(alone) == 0 {
		return nil
	}
	return []string{"skillshare uninstall " + strings.Join(alone, " ") + " -p", "if your team moved or removed them"}
}

// holdsOtherSkills reports whether the folder of name holds a skill that did not
// come with it: installed or declared on its own, or written there by hand.
func holdsOtherSkills(runtime *projectRuntime, name string) bool {
	others := runtime.skillsStore.List()
	for _, s := range runtime.config.Skills {
		others = append(others, s.FullName())
	}
	if slices.ContainsFunc(others, func(other string) bool { return strings.HasPrefix(other, name+"/") }) {
		return true
	}
	if runtime.skillsStore.GetByPath(name).Tracked { // the skills in it came with the repo
		return false
	}
	found := false
	dir := utils.ResolveSymlink(filepath.Join(runtime.sourcePath, filepath.FromSlash(name)))
	err := sourcewalk.WalkDir(dir, sourcewalk.Options{}, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "SKILL.md" && filepath.Dir(p) != dir {
			found = true
			return filepath.SkipAll
		}
		return err
	})
	return found || err != nil
}
