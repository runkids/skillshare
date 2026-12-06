package server

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sort"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/gitexclude"
	"skillshare/internal/profileapply"
	"skillshare/internal/projects"
	"skillshare/internal/resource"
	"skillshare/internal/skillignore"
	ssync "skillshare/internal/sync"
	"skillshare/internal/usage"
	"skillshare/internal/utils"
)

// ignorePayload builds the common ignored-skills fields for JSON responses.
func ignorePayload(stats *skillignore.IgnoreStats) map[string]any {
	r := ssync.NewIgnoreReport(stats, "", nil)
	return map[string]any{
		"ignored_count":  r.IgnoredCount,
		"ignored_skills": r.IgnoredSkills,
		"ignore_root":    r.IgnoreRoot,
		"ignore_repos":   r.IgnoreRepos,
	}
}

type syncFailure = ssync.TargetFailure
type unmatchedInclude = ssync.TargetUnmatchedInclude

type sharedName = ssync.SharedName
type syncTargetResult = ssync.TargetResult

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var body struct {
		DryRun bool   `json:"dryRun"`
		Force  bool   `json:"force"`
		Kind   string `json:"kind"`
		// Project limits the sync to one declared project's targets.
		Project string `json:"project"`
	}
	if err := decodeJSON(w, r, &body, defaultJSONBodyLimit); errors.Is(err, errBodyTooLarge) {
		return
	}
	// Any other decode error keeps the defaults: non-dry-run, non-force, empty kind (both)

	if body.Kind != "" && body.Kind != kindSkill && body.Kind != kindAgent {
		writeError(w, http.StatusBadRequest, "invalid kind: must be 'skill', 'agent', or empty")
		return
	}

	projectOK := true
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if body.Project != "" {
			root, lookupErr := lookupProjectRoot(s.cfg.Projects, body.Project)
			if lookupErr != nil && !errors.Is(lookupErr, projects.ErrNotFound) {
				writeError(w, http.StatusBadRequest, lookupErr.Error())
				projectOK = false
				return
			}
			if _, ok := s.cfg.Projects[root]; !ok {
				writeError(w, http.StatusBadRequest, "unknown project: "+body.Project)
				projectOK = false
				return
			}
			body.Project = root
		}
	}()
	if !projectOK {
		return
	}

	scope := profileapply.Scope{ConfigPath: s.configPath()}
	if s.IsProjectMode() {
		scope = profileapply.Scope{ProjectRoot: s.projectRoot}
	}
	var syncOut *syncOutcome
	syncCode := http.StatusInternalServerError
	profileOut, err := profileapply.WithSkillSync(r.Context(), profileapply.SyncRequest{
		Scope: scope, DryRun: body.DryRun, Force: body.Force,
		SkipPendingSettlement: body.Kind == kindAgent,
		Run: func(ctx context.Context, _ *profileapply.View) (ssync.ExecuteResult, error) {
			s.mu.Lock()
			defer s.mu.Unlock()
			if body.Project != "" {
				root, lookupErr := lookupProjectRoot(s.cfg.Projects, body.Project)
				if lookupErr != nil && !errors.Is(lookupErr, projects.ErrNotFound) {
					syncCode = http.StatusBadRequest
					return ssync.ExecuteResult{}, lookupErr
				}
				if _, ok := s.cfg.Projects[root]; !ok {
					syncCode = http.StatusBadRequest
					return ssync.ExecuteResult{}, fmt.Errorf("unknown project: %s", body.Project)
				}
			}
			out, code, err := s.syncResources(start, body.DryRun, body.Force, body.Kind, body.Project)
			if err != nil {
				// Keep the 500 fallback for failures that happen after a successful
				// target sync, such as pending-profile state settlement. A successful
				// sync returns code 0; using it for a later error would make
				// http.ResponseWriter.WriteHeader panic with an invalid status.
				syncCode = code
				return ssync.ExecuteResult{}, err
			}
			syncOut = out
			return out.executed, nil
		},
		Targets: func() []string {
			if body.Kind == kindAgent || body.Project != "" {
				return []string{}
			}
			return nil
		}(),
		SkipProfileValidation: body.Kind == kindAgent,
	})
	if err != nil {
		if errors.Is(err, profileapply.ErrRefused) {
			writeProfileError(w, err, nil)
			return
		}
		writeError(w, syncCode, err.Error())
		return
	}

	resp := map[string]any{
		"results":          syncOut.results,
		"warnings":         syncOut.warnings,
		"unmatched":        syncOut.unmatched,
		"failed":           syncOut.failed,
		"folder_conflicts": syncOut.folderConflicts,
		"path_overlap":     syncOut.pathOverlap,
		"profile":          profileOut.Selection,
	}
	if len(profileOut.Executed.Warnings) > 0 {
		resp["warnings"] = syncOut.warnings
	}
	if syncOut != nil {
		resp["shared_names"] = syncOut.sharedNames
	}
	if len(syncOut.skills) > 0 {
		if contextCost := s.computeContextCost(syncOut.skills); contextCost != nil {
			resp["context_cost"] = contextCost
		}
	}
	maps.Copy(resp, ignorePayload(syncOut.ignoreStats))
	if syncOut != nil {
		maps.Copy(resp, agentIgnorePayload(s.agentsSource(), syncOut.allAgents))
	}
	writeJSON(w, resp)
}

type syncOutcome struct {
	executed        ssync.ExecuteResult
	results         []syncTargetResult
	warnings        []string
	unmatched       []unmatchedInclude
	sharedNames     []sharedName
	failed          []syncFailure
	folderConflicts []config.SkillsFolderConflict
	pathOverlap     int // targets whose path overlap the folder conflicts don't explain
	skills          []ssync.DiscoveredSkill
	ignoreStats     *skillignore.IgnoreStats
	allAgents       []resource.DiscoveredResource // nil when agents were not synced
}

// folderConflicts returns the skills folders whose targets undo each other's
// sync, never nil, plus how many targets overlap in a way they don't explain.
// harmless is passed on to config.DetectPathOverlap.
func folderConflicts(targets map[string]config.TargetConfig, isProject bool, defaultMode string, harmless func(scanner, writer string) bool) ([]config.SkillsFolderConflict, int) {
	return ssync.TargetFolderConflicts(targets, isProject, defaultMode, harmless)
}

// projectTargets returns the targets of the project declared under root.
func (s *Server) projectTargets(root string) map[string]config.TargetConfig {
	abs := config.ExpandPath(root)
	targets := map[string]config.TargetConfig{}
	for name, target := range s.cfg.Targets {
		if target.ProjectRoot() != "" && utils.PathsEqual(target.ProjectRoot(), abs) {
			targets[name] = target
		}
	}
	return targets
}

// syncResources links skills and agents (kind "" means both) into every target,
// or only the targets of the project declared under project, and logs the sync.
// A failed target, even when every target fails, is reported in failed and
// warnings; an error, with the HTTP status to report, means nothing could run.
// Callers must hold s.mu.
func (s *Server) syncResources(start time.Time, dryRun, force bool, kind, project string) (*syncOutcome, int, error) {
	profileScope := profileapply.Scope{ConfigPath: s.configPath()}
	if s.IsProjectMode() {
		profileScope = profileapply.Scope{ProjectRoot: s.projectRoot}
	}
	profileView, profileErr := profileapply.Load(profileScope)
	if profileErr != nil {
		return nil, http.StatusInternalServerError, profileErr
	}
	if profileErr := profileView.ActiveProfileError(); profileErr != nil {
		return nil, http.StatusConflict, profileErr
	}
	targets := s.cfg.Targets
	if project != "" {
		targets = s.projectTargets(project)
	}

	// Pre-check warnings via shared config validation
	warnings, invalid, validErr := config.ValidateConfigForSync(s.cfg)
	if validErr != nil {
		return nil, http.StatusBadRequest, validErr
	}

	// A project target that cannot resolve (no path) is not in s.cfg.Targets;
	// it fails like one with invalid settings.
	maps.Copy(invalid, s.unresolvedTargets)
	total := len(targets) + len(s.unresolvedTargets)

	results := make([]syncTargetResult, 0)
	failed := make([]syncFailure, 0)
	unmatched := make([]unmatchedInclude, 0)
	var sharedNames []sharedName

	// A target with invalid settings fails alone: it is skipped for skills and agents.
	runTargets := maps.Clone(targets)
	for _, name := range slices.Sorted(maps.Keys(invalid)) {
		if _, ok := targets[name]; !ok && s.unresolvedTargets[name] == nil {
			continue
		}
		delete(runTargets, name)
		err := invalid[name]
		msg := name + ": invalid config: " + err.Error()
		warnings = append(warnings, msg)
		failed = append(failed, syncFailure{Target: name, Part: "config", Error: err.Error(), Message: msg})
	}

	if !dryRun {
		warnings = append(warnings, s.backupBeforeSync(runTargets, kind != kindAgent, kind != kindSkill)...)
	}

	var ignoreStats *skillignore.IgnoreStats
	var allSkills []ssync.DiscoveredSkill
	var sourceIncomplete bool

	// Skill sync (skip when kind == "agent")
	if kind != kindAgent {
		var err error
		if !dryRun {
			if adoptErr := s.adoptMovedSkills(); adoptErr != nil {
				warnings = append(warnings, "install metadata not updated: "+adoptErr.Error())
			}
		}
		walk := s.skillsWalk()
		allSkills, ignoreStats, err = ssync.DiscoverSourceSkillsWithStatsAndContext(s.cfg.EffectiveSkillsSource(), walk)
		if err != nil {
			return nil, http.StatusInternalServerError, fmt.Errorf("failed to discover skills: %w", err)
		}
		sourceIncomplete = walk.Follow.Incomplete()
		warnings = append(warnings, ssync.SourceLinkWarnings(walk, sourceIncomplete)...)
		sharedNames = ssync.SharedNames(allSkills, runTargets, s.cfg.Mode)

		if len(allSkills) == 0 {
			warnings = append(warnings, "source directory is empty (0 skills)")
		}
	}
	discovery := ssync.TargetDiscovery{Skills: allSkills, IgnoreStats: ignoreStats, SourceIncomplete: sourceIncomplete}
	if kind != kindSkill {
		discovery.Agents, discovery.AllAgents, discovery.AgentsAvailable = ssync.DiscoverTargetAgents(s.agentsSource())
	}
	kinds := []string(nil)
	if kind != "" {
		kinds = []string{kind}
	}
	executed, err := ssync.ExecuteTargets(context.Background(), s.cfg, runTargets, ssync.ExecuteOptions{
		Kinds: kinds, DryRun: dryRun, Force: force, ProfileAware: profileView.State.Active != "" || profileView.State.Pending, ProjectMode: s.IsProjectMode(), ProjectRoot: s.projectRoot,
		AgentsSource: s.agentsSource(), Discovery: discovery, BuiltinAgentTargets: s.builtinAgentTargets(),
		ResolveExtension: s.resolveExtensionSpec, DiagnosticsTargets: s.cfg.Targets,
		MovedTargets: ssync.MovedProjectTargets(s.projectCfg, s.cfg.Targets),
	})
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	results = executed.Results
	failed = append(failed, executed.Failed...)
	unmatched = executed.Unmatched
	warnings = append(warnings, executed.Warnings...)
	if !dryRun && !s.IsProjectMode() {
		var roots []string
		if project != "" {
			roots = []string{project}
		}
		warnings = append(warnings, gitexclude.Warnings(s.cfg, roots)...)
	}

	// Log the sync operation. A target counts once however many parts failed.
	failedNames := failedTargetNames(failed)
	logArgs := map[string]any{
		"targets_total":  total,
		"targets_failed": len(failedNames),
		"dry_run":        dryRun,
		"force":          force,
		"kind":           kind,
		"scope":          "ui",
	}
	if len(failedNames) > 0 {
		logArgs["failed_targets"] = failedNames
	}
	if project != "" {
		logArgs["project"] = project
	}
	status := "ok"
	switch {
	case len(failedNames) >= total && len(failedNames) > 0:
		status = "error"
	case len(failedNames) > 0:
		status = "partial"
	}
	s.writeOpsLog("sync", status, start, logArgs, "")

	return &syncOutcome{executed: executed, results: results, warnings: warnings, unmatched: unmatched, sharedNames: sharedNames, failed: failed, folderConflicts: executed.FolderConflicts, pathOverlap: executed.PathOverlap, skills: executed.Skills, ignoreStats: executed.IgnoreStats, allAgents: executed.AllAgents}, 0, nil
}

// failedTargetNames returns the distinct targets in failed, sorted.
func failedTargetNames(failed []syncFailure) []string {
	names := make([]string, 0, len(failed))
	for _, f := range failed {
		names = append(names, f.Target)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// backupBeforeSync snapshots the target folders a sync may overwrite, as the
// CLI does, then trims old snapshots. Project mode backs up agents only, like
// `sync -p`. Failures come back as warnings. Callers must hold s.mu.
func (s *Server) backupBeforeSync(targets map[string]config.TargetConfig, skills, agents bool) []string {
	return ssync.BackupTargets(targets, skills, agents, ssync.BackupTargetsOptions{
		Dir: s.backupDir(), Retention: s.backupRetention(), ProjectMode: s.IsProjectMode(), ProjectRoot: s.projectRoot,
		BuiltinAgentTargets: s.builtinAgentTargets(), SkillsSource: s.skillsSource(), AgentsSource: s.agentsSource(),
	})
}

func (s *Server) computeContextCost(skills []ssync.DiscoveredSkill) map[string]any {
	type tokenPair struct{ always, onDemand int }
	groupMap := make(map[tokenPair][]string)

	type skillToken struct {
		name       string
		descTokens int
		bodyTokens int
	}

	var maxAlways, maxOnDemand int
	var worstAlwaysSkills, worstOnDemandSkills []skillToken
	var worstAlwaysFiltered []ssync.DiscoveredSkill
	var worstAlwaysTarget, worstOnDemandTarget string

	cfgMode := s.cfg.Mode
	if cfgMode == "" {
		cfgMode = "merge"
	}

	for name, target := range s.cfg.Targets {
		filtered, fErr := ssync.TargetSkills(name, target, cfgMode, s.cfg.EffectiveSkillsSource(), skills)
		if fErr != nil {
			filtered = skills
		}

		var at, ot int
		var perSkill []skillToken
		for _, sk := range filtered {
			at += sk.DescTokens
			ot += sk.BodyTokens
			perSkill = append(perSkill, skillToken{
				name:       sk.FlatName,
				descTokens: sk.DescTokens,
				bodyTokens: sk.BodyTokens,
			})
		}

		groupMap[tokenPair{at, ot}] = append(groupMap[tokenPair{at, ot}], name)

		if at > maxAlways {
			maxAlways = at
			worstAlwaysSkills = perSkill
			worstAlwaysFiltered = filtered
			worstAlwaysTarget = name
		} else if at > 0 && at == maxAlways && name < worstAlwaysTarget {
			worstAlwaysTarget = name
			worstAlwaysSkills = perSkill
			worstAlwaysFiltered = filtered
		}
		if ot > maxOnDemand {
			maxOnDemand = ot
			worstOnDemandSkills = perSkill
			worstOnDemandTarget = name
		} else if ot > 0 && ot == maxOnDemand && name < worstOnDemandTarget {
			worstOnDemandTarget = name
			worstOnDemandSkills = perSkill
		}
	}

	type group struct {
		Targets            []string `json:"targets"`
		AlwaysLoadedTokens int      `json:"always_loaded_tokens"`
		OnDemandTokens     int      `json:"on_demand_tokens"`
	}

	groups := make([]group, 0, len(groupMap))
	for pair, names := range groupMap {
		sort.Strings(names)
		groups = append(groups, group{
			Targets:            names,
			AlwaysLoadedTokens: pair.always,
			OnDemandTokens:     pair.onDemand,
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Targets[0] < groups[j].Targets[0] })

	budget := s.cfg.ContextBudget
	if s.IsProjectMode() && s.projectCfg != nil {
		budget = s.projectCfg.ContextBudget
	}

	result := map[string]any{"groups": groups}

	type offender struct {
		Name   string `json:"name"`
		Tokens int    `json:"tokens"`
	}
	type warning struct {
		Type         string     `json:"type"`
		Target       string     `json:"target"`
		Actual       int        `json:"actual"`
		Budget       int        `json:"budget"`
		TopOffenders []offender `json:"top_offenders"`
		// Unused sums up the target's skills not loaded lately, when the last
		// analyze counted them.
		Unused *usage.TargetUsage `json:"unused,omitempty"`
	}

	topN := func(perSkill []skillToken, n int, byDesc bool) []offender {
		type pair struct {
			name   string
			tokens int
		}
		pairs := make([]pair, 0, len(perSkill))
		for _, sk := range perSkill {
			t := sk.bodyTokens
			if byDesc {
				t = sk.descTokens
			}
			if t > 0 {
				pairs = append(pairs, pair{sk.name, t})
			}
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].tokens > pairs[j].tokens })
		if len(pairs) > n {
			pairs = pairs[:n]
		}
		out := make([]offender, len(pairs))
		for i, p := range pairs {
			out[i] = offender{Name: p.name, Tokens: p.tokens}
		}
		return out
	}

	var warns []warning
	if t := budget.AlwaysLoadedThreshold(); t > 0 && maxAlways > t {
		warns = append(warns, warning{
			Type: "always_loaded", Target: worstAlwaysTarget,
			Actual: maxAlways, Budget: t,
			TopOffenders: topN(worstAlwaysSkills, 3, true),
			Unused:       s.cachedUnused(worstAlwaysTarget, worstAlwaysFiltered, skills),
		})
	}
	if t := budget.OnDemandThreshold(); t > 0 && maxOnDemand > t {
		warns = append(warns, warning{
			Type: "on_demand", Target: worstOnDemandTarget,
			Actual: maxOnDemand, Budget: t,
			TopOffenders: topN(worstOnDemandSkills, 3, false),
		})
	}
	if len(warns) > 0 {
		result["warnings"] = warns
	}
	return result
}

// cachedUnused sums up a target's unused skills from the last analyze. Like the
// CLI's sync it reads no session log, and it is nil when there is nothing to say.
// Callers must hold s.mu.
func (s *Server) cachedUnused(name string, filtered, discovered []ssync.DiscoveredSkill) *usage.TargetUsage {
	target := s.cfg.Targets[name]
	used := usage.NewReader(true, s.cfg.Targets).Target(name, target, s.projectRoot)
	if used == nil {
		return nil
	}
	names := ssync.TargetEntryNames(name, target, discovered)
	for _, sk := range filtered {
		used.Skill(sk.SourcePath, ssync.TargetEntryName(names, sk), sk.DescTokens)
	}
	if summary := used.Summary(); summary.UnusedSkills > 0 {
		return summary
	}
	return nil
}

// contentChangedReason marks a copy whose content differs from what sync writes;
// the dashboard offers to show the difference.
const contentChangedReason = "content changed"

type diffItem struct {
	Skill  string `json:"skill"`
	Action string `json:"action"` // "link", "update", "skip", "prune", "local", "kept" (the skill stays at a legacy entry; force changes nothing)
	Reason string `json:"reason"` // human-readable description
	Kind   string `json:"kind,omitempty"`
	// Foreign marks a "local" item that is another tool's skill: listed, but not collected.
	Foreign bool `json:"foreign,omitempty"`
}

type diffTarget struct {
	Target       string     `json:"target"`
	Warnings     []string   `json:"warnings,omitempty"`
	Items        []diffItem `json:"items"`
	SkippedCount int        `json:"skippedCount,omitempty"`
	// NamingSkippedCount is how many of SkippedCount break naming rules.
	NamingSkippedCount int `json:"namingSkippedCount,omitempty"`
	// SharedNameSkippedCount is how many of SkippedCount lose both names to
	// other skills.
	SharedNameSkippedCount int `json:"sharedNameSkippedCount,omitempty"`
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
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
	// Snapshot config under RLock, then release before slow I/O.
	s.mu.RLock()
	source := s.cfg.EffectiveSkillsSource()
	agentsSource := s.agentsSource()
	globalMode := s.cfg.Mode
	ignorePatterns := ssync.EffectiveFileIgnorePatterns(s.cfg.Ignore)
	targets := s.cloneTargets()
	conflicts, _ := folderConflicts(targets, s.IsProjectMode(), globalMode, nil)
	s.mu.RUnlock()

	if globalMode == "" {
		globalMode = "merge"
	}

	filterTarget := r.URL.Query().Get("target")

	walk := s.skillsWalk()
	discovered, ignoreStats, err := ssync.DiscoverSourceSkillsWithStats(source, walk)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	diffs := make([]diffTarget, 0)
	for name, target := range targets {
		if filterTarget != "" && filterTarget != name {
			continue
		}
		dt := s.computeTargetDiff(name, target, discovered, globalMode, source, ignorePatterns)
		if walk.Follow.Incomplete() {
			dt.Items = withoutPrunes(dt.Items)
		}
		diffs = append(diffs, dt)
	}

	diffs = s.appendAgentDiffs(diffs, targets, agentsSource, filterTarget)

	resp := map[string]any{"diffs": diffs, "folder_conflicts": conflicts}
	if links := walk.Follow.Unavailable(); len(links) > 0 {
		resp["unavailable_source_links"] = links
	}
	maps.Copy(resp, ignorePayload(ignoreStats))
	maps.Copy(resp, agentIgnorePayload(agentsSource, nil))
	writeJSON(w, resp)
}
