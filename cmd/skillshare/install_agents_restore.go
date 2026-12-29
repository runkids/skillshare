package main

import (
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/ui"
)

// recordGlobalAgentRepos records the tracked agent repo an install added or
// found, and the ones an older release left without a record.
func recordGlobalAgentRepos(agentsDir string, source *install.Source, summary installLogSummary) error {
	if summary.TrackedAgents && summary.TrackedRepo != "" {
		rel := path.Join(filepath.ToSlash(summary.Into), summary.TrackedRepo)
		existed := slices.Contains(summary.SkippedSkills, summary.TrackedRepo)
		if err := install.RecordTrackedAgentRepo(agentsDir, rel, source, existed); err != nil {
			return err
		}
	}
	return install.AdoptTrackedAgentRepos(agentsDir)
}

// recordedGlobalAgents lists the agents `install -g` keeps installed.
func recordedGlobalAgents(cfg *config.Config, dryRun bool) ([]install.AgentDeclaration, error) {
	agentsDir := cfg.EffectiveAgentsSource()
	if !dryRun {
		// First, so that the record of a repo moved by hand follows it.
		if err := install.AdoptTrackedAgentRepos(agentsDir); err != nil {
			return nil, err
		}
	}
	return install.RecordedAgents(agentsDir)
}

// restoreGlobalAgents installs the recorded agents that are missing and prints
// each of them: a file deleted by hand comes back too, as it does for skills.
// It fails when no recorded agent is in place afterwards. skills is how many
// recorded skills the command handled before.
func restoreGlobalAgents(cfg *config.Config, skills int, agents []install.AgentDeclaration, opts install.InstallOptions, summary *installLogSummary) error {
	start := time.Now()
	opts.ParseOptions = parseOptsFromConfig(cfg)
	opts.Quiet = true
	spinner := ui.StartTreeSpinner("Installing recorded agents...", false)
	result := install.RestoreAgents(cfg.EffectiveAgentsSource(), agents, opts)
	spinner.Stop()

	summary.SkillsOnly, summary.WithAgents = slices.Concat(summary.InstalledSkills, summary.SkippedSkills), true
	installed := result.Installed()
	for _, name := range slices.Sorted(maps.Keys(result.Moved)) {
		ui.StepSkip(name, "not installed: "+result.Moved[name]+" has the same name")
		result.Skipped = append(result.Skipped, name)
	}
	summary.SkippedSkills = append(summary.SkippedSkills, result.Skipped...)
	for _, f := range result.Failures {
		summary.FailedSkills = append(summary.FailedSkills, f.Name)
	}
	summary.Warnings = append(summary.Warnings, result.Warnings...)

	if opts.DryRun {
		for _, name := range installed {
			ui.StepDone(name, "would install agent")
		}
		if skills == 0 { // else printed with the skills
			ui.DryRun()
		}
		return agentsMissingError(len(installed)+len(result.Skipped), result.Failures)
	}
	summary.InstalledSkills = append(summary.InstalledSkills, installed...)

	status := "success"
	if len(result.Failures) > 0 {
		status = "error"
	}
	ui.StepResult(status, agentRestoreSummary(result), time.Since(start))
	for _, name := range installed {
		ui.StepDone(name, "installed")
	}
	for _, f := range result.Failures {
		reason, _ := installFailureReason(f.Err)
		ui.StepFail(f.Name, reason)
	}
	for _, w := range result.Warnings {
		ui.Warning("%s", w)
	}
	if len(installed) > 0 {
		ui.Next("skillshare sync agents -g", "link them into your targets",
			"skillshare uninstall agents <name> -g", "remove one you no longer want")
	}
	return agentsMissingError(len(installed)+len(result.Skipped), result.Failures)
}

func agentRestoreSummary(r install.AgentRestoreResult) string {
	var parts []string
	if len(r.Repos) > 0 {
		parts = append(parts, fmt.Sprintf("%s (%s)", plural(len(r.Repos), "tracked repo"), plural(r.RepoAgents, "agent")))
	}
	if len(r.Agents) > 0 || len(r.Repos) == 0 {
		parts = append(parts, plural(len(r.Agents), "agent"))
	}
	text := "Installed " + strings.Join(parts, ", ")
	if n := len(r.Skipped); n > 0 {
		text += fmt.Sprintf(", %d skipped", n)
	}
	if n := len(r.Failures); n > 0 {
		text += fmt.Sprintf(", %d failed", n)
	}
	return text
}

// agentsMissingError is allSkillsFailedError for recorded agents.
func agentsMissingError(inPlace int, failures []install.SkillFailure) error {
	if inPlace > 0 {
		return nil
	}
	return agentsFailedError(failures)
}
