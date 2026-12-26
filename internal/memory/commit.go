package memory

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
)

// Lock outside the synced notes because renaming a draft replaces the note inode.
// The first write may precede any backup that would create the state directory.
func lockWrites() (*flock.Flock, error) {
	state := config.ProjectStateDir()
	if err := os.MkdirAll(state, 0700); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(state, "memory-write.lock"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ok, err := lock.TryLockContext(ctx, 50*time.Millisecond)
	if err != nil || !ok {
		_ = lock.Close()
		if err == nil {
			err = ctx.Err()
		}
		return nil, fmt.Errorf("memory write lock: %w", err)
	}
	return lock, nil
}

// commitNote publishes a prepared draft after backup and temporary-file writes.
func commitNote(root, rel, draft, version string) error {
	path, err := notePath(root, rel)
	if err != nil {
		return err
	}
	if version == "" {
		// Another process may have created this note since the initial read.
		return createNote(path, draft)
	}
	latest, err := Read(root, rel)
	if os.IsNotExist(err) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if latest.Version != version {
		return ErrConflict
	}
	return os.Rename(draft, path)
}

func createNote(path, draft string) error {
	data, err := os.ReadFile(draft)
	if err != nil {
		return err
	}
	err = createExclusive(path, func(file *os.File) error {
		if err := file.Chmod(0644); err != nil {
			return err
		}
		_, err := file.Write(data)
		return err
	})
	if os.IsExist(err) {
		return ErrConflict
	}
	return err
}

// createExclusive creates path and fills it with write. It fails with an
// os.IsExist error, leaving the file alone, when path already exists; a file
// it created but could not finish is removed.
func createExclusive(path string, write func(*os.File) error) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	err = write(file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

// removeNote commits a deletion after the backup has completed.
func removeNote(root, rel, version string) error {
	path, err := notePath(root, rel)
	if err != nil {
		return err
	}
	latest, err := Read(root, rel)
	if os.IsNotExist(err) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	if version == "" || latest.Version != version {
		return ErrConflict
	}
	return removeFile(root, path)
}

// removeFile removes a note and the folders it leaves empty. Sync would keep the
// target links of a note whose folder is empty.
func removeFile(root, path string) error {
	if err := os.Remove(path); err != nil {
		return err
	}
	sourcefs.RemoveEmptyParents(root, path)
	return nil
}
