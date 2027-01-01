package server

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/gitexclude"
	"skillshare/internal/instructions"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// resolveExtensionSpec resolves a target's extension value into a transform
// spec, mirroring the CLI's resolveExtension. A bare name resolves under the
// current mode's extensions dir; a path (contains a separator or starts with
// ".") is used directly. An empty value yields (nil, nil) — no transform.
func (s *Server) resolveExtensionSpec(ext string) (*syncpkg.ExtensionSpec, error) {
	return syncpkg.ResolveExtensionSpec(ext, s.extensionsDir())
}

// extrasListEntry is the JSON response shape for a single extra.
type extrasListEntry struct {
	Name         string             `json:"name"`
	File         string             `json:"file,omitempty"` // single-file extra: the synced file in source_dir
	SourceDir    string             `json:"source_dir"`
	SourceType   string             `json:"source_type"`
	FileCount    int                `json:"file_count"`
	SourceExists bool               `json:"source_exists"`
	Targets      []extrasTargetInfo `json:"targets"`
	// Project names the project that declares the extra. Its name is
	// <project>@<extra> and its target paths are absolute.
	Project string `json:"project,omitempty"`
}

// extrasTargetInfo is the per-target sync status inside an extra entry.
type extrasTargetInfo struct {
	Path string `json:"path"`
	// RelPath is Path relative to the project folder ("." for the folder
	// itself) for an extra declared in a project.
	RelPath   string   `json:"rel_path,omitempty"`
	Mode      string   `json:"mode"`
	Flatten   bool     `json:"flatten"`
	Extension string   `json:"extension,omitempty"`
	As        string   `json:"as,omitempty"` // single-file extra: target filename
	Include   []string `json:"include,omitempty"`
	Exclude   []string `json:"exclude,omitempty"`
	FileCount int      `json:"file_count"` // source files this target syncs after include/exclude
	Status    string   `json:"status"`     // "synced", "drift", "modified", "not synced", "no source"
}

// extrasSourceDir returns the source directory for the named extra in the
// current mode.
func (s *Server) extrasSourceDir(extra config.ExtraConfig) string {
	if s.IsProjectMode() {
		return config.ResolveExtrasSourceDirProject(extra, s.projectCfg.EffectiveExtrasSource(s.projectRoot), s.projectRoot)
	}
	return config.ResolveExtrasSourceDir(extra, s.cfg.EffectiveExtrasSource(), s.cfg.EffectiveSkillsSource())
}

// extrasConfig returns the extras slice for the current mode.
func (s *Server) extrasConfig() []config.ExtraConfig {
	if s.IsProjectMode() {
		return s.projectCfg.Extras
	}
	return s.cfg.Extras
}

// syncedExtras returns the extras sync covers in the current mode: in global
// mode also those declared inside projects, named <project>@<extra>.
func (s *Server) syncedExtras() []config.ExtraConfig {
	if s.IsProjectMode() {
		return s.projectCfg.Extras
	}
	return s.cfg.EffectiveExtras()
}

func resolveExtrasTargetPath(projectRoot, path string) string {
	resolved := config.ExpandPath(path)
	if projectRoot != "" && !filepath.IsAbs(resolved) {
		return filepath.Join(projectRoot, filepath.FromSlash(resolved))
	}
	return resolved
}

// handleExtras — GET /api/extras
func (s *Server) handleExtras(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	extras := s.syncedExtras()
	projectRoot := s.projectRoot
	folders := s.projectFolders()
	source := s.cfg.EffectiveSkillsSource()
	extrasSource := s.cfg.EffectiveExtrasSource()
	// rawExtrasSource is the user's explicit configuration value (either the
	// legacy extras_source field or the new sources.extras field). It is empty
	// only when the user did not configure either, so source_type can
	// distinguish "default" (derived) from "extras_source" (user-configured).
	rawExtrasSource := s.cfg.ExtrasSource
	if rawExtrasSource == "" {
		rawExtrasSource = s.cfg.Sources.Extras
	}
	var projectExtrasParent string
	if s.IsProjectMode() {
		projectExtrasParent = s.projectCfg.EffectiveExtrasSource(s.projectRoot)
	}
	s.mu.RUnlock()

	isProjectMode := projectRoot != ""

	// Resolve the extras_source value for source_type resolution (global mode only).
	resolvedExtrasSource := ""
	if !isProjectMode {
		resolvedExtrasSource = rawExtrasSource
	}

	entries := make([]extrasListEntry, 0, len(extras))
	for _, extra := range extras {
		var sourceDir string
		if isProjectMode {
			sourceDir = config.ResolveExtrasSourceDirProject(extra, projectExtrasParent, projectRoot)
		} else {
			sourceDir = config.ResolveExtrasSourceDir(extra, extrasSource, source)
		}
		entry := extrasListEntry{
			Name:       extra.Name,
			File:       extra.File,
			SourceDir:  sourceDir,
			SourceType: config.ResolveExtrasSourceType(extra, resolvedExtrasSource),
		}
		projectFolder := ""
		if project, _, ok := config.SplitProjectTarget(extra.Name); ok && !isProjectMode {
			entry.Project = project
			projectFolder = folders[project]
		}

		files, err := syncpkg.DiscoverExtraSource(sourceDir, extra.File)
		if err != nil {
			entry.SourceExists = false
			entry.FileCount = 0
		} else {
			entry.SourceExists = true
			entry.FileCount = len(files)
		}

		entry.Targets = make([]extrasTargetInfo, 0, len(extra.Targets))
		for _, t := range extra.Targets {
			m := syncpkg.ExtraTargetMode(t.Mode, extra.File != "")
			targetPath := resolveExtrasTargetPath(projectRoot, t.Path)
			ti := extrasTargetInfo{
				Path:      t.Path,
				Mode:      m,
				Flatten:   t.Flatten,
				Extension: t.Extension,
				As:        t.As,
				Include:   t.Include,
				Exclude:   t.Exclude,
			}
			if projectFolder != "" {
				ti.RelPath = relToFolder(projectFolder, t.Path)
			}
			// A missing source leaves targetFiles empty; entry.SourceExists reports it.
			targetFiles, _, _ := syncpkg.DiscoverExtraTargetFiles(sourceDir, extra.File, t)
			ti.FileCount = len(targetFiles)

			if extra.File != "" {
				ti.Status = syncpkg.ExtraFileStatus(syncpkg.NewExtraFile(sourceDir, extra.File, targetPath, t.As, m))
				entry.Targets = append(entry.Targets, ti)
				continue
			}

			// Transform extensions use copy semantics. Resolve the mode through
			// the shared resolver instead of EffectiveMode, whose generic "merge"
			// default for an empty mode would make a valid extension target always
			// report drift.
			if t.Extension != "" {
				resolved, modeErr := syncpkg.ResolveExtensionMode(t.Mode)
				if modeErr != nil {
					// Invalid config (extension with a non-copy mode): sync rejects
					// it with a clear error, so flag drift here rather than guessing.
					ti.Status = "drift"
					entry.Targets = append(entry.Targets, ti)
					continue
				}
				m = resolved
				ti.Mode = m
			}

			if !entry.SourceExists {
				ti.Status = "no source"
			} else if _, statErr := os.Stat(targetPath); os.IsNotExist(statErr) {
				ti.Status = "not synced"
			} else {
				// A transform extension renames output (e.g. .md → .toml), so
				// resolve its output_ext to compare against the right target
				// filenames — otherwise status is always reported as drift.
				var spec *syncpkg.ExtensionSpec
				if t.Extension != "" {
					var serr error
					spec, serr = s.resolveExtensionSpec(t.Extension)
					if serr != nil {
						log.Printf("warning: extension %q for extra %q could not be resolved (%v); sync status may be inaccurate", t.Extension, extra.Name, serr)
					}
				}
				resolved := t
				resolved.Path = targetPath
				ti.Status = syncpkg.ExtraFolderStatus(extra.Name, sourceDir, resolved, m, targetFiles, spec)
			}

			entry.Targets = append(entry.Targets, ti)
		}

		entries = append(entries, entry)
	}

	writeJSON(w, map[string]any{"extras": entries})
}

// handleExtrasExtensions — GET /api/extras/extensions
// Lists transform extensions available in the current mode's extensions
// directory (~/.config/skillshare/extensions globally, .skillshare/extensions
// in project mode). Used by the UI to populate the per-target extension picker.
func (s *Server) handleExtrasExtensions(w http.ResponseWriter, r *http.Request) {
	extDir := filepath.Join(filepath.Dir(s.configPath()), "extensions")
	names, err := syncpkg.ListExtensions(extDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if names == nil {
		names = []string{}
	}
	writeJSON(w, map[string]any{"extensions": names})
}

// extrasDiffItem represents one file that needs action during sync.
type extrasDiffItem struct {
	Action string `json:"action"` // "create" or "update"
	File   string `json:"file"`
	Reason string `json:"reason"`
}

// extrasDiffEntry is the per-extra/target diff response shape.
type extrasDiffEntry struct {
	Name   string           `json:"name"`
	Target string           `json:"target"`
	Mode   string           `json:"mode"`
	Synced bool             `json:"synced"`
	Items  []extrasDiffItem `json:"items"`
}

// handleExtrasDiff — GET /api/extras/diff
func (s *Server) handleExtrasDiff(w http.ResponseWriter, r *http.Request) {
	// Snapshot config under RLock, then release before I/O.
	s.mu.RLock()
	extras := s.syncedExtras()
	projectRoot := s.projectRoot
	source := s.cfg.EffectiveSkillsSource()
	extrasSource := s.cfg.EffectiveExtrasSource()
	var projectExtrasParent string
	if s.IsProjectMode() {
		projectExtrasParent = s.projectCfg.EffectiveExtrasSource(s.projectRoot)
	}
	preview := syncpkg.ExtraRunOptions{ResolveExtension: s.resolveExtensionSpec, Previewed: map[string]bool{}}
	if slices.ContainsFunc(extras, func(e config.ExtraConfig) bool { return e.Name == config.AgentsExtraName }) {
		preview.AgentTargetPaths = s.extrasAgentTargetPaths()
	}
	s.mu.RUnlock()

	isProjectMode := projectRoot != ""

	filterName := r.URL.Query().Get("name")

	out := make([]extrasDiffEntry, 0)
	for _, extra := range extras {
		if filterName != "" && extra.Name != filterName {
			continue
		}

		var sourceDir string
		if isProjectMode {
			sourceDir = config.ResolveExtrasSourceDirProject(extra, projectExtrasParent, projectRoot)
		} else {
			if err := config.ValidateGlobalExtraSource(extra); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			sourceDir = config.ResolveExtrasSourceDir(extra, extrasSource, source)
		}
		if extra.File != "" {
			out = append(out, extraFileDiffEntries(extra, sourceDir, projectRoot, preview.Previewed)...)
			continue
		}
		for _, t := range extra.Targets {
			files, _, err := syncpkg.DiscoverExtraTargetFiles(sourceDir, "", t)
			if err != nil {
				// Source doesn't exist — report the target as needing creation
				m := t.Mode
				if m == "" {
					m = "merge"
				}
				out = append(out, extrasDiffEntry{
					Name:   extra.Name,
					Target: t.Path,
					Mode:   m,
					Synced: false,
					Items:  []extrasDiffItem{{Action: "create", File: "*", Reason: "no source directory"}},
				})
				continue
			}

			m := syncpkg.ExtraTargetMode(t.Mode, extra.File != "")
			// Transform extensions use copy semantics; resolve through the shared
			// resolver so the diff isn't computed against the merge default. On an
			// invalid (non-copy) mode, leave m as-is — sync surfaces that error.
			// Resolve the extension too, so the diff compares against the transformed
			// target filenames (e.g. .md → .toml) instead of reporting false drift.
			var spec *syncpkg.ExtensionSpec
			if t.Extension != "" {
				if resolved, modeErr := syncpkg.ResolveExtensionMode(t.Mode); modeErr == nil {
					m = resolved
				}
				var serr error
				spec, serr = s.resolveExtensionSpec(t.Extension)
				if serr != nil {
					log.Printf("warning: extension %q for extra %q could not be resolved (%v); diff may report false drift", t.Extension, extra.Name, serr)
				}
			}

			targetPath := resolveExtrasTargetPath(projectRoot, t.Path)
			resolved := t
			resolved.Path = targetPath
			items := buildExtrasDiffItems(files, sourceDir, m, resolved, spec)
			synced := len(items) == 0
			removed, kept := syncpkg.ExtraRemovals(extra.Name, sourceDir, resolved, files, preview)
			for _, item := range removed {
				items = append(items, extrasDiffItem{Action: "prune", File: item.File, Reason: item.Reason})
				synced = false
			}
			for _, k := range kept {
				items = append(items, extrasDiffItem{Action: "skip", File: k.Row, Reason: k.Warning})
			}

			out = append(out, extrasDiffEntry{
				Name:   extra.Name,
				Target: t.Path,
				Mode:   m,
				Synced: synced,
				Items:  items,
			})
		}
	}

	writeJSON(w, map[string]any{"extras": out})
}

// extraFileDiffEntries reports each target of a single-file extra as one item.
func extraFileDiffEntries(extra config.ExtraConfig, sourceDir, projectRoot string, previewed map[string]bool) []extrasDiffEntry {
	var out []extrasDiffEntry
	for _, t := range extra.Targets {
		resolve := func(path string) string { return resolveExtrasTargetPath(projectRoot, path) }
		f := syncpkg.NewExtraFile(sourceDir, extra.File, resolve(t.Path), t.As, t.Mode)
		syncpkg.ClaimExtraFile(f.WithSiblings(extra, resolve), previewed)
		entry := extrasDiffEntry{Name: extra.Name, Target: t.Path, Mode: f.Mode, Items: []extrasDiffItem{}}
		switch status := syncpkg.ExtraFileStatus(f); status {
		case "synced":
			entry.Synced = true
		case "no source":
			entry.Items = append(entry.Items, extrasDiffItem{Action: "create", File: extra.File, Reason: "no source file"})
		case "not synced":
			entry.Items = append(entry.Items, extrasDiffItem{Action: "create", File: filepath.Base(f.Target), Reason: "missing in target"})
		default:
			entry.Items = append(entry.Items, extrasDiffItem{Action: "update", File: filepath.Base(f.Target), Reason: cmp.Or(syncpkg.ExtraFileBlocked(f), status)})
		}
		out = append(out, entry)
	}
	return out
}

// buildExtrasDiffItems returns the list of files that differ between source and
// target. With spec set, a transform extension is in effect: the expected target
// file carries the transformed extension (e.g. foo.md → foo.toml) and is checked
// against what sync recorded, as CheckSyncStatus does for the list.
func buildExtrasDiffItems(sourceFiles []string, sourceDir, mode string, target config.ExtraTargetConfig, spec *syncpkg.ExtensionSpec) []extrasDiffItem {
	targetDir, flatten := target.Path, target.Flatten
	if mode == "symlink" {
		return extraDirLinkItems(sourceDir, targetDir)
	}
	if syncpkg.LeftSymlinkMode(mode, targetDir, sourceDir) {
		return []extrasDiffItem{{Action: "update", File: filepath.Base(targetDir), Reason: syncpkg.FolderLinkReason}}
	}
	if syncpkg.ExtraOverlapsSource(targetDir, sourceDir) {
		return []extrasDiffItem{{Action: "update", File: filepath.Base(targetDir), Reason: syncpkg.OwnSourceReason}}
	}
	var items []extrasDiffItem
	seen := make(map[string]string)
	outputExt := ""
	var converted func(rel, srcPath string) (current, recorded bool)
	if spec != nil {
		outputExt = spec.OutputExt
		converted = syncpkg.ConvertedFileMatches(targetDir)
	}
	replaces := syncpkg.ReplacesExtraCopy(target, sourceDir, sourceFiles)
	// drift is the reason for a file that sync keeps, unless the copy is its own.
	drift := func(tgtRel, reason string) string {
		if replaces(tgtRel) {
			return syncpkg.OutdatedExtraCopyReason
		}
		return reason
	}

	for _, rel := range sourceFiles {
		tgtRel, prev := syncpkg.ExtraOutputRel(rel, flatten, outputExt, seen)
		if prev != "" {
			continue
		}
		sourceFile := filepath.Join(sourceDir, rel)
		targetFile := filepath.Join(targetDir, tgtRel)
		inPlace, reason := syncpkg.ExtraFilePlace(sourceFile, targetFile, mode, spec != nil)
		if inPlace {
			continue
		}
		if reason != "" {
			items = append(items, extrasDiffItem{Action: "update", File: rel, Reason: reason})
			continue
		}

		info, err := os.Lstat(targetFile)
		if err != nil {
			// Target file missing
			items = append(items, extrasDiffItem{
				Action: "create",
				File:   rel,
				Reason: "missing in target",
			})
			continue
		}

		isLink := utils.IsLinkMode(targetFile, info.Mode())
		current := isLink && mode == "merge" && syncpkg.ExtraLinkCurrent(targetFile, sourceDir, sourceFile)
		if isLink && !current && syncpkg.KeepsLink(targetFile, sourceDir, sourceFile) {
			items = append(items, extrasDiffItem{Action: "update", File: rel, Reason: syncpkg.ForeignExtraLinkReason})
			continue
		}

		switch mode {
		case "merge":
			if isLink {
				if !current {
					items = append(items, extrasDiffItem{
						Action: "update",
						File:   rel,
						Reason: "symlink target mismatch",
					})
				}
			} else {
				items = append(items, extrasDiffItem{
					Action: "update",
					File:   rel,
					Reason: drift(tgtRel, "not a symlink"),
				})
			}
		case "copy":
			if !info.Mode().IsRegular() {
				items = append(items, extrasDiffItem{
					Action: "update",
					File:   rel,
					Reason: "not a regular file",
				})
			} else if spec != nil {
				if current, _ := converted(tgtRel, sourceFile); !current {
					reason := drift(tgtRel, "content differs")
					if syncpkg.HoldsSource(targetFile, sourceFile) {
						reason = syncpkg.OwnSourceReason
					}
					items = append(items, extrasDiffItem{Action: "update", File: rel, Reason: reason})
				}
			} else if equal, err := syncpkg.CompareContent(sourceFile, targetFile); err != nil {
				items = append(items, extrasDiffItem{Action: "update", File: rel, Reason: syncpkg.UnreadableExtraReason})
			} else if !equal {
				items = append(items, extrasDiffItem{Action: "update", File: rel, Reason: drift(tgtRel, "content differs")})
			}
		}
	}

	return items
}

// extraDirLinkItems reports a symlink-mode extra as one item for its target
// folder, which sync links as a whole, instead of one per source file.
func extraDirLinkItems(sourceDir, targetDir string) []extrasDiffItem {
	name := filepath.Base(targetDir)
	switch state := syncpkg.ExtraDirLinkState(sourceDir, targetDir); state {
	case syncpkg.ExtraLinkSynced:
		return nil
	case syncpkg.ExtraLinkMissing:
		return []extrasDiffItem{{Action: "create", File: name, Reason: "missing in target"}}
	case syncpkg.ExtraLinkNotLink:
		if own, _ := syncpkg.OwnExtraFiles(targetDir, sourceDir, 1); len(own) > 0 {
			return []extrasDiffItem{{Action: "update", File: name, Reason: syncpkg.ExtraFolderHoldsOwnFiles}}
		}
		return []extrasDiffItem{{Action: "update", File: name, Reason: state}}
	default:
		if syncpkg.CanRepairExtraDirLink(sourceDir, targetDir) {
			state = "linked to previous project folder"
		}
		return []extrasDiffItem{{Action: "update", File: name, Reason: state}}
	}
}

// extraCreateBody is the request body of POST /api/extras. A name of the form
// <project>@<extra> creates an extra declared inside that project; its target
// paths are relative to the project folder.
type extraCreateBody struct {
	Name    string `json:"name"`
	Source  string `json:"source,omitempty"`
	Folder  string `json:"folder,omitempty"` // a folder in the extras directory, shared by several single-file extras
	File    string `json:"file,omitempty"`   // single-file extra: the file in the source dir
	Targets []struct {
		Path      string `json:"path"`
		Mode      string `json:"mode"`
		Flatten   bool   `json:"flatten"`
		Extension string `json:"extension,omitempty"`
		As        string `json:"as,omitempty"` // single-file extra: target filename
	} `json:"targets"`
}

// handleExtrasCreate — POST /api/extras
func (s *Server) handleExtrasCreate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var body extraCreateBody
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	if _, _, ok := config.SplitProjectTarget(body.Name); ok {
		s.createProjectExtra(w, r, start, body)
		return
	}
	if err := config.ValidateExtraName(body.Name); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(body.Targets) == 0 {
		writeError(w, http.StatusBadRequest, "at least one target is required")
		return
	}
	if body.Folder != "" && body.Source != "" {
		writeError(w, http.StatusBadRequest, "source and folder cannot both be set")
		return
	}
	if body.Folder == "." || body.Folder == ".." || strings.ContainsAny(body.Folder, `/\`) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("folder %q must be a plain folder name", body.Folder))
		return
	}

	// Validate mode and flatten values
	for _, t := range body.Targets {
		if err := config.ValidateExtraMode(t.Mode); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if t.Flatten {
			if err := config.ValidateExtraFlatten(true, t.Mode); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for duplicate
	if err := config.ValidateExtraNameUnique(body.Name, s.extrasConfig()); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	// A folder other than the name becomes the source: absolute in global
	// mode, relative to the project root in project mode.
	if body.Folder != "" && body.Folder != body.Name {
		if s.IsProjectMode() {
			dir := filepath.Join(s.projectCfg.EffectiveExtrasSource(s.projectRoot), body.Folder)
			rel, err := filepath.Rel(s.projectRoot, dir)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			body.Source = filepath.ToSlash(rel)
		} else {
			body.Source = filepath.Join(s.cfg.EffectiveExtrasSource(), body.Folder)
		}
	}

	// Build ExtraConfig
	if !s.requireAbsoluteGlobalPath(w, body.Source) {
		return
	}
	if !s.IsProjectMode() && body.Source != "" {
		resolved, err := config.ResolveGlobalPath(body.Source)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		body.Source = resolved
	}
	extra := config.ExtraConfig{Name: body.Name, Source: body.Source, File: body.File}
	for _, t := range body.Targets {
		if t.Path == "" {
			writeError(w, http.StatusBadRequest, "target path is required")
			return
		}
		if !s.requireAbsoluteGlobalPath(w, t.Path) {
			return
		}
		et := config.ExtraTargetConfig{Path: t.Path, Mode: t.Mode, Flatten: t.Flatten, Extension: t.Extension, As: t.As}
		et.Normalize()
		extra.Targets = append(extra.Targets, et)
	}
	if err := config.ValidateExtraConfig(extra); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Append to config (extras source resolution is handled by
	// s.cfg.EffectiveExtrasSource() inside s.extrasSourceDir; no backfill needed).
	// The same ownership and import checks add-target runs.
	var validateErr error
	if s.IsProjectMode() {
		prev := s.projectCfg.Extras
		s.projectCfg.Extras = append(slices.Clone(prev), extra)
		if validateErr = s.projectCfg.ValidateExtras(s.projectRoot, extra.Name); validateErr != nil {
			s.projectCfg.Extras = prev
		}
	} else {
		prev := s.cfg.Extras
		s.cfg.Extras = append(slices.Clone(prev), extra)
		if validateErr = s.cfg.ValidateExtras(extra.Name); validateErr != nil {
			s.cfg.Extras = prev
		}
	}
	if validateErr != nil {
		var conflict *config.ExtraTargetConflict
		if errors.As(validateErr, &conflict) {
			writeExtraTargetConflict(w, validateErr, conflict.Target)
		} else {
			writeError(w, http.StatusBadRequest, validateErr.Error())
		}
		return
	}

	if err := s.saveConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save config: "+err.Error())
		return
	}

	// Create source directory
	sourceDir := s.extrasSourceDir(extra)
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create source directory: "+err.Error())
		return
	}

	if err := s.reloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload config: "+err.Error())
		return
	}

	s.writeOpsLog("extras-init", "ok", start, map[string]any{
		"name":    body.Name,
		"targets": len(body.Targets),
		"scope":   "ui",
	}, "")

	writeJSON(w, map[string]any{"success": true, "name": body.Name})
}

type extraTargetSyncResult struct {
	Target    string   `json:"target"`
	Mode      string   `json:"mode"`
	Synced    int      `json:"synced"`
	Skipped   int      `json:"skipped"`
	Pruned    int      `json:"pruned"`
	Errors    []string `json:"errors,omitempty"`
	Error     string   `json:"error,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
	SkippedBy string   `json:"skipped_by,omitempty"`
}

type extraSyncResult struct {
	Name     string                  `json:"name"`
	Targets  []extraTargetSyncResult `json:"targets"`
	Warnings []string                `json:"warnings,omitempty"`
}

// handleExtrasSync — POST /api/extras/sync
func (s *Server) handleExtrasSync(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var body struct {
		Name string `json:"name"`
		// Project limits the sync to the extras declared in that project,
		// given as its config key.
		Project string `json:"project"`
		DryRun  bool   `json:"dry_run"`
		Force   bool   `json:"force"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); errors.Is(err, errBodyTooLarge) {
		return
	} else if err != nil && r.ContentLength > 0 {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	s.mu.RLock()
	if validationErr := s.validateExtra(); validationErr != nil {
		s.mu.RUnlock()
		if !writeExtraTargetConflict(w, validationErr, body.Name) {
			writeError(w, http.StatusBadRequest, validationErr.Error())
		}
		return
	}
	match := func(name string) bool { return body.Name == "" || name == body.Name }
	if body.Project != "" && !s.IsProjectMode() {
		root, err := lookupProjectRoot(s.cfg.Projects, body.Project)
		if err != nil {
			s.mu.RUnlock()
			writeError(w, http.StatusBadRequest, "unknown project: "+body.Project)
			return
		}
		prefix := config.ProjectTargetName(s.cfg.Projects[root].ProjectName(root), "")
		byName := match
		match = func(name string) bool { return strings.HasPrefix(name, prefix) && byName(name) }
	}
	results := s.syncExtrasMatching(match, body.DryRun, body.Force)
	s.mu.RUnlock()

	if body.Name != "" && len(results) == 0 {
		writeError(w, http.StatusNotFound, "extra not found: "+body.Name)
		return
	}

	status, errCount := extrasSyncStatus(results)
	project := body.Project
	if p, _, ok := config.SplitProjectTarget(body.Name); ok && project == "" {
		project = p
	}
	s.writeOpsLog("extras-sync", status, start, map[string]any{
		"name":    body.Name,
		"project": project,
		"dryRun":  body.DryRun,
		"force":   body.Force,
		"count":   len(results),
		"errors":  errCount,
		"scope":   "ui",
	}, "")

	writeJSON(w, map[string]any{"extras": results})
}

// extrasSyncStatus counts errors like `sync extras` (one per failed target plus
// each per-file error) and returns the oplog status: "ok" without errors,
// "error" when every target that ran failed, else "partial". Skipped targets
// and extras with a missing source are not failures.
func extrasSyncStatus(results []extraSyncResult) (string, int) {
	var ran, failed, errCount int
	for _, extra := range results {
		for _, t := range extra.Targets {
			if t.SkippedBy != "" {
				continue
			}
			ran++
			n := len(t.Errors)
			if t.Error != "" {
				n++
			}
			if n > 0 {
				failed++
				errCount += n
			}
		}
	}
	switch {
	case errCount == 0:
		return "ok", 0
	case failed == ran:
		return "error", errCount
	default:
		return "partial", errCount
	}
}

// syncExtras syncs every extra (or only the one named) into its targets.
// Per-target failures are reported in the results. Callers must hold s.mu.
func (s *Server) syncExtras(name string, dryRun, force bool) []extraSyncResult {
	return s.syncExtrasMatching(func(n string) bool { return name == "" || n == name }, dryRun, force)
}

// syncExtrasMatching syncs the extras whose name match accepts.
func (s *Server) syncExtrasMatching(match func(name string) bool, dryRun, force bool) []extraSyncResult {
	projectRoot := s.projectRoot
	opts := syncpkg.ExtraRunOptions{
		DryRun:           dryRun,
		Force:            force,
		ProjectRoot:      projectRoot,
		ResolvePath:      func(path string) string { return resolveExtrasTargetPath(projectRoot, path) },
		ResolveExtension: s.resolveExtensionSpec,
		Previewed:        map[string]bool{},
	}
	// Global sync also covers the extras declared inside projects.
	extras := s.syncedExtras()
	opts.CheckDir = config.NewExtraDirectoryCheck(extras, s.extrasSourceDir, opts.ResolvePath)
	for _, extra := range extras {
		if extra.Name == config.AgentsExtraName {
			opts.AgentTargetPaths = s.extrasAgentTargetPaths()
			break
		}
	}

	results := make([]extraSyncResult, 0)

	for _, extra := range extras {
		if !match(extra.Name) {
			continue
		}
		sourceDir := s.extrasSourceDir(extra)
		run := syncpkg.RunExtraTargets(extra, sourceDir, opts)
		result := extraSyncResult{
			Name:    extra.Name,
			Targets: make([]extraTargetSyncResult, 0, len(extra.Targets)),
		}
		if run.SourceMissing {
			result.Warnings = []string{fmt.Sprintf("Source directory does not exist: %s. Create it to start syncing %s", sourceDir, extra.Name)}
		}

		for _, tr := range run.Targets {
			t := tr.Target
			out := extraTargetSyncResult{
				Target: t.Path,
				Mode:   syncpkg.ExtraTargetMode(t.Mode, extra.File != ""),
				Errors: []string{},
			}
			switch {
			case tr.SkippedBy != "":
				out.Mode = tr.Mode
				out.SkippedBy = tr.SkippedBy
			case tr.ExtensionErr != nil:
				out.Error = "extension " + t.Extension + ": " + tr.ExtensionErr.Error()
			case tr.ModeErr != nil:
				out.Error = "extension " + t.Extension + ": " + tr.ModeErr.Error()
			case tr.Err != nil:
				out.Mode = tr.Mode
				out.Error = tr.Err.Error()
			default:
				out.Mode = tr.Mode
				out.Synced = tr.Result.Synced
				out.Skipped = tr.Result.Skipped
				out.Pruned = tr.Result.Pruned
				out.Warnings = tr.Result.Warnings
				if tr.Result.Errors != nil {
					out.Errors = tr.Result.Errors
				}
			}
			result.Targets = append(result.Targets, out)
		}

		results = append(results, result)
	}
	if !dryRun && !s.IsProjectMode() {
		// A failure shows on the extras that deliver into that project.
		for _, r := range gitexclude.Reconcile(s.cfg, nil) {
			w := r.Warning()
			for i := range results {
				if w != "" && extraDeliversInto(s.cfg, results[i].Name, config.ExpandPath(r.Root)) {
					results[i].Warnings = append(results[i].Warnings, w)
				}
			}
		}
	}

	return results
}

// extraDeliversInto reports whether the extra named name has a target in root.
func extraDeliversInto(cfg *config.Config, name, root string) bool {
	for _, extra := range cfg.EffectiveExtras() {
		if extra.Name != name {
			continue
		}
		for _, t := range extra.Targets {
			if path := filepath.Clean(config.ExpandPath(t.Path)); utils.PathsEqual(path, root) || utils.PathHasPrefix(path, root+string(filepath.Separator)) {
				return true
			}
		}
	}
	return false
}

// extrasAgentTargetPaths returns the agents sync target paths for
// syncpkg.ExtraRunOptions.AgentTargetPaths. Callers must hold s.mu.
func (s *Server) extrasAgentTargetPaths() map[string]bool {
	builtinAgents := s.builtinAgentTargets()
	var paths []string
	for name, target := range s.cfg.Targets {
		if p := resolveAgentPath(target, builtinAgents, name, s.IsProjectMode()); p != "" {
			paths = append(paths, resolveExtrasTargetPath(s.projectRoot, p))
		}
	}
	return syncpkg.AgentTargetPaths(s.agentsSource(), paths)
}

type extraModeBody struct {
	Target    string  `json:"target"`
	Mode      string  `json:"mode"`
	Flatten   *bool   `json:"flatten,omitempty"`
	Extension *string `json:"extension,omitempty"`
}

// handleExtrasMode — PATCH /api/extras/{name}/mode
func (s *Server) handleExtrasMode(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")

	var body extraModeBody
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}

	if body.Target == "" {
		writeError(w, http.StatusBadRequest, "target is required")
		return
	}
	if err := config.ValidateExtraMode(body.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, _, ok := config.SplitProjectTarget(name); ok {
		s.modeProjectExtra(w, r, start, name, body)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	extras := s.extrasConfig()

	// Find extra and target, update mode and flatten in-place
	found := false
	for i, extra := range extras {
		if extra.Name != name {
			continue
		}
		for j, t := range extra.Targets {
			if t.Path == body.Target {
				if err := changeExtraTarget(extra, &extras[i].Targets[j], body.Mode, body.Flatten, body.Extension); err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}
				if body.Mode == "import" {
					if err := s.validateExtra(name); err != nil {
						extras[i].Targets[j] = t
						writeError(w, http.StatusBadRequest, err.Error())
						return
					}
				}

				found = true
				break
			}
		}
		if !found {
			writeError(w, http.StatusNotFound, "target not found: "+body.Target)
			return
		}
		break
	}
	if !found {
		writeError(w, http.StatusNotFound, "extra not found: "+name)
		return
	}

	if err := s.saveAndReloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("extras-mode", "ok", start, map[string]any{
		"name":   name,
		"target": body.Target,
		"mode":   body.Mode,
		"scope":  "ui",
	}, "")

	writeJSON(w, map[string]any{"success": true, "name": name, "target": body.Target, "mode": body.Mode})
}

// changeExtraTarget applies a mode, flatten or extension change to t, a target
// of extra, after checking the combination. An empty mode keeps the current one.
func changeExtraTarget(extra config.ExtraConfig, t *config.ExtraTargetConfig, mode string, flatten *bool, extension *string) error {
	// Determine effective mode, flatten, and extension after this change
	newMode := mode
	if newMode == "" {
		newMode = t.Mode
	}
	newFlatten := t.Flatten
	if flatten != nil {
		newFlatten = *flatten
	}
	newExtension := t.Extension
	if extension != nil {
		newExtension = *extension
	}

	// An extension transform implies copy mode. Reject only a mode
	// explicitly requested in this call that conflicts; otherwise
	// force copy, overriding any prior mode on the target. Filters
	// are not dropped here: symlink with filters fails validation.
	if newExtension != "" && mode != "" && mode != "copy" {
		return errors.New("extension requires copy mode, but mode " + mode + " was set on the target")
	}
	newMode = config.ExtraTargetConfig{Mode: newMode, Extension: newExtension}.EffectiveMode()

	// Validate the combination
	if err := config.ValidateExtraFlatten(newFlatten, newMode); err != nil {
		return err
	}
	if extra.File != "" || config.ManagedExtraMode(newMode) || len(t.Include) > 0 || len(t.Exclude) > 0 {
		changed := config.ExtraTargetConfig{Path: t.Path, Mode: newMode, Flatten: newFlatten, Extension: newExtension, As: t.As, Include: t.Include, Exclude: t.Exclude}
		if err := config.ValidateExtraConfig(config.ExtraConfig{Name: extra.Name, File: extra.File, Targets: []config.ExtraTargetConfig{changed}}); err != nil {
			return err
		}
	}

	t.Mode = newMode
	if flatten != nil {
		t.Flatten = *flatten
	}
	if extension != nil {
		t.Extension = *extension
	}
	return nil
}

// handleExtrasDelete — DELETE /api/extras/{name}
func (s *Server) handleExtrasDelete(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")
	if _, _, ok := config.SplitProjectTarget(name); ok {
		s.deleteProjectExtra(w, r, start, name)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Find the extra
	extras := s.extrasConfig()
	idx := -1
	for i, e := range extras {
		if e.Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeCodedError(w, http.StatusNotFound, "instructions_shared_not_found", "extra not found: "+name, map[string]string{"name": name})
		return
	}

	removed := extras[idx]
	sourceDir := s.extrasSourceDir(removed)

	// A single-file extra's targets go back to how they were (as the CLI does).
	projectRoot := s.projectRoot
	restored, restoreErr := syncpkg.RestoreExtraFileTargets(removed, sourceDir, func(p string) string {
		return resolveExtrasTargetPath(projectRoot, p)
	})
	if restoreErr == nil {
		// Remove from config
		if s.IsProjectMode() {
			s.projectCfg.Extras = append(s.projectCfg.Extras[:idx], s.projectCfg.Extras[idx+1:]...)
		} else {
			s.cfg.Extras = append(s.cfg.Extras[:idx], s.cfg.Extras[idx+1:]...)
		}

		if err := s.saveAndReloadConfig(); err != nil {
			writeCodedError(w, http.StatusInternalServerError, "instructions_save_failed", err.Error(), map[string]string{"name": name, "detail": err.Error()})
			return
		}

	}

	status, msg := "ok", ""
	if restoreErr != nil {
		status, msg = "partial", restoreErr.Error()
	}
	s.writeOpsLog("extras-remove", status, start, map[string]any{
		"name":     name,
		"restored": restored,
		"scope":    "ui",
	}, msg)

	if restoreErr != nil {
		writeCodedError(w, http.StatusInternalServerError, "instructions_restore_failed", restoreErr.Error(), map[string]string{"name": name, "detail": restoreErr.Error()})
		return
	}
	writeJSON(w, map[string]any{"success": true, "name": name, "restored": restored})
}

// handleExtrasAddTarget — POST /api/extras/{name}/targets
// Adds a new target to an existing extra. Config-only (no sync).
func (s *Server) handleExtrasAddTarget(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")

	var body struct {
		Path    string `json:"path"`
		Mode    string `json:"mode"`
		Flatten bool   `json:"flatten"`
		As      string `json:"as"` // single-file extra: target filename
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if err := config.ValidateExtraMode(body.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := config.ValidateExtraFlatten(body.Flatten, body.Mode); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, _, ok := config.SplitProjectTarget(name); ok {
		s.addTargetProjectExtra(w, r, start, name, body.Path, body.Mode, body.As, body.Flatten)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	extras := s.extrasConfig()
	idx := -1
	for i := range extras {
		if extras[i].Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeError(w, http.StatusNotFound, "extra not found: "+name)
		return
	}
	if !s.requireAbsoluteGlobalPath(w, body.Path) {
		return
	}
	newPath := filepath.Clean(resolveExtrasTargetPath(s.projectRoot, body.Path))
	for _, t := range extras[idx].Targets {
		if filepath.Clean(resolveExtrasTargetPath(s.projectRoot, t.Path)) == newPath {
			writeError(w, http.StatusConflict, "target already exists: "+body.Path)
			return
		}
	}

	storedPath := body.Path
	if !s.IsProjectMode() {
		storedPath = newPath
	}
	et := config.ExtraTargetConfig{Path: storedPath, Flatten: body.Flatten, As: body.As}
	if body.Mode != "" {
		et.Mode = body.Mode
	}
	if err := config.ValidateExtraConfig(config.ExtraConfig{Name: name, File: extras[idx].File, Targets: []config.ExtraTargetConfig{et}}); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	prev := extras[idx].Targets
	extras[idx].Targets = append(slices.Clone(prev), et)

	// The same ownership and import checks the CLI runs after --add-target.
	var validateErr error
	if s.IsProjectMode() {
		validateErr = s.projectCfg.ValidateExtras(s.projectRoot, name)
	} else {
		validateErr = s.cfg.ValidateExtras(name)
	}
	if validateErr != nil {
		extras[idx].Targets = prev
		if !writeExtraTargetConflict(w, validateErr, body.Path) {
			writeError(w, http.StatusBadRequest, validateErr.Error())
		}
		return
	}

	if err := s.saveAndReloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("extras-target", "ok", start, map[string]any{
		"name": name, "target": body.Path, "action": "add", "scope": "ui",
	}, "")

	writeJSON(w, map[string]any{"success": true, "name": name, "target": body.Path})
}

// handleExtrasRemoveTarget — DELETE /api/extras/{name}/targets
// Removes one target from an existing extra. For a directory extra it is
// config-only; a single-file extra's target is restored first (its link or
// import line goes and the file it replaced comes back), like --prune.
func (s *Server) handleExtrasRemoveTarget(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")

	var body struct {
		Path string `json:"path"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if body.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if _, _, ok := config.SplitProjectTarget(name); ok {
		s.removeTargetProjectExtra(w, r, start, name, body.Path)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	extras := s.extrasConfig()
	idx := -1
	for i := range extras {
		if extras[i].Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		writeError(w, http.StatusNotFound, "extra not found: "+name)
		return
	}
	tIdx := -1
	for j, t := range extras[idx].Targets {
		if t.Path == body.Path {
			tIdx = j
			break
		}
	}
	if tIdx == -1 {
		writeError(w, http.StatusNotFound, "target not found: "+body.Path)
		return
	}
	if len(extras[idx].Targets) == 1 && extras[idx].File == "" {
		writeError(w, http.StatusBadRequest, "cannot remove the last target; delete the extra instead")
		return
	}

	if extra := extras[idx]; extra.File != "" {
		f := instructions.ExtraFile(extra, tIdx, s.instructionsResolver())
		if _, err := syncpkg.RestoreExtraTarget(f); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to restore target: "+err.Error())
			return
		}
	}

	extras[idx].Targets = append(extras[idx].Targets[:tIdx], extras[idx].Targets[tIdx+1:]...)

	if err := s.saveAndReloadConfig(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.writeOpsLog("extras-target", "ok", start, map[string]any{
		"name": name, "target": body.Path, "action": "remove", "scope": "ui",
	}, "")

	writeJSON(w, map[string]any{"success": true, "name": name, "target": body.Path})
}
