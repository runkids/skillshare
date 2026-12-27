package server

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/install"
)

// handleAuditAccept — POST /api/audit/accept
// Accepts one finding of one skill or agent, or with accepted: false takes the
// acceptance back. path is the scanTarget and key the acceptKey of a scan. The
// resource is scanned again, so a finding that has changed since is refused.
func (s *Server) handleAuditAccept(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Kind     string `json:"kind"`
		Path     string `json:"path"`
		Key      string `json:"key"`
		Accepted *bool  `json:"accepted"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeCodedError(w, http.StatusBadRequest, "invalid_body", "invalid JSON body", nil)
		}
		return
	}
	if (body.Kind != "skill" && body.Kind != "agent") || body.Path == "" || body.Key == "" || body.Accepted == nil {
		writeCodedError(w, http.StatusBadRequest, "invalid_body", "kind (skill or agent), path, key and accepted are required", nil)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	walk := s.skillsWalk()
	source := s.cfg.EffectiveSkillsSource()
	discover := func() ([]skillEntry, error) { return discoverAuditSkills(source, walk) }
	if body.Kind == "agent" {
		source = s.agentsSource()
		discover = func() ([]skillEntry, error) { return discoverAuditAgents(source) }
	}
	entries, err := discover()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	at := slices.IndexFunc(entries, func(e skillEntry) bool { return e.path == body.Path })
	if at < 0 {
		writeCodedError(w, http.StatusNotFound, "not_found", body.Kind+" not found: "+body.Path, nil)
		return
	}
	entry := entries[at]
	input := audit.SkillInput{Name: entry.name, Path: entry.path, IsFile: body.Kind == "agent"}
	scanned := audit.ParallelScan([]audit.SkillInput{input}, s.projectRoot, nil, nil, walk.Follow)[0]
	if scanned.Err != nil {
		writeError(w, http.StatusInternalServerError, scanned.Err.Error())
		return
	}
	found := slices.IndexFunc(scanned.Result.Findings, func(f audit.Finding) bool { return audit.AcceptKey(f) == body.Key })
	if found < 0 {
		writeCodedError(w, http.StatusConflict, "finding_changed", "this finding is no longer there; scan again", nil)
		return
	}
	finding := scanned.Result.Findings[found]

	command, change := "audit-accept", install.AcceptFinding
	if !*body.Accepted {
		command, change = "audit-revoke", install.RevokeFinding
	} else if !audit.CanAccept(finding) {
		writeCodedError(w, http.StatusBadRequest, "not_acceptable", finding.RuleID+" findings cannot be accepted", nil)
		return
	}
	args := map[string]any{"name": entry.name, "kind": body.Kind, "summary": finding.RuleID + " in " + finding.File, "scope": "ui"}
	if err := change(source, entry.path, finding); err != nil {
		s.writeOpsLog(command, "error", start, args, err.Error())
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}
	// A request that was already waiting for the lock saves the stores loaded
	// before this change. Both, since skills and agents may share one folder.
	if st, err := install.LoadMetadata(s.cfg.EffectiveSkillsSource()); err == nil {
		s.skillsStore = st
	}
	if st, err := install.LoadMetadata(s.agentsSource()); err == nil {
		s.agentsStore = st
	}
	s.writeOpsLog(command, "ok", start, args, "")
	writeJSON(w, map[string]any{"success": true})
}
