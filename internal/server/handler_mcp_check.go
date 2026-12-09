package server

import (
	"errors"
	"net/http"
	"time"

	"skillshare/internal/mcp"
	"skillshare/internal/version"
)

// handleMCPCheck probes only when requested and records token counts, not tool pins.
func (s *Server) handleMCPCheck(w http.ResponseWriter, r *http.Request) {
	// Release s.mu before the lookups and probes: every other API request waits on it.
	s.mu.RLock()
	service := s.mcpService()
	s.mu.RUnlock()
	query := r.URL.Query()
	var root *string
	if values, ok := query["project"]; ok {
		value := values[0]
		root = &value
	}
	report, err := service.Check(mcp.CheckOptions{
		SkipDNS:       query.Get("dns") == "0",
		Live:          query.Get("live") == "1",
		Names:         query["name"],
		Root:          root,
		ClientVersion: version.Version,
	})
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, report)
}

func (s *Server) handleMCPCheckAccept(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string  `json:"name"`
		Project  *string `json:"project"`
		Revision string  `json:"revision"`
	}
	if !decodeMCPRequest(w, r, &body) {
		return
	}
	if body.Name == "" || body.Revision == "" {
		writeError(w, 400, "name and revision are required")
		return
	}
	s.mu.RLock()
	service := s.mcpService()
	s.mu.RUnlock()
	start := time.Now()
	report, err := service.Check(mcp.CheckOptions{Live: true, Names: []string{body.Name}, Root: body.Project, AcceptRevision: body.Revision, ClientVersion: version.Version})
	status := "ok"
	if err != nil {
		status = "error"
	}
	s.writeOpsLog("mcp check --accept-tools", status, start, map[string]any{"name": body.Name, "project": body.Project, "scope": "ui"}, "")
	if err != nil {
		writeError(w, checkAcceptStatus(err), err.Error())
		return
	}
	writeJSON(w, report)
}

// checkAcceptStatus answers 400 for a request naming no configured server, as the check does,
// and 409 for a review that no longer matches.
func checkAcceptStatus(err error) int {
	switch {
	case errors.Is(err, mcp.ErrStaleReview):
		return http.StatusConflict
	case errors.Is(err, mcp.ErrUnknownProject), errors.Is(err, mcp.ErrUnknownServer):
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// handleMCPCosts answers, per MCP target, what the synced servers' tool definitions cost as
// the last live check counted them, with the warn_mcp_tool_tokens budget. It probes nothing.
func (s *Server) handleMCPCosts(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	service := s.mcpService()
	budget := s.cfg.ContextBudget
	if s.IsProjectMode() && s.projectCfg != nil {
		budget = s.projectCfg.ContextBudget
	}
	s.mu.RUnlock()
	report, err := service.ToolCosts()
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, map[string]any{"budget": budget.MCPToolThreshold(), "groups": report.Groups})
}

// handleMCPProbe probes the server in the request, as the dashboard's form describes it
// before it is saved, the way ?live=1 probes a saved one. It saves and syncs nothing.
func (s *Server) handleMCPProbe(w http.ResponseWriter, r *http.Request) {
	var body mcpRequest
	if !decodeMCPRequest(w, r, &body) {
		return
	}
	if body.Mutation.Server == nil {
		writeError(w, 400, "server is required")
		return
	}
	s.mu.RLock()
	service, ok := s.mcpProjectService(w, body.Mutation.Project)
	s.mu.RUnlock()
	if !ok {
		return
	}
	// A project server starts in its root, as a live check of a saved one does.
	root := ""
	if body.Mutation.Project != "" {
		root = service.ProjectRoot
	}
	result, err := mcp.ProbeDraft(*body.Mutation.Server, root, mcp.CheckOptions{ClientVersion: version.Version})
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, result)
}
