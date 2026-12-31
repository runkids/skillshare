package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/ui"
)

// frozenInstallContext is the project context for `install --frozen`: it
// reconciles like any install but leaves config.yaml and the lockfile as
// committed.
type frozenInstallContext struct {
	*projectInstallContext
}

func (f *frozenInstallContext) Reconcile() error {
	rt := f.runtime
	reloadProjectSkillsStore(rt)
	return config.ReconcileProjectSkillsFrozen(rt.root, rt.config, rt.skillsStore, rt.sourcePath)
}

// installFromProjectConfigFrozen installs the config's remote skills at their
// locked commits and fails, without writing the lockfile, when any of them
// does not match the lock.
func installFromProjectConfigFrozen(runtime *projectRuntime, opts install.InstallOptions) (installLogSummary, error) {
	start := time.Now()
	summary := installLogSummary{Mode: "project", Source: "project-config", FrozenMode: true}
	ctx := &frozenInstallContext{&projectInstallContext{runtime: runtime}}

	lock, err := install.LoadLock(projectdir.Resolve(runtime.root))
	if err != nil {
		return summary, err
	}
	opts.Lock = lock
	parseOpts := install.ParseOptions{
		GitLabHosts: ctx.GitLabHosts(), AzureHosts: ctx.AzureHosts(),
		CNBHosts: ctx.CNBHosts(), GiteaHosts: ctx.GiteaHosts(),
	}

	var checks []install.FrozenCheck
	pins := map[string]install.LockEntry{}
	tracked := map[string]bool{}
	for _, skill := range ctx.ConfigSkills() {
		if _, bare := skill.EffectiveParts(); bare == "" {
			continue
		}
		name := skill.FullName()
		if src, perr := install.ParseSourceWithOptions(skill.Source, parseOpts); perr == nil && src.Type == install.SourceTypeLocalPath {
			checks = append(checks, install.FrozenCheck{Name: name, Status: install.FrozenLocal})
			continue
		}
		pin, status := lock.Frozen(name, skill.Source)
		pins[name], tracked[name] = pin, skill.Tracked
		checks = append(checks, install.FrozenCheck{Name: name, Status: status, Commit: pin.Commit})
	}
	agents, agentsStore, err := openProjectAgents(runtime.root, runtime.config, true)
	if err != nil {
		return summary, fmt.Errorf("failed to read the project's agents: %w", err)
	}
	declared, agentChecks, agentFailures, err := frozenAgents(agents, agentsStore, parseOpts)
	if err != nil {
		return summary, err
	}
	skills := len(checks)
	checks = append(checks, agentChecks...)
	undeclared := func() []string {
		if len(agents.Restored) > 0 {
			ui.Warning("config.yaml lists no agents, but this project has: %s", strings.Join(agents.Restored, ", "))
			ui.Note("Run 'skillshare install -p' and commit config.yaml to list them again.")
		}
		return append(warnUndeclaredSkills(runtime), warnUndeclaredAgents(agents, &summary)...)
	}
	agentReasons := map[string]string{}
	for _, f := range agentFailures {
		agentReasons[f.Name] = f.Err.Error()
	}
	if n := len(missingProjectSkills(runtime)); n > 0 {
		return summary, fmt.Errorf("config.yaml has no skills list, but .metadata.json names %d remote skill(s): run skillshare install -p to write the list, then commit it", n)
	}
	if len(checks) == 0 {
		if agents.Any() {
			ui.Done(ui.MarkOK, "Nothing to verify: the project's agent files are here, and Git has their version", 0)
		} else {
			ui.Done(ui.MarkNone, "No remote skills defined in .skillshare/config.yaml", 0)
		}
		ui.Next(undeclared()...)
		return summary, nil
	}

	// A lock that cannot be relied on fails before anything is installed.
	if frozenFailed(checks) > 0 {
		summary.Frozen, summary.FailedSkills = checks, frozenFailedNames(checks, false)
		return summary, renderFrozen(checks, start, nil, map[string]map[string]string{install.MetadataKindAgent: agentReasons}, nil)
	}

	missing := map[frozenKey]bool{}
	for _, s := range install.MissingFromConfig(ctx) {
		missing[frozenKey{"", s.FullName()}] = true
	}
	for _, d := range declared {
		if !d.Present {
			missing[frozenKey{install.MetadataKindAgent, d.Name}] = true
		}
	}
	opts.Quiet = true // the rows below report each skill and agent
	opts.KeepUnrecorded = true
	spinner := ui.StartSpinner(fmt.Sprintf("Installing %s from config...", frozenCount(checks, nil)))
	result, err := install.InstallFromConfig(ctx, opts)
	spinner.Stop()
	summary.InstalledSkills = result.InstalledSkills
	summary.SkippedSkills = result.SkippedSkills
	summary.FailedSkills = result.FailedSkills
	summary.SkillCount = len(result.InstalledSkills)
	if err != nil {
		return summary, err
	}
	store := install.LoadMetadataOrNew(runtime.sourcePath)
	reasons := map[string]string{}
	for _, f := range result.Failures {
		reasons[f.Name], _ = installFailureReason(f.Err)
	}
	for i, c := range checks[:skills] {
		if _, bad := reasons[c.Name]; bad {
			checks[i].Status = install.FrozenInstallFailed
			continue
		}
		if c.Status == install.FrozenLocal {
			continue
		}
		dest := filepath.Join(runtime.sourcePath, filepath.FromSlash(c.Name))
		entry := store.GetExact(c.Name)
		checks[i].Status = install.VerifyFrozen(pins[c.Name], dest, entry, opts.SourceFollow)
		// install -p refuses such a folder, so do not suggest it.
		if checks[i].Status == install.FrozenCommitDiffers && install.IsUnrecordedFolder(dest, entry, tracked[c.Name]) {
			checks[i].Status = install.FrozenInstallFailed
			reasons[c.Name] = install.ErrUnrecordedFolder.Error()
			continue
		}
		// A git checkout is not covered by file hashes.
		if checks[i].Status == install.FrozenMatch && install.IsGitRepo(dest) {
			if dirty, err := git.IsDirty(dest); err != nil || dirty {
				checks[i].Status = install.FrozenTreeDiffers
			}
		}
	}
	if len(declared) > 0 {
		opts.ParseOptions, opts.Lock = parseOpts, nil
		spinner = ui.StartSpinner("Installing agents from config...")
		agentReasons = installFrozenAgents(runtime.agentsSourcePath, declared, checks, opts, &summary)
		spinner.Stop()
	}
	summary.Frozen, summary.FailedSkills = checks, frozenFailedNames(checks, false)
	return summary, renderFrozen(checks, start, missing, map[string]map[string]string{"": reasons, install.MetadataKindAgent: agentReasons}, undeclared)
}

func frozenFailedNames(checks []install.FrozenCheck, lockOnly bool) []string {
	names := []string{}
	for _, c := range checks {
		if lockOnly && c.Status == install.FrozenInstallFailed && c.Commit == "" {
			continue
		}
		if c.Status != install.FrozenMatch && c.Status != install.FrozenLocal {
			names = append(names, c.Name)
		}
	}
	return names
}

func frozenFailed(checks []install.FrozenCheck) int { return len(frozenFailedNames(checks, false)) }

// frozenKey names a skill or an agent: the two may share a name.
type frozenKey struct{ kind, name string }

// frozenCount words how many checks keep accepts, by kind, such as
// "2 skills, 1 agent".
func frozenCount(checks []install.FrozenCheck, keep func(install.FrozenCheck) bool) string {
	skills, agents := 0, 0
	for _, c := range checks {
		switch {
		case keep != nil && !keep(c):
		case c.Kind == install.MetadataKindAgent:
			agents++
		default:
			skills++
		}
	}
	switch {
	case agents == 0:
		return plural(skills, "skill")
	case skills == 0:
		return plural(agents, "agent")
	}
	return plural(skills, "skill") + ", " + plural(agents, "agent")
}

// frozenLockPaths names the lockfiles that checks come from.
func frozenLockPaths(checks []install.FrozenCheck) string {
	var paths []string
	for _, c := range checks {
		if p := frozenLockPath(c); !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	return strings.Join(paths, " and ")
}

func frozenLockPath(c install.FrozenCheck) string {
	if c.Kind == install.MetadataKindAgent {
		return ".skillshare/" + install.AgentLockFileName
	}
	return ".skillshare/" + install.LockFileName
}

// renderFrozen prints one row per skill and agent and the closing line, and
// returns the error that makes the exit code non-zero when any of them failed.
// installed names what this run installed; reasons says, by kind and name, why
// an install failed.
func renderFrozen(checks []install.FrozenCheck, start time.Time, installed map[frozenKey]bool, reasons map[string]map[string]string, undeclared func() []string) error {
	labels := make([]string, len(checks))
	for i, c := range checks {
		labels[i] = c.Name
		if c.Kind == install.MetadataKindAgent {
			labels[i] += " (agent)"
		}
	}
	width := ui.RowWidth(labels...)
	fmt.Println()
	var localFailures []string
	var notLocked, repin, behind, treeDiffers string
	for i, c := range checks {
		label, reason := labels[i], reasons[c.Kind][c.Name]
		agent := c.Kind == install.MetadataKindAgent
		newPin := "update -p " + c.Name
		if agent {
			newPin = "install -p"
		}
		short := c.Commit
		if len(short) > 7 {
			short = short[:7]
		}
		switch c.Status {
		case install.FrozenMatch:
			if installed[frozenKey{c.Kind, c.Name}] {
				ui.Row(ui.MarkOK, label, "installed at locked commit · "+short, width)
			} else {
				ui.Row(ui.MarkOK, label, "matches lock · "+short, width)
			}
		case install.FrozenLocal:
			ui.Row(ui.MarkNone, label, "local source, not locked", width)
		case install.FrozenInstallFailed:
			// Only remote installs that passed pin validation have a commit.
			if c.Commit == "" {
				localFailures = append(localFailures, c.Name+": "+reason)
				text := "could not install local source"
				if agent {
					text = "could not install"
				}
				ui.Row(ui.MarkFail, label, text, width)
			} else {
				ui.Row(ui.MarkFail, label, "could not install at the locked commit", width)
			}
			ui.Note(reason)
		case install.FrozenNotLocked:
			notLocked = c.Name
			ui.Row(ui.MarkFail, label, "not in "+frozenLockPath(c), width)
		case install.FrozenSourceDiffers:
			repin = newPin
			ui.Row(ui.MarkFail, label, "source differs from the lock", width)
			ui.Note("the config and the lock name different sources")
		case install.FrozenNoCommit:
			repin = newPin
			ui.Row(ui.MarkFail, label, "lock has no full commit to verify", width)
		case install.FrozenCommitDiffers:
			behind = c.Name
			ui.Row(ui.MarkFail, label, "not at the locked commit · "+short, width)
		case install.FrozenTreeDiffers:
			treeDiffers = "check -p " + c.Name + " --diff"
			if agent {
				treeDiffers = "check agents --group " + shellArg(c.Name) + " -p"
			}
			ui.Row(ui.MarkFail, label, "files differ from the locked tree", width)
		}
	}

	failed := frozenFailed(checks)
	isLocked := func(c install.FrozenCheck) bool { return c.Status != install.FrozenLocal }
	took := time.Since(start)
	if failed == 0 {
		ui.Done(ui.MarkOK, "Lock verified · "+frozenCount(checks, isLocked), took)
		ui.Note(frozenLockPaths(checks) + " unchanged")
		var next []string
		if slices.ContainsFunc(checks, func(c install.FrozenCheck) bool { return c.Kind == "" }) {
			next = append(next, "skillshare sync", "link them into your targets")
		}
		if slices.ContainsFunc(checks, func(c install.FrozenCheck) bool { return c.Kind != "" }) {
			next = append(next, "skillshare sync agents", "link the agents into your targets")
		}
		ui.Next(append(next, undeclared()...)...)
		return nil
	}
	var msg string
	if len(localFailures) > 0 {
		msg = "Local install failed: " + strings.Join(localFailures, "; ")
		ui.Done(ui.MarkFail, msg, took)
		failed -= len(localFailures)
		if failed == 0 {
			return fmt.Errorf("frozen install failed: %s", msg)
		}
		msg += "; "
	}
	locked := slices.DeleteFunc(slices.Clone(checks), func(c install.FrozenCheck) bool {
		return !isLocked(c) || c.Status == install.FrozenInstallFailed && c.Commit == ""
	})
	counted := frozenCount(locked, nil)
	if strings.Contains(counted, ",") { // skills and agents
		counted = fmt.Sprintf("%d (%s)", len(locked), counted)
	}
	ui.Done(ui.MarkFail, fmt.Sprintf("Lock mismatch · %d of %s", failed, counted), took)
	ui.Note(frozenLockPaths(checks) + " unchanged")
	var next []string
	switch {
	case notLocked != "" && behind != "":
		next = append(next, "skillshare install -p", "pin what is new and move copies to the locked commit")
	case notLocked != "":
		next = append(next, "skillshare install -p", "pin what is new in the lock, then commit it")
	case behind != "":
		next = append(next, "skillshare install -p", "move the copies to the locked commit")
	}
	if repin != "" {
		next = append(next, "skillshare "+repin, "move its pin, then commit the lock")
	}
	if treeDiffers != "" {
		next = append(next, "skillshare "+treeDiffers, "see the local changes")
	}
	ui.Next(next...)
	msg += fmt.Sprintf("%d of %s differ from %s", failed, counted, frozenLockPaths(checks))
	return fmt.Errorf("frozen install failed: %s", msg)
}
