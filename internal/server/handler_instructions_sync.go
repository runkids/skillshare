package server

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
	"unicode/utf8"

	"skillshare/internal/config"
	"skillshare/internal/instructions"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

type instructionChange struct {
	Target  string `json:"target"`
	Path    string `json:"path"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Mode    string `json:"mode"`
	LinkTo  string `json:"link_to,omitempty"`
	Created bool   `json:"created"`
	Deleted bool   `json:"deleted,omitempty"`
	Edited  bool   `json:"edited"`
}

func writeInstructionPlanError(w http.ResponseWriter, err error) {
	writeCodedError(w, 400, "instructions_assign_failed", err.Error(), map[string]string{"detail": err.Error()})
}

// Include the assignment as well as its rendered text. Different sources can
// have identical content, but sharing them has different future effects.
func reviewInstructionPlan(w http.ResponseWriter, preview bool, token string, changes []instructionChange, binding any) bool {
	// Managed modes can write through a link. Equal text at another
	// destination does not authorize changing that file.
	destinations := make([]string, len(changes))
	for i, change := range changes {
		dest, err := utils.ConfigWritePath(change.Path, false)
		if err != nil {
			if preview {
				writeInstructionPlanError(w, err)
			} else {
				writeInstructionPreviewStale(w)
			}
			return false
		}
		destinations[i] = dest
	}
	data, err := json.Marshal([]any{binding, changes, destinations})
	if err != nil {
		writeInstructionPlanError(w, err)
		return false
	}
	current := fmt.Sprintf("%x", sha256.Sum256(data))
	if preview {
		writeJSON(w, map[string]any{"changes": changes, "token": current})
		return false
	}
	if token != current {
		writeInstructionPreviewStale(w)
		return false
	}
	return true
}

func writeInstructionPreviewStale(w http.ResponseWriter) {
	writeCodedError(w, 409, "instructions_preview_stale", "preview is out of date", map[string]string{})
}

var errInstructionDirectory = errors.New("instruction path is a directory")

func currentInstruction(target, path string) (instructionChange, error) {
	c := instructionChange{Target: target, Path: path}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		c.Created = true
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if info.IsDir() {
		return c, fmt.Errorf("%s: %w", path, errInstructionDirectory)
	}
	if !info.Mode().IsRegular() || info.Size() > maxInstructionsBytes {
		return c, fmt.Errorf("cannot preview %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if !utf8.Valid(data) {
		return c, fmt.Errorf("%s is not UTF-8", path)
	}
	c.Before = string(data)
	c.After = c.Before
	return c, nil
}

func (c *instructionChange) preview(f syncpkg.ExtraFile, root string, overwrite bool) error {
	var previous *string
	if c.Mode != "" {
		previous = &c.After
	}
	after, err := syncpkg.PreviewExtraFile(f, root, c.After, previous, overwrite)
	if err != nil {
		return err
	}
	if !utf8.ValidString(after) {
		return fmt.Errorf("%s is not UTF-8", f.Source)
	}
	c.Mode, c.After, c.Deleted, c.LinkTo = f.Mode, after, false, ""
	if f.Mode == "symlink" || f.Mode == "merge" {
		c.LinkTo = f.Source
	}
	return nil
}

// Mirror Assign's restore-first order. Multiple imports and managed blocks
// on the same file must produce a single final before/after pair.
func previewAssignment(old, next []config.ExtraConfig, t instructions.Target, want []string, r instructions.Resolver) (*instructionChange, error) {
	c, err := currentInstruction(t.Name, t.File)
	if err != nil {
		return nil, err
	}
	for _, e := range old {
		if !instructions.IsShared(e) || slices.Contains(want, e.Name) {
			continue
		}
		_, j := instructions.Find(old, e.Name, t.File, r)
		if j < 0 {
			continue
		}
		f := instructions.ExtraFile(e, j, r)
		var previous *string
		if c.Mode != "" {
			previous = &c.After
		}
		p, err := syncpkg.PreviewDetach(f, previous)
		if err != nil {
			return nil, err
		}
		c.After, c.LinkTo, c.Deleted = p.Content, p.LinkTo, p.Kind == syncpkg.RestoreKindDelete
		c.Mode = f.Mode
	}
	for _, name := range want {
		if _, j := instructions.Find(old, name, t.File, r); j >= 0 {
			continue
		}
		i, j := instructions.Find(next, name, t.File, r)
		f := instructions.ExtraFile(next[i], j, r)
		if err := c.preview(f, "", false); err != nil {
			return nil, err
		}
	}
	if c.Mode == "" {
		return nil, nil
	}
	return &c, nil
}

func (s *Server) sharedSyncPlan(extra config.ExtraConfig, targets []string) ([]instructionChange, []syncpkg.ExtraFile, error) {
	names := map[string][]string{}
	for _, t := range s.instructionTargets() {
		if t.SameAs == "" {
			path := filepath.Clean(t.Path)
			names[path] = append(names[path], t.Name)
		}
	}
	selected := map[string]bool{}
	for _, name := range targets {
		selected[name] = false
	}
	changes := []instructionChange{}
	var files []syncpkg.ExtraFile
	res := s.instructionsResolver()
	seen := map[string]bool{}
	for j, tc := range extra.Targets {
		f := instructions.ExtraFile(extra, j, res)
		path := filepath.Clean(f.Target)
		aliases := names[path]
		if len(aliases) == 0 {
			aliases = []string{tc.Path}
		}
		// Names are sorted. Acknowledge every selected alias but show the
		// first matching name and write its destination only once.
		name := ""
		for _, alias := range aliases {
			if _, ok := selected[alias]; targets == nil || ok {
				selected[alias] = true
				if name == "" {
					name = alias
				}
			}
		}
		if name == "" || seen[path] {
			continue
		}
		seen[path] = true
		status := syncpkg.ExtraFileStatus(f)
		if status == "synced" {
			continue
		}
		c, err := currentInstruction(name, f.Target)
		if err != nil {
			return nil, nil, err
		}
		c.Edited = status == "modified"
		if err := c.preview(f, s.projectRoot, true); err != nil {
			return nil, nil, err
		}
		changes = append(changes, c)
		files = append(files, f)
	}
	for name, found := range selected {
		if !found {
			return nil, nil, fmt.Errorf("unknown target: %s", name)
		}
	}
	return changes, files, nil
}

func (s *Server) handleSharedSync(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")
	preview := r.Method == http.MethodGet
	var body struct {
		Targets []string `json:"targets"`
		Token   string   `json:"token"`
	}
	if preview {
		body.Targets = r.URL.Query()["target"]
	} else if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeCodedError(w, 400, "instructions_invalid_json", "invalid JSON body", map[string]string{})
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	extra, ok := s.sharedExtra(name)
	if !ok || !instructions.IsShared(extra) {
		writeCodedError(w, 404, "instructions_shared_not_found", "shared instruction file not found: "+name, map[string]string{"name": name})
		return
	}
	if err := s.validateSharedExtras(name); err != nil {
		writeInstructionPlanError(w, err)
		return
	}
	changes, files, err := s.sharedSyncPlan(extra, body.Targets)
	if err != nil {
		writeInstructionPlanError(w, err)
		return
	}
	if !reviewInstructionPlan(w, preview, body.Token, changes, []any{"sync", extra, body.Targets}) {
		return
	}
	args := map[string]any{"name": name, "targets": body.Targets, "scope": "ui"}
	for i, f := range files {
		// A first sync over a local file needs the normal attach-time
		// restore point. Only an edited block needs an explicit overwrite.
		if changes[i].Edited && (f.Mode == "prepend" || f.Mode == "append") {
			err = syncpkg.ReapplyExtraFile(f, s.projectRoot)
		} else {
			_, err = syncpkg.SyncExtraFile(f, false, s.projectRoot)
		}
		if err != nil {
			s.writeOpsLog("instructions-sync", "error", start, args, err.Error())
			writeCodedError(w, 500, "instructions_sync_failed", err.Error(), map[string]string{"detail": err.Error()})
			return
		}
	}
	s.writeOpsLog("instructions-sync", "ok", start, args, "")
	writeJSON(w, map[string]any{"success": true, "changes": changes})
}
