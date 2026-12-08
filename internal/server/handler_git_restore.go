package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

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
}

func (s *Server) restorePulled() (*pullRestore, install.ConfigInstallResult, error) {
	var result install.ConfigInstallResult
	if s.IsProjectMode() || !config.ScopeHoldsSkills(s.cfg.GitRoot) {
		return nil, result, nil
	}
	store, err := install.LoadMetadataWithMigration(s.skillsSource(), "")
	if err != nil {
		return nil, result, err
	}
	result, err = config.RestoreGlobalSkills(s.cfg, serverInstallContext{s}, store, install.InstallOptions{Quiet: true, AuditThreshold: s.auditThreshold(), SourceFollow: s.skillsWalk().Follow})
	err = errors.Join(err, s.reloadSkillsStore())
	if len(result.InstalledSkills) == 0 && len(result.Failures) == 0 {
		return nil, result, err
	}
	response := &pullRestore{Installed: append([]string{}, result.InstalledSkills...), Failed: make([]pullRestoreFailure, 0, len(result.Failures))}
	for _, f := range result.Failures {
		response.Failed = append(response.Failed, pullRestoreFailure{Name: f.Name, Error: f.Err.Error()})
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
	if !s.IsProjectMode() && config.ScopeHoldsSkills(s.cfg.GitRoot) {
		store, _, err := install.ReadMetadata(s.skillsSource())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load metadata: "+err.Error())
			return
		}
		missing, err := config.MissingGlobalSkills(s.cfg, serverInstallContext{s}, store)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if len(missing) > 0 {
			names := make([]string, 0, len(missing))
			for _, entry := range missing {
				names = append(names, entry.FullName())
			}
			noun := "records"
			if len(names) == 1 {
				noun = "record"
			}
			message += fmt.Sprintf("; would install %d missing %s: %s; records the pull brings in are not listed until it runs", len(names), noun, strings.Join(names, ", "))
		}
	}
	writeJSON(w, pullResponse{Success: true, DryRun: true, Message: message})
}
