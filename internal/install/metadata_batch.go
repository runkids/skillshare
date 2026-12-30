package install

import (
	"path/filepath"
)

// MetadataBatchOptions configures a MetadataBatch.
type MetadataBatchOptions struct {
	// CatchSignals holds SIGINT/SIGTERM/SIGHUP while metadata records are
	// buffered so an interrupted install finishes the current skill and saves
	// completed records before exiting. Leave false in long-lived servers.
	CatchSignals bool
	// Discovery, when set, records the repository's upstream skill baseline
	// once alongside the flushed skill metadata instead of per skill.
	Discovery *DiscoveryResult
	// OnFlush runs after each flush that persists buffered metadata.
	OnFlush func()
}

// MetadataBatch buffers metadata writes across a multi-skill install and
// flushes them to .metadata.json every maxPendingRecords items and on Close.
// It also caches a read-only metadata snapshot for existing-skill checks so
// large batch installs avoid re-reading and re-writing .metadata.json per skill.
type MetadataBatch struct {
	sourceDir        string
	opts             MetadataBatchOptions
	writes           []metadataWrite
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
	return &MetadataBatch{
		sourceDir: sourceDir,
		opts:      opts,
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
		return err
	}
	if b.opts.CatchSignals {
		b.stop.hold()
	}
	return nil
}

// Halted reports whether the batch must stop because a flush failed or an
// interrupt signal was caught.
func (b *MetadataBatch) Halted() bool {
	if b == nil {
		return false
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
	if len(b.writes) == 0 {
		return b.stop.err()
	}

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
		b.stop.saveErr = err
	} else if baseline != nil {
		b.baselineRecorded = true
	}

	b.writes = nil
	clear(b.pendingPaths)
	b.readStore = nil
	b.readStoreLoaded = false

	if b.stop.saveErr == nil && b.opts.OnFlush != nil {
		b.opts.OnFlush()
	}
	return b.stop.err()
}

// FlushIfFull flushes the batch once at least maxPendingRecords entries are
// buffered, keeping interrupt losses bounded while amortizing disk I/O.
func (b *MetadataBatch) FlushIfFull() error {
	if b == nil || len(b.writes) < maxPendingRecords {
		return b.Err()
	}
	err := b.Flush()
	if b.opts.CatchSignals && b.stop.err() == nil {
		// The next copy starts right away; keep signals held across the boundary.
		b.stop.hold()
	}
	return err
}

// Close flushes remaining buffered records, releases any signal handlers, and
// returns any save or interrupt error.
func (b *MetadataBatch) Close() error {
	if b == nil {
		return nil
	}
	return b.Flush()
}

func (b *MetadataBatch) notePending(destPath string) {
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
