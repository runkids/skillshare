package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"skillshare/internal/memory"
	syncpkg "skillshare/internal/sync"
)

func (s *Server) handleFileRetention(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Method != http.MethodPut {
		s.mu.RLock()
		defer s.mu.RUnlock()
		limits, err := syncpkg.ReadFileRetention()
		if err != nil {
			writeFileBackupError(w, "", err)
			return
		}
		writeJSON(w, limits)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.IsProjectMode() {
		writeBackupError(w, 403, "file_retention_global_only", "change file retention in global mode", nil)
		return
	}
	var data json.RawMessage
	if err := decodeJSON(w, r, &data, 64*1024); errors.Is(err, errBodyTooLarge) {
		return
	}
	limits, err := syncpkg.ParseFileRetention(data)
	if err != nil {
		writeBackupError(w, 400, "file_retention_invalid", err.Error(), nil)
		return
	}
	args := map[string]any{"action": "file-retention", "scope": "ui", "limits": limits}
	if err = syncpkg.SaveFileRetention(limits); err != nil {
		s.writeOpsLog("backup", "error", start, args, "could not save file retention")
		writeFileBackupError(w, "", err)
		return
	}
	s.writeOpsLog("backup", "ok", start, args, "")
	writeJSON(w, limits)
}

func (s *Server) handleFileCleanup(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var req syncpkg.CleanupRequest
	if err := decodeJSON(w, r, &req, 64*1024); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeBackupError(w, 400, "file_cleanup_invalid", "invalid JSON body", nil)
		}
		return
	}
	if req.Token == "" {
		s.mu.RLock()
		defer s.mu.RUnlock()
	} else {
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	if req.Path != "" {
		path, ok := s.fileBackupPath(w, req.Path)
		if !ok {
			return
		}
		req.Path = path
	}
	plan, err := syncpkg.CleanupFiles(req, s.fileBackupInScope)
	args := map[string]any{"action": "file-cleanup", "scope": "ui"}
	if err != nil {
		if req.Token != "" {
			args["versions"], args["bytes"] = len(plan.Items), plan.Bytes
			s.writeOpsLog("backup", "error", start, args, "file cleanup did not finish")
		}
		switch {
		case errors.Is(err, syncpkg.ErrCleanupInvalid):
			writeBackupError(w, 400, "file_cleanup_invalid", err.Error(), nil)
		case errors.Is(err, syncpkg.ErrBackupChanged):
			writeBackupError(w, 409, "file_backup_changed", err.Error(), nil)
		default:
			writeFileBackupError(w, req.Path, err)
		}
		return
	}
	if req.Token != "" {
		args["mode"], args["versions"], args["bytes"] = req.Action, len(plan.Items), plan.Bytes
		s.writeOpsLog("backup", "ok", start, args, "")
	}
	for i := range plan.Items {
		plan.Items[i].Path = memory.Loggable(plan.Items[i].Path)
	}
	writeJSON(w, plan)
}
