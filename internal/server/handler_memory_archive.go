package server

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"skillshare/internal/memory"
)

// handleMemoryArchive archives a note, or restores it when the route says so.
func (s *Server) handleMemoryArchive(restore bool) http.HandlerFunc {
	op := "memory-archive"
	if restore {
		op = "memory-restore"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var body struct {
			Path    string `json:"path"`
			Reason  string `json:"reason"`
			Version string `json:"version"`
		}
		if err := decodeJSON(w, r, &body, 8192); err != nil {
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
		if restore {
			note, err = memory.Restore(root, body.Path, body.Version)
		} else {
			note, err = memory.Archive(root, body.Path, body.Reason, body.Version, time.Now())
		}
		args := map[string]any{"path": body.Path, "scope": "ui"}
		if err != nil {
			s.writeMemoryLog(op, "error", start, args, err.Error())
			writeMemoryError(w, err)
			return
		}
		s.writeMemoryLog(op, "ok", start, args, "")
		writeJSON(w, note)
	}
}

// handleMemoryReviewPlan returns the text of a note with its review keys
// changed. It reads and writes no file; saving goes through the note itself.
func (s *Server) handleMemoryReviewPlan(w http.ResponseWriter, r *http.Request) {
	var body struct {
		memory.ReviewPlan
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &body, 6*memory.MaxNoteBytes+4096); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	content, err := memory.PlanReview(body.Content, body.ReviewPlan, time.Now())
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, map[string]string{"content": content})
}

// handleMemoryMetadataPlan answers with the text a note would have; it writes
// nothing. The draft comes with the request, so unsaved words are kept.
func (s *Server) handleMemoryMetadataPlan(w http.ResponseWriter, r *http.Request) {
	var body struct {
		memory.Properties
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := decodeJSON(w, r, &body, 6*memory.MaxNoteBytes+64<<10); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	content, err := memory.PlanProperties(root, body.Path, body.Content, body.Properties, time.Now())
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, struct {
		Content string `json:"content"`
		memory.PropertyState
	}{content, memory.ReadProperties(body.Path, content)})
}

func (s *Server) handleMemoryRecap(w http.ResponseWriter, r *http.Request) {
	days := memory.DefaultRecapDays
	if q := r.URL.Query(); q.Has("days") {
		var err error
		if days, err = strconv.Atoi(q.Get("days")); err != nil {
			writeMemoryError(w, errors.New("invalid days"))
			return
		}
	}
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	report, err := memory.Recap(root, s.projectRoot, days, time.Now())
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, report)
}
