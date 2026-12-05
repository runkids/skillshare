package server

import (
	"cmp"
	"net/http"
	"slices"

	"skillshare/internal/profileapply"
	ssync "skillshare/internal/sync"
	"skillshare/internal/usage"
)

type analyzeCharTokensResponse struct {
	Chars           int `json:"chars"`
	EstimatedTokens int `json:"estimated_tokens"`
}

type analyzeSkillResponse struct {
	Name              string            `json:"name"`
	DisplayName       string            `json:"display_name,omitempty"` // set only when it differs from name
	DescriptionChars  int               `json:"description_chars"`
	DescriptionTokens int               `json:"description_tokens"`
	BodyChars         int               `json:"body_chars"`
	BodyTokens        int               `json:"body_tokens"`
	LintIssues        []ssync.LintIssue `json:"lint_issues,omitempty"`
	Local             bool              `json:"local,omitempty"`
	Disabled          bool              `json:"disabled,omitempty"`
	Path              string            `json:"path"`
	IsTracked         bool              `json:"is_tracked"`
	Targets           []string          `json:"targets,omitempty"`
	Description       string            `json:"description,omitempty"`
	Usage             *usage.SkillUsage `json:"usage,omitempty"` // set when the target's agent has usage data
}

type analyzeTargetResponse struct {
	Name         string                    `json:"name"`
	SkillCount   int                       `json:"skill_count"`
	AlwaysLoaded analyzeCharTokensResponse `json:"always_loaded"`
	OnDemandMax  analyzeCharTokensResponse `json:"on_demand_max"`
	Skills       []analyzeSkillResponse    `json:"skills"`
	Usage        *usage.TargetUsage        `json:"usage,omitempty"` // nil when the agent keeps no usage data
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	profileScope := profileapply.Scope{ConfigPath: s.configPath()}
	if s.IsProjectMode() {
		profileScope = profileapply.Scope{ProjectRoot: s.projectRoot}
	}
	profileView, err := profileapply.Load(profileScope)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := profileView.ActiveProfileError(); err != nil {
		writeProfileError(w, err, nil)
		return
	}
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	targets := s.cfg.Targets
	defaultMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	s.mu.RUnlock()

	discovered, err := ssync.DiscoverSourceSkillsForAnalyze(source, ignorePatterns, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	entries := make([]analyzeTargetResponse, 0)
	var used []*usage.Target // by entry
	reader := usage.NewReader(false, targets)
	for name, target := range targets {
		filtered, ferr := ssync.TargetSkills(name, target, defaultMode, source, discovered)
		if ferr != nil || len(filtered) == 0 {
			continue
		}

		// No usage data must not read as "not used", so those targets carry none.
		targetUsed := reader.Target(name, target, s.projectRoot)
		entryNames := ssync.TargetEntryNames(name, target, discovered)

		skills := make([]analyzeSkillResponse, 0, len(filtered))
		var totalDescChars, totalBodyChars, totalDescTokens, totalBodyTokens int
		for _, sk := range filtered {
			displayName := ssync.SkillLabel(name, target, sk)
			if displayName == sk.FlatName {
				displayName = ""
			}
			totalDescChars += sk.DescChars
			totalBodyChars += sk.BodyChars
			totalDescTokens += sk.DescTokens
			totalBodyTokens += sk.BodyTokens
			var skillUsage *usage.SkillUsage
			if targetUsed != nil {
				skillUsage = targetUsed.Skill(sk.SourcePath, ssync.TargetEntryName(entryNames, sk), sk.DescTokens)
			}
			skills = append(skills, analyzeSkillResponse{
				Name:              sk.FlatName,
				DisplayName:       displayName,
				DescriptionChars:  sk.DescChars,
				DescriptionTokens: sk.DescTokens,
				BodyChars:         sk.BodyChars,
				BodyTokens:        sk.BodyTokens,
				LintIssues:        sk.LintIssues,
				Local:             sk.Local,
				Disabled:          sk.Disabled,
				Path:              sk.RelPath,
				IsTracked:         sk.IsInRepo,
				Targets:           sk.Targets,
				Description:       sk.Description,
				Usage:             skillUsage,
			})
		}

		slices.SortFunc(skills, func(a, b analyzeSkillResponse) int {
			return cmp.Compare(b.DescriptionChars, a.DescriptionChars)
		})

		entries = append(entries, analyzeTargetResponse{
			Name:       name,
			SkillCount: len(skills),
			AlwaysLoaded: analyzeCharTokensResponse{
				Chars:           totalDescChars,
				EstimatedTokens: totalDescTokens,
			},
			OnDemandMax: analyzeCharTokensResponse{
				Chars:           totalBodyChars,
				EstimatedTokens: totalBodyTokens,
			},
			Skills: skills,
		})
		used = append(used, targetUsed)
	}
	// A summary names the other targets that counted the same loads, so it waits
	// for all of them.
	for i, t := range used {
		entries[i].Usage = targetUsage(t)
	}

	slices.SortFunc(entries, func(a, b analyzeTargetResponse) int {
		return cmp.Compare(b.AlwaysLoaded.Chars, a.AlwaysLoaded.Chars)
	})

	writeJSON(w, map[string]any{"targets": entries})
}

// targetUsage is a target's usage summary, or nil when it has no usage data.
func targetUsage(used *usage.Target) *usage.TargetUsage {
	if used == nil {
		return nil
	}
	return used.Summary()
}
