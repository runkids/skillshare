package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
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
	var history memory.History
	if history.Superseded, err = memoryBool(r, "include_superseded"); err == nil {
		history.Archived, err = memoryBool(r, "include_archived")
	}
	if err == nil {
		history.Skipped, err = memoryBool(r, "include_skipped")
	}
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	results, err := memory.Recall(root, q.Get("query"), limit, history)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, results)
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
	findings, err := memory.Doctor(root, s.projectRoot)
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
	root, err := s.memoryToolsRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	result, err := memory.Brief(root, s.projectRoot, q.Get("query"), budget, handoffs, q["exclude"]...)
	if err != nil {
		var pins *memory.PinBudgetError
		if errors.As(err, &pins) {
			writeCodedError(w, http.StatusBadRequest, "memory_brief_pins_over_budget", err.Error(), map[string]string{"index": pins.Index, "chars": strconv.Itoa(pins.Chars), "budget": strconv.Itoa(budget)})
			return
		}
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, result)
}

func (s *Server) handleMemoryHandoffs(w http.ResponseWriter, r *http.Request) {
	list, err := memory.ListHandoffs(s.projectRoot)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, list)
}

func (s *Server) handleMemoryHandoffWrite(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req struct {
		memory.HandoffRequest
		Project json.RawMessage `json:"project"`
	}
	if err := decodeJSON(w, r, &req, 6*memory.MaxNoteBytes); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	var project string
	if req.Project != nil && (s.projectRoot != "" || json.Unmarshal(req.Project, &project) != nil || project == "" || (req.Action != "claim" && req.Action != "complete" && req.Action != "delete")) {
		writeCodedError(w, 400, "memory_invalid_project", "invalid project selector", map[string]string{})
		return
	}
	var result memory.Handoff
	var err error
	switch req.Action {
	case "preview":
		req.Action = "create"
		result, err = memory.PreviewHandoff(s.projectRoot, req.HandoffRequest)
	case "create", "claim", "complete", "delete":
		if req.Project != nil {
			result, err = memory.UpdateListedHandoff(project, req.HandoffRequest)
		} else {
			result, err = memory.UpdateHandoff(s.projectRoot, req.HandoffRequest)
		}
		status := "ok"
		if err != nil {
			status = "error"
		}
		args := map[string]any{"action": req.Action, "scope": "ui", "id": req.ID}
		if err == nil {
			args["store"] = filepath.Base(filepath.Dir(result.Path))
		}
		s.writeMemoryLog("memory-handoff", status, start, args, "")
	default:
		err = errors.New("unknown handoff action")
	}
	if errors.Is(err, memory.ErrHandoffActive) {
		writeCodedError(w, 409, "memory_handoff_active", err.Error(), map[string]string{})
		return
	}
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	if req.Action == "delete" {
		writeJSON(w, result.Deletion())
		return
	}
	writeJSON(w, result)
}
