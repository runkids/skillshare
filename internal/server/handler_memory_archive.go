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
			s.writeOpsLog(op, "error", start, args, err.Error())
			writeMemoryError(w, err)
			return
		}
		s.writeOpsLog(op, "ok", start, args, "")
		writeJSON(w, note)
	}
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
