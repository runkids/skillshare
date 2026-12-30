package server

import (
	"errors"
	"log"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/clisource"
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
	Kind       string `json:"kind"` // "skill" or "agent"
	Name       string `json:"name"`
	Source     string `json:"source"`
	Tracked    bool   `json:"tracked"`
	Branch     string `json:"branch,omitempty"`
	MissingGit bool   `json:"missingGit,omitempty"`
	// Command provides the skill and is not approved on this machine.
	Command string `json:"command,omitempty"`
}

// handleMissingConfigEntries lists config entries that are not on disk, so the
// dashboard can offer to install them (bare `skillshare install`). The Skills and
// Agents pages each show their own kind.
func (s *Server) handleMissingConfigEntries(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	ctx := serverInstallContext{s}
	source := ctx.SourcePath()
	missing := install.MissingFromConfig(ctx)
	agents, err := s.recordedAgents()
	s.mu.RUnlock()
	if err != nil {
		log.Printf("warning: failed to read recorded agents: %v", err)
	}
	entries := make([]configEntryInfo, 0, len(missing))
	for _, m := range missing {
		command, _ := install.SourceCommand(m.Source)
		if command != "" {
			if approved, err := clisource.Approved(config.StateDir(), command); err != nil {
				log.Printf("warning: %v", err)
			} else if approved {
				command = ""
			}
		}
		entries = append(entries, configEntryInfo{
			Kind: "skill", Name: m.FullName(), Source: m.Source, Tracked: m.Tracked, Branch: m.Branch, Command: command,
			MissingGit: m.Tracked && install.CanRestoreGit(filepath.Join(source, m.FullName())),
		})
	}
	for _, a := range agents {
		if !a.Present && a.MovedTo == "" {
			entries = append(entries, configEntryInfo{Kind: "agent", Name: a.Name, Source: install.DeclaredSource(a.Entry.Source), Tracked: a.Entry.Tracked, Branch: a.Entry.Branch})
		}
	}
	file := ".metadata.json"
	if s.IsProjectMode() {
		file = ".skillshare/config.yaml"
	}
	writeJSON(w, map[string]any{"entries": entries, "file": file})
}

// recordedAgents lists the agents a bare install keeps installed: in a project
// those its config declares.
func (s *Server) recordedAgents() ([]install.AgentDeclaration, error) {
	if s.IsProjectMode() {
		agents, store, err := s.projectAgentsStore()
		if err != nil {
			return nil, err
		}
		declared, _, err := agents.Declarations(store)
		return declared, err
	}
	return install.RecordedAgents(s.agentsSource())
}

// installAgentsFromConfig is handleInstallFromConfig for recorded agents.
func (s *Server) installAgentsFromConfig(w http.ResponseWriter, start time.Time) {
	var result install.AgentRestoreResult
	var declared []install.AgentDeclaration
	var invalid []install.SkillFailure
	done, project, err := s.trackProjectAgents(true)
	switch {
	case err != nil:
	case project != nil:
		declared, invalid, err = project.Declarations(s.agentsStore)
	default:
		if err = install.AdoptTrackedAgentRepos(s.agentsSource()); err == nil {
			declared, err = s.recordedAgents()
		}
	}
	if err == nil {
		result = install.RestoreAgents(s.agentsSource(), declared, install.InstallOptions{
			Quiet:            true,
			Update:           project != nil, // moves repos to the lock, as for skills
			AuditThreshold:   s.auditThreshold(),
			AuditProjectRoot: s.projectRoot,
			ParseOptions:     s.parseOpts(),
		})
		result.Failures = append(result.Failures, invalid...)
		result.Warnings = append(result.Warnings, done()...)
		if st, loadErr := install.LoadMetadata(s.agentsSource()); loadErr == nil {
			s.agentsStore = st
		}
	}
	failures, failed := describeFailures(result.Failures)
	status, msg := "ok", ""
	if err != nil {
		status, msg = "error", err.Error()
	} else if len(failed) > 0 {
		status = "partial"
		if len(failed) == len(declared)+len(invalid) {
			status, msg = "error", joinFailures(failures)
		}
	}
	s.writeOpsLog("install", status, start, map[string]any{
		"source":           "config",
		"mode":             s.installLogMode(),
		"threshold":        s.auditThreshold(),
		"scope":            "ui",
		"resource_kind":    "agent",
		"installed_agents": append(result.Installed(), result.Relocked...),
		"failed_agents":    failed,
		"skipped_agents":   result.Skipped,
	}, msg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, map[string]any{
		"installed":           len(result.Installed()) + len(result.Relocked),
		"installedRepos":      len(result.Repos),
		"installedRepoSkills": result.RepoAgents,
		"skipped":             len(result.Skipped),
		"moved":               0,
		"warnings":            result.Warnings,
		"failed":              failed,
		"failures":            failures,
	})
}

func describeFailures(list []install.SkillFailure) (failures []map[string]string, names []string) {
	failures, names = make([]map[string]string, len(list)), []string{}
	for i, f := range list {
		failures[i] = map[string]string{"name": f.Name, "error": f.Err.Error()}
		if errors.Is(f.Err, install.ErrCommandNotApproved) {
			failures[i]["code"] = "command.not_approved"
		}
		names = append(names, f.Name)
	}
	return failures, names
}

// runMissingCommands approves the given commands of missing skills, then runs
// what missing skills need before the caller takes s.mu: a CLI can take minutes.
// The install reports each failure with its skill.
func (s *Server) runMissingCommands(w http.ResponseWriter, runner *install.CommandRunner, approve []string) bool {
	s.mu.RLock()
	missing := install.MissingFromConfig(serverInstallContext{s})
	s.mu.RUnlock()
	var commands []string
	for _, m := range missing {
		if command, ok := install.SourceCommand(m.Source); ok {
			commands = append(commands, command)
		}
	}
	for _, command := range approve {
		if !slices.Contains(commands, command) {
			writeError(w, http.StatusConflict, "no missing skill comes from this command: "+command)
			return false
		}
		if err := runner.Approve(command); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return false
		}
	}
	for _, command := range commands {
		_ = runner.Run(command) // remembered for the install
	}
	return true
}

func joinFailures(failures []map[string]string) string {
	reasons := make([]string, len(failures))
	for i, f := range failures {
		reasons[i] = f["name"] + ": " + f["error"]
	}
	return strings.Join(reasons, "; ")
}

// handleInstallFromConfig installs every skill recorded in config that is
// missing on disk, or with ?kind=agent every recorded agent. Bare `skillshare
// install` does both. The body may approve commands: those the user was shown
// for missing skills.
func (s *Server) handleInstallFromConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Approve []string `json:"approve"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
			if !errors.Is(err, errBodyTooLarge) {
				writeError(w, http.StatusBadRequest, "invalid JSON body")
			}
			return
		}
	}
	commands := approvedCommands()
	defer commands.Close()
	if r.URL.Query().Get("kind") != "agent" && !s.runMissingCommands(w, commands, body.Approve) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	switch kind := r.URL.Query().Get("kind"); kind {
	case "agent":
		s.installAgentsFromConfig(w, start)
		return
	case "", "skill":
	default:
		writeError(w, http.StatusBadRequest, "invalid kind: "+kind)
		return
	}
	ctx := serverInstallContext{s}
	opts := install.InstallOptions{
		Quiet:          true,
		AuditThreshold: s.auditThreshold(),
		SourceFollow:   s.skillsWalk().Follow,
		StopBatch:      s.stopping.Load,
		Commands:       commands,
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
	failures, _ := describeFailures(result.Failures)
	status, msg := "ok", ""
	if err != nil {
		status, msg = "error", err.Error()
	} else if len(result.FailedSkills) > 0 {
		// Match the CLI: nothing installed is an error, with each skill's reason.
		status = "partial"
		if len(result.InstalledSkills)+result.Skipped == 0 {
			status, msg = "error", joinFailures(failures)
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
	}, msg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, map[string]any{
		"installed":           result.Installed,
		"installedRepos":      result.InstalledRepos,
		"restoredRepos":       result.RestoredRepos,
		"installedRepoSkills": result.InstalledRepoSkills,
		"skipped":             result.Skipped,
		"moved":               len(result.MovedSkills),
		"warnings":            warnings,
		"failed":              result.FailedSkills,
		"failures":            failures,
	})
}
