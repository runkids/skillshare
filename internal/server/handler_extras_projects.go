package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
	syncpkg "skillshare/internal/sync"
)

// The routes under /api/extras/{name} also take a project extra, named
// <project>@<extra>. They go through projects.Service.EditExtras, so the
// extra is saved in the config layer that declares its project and checked
// like any project edit. Each handler here takes s.mu itself.

// errProjectMode is why a project server cannot edit project extras.
const errProjectMode = "project extras are managed from the global config; run the dashboard in global mode (skillshare ui -g)"

// writeProjectExtraError maps an EditExtras failure to a status.
func writeProjectExtraError(w http.ResponseWriter, err error, target string) {
	var ambiguous *projects.AmbiguousError
	switch {
	case errors.Is(err, projects.ErrExtraNotFound), errors.Is(err, projects.ErrTargetNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, projects.ErrExtraExists), errors.Is(err, projects.ErrTargetExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, projects.ErrSave), errors.Is(err, projects.ErrDetach), errors.Is(err, errProjectExtrasLoad):
		writeError(w, http.StatusInternalServerError, err.Error())
	case errors.Is(err, projects.ErrNotFound):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.As(err, &ambiguous):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		if !writeExtraTargetConflict(w, err, target) {
			writeError(w, http.StatusBadRequest, err.Error())
		}
	}
}

// errProjectExtrasLoad marks a failure to lock or read the config, which is the
// server's, not the request's.
var errProjectExtrasLoad = errors.New("cannot load the project config")

// editProjectExtras runs edit on the project under the project config lock and
// installs the saved config. Callers must hold s.mu.
func (s *Server) editProjectExtras(ctx context.Context, project string, opts projects.ExtrasOptions, edit projects.ExtrasEdit, deferred ...**config.SharedFileUnavailable) (projects.ExtrasResult, error) {
	release, err := projects.LockConfig(ctx, s.configPath())
	if err != nil {
		return projects.ExtrasResult{}, fmt.Errorf("%w: %v", errProjectExtrasLoad, err)
	}
	defer release()
	if err := s.reloadProjectsReadOnly(); err != nil {
		return projects.ExtrasResult{}, fmt.Errorf("%w: %v", errProjectExtrasLoad, err)
	}
	if len(deferred) > 0 {
		*deferred[0] = s.cfg.SharedFileErr()
		if *deferred[0] != nil {
			opts.Prune = false
		}
	}
	res, err := s.projectService().EditExtras(project, opts, edit)
	if err != nil {
		return res, err
	}
	if res.Expanded != nil {
		s.installGlobalConfig(res.Expanded)
	}
	return res, nil
}

// lookupProjectExtra finds a project extra as sync sees it, after reloading
// the config. Callers must hold s.mu.
func (s *Server) lookupProjectExtra(project, extra string) (string, config.ExtraConfig, error) {
	if err := s.reloadProjectsReadOnly(); err != nil {
		return "", config.ExtraConfig{}, err
	}
	return projects.LookupExtra(s.cfg, project, extra)
}

func (s *Server) logProjectExtra(op, status string, start time.Time, project string, args map[string]any, msg string) {
	args["project"] = project
	args["scope"] = "ui"
	s.writeOpsLog(op, status, start, args, msg)
}

// createProjectExtra — POST /api/extras with name <project>@<extra>.
func (s *Server) createProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, body extraCreateBody) {
	project, name, _ := config.SplitProjectTarget(body.Name)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	if body.Folder != "" && body.Source != "" {
		writeError(w, http.StatusBadRequest, "source and folder cannot both be set")
		return
	}
	if body.Folder == "." || body.Folder == ".." || strings.ContainsAny(body.Folder, `/\`) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("folder %q must be a plain folder name", body.Folder))
		return
	}
	extra := config.ExtraConfig{Name: name, Source: body.Source, File: body.File}
	if body.Folder != "" {
		// A folder in the extras directory.
		extra.Source = body.Folder
	}
	for _, t := range body.Targets {
		if err := config.ValidateExtraMode(t.Mode); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if t.Flatten {
			if err := config.ValidateExtraFlatten(true, t.Mode); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		extra.Targets = append(extra.Targets, config.ExtraTargetConfig{Path: t.Path, Mode: t.Mode, Flatten: t.Flatten, Extension: t.Extension, As: t.As})
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Extra: name, CreateSource: true}, projects.AddExtra(extra)); err != nil {
		writeProjectExtraError(w, err, "")
		return
	}
	s.logProjectExtra("extras-init", "ok", start, project, map[string]any{"name": body.Name, "targets": len(body.Targets)}, "")
	writeJSON(w, map[string]any{"success": true, "name": body.Name})
}

// modeProjectExtra — PATCH /api/extras/{name}/mode for a project extra.
func (s *Server) modeProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName string, body extraModeBody) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	edit := projects.UpdateTarget(name, body.Target, func(extra config.ExtraConfig, t *config.ExtraTargetConfig) error {
		return changeExtraTarget(extra, t, body.Mode, body.Flatten, body.Extension)
	})
	if _, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Extra: name}, edit); err != nil {
		writeProjectExtraError(w, err, body.Target)
		return
	}
	s.logProjectExtra("extras-mode", "ok", start, project, map[string]any{"name": fullName, "target": body.Target, "mode": body.Mode}, "")
	writeJSON(w, map[string]any{"success": true, "name": fullName, "target": body.Target, "mode": body.Mode})
}

// deleteProjectExtra — DELETE /api/extras/{name} for a project extra. The body
// may set prune to clear what the extra delivered into the project folder.
func (s *Server) deleteProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName string) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	var body struct {
		Prune bool `json:"prune"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); errors.Is(err, errBodyTooLarge) {
		return
	} else if err != nil && r.ContentLength > 0 {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Prune: body.Prune, Extra: name}, projects.RemoveExtra(name))
	if err != nil {
		writeProjectExtraError(w, err, "")
		return
	}
	cleared := 0
	if res.Detach != nil {
		cleared = len(res.Detach.Removed)
	}
	s.logProjectExtra("extras-remove", "ok", start, project, map[string]any{"name": fullName, "restored": cleared, "prune": body.Prune}, "")
	writeJSON(w, map[string]any{"success": true, "name": fullName, "restored": cleared})
}

// addTargetProjectExtra — POST /api/extras/{name}/targets for a project extra.
func (s *Server) addTargetProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName string, path, mode, as string, flatten bool) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	target := config.ExtraTargetConfig{Path: path, Mode: mode, Flatten: flatten, As: as}
	res, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Extra: name}, projects.AddTarget(name, target))
	if err != nil {
		writeProjectExtraError(w, err, path)
		return
	}
	stored, _ := projects.FolderPath(res.Folder, path)
	s.logProjectExtra("extras-target", "ok", start, project, map[string]any{"name": fullName, "target": stored, "action": "add"}, "")
	writeJSON(w, map[string]any{"success": true, "name": fullName, "target": stored})
}

// removeTargetProjectExtra — DELETE /api/extras/{name}/targets for a project
// extra. A single-file extra's target is restored first, as for a top-level
// one; a directory extra's files stay.
func (s *Server) removeTargetProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName, path string) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, extra, err := s.lookupProjectExtra(project, name)
	if err != nil {
		writeProjectExtraError(w, err, path)
		return
	}
	opts := projects.ExtrasOptions{Extra: name, Prune: extra.File != ""}
	if _, err := s.editProjectExtras(r.Context(), project, opts, projects.RemoveTarget(name, path)); err != nil {
		writeProjectExtraError(w, err, path)
		return
	}
	s.logProjectExtra("extras-target", "ok", start, project, map[string]any{"name": fullName, "target": path, "action": "remove"}, "")
	writeJSON(w, map[string]any{"success": true, "name": fullName, "target": path})
}

// editTargetProjectExtra — PUT /api/extras/{name}/targets for a project extra.
// A new folder or file name clears the old place and syncs the extra.
func (s *Server) editTargetProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName, path string, next config.ExtraTargetConfig) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var unavailable *config.SharedFileUnavailable
	res, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Extra: name, Prune: true}, projects.ReplaceTarget(name, path, next), &unavailable)
	if err != nil {
		writeProjectExtraError(w, err, next.Path)
		return
	}
	stored, _ := projects.FolderPath(res.Folder, next.Path)
	resp := map[string]any{"success": true, "name": fullName, "target": stored}
	status, msg := "ok", ""
	if res.Moved && unavailable != nil {
		resp["error_code"] = "shared_unavailable"
		resp["warning"] = unavailable.Error()
	} else if res.Moved {
		resp["pruned"] = len(res.Detach.Removed)
		results := s.syncExtras(fullName, false, false)
		resp["extras"] = results
		status, _ = extrasSyncStatus(results)
	}
	s.logProjectExtra("extras-target", status, start, project, map[string]any{"name": fullName, "target": stored, "from": path, "action": "edit"}, msg)
	writeJSON(w, resp)
}

// renameProjectExtra — PATCH /api/extras/{name} for a project extra: rename
// only. The new name is bare or prefixed with the same project. Nothing moves
// on disk.
func (s *Server) renameProjectExtra(w http.ResponseWriter, r *http.Request, start time.Time, fullName, newName string, source *string) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	if source != nil {
		writeError(w, http.StatusBadRequest, "the source of a project extra cannot be changed here; edit it in config.yaml")
		return
	}
	if p, bare, ok := config.SplitProjectTarget(newName); ok {
		if p != project {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("an extra cannot move to project %s; rename it within %s", p, project))
			return
		}
		newName = bare
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if newName == "" || newName == name {
		if _, _, err := s.lookupProjectExtra(project, name); err != nil {
			writeProjectExtraError(w, err, "")
			return
		}
		writeJSON(w, map[string]any{"success": true, "name": fullName})
		return
	}
	if _, err := s.editProjectExtras(r.Context(), project, projects.ExtrasOptions{Extra: newName}, projects.RenameExtra(name, newName)); err != nil {
		writeProjectExtraError(w, err, "")
		return
	}
	full := config.ProjectTargetName(project, newName)
	s.logProjectExtra("extras-edit", "ok", start, project, map[string]any{"name": full, "from": fullName}, "")
	writeJSON(w, map[string]any{"success": true, "name": full})
}

// previewProjectExtra — POST /api/extras/{name}/preview for a project extra.
func (s *Server) previewProjectExtra(w http.ResponseWriter, fullName string, include, exclude []string) {
	project, name, _ := config.SplitProjectTarget(fullName)
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, errProjectMode)
		return
	}
	s.mu.RLock()
	_, extra, err := projects.LookupExtra(s.cfg, project, name)
	s.mu.RUnlock()
	if err != nil {
		writeProjectExtraError(w, err, "")
		return
	}
	files, err := syncpkg.DiscoverExtraFiles(extra.Source)
	if err != nil {
		writeError(w, http.StatusBadRequest, "source not readable: "+err.Error())
		return
	}
	writeJSON(w, map[string]any{
		"files":     syncpkg.PreviewExtraFilter(files, include, exclude),
		"unmatched": syncpkg.UnmatchedIncludes(files, include),
	})
}

// projectFolders maps each project's effective name to its folder, for the
// listing's rel_path. Callers must hold s.mu.
func (s *Server) projectFolders() map[string]string {
	folders := map[string]string{}
	for root, p := range s.cfg.Projects {
		folders[p.ProjectName(root)] = config.ExpandPath(root)
	}
	return folders
}

// relToFolder returns path relative to folder, "." for the folder itself.
func relToFolder(folder, path string) string {
	rel, err := filepath.Rel(folder, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}
