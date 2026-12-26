package server

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"skillshare/internal/memory"
)

func (s *Server) handleMemoryRecall(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := memory.DefaultRecallLimit
	var err error
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
	}
	if err != nil {
		writeMemoryError(w, errors.New("invalid limit"))
		return
	}
	history, err := memoryBool(r, "include_superseded")
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	hits, err := memory.Recall(root, q.Get("query"), limit, history)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, map[string]any{"hits": hits})
}

func memoryBool(r *http.Request, key string) (bool, error) {
	if !r.URL.Query().Has(key) {
		return false, nil
	}
	return strconv.ParseBool(r.URL.Query().Get(key))
}

func (s *Server) memoryToolsRoot() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.memoryRoot()
}

func (s *Server) handleMemoryDoctor(w http.ResponseWriter, r *http.Request) {
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	findings, err := memory.Doctor(root)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, map[string]any{"findings": findings})
}

func (s *Server) handleMemoryBrief(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	budget := memory.DefaultBriefBudget
	var err error
	if q.Has("budget") {
		budget, err = strconv.Atoi(q.Get("budget"))
	}
	if err != nil {
		writeMemoryError(w, errors.New("invalid budget"))
		return
	}
	handoffs, err := memoryBool(r, "handoffs")
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	if handoffs && !s.requireHandoffProject(w) {
		return
	}
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	result, err := memory.Brief(root, s.projectRoot, q.Get("query"), budget, handoffs)
	if err != nil {
		var pins *memory.PinBudgetError
		if errors.As(err, &pins) {
			writeCodedError(w, http.StatusBadRequest, "memory_brief_pins_over_budget", err.Error(), map[string]string{"chars": strconv.Itoa(pins.Chars), "budget": strconv.Itoa(budget)})
			return
		}
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, result)
}

func (s *Server) requireHandoffProject(w http.ResponseWriter) bool {
	if s.IsProjectMode() {
		return true
	}
	writeCodedError(w, http.StatusBadRequest, "memory_handoff_project_only", "handoffs require project mode", map[string]string{})
	return false
}

func (s *Server) handleMemoryHandoffs(w http.ResponseWriter, r *http.Request) {
	if !s.requireHandoffProject(w) {
		return
	}
	list, err := memory.ListHandoffs(s.projectRoot)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, list)
}

func (s *Server) handleMemoryHandoffWrite(w http.ResponseWriter, r *http.Request) {
	if !s.requireHandoffProject(w) {
		return
	}
	start := time.Now()
	var req memory.HandoffRequest
	if err := decodeJSON(w, r, &req, 6*memory.MaxNoteBytes); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	var result memory.Handoff
	var err error
	switch req.Action {
	case "preview":
		req.Action = "create"
		result, err = memory.PreviewHandoff(s.projectRoot, req)
	case "create", "claim", "complete":
		result, err = memory.UpdateHandoff(s.projectRoot, req)
		status := "ok"
		if err != nil {
			status = "error"
		}
		s.writeOpsLog("memory-handoff", status, start, map[string]any{"action": req.Action, "scope": "ui"}, "")
	default:
		err = errors.New("unknown handoff action")
	}
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, result)
}
