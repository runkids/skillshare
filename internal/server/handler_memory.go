package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"time"

	"skillshare/internal/memory"
)

// memoryRoot uses the same extra source resolution as CLI global/project mode.
// Callers hold s.mu.
func (s *Server) memoryRoot() (string, error) {
	if s.IsProjectMode() {
		return memory.ProjectRoot(s.projectCfg, s.projectRoot)
	}
	return memory.GlobalRoot(s.cfg)
}

func writeMemoryError(w http.ResponseWriter, err error) {
	status, code := http.StatusBadRequest, "memory_invalid"
	switch {
	case errors.Is(err, memory.ErrSecret):
		code = "memory_secret"
	case errors.Is(err, memory.ErrSecretProject):
		code = "memory_secret_project"
	case errors.Is(err, context.DeadlineExceeded):
		status, code = http.StatusServiceUnavailable, "memory_busy"
	case errors.Is(err, memory.ErrConflict):
		status, code = http.StatusConflict, "memory_conflict"
	case errors.Is(err, memory.ErrAlreadyArchived), errors.Is(err, memory.ErrNotArchived):
		status, code = http.StatusConflict, "memory_archive_state"
	case errors.Is(err, memory.ErrArchiveKept):
		code = "memory_archive_kept"
	case errors.Is(err, memory.ErrFrontmatter):
		status, code = http.StatusConflict, "memory_frontmatter"
	case errors.Is(err, memory.ErrIndexConflict):
		status, code = http.StatusConflict, "memory_index_conflict"
	case errors.Is(err, memory.ErrNoIndex):
		code = "memory_no_index"
	case errors.Is(err, memory.ErrReviewDate):
		code = "memory_review_date"
	case errors.Is(err, memory.ErrReviewLater):
		code = "memory_review_later"
	case errors.Is(err, memory.ErrRetired):
		status, code = http.StatusConflict, "memory_retired"
	case errors.Is(err, memory.ErrNoProperties):
		code = "memory_no_properties"
	case errors.Is(err, memory.ErrReplacement):
		code = "memory_replacement"
	case memory.LogCode(err) != "":
		status, code = http.StatusConflict, "memory_log_"+memory.LogCode(err)
	case errors.Is(err, os.ErrExist):
		status, code = http.StatusConflict, "memory_destination_exists"
	case os.IsNotExist(err):
		status, code = http.StatusNotFound, "memory_not_found"
	}
	writeCodedError(w, status, code, memory.SafeError(err).Error(), map[string]string{})
}

func (s *Server) handleMemoryNotes(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	notes, all, err := memory.ListWithReplacements(root, r.URL.Query().Get("search"))
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	_, initialized, _ := memory.Extra(s.extrasConfig())
	initialized = initialized && memory.Ready(all)
	writeJSON(w, map[string]any{"root": root, "root_label": memory.PathLabel(root, s.projectRoot), "initialized": initialized, "notes": notes, "instructions": s.memoryInstructionsByMode(root), "index": memory.InspectIndex(root, all)})
}

func (s *Server) handleMemoryRecent(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	result, err := memory.Recent(root)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	_, configured, _ := memory.Extra(s.extrasConfig())
	result.Initialized = result.Initialized && configured
	writeJSON(w, result)
}

func (s *Server) handleMemoryIndex(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		DryRun  bool   `json:"dry_run"`
		Token   string `json:"token"`
		Path    string `json:"path"`
		Version string `json:"version"`
	}
	if err := decodeJSON(w, r, &body, 4096); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	plan, err := memory.PlanIndexLink(root, body.Path, body.Version)
	if err == nil && body.Token != "" && body.Token != plan.Token {
		err = memory.ErrConflict
	}
	if body.DryRun {
		if err != nil {
			writeMemoryError(w, err)
			return
		}
		writeJSON(w, plan)
		return
	}
	var note memory.Note
	if err == nil {
		note, err = memory.Write(root, plan.Path, plan.After, body.Version)
	}
	if err != nil {
		s.writeMemoryLog("memory-index", "error", start, map[string]any{"path": body.Path, "scope": "ui"}, err.Error())
		writeMemoryError(w, err)
		return
	}
	s.writeMemoryLog("memory-index", "ok", start, map[string]any{"path": body.Path, "scope": "ui"}, "")
	writeJSON(w, note)
}

func (s *Server) handleMemoryInit(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		// Log also starts log.md in a folder that is in use, as init --log does.
		Log bool `json:"log"`
	}
	if err := decodeJSON(w, r, &body, 4096); err != nil && !errors.Is(err, io.EOF) {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.memoryRoot()
	defer func() {
		status, msg := "ok", ""
		if err != nil {
			status, msg = "error", err.Error()
		}
		s.writeMemoryLog("memory-init", status, start, map[string]any{"scope": "ui"}, msg)
	}()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	if err = memory.Init(root, body.Log); err != nil {
		writeMemoryError(w, err)
		return
	}
	extra, found, err := memory.Extra(s.extrasConfig())
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	if !found {
		extras := s.sharedExtras()
		prev := *extras
		*extras = append(slices.Clone(prev), extra)
		if err = s.saveConfig(); err != nil {
			*extras = prev
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, map[string]any{"success": true, "root": root})
}

func (s *Server) handleMemoryContent(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	note, err := memory.Read(root, r.URL.Query().Get("path"))
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, note)
}

func (s *Server) handleMemoryWrite(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Path    string `json:"path"`
		Content string `json:"content"`
		Version string `json:"version"`
		// Repair marks a change the dashboard worked out, not one the user wrote.
		Repair bool `json:"repair"`
	}
	if err := decodeJSON(w, r, &body, 6*memory.MaxNoteBytes+4096); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	var note memory.Note
	if body.Repair {
		err = memory.RefuseRepair(root, body.Path)
	}
	if err == nil {
		note, err = memory.Write(root, body.Path, body.Content, body.Version)
	}
	if err != nil {
		s.writeMemoryLog("memory-write", "error", start, map[string]any{"path": body.Path, "scope": "ui"}, err.Error())
		writeMemoryError(w, err)
		return
	}
	s.writeMemoryLog("memory-write", "ok", start, map[string]any{"path": body.Path, "scope": "ui"}, "")
	writeJSON(w, note)
}

func (s *Server) handleMemoryDelete(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Path    string `json:"path"`
		Version string `json:"version"`
	}
	if err := decodeJSON(w, r, &body, 4096); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	deleted, err := memory.Delete(root, body.Path, body.Version)
	if err != nil {
		s.writeMemoryLog("memory-delete", "error", start, map[string]any{"path": body.Path, "scope": "ui"}, err.Error())
		writeMemoryError(w, err)
		return
	}
	s.writeMemoryLog("memory-delete", "ok", start, map[string]any{"path": body.Path, "scope": "ui"}, "")
	answer := map[string]any{"success": true, "path": body.Path}
	if deleted.LogError != "" {
		answer["log_error"], answer["log_code"] = deleted.LogError, deleted.LogCode
	}
	writeJSON(w, answer)
}
