package server

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
)

// skillContentResponse is the JSON response on successful save.
type skillContentResponse struct {
	ContentVersion string `json:"contentVersion"`
	BytesWritten   int    `json:"bytesWritten"`
	Path           string `json:"path"`
	ContentType    string `json:"contentType"`
	SavedAt        string `json:"savedAt"`
}

// handlePutSkillContent saves the SKILL.md (or agent markdown) content to disk.
// Dashboard saves include the content version returned by GET.
// Writes atomically via <file>.tmp + rename.
func (s *Server) handlePutSkillContent(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	s.mu.RUnlock()

	name := r.PathValue("name")
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "skill" && kind != "agent" {
		writeError(w, http.StatusBadRequest, "invalid kind: "+kind)
		return
	}

	var req editorContentRequest
	if err := decodeJSON(w, r, &req, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		}
		return
	}

	// Reject writes above a conservative ceiling to guard against accidents.
	const maxBytes = 2 * 1024 * 1024 // 2 MiB
	if len(req.Content) > maxBytes {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("content exceeds %d bytes", maxBytes))
		return
	}

	targetPath, resolvedKind, err := s.resolveEditableSkillPath(source, agentsSource, name, kind)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if resolvedKind == "skill" {
		// A plugin's skill changes from Plugins: an edited skill no longer updates
		// with its plugin.
		if rel, relErr := filepath.Rel(source, filepath.Dir(targetPath)); relErr == nil {
			if bErr := install.BundleSkillError(name, s.skillEntry(filepath.ToSlash(rel))); bErr != nil {
				writeError(w, http.StatusConflict, bErr.Error())
				return
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if resolvedKind == "skill" {
		err = writeSourceFileAtomic(source, targetPath, []byte(req.Content), s.skillsWalk().Follow, req.ExpectedVersion)
	} else {
		if !checkEditorVersion(w, targetPath, req.ExpectedVersion) {
			return
		}
		if err = sync.BackupFile(targetPath, sync.BackupReasonEdit); errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		if err == nil {
			err = writeFileAtomic(targetPath, []byte(req.Content), 0o644)
		}
	}
	if errors.Is(err, errEditorConflict) || errors.Is(err, sourcefs.ErrLink) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save: "+err.Error())
		return
	}

	s.writeOpsLog("skill.edit", "ok", start, map[string]any{
		"name":   name,
		"kind":   resolvedKind,
		"path":   targetPath,
		"length": len(req.Content),
	}, "")

	writeJSON(w, skillContentResponse{
		ContentVersion: contentVersion([]byte(req.Content)),
		BytesWritten:   len(req.Content),
		Path:           targetPath,
		ContentType:    "text/markdown",
		SavedAt:        time.Now().UTC().Format(time.RFC3339),
	})
}

// patchSourceRequest is the JSON body for PATCH /api/resources/{name}/source.
type patchSourceRequest struct {
	Source          string `json:"source"`
	ExpectedVersion string `json:"expectedVersion,omitempty"`
}

// handlePatchSkillSource updates the source URL for a tracked skill or agent.
// It updates the metadata store entry and, for tracked repos with a .git directory,
// also updates the git remote origin URL.
func (s *Server) handlePatchSkillSource(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")
	kind := r.URL.Query().Get("kind") // optional: "skill" or "agent"

	var req patchSourceRequest
	if err := decodeJSON(w, r, &req, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		}
		return
	}
	req.Source = strings.TrimSpace(req.Source)
	if req.Source == "" {
		writeError(w, http.StatusBadRequest, "source cannot be empty")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	parsed, parseErr := install.ParseSourceWithOptions(req.Source, s.parseOpts())
	if parseErr != nil {
		writeError(w, http.StatusBadRequest, "invalid source: "+parseErr.Error())
		return
	}

	if parsed.Type == install.SourceTypeCommand {
		writeError(w, http.StatusBadRequest, "A command cannot be entered as a source. Use Install, or skillshare install --from-command")
		return
	}

	newRepoURL := req.Source
	if parsed.IsGit() {
		newRepoURL = parsed.CloneURL
	}

	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()

	m := s.findMetadataEntry(name, kind, source, agentsSource)
	if m == nil {
		writeError(w, http.StatusNotFound, "resource not found: "+name)
		return
	}
	if bErr := install.BundleSkillError(name, m.Entry); bErr != nil {
		writeError(w, http.StatusBadRequest, bErr.Error())
		return
	}
	// The editor patches the source before saving the draft content.
	if !checkEditorVersion(w, m.ContentPath, req.ExpectedVersion) {
		return
	}
	var projectAgents *config.ProjectAgents
	if m.Kind == "agent" {
		var err error
		if _, projectAgents, err = s.trackProjectAgents(true); err == nil {
			m = s.findMetadataEntry(name, "agent", source, agentsSource) // in the store just read
		}
		if err != nil || m == nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to read the project's agents: %v", err))
			return
		}
	}
	entry := m.Entry
	if entry == nil {
		entry = &install.MetadataEntry{}
	}

	if entry.IsPackage() && parsed.Type == install.SourceTypeLocalPath {
		writeError(w, http.StatusBadRequest, "Copy the skill and edits to a new folder outside this installation. Install that copy with the same --name, --into if grouped, and --force.")
		return
	}

	// Detect tracked repo by walking up for .git, bounded by storeDir.
	// This handles both direct tracked repos (IsInRepo=true) and --into repos.
	repoRoot := findRepoRoot(m.SourcePath, m.StoreDir)
	isTracked := repoRoot != ""
	if parsed.Type == install.SourceTypeArchive && (m.Kind == "agent" || isTracked) {
		writeError(w, http.StatusBadRequest, "Archive sources support skills only, without Git tracking")
		return
	}
	if parsed.Type == install.SourceTypeArchive && !install.ArchiveURLRecordable(parsed.Raw) {
		writeError(w, http.StatusBadRequest, "An archive URL with a query can hold a token, so it is not saved as a source")
		return
	}

	// A skill picked out of a repository folder keeps that folder when the new
	// address names the repository alone; resolve it before anything changes,
	// so a folder that cannot be addressed is refused with nothing written.
	keptSource := parsed
	if !entry.IsPackage() && parsed.IsGit() && entry.Subdir != "" {
		var keepErr error
		keptSource, keepErr = install.WithSubdir(parsed, entry.Subdir, s.parseOpts())
		if keepErr != nil {
			writeError(w, http.StatusBadRequest, keepErr.Error())
			return
		}
	}

	// For tracked repos with missing metadata, infer RepoURL from git remote.
	oldRepoURL := entry.RepoURL
	if oldRepoURL == "" && isTracked {
		if remoteURL, err := git.GetRemoteURL(repoRoot); err == nil && remoteURL != "" {
			oldRepoURL = remoteURL
		}
	}

	oldSource := entry.Source
	updated := 0

	// Update git remote origin before persisting metadata so the API does not
	// report success while the on-disk repository still points at the old URL.
	if repoRoot != "" {
		if err := git.SetRemoteURL(repoRoot, newRepoURL); err != nil {
			s.writeOpsLog("skill.source", "error", start, map[string]any{
				"name":      name,
				"kind":      m.Kind,
				"oldSource": oldSource,
				"newSource": req.Source,
			}, err.Error())
			writeError(w, http.StatusInternalServerError, "failed to update git remote URL: "+err.Error())
			return
		}
	}

	repoAgent := m.Kind == "agent" && isTracked
	if repoAgent { // its repo has the record
		if rel, err := filepath.Rel(m.StoreDir, repoRoot); err == nil {
			m.RelPath = filepath.ToSlash(rel)
		}
		if entry = m.Store.GetExact(m.RelPath); entry == nil {
			entry = &install.MetadataEntry{Kind: "agent", Tracked: true, Group: install.GroupOf(m.RelPath)}
			m.Entry = nil
		} else {
			m.Entry = entry
		}
		// Up to v0.38.10 the edited agent got a record too; it would hide the repo's.
		for _, key := range m.Store.List() {
			if strings.HasPrefix(key, m.RelPath+"/") {
				m.Store.Remove(key)
			}
		}
	}
	// A skill inside a tracked repo belongs to the repo's own record (the
	// checkout's origin); editing its source must not mint a member record.
	if !repoAgent && isTracked && m.Entry == nil {
		if rel, err := filepath.Rel(m.StoreDir, repoRoot); err == nil {
			repoRel := filepath.ToSlash(rel)
			if repoEntry := m.Store.GetExact(repoRel); repoEntry != nil && repoEntry.Tracked {
				m.RelPath, entry, m.Entry = repoRel, repoEntry, repoEntry
			}
		}
	}
	if m.Entry == nil {
		m.Store.Set(m.RelPath, entry)
	}

	updatedSources := make(map[string]string)

	// For tracked repos, update ALL skills sharing the same git repo.
	if repoAgent {
		entry.Source = install.DeclaredSource(req.Source)
		entry.RepoURL = newRepoURL
		updated = 1
	} else if oldRepoURL != "" && isTracked {
		// Update the records of the skills sharing this git repo and the tracked
		// repo's own record, which holds the checkout's origin as its source.
		// Records of other skills of the repo (another URL spelling, or another
		// install from it) are left alone.
		repoKey := trackedRepoKey(m.StoreDir, repoRoot)
		oldBase := strings.TrimSuffix(oldRepoURL, ".git")
		newBase := strings.TrimSuffix(newRepoURL, ".git")
		for _, key := range m.Store.List() {
			e := m.Store.Get(key)
			if e == nil || e.Bundle != "" {
				continue
			}
			switch {
			case e.Tracked && key == repoKey:
				// The tracked repo's own record holds the checkout's origin, which
				// names the repository alone; an origin in another spelling is
				// replaced by the new one.
				if moved := strings.Replace(e.Source, oldBase, newBase, 1); moved != e.Source {
					e.Source = moved
				} else {
					e.Source = newBase
				}
				e.RepoURL = newRepoURL
			case e.RepoURL == oldRepoURL:
				// A member's record names its repository in RepoURL.
				e.RepoURL = newRepoURL
				if oldBase != newBase {
					e.Source = strings.Replace(e.Source, oldBase, newBase, 1)
				}
			default:
				continue
			}
			updatedSources[filepath.ToSlash(install.KeyToRelPath(key, e))] = e.Source
			updated++
		}
		// Also update the entry itself if it was freshly created (no RepoURL yet).
		if entry.RepoURL != newRepoURL {
			entry.Source = req.Source
			entry.RepoURL = newRepoURL
			updatedSources[filepath.ToSlash(m.RelPath)] = entry.Source
			updated++
		}
	} else if entry.IsPackage() || parsed.Type == install.SourceTypeArchive {
		entry.SetSource(parsed)
		updatedSources[filepath.ToSlash(m.RelPath)] = entry.Source
		updated = 1
	} else {
		// A skill picked out of a repository folder keeps that folder when the
		// new address names the repository alone (resolved as keptSource above);
		// otherwise the record would point at the repo root and `update <name>`
		// could no longer find it.
		if keptSource != parsed {
			entry.Source = keptSource.Raw
			entry.RepoURL = keptSource.CloneURL
			entry.Subdir = keptSource.Subdir
		} else {
			entry.Source = req.Source
			entry.RepoURL = newRepoURL
			if parsed.IsGit() {
				entry.Subdir = parsed.Subdir
			}
		}
		updatedSources[filepath.ToSlash(m.RelPath)] = entry.Source
		updated = 1
	}

	if err := m.Store.Save(m.StoreDir); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save metadata: "+err.Error())
		return
	}
	if command, ok := install.SourceCommand(oldSource); ok {
		forgetUnusedCommands([]string{command}, m.StoreDir)
	}

	if s.IsProjectMode() && s.projectCfg != nil {
		if err := s.syncProjectSourceURL(m, updatedSources, repoRoot, oldRepoURL, newRepoURL); err != nil {
			s.writeOpsLog("skill.source", "error", start, map[string]any{
				"name":      name,
				"kind":      m.Kind,
				"oldSource": oldSource,
				"newSource": req.Source,
			}, err.Error())
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if projectAgents != nil {
		if err := projectAgents.For(s.projectCfg).Reconcile(); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	s.writeOpsLog("skill.source", "ok", start, map[string]any{
		"name":      name,
		"kind":      m.Kind,
		"oldSource": oldSource,
		"newSource": req.Source,
		"updated":   updated,
	}, "")

	writeJSON(w, map[string]any{
		"success": true,
		"source":  entry.Source,
		"repoUrl": entry.RepoURL,
		"updated": updated,
	})
}

// trackedRepoKey returns the store key of the tracked repo at repoRoot: its
// path relative to storeDir, in slash form.
func trackedRepoKey(storeDir, repoRoot string) string {
	rel, err := filepath.Rel(storeDir, repoRoot)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

// syncProjectSourceURL keeps .skillshare/config.yaml and skills.lock.json in sync
// when a skill or agent's source URL is edited in project dashboard mode.
func (s *Server) syncProjectSourceURL(m *metadataLookup, updatedSources map[string]string, repoRoot, oldRepoURL, newRepoURL string) error {
	relRepo := ""
	if repoRoot != "" {
		if rel, err := filepath.Rel(m.StoreDir, repoRoot); err == nil {
			relRepo = filepath.ToSlash(rel)
		}
	}
	newRepoURL = install.DeclaredSource(newRepoURL)
	oldBase := strings.TrimSuffix(install.DeclaredSource(oldRepoURL), ".git")
	newBase := strings.TrimSuffix(newRepoURL, ".git")

	cfgChanged := false
	for i := range s.projectCfg.Skills {
		sk := &s.projectCfg.Skills[i]
		if sk.EffectiveKind() != m.Kind {
			continue
		}
		fullName := sk.FullName()
		if newSrc, ok := updatedSources[fullName]; ok && newSrc != "" {
			if newSrc = install.DeclaredSource(newSrc); sk.Source != newSrc {
				sk.Source = newSrc
				cfgChanged = true
			}
			continue
		}
		if m.Kind == "skill" && relRepo != "" && sk.Tracked && fullName == relRepo {
			newSrc := newRepoURL
			if oldBase != "" && oldBase != newBase && strings.Contains(install.DeclaredSource(sk.Source), oldBase) {
				newSrc = strings.Replace(install.DeclaredSource(sk.Source), oldBase, newBase, 1)
			}
			if newSrc != "" && sk.Source != newSrc {
				sk.Source = newSrc
				cfgChanged = true
			}
		}
	}
	if !cfgChanged {
		return nil
	}
	if err := s.projectCfg.Save(s.projectRoot); err != nil {
		return fmt.Errorf("failed to save project config: %w", err)
	}
	if m.Kind == "skill" {
		if err := config.WriteProjectLock(s.projectRoot, s.projectCfg, m.Store, m.StoreDir); err != nil {
			return fmt.Errorf("failed to update %s: %w", install.LockFileName, err)
		}
	}
	return nil
}

// metadataLookup holds the result of findMetadataEntry.
type metadataLookup struct {
	Store       *install.MetadataStore
	StoreDir    string
	Entry       *install.MetadataEntry // nil if resource exists on disk but has no metadata
	RelPath     string
	SourcePath  string
	ContentPath string
	IsInRepo    bool
	Kind        string // "skill" or "agent"
}

// findMetadataEntry looks up a metadata entry by name across skills and agents stores.
func (s *Server) findMetadataEntry(name, kind, source, agentsSource string) *metadataLookup {
	if kind != "agent" && source != "" {
		discovered, err := sync.DiscoverSourceSkillsAll(source, s.skillsWalk())
		if err == nil {
			if d := findDiscovered(discovered, name); d != nil {
				return &metadataLookup{
					Store: s.skillsStore, StoreDir: source,
					Entry:   s.skillsStore.GetByPath(d.RelPath),
					RelPath: d.RelPath, SourcePath: d.SourcePath,
					ContentPath: filepath.Join(d.SourcePath, "SKILL.md"),
					IsInRepo:    d.IsInRepo, Kind: "skill",
				}
			}
		}
	}

	if kind != "skill" && agentsSource != "" {
		if d, err := findAgent(agentsSource, name); err == nil {
			agentKey := strings.TrimSuffix(d.RelPath, ".md")
			return &metadataLookup{
				Store: s.agentsStore, StoreDir: agentsSource,
				Entry:   s.agentsStore.GetByPath(agentKey),
				RelPath: agentKey, SourcePath: filepath.Dir(d.SourcePath),
				ContentPath: d.SourcePath,
				IsInRepo:    d.IsInRepo, Kind: "agent",
			}
		}
	}

	return nil
}

// findRepoRoot walks up from path looking for a tracked-skill .git directory,
// strictly BELOW root. The source root itself is never a tracked repo (it holds
// many skills from different sources), and it may legitimately be a GitSync repo
// — treating it as a tracked repo would rewrite that repo's origin. Returns the
// directory containing .git, or "" if none found.
func findRepoRoot(path, root string) string {
	cleanRoot := filepath.Clean(root)
	prefix := cleanRoot + string(filepath.Separator)
	for dir := filepath.Clean(path); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		// Stop once we reach the source root (or step outside it): a tracked
		// skill's .git always lives in a subdirectory, never at root itself.
		if dir == cleanRoot || !strings.HasPrefix(dir, prefix) {
			break
		}
		if fi, err := os.Stat(filepath.Join(dir, ".git")); err == nil && fi.IsDir() {
			return dir
		}
	}
	return ""
}

// resolveEditableSkillPath locates the on-disk markdown file for a skill or agent.
// For skills this is <skillDir>/SKILL.md; for agents this is the agent's single .md file.
// Returns (absPath, resolvedKind, error).
func (s *Server) resolveEditableSkillPath(source, agentsSource, name, kind string) (string, string, error) {
	if kind != "agent" && source != "" {
		discovered, err := sync.DiscoverSourceSkillsAll(source, s.skillsWalk())
		if err == nil {
			if d := findDiscovered(discovered, name); d != nil {
				skillMd := filepath.Join(d.SourcePath, "SKILL.md")
				if !withinDir(skillMd, d.SourcePath) {
					return "", "", fmt.Errorf("invalid skill path")
				}
				return skillMd, "skill", nil
			}
		}
	}

	if kind != "skill" && agentsSource != "" {
		if d, err := findAgent(agentsSource, name); err == nil {
			if !withinDir(d.SourcePath, agentsSource) {
				return "", "", fmt.Errorf("invalid agent path")
			}
			return d.SourcePath, "agent", nil
		}
	}

	return "", "", fmt.Errorf("skill not found: %s", name)
}

// withinDir reports whether path is inside (or equal to) dir.
// Uses filepath.Rel for correctness on case-insensitive filesystems.
func withinDir(path, dir string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(path))
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel))
}

// writeSourceFileAtomic replaces a file in the skills source through the
// source-write handle, so neither the temp file nor the rename can reach
// outside the source through a link, and a file that is a link is refused.
// The file's current content is kept in the file history first.
func writeSourceFileAtomic(source, path string, data []byte, follow *sourcewalk.Follow, expected string) error {
	src, err := sourcefs.Open(source, follow)
	if err != nil {
		return err
	}
	defer src.Close()
	rel, err := src.Rel(path)
	if err != nil {
		return err
	}
	if err := backupSourceFile(src, rel, path, expected); err != nil {
		return err
	}
	return src.WriteFileAtomic(rel, data, 0o644)
}

// backupSourceFile keeps the current content of rel, when it exists, in the
// file history before skillshare replaces it. A link is refused before it is read.
func backupSourceFile(src *sourcefs.Root, rel, path, expected string) error {
	if err := src.CheckNoLink(rel); err != nil {
		return err
	}
	f, err := src.OpenFile(rel, os.O_RDONLY, 0)
	if errors.Is(err, fs.ErrNotExist) {
		if expected != "" {
			return errEditorConflict
		}
		return nil
	}
	if err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		return err
	}
	if expected != "" && expected != contentVersion(data) {
		return errEditorConflict
	}
	return sync.BackupContent(path, data, sync.BackupReasonEdit)
}

// writeFileAtomic writes data to a temp file in the same directory, then renames it
// into place. This prevents partial writes if the process is killed mid-write.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".skillshare-"+filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("chmod temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		cleanup()
		return fmt.Errorf("rename temp: %w", err)
	}
	return nil
}
