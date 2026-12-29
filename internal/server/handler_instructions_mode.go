package server

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/instructions"
	syncpkg "skillshare/internal/sync"
)

// sharedInstructionsModes are the modes a shared instruction file can reach a
// target with. import needs a target that follows @path lines; prepend and
// append write the content in a managed block for targets that do not.
var sharedInstructionsModes = []string{"import", "prepend", "append", "symlink", "copy"}

// checkSharedMode answers 400 and returns false when a shared file cannot
// reach a target with mode here.
func checkSharedMode(w http.ResponseWriter, mode string) bool {
	if !slices.Contains(sharedInstructionsModes, mode) {
		writeCodedError(w, http.StatusBadRequest, "instructions_invalid_mode", "mode must be import, prepend, append, symlink, or copy", map[string]string{"mode": mode})
		return false
	}
	if mode == "symlink" && !syncpkg.CanCreateFileLink() {
		writeCodedError(w, http.StatusBadRequest, "instructions_file_links_unavailable", "file links need Windows Developer Mode; use copy", map[string]string{})
		return false
	}
	return true
}

type sharedModeRequest struct {
	Mode   string `json:"mode"`
	DryRun bool   `json:"dry_run"`
	Token  string `json:"token"`
}

// handlePutSharedInstructionsMode — PUT /api/instructions/{name}/targets/{target}/mode
// Changes how one attached target gets the shared file and syncs it again. The
// restore point recorded when the target was first attached stays.
// A dry run returns the reviewed file change. Writes return sync warnings.
func (s *Server) handlePutSharedInstructionsMode(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name, target := r.PathValue("name"), r.PathValue("target")
	var body sharedModeRequest
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeCodedError(w, http.StatusBadRequest, "instructions_invalid_json", "invalid JSON body", map[string]string{})
		}
		return
	}
	if !checkSharedMode(w, body.Mode) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	it, found, ok := s.resolveTargetInstructions(target, true)
	if !found {
		writeCodedError(w, http.StatusNotFound, "instructions_target_not_found", "target not found: "+target, map[string]string{"target": target})
		return
	}
	if !ok {
		writeCodedError(w, http.StatusBadRequest, "instructions_no_file", target+" has no instruction file", map[string]string{"target": target})
		return
	}
	reader := cmp.Or(it.NoImport, target)
	if err := config.ValidateImportMode(body.Mode, reader, it.Import); err != nil {
		writeCodedError(w, http.StatusBadRequest, "instructions_import_unavailable", err.Error(), map[string]string{"target": reader})
		return
	}
	res := s.instructionsResolver()
	i, j := instructions.Find(s.cfg.Extras, name, it.Path, res)
	if i == -1 {
		writeCodedError(w, http.StatusNotFound, "instructions_shared_not_found", "shared instruction file not found: "+name, map[string]string{"name": name})
		return
	}
	if j == -1 {
		writeCodedError(w, http.StatusNotFound, "instructions_not_attached", name+" is not attached to "+target, map[string]string{"name": name, "target": target})
		return
	}

	s.setSharedTargetMode(w, start, i, j, body, target, "instructions_target_directory",
		map[string]any{"name": name, "target": target, "mode": body.Mode, "scope": "ui"})
}

// setSharedTargetMode switches the j-th target of the i-th extra to mode,
// syncs it again and saves the config; a failure leaves the mode as it was.
// label identifies the target or location in a preview. Callers must hold s.mu.
func (s *Server) setSharedTargetMode(w http.ResponseWriter, start time.Time, i, j int, body sharedModeRequest, label, dirCode string, args map[string]any) {
	res := s.instructionsResolver()
	extras := *s.sharedExtras()
	mode := body.Mode
	tc := &extras[i].Targets[j]
	prev := tc.Mode
	planned := slices.Clone(extras)
	planned[i].Targets = slices.Clone(extras[i].Targets)
	planned[i].Targets[j].Mode = mode
	next := instructions.ExtraFile(planned[i], j, res)
	validationErr := config.ValidateExtraConnections(planned, res.SourceDir, res.TargetDir, extras[i].Name)
	if validationErr == nil && mode == "import" {
		*s.sharedExtras() = planned
		validationErr = s.validateSharedExtras(extras[i].Name)
		*s.sharedExtras() = extras
	}
	if validationErr != nil {
		if _, location := args["path"]; location {
			label = next.Target
		}
		if !writeExtraTargetConflict(w, validationErr, label) {
			writeCodedError(w, http.StatusBadRequest, "instructions_mode_failed", validationErr.Error(), map[string]string{"detail": validationErr.Error()})
		}
		return
	}
	if body.DryRun || body.Token != "" {
		changes := []instructionChange{}
		if prev != mode {
			change, err := currentInstruction(label, next.Target)
			if err == nil {
				change.Edited = syncpkg.ExtraFileStatus(instructions.ExtraFile(extras[i], j, res)) == "modified"
				err = change.preview(next, s.projectRoot, false)
			}
			if err != nil {
				if body.Token != "" && !body.DryRun {
					writeInstructionPreviewStale(w)
					return
				}
				writeCodedError(w, 400, "instructions_mode_failed", err.Error(), map[string]string{"detail": err.Error()})
				return
			}
			changes = append(changes, change)
		}
		if !reviewInstructionPlan(w, body.DryRun, body.Token, changes, []any{"mode", args, extras[i], next.Source}) {
			return
		}
	}
	if prev == mode {
		writeJSON(w, map[string]any{"success": true, "warnings": []syncpkg.FileWarning{}})
		return
	}
	args["from"] = tc.Mode
	fail := func(err error) {
		s.writeOpsLog("instructions-mode", "error", start, args, err.Error())
		writeCodedError(w, http.StatusInternalServerError, "instructions_mode_failed", err.Error(), map[string]string{"detail": err.Error()})
	}
	result, err := syncpkg.SyncExtraFile(next, false, s.projectRoot)
	if err != nil {
		fail(err)
		return
	}
	if result.Skipped > 0 {
		diagnostic := strings.Join(result.Warnings, "; ")
		s.writeOpsLog("instructions-mode", "error", start, args, diagnostic)
		writeCodedError(w, http.StatusConflict, dirCode, diagnostic, map[string]string{"path": next.Target})
		return
	}
	tc.Mode = mode
	if err := s.saveAndReloadConfig(); err != nil {
		fail(err)
		return
	}
	s.writeOpsLog("instructions-mode", "ok", start, args, "")
	warnings := append([]syncpkg.FileWarning{}, result.FileWarnings...)
	writeJSON(w, map[string]any{"success": true, "warnings": warnings})
}

// writeExtraTargetConflict preserves a structured conflict for UI callers.
func writeExtraTargetConflict(w http.ResponseWriter, err error, target string) bool {
	var conflict *config.ExtraTargetConflict
	if !errors.As(err, &conflict) {
		return false
	}
	writeCodedError(w, http.StatusConflict, "instructions_target_held", err.Error(), map[string]string{"name": conflict.Name, "target": target})
	return true
}

type sharedRestorePreview struct {
	Kind       string     `json:"kind"`
	Path       string     `json:"path"`
	Content    string     `json:"content"`           // file after restore (kind content)
	Current    string     `json:"current"`           // file now
	LinkTo     string     `json:"link_to,omitempty"` // kind link
	RecordedAt *time.Time `json:"recorded_at,omitempty"`
	// Drift: edits made after attaching are backed up, not restored.
	Drift bool `json:"drift"`
}

// handleSharedInstructionsRestorePreview — GET /api/instructions/{name}/restore-preview?target=X
// Shows what restoring one target puts back, read from the record made when
// the target was attached (see sync.RestoreExtraTarget).
func (s *Server) handleSharedInstructionsRestorePreview(w http.ResponseWriter, r *http.Request) {
	name, target := r.PathValue("name"), r.URL.Query().Get("target")
	if target == "" {
		writeCodedError(w, http.StatusBadRequest, "instructions_target_required", "target is required", map[string]string{})
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, found, ok := s.targetInstructions(target)
	if !found {
		writeCodedError(w, http.StatusNotFound, "instructions_target_not_found", "target not found: "+target, map[string]string{"target": target})
		return
	}
	if !ok {
		writeCodedError(w, http.StatusBadRequest, "instructions_no_file", target+" has no instruction file", map[string]string{"target": target})
		return
	}
	res := s.instructionsResolver()
	i, j := instructions.Find(s.cfg.Extras, name, it.Path, res)
	if j == -1 {
		writeCodedError(w, http.StatusNotFound, "instructions_not_attached", name+" is not attached to "+target, map[string]string{"name": name, "target": target})
		return
	}
	f := instructions.ExtraFile(s.cfg.Extras[i], j, res)
	writeRestorePreview(w, name, f)
}

func writeRestorePreview(w http.ResponseWriter, name string, f syncpkg.ExtraFile) {
	sp, err := syncpkg.PreviewDetach(f, nil)
	if err != nil {
		writeCodedError(w, http.StatusBadRequest, "instructions_restore_failed", err.Error(), map[string]string{"name": name, "detail": err.Error()})
		return
	}
	current, _ := readLimited(f.Target)
	p := sharedRestorePreview{Kind: sp.Kind, Path: f.Target, Content: sp.Content, Current: string(current), LinkTo: sp.LinkTo, Drift: sp.Drift}
	if !sp.RecordedAt.IsZero() {
		p.RecordedAt = &sp.RecordedAt
	}
	writeJSON(w, p)
}
