package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"skillshare/internal/config"
	"skillshare/internal/sync"

	versioncheck "skillshare/internal/version"
)

// Check status constants.
const (
	checkPass    = "pass"
	checkWarning = "warning"
	checkError   = "error"
	checkInfo    = "info"
	// checkPending is only streamed, for a check still running in the background.
	checkPending = "pending"
)

// doctorCheck represents a single health check result for JSON output.
type doctorCheck struct {
	Name            string   `json:"name"`
	Status          string   `json:"status"` // checkPass, checkWarning, checkError
	Message         string   `json:"message"`
	Details         []string `json:"details,omitempty"`
	Suggestions     []string `json:"suggestions,omitempty"`
	UpdateAvailable bool     `json:"update_available,omitempty"`
	// Overlaps lets the dashboard word cross_target_discovery in its own language.
	Overlaps []sync.PathOverlap `json:"overlaps,omitempty"`
}

type doctorOutput struct {
	AgentCLIs []doctorAgentCLI `json:"agent_clis,omitempty"`
	Checks    []doctorCheck    `json:"checks"`
	Summary   doctorSummary    `json:"summary"`
	Version   *doctorVersion   `json:"version,omitempty"`
}

type doctorSummary struct {
	Total    int `json:"total"`
	Pass     int `json:"pass"`
	Warnings int `json:"warnings"`
	Errors   int `json:"errors"`
	Info     int `json:"info"`
}

type doctorVersion struct {
	Current         string `json:"current"`
	Latest          string `json:"latest,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
	DevMode         bool   `json:"dev_mode,omitempty"`
}

// doctorStreamEnv makes doctor --json also print each check as one
// {"check": ...} line the moment it is found, before the full result. The
// dashboard sets it to show checks while slower ones still run.
const doctorStreamEnv = "_SKILLSHARE_DOCTOR_STREAM"

func doctorCheckStream(out io.Writer) func(doctorCheck) {
	if os.Getenv(doctorStreamEnv) != "1" {
		return nil
	}
	enc := json.NewEncoder(out)
	return func(check doctorCheck) {
		_ = enc.Encode(struct {
			Check doctorCheck `json:"check"`
		}{check})
	}
}

// buildDoctorOutput assembles the final JSON from collected checks.
// Counts are derived from the checks slice (not from result.errors/warnings)
// because check-level counts may differ from the text-mode counters when a
// single check function calls addError/addWarning multiple times.
func buildDoctorOutput(result *doctorResult) doctorOutput {
	var pass, warnings, errors, info int
	for _, c := range result.checks {
		switch c.Status {
		case checkPass:
			pass++
		case checkWarning:
			warnings++
		case checkError:
			errors++
		case checkInfo:
			info++
		}
	}
	return doctorOutput{
		AgentCLIs: result.agentCLIs,
		Checks:    result.checks,
		Summary: doctorSummary{
			Total:    len(result.checks),
			Pass:     pass,
			Warnings: warnings,
			Errors:   errors,
			Info:     info,
		},
	}
}

// finalizeDoctorJSON writes the JSON output and returns an appropriate error.
// Shared by cmdDoctorGlobal and cmdDoctorProject.
func finalizeDoctorJSON(restoreUI func(), result *doctorResult, updateCh <-chan *versioncheck.CheckResult) error {
	// Before restoreUI: recording a check may print rows that JSON mode silences.
	result.finishLater()
	restoreUI()
	updateResult := <-updateCh
	if !config.AutoUpdateCheckEnabled() {
		updateResult = nil
		quiet := *result
		quiet.checks = nil
		for _, check := range result.checks {
			if !check.UpdateAvailable {
				quiet.checks = append(quiet.checks, check)
			}
		}
		result = &quiet
	}
	output := buildDoctorOutput(result)
	output.Version = &doctorVersion{Current: version}
	if updateResult != nil && updateResult.UpdateAvailable {
		output.Version.Latest = updateResult.LatestVersion
		output.Version.UpdateAvailable = true
	}
	if version == "" || version == "dev" {
		output.Version.DevMode = true
		if updateResult != nil {
			output.Version.Latest = "dev-ui-flow"
			output.Version.UpdateAvailable = true
		}
	}
	if result.errors > 0 {
		return writeJSONResult(output, fmt.Errorf("doctor found %d error(s)", result.errors))
	}
	return writeJSON(output)
}
