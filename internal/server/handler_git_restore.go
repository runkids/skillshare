package server

import (
	"errors"
	"net/http"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
)

type pullRestoreFailure struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}
type pullRestore struct {
	Installed []string             `json:"installed"`
	Failed    []pullRestoreFailure `json:"failed"`
	// Error is a restore failure not tied to one repo, such as unreadable metadata.
	Error string `json:"error,omitempty"`
}

// restorePulled clones the tracked repos whose checkout is missing, as the
// CLI pull does. It writes no committed file, so the source repo stays clean.
func (s *Server) restorePulled() (*pullRestore, install.ConfigInstallResult, error) {
	var result install.ConfigInstallResult
	if s.IsProjectMode() || !config.ScopeHoldsSkills(s.cfg.GitRoot) {
		return nil, result, nil
	}
	result, err := config.RestoreTrackedRepos(s.cfg, serverInstallContext{s}, install.InstallOptions{Quiet: true, AuditThreshold: s.auditThreshold(), SourceFollow: s.skillsWalk().Follow})
	if err == nil {
		err = s.reloadSkillsStore()
	}
	if len(result.InstalledSkills) == 0 && len(result.Failures) == 0 && err == nil {
		return nil, result, nil
	}
	response := &pullRestore{Installed: append([]string{}, result.InstalledSkills...), Failed: make([]pullRestoreFailure, 0, len(result.Failures))}
	for _, f := range result.Failures {
		msg := f.Err.Error()
		// The full audit error offers --force, which the dashboard does not have.
		if errors.Is(f.Err, audit.ErrBlocked) {
			msg = audit.ErrBlocked.Error()
		}
		response.Failed = append(response.Failed, pullRestoreFailure{Name: f.Name, Error: msg})
	}
	if err != nil {
		response.Error = err.Error()
	}
	return response, result, err
}

// previewPull answers a dry-run pull. bothWays is Sync both ways, which also
// commits a dirty tree first and pushes after.
func (s *Server) previewPull(w http.ResponseWriter, bothWays, dirty bool) {
	message := "dry run: would pull and sync"
	if bothWays {
		message = "dry run: would pull and merge, sync targets, then push"
		if dirty {
			message = "dry run: would commit local changes, pull and merge, sync targets, then push"
		}
	}
	resp := pullResponse{Success: true, DryRun: true, Message: message}
	if !s.IsProjectMode() {
		var err error
		resp.WouldInstall, resp.Legacy, err = config.PreviewTrackedRestore(s.cfg)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, resp)
}
