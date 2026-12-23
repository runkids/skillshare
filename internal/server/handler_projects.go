package server

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
	ssync "skillshare/internal/sync"
)

type projectResource projects.Resource
type projectItem = projects.Item

type projectBody struct {
	Root    string           `json:"root"`
	Name    string           `json:"name"`
	Targets []string         `json:"targets"`
	Skills  *projectResource `json:"skills"`
	Agents  *projectResource `json:"agents"`
	// GitExclude is sent back as listed, so an edit keeps it.
	GitExclude *bool `json:"gitExclude"`
	// Create refuses a root that is already declared.
	Create bool `json:"create"`
	// Storage is "shared" or "local" for a new project; empty follows
	// projects_storage. Edits stay where the project is saved.
	Storage string `json:"storage"`
}

func (r *projectResource) config() *config.ResourceTargetConfig {
	if r == nil {
		return nil
	}
	return &config.ResourceTargetConfig{Mode: r.Mode, TargetNaming: r.TargetNaming, Include: r.Include, Exclude: r.Exclude}
}

func (s *Server) requireGlobalProjects(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.IsProjectMode() {
			writeError(w, http.StatusBadRequest, "projects belong in the global config")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadProjectsReadOnly(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	items, err := s.projectService().List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type convertible struct {
		Root    string   `json:"root"`
		Targets []string `json:"targets"`
		Tools   []string `json:"tools"`
		Agents  bool     `json:"agents"`
	}
	offers := []convertible{}
	for _, found := range s.cfg.ConvertibleProjects() {
		offers = append(offers, convertible{Root: found.Root, Targets: found.Targets, Tools: found.Project.Targets, Agents: found.Project.Agents != nil})
	}

	type tool struct {
		Name       string `json:"name"`
		SkillsPath string `json:"skillsPath"`
		AgentsPath string `json:"agentsPath"`
	}
	tools := []tool{}
	agentPaths := config.ProjectAgentTargets()
	for name, target := range config.ProjectTargets() {
		tools = append(tools, tool{Name: name, SkillsPath: target.Path, AgentsPath: agentPaths[name].Path})
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })

	localPath, err := config.LocalProjectsPath(s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// storagePaths names the file each storage choice writes, so the add
	// dialog can say where a new project is saved.
	storagePaths := map[string]string{projects.OriginShared: s.configPath(), projects.OriginLocal: localPath}
	writeJSON(w, map[string]any{"projects": items, "convertible": offers, "tools": tools, "storage": s.cfg.NewProjectOrigin(), "storagePaths": storagePaths, "gitExclude": s.cfg.ProjectsGitExclude})
}

// handleSaveProject adds a project or replaces the one declared under the same root.
func (s *Server) handleSaveProject(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body projectBody
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Root == "" {
		writeError(w, http.StatusBadRequest, "root is required")
		return
	}
	if err := body.checkFilters(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := projects.LockConfig(r.Context(), s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if err := s.reloadProjectsReadOnly(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	root, lookupErr := lookupProjectRoot(s.cfg.Projects, body.Root)
	if lookupErr != nil {
		if !errors.Is(lookupErr, projects.ErrNotFound) {
			writeError(w, http.StatusBadRequest, lookupErr.Error())
			return
		}
		root = body.Root
	}
	entry := config.ManagedProject{Name: body.Name, Targets: body.Targets, Skills: body.Skills.config(), Agents: body.Agents.config(), GitExclude: body.GitExclude}
	// The dashboard does not edit extras; an edit keeps the declared ones.
	entry.Extras = s.cfg.Projects[root].Extras
	result, err := s.projectService().Put(root, entry, projects.PutOptions{Create: body.Create, Storage: body.Storage})
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, projects.ErrSave), errors.Is(err, projects.ErrDetach):
			status = http.StatusInternalServerError
		case errors.Is(err, projects.ErrExists):
			status = http.StatusConflict
		case errors.Is(err, projects.ErrNotFound):
			status = http.StatusNotFound
		}

		s.writeProjectFailure(w, status, result, err, start, "update", root)
		return
	}
	s.installGlobalConfig(result.Expanded)
	action := "update"
	if body.Create {
		action = "add"
	}
	// The saved key can be spelled differently from the one sent.
	root = result.Item.Root
	s.writeOpsLog("project", "ok", start, map[string]any{"action": action, "root": root, "scope": "ui"}, "")
	writeJSON(w, map[string]any{"success": true, "root": root, "origin": result.Item.Origin, "originPath": result.Item.OriginPath})
}

// handleScanProjects adds a folder and each Git checkout below its scan folders
// with the same settings, like project add --scan. It only adds; a dry run
// reports each folder's result and writes nothing.
func (s *Server) handleScanProjects(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		projectBody
		Scan   []string `json:"scan"`
		DryRun bool     `json:"dryRun"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Root == "" || len(body.Scan) == 0 {
		writeError(w, http.StatusBadRequest, "root and at least one scan folder are required")
		return
	}
	if err := body.checkFilters(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := projects.LockConfig(r.Context(), s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if err := s.reloadProjectsReadOnly(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	entry := config.ManagedProject{Name: body.Name, Targets: body.Targets, Skills: body.Skills.config(), Agents: body.Agents.config(), GitExclude: body.GitExclude}
	result, err := s.projectService().Scan(body.Root, entry, body.Scan, projects.PutOptions{DryRun: body.DryRun, Storage: body.Storage})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, projects.ErrSave) {
			status = http.StatusInternalServerError
		}
		writeError(w, status, err.Error())
		return
	}
	// A dry run's Expanded is the candidate config, so only a write installs it.
	applied := !body.DryRun && result.Registration == "updated"
	if applied {
		s.installGlobalConfig(result.Expanded)
		s.writeOpsLog("project", "ok", start, map[string]any{"action": "add", "root": body.Root, "scan": body.Scan, "added": result.Added(), "scope": "ui"}, "")
	}
	warnings := result.Warnings
	if warnings == nil {
		warnings = []projects.ScanWarning{}
	}
	writeJSON(w, map[string]any{"applied": applied, "rows": result.Rows, "warnings": warnings})
}

// checkFilters rejects include/exclude patterns a sync could not use.
func (b projectBody) checkFilters() error {
	for _, rc := range []*projectResource{b.Skills, b.Agents} {
		if rc == nil {
			continue
		}
		if _, err := ssync.FilterSkills(nil, rc.Include, rc.Exclude); err != nil {
			return fmt.Errorf("invalid include/exclude pattern: %w", err)
		}
	}
	return nil
}

func (s *Server) handleRemoveProject(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := projects.LockConfig(r.Context(), s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if err := s.reloadProjectsReadOnly(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	root, lookupErr := lookupProjectRoot(s.cfg.Projects, r.URL.Query().Get("root"))
	if lookupErr != nil {
		if !errors.Is(lookupErr, projects.ErrNotFound) {
			writeError(w, http.StatusBadRequest, lookupErr.Error())
			return
		}
		root = r.URL.Query().Get("root")
	}
	if _, exists := s.cfg.Projects[root]; !exists {
		writeError(w, http.StatusNotFound, "project not found: "+root)
		return
	}
	shared := r.URL.Query().Get("shared") == "true"
	result, err := s.projectService().Remove(root, projects.RemoveOptions{Shared: shared})
	if err != nil {
		s.writeProjectFailure(w, http.StatusInternalServerError, result, err, start, "remove", root)
		return
	}
	s.installGlobalConfig(result.Expanded)
	s.writeOpsLog("project", "ok", start, map[string]any{"action": "remove", "root": root, "shared": shared, "scope": "ui"}, "")
	writeJSON(w, map[string]any{"success": true, "root": root, "origin": result.Item.Origin, "originPath": result.Item.OriginPath, "remaining": result.Remaining != nil})
}

// handleConvertProject moves the targets that write into one folder under projects.
// They keep their folders, mode and filters, so the next sync changes nothing.
func (s *Server) handleConvertProject(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Root string `json:"root"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	release, err := projects.LockConfig(r.Context(), s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer release()
	if err := s.reloadProjectsReadOnly(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	for _, found := range s.cfg.ConvertibleProjects() {
		if found.Root != body.Root {
			continue
		}
		next := *s.cfg
		next.Targets = maps.Clone(s.cfg.Targets)
		for _, name := range found.Targets {
			delete(next.Targets, name)
		}
		candidate, err := projects.PrepareProjects(s.configPath(), &next, func(entries map[string]config.ManagedProject) error { entries[found.Root] = found.Project; return nil })
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.convertKeepsSkills(found, candidate.Save.Expanded); err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if err := candidate.Save.Write(); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.installGlobalConfig(candidate.Save.Expanded)
		s.writeOpsLog("project", "ok", start, map[string]any{"action": "convert", "root": found.Root, "targets": found.Targets, "scope": "ui"}, "")
		origin, originPath := candidate.Save.Expanded.ProjectOrigin(found.Root)
		writeJSON(w, map[string]any{"success": true, "root": found.Root, "origin": origin, "originPath": originPath})
		return
	}
	writeError(w, http.StatusNotFound, "no targets to convert for "+body.Root)
}

// convertKeepsSkills refuses a conversion that changes which skills the folders
// get. A converted target has another name, and a skill's targets: go by name: the
// next sync would remove the project's own skills, or put a private one into its
// repository.
func (s *Server) convertKeepsSkills(found config.ConvertibleProject, expanded *config.Config) error {
	discovered, err := ssync.DiscoverSourceSkills(s.cfg.EffectiveSkillsSource(), s.skillsWalk())
	if err != nil {
		return fmt.Errorf("cannot check which skills the project would get: %w", err)
	}
	selected := func(cfg *config.Config, name string) (map[string]bool, error) {
		target, ok := cfg.Targets[name]
		if !ok || !target.SkillsConfig().IsEnabled() {
			return nil, nil
		}
		resolution, err := ssync.ResolveTargetSkillsForTarget(name, target.SkillsConfig(), discovered)
		if err != nil {
			return nil, err
		}
		skills := map[string]bool{}
		for _, r := range resolution.Skills {
			skills[r.Skill.RelPath] = true
		}
		return skills, nil
	}
	var problems []string
	for i, old := range found.Targets {
		renamed := config.ProjectTargetName(found.Project.ProjectName(found.Root), found.Project.Targets[i])
		before, err := selected(s.cfg, old)
		if err != nil {
			return err
		}
		after, err := selected(expanded, renamed)
		if err != nil {
			return err
		}
		var lost, gained []string
		for _, skill := range slices.Sorted(maps.Keys(before)) {
			if !after[skill] {
				lost = append(lost, skill)
			}
		}
		for _, skill := range slices.Sorted(maps.Keys(after)) {
			if !before[skill] {
				gained = append(gained, skill)
			}
		}
		if len(lost) > 0 {
			problems = append(problems, fmt.Sprintf("%s would lose %s: add %q to the targets of each", old, strings.Join(lost, ", "), renamed))
		}
		if len(gained) > 0 {
			problems = append(problems, fmt.Sprintf("%s would also get %s: exclude them from it first", old, strings.Join(gained, ", ")))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("not converted, because the target's new name changes which skills it gets. %s", strings.Join(problems, "; "))
	}
	return nil
}

func lookupProjectRoot(entries map[string]config.ManagedProject, root string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return projects.FindRoot(entries, root, cwd, home)
}

// projectService is used while the caller holds s.mu.
func (s *Server) projectService() *projects.Service {
	svc := projects.NewService(s.configPath(), func() (*config.Config, error) { return s.cfg, nil })
	svc.DetachSkillsTarget = detachSkillsTarget
	return svc
}

// reloadProjectsReadOnly is called under s.mu, and under the project file lock
// for mutations. Unlike the ordinary dashboard reload it never migrates on disk.
func (s *Server) reloadProjectsReadOnly() error {
	cfg, err := config.LoadReadOnlyPath(s.configPath())
	if err != nil {
		return err
	}
	s.installGlobalConfig(cfg)
	return nil
}

func (s *Server) writeProjectFailure(w http.ResponseWriter, status int, result projects.Result, err error, start time.Time, action, root string) {
	if result.Detach == nil || (len(result.Detach.Removed) == 0 && len(result.Detach.CopiedBack) == 0) {
		writeError(w, status, err.Error())
		return
	}
	message := fmt.Sprintf("%s; registration %s; completed detach: removed [%s], copied back [%s]", err, result.Registration, strings.Join(result.Detach.Removed, ", "), strings.Join(result.Detach.CopiedBack, ", "))
	s.writeOpsLog("project", "partial", start, map[string]any{"action": action, "root": root, "scope": "ui"}, message)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, map[string]any{"error": message, "detach": result.Detach, "registration": result.Registration})
}
