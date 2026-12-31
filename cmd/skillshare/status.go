package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	gosync "sync"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/skillignore"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	versioncheck "skillshare/internal/version"
)

// statusJSONOutput is the JSON representation for status --json output.
type statusJSONOutput struct {
	Source       statusJSONSource `json:"source"`
	SkillCount   int              `json:"skill_count"`
	VariantCount int              `json:"variant_count"`
	// DuplicateCount is how many skills are installed more than once from the same repo path.
	DuplicateCount int                `json:"duplicate_count"`
	TrackedRepos   []statusJSONRepo   `json:"tracked_repos"`
	Targets        []statusJSONTarget `json:"targets"`
	Agents         *statusJSONAgents  `json:"agents,omitempty"`
	Audit          statusJSONAudit    `json:"audit"`
	Version        string             `json:"version"`
}

type statusJSONSource struct {
	Path        string                  `json:"path"`
	Exists      bool                    `json:"exists"`
	Skillignore *statusJSONSourceIgnore `json:"skillignore"`
}

type statusJSONSourceIgnore struct {
	Active        bool     `json:"active"`
	Files         []string `json:"files,omitempty"`
	Patterns      []string `json:"patterns,omitempty"`
	IgnoredCount  int      `json:"ignored_count"`
	IgnoredSkills []string `json:"ignored_skills,omitempty"`
}

type statusJSONRepo struct {
	Name         string `json:"name"`
	SkillCount   int    `json:"skill_count"`
	VariantCount int    `json:"variant_count"`
	Dirty        bool   `json:"dirty"`
	Status       string `json:"status,omitempty"`
	Message      string `json:"message,omitempty"`
}

type statusJSONTarget struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	Mode        string   `json:"mode"`
	Status      string   `json:"status"`
	SyncedCount int      `json:"synced_count"`
	Include     []string `json:"include"`
	Exclude     []string `json:"exclude"`
	// SkillsEnabled is false for a target with skills switched off.
	SkillsEnabled bool `json:"skills_enabled"`
	// FilterWarnings are the include/exclude problems sync reports for the
	// target: an include that matches no skill, or an exclude that removes
	// every skill the include selects.
	FilterWarnings []string `json:"filter_warnings,omitempty"`
	// Warning describes target configuration errors or routing limitations.
	Warning string `json:"warning,omitempty"`
}

type statusJSONAudit struct {
	Profile   string   `json:"profile"`
	Threshold string   `json:"threshold"`
	Dedupe    string   `json:"dedupe"`
	Analyzers []string `json:"analyzers"`
}

func cmdStatus(args []string) error {
	if wantsHelp(args) {
		printStatusHelp()
		return nil
	}

	mode, rest, err := parseModeArgs(args)
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot determine working directory: %w", err)
	}

	defer useHintScope(mode)()
	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	jsonOutput := hasFlag(rest, "--json")

	if mode == modeProject {
		// Reject unexpected positional arguments in project mode
		for _, arg := range rest {
			if arg != "--json" {
				return fmt.Errorf("unexpected arguments: %v", rest)
			}
		}
		if jsonOutput {
			return cmdStatusProjectJSON(cwd)
		}
		return cmdStatusProject(cwd)
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	walk := cfg.SkillsWalk()
	if !jsonOutput {
		sp := ui.StartSpinner("Discovering skills...")
		discovered, stats, discoverErr := sync.DiscoverSourceSkillsWithStats(cfg.EffectiveSkillsSource(), walk)
		if discoverErr != nil {
			discovered = nil
		}
		trackedRepos := extractTrackedRepos(cfg.EffectiveSkillsSource(), walk)
		sp.Stop()
		printSkippedSourceLinkWarnings(walk, false)

		counts := sync.CountSkills(discovered)
		printSourceStatus(cfg.EffectiveSkillsSource(), cfg.EffectiveAgentsSource(), utils.FoldHomePath, counts.Skills, countSourceAgents(cfg.EffectiveAgentsSource()), stats, counts.Variants,
			findDuplicates(cfg.EffectiveSkillsSource(), discovered))
		printTrackedReposStatus(cfg.EffectiveSkillsSource(), discovered, trackedRepos)
		if err := printTargetsStatus(cfg, discovered, discoverErr == nil && !walk.Follow.Incomplete()); err != nil {
			return err
		}

		if extras := cfg.EffectiveExtras(); len(extras) > 0 {
			printExtrasStatus(extras, func(extra config.ExtraConfig) string {
				return config.ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
			})
		}

		printAuditStatus(cfg.Audit)
		checkSkillVersion(cfg)
		return nil
	}

	// JSON mode
	output := statusJSONOutput{
		Version: version,
	}

	discovered, stats, discoverErr := sync.DiscoverSourceSkillsWithStats(cfg.EffectiveSkillsSource(), walk)
	sourceComplete := discoverErr == nil && !walk.Follow.Incomplete()
	trackedRepos := extractTrackedRepos(cfg.EffectiveSkillsSource(), walk)

	printSkippedSourceLinkWarnings(walk, true)
	output.Source = statusJSONSource{
		Path:        cfg.EffectiveSkillsSource(),
		Exists:      dirExists(cfg.EffectiveSkillsSource()),
		Skillignore: buildSkillignoreJSON(stats),
	}
	counts := sync.CountSkills(discovered)
	output.SkillCount, output.VariantCount = counts.Skills, counts.Variants
	output.DuplicateCount = len(findDuplicates(cfg.EffectiveSkillsSource(), discovered))
	output.TrackedRepos = buildTrackedRepoJSON(cfg.EffectiveSkillsSource(), false, trackedRepos, discovered, walk)
	warningSkills := variantWarningSkills(cfg.EffectiveSkillsSource(), cfg.Targets, cfg.Mode, walk, discovered)

	for name, target := range cfg.Targets {
		sc := target.SkillsConfig()
		tMode := getTargetMode(sc.Mode, cfg.Mode)
		res := getTargetStatusDetail(target, cfg.EffectiveSkillsSource(), tMode, sync.EffectiveFileIgnorePatterns(cfg.Ignore))
		output.Targets = append(output.Targets, statusJSONTarget{
			Name:        name,
			Path:        sc.Path,
			Mode:        tMode,
			Status:      res.statusStr,
			SyncedCount: res.syncedCount,
			Include:     sc.Include,
			Exclude:     sc.Exclude,

			SkillsEnabled:  sc.IsEnabled(),
			Warning:        skillTargetWarning(target, tMode, warningSkills),
			FilterWarnings: skillFilterWarnings(sc, tMode, discovered, sourceComplete),
		})
	}

	policy := audit.ResolvePolicy(audit.PolicyInputs{
		ConfigProfile:   cfg.Audit.Profile,
		ConfigThreshold: cfg.Audit.BlockThreshold,
		ConfigDedupe:    cfg.Audit.DedupeMode,
		ConfigAnalyzers: cfg.Audit.EnabledAnalyzers,
	})
	output.Audit = statusJSONAudit{
		Profile:   string(policy.Profile),
		Threshold: policy.Threshold,
		Dedupe:    string(policy.DedupeMode),
		Analyzers: policy.EffectiveAnalyzers(),
	}

	output.Agents = buildAgentStatusJSON(cfg)

	return writeJSON(&output)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// countSourceAgents counts the agents discovery finds in agentsSource, as
// status --json does, or returns -1 when the folder cannot be read.
func countSourceAgents(agentsSource string) int {
	if _, err := os.ReadDir(agentsSource); err != nil {
		return -1
	}
	agents, err := resource.AgentKind{}.Discover(agentsSource)
	if err != nil {
		return -1
	}
	return len(agents)
}

func buildSkillignoreJSON(stats *skillignore.IgnoreStats) *statusJSONSourceIgnore {
	if stats == nil || !stats.Active() {
		return &statusJSONSourceIgnore{Active: false}
	}

	var files []string
	if stats.RootFile != "" {
		files = append(files, stats.RootFile)
	}
	if stats.RootLocalFile != "" {
		files = append(files, stats.RootLocalFile)
	}
	files = append(files, stats.RepoFiles...)
	files = append(files, stats.RepoLocalFiles...)

	return &statusJSONSourceIgnore{
		Active:        true,
		Files:         files,
		Patterns:      stats.Patterns,
		IgnoredCount:  stats.IgnoredCount(),
		IgnoredSkills: stats.IgnoredSkills,
	}
}

// extractTrackedRepos walks sourcePath for `_`-prefixed directories that are
// git repositories. Using a directory walk (instead of deriving from discovered
// skills) ensures repos with zero discoverable skills — e.g. those whose only
// SKILL.md sits at the repo root — still appear in status output.
func extractTrackedRepos(sourcePath string, walk sourcewalk.Options) []string {
	repos, err := install.GetTrackedRepos(sourcePath, walk)
	if err != nil {
		return nil
	}
	sort.Strings(repos)
	return repos
}

// buildTrackedRepoJSON builds statusJSONRepo entries with parallel git.IsDirty checks.
func buildTrackedRepoJSON(sourcePath string, isProject bool, trackedRepos []string, discovered []sync.DiscoveredSkill, walks ...sourcewalk.Options) []statusJSONRepo {
	results := make([]statusJSONRepo, len(trackedRepos))

	missingRepos, _ := install.GetMissingTrackedRepos(sourcePath, walks...)

	// Count skills per repo (single pass). RepoRelPath covers skills at the
	// repo root and nested ones, and repos placed with --into (org/_repo).
	_, repoCounts := sync.CountSkillsByRepo(discovered)

	// Parallel git.IsDirty checks
	var wg gosync.WaitGroup
	for i, repoName := range trackedRepos {
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			repoPath := filepath.Join(sourcePath, name)
			dirty, err := git.IsDirty(repoPath)
			results[idx] = statusJSONRepo{
				Name:         name,
				SkillCount:   repoCounts[name].Skills,
				VariantCount: repoCounts[name].Variants,
				Dirty:        dirty,
			}
			if err != nil {
				results[idx].Status = "unknown"
				results[idx].Message = (&gitStatusError{err: err}).Error()
			}
		}(i, repoName)
	}
	wg.Wait()

	for _, repo := range missingRepos {
		results = append(results, statusJSONRepo{
			Name:    repo.Name,
			Status:  "missing",
			Message: missingTrackedRepoMessage(sourcePath, repo.Name, isProject),
		})
	}
	return results
}

// targetStatusResult bundles status detail with synced count to avoid
// duplicate CheckStatusMerge/Copy calls.
type targetStatusResult struct {
	statusStr   string
	syncedCount int // -1 for symlink mode (no drift check)
	localCount  int
}

// countInPlace takes how many of the expected skills are in place and returns
// how many are missing. With none missing, syncedCount stays the number of
// entries on disk, which doctor and --json show too.
func (r *targetStatusResult) countInPlace(synced, expected int) int {
	if synced < expected {
		r.syncedCount = synced
		return expected - synced
	}
	r.syncedCount = max(r.syncedCount, synced)
	return 0
}

// printTargetsStatus prints each target. With sourceComplete, discovered is
// the whole source, and include/exclude filters that select nothing are reported.
func printTargetsStatus(cfg *config.Config, discovered []sync.DiscoveredSkill, sourceComplete bool) error {
	warningSkills := variantWarningSkills(cfg.EffectiveSkillsSource(), cfg.Targets, cfg.Mode, cfg.SkillsWalk(), discovered)
	builtinAgents := config.DefaultAgentTargets()
	agentsSource := cfg.EffectiveAgentsSource()
	agentsExist := dirExists(agentsSource)
	var agents []resource.DiscoveredResource
	agentsRead := false
	if agentsExist {
		var err error
		agents, err = resource.AgentKind{}.Discover(agentsSource)
		agentsRead = err == nil
	}

	var rows []statusTarget
	var warnings []string
	notSynced := 0
	for _, name := range slices.Sorted(maps.Keys(cfg.Targets)) {
		target := cfg.Targets[name]
		sc := target.SkillsConfig()
		mode := getTargetMode(sc.Mode, cfg.Mode)
		res := getTargetStatusDetail(target, cfg.EffectiveSkillsSource(), mode, sync.EffectiveFileIgnorePatterns(cfg.Ignore))
		if warning := skillTargetWarning(target, mode, warningSkills); warning != "" {
			warnings = append(warnings, name+": "+warning)
		}

		// A target with skills off expects nothing, so it has no drift.
		expected := 0
		if sc.IsEnabled() && (mode == "merge" || mode == "copy") {
			resolution, err := sync.ResolveTargetSkillsForTarget(name, sc, discovered)
			if err != nil {
				return fmt.Errorf("target %s has invalid include/exclude config: %w", name, err)
			}
			expected = len(resolution.Skills)
			synced := resolution.SyncedSkillCount(mode, sc.Path, sync.EffectiveFileIgnorePatterns(cfg.Ignore))
			notSynced = max(notSynced, res.countInPlace(synced, expected))
		} else if sc.IsEnabled() && (len(sc.Include) > 0 || len(sc.Exclude) > 0) {
			warnings = append(warnings, name+": include/exclude ignored in symlink mode")
		}
		for _, w := range skillFilterWarnings(sc, mode, discovered, sourceComplete) {
			warnings = append(warnings, name+": "+w)
		}

		row := statusTarget{name: name, path: utils.FoldHomePath(sc.Path), skills: skillsCell(res, sc.Path, mode, expected)}
		if sc.IsEnabled() {
			row.mode = mode
		}
		if agentsExist {
			if agentPath := resolveAgentTargetPath(target, builtinAgents, name); agentPath != "" {
				ac := target.AgentsConfig()
				expected, err := expectedAgentsForTarget(ac, name, agents)
				if err != nil {
					return err
				}
				preserved := 0
				linked := countLinkedAgents(ac, agentPath, agentsSource, globalExtensionsDir(), expected, &preserved)
				row.agents = agentsCell(linked, len(expected), preserved)
				for _, w := range agentFilterWarnings(ac, agents, agentsRead) {
					warnings = append(warnings, name+": agents "+w)
				}
				if reason := agentExtensionError(ac, globalExtensionsDir()); reason != "" {
					warnings = append(warnings, name+": agents extension unavailable: "+reason)
				}
			}
		}
		rows = append(rows, row)
	}
	printStatusTargets(rows, agentsExist, warnings, notSynced)
	return nil
}

// skillFilterWarnings returns a merge or copy target's include/exclude
// warnings, as sync reports them. Without sourceComplete it reports none: a
// failed or partial discovery would make every include look unmatched.
// A filter sync rejects as invalid config is reported in any case.
func skillFilterWarnings(sc config.ResourceTargetConfig, mode string, skills []sync.DiscoveredSkill, sourceComplete bool) []string {
	if err := config.FilterExcludesAllError(sc.Include, sc.Exclude); err != nil && sc.IsEnabled() {
		return []string{filterConfigWarning("skills", err)}
	}
	if !sourceComplete || !sc.IsEnabled() || (mode != "merge" && mode != "copy") {
		return nil
	}
	return sync.SkillFilterWarnings(skills, sc.Include, sc.Exclude)
}

// agentFilterWarnings returns an agent target's include/exclude warnings, as
// sync agents reports them. It reports none in symlink mode, which ignores
// filters, or when the agents could not be read.
func agentFilterWarnings(ac config.ResourceTargetConfig, agents []resource.DiscoveredResource, agentsRead bool) []string {
	if err := config.FilterExcludesAllError(ac.Include, ac.Exclude); err != nil {
		return []string{filterConfigWarning("agents", err)}
	}
	if !agentsRead || ac.Mode == "symlink" {
		return nil
	}
	return sync.AgentFilterWarnings(resource.ActiveAgents(agents), ac.Include, ac.Exclude)
}

// filterConfigWarning is the status line for a filter sync rejects.
func filterConfigWarning(scope string, err error) string {
	return "invalid config, sync skips this target: " + scope + ": " + err.Error()
}

// namingWarning is the naming and mode error of a target that syncs skills, as text.
func namingWarning(target config.TargetConfig, mode string) string {
	if err := target.NamingModeConfigError(mode); err != nil {
		return err.Error()
	}
	return ""
}

func getTargetMode(targetMode, globalMode string) string {
	if targetMode != "" {
		return targetMode
	}
	if globalMode != "" {
		return globalMode
	}
	return "merge"
}

func getTargetStatusDetail(target config.TargetConfig, source, mode string, ignorePatterns []string) targetStatusResult {
	if !target.SkillsConfig().IsEnabled() {
		return targetStatusResult{statusStr: "skills off"}
	}
	switch mode {
	case "merge":
		return getMergeStatusDetail(target, source, mode, ignorePatterns)
	case "copy":
		return getCopyStatusDetail(target, source, mode)
	default:
		return getSymlinkStatusDetail(target, source, mode)
	}
}

func getMergeStatusDetail(target config.TargetConfig, source, mode string, ignorePatterns []string) targetStatusResult {
	status, linkedCount, localCount := sync.CheckStatusMerge(target.SkillsConfig().Path, source, ignorePatterns...)

	switch status {
	case sync.StatusMerged, sync.StatusLinked:
		return targetStatusResult{status.String(), linkedCount, localCount}
	default:
		return targetStatusResult{status.String(), 0, localCount}
	}
}

func getCopyStatusDetail(target config.TargetConfig, source, mode string) targetStatusResult {
	status, managedCount, localCount := sync.CheckStatusCopy(target.SkillsConfig().Path, source)

	switch status {
	case sync.StatusCopied, sync.StatusLinked:
		return targetStatusResult{status.String(), managedCount, localCount}
	default:
		return targetStatusResult{status.String(), 0, localCount}
	}
}

func getSymlinkStatusDetail(target config.TargetConfig, source, mode string) targetStatusResult {
	return targetStatusResult{sync.CheckStatus(target.SkillsConfig().Path, source).String(), -1, 0}
}

// checkSkillVersion prints the CLI and built-in skill versions, and how to
// update the skill when it is missing or behind.
func checkSkillVersion(cfg *config.Config) {
	localSkill, _ := versioncheck.FindLocalSkill(cfg.EffectiveSkillsSource(), cfg.SkillsWalk())
	localVersion := localSkill.Version
	cli := "CLI " + version

	if localVersion == "" {
		fmt.Println(statusLine("Version", cli+theme.Dim().Render(" · ")+"skill not installed"))
		ui.Warning("Install the skillshare skill %s %s", theme.Dim().Render("— run"), theme.Accent().Render("skillshare upgrade --skill"))
		return
	}

	skill := cli + theme.Dim().Render(" · ") + "skill " + localVersion
	if localSkill.Disabled {
		fmt.Println(statusLine("Version", skill+" "+theme.Dim().Render("(disabled)")))
		ui.Warning("The skillshare skill is disabled %s %s", theme.Dim().Render("— run"), theme.Accent().Render("skillshare enable skillshare -g && skillshare sync -g"))
		return
	}
	if !config.AutoUpdateCheckEnabled() {
		fmt.Println(statusLine("Version", skill))
		return
	}
	remoteVersion := versioncheck.CachedRemoteSkillVersion()
	if !config.AutoUpdateCheckEnabled() {
		fmt.Println(statusLine("Version", skill))
		return
	}
	switch {
	case remoteVersion == "":
		// Offline: show the local version only.
		fmt.Println(statusLine("Version", skill))
	case versioncheck.SkillOutdated(localVersion, remoteVersion):
		fmt.Println(statusLine("Version", skill))
		ui.Warning("Skill %s is available %s %s", remoteVersion, theme.Dim().Render("— run"), theme.Accent().Render("skillshare upgrade --skill && skillshare sync"+hintFlag))
	default:
		fmt.Println(statusLine("Version", skill+" "+theme.Dim().Render("(up to date)")))
	}
}

func printStatusHelp() {
	printHelp("skillshare status [options]", "Show status of source, skills, agents, and all targets.",
		helpGroup{title: "Options", rows: []helpRow{
			{"--json", "Output results as JSON"},
			{"-p, --project", "Use project-level config"},
			{"-g, --global", "Use global config"},
		}},
		helpExamples(
			helpRow{"skillshare status", "Show current state (skills + agents)"},
			helpRow{"skillshare status --json", "Output as JSON"},
			helpRow{"skillshare status -p", "Show project status"},
		),
	)
}
