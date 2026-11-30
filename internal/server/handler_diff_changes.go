package server

import (
	"errors"
	"fmt"
	"net/http"
	"os"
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
	errUnknownKind   = errors.New("unknown kind")
	errNotFound      = errors.New("not found")
)

// diffChangeGroup is the targets whose copies of a skill or agent differ from what sync
// would write in the same way.
type diffChangeGroup struct {
	Targets []string             `json:"targets"`
	Files   []install.FileChange `json:"files"`
}

// handleDiffChanges shows what syncing a skill, agent or extra (kind) would
// change in the copies the named targets hold: each against what sync writes.
// An extra's targets are its configured paths, and file names one of its files.
func (s *Server) handleDiffChanges(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name, kind, names := q.Get("name"), q.Get("kind"), q["target"]
	if name == "" || len(names) == 0 {
		writeError(w, http.StatusBadRequest, "name and target are required")
		return
	}
	changes, err := s.changesFor(kind, name, q.Get("file"))
	if err != nil {
		writeChangesError(w, err)
		return
	}

	groups := make([]diffChangeGroup, 0, 1)
	for _, target := range names {
		files, err := changes(target)
		if err != nil {
			writeChangesError(w, err)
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

func writeChangesError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotSynced), errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errNotCopyTarget), errors.Is(err, errUnknownKind):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// changesFor returns what diffs name's copy in one target, for kind.
func (s *Server) changesFor(kind, name, file string) (func(target string) ([]install.FileChange, error), error) {
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cloneTargets()
	extras := s.extrasConfig()
	projectRoot := s.projectRoot
	extrasSource := s.cfg.EffectiveExtrasSource()
	isProject := s.IsProjectMode()
	var projectExtrasParent string
	if isProject {
		projectExtrasParent = s.projectCfg.EffectiveExtrasSource(s.projectRoot)
	}
	s.mu.RUnlock()
	if globalMode == "" {
		globalMode = "merge"
	}
	lookup := func(target string) (config.TargetConfig, error) {
		tc, ok := targets[target]
		if !ok {
			return tc, fmt.Errorf("target %s %w", target, errNotFound)
		}
		return tc, nil
	}

	switch kind {
	case "", kindSkill:
		discovered, err := ssync.DiscoverSourceSkills(source, s.skillsWalk())
		if err != nil {
			return nil, err
		}
		return func(target string) ([]install.FileChange, error) {
			tc, err := lookup(target)
			if err != nil {
				return nil, err
			}
			return copyChanges(target, tc, globalMode, name, discovered, ignorePatterns)
		}, nil
	case kindAgent:
		agents := discoverActiveAgents(agentsSource)
		builtin := s.builtinAgentTargets()
		return func(target string) ([]install.FileChange, error) {
			tc, err := lookup(target)
			if err != nil {
				return nil, err
			}
			return agentCopyChanges(target, tc, resolveAgentPath(tc, builtin, target, s.IsProjectMode()), name, agents)
		}, nil
	case "extra":
		i := slices.IndexFunc(extras, func(e config.ExtraConfig) bool { return e.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("extra %s %w", name, errNotFound)
		}
		extra := extras[i]
		sourceDir := config.ResolveExtrasSourceDir(extra, extrasSource, source)
		if isProject {
			sourceDir = config.ResolveExtrasSourceDirProject(extra, projectExtrasParent, projectRoot)
		}
		return func(target string) ([]install.FileChange, error) {
			return extraChanges(extra, sourceDir, projectRoot, target, file)
		}, nil
	}
	return nil, fmt.Errorf("%w: %s", errUnknownKind, kind)
}

// extraChanges diffs file in the extra's target at targetPath against what a
// sync would leave there.
func extraChanges(extra config.ExtraConfig, sourceDir, projectRoot, targetPath, file string) ([]install.FileChange, error) {
	i := slices.IndexFunc(extra.Targets, func(t config.ExtraTargetConfig) bool { return t.Path == targetPath })
	if i < 0 {
		return nil, fmt.Errorf("%s %w %s", extra.Name, errNotSynced, targetPath)
	}
	t := extra.Targets[i]
	targetDir := resolveExtrasTargetPath(projectRoot, t.Path)
	if extra.File != "" {
		f := ssync.NewExtraFile(sourceDir, extra.File, targetDir, t.As, t.Mode)
		return ssync.ExtraFileChanges(f, projectRoot, filepath.Base(f.Target))
	}
	if t.Extension != "" {
		// A converted file cannot be compared with its source.
		return nil, fmt.Errorf("%s %w", targetPath, errNotCopyTarget)
	}
	files, _, err := ssync.DiscoverExtraTargetFiles(sourceDir, "", t)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	for _, rel := range files {
		tgtRel, ok := ssync.FlattenRel(rel, t.Flatten, seen)
		if !ok || rel != file {
			continue
		}
		dst := filepath.Join(targetDir, tgtRel)
		if ssync.ExtraTargetMode(t.Mode, false) != "copy" {
			// A link has no copy to compare; a file standing in its place does.
			if info, err := os.Lstat(dst); err != nil || !info.Mode().IsRegular() {
				return []install.FileChange{}, nil
			}
		}
		return ssync.FileCopyChanges(filepath.Join(sourceDir, rel), dst, rel), nil
	}
	return nil, fmt.Errorf("%s %w %s", file, errNotSynced, targetPath)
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
