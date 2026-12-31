package memory

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	syncpkg "skillshare/internal/sync"
)

// RestoreBackup puts a saved version of any file back, as RestoreFileBackup does.
// When the file is a note, the log of its folder records that; log says why it
// could not, with the note restored all the same. A version that would bring a
// credential back into a note or a handoff is refused; any other file is not
// looked at.
func RestoreBackup(path, id string, unlink bool) (saved string, log LogFailure, err error) {
	return RestoreBackupIn("", path, id, unlink)
}

// RestoreBackupIn also checks the caller's configured memory folder. An external
// extras source need not have a project config in any ancestor.
func RestoreBackupIn(memoryRoot, path, id string, unlink bool) (saved string, log LogFailure, err error) {
	root, rel := noteAtIn(memoryRoot, path)
	if root == "" {
		if !syncpkg.IsHandoffPath(path) {
			saved, err = syncpkg.RestoreFileBackup(path, id, unlink)
			return saved, log, err
		}
		root, rel = filepath.Dir(path), filepath.Base(path)
		before, _ := Read(root, rel)
		saved, err = syncpkg.RestoreFileBackupIf(path, id, unlink, refuseSecretBackup(before.Content, ""))
		return saved, log, err
	}
	lock, err := lockWrites()
	if err != nil {
		return "", log, err
	}
	defer lock.Close()
	before, beforeErr := Read(root, rel)
	name := ""
	if beforeErr != nil {
		name = rel
	}
	if saved, err = syncpkg.RestoreFileBackupIf(path, id, unlink, refuseSecretBackup(before.Content, name)); err != nil {
		return saved, log, err
	}
	after, afterErr := Read(root, rel)
	// A link put back is no note.
	if afterErr == nil && (beforeErr != nil || before.Version != after.Version) {
		log = logChange(root, logEvent{kind: eventRestore, path: rel})
	}
	return saved, log, nil
}

// refuseSecretBackup compares a saved version with what the file says now. name is
// the path a restore would create again, if any.
func refuseSecretBackup(now, name string) func([]byte) error {
	return func(content []byte) error {
		if holdsSecret(name) || refuseSecret(now, string(content)) != nil {
			return ErrSecretBackup
		}
		return nil
	}
}

// noteAt finds the memory folder that holds a file: that of the project around
// it, or the global one. Both are empty when the file is no note. It is asked about
// any file and any project above it, so it must not write, not even a migration.
func noteAt(file string) (root, rel string) {
	return noteAtIn("", file)
}

func noteAtIn(memoryRoot, file string) (root, rel string) {
	if !strings.EqualFold(filepath.Ext(file), ".md") {
		return "", ""
	}
	in := func(dir string, err error) bool {
		if err != nil || dir == "" {
			return false
		}
		r, err := filepath.Rel(dir, file)
		if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			return false
		}
		root, rel = dir, filepath.ToSlash(r)
		return true
	}
	if in(memoryRoot, nil) {
		return root, rel
	}
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(config.ProjectConfigPath(dir)); err == nil {
			if cfg, err := config.LoadProjectReadOnly(dir); err == nil && in(ProjectRoot(cfg, dir)) {
				return root, rel
			}
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	if cfg, err := config.LoadReadOnly(); err == nil && in(GlobalRoot(cfg)) {
		return root, rel
	}
	// The global Files view can restore backups from detached project sources.
	// Only a declared library or a Skillshare log opts into notebook handling.
	for dir := filepath.Dir(file); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, indexName)); err != nil {
			if _, err := os.Lstat(filepath.Join(dir, "INDEX.md")); err != nil {
				continue
			}
		}
		lib, err := openLibrary(dir)
		if err == nil && (lib.okf || lib.log) && in(dir, nil) {
			return root, rel
		}
	}
	return "", ""
}

// CheckBackupRestore previews the same credential check as a restore. The
// restore checks again under the write lock against the bytes it will publish.
func CheckBackupRestore(memoryRoot, path string, data []byte) error {
	root, rel := noteAtIn(memoryRoot, path)
	if root == "" {
		if !syncpkg.IsHandoffPath(path) {
			return nil
		}
		root, rel = filepath.Dir(path), filepath.Base(path)
	}
	before, err := Read(root, rel)
	name := ""
	if err != nil {
		name = rel
	}
	return refuseSecretBackup(before.Content, name)(data)
}
