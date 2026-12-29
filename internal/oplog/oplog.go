// Package oplog provides a persistent operation log for CLI commands.
// Entries are stored in JSONL format (one JSON object per line).
package oplog

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

const (
	OpsFile   = "operations.log"
	AuditFile = "audit.log"
)

// Entry represents one log line in JSONL format.
type Entry struct {
	Timestamp string         `json:"ts"`
	Command   string         `json:"cmd"`
	Args      map[string]any `json:"args,omitempty"`
	Status    string         `json:"status"`
	Message   string         `json:"msg,omitempty"`
	Duration  int64          `json:"ms,omitempty"`
}

// LogDir returns the logs directory derived from a config file path.
// For project mode: <project-dir>/logs/ (alongside project config)
// For global mode: $XDG_STATE_HOME/skillshare/logs/
func LogDir(configPath string) string {
	if dir, ok := projectConfigDir(configPath); ok {
		return filepath.Join(dir, "logs")
	}
	return filepath.Join(config.StateDir(), "logs")
}

// projectConfigDir returns the project directory holding configPath, if any.
//
// The visible project directory shares its name with the global config
// directory (<config-home>/skillshare), so a name match alone is ambiguous and
// the canonical and selected global locations are excluded by full path.
func projectConfigDir(configPath string) (string, bool) {
	configDir := filepath.Dir(configPath)
	if !projectdir.IsName(filepath.Base(configDir)) {
		return "", false
	}
	if utils.PathsEqual(configDir, config.BaseDir()) ||
		utils.PathsEqual(configPath, config.ReadOnlyConfigPath()) {
		return "", false
	}
	return configDir, true
}

// IsProjectConfig reports whether a config routes to project-local logs.
// Both readers and writers must use the same global/selected-config exclusions.
func IsProjectConfig(configPath string) bool {
	_, ok := projectConfigDir(configPath)
	return ok
}

// sourceArgs are the args that hold a source as the user typed it.
var sourceArgs = []string{"source", "oldSource", "newSource"}

// MaxEntries returns the per-file limit, or zero for unlimited retention.
func MaxEntries() int {
	limit := configuredLimit()
	if limit == nil || *limit < 0 {
		return config.DefaultLogMaxEntries
	}
	return *limit
}

// configuredLimit reads only the log section. An existing config that cannot be
// read or parsed, or is empty during a save, keeps all history.
func configuredLimit() *int {
	data, err := os.ReadFile(config.ReadOnlyConfigPath())
	if os.IsNotExist(err) {
		return nil
	}
	var cfg struct{ Log config.LogConfig }
	if err != nil || len(bytes.TrimSpace(data)) == 0 || yaml.Unmarshal(data, &cfg) != nil {
		return new(int)
	}
	return cfg.Log.MaxEntries
}

// lockWait is how long a log change waits for another process.
var lockWait = 5 * time.Second

// ErrBusy is returned when another process kept the log.
var ErrBusy = errors.New("another skillshare process is using the log; retry when it finishes")

// lockLog makes the processes that change the logs in dir take turns. The lock
// lives in the state dir, like the project lock, so a project that commits its
// logs does not get a lock file beside them. Where it cannot be created, the
// change goes ahead without it: a log must not need more than its own folder.
// It returns ErrBusy when another process keeps the lock.
func lockLog(dir string) (release func(), err error) {
	path, err := lockPath(dir)
	if err != nil {
		return func() {}, nil
	}
	lock := flock.New(path, flock.SetPermissions(0644))
	ctx, cancel := context.WithTimeout(context.Background(), lockWait)
	defer cancel()
	_, err = lock.TryLockContext(ctx, 10*time.Millisecond)
	if errors.Is(err, context.DeadlineExceeded) {
		_ = lock.Close()
		return nil, ErrBusy
	}
	return func() { _ = lock.Close() }, nil
}

func lockPath(dir string) (string, error) {
	state := config.ProjectStateDir()
	// Without a home folder the state directory is relative to the current one.
	if !filepath.IsAbs(state) {
		return "", errors.New("the state directory is not an absolute path")
	}
	id, err := config.ProjectConfigIdentity(dir)
	if err != nil {
		return "", err
	}
	locks := filepath.Join(state, "log-locks")
	if err := os.MkdirAll(locks, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(locks, id+".lock"), nil
}

// Write appends a single JSONL entry to the named log file. A source keeps no
// credentials: its userinfo and query are dropped, also where the message
// echoes them.
func Write(configPath, filename string, e Entry) error {
	return WriteWithLimit(configPath, filename, e, MaxEntries())
}

func appendEntry(path string, e Entry) error {
	e.Args = maps.Clone(e.Args)
	for _, key := range sourceArgs {
		if source, ok := e.Args[key].(string); ok {
			clean, redact := install.RedactRepoURL(source)
			e.Args[key] = clean
			e.Message = redact.Replace(e.Message)
		}
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(e)
}

func ensureProjectLogGitignore(configPath string) {
	configDir, ok := projectConfigDir(configPath)
	if !ok {
		return
	}
	_ = install.UpdateGitIgnore(configDir, "/logs")
}

// WriteWithLimit appends an entry and truncates the file if it exceeds maxEntries.
// maxEntries <= 0 means unlimited.
func WriteWithLimit(configPath, filename string, e Entry, maxEntries int) error {
	// A command that failed in a folder that is not a project must not create
	// the project directory just to log the failure.
	if projectDir, ok := projectConfigDir(configPath); ok {
		if _, err := os.Stat(projectDir); os.IsNotExist(err) {
			return nil
		}
	}

	dir := LogDir(configPath)
	dirInfo, statErr := os.Stat(dir)
	logsDirMissing := os.IsNotExist(statErr)
	if statErr != nil && !logsDirMissing {
		return statErr
	}
	if statErr == nil && !dirInfo.IsDir() {
		return &os.PathError{Op: "mkdir", Path: dir, Err: os.ErrInvalid}
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if logsDirMissing {
		// Backward compatibility: when an existing project first creates logs/,
		// ensure logs/ is ignored so operation logs aren't accidentally committed.
		ensureProjectLogGitignore(configPath)
	}

	path := filepath.Join(dir, filename)
	release, lockErr := lockLog(dir)
	if lockErr == nil {
		defer release()
	}

	if err := appendEntry(path, e); err != nil {
		return err
	}

	// Without its turn, the entry is still recorded and a later write trims.
	if maxEntries <= 0 || lockErr != nil {
		return nil
	}

	// Hysteresis: only truncate when 20% over limit to avoid frequent rewrites
	entries, err := readAllEntries(path)
	if err != nil || len(entries)-maxEntries <= maxEntries/5 {
		return nil
	}

	// Keep newest maxEntries (entries are in file order = oldest first)
	keep := entries[len(entries)-maxEntries:]
	return rewriteEntries(path, keep)
}

// readAllEntries reads all entries from the log file in file order (oldest first).
func readAllEntries(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var all []Entry
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			var e Entry
			if jsonErr := json.Unmarshal(trimmed, &e); jsonErr == nil {
				all = append(all, e)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return all, nil
			}
			return all, err
		}
	}
}

// rewriteEntries atomically replaces the log file with the given entries.
func rewriteEntries(path string, entries []Entry) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}

	for _, e := range entries {
		data, err := json.Marshal(e)
		if err != nil {
			f.Close()
			os.Remove(tmp)
			return err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(tmp)
			return err
		}
		if _, err := f.Write([]byte("\n")); err != nil {
			f.Close()
			os.Remove(tmp)
			return err
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}

	return os.Rename(tmp, path)
}

// Read returns the last `limit` entries from the named log file (newest first).
// If limit <= 0, all entries are returned.
func Read(configPath, filename string, limit int) ([]Entry, error) {
	path := filepath.Join(LogDir(configPath), filename)

	all, err := readAllEntries(path)
	if err != nil {
		return nil, err
	}

	// Reverse to newest-first
	for i, j := 0, len(all)-1; i < j; i, j = i+1, j-1 {
		all[i], all[j] = all[j], all[i]
	}

	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}

	return all, nil
}

// DeleteEntries removes entries that match the given list from the named log file.
// Matching is by content (timestamp + command + status + duration) rather than index,
// because Read() returns newest-first while the file stores oldest-first.
// Returns the number of entries actually deleted.
func DeleteEntries(configPath, filename string, matches []Entry) (int, error) {
	if len(matches) == 0 {
		return 0, nil
	}

	dir := LogDir(configPath)
	path := filepath.Join(dir, filename)
	release, err := lockLog(dir)
	if err != nil {
		return 0, err
	}
	defer release()

	all, err := readAllEntries(path)
	if err != nil {
		return 0, err
	}

	// Build match set keyed by (ts, cmd, status, duration)
	type entryKey struct {
		ts     string
		cmd    string
		status string
		dur    int64
	}
	matchCounts := make(map[entryKey]int, len(matches))
	for _, m := range matches {
		k := entryKey{m.Timestamp, m.Command, m.Status, m.Duration}
		matchCounts[k]++
	}

	kept := make([]Entry, 0, len(all))
	deleted := 0
	for _, e := range all {
		k := entryKey{e.Timestamp, e.Command, e.Status, e.Duration}
		if matchCounts[k] > 0 {
			matchCounts[k]--
			deleted++
			continue
		}
		kept = append(kept, e)
	}

	if deleted == 0 {
		return 0, nil
	}

	if err := rewriteEntries(path, kept); err != nil {
		return 0, err
	}
	return deleted, nil
}

// Clear truncates the named log file.
func Clear(configPath, filename string) error {
	dir := LogDir(configPath)
	path := filepath.Join(dir, filename)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	release, err := lockLog(dir)
	if err != nil {
		return err
	}
	defer release()

	return os.Truncate(path, 0)
}

// NewEntry creates an Entry with the current timestamp.
func NewEntry(cmd, status string, duration time.Duration) Entry {
	return Entry{
		Timestamp: time.Now().Format(time.RFC3339),
		Command:   cmd,
		Status:    status,
		Duration:  duration.Milliseconds(),
	}
}
