package server

import (
	"net/http"

	"skillshare/internal/install"
)

// handleMCPChanges shows the server entries a sync writes into one Agent file,
// with credentials hidden. project picks Claude Code's off list for that project.
func (s *Server) handleMCPChanges(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	s.mu.RLock()
	p, err := s.mcpService().Preview()
	s.mu.RUnlock()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeFileChanges(w, path, p.EntryChanges(path, r.URL.Query().Get("project")))
}

// handleHooksChanges shows the hooks a sync writes into one Agent file, with
// credentials hidden.
func (s *Server) handleHooksChanges(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	s.mu.RLock()
	p, err := s.hooksService().Preview()
	s.mu.RUnlock()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeFileChanges(w, path, p.FileChanges(path))
}

// writeFileChanges answers in /api/diff/changes's shape: the one file as the one target.
func writeFileChanges(w http.ResponseWriter, path string, files []install.FileChange) {
	writeJSON(w, map[string]any{"groups": []diffChangeGroup{{Targets: []string{path}, Files: files}}})
}
