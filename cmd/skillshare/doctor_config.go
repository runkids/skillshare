package main

import (
	"fmt"
	"maps"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/ui"
)

// configSyncProblems returns the config problems that make `skillshare sync`
// refuse a global config, one line each: problems with the whole config first,
// then the problems of each target whose own settings are wrong. Sync uses the
// same validation, so doctor and sync cannot disagree about them (#1850).
func configSyncProblems(cfg *config.Config) []string {
	_, invalid, err := config.ValidateConfigForSync(cfg)
	return configProblemLines(err, invalid)
}

// projectConfigSyncProblems is configSyncProblems for a project config.
func projectConfigSyncProblems(cfg *config.ProjectConfig, projectRoot string) []string {
	_, invalid, err := config.ValidateProjectConfigForSync(cfg, projectRoot)
	return configProblemLines(err, invalid)
}

func configProblemLines(err error, invalid map[string]error) []string {
	var lines []string
	if err != nil {
		lines = append(lines, err.Error())
	}
	for _, name := range slices.Sorted(maps.Keys(invalid)) {
		lines = append(lines, fmt.Sprintf("%s: %v", name, invalid[name]))
	}
	return lines
}

// reportConfigProblems records config problems as errors of the config check.
// Sync refuses these, so doctor must not pass the config row.
func reportConfigProblems(problems []string, result *doctorResult) {
	if len(problems) == 0 {
		return
	}
	// One error for the config check, as doctor --json counts one error per check.
	result.addError()
	result.addCheck("config_sync", checkError, "Config has settings sync refuses", problems)
}

// configRow prints the Config row of the Environment section: the file path,
// or a failure naming the problems when sync refuses the config.
func configRow(path string, problems []string) {
	if len(problems) == 0 {
		ui.Row(ui.MarkOK, "Config", shortenPath(path), doctorWidth)
		return
	}
	ui.Row(ui.MarkFail, "Config", shortenPath(path)+ui.DimText(" · sync refuses this config"), doctorWidth)
	for _, problem := range problems {
		ui.Note(problem)
	}
}
