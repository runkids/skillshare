package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sync"
)

// syncDriftChecks runs the target and drift checks the way doctor does and
// returns the recorded checks by name.
func syncDriftChecks(t *testing.T, source string, cfg *config.Config) (*doctorResult, map[string]doctorCheck) {
	t.Helper()
	discovered, err := sync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	result := &doctorResult{}
	captureStdout(t, func() {
		cache := checkTargets(cfg, result, false, "", discovered, true)
		checkSyncDrift(cfg, result, discovered, cache)
	})
	byName := make(map[string]doctorCheck, len(result.checks))
	for _, c := range result.checks {
		byName[c.Name] = c
	}
	return result, byName
}

// An empty target holds none of the skills, so doctor must report them all as
// not synced instead of passing the drift check.
func TestCheckSyncDrift_EmptyTargetReportsEverySkillNotSynced(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, tc := range []struct {
			name   string
			create bool
		}{
			{name: "target folder exists", create: true},
			{name: "target folder missing", create: false},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				source := t.TempDir()
				for _, name := range []string{"alpha", "beta", "gamma"} {
					writeSkill(t, source, name)
				}
				targetPath := filepath.Join(t.TempDir(), "skills")
				if tc.create {
					if err := os.MkdirAll(targetPath, 0o755); err != nil {
						t.Fatal(err)
					}
				}
				cfg := &config.Config{Source: source, AgentsSource: t.TempDir(), Mode: mode, Targets: map[string]config.TargetConfig{
					"claude": {Path: targetPath},
				}}

				_, checks := syncDriftChecks(t, source, cfg)

				drift, ok := checks["sync_drift"]
				if !ok {
					t.Fatalf("sync_drift check missing: %+v", checks)
				}
				if drift.Status != checkWarning {
					t.Fatalf("sync_drift status = %q, want warning (%+v)", drift.Status, drift)
				}
				verb := "linked"
				if mode == "copy" {
					verb = "copied"
				}
				want := "claude: 3 skill(s) not synced (0/3 " + verb + ")"
				if len(drift.Details) != 1 || drift.Details[0] != want {
					t.Fatalf("sync_drift details = %v, want [%s]", drift.Details, want)
				}
			})
		}
	}
}

// Existing drift behavior stays: partial drift warns, a fully synced target
// passes, and a target with skills switched off expects nothing.
func TestCheckSyncDrift_SyncedAndDisabledTargetsPass(t *testing.T) {
	// firstSync also syncs agents and keeps backups under the user's home, so
	// point all of it at temporary folders.
	home := t.TempDir()
	for key, dir := range map[string]string{
		"HOME":              home,
		"USERPROFILE":       home,
		"XDG_CONFIG_HOME":   filepath.Join(home, ".config"),
		"XDG_DATA_HOME":     filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME":    filepath.Join(home, ".local", "state"),
		"SKILLSHARE_CONFIG": filepath.Join(home, ".config", "skillshare", "config.yaml"),
	} {
		t.Setenv(key, dir)
	}
	source := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		writeSkill(t, source, name)
	}
	targetPath := t.TempDir()
	disabled := false
	cfg := &config.Config{Source: source, AgentsSource: t.TempDir(), Mode: "merge", Targets: map[string]config.TargetConfig{
		"claude": {Path: targetPath, Agents: &config.ResourceTargetConfig{Path: filepath.Join(home, ".claude", "agents")}},
		"codex":  {Skills: &config.ResourceTargetConfig{Path: t.TempDir(), Enabled: &disabled}},
	}}

	// Nothing linked yet: one warning naming only the enabled target.
	_, checks := syncDriftChecks(t, source, cfg)
	drift := checks["sync_drift"]
	if drift.Status != checkWarning || len(drift.Details) != 1 || drift.Details[0] != "claude: 2 skill(s) not synced (0/2 linked)" {
		t.Fatalf("drift before sync = %+v", drift)
	}
	if strings.Contains(strings.Join(drift.Details, " "), "codex") {
		t.Fatalf("disabled target reported as drift: %v", drift.Details)
	}

	captureStdout(t, func() {
		if _, _, err := firstSync(cfg); err != nil {
			t.Fatal(err)
		}
	})

	_, checks = syncDriftChecks(t, source, cfg)
	drift = checks["sync_drift"]
	if drift.Status != checkPass || drift.Message != "No sync drift detected" {
		t.Fatalf("drift after sync = %+v, want pass", drift)
	}
}
