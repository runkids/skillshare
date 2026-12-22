package server

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

// handleTargetExclude adds skills to, or takes them off, the exclude list of
// one or more targets in one write: the Skills page's per-group target switch
// (#1201). It writes each flat name as a literal pattern and removes only the
// entries that are exactly a name, so any other pattern the user wrote stays. Turning on also adds the names an
// include list misses; `kept` counts the named skills a pattern the user wrote
// still keeps out of each target.
func (s *Server) handleTargetExclude(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var body struct {
		Targets []string `json:"targets"`
		Names   []string `json:"names"`
		Exclude bool     `json:"exclude"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); err != nil {
		if !errors.Is(err, errBodyTooLarge) {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return
	}
	if len(body.Targets) == 0 || len(body.Names) == 0 {
		writeError(w, http.StatusBadRequest, "targets and names are required")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	defaultMode := s.cfg.Mode
	for _, name := range body.Targets {
		target, ok := s.cfg.Targets[name]
		if !ok {
			writeError(w, http.StatusNotFound, "target not found: "+name)
			return
		}
		if msg := excludeRefusal(name, target, defaultMode); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	// Targets writing one skills folder must keep the same filters, or each sync
	// undoes the other's (the target page warns about it): switch them together.
	targets := slices.Clone(body.Targets)
	for _, name := range body.Targets {
		for _, other := range config.SkillsSharedWith(s.cfg.Targets, name) {
			if !slices.Contains(targets, other) && excludeRefusal(other, s.cfg.Targets[other], defaultMode) == "" {
				targets = append(targets, other)
			}
		}
	}

	for _, name := range targets {
		target := s.cfg.Targets[name]
		// Skills is shared with the loaded config; edit a copy.
		sk := *target.EnsureSkills()
		sk.Exclude = editExclude(sk.Exclude, body.Names, body.Exclude)
		if !body.Exclude {
			sk.Include = widenInclude(sk.Include, body.Names)
		}
		target.Skills = &sk
		s.cfg.Targets[name] = target
		if s.IsProjectMode() {
			for i := range s.projectCfg.Targets {
				if s.projectCfg.Targets[i].Name == name {
					psk := s.projectCfg.Targets[i].EnsureSkills()
					psk.Include, psk.Exclude = sk.Include, sk.Exclude
					break
				}
			}
		}
	}

	if err := s.saveAndReloadConfig(); err != nil {
		s.writeOpsLog("target", "error", start, s.excludeLogArgs(targets, body.Names, body.Exclude), err.Error())
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.writeOpsLog("target", "ok", start, s.excludeLogArgs(targets, body.Names, body.Exclude), "")

	resp := map[string]any{"success": true}
	if !body.Exclude {
		resp["kept"] = s.keptOut(targets, body.Names)
	}
	writeJSON(w, resp)
}

// excludeRefusal says why the switch cannot write a target's exclude list, or "".
func excludeRefusal(name string, target config.TargetConfig, defaultMode string) string {
	if target.ProjectRoot() != "" {
		return name + " belongs to a project; edit the project instead"
	}
	sc := target.SkillsConfig()
	if !sc.IsEnabled() {
		return name + " has skills off"
	}
	if sc.Mode == "symlink" || (sc.Mode == "" && defaultMode == "symlink") {
		return name + " uses symlink mode, where exclude does not apply"
	}
	return ""
}

func (s *Server) excludeLogArgs(targets, names []string, exclude bool) map[string]any {
	return map[string]any{"action": "exclude", "targets": targets, "names": len(names), "exclude": exclude, "scope": "ui"}
}

// editExclude adds each name as a literal pattern, once, or removes the entries
// that name it exactly, written either way.
func editExclude(list, names []string, add bool) []string {
	out := slices.Clone(list)
	for _, name := range names {
		lit := ssync.LiteralPattern(name)
		if add {
			if !slices.Contains(out, lit) && !slices.Contains(out, name) {
				out = append(out, lit)
			}
			continue
		}
		out = slices.DeleteFunc(out, func(p string) bool { return p == lit || p == name })
	}
	return out
}

// widenInclude adds the names an include list misses, as the switch on a
// skill's own page does; with no include list every name already passes.
func widenInclude(list, names []string) []string {
	if len(list) == 0 {
		return list
	}
	out := slices.Clone(list)
	for _, name := range names {
		if ok, err := ssync.ShouldSyncFlatName(name, out, nil); err == nil && !ok {
			out = append(out, ssync.LiteralPattern(name))
		}
	}
	return out
}

// keptOut counts, per target, the named skills a filter still keeps out: an
// include list or a pattern the user wrote. A skill's own targets field is left
// out: the dashboard already shows that target locked for it. Callers hold s.mu.
func (s *Server) keptOut(targets, names []string) map[string]int {
	kept := map[string]int{}
	skills, err := ssync.DiscoverSourceSkills(s.cfg.EffectiveSkillsSource(), s.skillsWalk())
	if err != nil {
		return kept
	}
	all := s.cloneTargets()
	for _, name := range targets {
		tc := all[name]
		rows, err := ssync.ClassifySkillsForTarget(skills, name, tc.SkillsConfig())
		if err != nil {
			continue
		}
		for _, sk := range skills {
			status := rows[sk.RelPath].Status
			if slices.Contains(names, sk.FlatName) && (status == "excluded" || status == "not_included") {
				kept[name]++
			}
		}
	}
	return kept
}
