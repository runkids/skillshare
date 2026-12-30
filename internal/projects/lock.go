package projects

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofrs/flock"
	"skillshare/internal/config"
	"skillshare/internal/utils"
)

// lockWait is how long LockConfig waits for a caller that sets no deadline.
var lockWait = 10 * time.Second

// LockConfig serializes project mutations across CLI and dashboard processes.
// Callers reload after acquisition and hold the lock through detach and save.
// Writers of config.yaml that keep no install records, such as target and
// extras commands, do not participate. Reads and previews must not call it,
// except a preview that has to write a missing config first. A deadline on ctx
// replaces lockWait.
// The lock lives in the state dir, like the MCP and hooks locks, so it never
// lands in a config folder that skillshare push commits.
func LockConfig(ctx context.Context, path string) (func(), error) {
	dest, err := utils.ConfigWritePath(path, false)
	if err != nil {
		return nil, err
	}
	file, err := lockPath(dest)
	if err != nil {
		return nil, fmt.Errorf("project config lock %s: %w", dest, err)
	}
	lock := flock.New(file)
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, lockWait)
		defer cancel()
	}
	ok, err := lock.TryLockContext(ctx, 50*time.Millisecond)
	if err != nil || !ok {
		_ = lock.Close()
		if err == nil {
			err = ctx.Err()
		}
		return nil, fmt.Errorf("project config lock %s: %w", dest, err)
	}
	var once sync.Once
	return func() { once.Do(func() { _ = lock.Close() }) }, nil
}

// ErrBusy is returned by LockProject when another process kept the project.
var ErrBusy = errors.New("another skillshare process is still changing this project; retry when it finishes")

// LockProject makes the commands that change a project's install records take
// turns, from their first read to the last record they save. path is the
// project's config file. onWait, when not nil, is called once if the lock is
// not free within a second. Where the lock cannot be created, as for a CI user
// without a writable home folder, the caller goes on without it and the
// returned warning says so.
// It is not reentrant: only the outermost command takes it.
func LockProject(ctx context.Context, path string, onWait func()) (release func(), warning string, err error) {
	// Without a home folder the state directory is relative, inside the project.
	if !filepath.IsAbs(config.ProjectStateDir()) {
		err = errors.New("the state directory is not an absolute path (is HOME set?)")
	} else {
		short, cancel := context.WithTimeout(ctx, time.Second)
		release, err = LockConfig(short, path)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			if onWait != nil {
				onWait()
			}
			release, err = LockConfig(ctx, path)
		}
	}
	switch {
	case err == nil:
		return release, "", nil
	case errors.Is(err, context.DeadlineExceeded):
		return nil, "", ErrBusy
	case ctx.Err() != nil:
		return nil, "", ctx.Err()
	}
	return func() {}, fmt.Sprintf("This change is not protected from another skillshare command that changes the same project at the same time: %v", err), nil
}

// lockPath keys the lock by the resolved config file, so links to one config
// share a lock and separate configs do not.
func lockPath(dest string) (string, error) {
	dir := filepath.Join(config.ProjectStateDir(), "projects")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	id, err := config.ProjectConfigIdentity(dest)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, id+".lock"), nil
}
