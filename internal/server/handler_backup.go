package server

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

type backupInfoJSON struct {
	Timestamp string            `json:"timestamp"`
	Path      string            `json:"path"`
	Targets   []string          `json:"targets"`
	Entries   []backupEntryJSON `json:"entries"`
	Date      string            `json:"date"`
	SizeBytes int64             `json:"sizeBytes"`
}

// backupEntryJSON is one snapshot folder inside a backup.
type backupEntryJSON struct {
	Name      string      `json:"name"`
	Target    string      `json:"target"`
	Kind      backup.Kind `json:"kind"`
	SizeBytes int64       `json:"sizeBytes"`
	Files     int         `json:"files"`
}

// toBackupJSON walks each snapshot folder once; the backup's size is their sum.
func toBackupJSON(b backup.BackupInfo, entryIn func(snapshotDir, name string) backup.Entry) backupInfoJSON {
	entries := make([]backupEntryJSON, 0, len(b.Targets))
	var total int64
	for _, name := range b.Targets {
		size, files := backup.Stats(filepath.Join(b.Path, name))
		e := entryIn(b.Path, name)
		entries = append(entries, backupEntryJSON{Name: name, Target: e.Target, Kind: e.Kind, SizeBytes: size, Files: files})
		total += size
	}
	return backupInfoJSON{
		Timestamp: b.Timestamp,
		Path:      b.Path,
		Targets:   b.Targets,
		Entries:   entries,
		Date:      b.Date.Format("2006-01-02T15:04:05Z07:00"),
		SizeBytes: total,
	}
}

// backupDir returns the snapshot directory for the current mode: the global
// one, or <project>/.skillshare/backups (agents only) in project mode.
func (s *Server) backupDir() string {
	if s.IsProjectMode() {
		return backup.ProjectBackupDir(s.projectRoot)
	}
	return backup.BackupDir()
}

// backupRetention is the global config's retention limits; project snapshots
// keep the defaults, since project configs have no backup section.
func (s *Server) backupRetention() backup.CleanupConfig {
	if s.IsProjectMode() {
		return backup.DefaultCleanupConfig()
	}
	return backup.RetentionConfig(s.cfg)
}

// backupEntry reads what a folder name in a snapshot holds; project snapshots
// hold agents only.
func (s *Server) backupEntry(snapshotDir, name string, targets map[string]config.TargetConfig) backup.Entry {
	if s.IsProjectMode() {
		return backup.EntryIn(snapshotDir, name)
	}
	return backup.EntryFor(snapshotDir, name, targets, s.hasAgentsFolder)
}

func (s *Server) hasAgentsFolder(name string, t config.TargetConfig) bool {
	return resolveAgentPath(t, s.builtinAgentTargets(), name, s.IsProjectMode()) != ""
}

// backupRestoreDest maps a folder name in a snapshot to what it holds and the
// directory it restores into: a target's agents directory, or its skills
// directory (global mode only).
func (s *Server) backupRestoreDest(snapshotDir, name string, targets map[string]config.TargetConfig) (backup.Entry, string, bool) {
	entry := s.backupEntry(snapshotDir, name, targets)
	t, ok := targets[entry.Target]
	switch {
	case !ok:
		return entry, "", false
	case entry.Kind == backup.KindAgents:
		p := resolveAgentPath(t, s.builtinAgentTargets(), entry.Target, s.IsProjectMode())
		return entry, ssync.ResolveTargetRoot(p, s.agentsSource()), p != ""
	default:
		return entry, ssync.ResolveTargetRoot(t.SkillsConfig().Path, s.skillsSource()), !s.IsProjectMode()
	}
}

// noRestoreDest says why backupRestoreDest found no directory.
func noRestoreDest(entry backup.Entry, targets map[string]config.TargetConfig) string {
	if _, ok := targets[entry.Target]; ok && entry.Kind == backup.KindAgents {
		return "target " + entry.Target + " has no agents folder; set one for it to restore this backup"
	}
	return "target not found: " + entry.Target
}

// backupRestoreOptions tells the restore whether another target of the config
// shares the entry's folder name; project snapshots hold agents only.
func (s *Server) backupRestoreOptions(entry backup.Entry, targets map[string]config.TargetConfig, force, otherFolder bool) backup.RestoreOptions {
	_, shared := backup.NameShared(entry, targets, s.hasAgentsFolder)
	return backup.RestoreOptions{
		Force:       force,
		OwnName:     s.IsProjectMode() || !shared,
		OtherFolder: otherFolder,
	}
}

// handleListBackups returns all backups
func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	backups, err := backup.ListInDir(s.backupDir())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.mu.RLock()
	targets := s.cloneTargets()
	s.mu.RUnlock()
	entryIn := func(snapshotDir, name string) backup.Entry { return s.backupEntry(snapshotDir, name, targets) }

	// Sum the per-backup sizes instead of walking every snapshot a second time.
	items := make([]backupInfoJSON, 0, len(backups))
	var total int64
	for _, b := range backups {
		item := toBackupJSON(b, entryIn)
		total += item.SizeBytes
		items = append(items, item)
	}

	retention := s.backupRetention()
	writeJSON(w, map[string]any{
		"backups":        items,
		"totalSizeBytes": total,
		"retention": map[string]any{
			"maxAgeDays": int(retention.MaxAge.Hours() / 24),
			"maxCount":   retention.MaxCount,
			"maxSizeMB":  retention.MaxSizeMB,
		},
	})
}

// handleCreateBackup creates a backup of target(s)
func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body struct {
		Target string `json:"target"` // empty = all targets
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); errors.Is(err, errBodyTooLarge) {
		return
	}

	targets := make(map[backup.Entry]string)
	source := s.skillsSource()
	if s.IsProjectMode() {
		source = s.agentsSource()
		// Project snapshots hold agents only, as with `skillshare backup agents -p`.
		builtin := s.builtinAgentTargets()
		for name, t := range s.cfg.Targets {
			entry := backup.AgentsEntry(name)
			if body.Target != "" && body.Target != name && body.Target != entry.Name() {
				continue
			}
			if p := resolveAgentPath(t, builtin, name, true); p != "" {
				targets[entry] = ssync.ResolveTargetRoot(p, s.agentsSource())
			}
		}
		if body.Target != "" && len(targets) == 0 {
			writeError(w, http.StatusBadRequest, "target not found: "+body.Target)
			return
		}
	} else if body.Target != "" {
		t, ok := s.cfg.Targets[body.Target]
		if !ok {
			writeError(w, http.StatusBadRequest, "target not found: "+body.Target)
			return
		}
		targets[backup.SkillsEntry(body.Target)] = ssync.ResolveTargetRoot(t.SkillsConfig().Path, s.skillsSource())
	} else {
		for name, t := range s.cfg.Targets {
			targets[backup.SkillsEntry(name)] = ssync.ResolveTargetRoot(t.SkillsConfig().Path, s.skillsSource())
		}
	}

	entries := make([]backup.Entry, 0, len(targets))
	for entry := range targets {
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	run := backup.NewRun(s.backupDir(), start, len(entries) > 1)
	var created []string
	for _, entry := range entries {
		name := entry.Name()
		bp, err := run.Create(entry, targets[entry], source)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "backup failed for "+name+": "+err.Error())
			return
		}
		if bp != "" {
			created = append(created, name)
		}
	}

	s.writeOpsLog("backup", "ok", start, map[string]any{
		"target":         body.Target,
		"targets_total":  len(targets),
		"targets_backed": len(created),
		"scope":          "ui",
	}, "")

	writeJSON(w, map[string]any{
		"success":         true,
		"backedUpTargets": created,
	})
}

// handleCleanupBackups removes old backups
func (s *Server) handleCleanupBackups(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	removed, _, err := backup.CleanupWithStatsInDir(s.backupDir(), s.backupRetention())
	if errors.Is(err, backup.ErrCleanupBusy) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("backup", "ok", start, map[string]any{
		"action":  "cleanup",
		"removed": removed,
		"scope":   "ui",
	}, "")

	writeJSON(w, map[string]any{
		"success": true,
		"removed": removed,
	})
}

// handleRestore restores a backup to a target
func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	var body struct {
		Timestamp string `json:"timestamp"`
		Target    string `json:"target"`
		Force     bool   `json:"force"`
		// OtherFolder restores a backup that was made from another folder.
		OtherFolder bool `json:"otherFolder"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	if body.Timestamp == "" || body.Target == "" {
		writeError(w, http.StatusBadRequest, "timestamp and target are required")
		return
	}

	// Find backup
	bk, err := backup.GetBackupByTimestampInDir(s.backupDir(), body.Timestamp)
	if err != nil {
		writeError(w, http.StatusNotFound, "backup not found: "+err.Error())
		return
	}

	// Resolve where the snapshot entry restores to
	entry, targetPath, ok := s.backupRestoreDest(bk.Path, body.Target, s.cfg.Targets)
	if !ok {
		writeError(w, http.StatusBadRequest, noRestoreDest(entry, s.cfg.Targets))
		return
	}

	opts := s.backupRestoreOptions(entry, s.cfg.Targets, body.Force, body.OtherFolder)

	// Validate first
	if err := backup.ValidateRestore(bk.Path, entry, targetPath, opts); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	// Restore
	if err := backup.RestoreToPath(bk.Path, entry, targetPath, opts); err != nil {
		writeError(w, http.StatusInternalServerError, "restore failed: "+err.Error())
		return
	}

	s.writeOpsLog("restore", "ok", start, map[string]any{
		"target": body.Target,
		"from":   body.Timestamp,
		"force":  body.Force,
		"scope":  "ui",
	}, "")

	writeJSON(w, map[string]any{
		"success":   true,
		"target":    body.Target,
		"timestamp": body.Timestamp,
	})
}

// handleValidateRestore checks if a restore would succeed and returns conflict info.
func (s *Server) handleValidateRestore(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	targets := s.cloneTargets()
	s.mu.RUnlock()

	var body struct {
		Timestamp string `json:"timestamp"`
		Target    string `json:"target"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	if body.Timestamp == "" || body.Target == "" {
		writeError(w, http.StatusBadRequest, "timestamp and target are required")
		return
	}

	bk, err := backup.GetBackupByTimestampInDir(s.backupDir(), body.Timestamp)
	if err != nil {
		writeError(w, http.StatusNotFound, "backup not found: "+err.Error())
		return
	}

	entry, tPath, ok := s.backupRestoreDest(bk.Path, body.Target, targets)
	if !ok {
		writeError(w, http.StatusBadRequest, noRestoreDest(entry, targets))
		return
	}

	backupSize := backup.Size(filepath.Join(bk.Path, body.Target))

	// Check destination state with Lstat to detect symlinks
	isSymlink := false
	var conflicts []string
	info, err := os.Lstat(tPath)
	if err == nil {
		if utils.IsLinkMode(tPath, info.Mode()) {
			isSymlink = true
		} else if info.IsDir() {
			entries, _ := os.ReadDir(tPath)
			for _, e := range entries {
				conflicts = append(conflicts, e.Name())
			}
		}
	}

	// Validate backup source exists for target
	validErr := backup.ValidateRestore(bk.Path, entry, tPath, s.backupRestoreOptions(entry, targets, true, false))
	// A backup of another folder can be restored once the user has seen both paths.
	madeFrom := ""
	var other *backup.OtherFolderError
	if errors.As(validErr, &other) {
		validErr, madeFrom = nil, other.From
	}

	// Set when the backup does not say what it holds; the dashboard words this itself.
	var mayHold *backup.Entry
	var unknown *backup.UnknownKindError
	if errors.As(validErr, &unknown) {
		other := unknown.Other()
		mayHold = &other
	}

	errMsg := ""
	if validErr != nil {
		errMsg = validErr.Error()
	}

	writeJSON(w, map[string]any{
		"valid":            validErr == nil,
		"error":            errMsg,
		"conflicts":        conflicts,
		"backupSizeBytes":  backupSize,
		"currentIsSymlink": isSymlink,
		"path":             tPath,
		"madeFrom":         madeFrom,
		"mayHold":          mayHold,
	})
}

// handleDeleteAllBackups removes every snapshot folder — DELETE /api/backups
func (s *Server) handleDeleteAllBackups(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	removed, err := backup.DeleteAllInDir(s.backupDir())
	args := map[string]any{"action": "delete-all", "removed": removed, "scope": "ui"}
	if err != nil {
		s.writeOpsLog("backup", "error", start, args, err.Error())
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeOpsLog("backup", "ok", start, args, "")
	writeJSON(w, map[string]any{"success": true, "removed": removed})
}

// handleDeleteBackup removes one snapshot folder — DELETE /api/backups/{timestamp}
func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	ts := r.PathValue("timestamp")
	if !backup.ValidTimestamp(ts) {
		writeError(w, http.StatusBadRequest, "invalid backup timestamp: "+ts)
		return
	}
	if err := backup.DeleteInDir(s.backupDir(), ts); err != nil {
		if errors.Is(err, backup.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		s.writeOpsLog("backup", "error", start, map[string]any{"action": "delete", "timestamp": ts, "scope": "ui"}, err.Error())
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("backup", "ok", start, map[string]any{
		"action":    "delete",
		"timestamp": ts,
		"scope":     "ui",
	}, "")
	writeJSON(w, map[string]any{"success": true})
}
