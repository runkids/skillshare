package server

import (
	"errors"
	"net/http"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	ssync "skillshare/internal/sync"
)

type syncMatrixEntry struct {
	Skill        string            `json:"skill"`
	Target       string            `json:"target"`
	Status       string            `json:"status"`
	Reason       string            `json:"reason"`
	ReasonCode   string            `json:"reasonCode,omitempty"`
	ReasonParams map[string]string `json:"reasonParams,omitempty"`
	Kind         string            `json:"kind,omitempty"`
}

func syncMatrixReason(status, reason string) (string, map[string]string) {
	if reason == "symlink mode — filters not applicable" {
		return "sync_matrix.symlink_filters_not_applicable", nil
	}
	switch status {
	case "skipped":
		return "sync_matrix.ambiguous_variant", nil
	case "synced":
		return "sync_matrix.synced", nil
	case "excluded":
		return "sync_matrix.excluded", map[string]string{"pattern": reason}
	case "not_included":
		return "sync_matrix.not_included", nil
	case "skill_target_mismatch":
		return "sync_matrix.skill_target_mismatch", nil
	default:
		return "", nil
	}
}

// newSkillSyncMatrixEntry is newSyncMatrixEntry for a skill row: a classification
// that carries its own ReasonCode (a target_naming skip) keeps it.
func newSkillSyncMatrixEntry(skill, target, status, reason, reasonCode string) syncMatrixEntry {
	entry := newSyncMatrixEntry(skill, target, status, reason, "")
	if reasonCode != "" {
		entry.ReasonCode = reasonCode
		entry.ReasonParams = nil
	}
	return entry
}

// agentFilterName is the name agent filter patterns match against, mirroring ssync.FilterAgents.
func agentFilterName(flatName string) string {
	return strings.TrimSuffix(flatName, ".md")
}

func newSyncMatrixEntry(skill, target, status, reason, kind string) syncMatrixEntry {
	reasonCode, reasonParams := syncMatrixReason(status, reason)
	return syncMatrixEntry{
		Skill:        skill,
		Target:       target,
		Status:       status,
		Reason:       reason,
		ReasonCode:   reasonCode,
		ReasonParams: reasonParams,
		Kind:         kind,
	}
}

func (s *Server) handleSyncMatrix(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	targets := s.cloneTargets()
	defaultMode := s.cfg.Mode
	s.mu.RUnlock()

	skills, err := ssync.DiscoverSourceSkills(source, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to discover skills: "+err.Error())
		return
	}

	var agents []resource.DiscoveredResource
	if agentsSource != "" {
		discovered, _ := resource.AgentKind{}.Discover(agentsSource)
		agents = resource.ActiveAgents(discovered)
	}
	var builtinAgents map[string]config.TargetConfig
	if s.IsProjectMode() {
		builtinAgents = config.ProjectAgentTargets()
	} else {
		builtinAgents = config.DefaultAgentTargets()
	}

	targetFilter := r.URL.Query().Get("target")

	var entries []syncMatrixEntry
	for name, target := range targets {
		if targetFilter != "" && name != targetFilter {
			continue
		}
		// Skills
		sc := target.SkillsConfig()
		if !sc.IsEnabled() {
			for _, skill := range skills {
				entries = append(entries, newSyncMatrixEntry(skill.FlatName, name, "na", "skills off for this target", ""))
			}
		} else if sc.Mode == "symlink" || (sc.Mode == "" && defaultMode == "symlink") {
			for _, skill := range skills {
				entries = append(entries, newSyncMatrixEntry(skill.FlatName, name, "na", "symlink mode — filters not applicable", ""))
			}
		} else {
			classified, err := ssync.ClassifySkillsForTarget(skills, name, sc)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			for _, skill := range skills {
				row := classified[skill.RelPath]
				entries = append(entries, newSkillSyncMatrixEntry(skill.FlatName, name, row.Status, row.Reason, row.ReasonCode))
			}
		}
		// Agents — resolve path from user config or builtin defaults
		ac := target.AgentsConfig()
		// The same lookup as the target list and sync, so a target named by an alias has its agents here too.
		agentPath := resolveAgentPath(target, builtinAgents, name, s.IsProjectMode())
		if agentPath == "" || len(agents) == 0 {
			continue
		}
		entries = appendAgentRows(entries, agents, agentsSource, name, ac)
	}

	writeJSON(w, map[string]any{"entries": entries})
}

func (s *Server) handleSyncMatrixPreview(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	targets := s.cloneTargets()
	defaultMode := s.cfg.Mode
	s.mu.RUnlock()

	var body struct {
		Target       string   `json:"target"`
		Include      []string `json:"include"`
		Exclude      []string `json:"exclude"`
		AgentInclude []string `json:"agent_include"`
		AgentExclude []string `json:"agent_exclude"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		}
		return
	}
	if body.Target == "" {
		writeError(w, http.StatusBadRequest, "target is required")
		return
	}

	// Validate skill patterns
	if _, err := ssync.FilterSkills(nil, body.Include, nil); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := ssync.FilterSkills(nil, nil, body.Exclude); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Validate agent patterns
	if _, err := ssync.FilterSkills(nil, body.AgentInclude, nil); err != nil {
		writeError(w, http.StatusBadRequest, "invalid agent include pattern: "+err.Error())
		return
	}
	if _, err := ssync.FilterSkills(nil, nil, body.AgentExclude); err != nil {
		writeError(w, http.StatusBadRequest, "invalid agent exclude pattern: "+err.Error())
		return
	}

	skills, err := ssync.DiscoverSourceSkills(source, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to discover skills: "+err.Error())
		return
	}

	var entries []syncMatrixEntry
	target, ok := targets[body.Target]
	sc := target.SkillsConfig()
	sc.Include, sc.Exclude = body.Include, body.Exclude
	target.Skills = &sc
	targets[body.Target] = target
	target = config.WithSharedSkillsTargets(targets, defaultMode)[body.Target]
	sc = target.SkillsConfig()
	classified, err := ssync.ClassifySkillsForTarget(skills, body.Target, sc)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	for _, skill := range skills {
		row := classified[skill.RelPath]
		entries = append(entries, newSkillSyncMatrixEntry(skill.FlatName, body.Target, row.Status, row.Reason, row.ReasonCode))
	}

	// Agents — resolve path from config or builtin defaults
	_, projectTool, isProject := config.SplitProjectTarget(body.Target)
	if (ok || isProject) && agentsSource != "" {
		ac := target.AgentsConfig()
		agentPath := ac.Path
		if agentPath == "" {
			var previewBuiltin map[string]config.TargetConfig
			if s.IsProjectMode() {
				previewBuiltin = config.ProjectAgentTargets()
			} else {
				previewBuiltin = config.DefaultAgentTargets()
			}
			agentPath = resolveAgentPath(target, previewBuiltin, body.Target, s.IsProjectMode())
			// A project's draft can turn agents on before the project is saved.
			if builtin, found := config.LookupProjectAgentTarget(projectTool); isProject && found {
				agentPath = builtin.Path
			}
		}
		if agentPath != "" {
			discovered, _ := resource.AgentKind{}.Discover(agentsSource)
			agents := resource.ActiveAgents(discovered)
			ac.Include, ac.Exclude = body.AgentInclude, body.AgentExclude
			entries = appendAgentRows(entries, agents, agentsSource, body.Target, ac)
		}
	}

	writeJSON(w, map[string]any{"entries": entries})
}

func appendAgentRows(entries []syncMatrixEntry, agents []resource.DiscoveredResource, source, name string, ac config.ResourceTargetConfig) []syncMatrixEntry {
	folderWarning := ssync.AgentFolderWarning(source, name, ac)
	for _, agent := range agents {
		status, reason := "na", "symlink mode — filters not applicable"
		warning := folderWarning
		if ac.Mode != "symlink" {
			status, reason = ssync.ClassifyAgentForTarget(agentFilterName(agent.FlatName), agent.Targets, name, ac)
			if status == "synced" {
				warning = ssync.AgentCompatibilityWarning(agent, name, ac)
			}
		}
		if warning != "" {
			entries = append(entries, syncMatrixEntry{Skill: agent.FlatName, Target: name, Kind: "agent", Status: "skipped", Reason: warning, ReasonCode: "sync_matrix.opencode_tools"})
		} else {
			entries = append(entries, newSyncMatrixEntry(agent.FlatName, name, status, reason, "agent"))
		}
	}
	return entries
}
