package server

import (
	"net/http"
	"time"

	"skillshare/internal/bundle"
)

// bundleServiceSnapshot builds the service under s.mu.RLock and releases it,
// for reads that fetch a plugin source over the network.
func (s *Server) bundleServiceSnapshot() *bundle.Service {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.bundleService()
}

// bundleRequest is the dashboard's unpack request: the fields of
// `skillshare plugin unpack` without --force and --skip-audit, which are not
// offered here. AcceptAudit is "Add anyway" after the dashboard showed the
// findings, ConfirmMCP is Apply after Review showed how servers change what they
// run; Commit binds both to the commit that was shown.
type bundleRequest struct {
	Source    string                 `json:"source"`
	SourceRef string                 `json:"sourceRef,omitempty"`
	Plugin    string                 `json:"plugin,omitempty"`
	Name      string                 `json:"name,omitempty"`
	Into      string                 `json:"into,omitempty"`
	Skills    *bundle.SkillSelection `json:"skills,omitempty"`
	MCP       *bundle.MCPSelection   `json:"mcp,omitempty"`
	// AcceptAudit and ConfirmMCP hold for Commit only: the source must still be
	// at it, or have no commit when Commit is empty.
	AcceptAudit bool   `json:"acceptAudit,omitempty"`
	ConfirmMCP  bool   `json:"confirmMcp,omitempty"`
	Commit      string `json:"commit,omitempty"`
}

func (b bundleRequest) unpack(dryRun bool) bundle.UnpackRequest {
	return bundle.UnpackRequest{
		Source:    b.Source,
		SourceRef: b.SourceRef,
		Plugin:    b.Plugin,
		Name:      b.Name,
		Into:      b.Into,
		Skills:    b.Skills,
		MCP:       b.MCP,
		DryRun:    dryRun,
		// Accepting is held to the commit the findings were shown for, so it
		// cannot accept a commit nobody looked at. No commit fits only a source
		// without one.
		AcceptAudit: b.AcceptAudit,
		ConfirmMCP:  b.ConfirmMCP,
		Commit:      b.Commit,
		Reviewed:    b.AcceptAudit || b.ConfirmMCP,
	}
}

func (s *Server) handleBundleList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	items, err := s.bundleService().List()
	s.mu.RUnlock()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"bundles": items})
}

// handleBundleDiscover reads a plugin source. With bundle set (the dashboard
// editing that bundle), it also names the servers the bundle already owns, by
// the rule unpack uses, so they are not offered as names in use.
func (s *Server) handleBundleDiscover(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Source    string `json:"source"`
		SourceRef string `json:"sourceRef,omitempty"`
		Bundle    string `json:"bundle,omitempty"`
	}
	if !decodePluginRequest(w, r, &body) {
		return
	}
	svc := s.bundleServiceSnapshot()
	result, err := svc.Discover(r.Context(), body.Source, body.SourceRef)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	out := struct {
		*bundle.Discovery
		Owned []string `json:"owned,omitempty"`
	}{Discovery: result}
	if body.Bundle != "" {
		s.mu.RLock()
		out.Owned, err = s.ownedServers(svc, body.Bundle, result)
		s.mu.RUnlock()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, out)
}

// ownedServers names the servers of the bundle's plugin in d that the bundle owns.
// Caller holds s.mu.
func (s *Server) ownedServers(svc *bundle.Service, name string, d *bundle.Discovery) ([]string, error) {
	item, err := svc.Inspect(name)
	if err != nil {
		return nil, err
	}
	for _, p := range d.Plugins {
		if p.Name == item.Bundle.Plugin || (item.Bundle.Plugin == "" && len(d.Plugins) == 1) {
			return svc.OwnedServers(name, p)
		}
	}
	return nil, nil
}

// handleBundlePreview plans an unpack without writing. The audit runs only on
// apply, before anything is written, so a blocked skill shows up there.
func (s *Server) handleBundlePreview(w http.ResponseWriter, r *http.Request) {
	var body bundleRequest
	if !decodePluginRequest(w, r, &body) {
		return
	}
	result, err := s.bundleServiceSnapshot().Unpack(r.Context(), body.unpack(true))
	writeBundleOutcome(w, result, err)
}

func (s *Server) handleBundleApply(w http.ResponseWriter, r *http.Request) {
	var body bundleRequest
	if !decodePluginRequest(w, r, &body) {
		return
	}
	// Held through the write: unpack saves bundles: and mcp.servers in config.yaml,
	// which a handler saving the loaded config in between would put back.
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	result, err := s.bundleService().Unpack(r.Context(), body.unpack(false))
	s.logBundleOp("plugin unpack", body.Name, body.Plugin, start, err)
	s.reloadAfterBundleWrite(&err)
	writeBundleOutcome(w, result, err)
}

func (s *Server) handleBundleCheck(w http.ResponseWriter, r *http.Request) {
	results, err := s.bundleServiceSnapshot().Check(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{"results": results})
}

// handleBundleUpdate updates one bundle. After it stops, the dashboard shows the
// findings or the server changes and may send acceptAudit or confirmMcp with the
// commit they came from.
func (s *Server) handleBundleUpdate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var body struct {
		AcceptAudit bool   `json:"acceptAudit,omitempty"`
		ConfirmMCP  bool   `json:"confirmMcp,omitempty"`
		Commit      string `json:"commit,omitempty"`
	}
	if !decodePluginRequest(w, r, &body) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	results, err := s.bundleService().Update(r.Context(), bundle.UpdateOptions{
		Names:       []string{name},
		AcceptAudit: body.AcceptAudit,
		ConfirmMCP:  body.ConfirmMCP,
		Commit:      body.Commit,
		Reviewed:    body.AcceptAudit || body.ConfirmMCP,
	})
	s.logBundleOp("plugin update", name, "", start, err)
	s.reloadAfterBundleWrite(&err)
	var result *bundle.UpdateResult
	if len(results) > 0 {
		result = &results[0]
	}
	writeBundleOutcome(w, result, err)
}

func (s *Server) handleBundleRemove(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var body struct {
		DryRun bool `json:"dryRun,omitempty"`
	}
	if !decodePluginRequest(w, r, &body) {
		return
	}
	if body.DryRun {
		// Writes nothing, so it does not hold the lock that every other request waits on.
		result, err := s.bundleServiceSnapshot().Remove(name, true, false)
		writeBundleOutcome(w, result, err)
		return
	}
	release, err := s.lockProject(r.Context())
	if err != nil {
		writeLockError(w, err)
		return
	}
	defer release()
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	result, err := s.bundleService().Remove(name, false, false)
	s.logBundleOp("plugin remove", name, "", start, err)
	s.reloadAfterBundleWrite(&err)
	writeBundleOutcome(w, result, err)
}

// writeBundleOutcome answers with the result and the failure together: an unpack
// the audit blocks still lists which items it stopped.
func writeBundleOutcome(w http.ResponseWriter, result any, err error) {
	failure := ""
	if err != nil {
		failure = err.Error()
	}
	writeJSON(w, map[string]any{"result": result, "failure": failure})
}

func (s *Server) logBundleOp(cmd, name, plugin string, start time.Time, err error) {
	status, msg := "ok", ""
	if err != nil {
		status, msg = "error", err.Error()
	}
	args := map[string]any{"scope": "ui"}
	if name != "" {
		args["name"] = name
	}
	if plugin != "" {
		args["plugin"] = plugin
	}
	s.writeOpsLog(cmd, status, start, args, msg)
}

// reloadAfterBundleWrite reloads config.yaml after a bundle wrote it. Caller holds s.mu.
func (s *Server) reloadAfterBundleWrite(err *error) {
	if reloadErr := s.reloadConfig(); reloadErr != nil && *err == nil {
		*err = reloadErr
	}
}
