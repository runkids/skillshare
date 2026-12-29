package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// openProjectAgents starts following what a command does to the project's
// agents. store is the agents' records.
func openProjectAgents(root string, cfg *config.ProjectConfig, readOnly bool) (*config.ProjectAgents, *install.MetadataStore, error) {
	agents, store, err := config.OpenProjectAgents(root, cfg, parseOptsFromProjectConfig(cfg), readOnly)
	if err == nil && !readOnly {
		if note := agents.MovedNote(); note != "" {
			fmt.Fprintln(os.Stderr, note) // it may be all that a cancelled command wrote
		}
	}
	return agents, store, err
}

// reconcileProjectAgents writes the outcome to config.yaml and agents.lock.json
// and names the agents it put back into the config.
func reconcileProjectAgents(agents *config.ProjectAgents, jsonOutput bool, named ...string) error {
	if err := agents.Reconcile(named...); err != nil {
		return err
	}
	noteRestoredAgents(agents, jsonOutput)
	return nil
}

// noteRestoredAgents names the agents put back into config.yaml, on stderr for
// jsonOutput.
func noteRestoredAgents(agents *config.ProjectAgents, jsonOutput bool) {
	note := agents.RestoredNote()
	switch {
	case note == "":
	case jsonOutput:
		fmt.Fprintln(os.Stderr, note)
	default:
		ui.Note(note)
	}
}

// agentPaths lists the agents and the tracked agent repo of an install below the
// agents folder, those that were there already included.
func (s installLogSummary) agentPaths() (paths []string) {
	into := filepath.ToSlash(s.Into)
	if s.TrackedAgents && s.TrackedRepo != "" {
		return []string{path.Join(into, s.TrackedRepo)}
	}
	if s.WithAgents {
		for _, name := range slices.Concat(s.InstalledSkills, s.SkippedSkills) {
			if !slices.Contains(s.SkillsOnly, name) {
				paths = append(paths, path.Join(into, name))
			}
		}
	}
	return paths
}

// recordProjectAgents records what an install from a source did to the
// project's agents, and returns the warnings about sharing them.
func recordProjectAgents(runtime *projectRuntime, agents *config.ProjectAgents, source *install.Source, summary installLogSummary) ([]string, error) {
	named := summary.agentPaths()
	if summary.TrackedAgents && len(named) > 0 {
		existed := slices.Contains(summary.SkippedSkills, summary.TrackedRepo)
		if err := install.RecordTrackedAgentRepo(runtime.agentsSourcePath, named[0], source, existed); err != nil {
			return nil, err
		}
	}
	if err := reconcileProjectAgents(agents, false, named...); err != nil {
		return nil, err
	}
	warnings := agents.SharingWarnings(named)
	for _, warning := range warnings {
		ui.Warning("%s", warning)
	}
	return warnings, nil
}

// restoreProjectAgents installs the agents config.yaml declares and this
// machine does not have. skills is how many skills the command handled before.
func restoreProjectAgents(runtime *projectRuntime, agents *config.ProjectAgents, store *install.MetadataStore, skills int, opts install.InstallOptions, summary *installLogSummary) error {
	declared, failures, err := agents.Declarations(store)
	if err != nil {
		return err
	}
	waiting := slices.ContainsFunc(declared, func(a install.AgentDeclaration) bool {
		return !a.Present || a.Commit != "" && (opts.Update || opts.Force)
	})
	if len(failures) > 0 || waiting || skills == 0 && len(declared) > 0 {
		opts.ParseOptions = parseOptsFromProjectConfig(runtime.config)
		err = restoreAgents(runtime.agentsSourcePath, " -p", skills, declared, failures, opts, summary)
	}
	if opts.DryRun {
		if len(agents.Restored) > 0 {
			ui.Note("Would add to agents: in config.yaml: " + strings.Join(agents.Restored, ", "))
		}
		return err
	}
	return errors.Join(err, reconcileProjectAgents(agents, false))
}

// frozenAgents lists what --frozen checks: the tracked agent repos, and the
// single agents that are missing. The file of one that is there is committed,
// so the project's own Git history says which version it is.
func frozenAgents(agents *config.ProjectAgents, store *install.MetadataStore, parseOpts install.ParseOptions) (declared []install.AgentDeclaration, checks []install.FrozenCheck, failures []install.SkillFailure, err error) {
	all, failures, err := agents.Declarations(store)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, f := range failures {
		checks = append(checks, install.FrozenCheck{Name: f.Name, Kind: install.MetadataKindAgent, Status: install.FrozenInstallFailed})
	}
	for _, d := range all {
		if d.Present && !d.Entry.Tracked {
			continue
		}
		declared = append(declared, d)
		check := install.FrozenCheck{Name: d.Name, Kind: install.MetadataKindAgent, Status: install.FrozenLocal}
		if src, err := install.ParseSourceWithOptions(d.Entry.Source, parseOpts); err != nil || src.Type != install.SourceTypeLocalPath {
			var pin install.AgentPin
			pin, check.Status = agents.Frozen(d)
			check.Commit = pin.Commit
		}
		checks = append(checks, check)
	}
	return declared, checks, failures, nil
}

// installFrozenAgents installs the missing agents of declared at their locked
// commits and returns what each looks like afterwards, and why any failed.
func installFrozenAgents(agentsDir string, declared []install.AgentDeclaration, checks []install.FrozenCheck, opts install.InstallOptions, summary *installLogSummary) (reasons map[string]string) {
	opts.Quiet, opts.Update = true, false
	result := install.RestoreAgents(agentsDir, declared, opts)
	summary.agentsFollow()
	summary.InstalledSkills = append(summary.InstalledSkills, result.Installed()...)
	summary.SkippedSkills = append(summary.SkippedSkills, result.Skipped...)
	summary.Warnings = append(summary.Warnings, result.Warnings...)
	reasons = map[string]string{}
	for _, f := range result.Failures {
		reasons[f.Name], _ = installFailureReason(f.Err)
	}
	for name, at := range result.Moved {
		reasons[name] = at + " has the same name"
	}
	for i, c := range checks {
		dest := filepath.Join(agentsDir, filepath.FromSlash(c.Name))
		switch {
		case c.Kind != install.MetadataKindAgent:
		case reasons[c.Name] != "":
			checks[i].Status = install.FrozenInstallFailed
		case c.Status != install.FrozenMatch || !install.IsGitRepo(dest):
		case install.InstalledCommit(dest, nil) != c.Commit:
			checks[i].Status = install.FrozenCommitDiffers
		default:
			if dirty, err := git.IsDirty(dest); err != nil || dirty {
				checks[i].Status = install.FrozenTreeDiffers
			}
		}
	}
	return reasons
}

// warnUndeclaredAgents names the agents and tracked agent repos that config.yaml
// does not list, and returns next steps for ui.Next.
func warnUndeclaredAgents(agents *config.ProjectAgents, summary *installLogSummary) []string {
	lost, err := agents.LostRepos()
	if err != nil {
		ui.Warning("Could not look for undeclared agent repos: %v", err)
	}
	if len(lost) > 0 {
		warning := lostAgentReposText(lost)
		ui.Warning("%s", warning)
		summary.Warnings = append(summary.Warnings, warning)
		ui.Note("A teammate who has it can install it again from its source and commit config.yaml.")
		for _, name := range lost {
			if group := path.Dir(name); group != "." {
				ui.Note("Install " + path.Base(name) + " with --into " + shellArg(group) + ".")
			}
		}
		ui.Note("If nobody needs it: skillshare uninstall agents " + shellArgs(lost) + " -p")
	}
	left, err := agents.LeftOver()
	if err != nil {
		ui.Warning("Could not look for undeclared agents: %v", err)
	}
	if len(left) == 0 {
		return nil
	}
	ui.Warning("Installed here but not in config.yaml: %s", strings.Join(left, ", "))
	ui.Note("To keep one in the project, install it again from its source.")
	return []string{"skillshare uninstall agents " + shellArgs(left) + " -p", "if your team moved or removed them"}
}

func lostAgentReposText(lost []string) string {
	return "Not installed: " + strings.Join(lost, ", ") + ". agents/.gitignore names it, but config.yaml does not say where it comes from."
}

func shellArgs(names []string) string {
	args := make([]string, len(names))
	for i, name := range names {
		args[i] = shellArg(name)
	}
	return strings.Join(args, " ")
}
