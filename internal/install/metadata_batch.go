package install

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// maxSaveInterval bounds the work a killed process can lose: a batch saves after
// a skill once this long has passed since its last save. Small skills install in
// under a millisecond and still share a save.
var maxSaveInterval = 100 * time.Millisecond

// MetadataBatchOptions configures a MetadataBatch.
type MetadataBatchOptions struct {
	// CatchSignals holds SIGINT/SIGTERM/SIGHUP while metadata records are
	// buffered so an interrupted install finishes the current skill and saves
	// completed records before exiting. Leave false in long-lived servers.
	CatchSignals bool
	// Stop, when set, reports that the process is shutting down: the batch then
	// saves its records after the current skill and ends with ErrStopping.
	Stop func() bool
	// Discovery, when set, records the repository's upstream skill baseline
	// once alongside the flushed skill metadata instead of per skill.
	Discovery *DiscoveryResult
	// OnFlush runs after each flush that persists buffered metadata.
	OnFlush func()
}

// MetadataBatch buffers metadata writes across a multi-skill install and
// flushes them to .metadata.json every maxPendingRecords items, after
// maxSaveInterval, and on Close.
// It also caches a read-only metadata snapshot for existing-skill checks so
// large batch installs avoid re-reading and re-writing .metadata.json per skill.
//
// No way of ending the process may leave more copied skills without a record
// than one save per skill would. A long-lived server therefore sets Stop, and a
// command CatchSignals. Call Halted before each item, and report the items a
// stopped batch left out with NotAttempted.
type MetadataBatch struct {
	sourceDir        string
	opts             MetadataBatchOptions
	mu               sync.Mutex // guards changes to writes and their save, which a second signal does too
	writes           []metadataWrite
	savedAt          time.Time // zero until the first save
	pendingPaths     map[string]bool
	readStore        *MetadataStore
	readStoreLoaded  bool
	checkedDir       string
	baselineRecorded bool
	stop             configStop
}

// NewMetadataBatch creates a batch targeting the .metadata.json store in sourceDir.
func NewMetadataBatch(sourceDir string, opts MetadataBatchOptions) *MetadataBatch {
	if sourceDir != "" {
		sourceDir = filepath.Clean(sourceDir)
	}
	b := &MetadataBatch{
		sourceDir: sourceDir,
		opts:      opts,
	}
	if opts.CatchSignals {
		b.stop.saveNow = b.saveAndKeepLocked
	}
	return b
}

// setDiscovery saves what is pending and goes on with the skills of d.
func (b *MetadataBatch) setDiscovery(d *DiscoveryResult) {
	_ = b.Flush()
	b.mu.Lock()
	b.opts.Discovery, b.baselineRecorded = d, false
	b.mu.Unlock()
}

// saveAndKeepLocked saves the pending records for a process about to exit. It
// keeps the lock, so the interrupted install cannot start another save.
func (b *MetadataBatch) saveAndKeepLocked() {
	b.mu.Lock()
	if err := b.saveLocked(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to save install metadata: %v\n", err)
	}
}

// InstallOptions returns a copy of opts wired to buffer metadata writes and
// reuse read snapshots through b. Dry-run and NoMetadata options are left
// unchanged.
func (b *MetadataBatch) InstallOptions(opts InstallOptions) InstallOptions {
	if b == nil || b.sourceDir == "" || opts.DryRun || opts.NoMetadata {
		return opts
	}
	opts.metadataQueue = &b.writes
	opts.metadataBatch = b
	if b.opts.CatchSignals {
		opts.beforeMetadataBatch = b.stop.hold
	} else {
		opts.beforeMetadataBatch = nil
	}
	if b.opts.Discovery != nil {
		opts.noBaseline = true
	}
	if confirm := opts.AuditConfirm; confirm != nil {
		opts.AuditConfirm = func(gate *AuditGateResult) (bool, error) {
			_ = b.Flush()
			if b.Halted() {
				return false, b.Err()
			}
			ok, err := confirm(gate)
			if ok && err == nil && b.opts.CatchSignals {
				b.stop.hold()
			}
			return ok, err
		}
	}
	return opts
}

// ReadOnlyOptions returns a copy of opts that shares b's cached metadata
// snapshot for read-only lookups such as ExistingSkillInstallName without
// queuing metadata writes.
func (b *MetadataBatch) ReadOnlyOptions(opts InstallOptions) InstallOptions {
	if b == nil || b.sourceDir == "" {
		return opts
	}
	opts.metadataBatch = b
	return opts
}

// Protect the first file too, before it is copied and its metadata is queued.
func (b *MetadataBatch) beginCopy() error {
	if b == nil {
		return nil
	}
	if err := b.Err(); err != nil {
		return NotAttempted(err)
	}
	if b.opts.CatchSignals {
		b.stop.hold()
	}
	return nil
}

// Halted reports whether the batch must stop because a flush failed, an
// interrupt signal was caught, or the process is shutting down. Call it only
// when an item remains: the batch then ends with an error.
func (b *MetadataBatch) Halted() bool {
	if b == nil {
		return false
	}
	if b.opts.Stop != nil && b.opts.Stop() {
		b.stop.stopped = true
	}
	return b.stop.halt()
}

// Err returns the flush save error or interrupt error, if any.
func (b *MetadataBatch) Err() error {
	if b == nil {
		return nil
	}
	return b.stop.err()
}

// Flush writes any buffered metadata entries (and, once, the discovery
// baseline) to .metadata.json and releases any held signals.
func (b *MetadataBatch) Flush() error {
	if b == nil {
		return nil
	}
	defer b.stop.unhold()
	return b.save()
}

func (b *MetadataBatch) save() error {
	if len(b.writes) == 0 {
		return b.stop.err()
	}

	b.mu.Lock()
	if err := b.saveLocked(); err != nil {
		b.stop.saveErr = err
	}
	b.writes = nil
	b.mu.Unlock()
	b.savedAt = time.Now()
	clear(b.pendingPaths)
	b.readStore = nil
	b.readStoreLoaded = false

	if b.stop.saveErr == nil && b.opts.OnFlush != nil {
		b.opts.OnFlush()
	}
	return b.stop.err()
}

func (b *MetadataBatch) saveLocked() error {
	var baseline *upstreamBaseline
	if !b.baselineRecorded && b.opts.Discovery != nil && b.opts.Discovery.Source != nil {
		if paths, ok := b.opts.Discovery.upstreamPaths(); ok {
			baseline = &upstreamBaseline{
				repoURL: b.opts.Discovery.Source.CloneURL,
				branch:  b.opts.Discovery.Source.Branch,
				paths:   paths,
			}
		}
	}

	if err := writeMetadataBatchWithBaseline(b.sourceDir, b.writes, baseline); err != nil {
		return err
	}
	if baseline != nil {
		b.baselineRecorded = true
	}
	return nil
}

// FlushIfFull flushes the batch once at least maxPendingRecords entries are
// buffered or maxSaveInterval has passed, keeping the loss from a
// killed process bounded while amortizing disk I/O. The first record is saved at
// once, so records that cannot be saved stop the batch after one skill.
func (b *MetadataBatch) FlushIfFull() error {
	if b == nil || len(b.writes) == 0 || len(b.writes) < maxPendingRecords && time.Since(b.savedAt) < maxSaveInterval {
		return b.Err()
	}
	return b.save() // signals stay held: the next copy starts right away
}

// Close flushes remaining buffered records, releases any signal handlers, and
// returns any save or interrupt error.
func (b *MetadataBatch) Close() error {
	if b == nil {
		return nil
	}
	return b.Flush()
}

func (b *MetadataBatch) queue(destPath string, meta *SkillMeta) {
	b.mu.Lock()
	b.writes = append(b.writes, metadataWrite{destPath, meta})
	b.mu.Unlock()
	if b.pendingPaths == nil {
		b.pendingPaths = make(map[string]bool)
	}
	b.pendingPaths[filepath.Clean(destPath)] = true
}

func (b *MetadataBatch) isChecked(dir string) bool {
	return b != nil && b.checkedDir != "" && b.checkedDir == filepath.Clean(dir)
}

func (b *MetadataBatch) markChecked(dir string) {
	if b != nil && filepath.Clean(dir) == b.sourceDir {
		b.checkedDir = b.sourceDir
	}
}

func (b *MetadataBatch) readMetadata(sourceDir, destPath string) *MetadataStore {
	if b == nil || filepath.Clean(sourceDir) != b.sourceDir {
		return LoadMetadataOrNew(sourceDir)
	}
	if destPath != "" && b.pendingPaths[filepath.Clean(destPath)] {
		// Another skill in the same unflushed batch wrote to destPath;
		// flush first so the conflict check sees that fresh record.
		_ = b.Flush()
	}
	if !b.readStoreLoaded {
		b.readStore = LoadMetadataOrNew(b.sourceDir)
		b.readStoreLoaded = true
	}
	return b.readStore
}
