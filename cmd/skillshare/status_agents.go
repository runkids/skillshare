package main

import (
	"fmt"
	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

// statusJSONAgents is the agent section of status --json output.
type statusJSONAgents struct {
	Source  string                  `json:"source"`
	Exists  bool                    `json:"exists"`
	Count   int                     `json:"count"`
	Targets []statusJSONAgentTarget `json:"targets,omitempty"`
}

type statusJSONAgentTarget struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Expected int    `json:"expected"`
	Linked   int    `json:"linked"`
	Drift    bool   `json:"drift"`
	// FilterWarnings are the include/exclude problems sync agents reports
	// for the target.
	FilterWarnings []string `json:"filter_warnings,omitempty"`
	// ExtensionError is why the agents extension cannot be loaded; sync fails
	// for the target until it can.
	ExtensionError string `json:"extension_error,omitempty"`
}

// buildAgentStatusJSON builds the agents section for status --json output.
func buildAgentStatusJSON(cfg *config.Config) *statusJSONAgents {
	agentsSource := cfg.EffectiveAgentsSource()
	exists := dirExists(agentsSource)

	result := &statusJSONAgents{
		Source: agentsSource,
		Exists: exists,
	}

	if !exists {
		return result
	}

	agents, discoverErr := resource.AgentKind{}.Discover(agentsSource)
	result.Count = len(agents)

	builtinAgents := config.DefaultAgentTargets()
	for name := range cfg.Targets {
		target := cfg.Targets[name]
		agentPath := resolveAgentTargetPath(target, builtinAgents, name)
		if agentPath == "" {
			continue
		}

		ac := target.AgentsConfig()
		expected, err := expectedAgentsForTarget(ac, name, agents)
		if err != nil {
			expected = resource.ActiveAgents(agents) // invalid include/exclude: keep .agentignore at least
		}
		linked := countLinkedAgents(ac, agentPath, agentsSource, globalExtensionsDir(), expected)
		result.Targets = append(result.Targets, statusJSONAgentTarget{
			Name:     name,
			Path:     agentPath,
			Expected: len(expected),
			Linked:   linked,
			Drift:    linked != len(expected) && len(expected) > 0,

			FilterWarnings: agentFilterWarnings(ac, agents, discoverErr == nil),
			ExtensionError: agentExtensionError(ac, globalExtensionsDir()),
		})
	}

	return result
}

// expectedAgentsForTarget applies the filters sync agents applies before
// writing to a target: .agentignore (ActiveAgents), the target's
// include/exclude, and the agents' frontmatter targets. status counts and
// expects only these, so a target that leaves some agents out is not drift.
func expectedAgentsForTarget(ac config.ResourceTargetConfig, targetName string, agents []resource.DiscoveredResource) ([]resource.DiscoveredResource, error) {
	filtered, err := sync.FilterAgents(resource.ActiveAgents(agents), ac.Include, ac.Exclude)
	if err != nil {
		return nil, fmt.Errorf("target %s has invalid agent include/exclude config: %w", targetName, err)
	}
	expected, _ := sync.SelectTargetAgents(filtered, targetName, ac)
	return expected, nil
}

// agentExtensionError is why a target's agents extension cannot be loaded, or "".
func agentExtensionError(ac config.ResourceTargetConfig, extensionsDir string) string {
	if ac.Extension == "" {
		return ""
	}
	if _, err := resolveExtension(ac.Extension, extensionsDir); err != nil {
		return err.Error()
	}
	return ""
}

// countLinkedAgents counts healthy .md symlinks in the target agent directory,
// plus up-to-date copies made where file links are unavailable. With an
// extension, it counts the tracked converted outputs instead, and in symlink
// mode the link of the whole folder counts for every agent.
func countLinkedAgents(ac config.ResourceTargetConfig, targetDir, sourceDir, extensionsDir string, agents []resource.DiscoveredResource, preserved ...*int) int {
	if ac.Extension != "" {
		spec, _ := resolveExtension(ac.Extension, extensionsDir)
		return sync.SyncedExtensionOutputs(targetDir, spec, agents)
	}
	if sync.EffectiveMode(ac.Mode) == "symlink" {
		if sync.AgentsFolderLinked(targetDir, sourceDir) {
			return len(agents)
		}
		return 0 // the next sync links the whole folder
	}
	linked, _ := countAgentLinksAndBroken(targetDir, sourceDir, agents, nil)
	return linked + sync.SyncedAgentCopies(targetDir, agents, preserved...)
}

// agentStatusLabel returns the effective agent mode and the sub-item status
// shown for a target in sync.
func agentStatusLabel(ac config.ResourceTargetConfig) (mode, status string) {
	mode = sync.EffectiveMode(ac.Mode)
	if ac.Extension == "" {
		mode = sync.EffectiveAgentMode(ac.Mode)
	}
	switch mode {
	case "copy":
		return mode, "copied"
	case "symlink":
		return mode, "linked"
	}
	return mode, "merged"
}

// agentCountLabel distinguishes healthy local copies from managed links.
func agentCountLabel(current, expected, preserved int) string {
	label := fmt.Sprintf("%d/%d linked", current-preserved, expected)
	if preserved > 0 {
		label += fmt.Sprintf(", %d local preserved", preserved)
	}
	return label
}
