package server

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
)

// handleProjectExclude is handleTargetExclude for projects (#2199): it adds
// skills to, or takes them off, the skills exclude list of one or more projects
// in one write, by the same rules. A project has one list for all its tools.
// Every project is checked before any is written, and each stays in the file
// that declares it. `kept` counts, per project root, the named skills a filter
// still keeps out.
func (s *Server) handleProjectExclude(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Projects []string `json:"projects"`
		Names    []string `json:"names"`
		Exclude  bool     `json:"exclude"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if len(body.Projects) == 0 || len(body.Names) == 0 {
		writeError(w, http.StatusBadRequest, "projects and names are required")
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

	var roots []string
	for _, token := range body.Projects {
		root, err := lookupProjectRoot(s.cfg.Projects, token)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, projects.ErrNotFound) {
				status = http.StatusNotFound
			}
			writeError(w, status, err.Error())
			return
		}
		project := s.cfg.Projects[root]
		if msg := projectExcludeRefusal(project.ProjectName(root), project, s.cfg.Mode); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		if !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}

	result, err := s.projectService().EditSkills(roots, func(sk *config.ResourceTargetConfig) {
		switchSkills(sk, body.Names, body.Exclude)
	})
	action := "turn-on"
	if body.Exclude {
		action = "turn-off"
	}
	args := map[string]any{"action": action, "roots": roots, "skills": len(body.Names), "scope": "ui"}
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, projects.ErrSave) {
			status = http.StatusInternalServerError
		}
		s.writeOpsLog("project", "error", start, args, err.Error())
		writeError(w, status, err.Error())
		return
	}
	s.installGlobalConfig(result.Expanded)
	s.writeOpsLog("project", "ok", start, args, "")

	resp := map[string]any{"success": true}
	if !body.Exclude {
		resp["kept"] = s.keptOutOfProjects(roots, body.Names)
	}
	writeJSON(w, resp)
}

// projectExcludeRefusal says why the switch cannot write a project's exclude
// list, or "".
func projectExcludeRefusal(name string, project config.ManagedProject, defaultMode string) string {
	if project.Skills == nil {
		return name + " has skills off"
	}
	return skillsSwitchRefusal(name, *project.Skills, defaultMode)
}

// keptOutOfProjects is keptOut per project root. A skill counts once however
// many of the project's tools keep it out, and even when only one does: at the
// others its own targets field can hide what the filter says. Callers hold s.mu.
func (s *Server) keptOutOfProjects(roots, names []string) map[string]int {
	byPath := map[string]string{}
	for _, root := range roots {
		byPath[config.ExpandPath(root)] = root
	}
	rootOf := map[string]string{}
	for name, tc := range s.cfg.Targets {
		if root, ok := byPath[tc.ProjectRoot()]; ok {
			rootOf[name] = root
		}
	}
	skills := map[string]map[string]bool{}
	for target, paths := range s.filteredOut(slices.Collect(maps.Keys(rootOf)), names) {
		root := rootOf[target]
		if skills[root] == nil {
			skills[root] = map[string]bool{}
		}
		for _, path := range paths {
			skills[root][path] = true
		}
	}
	kept := map[string]int{}
	for root, paths := range skills {
		kept[root] = len(paths)
	}
	return kept
}
