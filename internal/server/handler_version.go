package server

import (
	"net/http"

	"skillshare/internal/config"
	versioncheck "skillshare/internal/version"
)

func (s *Server) handleUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	policy, err := config.ReadUpdatePolicy()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, policy)
}

func (s *Server) handleVersionCheck(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	projectRoot := s.projectRoot
	s.mu.RUnlock()

	isProjectMode := projectRoot != ""
	policy, err := config.ReadUpdatePolicy()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	manual := r.URL.Query().Get("manual") == "true"
	check := policy.Enabled || manual

	cliVersion := versioncheck.Version
	method := detectUIInstallMethod()
	cliUpdateAvailable, cliCheckFailed := false, false
	var cliLatest *string
	cliDevMode := cliVersion == "" || cliVersion == "dev"

	// Dev builds expose a simulated update so the browser update/restart flow can be tested.
	if check && cliDevMode {
		latest := "dev-ui-flow"
		cliUpdateAvailable = true
		cliLatest = &latest
	} else if check {
		var result *versioncheck.CheckResult
		if manual {
			var err error
			result, err = versioncheck.CheckNow(cliVersion, method)
			if err != nil {
				writeError(w, http.StatusBadGateway, err.Error())
				return
			}
		} else {
			result = versioncheck.Check(cliVersion, method)
			cliCheckFailed = versioncheck.LastCheckFailed()
		}
		if result != nil {
			// CLI version check (uses 24h cache)
			cliUpdateAvailable = result.UpdateAvailable
			cliLatest = &result.LatestVersion
		}
	}

	// `skillshare upgrade` updates both everywhere but leaves a Nix-store,
	// PyPI or pixi CLI to its package manager, so the dialog also says how
	// that manager updates it.
	var nixUpgradeCommand, pypiUpgradeCommand, pixiUpgradeCommand *string
	if command := method.UpgradeCommand(); method.IsNix() {
		nixUpgradeCommand = &command
	} else if method.IsPyPI() {
		pypiUpgradeCommand = &command
	} else if method.IsPixi() {
		pixiUpgradeCommand = &command
	}

	// Skill version (local) — always check global source for built-in skill
	skillSourceDir, skillWalk := source, s.skillsWalk()
	if isProjectMode {
		if globalCfg, err := config.LoadReadOnly(); err == nil {
			skillSourceDir, skillWalk = globalCfg.EffectiveSkillsSource(), globalCfg.SkillsWalk()
		}
	}
	skill, _ := versioncheck.FindLocalSkill(skillSourceDir, skillWalk)
	skillVersion, skillDisabled := skill.Version, skill.Disabled

	// Skill version (remote) — uses 24h cache unless manual
	var skillLatest *string
	skillUpdateAvailable := false
	if check && skillVersion != "" && (manual || config.AutoUpdateCheckEnabled()) {
		var remote string
		if manual {
			remote = versioncheck.FetchRemoteSkillVersion()
			if remote == "" {
				writeError(w, http.StatusBadGateway, "failed to check built-in skill version")
				return
			}
			versioncheck.SaveRemoteSkillVersion(remote)
		} else {
			remote = versioncheck.CachedRemoteSkillVersion()
		}
		if remote != "" {
			skillLatest = &remote
			skillUpdateAvailable = versioncheck.SkillOutdated(skillVersion, remote)
		}
	}

	if !manual {
		policy, err = config.ReadUpdatePolicy()
		if err != nil || !policy.Enabled {
			cliLatest, skillLatest = nil, nil
			cliUpdateAvailable, skillUpdateAvailable, cliCheckFailed = false, false, false
		}
	}
	writeJSON(w, map[string]any{
		"autoCheckEnabled":     policy.Enabled,
		"autoCheckConfigured":  policy.Configured,
		"autoCheckEnvOverride": policy.EnvOverride,
		"cliVersion":           cliVersion,
		"cliLatest":            cliLatest,
		"cliUpdateAvailable":   cliUpdateAvailable,
		"cliCheckFailed":       cliCheckFailed,
		"cliDevMode":           cliDevMode,
		"nixUpgradeCommand":    nixUpgradeCommand,
		"pypiUpgradeCommand":   pypiUpgradeCommand,
		"pixiUpgradeCommand":   pixiUpgradeCommand,
		"skillVersion":         skillVersion,
		"skillDisabled":        skillDisabled,
		"skillLatest":          skillLatest,
		"skillUpdateAvailable": skillUpdateAvailable,
	})
}
