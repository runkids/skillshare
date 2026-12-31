package server

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"skillshare/internal/filepreview"
	"skillshare/internal/hooks"
)

// handleHooksNativeList lists every hook in the Agents' own files and who wrote it.
func (s *Server) handleHooksNativeList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list, err := s.hooksService().NativeHooks()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, list)
}

// handleHooksNativeSeen records the unmanaged hooks shown now, so later ones are new.
func (s *Server) handleHooksNativeSeen(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	err := s.hooksService().MarkSeen()
	s.writeOpsLog("hooks seen", opStatus(err), start, map[string]any{"scope": "ui"}, "")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleHooksNativeFile returns the text of a script a listed hook runs.
func (s *Server) handleHooksNativeFile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := s.hooksService().HookFileText(body.ID, body.Path)
	switch {
	case errors.Is(err, hooks.ErrNoHookFile):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, filepreview.ErrTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		text := utf8.Valid(data)
		if !text {
			data = nil
		}
		writeJSON(w, map[string]any{"content": string(data), "binary": !text})
	}
}

// handleHooksRuns counts the runs Claude recorded in the last seven days.
func (s *Server) handleHooksRuns(w http.ResponseWriter, r *http.Request) {
	// The first scan reads days of session files, so the lock is held only to read the config.
	s.mu.RLock()
	service := s.hooksService()
	s.mu.RUnlock()
	runs, err := service.Runs(&s.hookRuns, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, runs)
}
