package main

import (
	"fmt"
	"strings"

	"skillshare/internal/duplicates"
	"skillshare/internal/install"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
)

// checkDuplicateInstalls reports skills installed more than once from the same
// repo path. Every copy syncs, and a target exclude written for one copy's
// name misses the others (#1201).
func checkDuplicateInstalls(source string, discovered []sync.DiscoveredSkill, isProject bool, result *doctorResult) {
	if discovered == nil {
		return
	}
	sets := findDuplicates(source, discovered)
	if len(sets) == 0 {
		result.addCheck("duplicate_installs", checkPass, "No skill is installed twice", nil)
		return
	}

	details := make([]string, len(sets))
	listed := make([]string, len(sets))
	var disable []string
	for i, s := range sets {
		rels := make([]string, len(s.Copies))
		for j, c := range s.Copies {
			rels[j] = c.RelPath
		}
		listed[i] = strings.Join(rels, ", ")
		details[i] = s.Repo + " " + s.Subdir + ": " + listed[i]
		disable = append(disable, rels[1:]...)
	}
	verb := "are"
	if len(sets) == 1 {
		verb = "is"
	}
	msg := fmt.Sprintf("%s %s installed %s from the same repo and path", plural(len(sets), "skill"), verb, installedTimes(sets))

	ui.Row(ui.MarkWarn, "Duplicates", msg, doctorWidth)
	indent := strings.Repeat(" ", doctorWidth+4)
	width := 0
	for _, s := range sets {
		width = max(width, len(s.Subdir))
	}
	for i, s := range sets {
		fmt.Println(indent + theme.Dim().Render(fmt.Sprintf("%-*s  %s", width, s.Subdir, listed[i])))
		if i == len(sets)-1 || sets[i+1].Repo != s.Repo {
			fmt.Println(indent + theme.Dim().Render("from "+s.Repo+"; every copy syncs to every target"))
		}
	}

	// The scope flag keeps the command on this source: run inside a project,
	// a bare disable would pick the project's .skillignore.
	modeFlag := " --global"
	if isProject {
		modeFlag = " --project"
	}
	cmd := "skillshare disable " + strings.Join(disable, " ") + modeFlag
	result.addWarning()
	result.addCheckWithSuggestions("duplicate_installs", checkWarning, msg, details, []string{cmd})
	result.suggest(cmd, keepReason(sets))
}

// findDuplicates finds the skills of discovered installed more than once,
// reading the source's metadata.
func findDuplicates(source string, discovered []sync.DiscoveredSkill) []duplicates.Set {
	return duplicates.Find(discovered, install.LoadMetadataOrNew(source).GetExact)
}

// installedTimes is "twice" when every set has two copies, else "more than once".
func installedTimes(sets []duplicates.Set) string {
	for _, s := range sets {
		if len(s.Copies) != 2 {
			return "more than once"
		}
	}
	return "twice"
}

// keepReason explains which copies the suggested disable keeps.
func keepReason(sets []duplicates.Set) string {
	folder := sets[0].Copies[0].Folder
	for _, s := range sets {
		if s.Copies[0].Folder != folder {
			return "keep one copy of each"
		}
	}
	if folder == "" {
		return "keep one copy of each"
	}
	return "keep the " + folder + "/ copies"
}
