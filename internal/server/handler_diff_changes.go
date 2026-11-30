package server

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/resource"
	ssync "skillshare/internal/sync"
)

var (
	errNotCopyTarget = errors.New("does not sync it as a copy")
	errNotSynced     = errors.New("is not synced to this target")
)

// diffChangeGroup is the targets whose copies of a skill or agent differ from what sync
// would write in the same way.
type diffChangeGroup struct {
	Targets []string             `json:"targets"`
	Files   []install.FileChange `json:"files"`
}

// handleDiffChanges shows what syncing a skill or agent (kind) would change in
// the copies the named targets hold: each copy against what sync would write.
func (s *Server) handleDiffChanges(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name, kind, names := q.Get("name"), q.Get("kind"), q["target"]
	if name == "" || len(names) == 0 {
		writeError(w, http.StatusBadRequest, "name and target are required")
		return
	}

	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cloneTargets()
	s.mu.RUnlock()
	if globalMode == "" {
		globalMode = "merge"
	}

	var changes func(target string, tc config.TargetConfig) ([]install.FileChange, error)
	switch kind {
	case "", kindSkill:
		discovered, err := ssync.DiscoverSourceSkills(source, s.skillsWalk())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		changes = func(target string, tc config.TargetConfig) ([]install.FileChange, error) {
			return copyChanges(target, tc, globalMode, name, discovered, ignorePatterns)
		}
	case kindAgent:
		agents := discoverActiveAgents(agentsSource)
		builtin := s.builtinAgentTargets()
		changes = func(target string, tc config.TargetConfig) ([]install.FileChange, error) {
			return agentCopyChanges(target, tc, resolveAgentPath(tc, builtin, target, s.IsProjectMode()), name, agents)
		}
	default:
		writeError(w, http.StatusBadRequest, "unknown kind: "+kind)
		return
	}

	groups := make([]diffChangeGroup, 0, 1)
	for _, target := range names {
		tc, ok := targets[target]
		if !ok {
			writeError(w, http.StatusNotFound, "target not found: "+target)
			return
		}
		files, err := changes(target, tc)
		switch {
		case errors.Is(err, errNotSynced):
			writeError(w, http.StatusNotFound, err.Error())
			return
		case errors.Is(err, errNotCopyTarget):
			writeError(w, http.StatusBadRequest, err.Error())
			return
		case err != nil:
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		i := slices.IndexFunc(groups, func(g diffChangeGroup) bool { return slices.Equal(g.Files, files) })
		if i < 0 {
			groups = append(groups, diffChangeGroup{Files: files})
			i = len(groups) - 1
		}
		groups[i].Targets = append(groups[i].Targets, target)
	}
	writeJSON(w, map[string]any{"groups": groups})
}

// agentCopyChanges diffs the target's copy of the agent flatName against its
// source file. Only targets that write agent copies have one to compare.
func agentCopyChanges(name string, target config.TargetConfig, agentPath, flatName string, agents []resource.DiscoveredResource) ([]install.FileChange, error) {
	ac := target.AgentsConfig()
	if agentPath == "" || ac.Extension != "" || ssync.EffectiveAgentMode(ac.Mode) != "copy" {
		return nil, fmt.Errorf("%s %w", name, errNotCopyTarget)
	}
	filtered, err := ssync.FilterAgents(agents, ac.Include, ac.Exclude)
	if err != nil {
		return nil, err
	}
	filtered = ssync.FilterAgentsByTarget(filtered, name)
	i := slices.IndexFunc(filtered, func(a resource.DiscoveredResource) bool { return a.FlatName == flatName })
	if i < 0 {
		return nil, fmt.Errorf("%s %w %s", flatName, errNotSynced, name)
	}
	return ssync.FileCopyChanges(filtered[i].AbsPath, filepath.Join(agentPath, flatName), flatName), nil
}

// copyChanges diffs the target's copy of skill (its name in the target) against
// what a sync would copy there.
func copyChanges(name string, target config.TargetConfig, globalMode, skill string, discovered []ssync.DiscoveredSkill, ignorePatterns []string) ([]install.FileChange, error) {
	sc := target.SkillsConfig()
	mode := sc.Mode
	if mode == "" {
		mode = globalMode
	}
	if mode != "copy" {
		return nil, fmt.Errorf("%s %w", name, errNotCopyTarget)
	}
	resolution, err := ssync.ResolveTargetSkillsForTarget(name, sc, discovered)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(resolution.Skills, func(r ssync.ResolvedTargetSkill) bool { return r.TargetName == skill })
	if i < 0 {
		return nil, fmt.Errorf("%s %w %s", skill, errNotSynced, name)
	}
	resolved := resolution.Skills[i]
	return ssync.CopyChanges(resolved.Skill.SourcePath, filepath.Join(sc.Path, resolved.TargetName), resolved.CopyName(), ignorePatterns)
}
