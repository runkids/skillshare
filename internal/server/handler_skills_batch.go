package server

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	ssync "skillshare/internal/sync"
	"skillshare/internal/utils"
)

const targetFrontmatterCode = "target_frontmatter"

type setSkillTargetsRequest struct {
	Target string `json:"target"`
}

// handleSetSkillTargets handles PATCH /api/skills/{name}/targets.
// Sets or removes the target for a single skill.
func (s *Server) handleSetSkillTargets(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	name := r.PathValue("name")

	var req setSkillTargetsRequest
	if err := decodeJSON(w, r, &req, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		}
		return
	}

	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	s.mu.RUnlock()

	walk := s.skillsWalk()
	discovered, err := ssync.DiscoverSourceSkillsAll(source, walk)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to discover skills: "+err.Error())
		return
	}

	if d := findDiscovered(discovered, name); d != nil {
		if bErr := install.BundleSkillError(name, s.skillEntry(filepath.ToSlash(d.RelPath))); bErr != nil {
			writeError(w, http.StatusConflict, bErr.Error())
			return
		}
		var values []string
		if req.Target != "" {
			values = []string{req.Target}
		}

		s.mu.Lock()
		if d.IsInRepo || s.skillsStore.HasTargetOverrideOwner(source, d.RelPath) {
			// Tracked-repo and installed skills keep their SKILL.md untouched so
			// clones stay clean and later updates keep the dashboard choice; the
			// targets live in .metadata.json.
			if d.IsInRepo {
				s.skillsStore.SetTargetOverride(d.RelPath, values)
			} else {
				s.skillsStore.SetInstalledTargets(d.RelPath, values)
			}
			err := s.skillsStore.Save(s.cfg.EffectiveSkillsSource())
			s.mu.Unlock()

			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to update skill: "+err.Error())
				return
			}
		} else {
			skillMDPath := filepath.Join(d.SourcePath, "SKILL.md")
			before, _ := utils.FileHashFormatted(skillMDPath)
			changed, err := setSourceFrontmatterList(source, skillMDPath, "metadata.targets", values, walk.Follow)
			if err == nil {
				key := filepath.ToSlash(d.RelPath)
				_, dirty := s.skillsStore.TargetOverrides[key]
				delete(s.skillsStore.TargetOverrides, key)
				if changed {
					if after, hashErr := utils.FileHashFormatted(skillMDPath); hashErr == nil {
						dirty = s.skillsStore.CarryFileHash(d.RelPath, "SKILL.md", before, after) || dirty
					}
				}
				if dirty {
					err = s.skillsStore.Save(s.cfg.EffectiveSkillsSource())
				}
			}
			s.mu.Unlock()

			if err != nil {
				writeTargetError(w, "skill", err)
				return
			}
		}

		s.writeOpsLog("set-skill-targets", "ok", start, map[string]any{
			"name":   name,
			"target": req.Target,
			"scope":  "ui",
		}, "")

		writeJSON(w, map[string]any{"success": true})
		return
	}

	// Try agents if skill not found
	s.mu.RLock()
	agentsSource := s.agentsSource()
	s.mu.RUnlock()

	if agentsSource != "" {
		agents, _ := resource.AgentKind{}.DiscoverAll(agentsSource)
		for _, d := range agents {
			if d.FlatName != name {
				continue
			}

			var values []string
			if req.Target != "" {
				values = []string{req.Target}
			}

			s.mu.Lock()
			_, projectAgents, err := s.trackProjectAgents(true)
			if err != nil {
				s.mu.Unlock()
				writeTargetError(w, "agent", err)
				return
			}
			before, _ := utils.FileHashFormatted(d.SourcePath)
			changed, err := setSourceFrontmatterList(agentsSource, d.SourcePath, "targets", values, nil)
			if err == nil && changed {
				if after, hashErr := utils.FileHashFormatted(d.SourcePath); hashErr == nil && s.agentsStore.CarryFileHash(agentMetaKey(d.RelPath), filepath.Base(d.RelPath), before, after) {
					err = s.agentsStore.Save(agentsSource)
				}
			}
			if err == nil && projectAgents != nil {
				err = projectAgents.For(s.projectCfg).Reconcile()
			}
			s.mu.Unlock()

			if err != nil {
				writeTargetError(w, "agent", err)
				return
			}

			s.writeOpsLog("set-agent-targets", "ok", start, map[string]any{
				"name":   name,
				"target": req.Target,
				"scope":  "ui",
			}, "")

			writeJSON(w, map[string]any{"success": true})
			return
		}
	}

	writeError(w, http.StatusNotFound, "resource not found: "+name)
}

func writeTargetError(w http.ResponseWriter, kind string, err error) {
	if errors.Is(err, utils.ErrTargetFrontmatter) {
		writeCodedError(w, http.StatusUnprocessableEntity, targetFrontmatterCode, err.Error(), nil)
		return
	}
	status := http.StatusInternalServerError
	if kind == "skill" && errors.Is(err, sourcefs.ErrLink) {
		status = http.StatusBadRequest
	}
	writeError(w, status, "failed to update "+kind+": "+err.Error())
}

// setSourceFrontmatterList keeps target assignment inside the source write boundary.
func setSourceFrontmatterList(source, path, field string, values []string, follow *sourcewalk.Follow) (bool, error) {
	root, err := sourcefs.Open(source, follow)
	if err != nil {
		return false, err
	}
	defer root.Close()
	rel, err := root.Rel(path)
	if err != nil {
		return false, err
	}
	if err := root.CheckNoLink(rel); err != nil {
		return false, err
	}
	file, err := root.OpenFile(rel, os.O_RDONLY, 0)
	if err != nil {
		return false, err
	}
	data, err := io.ReadAll(file)
	file.Close()
	if err != nil {
		return false, err
	}
	out, err := utils.RewriteFrontmatterList(data, field, values)
	if err != nil {
		return false, err
	}
	if bytes.Equal(out, data) {
		return false, nil
	}
	if err := ssync.BackupContent(path, data, ssync.BackupReasonEdit); err != nil {
		return false, err
	}
	err = root.WriteFileAtomic(rel, out, 0644)
	return err == nil, err
}
