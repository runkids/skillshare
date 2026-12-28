package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

func targetRemoveDryRunCommand(isProject bool) string {
	modeFlag := "--global"
	if isProject {
		modeFlag = "--project"
	}
	return fmt.Sprintf("skillshare target remove <name> %s --dry-run", modeFlag)
}

func sharedTargetPathsSuggestion(path string, targets []string, isProject bool) string {
	return fmt.Sprintf("Choose one authoritative target for %s; preview removing duplicate targets with `%s` (currently: %s).",
		path, targetRemoveDryRunCommand(isProject), strings.Join(targets, ", "))
}

// folderConflictSuggestion says which targets to stop syncing skills for when
// targets share a folder with different settings.
func folderConflictSuggestion(c config.SkillsFolderConflict, cfg *config.Config, isProject bool) string {
	cmds := make([]string, 0, len(c.Stop))
	for _, name := range c.Stop {
		cmds = append(cmds, "`"+skillsOffCommand(name, isProject, cfg.Targets, cfg.Projects)+"`")
	}
	if c.KeepWritesNoSkills {
		return fmt.Sprintf("%s prunes skills from %s on every sync; stop the rest with %s.", c.Keep, c.Path, strings.Join(cmds, ", "))
	}
	return fmt.Sprintf("Keep %s syncing skills to %s and stop the rest with %s.", c.Keep, c.Path, strings.Join(cmds, ", "))
}

func crossTargetDiscoverySuggestion(scanner string, writers []string, isProject bool, cfg *config.Config) string {
	// Point at the scanner first: removing it only affects that runtime, while
	// removing a writer also hides skills from every other tool reading its path.
	remove := fmt.Sprintf("removing the %s target (preview with `%s`)", scanner, targetRemoveDryRunCommand(isProject))
	if cfg.Targets[scanner].ProjectRoot() != "" {
		// A project's target is not removed on its own.
		remove = fmt.Sprintf("dropping %s from its project (`%s`)", scanner, skillsOffCommand(scanner, isProject, cfg.Targets, cfg.Projects))
	}
	return fmt.Sprintf("Choose one authoritative route for %s-visible skills; %s already reads the path written by %s, so start by %s. Removing %s instead also affects other tools that read the same path.",
		scanner, scanner, strings.Join(writers, ", "), remove, strings.Join(writers, ", "))
}

// leakedSkillsSuggestion says to sync the skills to scanner too, or to turn
// its skill sync off (offCmd) when that loses none, and to set skipVar, when
// one is given, where scanner runs.
func leakedSkillsSuggestion(scanner string, writers []string, offCmd, skipVar string) string {
	s := fmt.Sprintf("These skills are not in %s's folder, but %s also reads other targets' folders. Sync them to %s too", scanner, scanner, scanner)
	if offCmd != "" {
		s = fmt.Sprintf("Turn off skill sync for %s (`%s`) so it uses %s's skills", scanner, offCmd, strings.Join(writers, ", "))
	}
	if skipVar != "" {
		s += ", or where " + scanner + " runs, set " + skipVar + "=1"
	}
	return s + "."
}

// scanSkipVar names the most specific environment variable that makes the
// runtime skip every one of paths, or "" when none does. paths are resolved
// folders; projectRoot is "" in global mode. A target of several tools gets no
// variable: it would stop only one of them.
func scanSkipVar(scanner string, tc config.TargetConfig, paths []string, projectRoot string) string {
	tools := config.ScanTools(scanner, tc)
	if len(tools) != 1 {
		return ""
	}
	root := config.TargetScanRoot(tc, projectRoot)
	disabledBy := make(map[string][]string)
	for p, vars := range config.AlsoScansDisabledBy(tools[0], root != "") {
		disabledBy[config.ScanPathIn(p, root)] = vars
	}
	for _, v := range disabledBy[paths[0]] {
		if !slices.ContainsFunc(paths[1:], func(p string) bool { return !slices.Contains(disabledBy[p], v) }) {
			return v
		}
	}
	return ""
}

// checkSharedTargetPaths warns when two or more enabled targets resolve to the
// same filesystem path after tilde expansion.
//
// Catches the "shared root" class of duplicate-skill problems (issue #135):
// e.g., enabling both `universal` and `warp` writes the same skill twice to
// ~/.agents/skills, and any runtime that scans that directory sees duplicates.
// Pure metadata check — no runtime probing required.
func checkSharedTargetPaths(cfg *config.Config, result *doctorResult, isProject bool) {
	pathTargets := make(map[string][]string)
	for name, target := range cfg.Targets {
		raw := target.SkillsConfig().Path
		// A target with skills off neither writes nor counts as a scanner.
		if raw == "" || !target.SkillsConfig().IsEnabled() {
			continue
		}
		resolved := filepath.Clean(config.ExpandPath(raw))
		pathTargets[resolved] = append(pathTargets[resolved], name)
	}

	type collision struct {
		path    string
		targets []string
	}
	var collisions []collision
	// A conflict can also join folders with different paths, through a link.
	conflicts := make(map[string]config.SkillsFolderConflict) // by target name
	for _, c := range config.SkillsFolderConflicts(cfg.Targets, cfg.Mode, cfg.EffectiveSkillsSource()) {
		collisions = append(collisions, collision{path: c.Path, targets: c.Targets})
		for _, name := range c.Targets {
			conflicts[name] = c
		}
	}
	for p, names := range pathTargets {
		if _, ok := conflicts[names[0]]; ok || len(names) < 2 {
			continue
		}
		sort.Strings(names)
		collisions = append(collisions, collision{path: p, targets: names})
	}

	if len(collisions) == 0 {
		result.addCheck("shared_target_paths", checkPass, "No shared target paths", nil)
		return
	}

	sort.Slice(collisions, func(i, j int) bool {
		return collisions[i].path < collisions[j].path
	})

	details := make([]string, 0, len(collisions))
	suggestions := make([]string, 0, len(collisions))
	duplicates := 0
	for _, c := range collisions {
		// A project target that syncs no skills only prunes the folder.
		var none []string
		for _, name := range c.targets {
			if !cfg.Targets[name].WritesSkills() {
				none = append(none, name)
			}
		}
		if len(c.targets)-len(none) >= 2 {
			duplicates++
		}
		detail := fmt.Sprintf("%s ← %s", c.path, strings.Join(c.targets, ", "))
		suggestion := sharedTargetPathsSuggestion(c.path, c.targets, isProject)
		if conflict, ok := conflicts[c.targets[0]]; ok {
			if len(none) > 0 {
				verb := "syncs"
				if len(none) > 1 {
					verb = "sync"
				}
				detail += fmt.Sprintf(" (%s %s no skills, so each sync prunes what the others link there)", joinAnd(none), verb)
			} else {
				detail += " (different settings, so they undo each other on every sync)"
			}
			suggestion = folderConflictSuggestion(conflict, cfg, isProject)
		}
		ui.Warning("Shared path %s", detail)
		details = append(details, detail)
		ui.Note("suggestion: " + suggestion)
		suggestions = append(suggestions, suggestion)
		result.addWarning()
	}

	msg := fmt.Sprintf("%d shared target path(s) — enabled targets writing to the same directory may produce duplicate skills in runtime pickers", len(collisions))
	if duplicates == 0 {
		msg = fmt.Sprintf("%d shared target path(s) — targets syncing the same directory undo each other's sync", len(collisions))
	}
	result.addCheckWithSuggestions("shared_target_paths", checkWarning, msg, details, suggestions)
}

// checkCrossTargetDiscovery warns when an enabled target's runtime is
// documented (via its target metadata) to also read a path that another enabled
// target writes to. Catches overlaps that checkSharedTargetPaths misses:
// different primary paths but converging runtime discovery (e.g. Codex's
// ~/.codex/skills primary plus its ~/.agents/skills also_scans means it sees
// the universal target's content too). For a runtime that keeps one skill per
// name, only the skills missing from its own folder count.
// projectRoot is "" in global mode.
func checkCrossTargetDiscovery(cfg *config.Config, result *doctorResult, projectRoot string, discovered []sync.DiscoveredSkill) {
	isProject := projectRoot != ""
	primaryByName := make(map[string]string, len(cfg.Targets))
	for name, target := range cfg.Targets {
		// A target that syncs no skills neither writes nor counts as a scanner.
		if !target.WritesSkills() {
			continue
		}
		primaryByName[name] = filepath.Clean(config.ExpandPath(target.SkillsConfig().Path))
	}

	written := make(map[string]bool, len(primaryByName))
	for _, path := range primaryByName {
		written[path] = true
	}

	// Say which written folders a runtime skips because of this environment:
	// the runtime may run with another one.
	var skipped []string
	for _, scanner := range slices.Sorted(maps.Keys(primaryByName)) {
		tc := cfg.Targets[scanner]
		root := config.TargetScanRoot(tc, projectRoot)
		for _, tool := range config.ScanTools(scanner, tc) {
			for _, s := range config.ScansTurnedOff(tool, root != "") {
				if !written[config.ScanPathIn(s.Path, root)] {
					continue
				}
				note := fmt.Sprintf("%s skips %s: %s is set in this environment", scanner, shortenPath(s.Path), s.EnvVar)
				ui.Note(note)
				skipped = append(skipped, note)
			}
		}
	}

	type scannerOverlap struct {
		scanner     string
		scannerPath string
		paths       []sync.PathOverlap
		// unknown means leaked may miss skills the scanner should not load.
		unknown bool
		// turnOff means the scanner loses no skill with its skill sync off.
		turnOff bool
	}
	overlapsByScanner := make(map[string]*scannerOverlap)

	for _, o := range sync.PathOverlaps(cfg.Targets, projectRoot, cfg.Mode, cfg.EffectiveSkillsSource(), discovered) {
		if o.Scanner == "" {
			// Targets syncing the same folder: checkSharedTargetPaths covers it.
			continue
		}
		so, exists := overlapsByScanner[o.Scanner]
		if !exists {
			so = &scannerOverlap{scanner: o.Scanner, scannerPath: primaryByName[o.Scanner], turnOff: o.TurnOffSkills}
			overlapsByScanner[o.Scanner] = so
		}
		so.unknown = so.unknown || o.Unknown
		so.paths = append(so.paths, o)
	}

	if len(overlapsByScanner) == 0 {
		result.addCheck("cross_target_discovery", checkPass, "No cross-target discovery overlap", skipped)
		return
	}

	// Stable per-scanner order.
	scannerNames := make([]string, 0, len(overlapsByScanner))
	for name := range overlapsByScanner {
		scannerNames = append(scannerNames, name)
	}
	sort.Strings(scannerNames)

	details := skipped
	var suggestions []string
	var reported []sync.PathOverlap
	for _, name := range scannerNames {
		so := overlapsByScanner[name]

		// Union of writers, leaked skills and paths for the summary line.
		var writers, leaked, paths []string
		for _, p := range so.paths {
			writers = append(writers, p.Targets...)
			leaked = append(leaked, p.Skills...)
			paths = append(paths, p.Path)
		}
		slices.Sort(writers)
		writers = slices.Compact(writers)
		slices.Sort(leaked)
		leaked = slices.Compact(leaked)

		header := fmt.Sprintf("%s will see content from: %s", so.scanner, strings.Join(writers, ", "))
		suggestion := crossTargetDiscoverySuggestion(so.scanner, writers, isProject, cfg)
		if !so.unknown {
			header = fmt.Sprintf("%s loads %s missing from its own folder, from: %s", so.scanner, plural(len(leaked), "skill"), strings.Join(writers, ", "))
			offCmd := ""
			if so.turnOff {
				offCmd = skillsOffCommand(so.scanner, isProject, cfg.Targets, cfg.Projects)
			}
			skipVar := scanSkipVar(so.scanner, cfg.Targets[so.scanner], paths, projectRoot)
			suggestion = leakedSkillsSuggestion(so.scanner, writers, offCmd, skipVar)
			for i := range so.paths {
				so.paths[i].SkipVar = skipVar
			}
		}
		// One detail line per reported overlap, last: the dashboard words them itself.
		reported = append(reported, so.paths...)
		ui.Warning("%s", header)
		for _, p := range so.paths {
			note := fmt.Sprintf("%s ← %s", shortenPath(p.Path), strings.Join(p.Targets, ", "))
			detail := fmt.Sprintf("%s (%s) also scans %s ← %s", so.scanner, so.scannerPath, p.Path, strings.Join(p.Targets, ", "))
			if !so.unknown {
				note += ": " + strings.Join(p.Skills, ", ")
				detail += " and loads skills missing from its own folder: " + strings.Join(p.Skills, ", ")
			}
			ui.Note(note)
			details = append(details, detail)
		}
		ui.Note("suggestion: " + suggestion)
		suggestions = append(suggestions, suggestion)
		result.addWarning()
	}

	msg := fmt.Sprintf("%d target(s) overlap with other targets' content via cross-runtime discovery", len(scannerNames))
	result.add(doctorCheck{Name: "cross_target_discovery", Status: checkWarning, Message: msg, Details: details, Suggestions: suggestions, Overlaps: reported})
}

// checkSharedSkillNames warns when two skills a target syncs share a name.
// Sync gives them their full path names, but their name: stays the same, so a
// runtime that loads skills by name may load only one of them.
func checkSharedSkillNames(cfg *config.Config, result *doctorResult, discovered []sync.DiscoveredSkill, discoveryOK bool) {
	if !discoveryOK {
		result.addCheck("shared_skill_names", checkInfo, "Shared skill name check skipped (source discovery unavailable)", nil)
		return
	}
	details := sync.SharedNameWarnings(discovered, cfg.Targets, cfg.Mode)
	if len(details) == 0 {
		result.addCheck("shared_skill_names", checkPass, "No skill names shared within a target", nil)
		return
	}
	suggestion := "Rename one of each pair (its folder and the name in its SKILL.md), or keep one out of the target with include/exclude filters."
	for _, d := range details {
		ui.Warning("%s", d)
	}
	ui.Note("suggestion: " + suggestion)
	result.addWarning()
	result.addCheckWithSuggestions("shared_skill_names", checkWarning,
		fmt.Sprintf("%d skill name(s) shared within a target", len(details)), details, []string{suggestion})
}

// checkCrossScopeSkillNames warns when a project folder gives a tool a skill
// under the same name as a different global skill in a global folder that tool
// also reads. The tool then has two skills by one name and may load either.
// Global mode compares registered projects; project mode loads the global
// config and skips the check when there is none.
func checkCrossScopeSkillNames(cfg *config.Config, result *doctorResult, isProject bool, projectRoot string, discovered []sync.DiscoveredSkill, discoveryOK bool) {
	const name = "cross_scope_skill_names"
	if !discoveryOK {
		result.addCheck(name, checkInfo, "Cross-scope skill name check skipped (source discovery unavailable)", nil)
		return
	}
	var shared []sync.CrossScopeName
	if isProject {
		gcfg, skip := loadGlobalForCrossScope()
		if skip != "" {
			result.addCheck(name, checkInfo, "Cross-scope skill name check skipped ("+skip+")", nil)
			return
		}
		gskills, err := sync.DiscoverSourceSkills(gcfg.EffectiveSkillsSource(), gcfg.SkillsWalk())
		if err != nil {
			result.addCheck(name, checkInfo, "Cross-scope skill name check skipped (global source discovery unavailable)", nil)
			return
		}
		global := sync.ScopedTargets{Skills: gskills, Targets: gcfg.OwnTargets(), DefaultMode: gcfg.Mode}
		shared = sync.CrossScopeNames(global, sync.ScopedTargets{Skills: discovered, Targets: cfg.Targets, DefaultMode: cfg.Mode, Root: projectRoot})
	} else {
		// Each registered project is a folder of its own.
		byRoot := map[string]map[string]config.TargetConfig{}
		for n, t := range cfg.Targets {
			if root := t.ProjectRoot(); root != "" {
				if byRoot[root] == nil {
					byRoot[root] = map[string]config.TargetConfig{}
				}
				byRoot[root][n] = t
			}
		}
		global := sync.ScopedTargets{Skills: discovered, Targets: cfg.OwnTargets(), DefaultMode: cfg.Mode}
		for _, root := range slices.Sorted(maps.Keys(byRoot)) {
			shared = append(shared, sync.CrossScopeNames(global, sync.ScopedTargets{Skills: discovered, Targets: byRoot[root], DefaultMode: cfg.Mode, Root: root})...)
		}
	}

	if len(shared) == 0 {
		result.addCheck(name, checkPass, "No skill names shared between global and project folders", nil)
		return
	}
	details := make([]string, 0, len(shared))
	for _, s := range shared {
		details = append(details, s.Warning())
		ui.Warning("%s", s.Warning())
	}
	suggestion := "Rename one of each pair (its folder and the name in its SKILL.md), or keep one of them out with include/exclude filters, so each tool has one skill by that name."
	ui.Note("suggestion: " + suggestion)
	result.addWarning()
	result.addCheckWithSuggestions(name, checkWarning,
		fmt.Sprintf("%d skill name(s) shared between global and project folders", len(details)), details, []string{suggestion})
}

// loadGlobalForCrossScope loads the global config for a project-mode check,
// or returns why the check is skipped.
func loadGlobalForCrossScope() (*config.Config, string) {
	if _, err := os.Stat(config.ReadOnlyConfigPath()); err != nil {
		return nil, "no global config"
	}
	gcfg, err := config.LoadReadOnly()
	if err != nil {
		return nil, "global config unreadable"
	}
	return gcfg, ""
}
