package sync

import (
	"slices"

	"skillshare/internal/config"
)

// PathOverlap is one way enabled targets' skills folders overlap.
type PathOverlap struct {
	// Scanner, when set, is a target whose runtime also reads Path, the folder
	// Targets sync to. When empty, Targets all sync to Path.
	Scanner string   `json:"scanner,omitempty"`
	Targets []string `json:"targets"`
	Path    string   `json:"path"`
	// Skills lists what Scanner loads from Path although sync leaves it out of
	// Scanner's own folder. Unknown means that cannot be told.
	Skills  []string `json:"skills,omitempty"`
	Unknown bool     `json:"unknown,omitempty"`
	// TurnOffSkills means Scanner can stop syncing skills without losing one:
	// every skill it receives also goes to a folder it reads.
	TurnOffSkills bool `json:"turn_off_skills,omitempty"`
	// Keep, for targets syncing one folder, is one of Targets that syncs every
	// skill the others do there, so it alone can stay.
	Keep string `json:"keep,omitempty"`
	// SkipVar, set by doctor, is an environment variable that makes Scanner's
	// runtime skip Path.
	SkipVar string `json:"skip_var,omitempty"`
}

// PathOverlaps returns config.SkillsFolderOverlaps in the same order, without
// the shared folders config.SkillsFolderConflicts reports and without the
// writers a scanner loads nothing from that sync leaves out of its own folder.
// projectRoot is "" in global mode.
func PathOverlaps(targets map[string]config.TargetConfig, projectRoot, defaultMode, sourcePath string, discovered []DiscoveredSkill) []PathOverlap {
	// Targets with one path are all in the same conflict or in none.
	conflicted := map[string]bool{}
	for _, c := range config.SkillsFolderConflicts(targets, defaultMode, sourcePath) {
		for _, name := range c.Targets {
			conflicted[name] = true
		}
	}
	overlaps := config.SkillsFolderOverlaps(targets, projectRoot)
	readFrom := map[string][]string{}
	for _, o := range overlaps {
		if o.Scanner != "" {
			readFrom[o.Scanner] = append(readFrom[o.Scanner], o.Writers...)
		}
	}
	var out []PathOverlap
	for _, o := range overlaps {
		if o.Scanner == "" {
			if !conflicted[o.Writers[0]] {
				out = append(out, PathOverlap{Targets: o.Writers, Path: o.Path, Keep: soleWriter(o.Writers, targets, defaultMode, discovered)})
			}
			continue
		}
		entry := PathOverlap{Scanner: o.Scanner, Path: o.Path}
		for _, w := range o.Writers {
			leaked, known := LeakedSkills(o.Scanner, w, targets, defaultMode, discovered)
			if known && len(leaked) == 0 {
				continue
			}
			entry.Unknown = entry.Unknown || !known
			entry.Targets = append(entry.Targets, w)
			entry.Skills = append(entry.Skills, leaked...)
		}
		if len(entry.Targets) == 0 {
			continue
		}
		slices.Sort(entry.Skills)
		entry.Skills = slices.Compact(entry.Skills)
		out = append(out, entry)
	}

	// Turning a scanner's skill sync off relies on the writers it is told about,
	// and not on one that reads the scanner's folder: that one may be told the same.
	backups := map[string][]string{}
	for _, o := range out {
		for _, w := range o.Targets {
			if o.Scanner != "" && !slices.Contains(readFrom[w], o.Scanner) {
				backups[o.Scanner] = append(backups[o.Scanner], w)
			}
		}
	}
	turnOff := map[string]bool{}
	for scanner, writers := range backups {
		turnOff[scanner] = losesNoSkill(scanner, writers, targets, defaultMode, discovered)
	}
	for i := range out {
		out[i].TurnOffSkills = turnOff[out[i].Scanner]
	}
	return out
}

// soleWriter returns the first of writers that syncs every skill the others
// sync, or "" when none does.
func soleWriter(writers []string, targets map[string]config.TargetConfig, defaultMode string, discovered []DiscoveredSkill) string {
	for _, w := range writers {
		if !slices.ContainsFunc(writers, func(other string) bool {
			return other != w && !coveredBy(other, []string{w}, targets, defaultMode, discovered)
		}) {
			return w
		}
	}
	return ""
}

// losesNoSkill reports whether scanner still loads every skill it receives
// with its own skill sync off. A project target in global mode is left out: it
// is dropped from its project instead.
func losesNoSkill(scanner string, writers []string, targets map[string]config.TargetConfig, defaultMode string, discovered []DiscoveredSkill) bool {
	return targets[scanner].ProjectRoot() == "" && coveredBy(scanner, writers, targets, defaultMode, discovered)
}

// coveredBy reports whether every skill sync gives name also goes to one of by.
func coveredBy(name string, by []string, targets map[string]config.TargetConfig, defaultMode string, discovered []DiscoveredSkill) bool {
	if discovered == nil {
		return false
	}
	// A symlink-mode folder is the whole source, .skillignore'd skills that
	// discovery leaves out included; only another such folder has them too.
	if isSymlinkMode(targets[name], defaultMode) && !slices.ContainsFunc(by, func(w string) bool { return isSymlinkMode(targets[w], defaultMode) }) {
		return false
	}
	own, err := syncedSkills(name, targets[name], defaultMode, discovered)
	if err != nil {
		return false
	}
	elsewhere := map[string]bool{}
	for _, w := range by {
		theirs, err := syncedSkills(w, targets[w], defaultMode, discovered)
		if err != nil {
			return false
		}
		for _, sk := range theirs {
			elsewhere[sk.Skill.FlatName] = true
		}
	}
	for _, sk := range own {
		if !elsewhere[sk.Skill.FlatName] {
			return false
		}
	}
	return true
}
