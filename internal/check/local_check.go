package check

import (
	"maps"
	"os"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

// LocalSourceStatus compares the files at a local install's recorded source
// path with the hashes recorded at install/update time. A relative source
// resolves against baseDir: project mode records sources as typed, relative to
// the project root. Pass "" when relative sources have no known base.
//
// Returns "update_available" when the source changed, "error" with a message
// when the source cannot be read, and "local" when there is nothing to
// compare against (not a local install, no recorded hashes, or a relative
// source without a base directory).
func LocalSourceStatus(entry *install.MetadataEntry, baseDir string) (status, message string) {
	if !entry.IsLocalSource() || len(entry.FileHashes) == 0 {
		return "local", ""
	}
	path, ok := install.RecordedLocalPath(entry.Source, baseDir)
	if !ok {
		return "local", ""
	}

	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return "error", "local source not found: " + path
	}
	// filepath.Walk does not follow a directory symlink at the source root.
	hashes, err := install.ComputeFileHashes(sourcewalk.Canonical(path))
	if err != nil {
		return "error", "cannot read local source: " + err.Error()
	}

	if maps.Equal(entry.LocalInstallFiles(hashes), entry.FileHashes) {
		return "up_to_date", ""
	}
	return "update_available", ""
}
