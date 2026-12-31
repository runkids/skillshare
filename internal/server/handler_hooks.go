package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
)

func (s *Server) hooksService() *hooks.Service {
	service := &hooks.Service{ConfigPath: s.configPath(), ProjectRoot: s.projectRoot, StateDir: config.StateDir(), ConfigDirs: hooks.ConfigDirsFromEnv(), GitGlobalConfig: os.Getenv("GIT_CONFIG_GLOBAL")}
	if !s.IsProjectMode() {
		service.Accounts = hooksAccounts(s.cfg)
	}
	return service
}

// requireLocalHooks applies the MCP DNS-rebinding guard: hooks write commands that Agents run.
func (s *Server) requireLocalHooks(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.mcpRequestAllowed(r) {
			writeError(w, http.StatusForbidden, "Hooks settings are available only from the dashboard itself, opened by localhost, an IP address or a trusted origin")
			return
		}
		next(w, r)
	}
}

type hooksRequest struct {
	Mutation hooks.Mutation `json:"mutation"`
	Revision string         `json:"revision"`
	Sync     bool           `json:"sync"`
	// Root, with sync and no mutation, applies only that hooks.projects root's changes.
	Root string `json:"root"`
}

type hooksRestoreRequest struct {
	BackupID string `json:"backupId"`
	Preview  bool   `json:"preview"`
	Revision string `json:"revision"`
}

func decodeHooksRequest(w http.ResponseWriter, r *http.Request, value any) bool {
	var extra bool
	err := decodeJSONWith(w, r, defaultJSONBodyLimit, func(d *json.Decoder) error {
		d.DisallowUnknownFields()
		if err := d.Decode(value); err != nil {
			return err
		}
		extra = d.Decode(new(any)) != io.EOF
		return nil
	})
	switch {
	case errors.Is(err, errBodyTooLarge):
		return false
	case err != nil:
		writeError(w, http.StatusBadRequest, "invalid hooks request")
		return false
	case extra:
		writeError(w, http.StatusBadRequest, "expected one hooks request")
		return false
	}
	return true
}

func (s *Server) handleHooksList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inventory, err := s.hooksService().List()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, inventory)
}

// handleHooksCatalog lists each command Agent's documented events and timeout unit.
func (s *Server) handleHooksCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, hooks.Catalog)
}

func (s *Server) handleHooksPreview(w http.ResponseWriter, r *http.Request) {
	var body hooksRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, err := s.hooksService().PreviewMutation(body.Mutation)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Only the preview carries full file texts, for the dashboard's diff.
	writeJSON(w, struct {
		*hooks.Plan
		Files []hooks.FileDiff `json:"files"`
	}{p, p.Files()})
}

// handleHooksRender shows one hook's native files without planning, saving or writing.
func (s *Server) handleHooksRender(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mutation hooks.Mutation `json:"mutation"`
	}
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	files, err := s.hooksService().RenderNative(body.Mutation)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]any{"rendered": files})
}

func (s *Server) handleHooksConfigure(w http.ResponseWriter, r *http.Request) {
	var body hooksRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	if body.Revision == "" {
		writeError(w, http.StatusBadRequest, "preview the hooks changes before saving")
		return
	}
	if body.Root != "" && (!body.Sync || !reflect.DeepEqual(body.Mutation, hooks.Mutation{})) {
		writeError(w, http.StatusBadRequest, "a project sync takes no changes")
		return
	}
	if body.Root != "" && s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, "hooks.projects roots are available only in global mode; omit root")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	var result *hooks.Result
	var err error
	args := map[string]any{"scope": "ui", "sync": body.Sync}
	if body.Root != "" {
		args["project"] = body.Root
		result, err = s.hooksService().ApplyProject(body.Revision, body.Root)
	} else {
		result, err = s.hooksService().Mutate(body.Mutation, body.Revision, body.Sync)
	}
	if body.Mutation.Name != "" {
		args["name"] = body.Mutation.Name
	}
	for key, rules := range map[string][]hooks.External{"block": body.Mutation.Block, "unblock": body.Mutation.Unblock} {
		var names []string
		for _, rule := range rules {
			names = append(names, rule.Command+rule.File)
		}
		if len(names) > 0 {
			args[key] = strings.Join(names, ", ")
		}
	}
	s.writeOpsLog("hooks configure", opStatus(err), start, args, "")
	if errors.Is(err, hooks.ErrUnknownProject) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeHooksFailure(w, result, err)
		return
	}
	if err := s.reloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, "hooks saved, but config reload failed")
		return
	}
	writeJSON(w, result)
}

type hooksNativeRequest struct {
	Edits []hooks.NativeEdit `json:"edits"`
	// Drop takes out the hooks with these IDs of GET /api/hooks/native, in place of Edits.
	Drop     []string `json:"drop,omitempty"`
	Revision string   `json:"revision"`
}

func (r hooksNativeRequest) edits(s *hooks.Service) ([]hooks.NativeEdit, error) {
	if len(r.Drop) == 0 {
		return r.Edits, nil
	}
	if len(r.Edits) > 0 {
		return nil, errors.New("send edits or drop, not both")
	}
	return s.DropEdits(r.Drop)
}

// handleHooksNativePreview plans changes to hooks Skillshare does not manage.
func (s *Server) handleHooksNativePreview(w http.ResponseWriter, r *http.Request) {
	var body hooksNativeRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	service := s.hooksService()
	edits, err := body.edits(service)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := service.PreviewNativeEdits(edits)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, struct {
		*hooks.Plan
		Files []hooks.FileDiff `json:"files"`
	}{p, p.Files()})
}

// handleHooksNativeApply writes previewed changes to hooks Skillshare does not manage.
func (s *Server) handleHooksNativeApply(w http.ResponseWriter, r *http.Request) {
	var body hooksNativeRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	if body.Revision == "" {
		writeError(w, http.StatusBadRequest, "preview the hooks changes before saving")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	service := s.hooksService()
	var result *hooks.Result
	edits, err := body.edits(service)
	if err == nil {
		result, err = service.ApplyNativeEdits(edits, body.Revision)
	}
	targets := []string{}
	for _, e := range edits {
		if at := e.Target + "@" + e.Root; !slices.Contains(targets, strings.TrimSuffix(at, "@")) {
			targets = append(targets, strings.TrimSuffix(at, "@"))
		}
	}
	s.writeOpsLog("hooks edit-native", opStatus(err), start, map[string]any{"scope": "ui", "edits": len(edits), "targets": strings.Join(targets, ", ")}, "")
	if err != nil {
		writeHooksFailure(w, result, err)
		return
	}
	writeJSON(w, result)
}

type hooksTrustRequest struct {
	Revision string `json:"revision"`
}

// handleHooksCodexTrustPreview lists the Codex hooks Skillshare owns and which need trust.
func (s *Server) handleHooksCodexTrustPreview(w http.ResponseWriter, r *http.Request) {
	// Codex can be slow to answer, so the server lock is held only to read the config.
	s.mu.RLock()
	service := s.hooksService()
	s.mu.RUnlock()
	plan, err := service.PreviewCodexTrust()
	if err != nil && !(plan != nil && plan.Project != "" && len(plan.Failed) > 0) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, plan)
}

// handleHooksCodexTrust records trust for the hooks a preview listed, after the
// dashboard's confirmation; the revision ties the write to what was shown.
func (s *Server) handleHooksCodexTrust(w http.ResponseWriter, r *http.Request) {
	var body hooksTrustRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	if body.Revision == "" {
		writeError(w, http.StatusBadRequest, "review the Codex hooks before trusting them")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	plan, err := s.hooksService().TrustCodex(body.Revision)
	s.writeOpsLog("hooks trust", opStatus(err), start, map[string]any{"scope": "ui"}, "")
	if err != nil {
		status := http.StatusBadRequest
		if plan != nil && plan.Project != "" && slices.ContainsFunc(plan.Hooks, func(h hooks.CodexTrust) bool { return h.Action == "trusted" }) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMultiStatus)
			writeJSON(w, plan)
			return
		}
		if errors.Is(err, hooks.ErrStaleRevision) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, plan)
}

func (s *Server) handleHooksImport(w http.ResponseWriter, r *http.Request) {
	var body hooks.ImportRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	candidates, err := s.hooksService().Import(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if candidates == nil {
		candidates = []hooks.Candidate{}
	}
	writeJSON(w, map[string]any{"candidates": candidates})
}

func (s *Server) handleHooksRestore(w http.ResponseWriter, r *http.Request) {
	var body hooksRestoreRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	if body.BackupID == "" {
		writeError(w, http.StatusBadRequest, "backupId is required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	service := s.hooksService()
	if body.Preview {
		p, err := service.PreviewRestore(body.BackupID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, p)
		return
	}
	if body.Revision == "" {
		writeError(w, http.StatusBadRequest, "preview before restoring")
		return
	}
	start := time.Now()
	result, err := service.Restore(body.BackupID, body.Revision)
	s.writeOpsLog("hooks restore", opStatus(err), start, map[string]any{"scope": "ui", "backup": body.BackupID}, "")
	if err != nil {
		writeHooksFailure(w, result, err)
		return
	}
	writeJSON(w, result)
}

type hooksExternalRequest struct {
	Add    *hooks.External `json:"add,omitempty"`
	Remove *hooks.External `json:"remove,omitempty"`
}

// handleHooksExternal adds or removes one hooks.external rule in the config as it is now.
func (s *Server) handleHooksExternal(w http.ResponseWriter, r *http.Request) {
	var body hooksExternalRequest
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	if (body.Add == nil) == (body.Remove == nil) {
		writeError(w, http.StatusBadRequest, "give one of add or remove")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	var err error
	rule, action := body.Add, "add"
	if rule == nil {
		rule, action = body.Remove, "remove"
	}
	args := map[string]any{"scope": "ui", "action": action}
	if rule.File != "" {
		args["file"] = rule.File
	} else {
		args["command"] = rule.Command
	}
	if action == "add" {
		err = s.hooksService().AddExternal(*rule)
	} else {
		err = s.hooksService().RemoveExternal(*rule)
	}
	s.writeOpsLog("hooks external", opStatus(err), start, args, "")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleHooksExternalMatch lists, per rule, the unmanaged hooks it would name as
// another tool's. It writes nothing.
func (s *Server) handleHooksExternalMatch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Rules []hooks.External `json:"rules"`
	}
	if !decodeHooksRequest(w, r, &body) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	matches, err := s.hooksService().MatchExternal(body.Rules)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]any{"matches": matches})
}

func opStatus(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

// writeHooksFailure reports stale previews, conflicts and partial writes as 409 with the
// result, so the dashboard can show what was already applied; other errors are 400.
func writeHooksFailure(w http.ResponseWriter, result *hooks.Result, err error) {
	partial := result != nil && len(result.Applied) > 0
	if !partial && !errors.Is(err, hooks.ErrStaleRevision) && !errors.Is(err, hooks.ErrConflict) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	message := err.Error()
	if partial {
		message += fmt.Sprintf("; already applied: %s; backup IDs: %s", strings.Join(result.Applied, ", "), strings.Join(result.BackupIDs, ", "))
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	body := map[string]any{"error": message, "result": result}
	if partial {
		body["error_params"] = map[string]any{"applied": result.Applied}
	}
	_ = json.NewEncoder(w).Encode(body)
}

// hooksAccounts are the global targets with their own native config homes.
func hooksAccounts(cfg *config.Config) map[string]hooks.Account {
	accounts := map[string]hooks.Account{}
	for name, target := range cfg.Targets {
		if target.Agent != "" && target.ConfigDir != "" {
			accounts[name] = hooks.Account{Agent: target.Agent, Dir: target.ConfigDir, CLI: target.CLI}
		}
	}
	return accounts
}
