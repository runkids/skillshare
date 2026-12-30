package server

import (
	"errors"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// --- Scan types ---

type localSkillItem struct {
	Name       string `json:"name"`
	Kind       string `json:"kind,omitempty"`
	Path       string `json:"path"`
	TargetName string `json:"targetName"`
	Size       int64  `json:"size"`
	ModTime    string `json:"modTime"`
}

type scanTarget struct {
	TargetName string           `json:"targetName"`
	Skills     []localSkillItem `json:"skills"`
}

type scanFailure struct {
	TargetName string `json:"targetName"`
	Error      string `json:"error"`
}

// --- Collect types ---

type collectSkillRef struct {
	Name       string `json:"name"`
	TargetName string `json:"targetName"`
	Kind       string `json:"kind,omitempty"`
}

func scanCollectSkills(target config.TargetConfig, source, globalMode string, ignorePatterns []string) ([]ssync.LocalSkillInfo, error) {
	sc := target.SkillsConfig()
	if sc.Mode == "" {
		sc.Mode = globalMode
	}
	return ssync.FindLocalSkills(sc.Path, source, ssync.EffectiveMode(sc.Mode), ignorePatterns...)
}

// handleCollectScan scans targets for local (non-symlinked) skills and/or agents.
// GET /api/collect/scan?target=<name>&kind=skill|agent  (both optional)
// When kind is omitted, scans for both skills and agents. A scan of every target
// lists the ones it could not read in "failed" and still returns the rest.
func (s *Server) handleCollectScan(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cfg.OwnTargets() // a project's own skills stay in the project
	agentsSource := s.agentsSource()
	s.mu.RUnlock()

	filterTarget := r.URL.Query().Get("target")
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != kindSkill && kind != kindAgent {
		writeError(w, http.StatusBadRequest, "invalid kind: must be 'skill', 'agent', or empty")
		return
	}

	// Collect items per target, merging skills and agents.
	targetItems := make(map[string][]localSkillItem)
	totalCount := 0
	var failed []scanFailure

	// --- Skill scan ---
	if kind != kindAgent {
		for name, target := range targets {
			if filterTarget != "" && filterTarget != name {
				continue
			}

			locals, err := scanCollectSkills(target, source, globalMode, ignorePatterns)
			if err != nil {
				if filterTarget != "" {
					writeError(w, http.StatusInternalServerError, "scan failed for "+name+": "+err.Error())
					return
				}
				failed = append(failed, scanFailure{TargetName: name, Error: err.Error()})
				continue
			}

			for _, sk := range locals {
				targetItems[name] = append(targetItems[name], localSkillItem{
					Name:       sk.Name,
					Kind:       kindSkill,
					Path:       sk.Path,
					TargetName: name,
					Size:       ssync.CalculateDirSize(sk.Path),
					ModTime:    sk.ModTime.Format(time.RFC3339),
				})
			}
		}
	}

	// --- Agent scan ---
	if kind != kindSkill {
		builtinAgents := s.builtinAgentTargets()
		for name, target := range targets {
			if filterTarget != "" && filterTarget != name {
				continue
			}
			agentPath := resolveAgentPath(target, builtinAgents, name, s.IsProjectMode())
			// Extension targets hold converted output, never agents to collect.
			if agentPath == "" || agentsSource == "" || target.AgentsConfig().Extension != "" {
				continue
			}
			localAgents, err := ssync.FindLocalAgents(agentPath, agentsSource)
			if err != nil {
				if filterTarget != "" {
					writeError(w, http.StatusInternalServerError, "agent scan failed for "+name+": "+err.Error())
					return
				}
				failed = append(failed, scanFailure{TargetName: name, Error: err.Error()})
				continue
			}
			for _, ag := range localAgents {
				var size int64
				var modTime string
				if info, err := os.Stat(ag.Path); err == nil {
					size = info.Size()
					modTime = info.ModTime().Format(time.RFC3339)
				}
				targetItems[name] = append(targetItems[name], localSkillItem{
					Name:       ag.Name,
					Kind:       kindAgent,
					Path:       ag.Path,
					TargetName: name,
					Size:       size,
					ModTime:    modTime,
				})
			}
		}
	}

	// Build response from merged map.
	var scanTargets []scanTarget
	for _, name := range slices.Sorted(maps.Keys(targets)) {
		items := targetItems[name]
		if len(items) == 0 && kind != "" {
			// When filtering by kind, skip targets with no items of that kind.
			continue
		}
		totalCount += len(items)
		if items == nil {
			items = []localSkillItem{}
		}
		scanTargets = append(scanTargets, scanTarget{
			TargetName: name,
			Skills:     items,
		})
	}

	if scanTargets == nil {
		scanTargets = []scanTarget{}
	}

	resp := map[string]any{
		"targets":    scanTargets,
		"totalCount": totalCount,
	}
	if len(failed) > 0 {
		slices.SortStableFunc(failed, func(a, b scanFailure) int { return strings.Compare(a.TargetName, b.TargetName) })
		resp["failed"] = failed
	}
	writeJSON(w, resp)
}

// handleCollect pulls selected local skills and/or agents from targets to source.
// POST /api/collect  { skills: [{name, targetName, kind?}], force: bool }
// Items with kind="agent" are pulled as agents; others as skills (backward compat).
func (s *Server) handleCollect(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body struct {
		Skills []collectSkillRef `json:"skills"`
		Force  bool              `json:"force"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		}
		return
	}

	if len(body.Skills) == 0 {
		writeError(w, http.StatusBadRequest, "no skills specified")
		return
	}

	// Split items by kind.
	var skillRefs, agentRefs []collectSkillRef
	for _, ref := range body.Skills {
		if ref.Kind == kindAgent {
			agentRefs = append(agentRefs, ref)
		} else {
			skillRefs = append(skillRefs, ref)
		}
	}

	opts := ssync.PullOptions{Force: body.Force}

	// Merged results across skills and agents.
	var allPulled, allSkipped []string
	warnings := make(map[string]string)
	allFailed := make(map[string]error)
	var skillsPulled, agentsPulled int

	// --- Pull skills ---
	if len(skillRefs) > 0 {
		var resolved []ssync.LocalSkillInfo
		// A flat name cannot distinguish a literal "__" from a folder
		// boundary. Resolve it from a fresh scan once per selected target.
		targets := s.cfg.OwnTargets()
		scanned := make(map[string]map[string]ssync.LocalSkillInfo)
		for _, ref := range skillRefs {
			target, ok := targets[ref.TargetName]
			if !ok {
				writeError(w, http.StatusBadRequest, "unknown target: "+ref.TargetName)
				return
			}
			locals := scanned[ref.TargetName]
			if locals == nil {
				items, err := scanCollectSkills(target, s.cfg.EffectiveSkillsSource(), s.cfg.Mode, ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore))
				if err != nil {
					writeError(w, http.StatusBadRequest, "cannot collect from "+ref.TargetName+": "+err.Error())
					return
				}
				locals = make(map[string]ssync.LocalSkillInfo, len(items))
				for _, item := range items {
					locals[item.Name] = item
				}
				scanned[ref.TargetName] = locals
			}
			item, ok := locals[ref.Name]
			if !ok {
				writeError(w, http.StatusBadRequest, "skill not found: "+ref.Name+" in "+ref.TargetName)
				return
			}
			item.TargetName = ref.TargetName
			resolved = append(resolved, item)
		}

		opts.Walk = s.skillsWalk()
		result, err := ssync.PullSkills(resolved, s.cfg.EffectiveSkillsSource(), opts)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "collect failed: "+err.Error())
			return
		}
		skillsPulled = len(result.Pulled)
		for name, warning := range result.Warnings {
			warnings[name] = warning
		}
		allPulled = append(allPulled, result.Pulled...)
		allSkipped = append(allSkipped, result.Skipped...)
		maps.Copy(allFailed, result.Failed)
	}

	// --- Pull agents ---
	if len(agentRefs) > 0 {
		builtinAgents := s.builtinAgentTargets()
		agentsSource := s.agentsSource()

		var resolved []ssync.LocalAgentInfo
		for _, ref := range agentRefs {
			target, ok := s.cfg.Targets[ref.TargetName]
			if !ok {
				writeError(w, http.StatusBadRequest, "unknown target: "+ref.TargetName)
				return
			}

			agentPath := resolveAgentPath(target, builtinAgents, ref.TargetName, s.IsProjectMode())
			if agentPath == "" {
				writeError(w, http.StatusBadRequest, "no agent path for target: "+ref.TargetName)
				return
			}

			filePath := filepath.Join(agentPath, ref.Name)
			info, err := os.Lstat(filePath)
			if err != nil {
				writeError(w, http.StatusBadRequest, "agent not found: "+ref.Name+" in "+ref.TargetName)
				return
			}
			if utils.IsLinkMode(filePath, info.Mode()) {
				writeError(w, http.StatusBadRequest, "agent is a symlink (not local): "+ref.Name)
				return
			}

			resolved = append(resolved, ssync.LocalAgentInfo{
				Name:       ref.Name,
				Path:       filePath,
				TargetName: ref.TargetName,
			})
		}

		result, err := ssync.PullAgents(resolved, agentsSource, opts)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "agent collect failed: "+err.Error())
			return
		}
		agentsPulled = len(result.Pulled)
		for name, warning := range result.Warnings {
			warnings[name] = warning
		}
		allPulled = append(allPulled, result.Pulled...)
		allSkipped = append(allSkipped, result.Skipped...)
		maps.Copy(allFailed, result.Failed)
	}

	// Convert Failed map to string values for JSON
	failed := make(map[string]string, len(allFailed))
	for k, v := range allFailed {
		failed[k] = v.Error()
	}

	status := "ok"
	msg := ""
	if len(allFailed) > 0 {
		status = "partial"
		msg = "some items failed to collect"
	}
	s.writeOpsLog("collect", status, start, map[string]any{
		"skills_selected": len(skillRefs),
		"skills_pulled":   skillsPulled,
		"agents_selected": len(agentRefs),
		"agents_pulled":   agentsPulled,
		"total_pulled":    len(allPulled),
		"total_skipped":   len(allSkipped),
		"total_failed":    len(allFailed),
		"force":           body.Force,
		"scope":           "ui",
	}, msg)

	writeJSON(w, map[string]any{
		"pulled":   allPulled,
		"skipped":  allSkipped,
		"warnings": warnings,
		"failed":   failed,
	})
}
