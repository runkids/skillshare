package server

import (
	"net/http"

	"skillshare/internal/memory"
)

// handleMemoryGraph returns which note links to which, and which ones are retired. The notes themselves are
// in the list, which the page already has.
func (s *Server) handleMemoryGraph(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	root, err := s.memoryRoot()
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	graph, err := memory.ReadGraph(root)
	if err != nil {
		writeMemoryError(w, err)
		return
	}
	writeJSON(w, graph)
}
