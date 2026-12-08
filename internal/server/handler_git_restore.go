package server

import (
	"errors"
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
