package backup

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"

	"skillshare/internal/config"
	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

const snapshotLayout = "2006-01-02_15-04-05"
const stagingDirPrefix = ".snapshot-"
const backupLockName = ".backup.lock"

// publishLockName is held while a finished copy takes its place in a snapshot.
// It is apart from backupLockName, which writers share while they copy.
const publishLockName = ".backup-publish.lock"

// BackupDir returns the global backup directory path.
func BackupDir() string {
	return filepath.Join(config.DataDir(), "backups")
}

// ProjectBackupDir returns the project-level backup directory path.
func ProjectBackupDir(projectRoot string) string {
	return filepath.Join(projectdir.Resolve(projectRoot), "backups")
}

// Create creates a backup of the target directory using the global backup dir.
func Create(entry Entry, targetPath, source string) (string, error) {
	return CreateInDir(BackupDir(), entry, targetPath, source)
}

// CreateInDir creates a backup of the target directory in the specified backup dir.
// Links into source are left out, because sync creates them again.
// Returns the backup path, or ("", nil) when there is nothing to back up.
func CreateInDir(backupDir string, entry Entry, targetPath, source string) (string, error) {
	return NewRun(backupDir, time.Now(), false).Create(entry, targetPath, source)
}

// snapshotTime picks a starting time for a backup. A single target can reuse
// the newest snapshot if unchanged, but never an older one: saving A, B, A
// in one second must leave A as the latest version. Start a batch in a free
// slot so retention cannot split it when one target changed.
func snapshotTime(dir string, at time.Time, batch bool) (time.Time, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return time.Time{}, fmt.Errorf("list backup snapshots: %w", err)
	}
	stamp := at.Format(snapshotLayout)
	for i := len(entries) - 1; i >= 0 && entries[i].Name() >= stamp; i-- {
		if !entries[i].IsDir() {
			continue
		}
		latest, err := time.ParseInLocation(snapshotLayout, entries[i].Name(), at.Location())
		if err != nil {
			continue
		}
		if batch {
			latest = nextSnapshotTime(latest)
		}
		return latest, nil
	}
	return at, nil
}

// Directory names omit UTC offsets. Skip a repeated hour when clocks go back.
func nextSnapshotTime(at time.Time) time.Time {
	next := at.Add(time.Second)
	_, before := at.Zone()
	_, after := next.Zone()
	if after < before {
		next = next.Add(time.Duration(before-after) * time.Second)
	}
	return next
}

// Run shares a snapshot across the skills and agents of one command.
type Run struct {
	dir     string
	at      time.Time
	batch   bool
	started bool
}

// NewRun starts a batch in a fresh snapshot. A single entry can reuse the latest.
func NewRun(dir string, at time.Time, batch bool) *Run {
	return &Run{dir: dir, at: at, batch: batch}
}

// Create adds one entry to this run's snapshot.
func (b *Run) Create(entry Entry, path, source string) (string, error) {
	return b.createInDir(entry, path, func(src, dst string) error {
		return copyDir(src, dst, func(link string) bool { return linksInto(link, source) })
	})
}

// CreateInDirAt starts the search at an explicit timestamp.
func CreateInDirAt(backupDir string, entry Entry, targetPath, source string, at time.Time) (string, error) {
	run := Run{dir: backupDir, at: at, started: true}
	return run.Create(entry, targetPath, source)
}

func needsBackup(targetPath string) (bool, error) {
	// Check if target exists and has content
	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil // Nothing to backup
		}
		return false, err
	}

	// Skip if it's already a symlink (no local data to backup)
	if utils.IsLinkMode(targetPath, info.Mode()) {
		return false, nil
	}

	hasContent, err := HasLocalContent(targetPath)
	if err != nil {
		return false, fmt.Errorf("failed to inspect backup target: %w", err)
	}
	return hasContent, nil
}

// CheckReadable checks the files a forced sync would need to back up.
// It does not stage a snapshot, follow links or predict write failures.
func CheckReadable(targetPath string) error {
	if needed, err := needsBackup(targetPath); err != nil || !needed {
		return err
	}
	return filepath.WalkDir(targetPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		return f.Close()
	})
}

func (b *Run) createInDir(entry Entry, targetPath string, copyDirectory func(string, string) error) (backupPath string, retErr error) {
	backupDir := b.dir
	if backupDir == "" {
		return "", fmt.Errorf("cannot determine backup directory: home directory not found")
	}

	if needed, err := needsBackup(targetPath); err != nil || !needed {
		return "", err
	}

	// Single-target copies that overlap can share identical versions published
	// during staging. Only consider versions from the latest one at the start.
	if !b.batch && !b.started {
		at, err := snapshotTime(backupDir, b.at, false)
		if err != nil {
			return "", err
		}
		b.at, b.started = at, true
	}

	// Copy into a hidden staging directory so a failed copy can never be
	// discovered or restored as a valid snapshot.
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}
	// Hold the shared lock before staging becomes visible, through finalization.
	// Never remove the lock file: other processes may already have it open.
	lock := flock.New(filepath.Join(backupDir, backupLockName))
	if err := lock.RLock(); err != nil {
		return "", fmt.Errorf("lock backup directory: %w", err)
	}
	defer lock.Unlock() //nolint:errcheck

	stagingPath, err := os.MkdirTemp(backupDir, stagingDirPrefix)
	if err != nil {
		return "", fmt.Errorf("failed to create backup staging directory: %w", err)
	}
	// A published copy was moved away, so there is nothing left to remove then.
	defer func() {
		if err := os.RemoveAll(stagingPath); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("remove incomplete backup: %w", err))
		}
	}()
	if err := os.Chmod(stagingPath, 0755); err != nil {
		return "", fmt.Errorf("failed to set backup staging permissions: %w", err)
	}

	// Copy target contents to backup. A merge-mode skill symlink points into
	// the source, which is the single source of truth and already safe, and
	// `skillshare sync` recreates it, so it is left out. Any other link is the
	// user's: it is kept as a link, never followed, so a snapshot holds none
	// of the content it leads to.
	if err := copyDirectory(targetPath, stagingPath); err != nil {
		return "", fmt.Errorf("failed to backup: %w", err)
	}

	// The last local file may have disappeared since the initial check.
	hasContent, err := HasLocalContent(stagingPath)
	if err != nil {
		return "", fmt.Errorf("failed to inspect staged backup: %w", err)
	}
	if !hasContent {
		return "", nil
	}

	origin, err := newRecord(backupDir, entry.Kind, targetPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve backup target: %w", err)
	}
	return b.publish(stagingPath, entry.Name(), origin)
}

// publish moves a staged copy into its snapshot and records what it was made
// from. One writer does this at a time, so two backups of one second neither
// take the same place nor miss that the other already saved the same content.
func (b *Run) publish(stagingPath, name string, origin record) (string, error) {
	backupDir := b.dir
	lockPath := filepath.Join(backupDir, publishLockName)
	lock := flock.New(lockPath)
	if err := lock.Lock(); err != nil {
		return "", fmt.Errorf("lock backup directory: %w", err)
	}
	defer lock.Unlock() //nolint:errcheck
	// Readable for everyone, whatever the umask: a run with sudo must not lock the
	// user out. Only the owner of the file can do this.
	_ = os.Chmod(lockPath, 0644)

	// Pick a batch slot when its first copy is ready, under the same lock
	// that publishes it. Two runs may have started before either wrote a file.
	if !b.started {
		at, err := snapshotTime(backupDir, b.at, true)
		if err != nil {
			return "", err
		}
		b.at, b.started = at, true
	}
	at := b.at

	// Snapshot names have a precision of one second. When this folder name already
	// has one for that second, other content, or the same from another folder or of
	// the other kind, takes the next free second, so neither copy is lost.
	var timestampDir string
	for {
		timestampDir = snapshotDir(backupDir, at)
		existing := filepath.Join(timestampDir, name)
		if _, err := os.Lstat(existing); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", fmt.Errorf("failed to inspect backup path: %w", err)
		}
		made, err := readRecord(timestampDir, name)
		if err != nil {
			return "", err
		}
		if made != nil && *made == origin && sameTree(stagingPath, existing) {
			return existing, nil
		}
		at = nextSnapshotTime(at)
	}
	if err := os.MkdirAll(timestampDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup timestamp directory: %w", err)
	}
	backupPath := filepath.Join(timestampDir, name)
	if err := os.Rename(stagingPath, backupPath); err != nil {
		return "", errors.Join(fmt.Errorf("failed to finalize backup: %w", err), removeDirIfEmpty(timestampDir))
	}
	// Written last: an interruption leaves a snapshot without a record, never a
	// record without, or for another, snapshot.
	if err := origin.write(timestampDir, name); err != nil {
		err = fmt.Errorf("failed to record what the backup was made from: %w", err)
		return "", errors.Join(err, RemoveEntry(backupPath), removeDirIfEmpty(timestampDir))
	}
	return backupPath, nil
}

func snapshotDir(backupDir string, at time.Time) string {
	return filepath.Join(backupDir, at.Format(snapshotLayout))
}

// sameTree reports whether two snapshots hold the same folders, files with the
// same bytes and links to the same place. One that cannot be read counts as different.
func sameTree(a, b string) bool {
	read := func(root string) (map[string]string, error) {
		out := map[string]string{}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if utils.IsLinkMode(path, d.Type()) {
				to, err := os.Readlink(path)
				out[rel] = "link " + to
				if err == nil && d.IsDir() { // a junction
					return filepath.SkipDir
				}
				return err
			}
			if d.IsDir() {
				out[rel] = "dir"
				return nil
			}
			hash, err := utils.FileHash(path)
			out[rel] = "file " + hash
			return err
		})
		return out, err
	}
	filesA, errA := read(a)
	filesB, errB := read(b)
	return errA == nil && errB == nil && maps.Equal(filesA, filesB)
}

func removeDirIfEmpty(path string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(entries) != 0 {
		return nil
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// List returns all backups from the global backup dir, sorted by date (newest first).
func List() ([]BackupInfo, error) {
	return ListInDir(BackupDir())
}

// ListInDir returns all backups from the specified directory, sorted by date (newest first).
func ListInDir(backupDir string) ([]BackupInfo, error) {
	if backupDir == "" {
		return nil, fmt.Errorf("cannot determine backup directory: home directory not found")
	}

	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var backups []BackupInfo
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), stagingDirPrefix) {
			continue
		}

		backupPath := filepath.Join(backupDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// List targets in this backup
		targetEntries, _ := os.ReadDir(backupPath)
		if onlyRecords(targetEntries) {
			continue
		}
		var targets []string
		for _, t := range targetEntries {
			if t.IsDir() {
				targets = append(targets, t.Name())
			}
		}

		backups = append(backups, BackupInfo{
			Timestamp: entry.Name(),
			Path:      backupPath,
			Targets:   targets,
			Date:      info.ModTime(),
		})
	}

	// Sort by date (newest first)
	sort.Slice(backups, func(i, j int) bool {
		if backups[i].Date.Equal(backups[j].Date) {
			return backups[i].Timestamp > backups[j].Timestamp
		}
		return backups[i].Date.After(backups[j].Date)
	})

	return backups, nil
}

// BackupInfo holds information about a backup
type BackupInfo struct {
	Timestamp string
	Path      string
	Targets   []string
	Date      time.Time
}

// Size is what the backup saved, in bytes; its records are left out.
func (b BackupInfo) Size() int64 {
	var total int64
	for _, name := range b.Targets {
		total += dirSize(filepath.Join(b.Path, name))
	}
	return total
}

// TargetBackupSummary holds aggregated backup info for a single target.
type TargetBackupSummary struct {
	Entry       Entry
	BackupCount int
	Latest      time.Time
	Oldest      time.Time
}

// ListTargetsWithBackups scans the backup directory and returns per-target
// summaries (count, oldest, latest) sorted by target name, one for each kind.
// entryIn tells what a folder name in a snapshot belongs to, as EntryIn does.
// Returns nil, nil for a non-existent directory.
func ListTargetsWithBackups(backupDir string, entryIn func(snapshotDir, name string) Entry) ([]TargetBackupSummary, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	// Aggregate per target: count and time range.
	type accumulator struct {
		count  int
		latest time.Time
		oldest time.Time
	}
	targets := make(map[Entry]*accumulator)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		ts, parseErr := time.ParseInLocation("2006-01-02_15-04-05", entry.Name(), time.Local)
		if parseErr != nil {
			continue // skip directories that don't match the timestamp format
		}

		targetEntries, readErr := os.ReadDir(filepath.Join(backupDir, entry.Name()))
		if readErr != nil {
			continue
		}

		for _, te := range targetEntries {
			if !te.IsDir() {
				continue
			}
			e := entryIn(filepath.Join(backupDir, entry.Name()), te.Name())
			acc, ok := targets[e]
			if !ok {
				acc = &accumulator{oldest: ts, latest: ts}
				targets[e] = acc
			}
			acc.count++
			if ts.Before(acc.oldest) {
				acc.oldest = ts
			}
			if ts.After(acc.latest) {
				acc.latest = ts
			}
		}
	}

	summaries := make([]TargetBackupSummary, 0, len(targets))
	for e, acc := range targets {
		summaries = append(summaries, TargetBackupSummary{
			Entry:       e,
			BackupCount: acc.count,
			Latest:      acc.latest,
			Oldest:      acc.oldest,
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		a, b := summaries[i].Entry, summaries[j].Entry
		if a.Name() != b.Name() {
			return a.Name() < b.Name()
		}
		return a.Kind < b.Kind
	})

	return summaries, nil
}

// HasLocalContent reports whether a target directory has a local file
// other than a sync manifest or OS metadata. WalkDir does not follow links;
// the trailing separator makes a target that is not a directory an error.
func HasLocalContent(targetPath string) (found bool, err error) {
	err = filepath.WalkDir(targetPath+string(filepath.Separator), func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() && entry.Name() != utils.SyncManifestFile && !utils.IsOSMetadataFile(entry.Name()) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found, err
}

// linksInto reports whether link leads into source, at any depth. It also
// holds for a link that is broken because its skill left the source.
func linksInto(link, source string) bool {
	if source == "" {
		return false
	}
	absSource, err := filepath.Abs(source)
	if err != nil {
		return false
	}
	target, err := utils.ResolveLinkTarget(link)
	if err != nil {
		return false
	}
	sep := string(filepath.Separator)
	for _, root := range []string{absSource, utils.ResolveSymlink(absSource)} {
		if utils.PathsEqual(target, root) || utils.PathHasPrefix(target, root+sep) ||
			utils.PathHasPrefix(utils.ResolveSymlink(target), root+sep) {
			return true
		}
	}
	return false
}

// copyDir copies a directory recursively. Symlinks and junctions are copied as
// links, except those skipLink names; nil copies them all.
// Uses os.ReadDir + os.Lstat instead of filepath.Walk to avoid failures
// when os.Lstat on Windows junctions returns nil info with an error.
func copyDir(src, dst string, skipLink func(string) bool) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		// Use Lstat to detect symlinks/junctions without following them
		info, err := os.Lstat(srcPath)
		if err != nil {
			// Cannot stat (e.g. broken junction on Windows) — skip
			continue
		}

		if utils.IsLinkMode(srcPath, info.Mode()) {
			if skipLink != nil && skipLink(srcPath) {
				continue
			}
			if err := copyLink(srcPath, dstPath); err != nil {
				return err
			}
			continue
		}

		if info.IsDir() {
			if err := copyDir(srcPath, dstPath, skipLink); err != nil {
				return err
			}
		} else if info.Mode().IsRegular() {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// copyLink creates at dst the link at src, with the same text, so that a
// relative link works again once it is restored to its place. A junction has no
// relative form and stays a junction.
func copyLink(src, dst string) error {
	if utils.IsJunction(src) {
		target, err := utils.ResolveLinkTarget(src)
		if err != nil {
			return err
		}
		return utils.CreateJunction(dst, target)
	}
	text, err := os.Readlink(src)
	if err != nil {
		return err
	}
	return os.Symlink(text, dst)
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
