package server

import (
	"skillshare/internal/bundle"
	"skillshare/internal/config"
)

// bundleService builds the unpacked-plugin service for the current mode.
// Caller must hold s.mu (RLock or Lock).
func (s *Server) bundleService() *bundle.Service {
	return &bundle.Service{
		ConfigPath:     s.configPath(),
		StateDir:       config.StateDir(),
		SkillsSource:   s.skillsSource(),
		ProjectRoot:    s.projectRoot,
		TrashDir:       s.trashBase(),
		AuditThreshold: s.auditThreshold(),
		MCPService:     s.mcpService(),
	}
}
