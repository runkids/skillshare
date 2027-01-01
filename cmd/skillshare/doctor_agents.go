package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// checkAgentTargetInline validates the agent target for a single target,
// printing as an indented sub-item under the target name in doctor output.
// It applies the target's include/exclude filters to compute the expected count.
func checkAgentTargetInline(name, extensionsDir string, target config.TargetConfig, builtinAgents map[string]config.TargetConfig, agentsSource string, allAgents []resource.DiscoveredResource, result *doctorResult, row func(mark, kind, text string)) {
	agentPath := resolveAgentTargetPath(target, builtinAgents, name)
	if agentPath == "" {
		return
	}

	ac := target.AgentsConfig()
	mode, _ := agentStatusLabel(ac)

	// Apply per-target include/exclude filters to get expected agent count
	filtered, filterErr := sync.FilterAgents(allAgents, ac.Include, ac.Exclude)
	if filterErr != nil {
		row(ui.MarkFail, "agents", "invalid filter: "+filterErr.Error()+ui.DimText(" · "+mode))
		result.addError()
		result.addCheck("agent_target_"+name, checkError,
			fmt.Sprintf("Agent target %s: invalid filter: %v", name, filterErr), nil)
		return
	}
	if err := config.FilterExcludesAllError(ac.Include, ac.Exclude); err != nil {
		row(ui.MarkFail, "agents", "invalid include/exclude config: "+err.Error())
		result.addError()
		result.addCheck("agent_target_"+name, checkError,
			fmt.Sprintf("Agent target %s: invalid include/exclude config: %v", name, err), nil)
		return
	}
	// Symlink mode links the whole folder, so its filters select nothing.
	if mode != "symlink" {
		addFilterWarnings(result, row, "agents", name, sync.AgentFilterWarnings(allAgents, ac.Include, ac.Exclude))
	}
	expected, warnings := sync.SelectTargetAgents(filtered, name, ac)
	if warning := sync.AgentFolderWarning(agentsSource, name, ac); warning != "" {
		warnings = append(warnings, warning)
	}
	addFilterWarnings(result, row, "agents", name, warnings)
	agentCount := len(expected)

	// Build details for JSON output
	var details []string
	details = append(details, fmt.Sprintf("path: %s", agentPath))
	details = append(details, fmt.Sprintf("mode: %s", mode))
	if len(ac.Include) > 0 {
		details = append(details, fmt.Sprintf("include: %s", strings.Join(ac.Include, ", ")))
	}
	if len(ac.Exclude) > 0 {
		details = append(details, fmt.Sprintf("exclude: %s", strings.Join(ac.Exclude, ", ")))
	}

	if ac.Extension != "" {
		if _, err := resolveExtension(ac.Extension, extensionsDir); err != nil {
			row(ui.MarkFail, "agents", err.Error()+ui.DimText(" · "+mode))
			result.addError()
			result.addCheck("agent_target_"+name, checkError, fmt.Sprintf("Agent target %s: %v", name, err), details)
			return
		}
	}
	if conflicts := sync.AgentTargetCollisions(expected, ac, extensionsDir); len(conflicts) > 0 {
		row(ui.MarkFail, "agents", conflicts[0].Error())
		result.addError()
		result.addCheck("agent_target_"+name, checkError,
			fmt.Sprintf("Agent target %s: %s", name, conflicts[0]), details)
		return
	}

	info, err := os.Stat(agentPath)
	if err != nil {
		if broken := brokenLinkBlockingSync(agentPath, mode == "symlink"); broken != nil {
			err = broken
		} else if os.IsNotExist(err) {
			row(ui.MarkNone, "agents", ui.DimText("not created · "+mode))
			result.addCheck("agent_target_"+name, checkPass,
				fmt.Sprintf("Agent target %s: not created yet", name), details)
			return
		}
		row(ui.MarkFail, "agents", "error: "+err.Error()+ui.DimText(" · "+mode))
		result.addError()
		result.addCheck("agent_target_"+name, checkError,
			fmt.Sprintf("Agent target %s: %v", name, err), details)
		return
	}

	if !info.IsDir() {
		row(ui.MarkFail, "agents", "not a directory"+ui.DimText(" · "+mode))
		result.addError()
		result.addCheck("agent_target_"+name, checkError,
			fmt.Sprintf("Agent target %s: path is not a directory", name), details)
		return
	}

	preserved := 0
	linked := countLinkedAgents(ac, agentPath, agentsSource, extensionsDir, expected, &preserved)
	// An extension's outputs are converted copies; a leftover link still counts as broken.
	var empty *sync.EmptySources
	if mode == "merge" { // the only mode that prunes links
		empty = sync.NewEmptyAgentSources(agentPath, agentsSource)
	}
	_, broken := countAgentLinksAndBroken(agentPath, agentsSource, expected, empty)
	countLabel := agentCountLabel(linked, agentCount, preserved)
	if broken > 0 {
		msg := fmt.Sprintf("[%s] %s, %d broken", mode, countLabel, broken)
		row(ui.MarkWarn, "agents", fmt.Sprintf("%d broken", broken)+ui.DimText(" · "+mode+" · "+countLabel))
		result.addWarning()
		result.addCheck("agent_target_"+name, checkWarning,
			fmt.Sprintf("Agent target %s: %s", name, msg), details)
		return
	}

	drift := linked != agentCount && agentCount > 0
	if warnings := empty.Warnings(); len(warnings) > 0 {
		if drift {
			warnings = append([]string{fmt.Sprintf("drift (%d/%d agents linked)", linked, agentCount)}, warnings...)
			suggestAgentSync(result, agentCount-linked, computeAgentDiff(name, agentPath, agentsSource, extensionsDir, ac, allAgents))
		}
		row(ui.MarkWarn, "agents", strings.Join(warnings, "; "))
		result.addWarning()
		result.addCheck("agent_target_"+name, checkWarning,
			fmt.Sprintf("Agent target %s: %s", name, strings.Join(warnings, "; ")), details)
		return
	}

	if drift {
		row(ui.MarkWarn, "agents", "drift"+ui.DimText(" · "+mode+" · "+countLabel))
		suggestAgentSync(result, agentCount-linked, computeAgentDiff(name, agentPath, agentsSource, extensionsDir, ac, allAgents))
		result.addWarning()
		result.addCheck("agent_target_"+name, checkWarning,
			fmt.Sprintf("Agent target %s: drift (%d/%d agents linked)", name, linked, agentCount), details)
		return
	}

	row(ui.MarkOK, "agents", "synced"+ui.DimText(" · "+mode+" · "+countLabel))
	result.addCheck("agent_target_"+name, checkPass,
		fmt.Sprintf("Agent target %s: %d agents synced", name, linked), details)
}

// suggestAgentSync suggests what helps with a target that misses some agents: a
// plain sync adds nothing where it keeps files or links of the user's own.
func suggestAgentSync(result *doctorResult, missing int, diff targetDiffResult) {
	kept := 0
	for _, item := range diff.items {
		if item.reason != sync.LocalAgentReason && item.reason != sync.ForeignAgentLinkReason && item.reason != sync.FolderBlocksReason {
			continue
		}
		kept++
		if item.name == "(entire directory)" {
			kept = missing
		}
	}
	if missing > kept {
		result.suggest("skillshare sync agents", "sync the missing agents")
	}
	if kept > 0 {
		result.suggest("skillshare diff agents", "see your own agent files, links and folders that sync keeps")
	}
}

// countAgentLinksAndBroken counts .md symlinks and broken symlinks in a directory.
func countAgentLinksAndBroken(dir, sourceDir string, expected []resource.DiscoveredResource, empty *sync.EmptySources) (linked, broken int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0
	}
	// Only links for expected agents count as linked; a leftover link for an
	// agent the target no longer syncs, or one that is the user's own, must not
	// stand in for a missing one.
	want := make(map[string]resource.DiscoveredResource, len(expected))
	for _, a := range expected {
		want[a.FlatName] = a
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		if !utils.IsLinkMode(filepath.Join(dir, e.Name()), e.Type()) {
			continue
		}
		// It's a symlink — check if target exists (os.Stat follows symlinks)
		if _, statErr := os.Stat(filepath.Join(dir, e.Name())); statErr != nil {
			if !empty.Keeps(e.Name()) {
				broken++
			}
		} else if agent, ok := want[e.Name()]; ok && !sync.KeepsAgentLink(filepath.Join(dir, e.Name()), sourceDir, agent) {
			linked++
		}
	}
	return linked, broken
}

// addFilterWarnings prints each filter warning under the target and records
// them as one warning check, named by kind and target, for doctor --json. They
// count as one warning, as the JSON summary counts that check.
func addFilterWarnings(result *doctorResult, row func(mark, kind, text string), kind, name string, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	for _, w := range warnings {
		row(ui.MarkWarn, kind, w)
	}
	result.addWarning()
	result.addCheck(kind+"_filter_"+name, checkWarning,
		fmt.Sprintf("Target %s: %s", name, strings.Join(warnings, "; ")), warnings)
}
