package server

import (
	"cmp"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"gopkg.in/yaml.v3"
	"skillshare/internal/config"
	"skillshare/internal/hooks"
	"skillshare/internal/plugin"
	"skillshare/internal/skillpkg"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	// Best-effort refresh so UI reflects external config edits without restart.
	// Keep endpoint usable even when config is temporarily invalid.
	s.mu.Lock()
	_ = s.reloadConfig()
	cfgObj := any(s.cfg)
	if s.IsProjectMode() {
		cfgObj = s.projectCfg
	}
	s.mu.Unlock()

	raw, err := os.ReadFile(s.configPath())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read config: "+err.Error())
		return
	}

	writeJSON(w, map[string]any{
		"config":   cfgObj,
		"raw":      string(raw),
		"revision": skillpkg.Digest(raw),
	})
}

var syncModes = []string{"merge", "copy", "symlink"}

// handlePatchConfig — PATCH /api/config
// Sets single settings the Settings page owns, so the UI never rewrites the whole YAML.
// All fields live in the global config only; project mode has no default mode, log limit or backup limits.
func (s *Server) handlePatchConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var body struct {
		Mode            *string `json:"mode"`
		LogMaxEntries   *int    `json:"logMaxEntries"`
		BackupMaxCount  *int    `json:"backupMaxCount"`
		BackupMaxSizeMB *int64  `json:"backupMaxSizeMB"`
		AutoUpdateCheck *bool   `json:"autoUpdateCheck"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Mode == nil && body.LogMaxEntries == nil && body.BackupMaxCount == nil && body.BackupMaxSizeMB == nil && body.AutoUpdateCheck == nil {
		writeError(w, http.StatusBadRequest, "mode, logMaxEntries, backupMaxCount, backupMaxSizeMB or autoUpdateCheck is required")
		return
	}
	if body.Mode != nil && !slices.Contains(syncModes, *body.Mode) {
		writeError(w, http.StatusBadRequest, "invalid mode: "+*body.Mode)
		return
	}
	if body.LogMaxEntries != nil && *body.LogMaxEntries < 0 {
		writeError(w, http.StatusBadRequest, "logMaxEntries cannot be negative")
		return
	}
	if body.BackupMaxCount != nil && *body.BackupMaxCount < 0 || body.BackupMaxSizeMB != nil && *body.BackupMaxSizeMB < 0 {
		writeError(w, http.StatusBadRequest, "backup limits cannot be negative")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.IsProjectMode() {
		writeError(w, http.StatusBadRequest, "these settings are global only")
		return
	}
	// /api/config skips the auto-reload middleware, so pick up outside edits before writing.
	_ = s.reloadConfig()
	if body.AutoUpdateCheck != nil && s.cfg.Updates.Policy().EnvOverride {
		writeError(w, http.StatusConflict, "automatic update checks are controlled by "+config.AutoUpdateCheckEnv)
		return
	}
	args := map[string]any{"scope": "ui"}
	if body.Mode != nil {
		// Targets that inherit the mode must still be able to honour their naming.
		for name, t := range s.cfg.Targets {
			sc := t.SkillsConfig()
			if err := config.TargetNamingModeError(sc.TargetNaming, cmp.Or(sc.Mode, *body.Mode)); err != nil && sc.IsEnabled() {
				writeError(w, http.StatusBadRequest, "target "+name+": "+err.Error())
				return
			}
		}
		if err := cmp.Or(s.cfg.ProjectNamingError(s.cfg.Projects, *body.Mode), s.cfg.SharedProjectsNamingError(*body.Mode)); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.cfg.Mode = *body.Mode
		args["mode"] = *body.Mode
	}
	if body.AutoUpdateCheck != nil {
		s.cfg.Updates.AutoCheck = body.AutoUpdateCheck
		args["auto_check"] = *body.AutoUpdateCheck
	}
	if body.LogMaxEntries != nil {
		s.cfg.Log.MaxEntries = body.LogMaxEntries
		args["log_max_entries"] = *body.LogMaxEntries
	}
	if body.BackupMaxCount != nil {
		s.cfg.Backup.MaxCount = body.BackupMaxCount
		args["backup_max_count"] = *body.BackupMaxCount
	}
	if body.BackupMaxSizeMB != nil {
		s.cfg.Backup.MaxSizeMB = body.BackupMaxSizeMB
		args["backup_max_size_mb"] = *body.BackupMaxSizeMB
	}
	if err := s.saveConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save config: "+err.Error())
		return
	}

	s.writeOpsLog("config-patch", "ok", start, args, "")
	writeJSON(w, map[string]any{"mode": s.cfg.Mode, "logMaxEntries": s.cfg.Log.MaxEntries})
}

func (s *Server) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	release, err := s.takeProjectLock(r.Context())
	if err != nil {
		writeLockError(w, err)
		return
	}
	defer release()
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	// The edit may drop projects; their git exclude blocks are cleared below.
	var before []string
	for root := range s.cfg.Projects {
		before = append(before, root)
	}

	var body struct {
		Raw      string  `json:"raw"`
		Revision *string `json:"revision"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	// Validate YAML syntax + semantic validation before saving
	var warnings []string
	if s.IsProjectMode() {
		var testCfg config.ProjectConfig
		if err := yaml.Unmarshal([]byte(body.Raw), &testCfg); err != nil {
			writeError(w, http.StatusBadRequest, "invalid YAML: "+err.Error())
			return
		}
		if err := plugin.Validate([]byte(body.Raw), nil); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		w2, validErr := config.ValidateProjectConfig(&testCfg, s.projectRoot)
		if validErr == nil {
			validErr = config.ValidateMCP(testCfg.MCP, config.MCPValidation{ConfigPath: s.configPath(), External: testCfg.Sources.MCP, Project: true})
		}
		if validErr == nil {
			validErr = hooks.ValidateSection(&testCfg.Hooks, s.configPath(), true, nil)
		}
		if validErr != nil {
			writeError(w, http.StatusBadRequest, validErr.Error())
			return
		}
		warnings = w2
	} else {
		testCfg, err := config.DecodeReadOnly(s.configPath(), []byte(body.Raw))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid YAML: "+err.Error())
			return
		}
		// /api/config skips the auto-reload middleware, so s.cfg can miss outside edits.
		saved := s.cfg
		if onDisk, err := config.LoadReadOnlyPath(s.configPath()); err == nil {
			saved = onDisk
		}
		testCfg.ReplaceFor(saved)
		// An account of an Agent is a target for plugins under the name the config gives it.
		if err := plugin.Validate([]byte(body.Raw), testCfg.AgentConfigDirTargetAgents()); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		w2, validErr := config.ValidateConfig(testCfg)
		if validErr == nil {
			validErr = testCfg.ValidateProjectsForSave(true)
		}
		if validErr == nil {
			validErr = config.ValidateMCP(testCfg.MCP, config.MCPValidation{ConfigPath: s.configPath(), External: testCfg.Sources.MCP, Accounts: testCfg.AgentConfigDirTargets()})
		}
		if validErr == nil {
			validErr = hooks.ValidateSection(&testCfg.Hooks, s.configPath(), false, testCfg.AgentConfigDirTargetAgents())
		}
		if validErr != nil {
			writeError(w, http.StatusBadRequest, validErr.Error())
			return
		}
		warnings = w2
	}

	// Write a symlinked config's target; a project config must stay inside the project.
	configPath := s.configPath()
	path, err := utils.ConfigWritePath(configPath, s.IsProjectMode())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusInternalServerError, "failed to read config: "+err.Error())
		return
	}
	if body.Revision != nil && *body.Revision != skillpkg.Digest(current) {
		writeCodedError(w, http.StatusConflict, "config_changed", "config.yaml changed since it was loaded", nil)
		return
	}
	if err == nil {
		if err := backupConfig(configPath, path, current); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to back up config: "+err.Error())
			return
		}
	}
	if err := config.WriteFile(path, []byte(body.Raw)); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write config: "+err.Error())
		return
	}

	if err := s.reloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, "config saved but failed to reload: "+err.Error())
		return
	}
	s.reconcileGitExclude(true)
	s.clearRemovedGitExclude(before)

	s.writeOpsLog("config", "ok", start, map[string]any{
		"scope": "ui",
	}, "")

	writeJSON(w, map[string]any{
		"success":  true,
		"warnings": warnings,
	})
}

// backupConfig adds the config a save is about to replace to the file history.
func backupConfig(configPath, writePath string, data []byte) error {
	// Restore must update the linked file without replacing the link.
	if utils.IsSymlinkOrJunction(configPath) {
		configPath = writePath
	}
	// History is looked up by absolute path, and SKILLSHARE_CONFIG may be relative.
	abs, err := filepath.Abs(configPath)
	if err != nil {
		return err
	}
	return syncpkg.BackupContent(abs, data, syncpkg.BackupReasonEdit)
}

func (s *Server) handleAvailableTargets(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	projectRoot := s.projectRoot
	targets := s.cloneTargets()
	s.mu.RUnlock()

	isProjectMode := projectRoot != ""

	// The plain targets' defaults, which an account's shell must not move into the account.
	plain := &config.Config{Targets: targets}
	var defaults map[string]config.TargetConfig
	var projectTools map[string]config.ProjectDetection
	if isProjectMode {
		defaults = config.ProjectTargets()
		projectTools = config.DetectProjectTargets(projectRoot, config.GroupedProjectTargets())
	} else {
		defaults = plain.DefaultTargets()
	}

	type availTarget struct {
		Name      string `json:"name"`
		Path      string `json:"path"`
		AgentPath string `json:"agentPath,omitempty"`
		// ConfigDir is set when a target can be another config directory of this Agent.
		ConfigDir string `json:"configDir,omitempty"`
		Installed bool   `json:"installed"`
		Detected  bool   `json:"detected"`
		// ReadsFrom names the configured targets with skills on whose skills
		// folder this tool already reads.
		ReadsFrom []string `json:"readsFrom,omitempty"`
		// InstructionsFile is the file name of the tool's instructions file
		// (AGENTS.md, GEMINI.md, ...), empty when it has none.
		InstructionsFile string `json:"instructionsFile,omitempty"`
		// InstructionsPath is that file's default path, for the add dialog's list of writes.
		InstructionsPath string `json:"instructionsPath,omitempty"`
		// ReadBy names the other tools, on this machine or configured, whose
		// default scan paths include this tool's skills folder.
		ReadBy []string `json:"readBy,omitempty"`
	}

	var agentDefaults map[string]config.TargetConfig
	if isProjectMode {
		agentDefaults = config.ProjectAgentTargets()
	} else {
		agentDefaults = plain.DefaultAgentTargets()
	}

	items := make([]availTarget, 0, len(defaults))
	for name, tc := range defaults {
		_, installed := targets[config.ResolveTargetKey(targets, name)]
		// Check whether the tool is set up: in a project, the folders and files
		// init -p looks for under the project root; globally, its declared detect
		// dir, else the parent of the skills path.
		detected := false
		if !installed && isProjectMode {
			// Match project init even when the dashboard runs outside the project.
			detected = projectTools[name].Found
		} else if !installed && name == "gemini" {
			detected = config.GeminiCLIInstalled()
		} else if !installed {
			probe := config.DetectDir(name)
			if probe == "" {
				probe = filepath.Dir(tc.Path)
			}
			if _, err := os.Stat(probe); err == nil {
				detected = true
			}
		}
		item := availTarget{
			Name:      name,
			Path:      tc.Path,
			Installed: installed,
			Detected:  detected,
			ReadsFrom: config.SkillsReadFrom(targets, name, projectRoot),
		}
		if agentTC, ok := agentDefaults[name]; ok {
			item.AgentPath = agentTC.Path
		}
		if it, ok := plain.LookupInstructions(name, isProjectMode); ok {
			item.InstructionsFile = filepath.Base(it.Path)
			item.InstructionsPath = it.Path
		}
		if !isProjectMode {
			// The folder the target's paths are in, so the account preview can move them.
			if item.ConfigDir = config.AgentConfigDir(name); item.ConfigDir != "" {
				if home := plain.AgentHomeOverride(name); home != "" {
					item.ConfigDir = home
				}
			}
		}
		items = append(items, item)
	}

	// Who reads each folder, so a shared folder (universal) can show the tools it serves.
	present := func(it availTarget) bool { return it.Installed || it.Detected }
	for i := range items {
		folder := filepath.Clean(config.ExpandPath(items[i].Path))
		for _, other := range items {
			if other.Name == items[i].Name || !present(other) {
				continue
			}
			for _, p := range config.TargetScanPaths(other.Name, targets[other.Name], isProjectMode) {
				if filepath.Clean(config.ExpandPath(p)) == folder {
					items[i].ReadBy = append(items[i].ReadBy, other.Name)
					break
				}
			}
		}
		slices.Sort(items[i].ReadBy)
	}

	writeJSON(w, map[string]any{"targets": items})
}
