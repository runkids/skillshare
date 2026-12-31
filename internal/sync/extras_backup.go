package sync

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

// keepExtraBackups bounds the backups kept per replaced file.
const keepExtraBackups = 10

// extraBackupDir holds the backup history of one file, keyed by a digest of
// its absolute path: <state>/extras/backups/<digest>/<unix-nano>[.<reason>].bak
// (the fixed-width time prefix keeps name order time order), plus a
// "path" file naming the original. The state at attach time is recorded as a
// "created" marker (no file existed), a "restore" copy of the file that was
// replaced, or a "restore-link" naming the target of a replaced symlink;
// restore uses only that record, never a newer history backup.
func extraBackupDir(path string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(path)))
	root := fileBackupsRoot()
	if IsHandoffPath(path) {
		root = handoffBackupsRoot()
	}
	return filepath.Join(root, fmt.Sprintf("%x", sum[:8]))
}

// Why a history backup was taken; stored in its file name.
const (
	BackupReasonConvert = "convert" // before a file is converted to or renamed as AGENTS.md
	BackupReasonShim    = "shim"    // before @AGENTS.md is added to a project file
	BackupReasonImport  = "import"  // before an @import line is added
	BackupReasonEdit    = "edit"    // before a dashboard or MCP edit
	BackupReasonDelete  = "delete"  // before a memory note is deleted
	BackupReasonCollect = "collect" // before a target's edit is collected into the shared file
	BackupReasonAttach  = "attach"  // the file replaced when a target was first attached
	BackupReasonRestore = "restore" // before an older version is restored
	BackupReasonPull    = "pull"    // before init's first pull of a repository replaces the file
	BackupReasonMigrate = "migrate" // before a sync drops settings a release retired
)

// Why a drift backup (an edit skillshare replaced) was taken.
const (
	DriftReasonOverwrite = "overwrite" // the edit was overwritten from the dashboard
	DriftReasonMode      = "mode"      // the edit was replaced by a mode switch
	DriftReasonRestore   = "restore"   // the edit was replaced by restoring the target
)

// A clock tick can cover several writes. Advance past the latest timestamp
// even when the reason changes, since retention sorts by the numeric prefix.
// Exclusive creation also protects a version created after the directory scan.
func writeExtraVersion(dir string, names []string, reason string, data []byte, perm os.FileMode) (string, error) {
	stamp := time.Now().UnixNano()
	if len(names) != 0 {
		last, err := strconv.ParseInt(extraBackupStamp(names[len(names)-1]), 10, 64)
		if err == nil && stamp <= last {
			stamp = last + 1
		}
	}
	suffix := ".bak"
	if reason != "" {
		suffix = "." + reason + suffix
	}
	for ; stamp > 0; stamp++ {
		name := fmt.Sprintf("%019d%s", stamp, suffix)
		dst := filepath.Join(dir, name)
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, writeErr := f.Write(data)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			_ = os.Remove(dst)
			return "", err
		}
		return name, nil
	}
	return "", errors.New("no available backup timestamp")
}

// backupExtraFile saves the current content of path before skillshare replaces
// it. A copy identical to the latest backup is not stored again.
func backupExtraFile(path, reason string) error {
	_, err := storeExtraBackup(path, reason)
	return err
}

// storeExtraBackup is backupExtraFile returning the new backup's file name,
// or "" when the content matched the latest backup.
func storeExtraBackup(path, reason string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("back up %s: %w", path, err)
	}
	return storeExtraBackupData(path, data, reason)
}

// storeExtraBackupData stores data, already read from path, as its backup.
func storeExtraBackupData(path string, data []byte, reason string) (string, error) {
	dir := extraBackupDir(path)
	names := extraBackupNames(dir)
	if latest, ok, _ := latestBackupData(dir, names); ok && bytes.Equal(latest, data) {
		return "", nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("back up %s: %w", path, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "path"), []byte(filepath.Clean(path)), 0644); err != nil {
		return "", fmt.Errorf("back up %s: %w", path, err)
	}
	perm := os.FileMode(0600)
	if reason == BackupReasonDelete {
		if info, err := os.Stat(path); err == nil {
			perm &= info.Mode().Perm()
		}
	}
	name, err := writeExtraVersion(dir, names, reason, data, perm)
	if err != nil {
		return "", fmt.Errorf("back up %s: %w", path, err)
	}
	// A restore might still fail. Keep its input until the write succeeds.
	if reason != BackupReasonRestore {
		pruneExtraBackups(path)
	}
	return name, nil
}

// backupExtraDrift saves an edited target that skillshare is about to relink.
// It lives apart from the regular backups so restore never picks it.
func backupExtraDrift(path, reason string) error {
	if err := saveExtraDrift(path, reason); err != nil {
		return err
	}
	pruneExtraBackups(path)
	return nil
}

func saveExtraDrift(path, reason string) error {
	data, err := os.ReadFile(path)
	// Preserve link identity even for a dangling link; never read its destination
	// as if it were an edited regular file.
	if dest, linkErr := os.Readlink(path); linkErr == nil {
		kind := "symlink"
		if info, statErr := os.Lstat(path); statErr == nil && info.Mode()&os.ModeSymlink == 0 && utils.IsLinkMode(path, info.Mode()) {
			kind = "junction"
		}
		data, err = []byte(kind+": "+dest+"\n"), nil
	}
	if err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	dir := filepath.Join(extraBackupDir(path), "drift")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	// The path file lets the file history find a target that has only drift backups.
	if err := os.WriteFile(filepath.Join(extraBackupDir(path), "path"), []byte(filepath.Clean(path)), 0644); err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	if _, err := writeExtraVersion(dir, extraBackupNames(dir), reason, data, 0600); err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	return nil
}

// backupExtraFolder saves every file and link in a folder that skillshare is
// about to replace, each in its own file history.
func backupExtraFolder(dir string) error {
	policy, policyErr := ReadFileRetention()
	saved := false
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("back up %s: %w", path, err)
		}
		if d.IsDir() {
			return nil
		}
		if err := saveExtraDrift(path, ""); err != nil {
			return err
		}
		saved = true
		if policyErr == nil && policy.MaxMB == 0 {
			pruneWithPolicy(path, policy)
		}
		return nil
	})
	// A size budget requires just one scan for the whole folder.
	if saved && policyErr == nil && policy.MaxMB > 0 {
		pruneWithPolicy("", policy)
	}
	return err
}

// extraBackupNames returns the backup file names of dir, oldest first.
func extraBackupNames(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".bak") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // zero-padded nanosecond prefixes sort by time
	return names
}

func latestExtraBackup(path string) ([]byte, bool, error) {
	dir := extraBackupDir(path)
	return latestBackupData(dir, extraBackupNames(dir))
}

func latestBackupData(dir string, names []string) ([]byte, bool, error) {
	if len(names) == 0 {
		return nil, false, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, names[len(names)-1]))
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// pruneExtraBackups is best effort: a backup that fails to delete only costs
// disk space.
func pruneExtraBackups(path string) {
	policy, err := ReadFileRetention()
	if err == nil {
		pruneWithPolicy(path, policy)
	}
}
func pruneWithPolicy(path string, policy FileRetention) {
	if policy == (FileRetention{}) {
		return
	}
	// Only a shared size budget needs a scan of unrelated histories.
	if policy.MaxMB > 0 {
		path = ""
	}
	items, err := cleanupCandidates(CleanupRequest{Action: "prune", Path: path}, policy, nil)
	if err != nil {
		return
	}
	for _, item := range items {
		_ = item.visit(nil)
	}
}

// Attach-time records, one per target path. Exactly one is kept at a time.
const (
	attachCreated         = "created"          // no file existed
	attachRestore         = "restore"          // copy of the file that was replaced
	attachRestoreJunction = "restore-junction" // original Windows junction
	attachRestoreLink     = "restore-link"     // link target of a symlink that was replaced
)

func markExtraCreated(path string) error {
	return recordExtraAttach(path, attachCreated, nil, 0644)
}

// recordExtraAttach writes the attach-time record name for path, replacing
// any other record.
func recordExtraAttach(path, name string, data []byte, perm os.FileMode) error {
	dir := extraBackupDir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "path"), []byte(filepath.Clean(path)), 0644); err != nil {
		return err
	}
	clearExtraAttach(path)
	return os.WriteFile(filepath.Join(dir, name), data, perm)
}

// recordExtraRestorePoint backs up the file at path when a target is attached
// over it and records that content as what restore puts back. An import line, left
// in the file by an earlier import mode, is not part of the user's file and is
// dropped from the record.
func recordExtraRestorePoint(f ExtraFile) error {
	path := f.Target
	if err := backupExtraFile(path, BackupReasonAttach); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		// What this extra put there before the mode switch (an import line or
		// a content block) is not the user's file; restoring must not bring it back.
		content := f.removeDuplicateOldBlock(string(data))
		managed := content != string(data)
		data = []byte(content)
		if stripped, changed := f.removeImport(content); changed {
			managed = true
			data = []byte(stripped)
		}
		// A damaged block cannot be told apart from the user's lines; keeping it
		// in the restore point would bring it back on detach.
		if _, findErr := f.findContentBlock(strings.Split(string(data), "\n")); findErr != nil {
			return findErr
		}
		if stripped, changed := f.removeContentBlock(string(data)); changed {
			managed = true
			data = []byte(stripped)
		}
		if managed {
			original, err := f.restoreMoved(string(data))
			if err != nil {
				return err
			}
			data = []byte(original)
		}
		err = recordExtraAttach(path, attachRestore, data, 0600)
	}
	if err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	return nil
}

// recordExtraRestoreLink records the symlink at path, which is not ours, as
// what restore puts back.
func recordExtraRestoreLink(path string) error {
	dest, err := os.Readlink(path)
	if err == nil {
		kind := attachRestoreLink
		if info, statErr := os.Lstat(path); statErr == nil && info.Mode()&os.ModeSymlink == 0 && utils.IsLinkMode(path, info.Mode()) {
			kind = attachRestoreJunction
		}
		err = recordExtraAttach(path, kind, []byte(dest), 0644)
	}
	if err != nil {
		return fmt.Errorf("back up %s: %w", path, err)
	}
	return nil
}

// extraAttached reports whether an attach-time state is recorded for path.
func extraAttached(path string) bool {
	dir := extraBackupDir(path)
	for _, name := range []string{attachCreated, attachRestore, attachRestoreLink, attachRestoreJunction} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}

// checkRenamedExtra stops a moved copy from becoming its own restore point
// on the next sync, or a moved link from being removed on detach. A matching
// relative path is a recovery hint, never authority to restore another file.
func (f ExtraFile) checkRenamedExtra() error {
	if (f.Mode != "copy" && f.Mode != "merge" && f.Mode != "symlink") || extraAttached(f.Target) {
		return nil
	}
	info, err := os.Lstat(f.Target)
	if err != nil || !info.Mode().IsRegular() && !f.isOurLink() {
		return nil
	}
	root := f.projectRoot
	if root == "" {
		// Detach also runs outside sync, without a project root.
		for dir := filepath.Dir(f.Source); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if _, ok := projectdir.Find(dir); ok {
				root = dir
				break
			}
		}
	}
	if root == "" {
		return nil
	}
	rel, err := filepath.Rel(root, f.Target)
	if err != nil || !filepath.IsLocal(rel) {
		return nil
	}
	backups, err := fileBackupPaths()
	if err != nil {
		return fmt.Errorf("check restore points in %s: %w", fileBackupsRoot(), err)
	}
	var matches []string
	var hash string
	for _, old := range backups {
		candidate, err := filepath.Rel(filepath.Dir(root), old)
		if err != nil || !filepath.IsLocal(candidate) {
			continue
		}
		folder, suffix, ok := strings.Cut(candidate, string(filepath.Separator))
		if !ok || !utils.PathsEqual(suffix, rel) {
			continue
		}
		oldRoot := filepath.Join(filepath.Dir(root), folder)
		// An active sibling can have the same layout and shared content.
		// A case-only rename on a case-insensitive volume is still this project.
		if !utils.SameDir(oldRoot, root) {
			if _, active := projectdir.Find(oldRoot); active {
				continue
			}
			if _, err := os.Lstat(old); !os.IsNotExist(err) {
				continue
			}
		}
		record, _ := extraAttachRecord(old)
		if record == "" || record == attachCreated {
			continue
		}
		if info.Mode().IsRegular() {
			want, err := os.ReadFile(filepath.Join(extraBackupDir(old), extraWritten))
			if err != nil {
				continue
			}
			if hash == "" {
				hash, err = utils.FileHash(f.Target)
				if err != nil {
					return err
				}
			}
			if hash != string(want) {
				continue
			}
		}
		matches = append(matches, fmt.Sprintf("%s (%s)", old, filepath.Join(extraBackupDir(old), record)))
	}
	if len(matches) == 0 {
		return nil
	}
	return fmt.Errorf("no restore point for %s at its current path; kept the target. Possible backups: %s. If you renamed this project, return it to its original path and retry", f.Target, strings.Join(matches, ", "))
}

// putBackExtraRestorePoint recreates at path (which must not exist) the state
// recorded at attach time: the replaced file, the replaced symlink, or nothing
// when no file existed. Without a record it falls back to the latest backup.
// The record is dropped once restored.
func putBackExtraRestorePoint(path string) error {
	dir := extraBackupDir(path)
	switch {
	case extraCreated(path):
	case fileExists(filepath.Join(dir, attachRestoreJunction)):
		dest, err := os.ReadFile(filepath.Join(dir, attachRestoreJunction))
		if err == nil {
			err = utils.CreateJunction(path, string(dest))
		}
		if err != nil {
			return fmt.Errorf("failed to restore %s: %w", path, err)
		}
	case fileExists(filepath.Join(dir, attachRestoreLink)):
		dest, err := os.ReadFile(filepath.Join(dir, attachRestoreLink))
		if err == nil {
			err = os.Symlink(string(dest), path)
		}
		if err != nil {
			return fmt.Errorf("failed to restore %s: %w", path, err)
		}
	default:
		data, err := os.ReadFile(filepath.Join(dir, attachRestore))
		ok := err == nil
		if os.IsNotExist(err) {
			data, ok, err = latestExtraBackup(path)
		}
		if err != nil {
			return fmt.Errorf("failed to read backup of %s: %w", path, err)
		}
		if ok {
			if err := os.WriteFile(path, data, 0644); err != nil {
				return fmt.Errorf("failed to restore %s: %w", path, err)
			}
		}
	}
	clearExtraAttach(path)
	return nil
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// clearExtraAttach drops the attach-time record of path.
func clearExtraAttach(path string) {
	dir := extraBackupDir(path)
	for _, name := range []string{attachCreated, attachRestore, attachRestoreLink, attachRestoreJunction, extraWritten, extraImportBase} {
		_ = os.Remove(filepath.Join(dir, name))
	}
}

// extraWritten holds the hash of the copy skillshare last wrote at a target,
// so a later sync can tell its own unedited copy from a user edit.
const extraWritten = "written"

// recordExtraWritten remembers the file now at path as skillshare's copy.
func recordExtraWritten(path string) error {
	h, err := utils.FileHash(path)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(extraBackupDir(path), extraWritten), []byte(h), 0644)
}

func clearExtraWritten(path string) {
	_ = os.Remove(filepath.Join(extraBackupDir(path), extraWritten))
}

// extraImportBase holds the target's own lines when leaving import, append
// or prepend mode. Switching back uses them. Detaching uses the restore point.
const extraImportBase = "import-base"

func recordExtraImportBase(path, content string) error {
	dir := extraBackupDir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, extraImportBase), []byte(content), 0600)
}

func clearExtraImportBase(path string) {
	_ = os.Remove(filepath.Join(extraBackupDir(path), extraImportBase))
}

func hasExtraWritten(path string) bool {
	return fileExists(filepath.Join(extraBackupDir(path), extraWritten))
}

// extraRestoreBase returns the file content to rebuild when switching back to
// import or a block: the last saved local lines, else the content
// recorded at attach time, or "" when no file existed or a link was replaced
// (a link's content is not the user's to rebuild).
func extraRestoreBase(path string) string {
	dir := extraBackupDir(path)
	if data, err := os.ReadFile(filepath.Join(dir, extraImportBase)); err == nil {
		return string(data)
	}
	data, err := os.ReadFile(filepath.Join(dir, attachRestore))
	if err != nil {
		return ""
	}
	return string(data)
}

// isOurExtraCopy reports whether the file at path is still exactly the copy
// skillshare last wrote there.
func isOurExtraCopy(path string) bool {
	want, err := os.ReadFile(filepath.Join(extraBackupDir(path), extraWritten))
	if err != nil {
		return false
	}
	h, err := utils.FileHash(path)
	return err == nil && h == string(want)
}

func extraCreated(path string) bool {
	_, err := os.Stat(filepath.Join(extraBackupDir(path), "created"))
	return err == nil
}
