package server

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/install"
	ssync "skillshare/internal/sync"
)

var (
	errNotCopyTarget  = errors.New("does not sync skills as copies")
	errSkillNotSynced = errors.New("is not synced to this target")
)

// diffChangeGroup is the targets whose copies of a skill differ from what sync
// would write in the same way.
type diffChangeGroup struct {
	Targets []string             `json:"targets"`
	Files   []install.FileChange `json:"files"`
}

// handleDiffChanges shows what syncing a skill would change in the copies the
// named copy-mode targets hold: each copy against what sync would write.
func (s *Server) handleDiffChanges(w http.ResponseWriter, r *http.Request) {
	skill := r.URL.Query().Get("skill")
	names := r.URL.Query()["target"]
	if skill == "" || len(names) == 0 {
		writeError(w, http.StatusBadRequest, "skill and target are required")
		return
	}

	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cloneTargets()
	s.mu.RUnlock()
	if globalMode == "" {
		globalMode = "merge"
	}

	discovered, err := ssync.DiscoverSourceSkills(source, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	groups := make([]diffChangeGroup, 0, 1)
	for _, name := range names {
		target, ok := targets[name]
		if !ok {
			writeError(w, http.StatusNotFound, "target not found: "+name)
			return
		}
		files, err := copyChanges(name, target, globalMode, skill, discovered, ignorePatterns)
		switch {
		case errors.Is(err, errSkillNotSynced):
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
		groups[i].Targets = append(groups[i].Targets, name)
	}
	writeJSON(w, map[string]any{"groups": groups})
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
		return nil, fmt.Errorf("%s %w %s", skill, errSkillNotSynced, name)
	}
	resolved := resolution.Skills[i]
	return ssync.CopyChanges(resolved.Skill.SourcePath, filepath.Join(sc.Path, resolved.TargetName), resolved.CopyName(), ignorePatterns)
}
