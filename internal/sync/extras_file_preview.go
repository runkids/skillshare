package sync

import (
	"fmt"
	"os"
	"strings"
)

// PreviewExtraFile renders through the same dry run as sync. A non-nil
// previous value represents an earlier step on this file in the same plan.
func PreviewExtraFile(f ExtraFile, projectRoot, before string, previous *string, overwriteEdited bool) (string, error) {
	f.projectRoot = projectRoot
	f.previewBase = previous
	var result *ExtraResult
	var err error
	if overwriteEdited && isContentBlockMode(f.Mode) {
		result, err = applyExtraBlock(f, true, true)
	} else {
		result, err = SyncExtraFile(f, true, projectRoot)
	}
	if err != nil {
		return "", err
	}
	if result.Skipped != 0 {
		return "", fmt.Errorf("%s", strings.Join(result.Warnings, "; "))
	}
	if result.planned != nil {
		return *result.planned, nil
	}
	switch f.Mode {
	case "symlink", "merge", "copy":
		data, err := os.ReadFile(f.Source)
		return string(data), err
	}
	return before, nil
}
