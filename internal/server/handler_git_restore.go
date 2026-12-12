package server

import (
	"errors"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
)

type pullRestoreFailure struct {
	Name  string `json:"name"`
	Error string `json:"error"`
	// Blocked is a repo the security audit blocked.
	Blocked bool `json:"blocked,omitempty"`
	// InstallCommand installs a blocked repo despite the audit, as the CLI
	// suggests; the pull itself cannot override the audit.
	InstallCommand string `json:"installCommand,omitempty"`
}
type pullRestore struct {
	Installed []string             `json:"installed"`
	Failed    []pullRestoreFailure `json:"failed"`
	// Moved names installed repos that changed upstream since they were
	// recorded; an audit reports them until an update records the change.
	Moved []string `json:"moved,omitempty"`
	// Error is a restore failure not tied to one repo, such as unreadable metadata.
	Error string `json:"error,omitempty"`
}

// restorePulled clones the tracked repos whose checkout is missing, as the
// CLI pull does. It writes no committed file, so the source repo stays clean;
// with a legacy registry it restores nothing and leaves the store unreloaded,
// since the reload would migrate it.
func (s *Server) restorePulled() (*pullRestore, config.TrackedRestore, error) {
	if s.IsProjectMode() {
		return nil, config.TrackedRestore{}, nil
	}
	result, err := config.RestoreTrackedRepos(s.cfg, serverInstallContext{s}, install.InstallOptions{Quiet: true, AuditThreshold: s.auditThreshold(), SourceFollow: s.skillsWalk().Follow})
	if err == nil && !result.Legacy && config.ScopeHoldsSkills(s.cfg.GitRoot) {
		err = s.reloadSkillsStore()
	}
	if len(result.Repos) == 0 && len(result.Failures) == 0 && err == nil {
		return nil, result, nil
	}
	response := &pullRestore{Installed: append([]string{}, result.Repos...), Failed: make([]pullRestoreFailure, 0, len(result.Failures)), Moved: result.Moved}
	for _, f := range result.Failures {
		failure := pullRestoreFailure{Name: f.Name, Error: f.Err.Error(), Blocked: errors.Is(f.Err, audit.ErrBlocked)}
		// The full audit error offers --force, which the dashboard does not have.
		if failure.Blocked {
			failure.Error = audit.ErrBlocked.Error()
			failure.InstallCommand = result.InstallCommand(f.Name)
		}
		response.Failed = append(response.Failed, failure)
	}
	if err != nil {
		response.Error = err.Error()
	}
	return response, result, err
}
