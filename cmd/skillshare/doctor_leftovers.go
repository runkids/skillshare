package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// previousCopyName captures the skill a leftover is the previous copy of.
var previousCopyName = regexp.MustCompile(`^\.skillshare-(.+)\.old\.[0-9a-z]+$`)

// checkLeftovers reports the folders an interrupted install, update or collect
// left in the source. Nothing else shows them, and one can be the only copy of
// a skill, so doctor names them and leaves the removal to the user.
func checkLeftovers(source string, walk sourcewalk.Options, isProject bool, result *doctorResult) {
	leftovers := sourcewalk.StagingDirs(source, walk)
	if len(leftovers) == 0 {
		return
	}

	details := make([]string, len(leftovers))
	var removable, suggestions []string
	for i, rel := range leftovers {
		what := "unfinished copy"
		remove := true
		if m := previousCopyName.FindStringSubmatch(filepath.Base(rel)); m != nil {
			skill := filepath.Join(filepath.Dir(rel), m[1])
			what = "previous copy of " + filepath.ToSlash(skill)
			if _, err := os.Lstat(filepath.Join(utils.ResolveSymlink(source), skill)); os.IsNotExist(err) {
				what += ", which is missing"
				remove = false
				suggestions = append(suggestions, fmt.Sprintf("Rename %s to %s to get the skill back", filepath.ToSlash(rel), filepath.ToSlash(skill)))
			}
		}
		if remove {
			removable = append(removable, shellArg(filepath.ToSlash(rel)))
		}
		details[i] = filepath.ToSlash(rel) + ": " + what
	}

	msg := plural(len(leftovers), "folder") + " left by an interrupted install, update or collect"
	ui.Row(ui.MarkWarn, "Leftovers", msg, doctorWidth)
	indent := strings.Repeat(" ", doctorWidth+4)
	for _, d := range details {
		fmt.Println(indent + theme.Dim().Render(d))
	}
	for _, s := range suggestions {
		fmt.Println(indent + theme.Dim().Render(s))
	}
	if len(removable) > 0 {
		modeFlag := " --global"
		if isProject {
			modeFlag = " --project"
		}
		cmd := "skillshare uninstall " + strings.Join(removable, " ") + modeFlag
		suggestions = append(suggestions, cmd)
		result.suggest(cmd, "move leftover folders to trash")
	}
	result.addWarning()
	result.addCheckWithSuggestions("leftover_folders", checkWarning, msg, details, suggestions)
}
