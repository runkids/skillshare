package server

import (
	"cmp"
	"net/http"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/listing"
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
	manualOnly        bool              // disable-model-invocation: true, which some Agents leave out of the listing
}

type analyzeTargetResponse struct {
	Name         string                    `json:"name"`
	SkillCount   int                       `json:"skill_count"`
	AlwaysLoaded analyzeCharTokensResponse `json:"always_loaded"`
	OnDemandMax  analyzeCharTokensResponse `json:"on_demand_max"`
	Skills       []analyzeSkillResponse    `json:"skills"`
	Usage        *usage.TargetUsage        `json:"usage,omitempty"` // nil when the agent keeps no usage data
	// SkillListing names each Agent reading this target's folder whose listing
	// is over its own limit, so it hides some descriptions.
	SkillListing []listing.Warning `json:"skill_listing,omitempty"`
	// ListingUsage is each Agent's listing against its limit, over or not.
	ListingUsage []listing.Warning `json:"listing_usage,omitempty"`
}

// handleAnalyze reports what each target's skills cost and how often they were used.
// Counting use reads every session log that changed; ?usage=cached answers from the last
// count instead, so the dashboard can show the skills right away.
func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	targets := s.cfg.Targets
	s.mu.RUnlock()
	// The logs come first: reading them can take a minute, and the config and skills read
	// after them are then current when the answer leaves.
	reader := usage.NewReader(r.URL.Query().Get("usage") == "cached", targets)
	for name, target := range targets {
		reader.Target(name, target, s.projectRoot)
	}

	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	targets = s.cfg.Targets
	defaultMode := s.cfg.Mode
	ignore := s.cfg.Ignore
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(ignore)
	mcpService := s.mcpService()
	s.mu.RUnlock()

	discovered, err := ssync.DiscoverSkillsForTargetAnalysis(source, ignorePatterns, targets, defaultMode, s.skillsWalk())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	entries := make([]analyzeTargetResponse, 0)
	var used []*usage.Target // by entry
	for name, target := range targets {
		filtered, ferr := ssync.TargetSkills(name, target, defaultMode, source, discovered, ignore...)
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
				manualOnly:        sk.ManualOnly,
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
	var pools map[listing.PoolKey]listing.Pool
	if listing.NeedsPools(targets) {
		if costs, err := mcpService.ToolCosts(); err == nil {
			pools = listing.MCPPools(costs)
		}
	}
	attachListing(entries, targets, s.IsProjectMode(), pools)

	slices.SortFunc(entries, func(a, b analyzeTargetResponse) int {
		// Targets synced alike cost the same, and the map gave them no order.
		return cmp.Or(cmp.Compare(b.AlwaysLoaded.Chars, a.AlwaysLoaded.Chars), cmp.Compare(a.Name, b.Name))
	})

	writeJSON(w, map[string]any{"targets": entries})
}

// attachListing marks each entry whose skill listing is over its Agent's own
// limit. The Agent lists every skill it finds, so local skills count too.
func attachListing(entries []analyzeTargetResponse, targets map[string]config.TargetConfig, project bool, pools map[listing.PoolKey]listing.Pool) {
	skills := make(map[string][]listing.Skill, len(entries))
	index := make(map[string]int, len(entries))
	for i, e := range entries {
		list := make([]listing.Skill, 0, len(e.Skills))
		for _, sk := range e.Skills {
			list = append(list, listing.Skill{Chars: sk.DescriptionChars, Tokens: sk.DescriptionTokens, Description: sk.Description, ManualOnly: sk.manualOnly})
		}
		skills[e.Name] = list
		index[e.Name] = i
	}
	// A target that shares the limit shows it too.
	each := func(warnings []listing.Warning, add func(e *analyzeTargetResponse, w listing.Warning)) {
		for _, w := range warnings {
			group := w.Target
			if w.Group != "" {
				group = w.Group
			}
			for _, name := range append([]string{group}, w.Also...) {
				if i, ok := index[name]; ok {
					add(&entries[i], w)
				}
			}
		}
	}
	all, over := listing.Usage(skills, targets, project, pools)
	each(over, func(e *analyzeTargetResponse, w listing.Warning) {
		e.SkillListing = append(e.SkillListing, w)
	})
	each(all, func(e *analyzeTargetResponse, w listing.Warning) {
		e.ListingUsage = append(e.ListingUsage, w)
	})
}

// targetUsage is a target's usage summary, or nil when it has no usage data.
func targetUsage(used *usage.Target) *usage.TargetUsage {
	if used == nil {
		return nil
	}
	return used.Summary()
}
