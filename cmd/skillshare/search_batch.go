package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"
	"time"

	"github.com/pterm/pterm"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/search"
	"skillshare/internal/ui"
)

// searchInstallResult captures the outcome of a single skill install (no UI output).
type searchInstallResult struct {
	name     string
	source   string
	status   string // "installed", "skipped", "failed", "choose"
	detail   string
	warnings []string

	discovery *install.DiscoveryResult // what to choose from, for "choose"
}

// searchInstallProgress displays batch install progress using pterm.AreaPrinter.
// Follows the same pattern as syncProgress (sync_parallel.go) and diffProgress (diff.go).
type searchInstallProgress struct {
	names       []string
	states      []string // "queued", "installing", "done", "skipped", "error"
	details     []string
	statusTexts []string // per-skill status detail (e.g. "cloning 45%", "auditing...")
	total       int
	done        int
	area        *pterm.AreaPrinter
	mu          gosync.Mutex
	stopCh      chan struct{}
	frames      []string
	frame       int
	isTTY       bool
}

func newSearchInstallProgress(names []string) *searchInstallProgress {
	sp := &searchInstallProgress{
		names:       names,
		states:      make([]string, len(names)),
		details:     make([]string, len(names)),
		statusTexts: make([]string, len(names)),
		total:       len(names),
		frames:      []string{"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"},
		isTTY:       ui.IsTTY(),
	}
	for i := range sp.states {
		sp.states[i] = "queued"
	}
	if !sp.isTTY {
		return sp
	}
	area, _ := pterm.DefaultArea.WithRemoveWhenDone(true).Start()
	sp.area = area
	sp.stopCh = make(chan struct{})
	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-sp.stopCh:
				return
			case <-ticker.C:
				sp.mu.Lock()
				sp.frame = (sp.frame + 1) % len(sp.frames)
				sp.render()
				sp.mu.Unlock()
			}
		}
	}()
	sp.render()
	return sp
}

func (sp *searchInstallProgress) render() {
	if sp.area == nil {
		return
	}
	var lines []string
	for i, name := range sp.names {
		if sp.states[i] != "installing" {
			continue
		}
		spin := pterm.Cyan(sp.frames[sp.frame])
		status := sp.statusTexts[i]
		if status == "" {
			status = "installing..."
		}
		lines = append(lines, fmt.Sprintf("  %s %s  %s", spin, pterm.Cyan(name), ui.DimText(status)))
	}

	// When no skill is actively installing, show a summary line so the area isn't blank.
	if len(lines) == 0 && sp.done > 0 {
		var parts []string
		var installed, skipped int
		for _, s := range sp.states {
			switch s {
			case "done":
				installed++
			case "skipped":
				skipped++
			}
		}
		if installed > 0 {
			parts = append(parts, fmt.Sprintf("%d installed", installed))
		}
		if skipped > 0 {
			parts = append(parts, fmt.Sprintf("%d skipped", skipped))
		}
		if len(parts) > 0 {
			lines = append(lines, "  "+ui.DimText(strings.Join(parts, ", ")))
		}
	}

	if len(lines) > 0 {
		lines = append(lines, "")
	}
	lines = append(lines, "  "+sp.renderBar())
	sp.area.Update(strings.Join(lines, "\n"))
}

func (sp *searchInstallProgress) renderBar() string {
	return ui.RenderInlineBar(sp.done, sp.total)
}

func (sp *searchInstallProgress) startSkill(name string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	for i, n := range sp.names {
		if n == name {
			sp.states[i] = "installing"
			sp.statusTexts[i] = "cloning..."
			break
		}
	}
}

// updateStatus updates the status detail text for a skill (e.g. "cloning 45%").
func (sp *searchInstallProgress) updateStatus(name, text string) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	for i, n := range sp.names {
		if n == name {
			sp.statusTexts[i] = text
			break
		}
	}
}

// progressCallbackFor returns an install.ProgressCallback that parses git
// stderr lines into concise status text for the progress display.
func (sp *searchInstallProgress) progressCallbackFor(name string) install.ProgressCallback {
	if !sp.isTTY {
		return nil
	}
	return func(line string) {
		if text := parseGitProgressLine(line); text != "" {
			sp.updateStatus(name, text)
		}
	}
}

// parseGitProgressLine extracts a concise status from a git stderr line.
func parseGitProgressLine(line string) string {
	line = strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(line, "Cloning"):
		return "cloning..."
	case strings.Contains(line, "Receiving objects:"):
		if pct := extractPercent(line, "Receiving objects:"); pct != "" {
			return "cloning " + pct
		}
		return "cloning..."
	case strings.Contains(line, "Resolving deltas:"):
		if pct := extractPercent(line, "Resolving deltas:"); pct != "" {
			return "resolving " + pct
		}
		return "resolving..."
	case strings.Contains(line, "Downloading"):
		return "downloading..."
	}
	return ""
}

// extractPercent extracts "XX%" from a git progress line after the given prefix.
func extractPercent(line, prefix string) string {
	idx := strings.Index(line, prefix)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(line[idx+len(prefix):])
	if pctEnd := strings.Index(rest, "%"); pctEnd > 0 {
		return strings.TrimSpace(rest[:pctEnd]) + "%"
	}
	return ""
}

func (sp *searchInstallProgress) doneSkill(name string, r searchInstallResult) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	sp.done++
	for i, n := range sp.names {
		if n != name {
			continue
		}
		switch r.status {
		case "installed":
			sp.states[i] = "done"
			sp.details[i] = "installed"
		case "skipped":
			sp.states[i] = "skipped"
			sp.details[i] = r.detail
		case "failed":
			sp.states[i] = "error"
			sp.details[i] = r.detail
		case "choose":
			sp.states[i] = "choose"
		}
		break
	}
}

func (sp *searchInstallProgress) stop() {
	if sp.stopCh != nil {
		close(sp.stopCh)
	}
	if sp.area != nil {
		sp.area.Stop() //nolint:errcheck
	}
}

// sourceGroup holds search results that share the same git clone URL.
// The group is cloned once; each result is then installed from the local clone.
type sourceGroup struct {
	cloneURL string
	source   *install.Source       // parsed from the first result (used for clone)
	results  []search.SearchResult // all results sharing this clone URL
}

// repoSourceForGroupedClone converts a subdir source into a repo-root source.
// This keeps provider-specific details (GitLab/Bitbucket/Azure/GitHub) by
// parsing CloneURL directly, then ensures Subdir is cleared for whole-repo clone.
func repoSourceForGroupedClone(src *install.Source, opts install.ParseOptions) install.Source {
	repoSource := *src
	repoSource.Subdir = ""
	repoSource.Raw = repoSource.CloneURL

	// Re-parse CloneURL to get a canonical root-level name/type.
	if root, err := install.ParseSourceWithOptions(repoSource.CloneURL, opts); err == nil {
		repoSource.Type = root.Type
		repoSource.Raw = root.Raw
		repoSource.Name = root.Name
	}

	return repoSource
}

// groupByRepo partitions selected search results by CloneURL and ref.
// Results that share the same git repo and ref are grouped together for a single clone.
// Web URLs whose ref may contain "/" are settled with resolveRef first.
// Results that cannot be grouped (parse failure, local path, non-subdir singles)
// are returned in the singles slice to be installed individually.
func groupByRepo(selected []search.SearchResult, opts install.ParseOptions, resolveRef func(*install.Source) error) (groups []sourceGroup, singles []search.SearchResult) {
	buckets := make(map[string]*sourceGroup) // keyed by CloneURL and ref
	var order []string                       // preserve insertion order

	for _, sr := range selected {
		src, err := install.ParseSourceWithOptions(sr.Source, opts)
		if err == nil && src.HasAmbiguousWebRef() {
			err = resolveRef(src)
		}
		// matchDiscoveredSkill re-parses sr.Source, which only yields the right
		// subdir when the ref is a single path segment.
		if err != nil || !src.IsGit() || src.Subdir == "" ||
			src.HasAmbiguousWebRef() || strings.Contains(src.Branch, "/") ||
			sr.Skill != "" && sr.Skill != path.Base(src.Subdir) {
			// Cannot group: parse failure, local path, root-level repo skill,
			// unresolved ref, a ref containing "/", or one skill of a folder
			singles = append(singles, sr)
			continue
		}

		// Tab cannot appear in a URL or ref, so keys cannot collide.
		key := src.CloneURL + "\t" + src.Branch
		if g, ok := buckets[key]; ok {
			g.results = append(g.results, sr)
		} else {
			buckets[key] = &sourceGroup{
				cloneURL: src.CloneURL,
				source:   src,
				results:  []search.SearchResult{sr},
			}
			order = append(order, key)
		}
	}

	for _, key := range order {
		g := buckets[key]
		if len(g.results) == 1 {
			// Only one skill from this repo — no benefit from grouping
			singles = append(singles, g.results[0])
		} else {
			groups = append(groups, *g)
		}
	}
	return groups, singles
}

// matchDiscoveredSkill finds the skill a search result points at: the one at
// its path or, when the repository moved it, the only one with its name.
// Folders can hold different skills with the same name, so a name that several
// share matches none of them.
func matchDiscoveredSkill(discovery *install.DiscoveryResult, sr search.SearchResult, opts install.ParseOptions) (install.SkillInfo, bool) {
	src, err := install.ParseSourceWithOptions(sr.Source, opts)
	if err != nil {
		return install.SkillInfo{}, false
	}

	var named []install.SkillInfo
	for _, skill := range discovery.Skills {
		if skill.Path == src.Subdir {
			return skill, true
		}
		if filepath.Base(skill.Path) == sr.Name {
			named = append(named, skill)
		}
	}
	if len(named) == 1 {
		return named[0], true
	}
	return install.SkillInfo{}, false
}

// installSearchPick installs a search result. One that names a skill of its
// source installs only that skill, found by its name or its path there. One that
// names none while there are several returns a severalSkillsError.
func installSearchPick(source *install.Source, destPath, skill string, opts install.InstallOptions) (*install.InstallResult, error) {
	if skill == "" && !asksWhichSkills(source, skill) {
		return install.Install(source, destPath, opts)
	}
	discovery, err := discoverSource(source, opts.Commands, opts.OnProgress)
	if err != nil {
		return nil, err
	}
	if skill == "" && len(discovery.Skills) > 1 {
		return nil, &severalSkillsError{discovery}
	}
	defer install.CleanupDiscovery(discovery)
	if skill == "" {
		if _, err := os.Stat(destPath); err == nil {
			return nil, install.ErrSkipSameRepo // it has no other skill to add
		}
		if source.IsGit() || len(discovery.Skills) == 0 {
			// Its files stay as they are in the repository, links included.
			return install.Install(source, destPath, opts)
		}
		return install.InstallFromDiscovery(discovery, discovery.Skills[0], destPath, opts)
	}
	picked, err := namedSkill(discovery.Skills, skill, source.Raw)
	if err != nil && len(discovery.Skills) == 1 && discovery.Skills[0].Path == "." {
		picked, err = discovery.Skills[0], nil // the source is the skill's own folder
	}
	if err != nil {
		return nil, err
	}
	folder := source.Type == install.SourceTypeLocalPath || source.IsGit() && source.HasSubdir()
	if picked.Path == "." && len(discovery.Skills) > 1 && folder {
		// The skill is the whole folder; a pick would leave out the skills below it.
		// Not for a whole repository or ZIP: update keeps only SKILL.md of that one,
		// so installing more would lose files later.
		return install.Install(source, destPath, opts)
	}
	result, err := install.InstallFromDiscovery(discovery, picked, destPath, opts)
	if result != nil {
		result.Warnings = append(slices.Clone(discovery.Warnings), result.Warnings...)
	}
	return result, err
}

// namedSkill finds the one skill of source called name, or else the one at that
// path. It does not choose between several with the name.
func namedSkill(skills []install.SkillInfo, name, source string) (install.SkillInfo, error) {
	var named []install.SkillInfo
	var paths []string
	for _, s := range skills {
		if strings.EqualFold(s.Name, name) {
			named, paths = append(named, s), append(paths, s.Path)
		}
	}
	if len(named) == 1 {
		return named[0], nil
	}
	if s, ok := skillAtPath(skills, name); ok {
		return s, nil
	}
	if len(named) > 1 {
		return install.SkillInfo{}, fmt.Errorf("%d skills are called %s: %s\nInstall one by its path: skillshare install %s -s %s",
			len(named), name, strings.Join(paths, ", "), source, shellArg(examplePath(paths)))
	}
	return install.SkillInfo{}, fmt.Errorf("skill not found: %s\nAvailable: %s", name, skillNames(skills))
}

// collectSearchInstall uses the same policy snapshot as grouped installs.
func collectSearchInstall(result search.SearchResult, sourceDir string, opts install.InstallOptions, onProgress install.ProgressCallback) searchInstallResult {
	r := searchInstallResult{
		name:   result.Name,
		source: result.Source,
	}

	source, err := install.ParseSourceWithOptions(result.Source, opts.ParseOptions)
	if err != nil {
		r.status = "failed"
		r.detail = fmt.Sprintf("invalid source: %v", err)
		return r
	}

	destPath := filepath.Join(sourceDir, result.Name)

	// Check if already exists
	if occupied(result, source, sourceDir) {
		r.status = "skipped"
		r.detail = "already exists"
		return r
	}

	opts.OnProgress = onProgress
	installResult, err := installSearchPick(source, destPath, result.Skill, opts)
	var several *severalSkillsError
	if errors.As(err, &several) {
		r.status = "choose"
		r.discovery = several.discovery
		return r
	}
	if errors.Is(err, install.ErrSkipSameRepo) {
		r.status = "skipped"
		r.detail = "already exists"
		return r
	}
	if err != nil {
		r.status = "failed"
		r.detail = err.Error()
		return r
	}

	r.status = "installed"
	r.warnings = installResult.Warnings
	return r
}

// batchInstallFromSearchWithProgress installs multiple search results with progress display.
// When multiple skills come from the same git repo, it clones the repo once and installs
// each skill from the local clone, avoiding redundant network fetches.
func batchInstallFromSearchWithProgress(selected []search.SearchResult, mode runMode, cwd string) error {
	var cfg *config.Config
	if mode != modeProject {
		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
	} else {
		release, err := lockProjectChange(cwd, false, false)
		if err != nil {
			return err
		}
		defer release()
	}

	names := make([]string, len(selected))
	for i, r := range selected {
		names[i] = r.Name
	}

	batchStart := time.Now()
	progress := newSearchInstallProgress(names)

	// Build a result map for ordered output later. Two sources can hold a skill
	// of the same name.
	resultKey := func(sr search.SearchResult) string { return sr.Name + "\t" + sr.Source + "\t" + sr.Skill }
	resultMap := make(map[string]searchInstallResult, len(selected))

	// Resolve source directory for the current mode.
	sourceDir, installOpts, err := resolveBatchSource(mode, cfg, cwd)
	if err != nil {
		progress.stop()
		return err
	}

	modeStr := "global"
	cfgPath := config.ConfigPath()
	// Loaded before the installs, so the reconcile sees what they changed.
	var projectRT *projectRuntime
	if mode == modeProject {
		modeStr = "project"
		cfgPath = config.ProjectConfigPath(cwd)
		if projectRT, err = loadProjectRuntime(cwd); err != nil {
			progress.stop()
			return fmt.Errorf("load config: %w", err)
		}
	}

	// Group by repo: skills sharing the same CloneURL are cloned once.
	var refs install.RemoteRefs
	groups, singles := groupByRepo(selected, installOpts.ParseOptions, refs.Resolve)

	// Phase 1: grouped install — clone each repo once, install multiple skills.
	for _, group := range groups {
		// Build a whole-repo source (no Subdir) for cloning.
		repoSource := repoSourceForGroupedClone(group.source, installOpts.ParseOptions)

		// Use the first skill's name for clone progress display.
		cloneLabel := group.results[0].Name
		for _, sr := range group.results {
			progress.startSkill(sr.Name)
			progress.updateStatus(sr.Name, "cloning repo...")
		}

		onProgress := progress.progressCallbackFor(cloneLabel)
		discovery, cloneErr := install.DiscoverFromGitWithProgress(&repoSource, onProgress)

		if cloneErr != nil {
			// Clone failed — mark all skills in group as failed.
			for _, sr := range group.results {
				r := searchInstallResult{
					name:   sr.Name,
					source: sr.Source,
					status: "failed",
					detail: fmt.Sprintf("clone failed: %v", cloneErr),
				}
				resultMap[resultKey(sr)] = r
				logSkillInstallOp(cfgPath, sr, r, modeStr)
				progress.doneSkill(sr.Name, r)
			}
			continue
		}

		// Install each skill from the shared clone.
		// Skills that can't be matched fall back to Phase 2 individual install.
		var fallback []search.SearchResult
		for _, sr := range group.results {
			progress.updateStatus(sr.Name, "installing...")

			r := installFromDiscoveryResult(discovery, sr, sourceDir, installOpts)
			if r.status == "failed" && r.detail == "skill not found in repo" {
				// Can't match in whole-repo discovery — fall back to per-skill install.
				fallback = append(fallback, sr)
				continue
			}
			resultMap[resultKey(sr)] = r
			logSkillInstallOp(cfgPath, sr, r, modeStr)
			progress.doneSkill(sr.Name, r)
		}
		singles = append(singles, fallback...)

		install.CleanupDiscovery(discovery)
	}

	// Phase 2: singles — install individually (original per-skill flow).
	// Questions wait until the progress display is gone.
	var toChoose []searchInstallResult
	for _, sr := range singles {
		progress.startSkill(sr.Name)
		onProgress := progress.progressCallbackFor(sr.Name)

		r := collectSearchInstall(sr, sourceDir, installOpts, onProgress)
		if r.status == "choose" {
			toChoose = append(toChoose, r)
			progress.doneSkill(sr.Name, r)
			continue
		}
		resultMap[resultKey(sr)] = r
		logSkillInstallOp(cfgPath, sr, r, modeStr)
		progress.doneSkill(sr.Name, r)
	}

	progress.stop()

	// Build ordered results slice matching the original selection order.
	results := make([]searchInstallResult, 0, len(selected))
	for _, sr := range selected {
		if r, ok := resultMap[resultKey(sr)]; ok {
			results = append(results, r)
		}
	}

	// Phase 3: reconcile once after all installs.
	if mode == modeProject {
		if projectRT != nil {
			var named []string
			for _, r := range results {
				if r.status != "failed" {
					named = append(named, r.name)
				}
			}
			if err := reconcileProjectInstalledSkills(projectRT, named...); err != nil {
				ui.Warning("Failed to update the project config: %v", err)
			} else {
				noteHowSkillsAreShared(projectRT, named)
			}
		}
	} else {
		store, _ := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
		if store == nil {
			store = install.NewMetadataStore()
		}
		_ = config.ReconcileGlobalSkills(cfg, store)
	}

	if len(results) > 0 {
		renderBatchSearchInstallSummary(results, mode, time.Since(batchStart))
	}

	var errs []error
	for _, r := range toChoose {
		start := time.Now()
		summary := installLogSummary{Source: r.source, Mode: modeStr}
		installCfg := cfg
		if mode == modeProject {
			installCfg = configFromProjectRuntime(projectRT)
		}
		fmt.Println()
		err := installChosenSkills(r.discovery, installCfg, projectRT, installOpts, &summary)
		logInstallOp(cfgPath, r.source, start, err, summary)
		errs = append(errs, err)
		if errors.Is(err, install.ErrInterrupted) {
			break // do not ask about the next source
		}
	}

	// Return error if any failed
	var failed []string
	for _, r := range results {
		if r.status == "failed" {
			failed = append(failed, r.name)
		}
	}
	if len(failed) > 0 {
		errs = append(errs, fmt.Errorf("failed to install %d skill(s): %s", len(failed), strings.Join(failed, ", ")))
	}
	return errors.Join(errs...)
}

// resolveBatchSource returns the skill source directory and install options for the mode.
// For project mode, it requires an initialized project config.
func resolveBatchSource(mode runMode, cfg *config.Config, cwd string) (string, install.InstallOptions, error) {
	if mode == modeProject {
		if err := ensureProjectConfig(cwd); err != nil {
			return "", install.InstallOptions{}, fmt.Errorf("project config: %w", err)
		}
		runtime, err := loadProjectRuntime(cwd)
		if err != nil {
			return "", install.InstallOptions{}, fmt.Errorf("load config: %w", err)
		}
		return runtime.sourcePath, searchProjectInstallOptions(runtime), nil
	}
	return cfg.EffectiveSkillsSource(), searchInstallOptions(cfg), nil
}

// installFromDiscoveryResult installs a single skill from a pre-cloned discovery result.
func installFromDiscoveryResult(discovery *install.DiscoveryResult, sr search.SearchResult, sourceDir string, opts install.InstallOptions) searchInstallResult {
	r := searchInstallResult{
		name:   sr.Name,
		source: sr.Source,
	}

	destPath := filepath.Join(sourceDir, sr.Name)

	// Check if already exists
	if _, err := os.Stat(destPath); err == nil {
		r.status = "skipped"
		r.detail = "already exists"
		return r
	}

	skill, found := matchDiscoveredSkill(discovery, sr, opts.ParseOptions)
	if !found {
		r.status = "failed"
		r.detail = "skill not found in repo"
		return r
	}

	installResult, err := install.InstallFromDiscovery(discovery, skill, destPath, opts)
	if err != nil {
		r.status = "failed"
		r.detail = err.Error()
		return r
	}

	r.status = "installed"
	r.warnings = installResult.Warnings
	return r
}

// logSkillInstallOp logs a per-skill oplog entry for a batch install result.
func logSkillInstallOp(cfgPath string, sr search.SearchResult, r searchInstallResult, modeStr string) {
	start := time.Now() // timestamp for the log entry
	var opErr error
	if r.status == "failed" {
		opErr = fmt.Errorf("%s", r.detail)
	}
	logSummary := installLogSummary{
		Source: sr.Source,
		Mode:   modeStr,
	}
	if r.status == "installed" {
		logSummary.SkillCount = 1
		logSummary.InstalledSkills = []string{r.name}
	} else if r.status == "failed" {
		logSummary.FailedSkills = []string{r.name}
	} else if r.status == "skipped" {
		logSummary.SkippedSkills = []string{r.name}
	}
	logInstallOp(cfgPath, sr.Source, start, opErr, logSummary)
}

// classifyFailureDetail parses a batch install error detail and returns:
//   - icon: the status icon (✗ or !)
//   - color: ANSI color for the icon (red=security, yellow=ambiguous, gray=other)
//   - summary: a one-line summary of the failure
//   - subLines: optional indented sub-lines (truncated for readability)
func classifyFailureDetail(detail string) (icon, color, summary string, subLines []string) {
	const maxSubLines = 3

	switch {
	case strings.Contains(detail, "security audit failed"):
		// Security block: show first line summary + hint
		lines := strings.Split(detail, "\n")
		summary = lines[0]
		// Collect finding lines (indented with severity prefix)
		for _, line := range lines[1:] {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			// Stop at the "Use --force..." hint line
			if strings.HasPrefix(trimmed, "Use --force") || strings.HasPrefix(trimmed, "Automatic cleanup") {
				break
			}
			subLines = append(subLines, trimmed)
		}
		if len(subLines) > maxSubLines {
			extra := len(subLines) - maxSubLines
			subLines = subLines[:maxSubLines]
			subLines = append(subLines, fmt.Sprintf("(+%d more — run 'skillshare audit' for details)", extra))
		} else {
			subLines = append(subLines, "Use --force to override or --skip-audit to bypass scanning: blocked by security audit")
		}
		return "✗", ui.Red, summary, subLines

	case strings.Contains(detail, "ambiguous"):
		// Ambiguous match: show first N paths + count
		lines := strings.Split(detail, "\n")
		summary = lines[0]
		for _, line := range lines[1:] {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				subLines = append(subLines, trimmed)
			}
		}
		if len(subLines) > maxSubLines {
			extra := len(subLines) - maxSubLines
			subLines = subLines[:maxSubLines]
			subLines = append(subLines, fmt.Sprintf("(+%d more)", extra))
		}
		return "!", ui.Yellow, summary, subLines

	default:
		// Simple errors: "does not exist", "clone failed", etc.
		return "✗", ui.Red, detail, nil
	}
}

// renderBatchSearchInstallSummary renders the final summary after batch install.
func renderBatchSearchInstallSummary(results []searchInstallResult, mode runMode, elapsed time.Duration) {
	var installed, skipped, failed int
	var totalWarnings int
	for _, r := range results {
		switch r.status {
		case "installed":
			installed++
		case "skipped":
			skipped++
		case "failed":
			failed++
		}
		totalWarnings += len(r.warnings)
	}

	// Compact output: only list failed skills with details.
	if failed > 0 {
		var names []string
		for _, r := range results {
			if r.status == "failed" {
				names = append(names, r.name)
			}
		}
		width := ui.RowWidth(names...)
		for _, r := range results {
			if r.status != "failed" {
				continue
			}
			icon, _, summary, subLines := classifyFailureDetail(r.detail)
			mark := ui.MarkFail
			if icon == "!" {
				mark = ui.MarkWarn
			}
			ui.Row(mark, r.name, ui.DimText(summary), width)
			for _, line := range subLines {
				ui.Note(line)
			}
		}
		fmt.Println()
	}

	mark := ui.MarkOK
	if failed > 0 {
		mark = ui.MarkFail
	}
	ui.Done(mark, buildInstallSummary(installed, failed, skipped, "skill"), elapsed)

	// Warnings summary (only show count, no per-skill details)
	if totalWarnings > 0 {
		ui.Note(fmt.Sprintf("%s during install", plural(totalWarnings, "audit warning")))
	}

	var next []string
	if installed > 0 {
		sync := "skillshare sync"
		if mode == modeProject {
			sync += " -p"
		}
		next = append(next, sync, "link them into your targets")
	}
	if totalWarnings > 0 {
		next = append(next, "skillshare audit", "see the warnings")
	}
	ui.Next(next...)
}
