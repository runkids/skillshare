package server

import (
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
)

// serverInstallContext runs the CLI's bare `skillshare install` (install
// everything recorded in config that is not on disk) for the dashboard.
type serverInstallContext struct{ s *Server }

var _ install.InstallContext = serverInstallContext{}

// SourcePath is the project's skills folder in project mode, else the global one.
func (c serverInstallContext) SourcePath() string { return c.s.skillsSource() }

func (c serverInstallContext) ConfigSkills() []install.SkillEntryDTO {
	if !c.s.IsProjectMode() {
		return install.MetadataSkillEntries(install.LoadMetadataOrNew(c.SourcePath()))
	}
	return config.ProjectSkillEntries(c.s.projectCfg.Skills)
}

func (c serverInstallContext) Reconcile() error {
	// Reload from the same folder the install wrote to; reloadSkillsStore reads the global one.
	if st, err := install.LoadMetadataWithMigration(c.SourcePath(), ""); err == nil && st != nil {
		c.s.skillsStore = st
	}
	c.s.reconcileSkillsConfig(c.SourcePath())
	return nil
}

func (c serverInstallContext) PostInstallSkills(names []string) error {
	if !c.s.IsProjectMode() {
		return nil
	}
	return config.IgnoreProjectSkills(c.s.projectRoot, c.SourcePath(), names)
}

func (c serverInstallContext) Mode() string          { return c.s.installLogMode() }
func (c serverInstallContext) GitLabHosts() []string { return c.s.parseOpts().GitLabHosts }
func (c serverInstallContext) AzureHosts() []string  { return c.s.parseOpts().AzureHosts }
func (c serverInstallContext) CNBHosts() []string    { return c.s.parseOpts().CNBHosts }
func (c serverInstallContext) GiteaHosts() []string  { return c.s.parseOpts().GiteaHosts }

type configEntryInfo struct {
	Kind    string `json:"kind"` // "skill" or "agent"
	Name    string `json:"name"`
	Source  string `json:"source"`
	Tracked bool   `json:"tracked"`
	Branch  string `json:"branch,omitempty"`
}

// handleMissingConfigEntries lists config entries that are not on disk, so the
// dashboard can offer to install them (bare `skillshare install`).
func (s *Server) handleMissingConfigEntries(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	missing := install.MissingFromConfig(serverInstallContext{s})
	agents, err := s.recordedAgents()
	s.mu.RUnlock()
	if err != nil {
		log.Printf("warning: failed to read recorded agents: %v", err)
	}
	entries := make([]configEntryInfo, 0, len(missing))
	for _, m := range missing {
		entries = append(entries, configEntryInfo{Kind: "skill", Name: m.FullName(), Source: m.Source, Tracked: m.Tracked, Branch: m.Branch})
	}
	for _, a := range agents {
		if !a.Present && a.MovedTo == "" {
			entries = append(entries, configEntryInfo{Kind: "agent", Name: a.Name, Source: a.Entry.Source, Tracked: a.Entry.Tracked, Branch: a.Entry.Branch})
		}
	}
	file := ".metadata.json"
	if s.IsProjectMode() {
		file = ".skillshare/config.yaml"
	}
	writeJSON(w, map[string]any{"entries": entries, "file": file})
}

// recordedAgents lists the agents a bare global install keeps installed. A
// project records no agents that way.
func (s *Server) recordedAgents() ([]install.AgentDeclaration, error) {
	if s.IsProjectMode() {
		return nil, nil
	}
	return install.RecordedAgents(s.agentsSource())
}

// restoreRecordedAgents installs the recorded agents that are missing, as a bare
// global install does after the skills.
func (s *Server) restoreRecordedAgents(opts install.InstallOptions) (install.AgentRestoreResult, error) {
	if s.IsProjectMode() {
		return install.AgentRestoreResult{}, nil
	}
	dir := s.agentsSource()
	if err := install.AdoptTrackedAgentRepos(dir); err != nil {
		return install.AgentRestoreResult{}, err
	}
	declared, err := install.RecordedAgents(dir)
	if err != nil {
		return install.AgentRestoreResult{}, err
	}
	opts.ParseOptions = s.parseOpts()
	result := install.RestoreAgents(dir, declared, opts)
	if st, err := install.LoadMetadata(dir); err == nil {
		s.agentsStore = st
	}
	return result, nil
}

// handleInstallFromConfig installs every config entry missing on disk, like
// bare `skillshare install`.
func (s *Server) handleInstallFromConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := serverInstallContext{s}
	opts := install.InstallOptions{
		Quiet:          true,
		AuditThreshold: s.auditThreshold(),
		SourceFollow:   s.skillsWalk().Follow,
	}
	if s.IsProjectMode() {
		// The dashboard's config-install action follows project lock advances,
		// matching ordinary CLI installs rather than JSON-only automation.
		opts.Update = true
		opts.AuditProjectRoot = s.projectRoot
		lock, err := install.LoadLock(projectdir.Resolve(s.projectRoot))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		opts.Lock = lock
		opts.Committed = config.CommittedInProject(s.projectRoot, ctx.SourcePath())
	}

	var result install.ConfigInstallResult
	var warnings []string
	var err error
	if s.IsProjectMode() {
		opts.Moved, warnings, err = install.FollowTeamMoves(ctx, false)
	}
	if err != nil {
		result.MovedSkills = slices.Sorted(maps.Keys(opts.Moved))
	} else {
		defer s.trackProjectLock()()
		result, err = install.InstallFromConfig(ctx, opts)
	}
	// The records change even when nothing was installed.
	if st, loadErr := install.LoadMetadata(s.skillsSource()); loadErr == nil {
		s.skillsStore = st
	}
	var agents install.AgentRestoreResult
	if err == nil {
		var agentsErr error
		if agents, agentsErr = s.restoreRecordedAgents(opts); agentsErr != nil {
			agents.Failures = []install.SkillFailure{{Name: "agents/" + install.MetadataFileName, Err: agentsErr}}
		}
	}
	warnings = append(warnings, agents.Warnings...)
	failures := make([]map[string]string, 0, len(result.Failures)+len(agents.Failures))
	failedAgents := []string{}
	for _, f := range result.Failures {
		failures = append(failures, map[string]string{"name": f.Name, "error": f.Err.Error()})
	}
	for _, f := range agents.Failures {
		failures = append(failures, map[string]string{"name": f.Name, "error": f.Err.Error()})
		failedAgents = append(failedAgents, f.Name)
	}
	status, msg := "ok", ""
	if err != nil {
		status, msg = "error", err.Error()
	} else if len(failures) > 0 {
		// Match the CLI: nothing installed is an error, with each skill's reason.
		status = "partial"
		if len(result.InstalledSkills)+result.Skipped+len(agents.Installed())+len(agents.Skipped)+len(agents.Moved) == 0 {
			reasons := make([]string, len(failures))
			for i, f := range failures {
				reasons[i] = f["name"] + ": " + f["error"]
			}
			status, msg = "error", strings.Join(reasons, "; ")
		}
	}
	s.writeOpsLog("install", status, start, map[string]any{
		"source":           "config",
		"mode":             s.installLogMode(),
		"threshold":        s.auditThreshold(),
		"scope":            "ui",
		"installed_skills": result.InstalledSkills,
		"failed_skills":    result.FailedSkills,
		"skipped_skills":   result.SkippedSkills,
		"moved_skills":     result.MovedSkills,
		"installed_agents": agents.Installed(),
		"failed_agents":    failedAgents,
	}, msg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]any{
		"installed":           result.Installed,
		"installedRepos":      result.InstalledRepos,
		"installedRepoSkills": result.InstalledRepoSkills,
		"skipped":             result.Skipped,
		"moved":               len(result.MovedSkills),
		"warnings":            warnings,
		"failed":              result.FailedSkills,
		"failures":            failures,
		"agents": map[string]any{
			"installed":           len(agents.Agents),
			"installedRepos":      len(agents.Repos),
			"installedRepoAgents": agents.RepoAgents,
			"failed":              failedAgents,
		},
	})
}
