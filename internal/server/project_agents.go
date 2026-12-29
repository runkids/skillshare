package server

import (
	"log"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

// projectAgentsStore returns the agents' records of a project as its commands
// see them, with those a teammate's install left out of Git; see
// config.OpenProjectAgents. It writes nothing.
func (s *Server) projectAgentsStore() (*config.ProjectAgents, *install.MetadataStore, error) {
	return config.OpenProjectAgents(s.projectRoot, s.projectCfg, s.parseOpts(), true)
}

// reloadAgentsStore reads the agents' records again, or keeps the old ones when
// they cannot be read.
func (s *Server) reloadAgentsStore() {
	var store *install.MetadataStore
	var err error
	if s.IsProjectMode() {
		_, store, err = s.projectAgentsStore()
	} else {
		store, err = install.LoadMetadata(s.agentsSource())
	}
	if err == nil {
		s.agentsStore = store
	}
}

// trackProjectAgents returns a function to call after a request that changes
// agents, holding s.mu: it writes what changed to the project's config.yaml and
// agents.lock.json. named holds the agents the user asked for; notes says what
// they need to reach teammates. Global mode has neither file, and a request that
// does not touch agents leaves both unread.
func (s *Server) trackProjectAgents(touched bool) (done func(named ...string) (notes []string), agents *config.ProjectAgents, err error) {
	if !touched || !s.IsProjectMode() {
		return func(...string) []string { return nil }, nil, nil
	}
	agents, store, err := config.OpenProjectAgents(s.projectRoot, s.projectCfg, s.parseOpts(), false)
	if err != nil {
		return nil, nil, err
	}
	s.agentsStore = store
	return func(named ...string) (notes []string) {
		if err := agents.For(s.projectCfg).Reconcile(named...); err != nil {
			log.Printf("warning: failed to update the project's agents: %v", err)
			notes = append(notes, "Failed to update the project's agents: "+err.Error())
		} else if note := agents.RestoredNote(); note != "" {
			notes = append(notes, note)
		}
		if st, err := install.LoadMetadata(s.agentsSource()); err == nil {
			s.agentsStore = st
		}
		return append(notes, agents.SharingWarnings(named)...)
	}, agents, nil
}
