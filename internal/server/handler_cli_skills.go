package server

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/clisource"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/trash"
	"skillshare/internal/update"
)

// cliSkillItem is a skill a CLI provides, with what its next update runs.
type cliSkillItem struct {
	Path     string `json:"path"`
	Provider string `json:"provider,omitempty"` // empty for a CLI that is not on the list
	Label    string `json:"label"`
	Command  string `json:"command,omitempty"` // empty when it updates from GitHub
	Repo     string `json:"repo,omitempty"`
	Approved bool   `json:"approved,omitempty"`
	// ListedCommand is the command Skillshare knows for the CLI, when the
	// recorded one differs.
	ListedCommand string `json:"listedCommand,omitempty"`
}

type cliProviderItem struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Bin     string   `json:"bin"`
	Command string   `json:"command,omitempty"`
	Repo    string   `json:"repo,omitempty"`
	Skills  []string `json:"skills"`
}

// requireLocalCommand guards the routes that run a program on this machine.
func (s *Server) requireLocalCommand(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.mcpRequestAllowed(r) {
			writeError(w, http.StatusForbidden, "Commands can be run only from the dashboard itself, opened by localhost, an IP address or a trusted origin")
			return
		}
		withLongWriteDeadline(next)(w, r)
	}
}

// approvedCommands runs the commands already approved on this machine and
// refuses all others; only the routes behind requireLocalCommand approve one.
func approvedCommands() *install.CommandRunner {
	return &install.CommandRunner{StateDir: config.StateDir()}
}

// commandLabel names the CLI a command runs.
func commandLabel(command string) (id, label string) {
	if p, ok := clisource.ForCommand(command); ok {
		return p.ID, p.Label
	}
	args, err := clisource.Split(command)
	if err != nil {
		return "", command
	}
	return "", clisource.Program(args[0])
}

// handleListCLISkills lists the skills a CLI provides: those that still need a
// source (setup), those recorded with a command, and the listed CLIs that are
// installed here. It runs nothing.
func (s *Server) handleListCLISkills(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	sourceDir, walk, store := s.cfg.EffectiveSkillsSource(), s.skillsWalk(), s.skillsStoreOnDisk()
	s.mu.RUnlock()

	setup, recorded := []cliSkillItem{}, []cliSkillItem{}
	found, err := update.FindCLISkills(sourceDir, store, walk)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for _, skill := range found {
		setup = append(setup, cliSkillItem{Path: skill.Path, Provider: skill.Provider.ID, Label: skill.Provider.Label, Command: skill.Provider.Command, Repo: skill.Provider.Repo})
	}
	for _, key := range store.List() {
		entry := store.Get(key)
		command, ok := install.SourceCommand(entry.Source)
		if !ok {
			continue
		}
		rel := install.KeyToRelPath(key, entry)
		if _, err := os.Stat(filepath.Join(sourceDir, rel, "SKILL.md")); err != nil {
			continue // not installed: /api/install/missing lists it
		}
		approved, err := clisource.Approved(config.StateDir(), command)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		item := cliSkillItem{Path: filepath.ToSlash(rel), Command: command, Approved: approved}
		item.Provider, item.Label = commandLabel(command)
		if p, ok := clisource.ForCommand(command); ok && p.Command != command {
			item.ListedCommand = p.Command
		}
		recorded = append(recorded, item)
	}
	providers := []cliProviderItem{}
	for _, p := range clisource.Installed() {
		providers = append(providers, cliProviderItem{ID: p.ID, Label: p.Label, Bin: p.Bin, Command: p.Command, Repo: p.Repo, Skills: p.Skills})
	}
	writeJSON(w, map[string]any{
		"setup":     setup,
		"recorded":  recorded,
		"providers": providers,
		// A command typed into the dashboard runs only from this computer.
		"canEnterCommand": browserOnServerMachine(r),
	})
}

// handleUpdateCLISkills replaces the named skills with what their CLI provides
// now and records that source. The request carries the exact command the user
// was shown, and sending it is the approval; no command means GitHub.
func (s *Server) handleUpdateCLISkills(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Paths   []string `json:"paths"`
		Command string   `json:"command"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	body.Command = strings.TrimSpace(body.Command)
	if len(body.Paths) == 0 || slices.ContainsFunc(body.Paths, func(p string) bool { return !validSourceName(p) }) {
		writeError(w, http.StatusBadRequest, "a valid skill path is required")
		return
	}

	s.mu.RLock()
	sourceDir, walk, store := s.cfg.EffectiveSkillsSource(), s.skillsWalk(), s.skillsStoreOnDisk()
	s.mu.RUnlock()
	found, err := update.FindCLISkills(sourceDir, store, walk)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sources := make([]string, len(body.Paths))
	for i, rel := range body.Paths {
		rel = path.Clean(filepath.ToSlash(rel))
		body.Paths[i] = rel
		n := slices.IndexFunc(found, func(skill update.CLISkill) bool { return skill.Path == rel })
		recorded, known := "", false
		member := path.Base(rel)
		if entry := store.GetByPath(rel); entry != nil {
			if recorded, known = install.SourceCommand(entry.Source); known {
				member = entry.Subdir
			}
		}
		switch {
		case n < 0 && !known:
			writeError(w, http.StatusConflict, rel+" does not come from a CLI on this computer")
			return
		case body.Command == "":
			if n < 0 || found[n].Provider.Repo == "" {
				writeError(w, http.StatusBadRequest, "command is required")
				return
			}
			sources[i] = found[n].Source()
		default:
			listed := n >= 0 && found[n].Provider.Command == body.Command
			if !listed && !(known && recorded == body.Command) && !s.mayRunCommand(w, r, body.Command) {
				return
			}
			sources[i] = install.CommandSource(body.Command, member)
		}
		if refused := s.refuseFollowedCheckout(rel, filepath.Join(sourceDir, filepath.FromSlash(rel)), []*sourcewalk.Follow{walk.Follow}); refused != nil {
			writeError(w, http.StatusConflict, refused.Message)
			return
		}
	}

	runner := approvedCommands()
	defer runner.Close()
	defer forgetUnusedCommands(append(store.Commands(), body.Command), sourceDir)
	if !s.runCommandFirst(w, "update", runner, body.Command) {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.trackProjectLock()()
	before := s.skillsStoreOnDisk()
	opts := s.skillUpdateOpts(false, false)
	opts.SourceFollow, opts.Commands = walk.Follow, runner
	results := make([]updateResultItem, len(body.Paths))
	var updated []string
	var failures []string
	for i, rel := range body.Paths {
		if s.stopping.Load() {
			results[i] = notAttempted(rel)
		} else if _, err := update.ReplaceSkill(rel, sources[i], s.trashBase(), opts); err != nil {
			results[i] = updateFailure(rel, "", err)
		} else {
			results[i] = updateResultItem{Name: rel, Action: "updated", Message: "reinstalled from source"}
			updated = append(updated, rel)
			continue
		}
		failures = append(failures, rel+": "+results[i].Message)
	}
	var notes []string
	if len(updated) > 0 {
		if err := s.reloadSkillsStore(); err != nil {
			failures = append(failures, err.Error())
		} else {
			notes = s.reconcileInstalledSkills(before, sourceDir, updated...)
		}
	}
	s.logCLISkills("update", start, map[string]any{"name": strings.Join(body.Paths, ", "), "source": sources[0]}, len(updated), failures)
	writeJSON(w, map[string]any{"results": results, "notes": notes})
}

// handleInstallFromCommand installs every skill a command provides. The user
// typed the command, which is the approval.
func (s *Server) handleInstallFromCommand(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Command string `json:"command"`
		Into    string `json:"into"`
		Force   bool   `json:"force"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	body.Command = strings.TrimSpace(body.Command)
	if _, err := clisource.Split(body.Command); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !s.mayRunCommand(w, r, body.Command) {
		return
	}
	s.mu.RLock()
	intoOK := s.checkInstallInto(w, body.Into, "")
	parseOpts, sourceDir, store := s.parseOpts(), s.cfg.EffectiveSkillsSource(), s.skillsStoreOnDisk()
	s.mu.RUnlock()
	if !intoOK {
		return
	}
	source, err := install.ParseSourceWithOptions(install.CommandSource(body.Command, ""), parseOpts)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	runner := approvedCommands()
	defer runner.Close()
	defer forgetUnusedCommands(append(store.Commands(), body.Command), sourceDir)
	if !s.runCommandFirst(w, "install", runner, body.Command) {
		return
	}
	discovery, err := install.DiscoverPackage(source, runner, nil)
	if err != nil {
		writeCommandError(w, err)
		return
	}
	defer install.CleanupDiscovery(discovery)

	s.mu.Lock()
	defer s.mu.Unlock()
	defer s.trackProjectLock()()
	if !s.checkInstallInto(w, body.Into, "") {
		return
	}
	before := s.skillsStoreOnDisk()
	projectRoot := ""
	if s.IsProjectMode() {
		projectRoot = s.projectRoot
	}
	opts := install.InstallOptions{
		ParseOptions: parseOpts, SourceDir: sourceDir, SourceFollow: s.skillsWalk().Follow, Into: body.Into,
		Force: body.Force, AuditOverride: body.Force, AuditThreshold: s.auditThreshold(), AuditProjectRoot: projectRoot,
		Commands: runner,
		KeepCopy: func(dir, name string) error {
			_, err := trash.CopyToTrash(dir, name, s.trashBase())
			return err
		},
	}
	results := make([]updateResultItem, 0, len(discovery.Skills))
	var installed, failures []string
	for _, skill := range discovery.Skills {
		rel := path.Join(filepath.ToSlash(body.Into), install.ArchiveSkillName(skill.Name))
		if s.stopping.Load() {
			results = append(results, notAttempted(rel))
			failures = append(failures, rel+": not attempted")
			continue
		}
		if _, err := install.InstallFromDiscovery(discovery, skill, filepath.Join(sourceDir, filepath.FromSlash(rel)), opts); err != nil {
			results = append(results, updateFailure(rel, "", err))
			failures = append(failures, rel+": "+err.Error())
			continue
		}
		results = append(results, updateResultItem{Name: rel, Action: "installed"})
		installed = append(installed, rel)
	}
	var notes []string
	if len(installed) > 0 {
		if err := s.reloadSkillsStore(); err != nil {
			failures = append(failures, err.Error())
		} else {
			notes = s.reconcileInstalledSkills(before, sourceDir, installed...)
		}
	}
	s.logCLISkills("install", start, map[string]any{
		"source": source.Raw, "mode": s.installLogMode(), "force": body.Force, "skill_count": len(installed), "installed_skills": installed,
	}, len(installed), failures)
	writeJSON(w, map[string]any{"results": results, "notes": notes})
}

// forgetUnusedCommands withdraws the approval of commands that provide no skill
// any more, after a request that may have replaced or not used them.
func forgetUnusedCommands(commands []string, sourceDir string) {
	if err := config.ForgetUnusedCommands(commands, sourceDir); err != nil {
		log.Printf("warning: failed to withdraw the approval of an install command: %v", err)
	}
}

// mayRunCommand reports whether a command that Skillshare neither lists nor has
// on record may run: only when it was typed on this computer.
func (s *Server) mayRunCommand(w http.ResponseWriter, r *http.Request, command string) bool {
	if browserOnServerMachine(r) || clisource.Listed(command) {
		return true
	}
	writeCodedError(w, http.StatusForbidden, "command.remote", "A new command can be entered only on the computer that runs the dashboard", nil)
	return false
}

// runCommandFirst approves command and runs it before the caller takes s.mu: a
// CLI can take minutes. The runner keeps the output for the installs after it.
func (s *Server) runCommandFirst(w http.ResponseWriter, op string, runner *install.CommandRunner, command string) bool {
	if command == "" {
		return true
	}
	start := time.Now()
	if err := runner.Approve(command); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return false
	}
	if err := runner.Run(command); err != nil {
		s.writeOpsLog(op, "error", start, map[string]any{"source": install.CommandSource(command, ""), "scope": "ui"}, err.Error())
		writeCommandError(w, err)
		return false
	}
	return true
}

func commandErrorCode(failed *install.CommandError) string {
	switch {
	case errors.Is(failed, clisource.ErrNotInstalled):
		return "command.missing"
	case errors.Is(failed, install.ErrCommandTimeout):
		return "command.timeout"
	case errors.Is(failed, install.ErrCommandNoSkill):
		return "command.no_skill"
	}
	return "command.failed"
}

func writeCommandError(w http.ResponseWriter, err error) {
	var failed *install.CommandError
	if !errors.As(err, &failed) {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, label := commandLabel(failed.Command)
	writeCodedError(w, http.StatusBadGateway, commandErrorCode(failed), err.Error(), map[string]string{
		"label": label, "command": failed.Command, "reason": failed.Err.Error(), "output": failed.Output,
	})
}

func (s *Server) logCLISkills(op string, start time.Time, args map[string]any, done int, failures []string) {
	status := "ok"
	if len(failures) > 0 {
		status = "partial"
		if done == 0 {
			status = "error"
		}
	}
	args["scope"] = "ui"
	s.writeOpsLog(op, status, start, args, strings.Join(failures, "; "))
}
