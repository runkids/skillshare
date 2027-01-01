package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"syscall"
	"time"

	"skillshare/internal/utils"
)

// RestoreOptions holds options for restore operation
type RestoreOptions struct {
	Force bool // Overwrite existing files
	// OwnName says no configured target shares the entry's folder name (see
	// NameShared). Without it, a snapshot that does not say what it holds is refused.
	OwnName bool
	// OtherFolder accepts a snapshot that was made from another folder.
	OtherFolder bool
}

// ErrNotEmpty reports a destination that only a forced restore replaces.
var ErrNotEmpty = errors.New("destination is not empty")

// ValidateRestore checks if a restore would succeed without modifying the destination.
// A snapshot from another folder is reported last, as an *OtherFolderError: it is
// the only thing left to agree to.
func ValidateRestore(backupPath string, entry Entry, destPath string, opts RestoreOptions) error {
	// A slash at the end makes Lstat follow a link, which is replaced as a link.
	destPath = filepath.Clean(destPath)
	targetName := entry.Name()
	targetBackupPath := filepath.Join(backupPath, targetName)

	// Verify backup source exists
	if _, err := os.Stat(targetBackupPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("target '%s' not found in backup", targetName)
		}
		return fmt.Errorf("cannot access backup: %w", err)
	}
	made, err := checkKind(backupPath, entry, opts)
	if err != nil {
		return err
	}
	if err := checkDestination(destPath, opts); err != nil {
		return err
	}
	if made != nil && !opts.OtherFolder && !made.madeFrom(filepath.Dir(backupPath), destPath) {
		return &OtherFolderError{Snapshot: filepath.Base(backupPath), From: made.Path, To: destPath}
	}
	return nil
}

func checkDestination(destPath string, opts RestoreOptions) error {
	info, err := os.Lstat(destPath)
	if err == nil {
		if utils.IsLinkMode(destPath, info.Mode()) {
			return nil
		}
		if info.IsDir() {
			if !opts.Force {
				entries, _ := os.ReadDir(destPath)
				if len(entries) > 0 {
					return fmt.Errorf("%w: %s (use --force to overwrite)", ErrNotEmpty, destPath)
				}
			}
			return nil
		}
		return fmt.Errorf("destination exists and is not a directory: %s", destPath)
	}

	if !os.IsNotExist(err) {
		return fmt.Errorf("cannot access destination: %w", err)
	}

	return nil
}

// RestoreToPath restores a backup to a specific path.
// backupPath is the full path to the backup (e.g., ~/.config/skillshare/backups/2024-01-15_14-30-45)
// entry is what to restore (e.g., the skills of "claude")
// destPath is where to restore to (e.g., ~/.claude/skills)
// The backup is copied next to destPath first and swapped in when complete: a
// restore that fails leaves what is there now, of which no other copy may exist.
func RestoreToPath(backupPath string, entry Entry, destPath string, opts RestoreOptions) error {
	return restoreToPath(backupPath, entry, destPath, opts, os.Rename)
}

func restoreToPath(backupPath string, entry Entry, destPath string, opts RestoreOptions, rename func(string, string) error) error {
	// Config keeps a slash at the end of a target path, and the parent of
	// "skills/" would be "skills" itself.
	destPath = filepath.Clean(destPath)
	if err := ValidateRestore(backupPath, entry, destPath, opts); err != nil {
		return err
	}

	parent := filepath.Dir(destPath)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", parent, err)
	}
	work, err := os.MkdirTemp(parent, ".skillshare-restore-*")
	if err != nil {
		return fmt.Errorf("failed to prepare restore: %w", err)
	}
	// The copy is as deep as destPath: Windows looks up where a relative link
	// leads when it creates one, to make it a link to a file or to a folder.
	restored, previous := work+"-new", filepath.Join(work, "previous")
	cleanUp := func() error { return errors.Join(os.RemoveAll(restored), os.RemoveAll(work)) }
	if err := copyDir(filepath.Join(backupPath, entry.Name()), restored, nil); err != nil {
		cleanUp()
		return fmt.Errorf("failed to copy backup, nothing was restored: %w", err)
	}

	// ValidateRestore allowed a directory or a link here, or nothing.
	err = rename(destPath, previous)
	if errors.Is(err, syscall.EXDEV) {
		// A container cannot rename a folder that comes from its image, only
		// copy and remove it.
		if err = copyDir(destPath, previous, nil); err == nil {
			if err := os.RemoveAll(destPath); err != nil {
				// A folder in it is read-only or a mount: put back what is gone.
				if copyDir(previous, destPath, nil) != nil {
					os.RemoveAll(restored)
					return fmt.Errorf("failed to replace %s: %w; its content is in %s", destPath, err, previous)
				}
				cleanUp()
				return fmt.Errorf("failed to replace %s: %w", destPath, err)
			}
		}
	}
	if err != nil && !os.IsNotExist(err) {
		cleanUp()
		return fmt.Errorf("failed to replace %s: %w", destPath, err)
	}
	if err := rename(restored, destPath); err != nil {
		if backErr := rename(previous, destPath); backErr != nil && !os.IsNotExist(backErr) {
			return fmt.Errorf("failed to replace %s: %w; its content is in %s", destPath, err, previous)
		}
		cleanUp()
		return fmt.Errorf("failed to replace %s: %w", destPath, err)
	}
	if err := cleanUp(); err != nil {
		return fmt.Errorf("restored, but failed to remove the replaced folder: %w", err)
	}
	return nil
}

// RestoreLatestInDir restores the most recent backup of entry from the specified dir.
// Returns the timestamp of the restored backup.
func RestoreLatestInDir(backupDir string, entry Entry, destPath string, opts RestoreOptions) (string, error) {
	backups, err := FindBackupsInDir(backupDir, entry)
	if err != nil {
		return "", err
	}
	if len(backups) == 0 {
		return "", NoBackupError(entry)
	}
	if err := RestoreToPath(backups[0].Path, entry, destPath, opts); err != nil {
		return "", err
	}
	return backups[0].Timestamp, nil
}

// NoBackupError says that no snapshot holds entry.
func NoBackupError(entry Entry) error {
	return fmt.Errorf("no backup found for target '%s'", entry.Name())
}

// FindBackupsInDir returns the backups that hold entry, newest first. One that
// holds the other kind under the same folder name is left out; one that does not
// say what it holds is kept, and ValidateRestore decides about it.
func FindBackupsInDir(backupDir string, entry Entry) ([]BackupInfo, error) {
	allBackups, err := ListInDir(backupDir)
	if err != nil {
		return nil, err
	}

	var result []BackupInfo
	for _, b := range allBackups {
		if !slices.Contains(b.Targets, entry.Name()) {
			continue
		}
		if made, _ := readRecord(b.Path, entry.Name()); made == nil || made.Kind == entry.Kind {
			result = append(result, b)
		}
	}
	return result, nil
}

// GetBackupByTimestamp finds a backup by its timestamp from the global dir.
func GetBackupByTimestamp(timestamp string) (*BackupInfo, error) {
	return GetBackupByTimestampInDir(BackupDir(), timestamp)
}

// GetBackupByTimestampInDir finds a backup by its timestamp in the specified dir.
func GetBackupByTimestampInDir(backupDir, timestamp string) (*BackupInfo, error) {
	backups, err := ListInDir(backupDir)
	if err != nil {
		return nil, err
	}

	for _, b := range backups {
		if b.Timestamp == timestamp {
			return &b, nil
		}
	}

	return nil, fmt.Errorf("backup not found: %s", timestamp)
}

// BackupVersion describes a single timestamped backup for a target.
type BackupVersion struct {
	Timestamp  time.Time
	Label      string // formatted: "2006-01-02 15:04:05"
	Dir        string // full path to target dir inside this backup
	SkillCount int
	TotalSize  int64
	SkillNames []string
	MadeFrom   string // the folder it was made from, "" when the backup does not say
}

// ListBackupVersions returns all backup versions of an entry, newest first.
// entryIn is the one ListTargetsWithBackups was called with, so both agree.
// Returns nil, nil for a non-existent directory.
func ListBackupVersions(backupDir string, e Entry, entryIn func(snapshotDir, name string) Entry) ([]BackupVersion, error) {
	return listBackupVersions(backupDir, e, entryIn, true)
}

// ListBackupVersionsLite is like ListBackupVersions but skips the expensive
// dirSize() walk. Versions will have TotalSize = -1. Use this for TUI list
// population where size is computed lazily on demand.
func ListBackupVersionsLite(backupDir string, e Entry, entryIn func(snapshotDir, name string) Entry) ([]BackupVersion, error) {
	return listBackupVersions(backupDir, e, entryIn, false)
}

// DirSize calculates the total size of a directory by walking all files.
// Exported so callers (e.g. TUI) can compute size on demand for a single version.
func DirSize(path string) int64 {
	return dirSize(path)
}

func listBackupVersions(backupDir string, e Entry, entryIn func(snapshotDir, name string) Entry, computeSize bool) ([]BackupVersion, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var versions []BackupVersion
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		ts, parseErr := time.ParseInLocation("2006-01-02_15-04-05", entry.Name(), time.Local)
		if parseErr != nil {
			continue
		}

		snapshot := filepath.Join(backupDir, entry.Name())
		targetDir := filepath.Join(snapshot, e.Name())
		info, statErr := os.Stat(targetDir)
		if statErr != nil || !info.IsDir() {
			continue
		}
		if entryIn(snapshot, e.Name()) != e {
			continue
		}

		// Collect skill subdirectories
		skillEntries, readErr := os.ReadDir(targetDir)
		if readErr != nil {
			continue
		}

		var skillNames []string
		for _, se := range skillEntries {
			if se.IsDir() {
				skillNames = append(skillNames, se.Name())
			}
		}
		sort.Strings(skillNames)

		var totalSize int64 = -1
		if computeSize {
			totalSize = dirSize(targetDir)
		}

		madeFrom := ""
		if made, _ := readRecord(snapshot, e.Name()); made != nil {
			madeFrom = made.Path
		}

		versions = append(versions, BackupVersion{
			Timestamp:  ts,
			Label:      ts.Format("2006-01-02 15:04:05"),
			Dir:        targetDir,
			SkillCount: len(skillNames),
			TotalSize:  totalSize,
			SkillNames: skillNames,
			MadeFrom:   madeFrom,
		})
	}

	// Sort newest first
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Timestamp.After(versions[j].Timestamp)
	})

	return versions, nil
}
