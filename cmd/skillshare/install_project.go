package main

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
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

func cmdInstallProjectParsed(parsed *installArgs, root string) (installLogSummary, error) {
	summary := installLogSummary{
		Mode: "project",
	}
	summary.DryRun = parsed.opts.DryRun
	summary.Tracked = parsed.opts.Track
	summary.Source = parsed.sourceArg
	summary.Into = parsed.opts.Into
	summary.SkipAudit = parsed.opts.SkipAudit
	summary.FrozenMode = parsed.frozen

	// A check never creates the project it checks.
	if parsed.frozen && !projectConfigExists(root) {
		return summary, projectSetupError{fmt.Errorf("no project config found: --frozen checks an existing project and does not create one")}
	}
	if err := ensureProjectConfigFor(root, parsed.opts.DryRun); err != nil {
		return summary, projectSetupError{err}
	}

	runtime, err := loadProjectRuntime(root)
	if err != nil {
		return summary, err
	}
	if parsed.opts.AuditThreshold == "" {
		parsed.opts.AuditThreshold = runtime.config.Audit.BlockThreshold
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

	// A forced reinstall moves a skill that is already pinned.
	if !parsed.opts.DryRun {
		defer trackProjectLock(runtime)()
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
	return summary, errors.Join(err, reconcileProjectInstalledSkills(runtime, summary.namedPaths(parsed.opts.Into)...))
}

// namedPaths lists the source-relative paths the install was asked for, those
// that were there already included.
func (s installLogSummary) namedPaths(into string) []string {
	names := slices.Concat(s.InstalledSkills, s.SkippedSkills)
	if s.Tracked { // the skills are inside the repo, which has the record
		names = []string{s.TrackedRepo}
	}
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = path.Join(filepath.ToSlash(into), name)
	}
	return paths
}

func installFromProjectConfig(runtime *projectRuntime, opts install.InstallOptions) (installLogSummary, error) {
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

	if len(ctx.ConfigSkills()) == 0 {
		ui.Done(ui.MarkNone, "No remote skills defined in .skillshare/config.yaml", 0)
		warnUndeclaredSkills(runtime)
		return summary, nil
	}

	total := len(ctx.ConfigSkills())
	spinner := ui.StartSpinner(fmt.Sprintf("Installing %d skill(s) from config...", total))

	result, err := install.InstallFromConfig(ctx, opts)
	if err != nil {
		spinner.Fail("Install failed")
		summary.InstalledSkills = result.InstalledSkills
		summary.FailedSkills = result.FailedSkills
		summary.SkippedSkills = result.SkippedSkills
		summary.SkillCount = len(result.InstalledSkills)
		return summary, err
	}

	summary.InstalledSkills = result.InstalledSkills
	summary.FailedSkills = result.FailedSkills
	summary.SkippedSkills = result.SkippedSkills
	summary.SkillCount = len(result.InstalledSkills)

	if opts.DryRun {
		spinner.Stop()
		return summary, nil
	}

	spinner.Stop()
	fmt.Println()
	if err := allSkillsFailedError(len(result.InstalledSkills)+result.Skipped, result.Failures); err != nil {
		return summary, err
	}
	ui.Done(ui.MarkOK, buildConfigInstallSummary(result), time.Since(spinner.Started()))
	warnUndeclaredSkills(runtime)
	ui.Next("skillshare sync", "link them into your targets")

	return summary, nil
}

// warnUndeclaredSkills names installed skills that config.yaml no longer lists.
// They may be the only copy of the user's edits, so removing them is left to the user.
func warnUndeclaredSkills(runtime *projectRuntime) {
	names := config.UndeclaredProjectSkills(runtime.config, runtime.skillsStore)
	if len(names) == 0 {
		return
	}
	ui.Warning("Installed here but not in config.yaml, and still synced: %s", strings.Join(names, ", "))
	ui.Next("skillshare uninstall "+strings.Join(names, " ")+" -p", "if your team moved or removed them")
}
