package config

import (
	"cmp"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// SkillTargetIdentity identifies a reader of a shared skills folder.
type SkillTargetIdentity struct{ Name, Agent string }

// WithSharedSkillsTargets returns a runtime view in which compatible writers
// select the union of their skills. Conflicting settings retain the existing
// conflict diagnostic and are never combined.
func WithSharedSkillsTargets(targets map[string]TargetConfig, defaultMode string) map[string]TargetConfig {
	out := make(map[string]TargetConfig, len(targets))
	groups := make(map[string][]string)
	for name, tc := range targets {
		// Managed project groups already combine the tools sharing a folder.
		if tc.projectRoot == "" {
			tc.sharedSkillTargets = nil
		}
		out[name] = tc
		if tc.SkillsConfig().IsEnabled() {
			if folder := skillsFolder(tc); folder != "" {
				folder = sourcewalk.Canonical(folder)
				groups[folder] = append(groups[folder], name)
			}
		}
	}
	for _, names := range groups {
		if len(names) < 2 {
			continue
		}
		slices.Sort(names)
		first := out[names[0]]
		compatible := true
		for _, name := range names[1:] {
			tc := out[name]
			if !sameSkillsSettings(first.SkillsConfig(), tc.SkillsConfig(), defaultMode) {
				compatible = false
				break
			}
		}
		if !compatible {
			continue
		}
		identities := make([]SkillTargetIdentity, 0, len(names))
		for _, name := range names {
			tc := out[name]
			if len(tc.sharedSkillTargets) > 0 {
				identities = append(identities, tc.sharedSkillTargets...)
			} else {
				identities = append(identities, SkillTargetIdentity{Name: name, Agent: tc.Agent})
			}
		}
		for _, name := range names {
			tc := out[name]
			tc.sharedSkillTargets = identities
			out[name] = tc
		}
	}
	return out
}

// SkillsFolderOverlap is a folder enabled targets' skills meet in: with Scanner
// empty, Writers all sync to Path; otherwise Scanner's runtime also reads Path,
// which Writers sync to.
type SkillsFolderOverlap struct {
	Scanner string
	Writers []string
	Path    string
}

// SkillsFolderOverlaps lists the folders two or more enabled targets sync
// skills to, sorted by path, then each folder a target's runtime also reads
// (cross-runtime discovery via also_scans) that other targets sync to, sorted
// by scanner and path. Writers are sorted. projectRoot is "" in global mode.
func SkillsFolderOverlaps(targets map[string]TargetConfig, projectRoot string) []SkillsFolderOverlap {
	primaryByName := make(map[string]string, len(targets))
	writersByPath := make(map[string][]string, len(targets))
	for name, target := range targets {
		// A target that syncs no skills neither writes nor counts as a scanner.
		if !target.WritesSkills() {
			continue
		}
		p := filepath.Clean(ExpandPath(target.SkillsConfig().Path))
		primaryByName[name] = p
		writersByPath[p] = append(writersByPath[p], name)
	}

	var shared, scans []SkillsFolderOverlap
	for p, names := range writersByPath {
		if len(names) >= 2 {
			shared = append(shared, SkillsFolderOverlap{Writers: slices.Sorted(slices.Values(names)), Path: p})
		}
	}
	for scanner, own := range primaryByName {
		for _, folder := range TargetScanFolders(scanner, targets[scanner], projectRoot) {
			if folder == own {
				// The scanner's own write path: the shared folders cover anyone else writing there.
				continue
			}
			var writers []string
			for _, w := range writersByPath[folder] {
				if w != scanner {
					writers = append(writers, w)
				}
			}
			if len(writers) > 0 {
				slices.Sort(writers)
				scans = append(scans, SkillsFolderOverlap{Scanner: scanner, Writers: writers, Path: folder})
			}
		}
	}
	slices.SortFunc(shared, func(a, b SkillsFolderOverlap) int { return strings.Compare(a.Path, b.Path) })
	slices.SortFunc(scans, func(a, b SkillsFolderOverlap) int {
		return cmp.Or(strings.Compare(a.Scanner, b.Scanner), strings.Compare(a.Path, b.Path))
	})
	return append(shared, scans...)
}

// SkillsPathKeptBy returns a target, other than name, those in leaving and those
// with skills off, that writes to the same skills folder as name, or "" when none does. Removing name
// must then leave the folder alone: its links are that target's too.
func SkillsPathKeptBy(targets map[string]TargetConfig, name string, leaving map[string]bool) string {
	self := targets[name]
	raw := self.SkillsConfig().Path
	if raw == "" {
		return ""
	}
	path := filepath.Clean(ExpandPath(raw))
	for other, target := range targets {
		if other == name || leaving[other] || target.SkillsConfig().Path == "" || !target.SkillsConfig().IsEnabled() {
			continue
		}
		if utils.PathsEqual(filepath.Clean(ExpandPath(target.SkillsConfig().Path)), path) {
			return other
		}
	}
	return ""
}

// SkillsFolderConflict is a skills folder that two or more targets with skills
// on sync into with different settings, so each sync undoes the others'
// links. Keep is the target to leave on; Stop the rest. KeepWritesNoSkills
// marks a Keep from a project that declares no skills: it only prunes.
type SkillsFolderConflict struct {
	Path               string   `json:"path"`
	Targets            []string `json:"targets"`
	Keep               string   `json:"keep"`
	Stop               []string `json:"stop"`
	KeepWritesNoSkills bool     `json:"keep_writes_no_skills,omitempty"`
}

// SkillsFolderConflicts returns the shared skills folders whose targets'
// settings differ, sorted by path. defaultMode is the global mode a target
// without its own inherits. Targets with identical settings agree on the
// folder's contents and are not a conflict. universal is kept when it is in
// the group, otherwise the alphabetically first target. A project target that
// syncs no skills is kept before either.
//
// One folder can be reached through a link, so links are followed. A folder
// that links to sourcePath is what symlink mode made, not a shared one: the
// next sync in another mode replaces it with a folder of its own.
func SkillsFolderConflicts(targets map[string]TargetConfig, defaultMode, sourcePath string) []SkillsFolderConflict {
	source := sourcewalk.Canonical(sourcePath)
	linked := make(map[string]string) // folder as configured → where it leads
	for _, tc := range targets {
		sc, folder := tc.SkillsConfig(), skillsFolder(tc)
		// Symlink mode does not write through a link at its folder.
		if folder == "" || !sc.IsEnabled() || cmp.Or(sc.Mode, defaultMode) == "symlink" {
			continue
		}
		if leads := sourcewalk.Canonical(folder); !utils.PathsEqual(leads, source) {
			linked[folder] = leads
		}
	}

	byFolder := make(map[string][]string)
	for name, tc := range targets {
		if !tc.SkillsConfig().IsEnabled() {
			continue
		}
		if folder := skillsFolder(tc); folder != "" {
			folder = cmp.Or(linked[folder], folder)
			byFolder[folder] = append(byFolder[folder], name)
		}
	}

	var out []SkillsFolderConflict
	for _, names := range byFolder {
		if len(names) < 2 {
			continue
		}
		sort.Strings(names)
		folder := skillsFolder(targets[names[0]])
		first := targets[names[0]]
		differ := false
		for _, n := range names[1:] {
			other := targets[n]
			if !sameSkillsSettings(first.SkillsConfig(), other.SkillsConfig(), defaultMode) {
				differ = true
				break
			}
		}
		if !differ {
			continue
		}
		keep := names[0]
		if i := slices.IndexFunc(names, func(n string) bool { return !targets[n].WritesSkills() }); i >= 0 {
			// A project target that syncs no skills cannot have its skills
			// turned off, so the others are the ones to stop.
			keep = names[i]
		} else if slices.Contains(names, "universal") {
			keep = "universal"
		}
		var stop []string
		for _, n := range names {
			if n != keep {
				stop = append(stop, n)
			}
		}
		out = append(out, SkillsFolderConflict{Path: folder, Targets: names, Keep: keep, Stop: stop, KeepWritesNoSkills: !targets[keep].WritesSkills()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func sameSkillsSettings(a, b ResourceTargetConfig, defaultMode string) bool {
	mode := cmp.Or(a.Mode, defaultMode, "merge")
	if mode != cmp.Or(b.Mode, defaultMode, "merge") {
		return false
	}
	// symlink mode links the whole folder to the source, so no per-skill setting applies.
	if mode == "symlink" {
		return true
	}
	return EffectiveTargetNaming(a.TargetNaming) == EffectiveTargetNaming(b.TargetNaming) &&
		sameSet(a.Include, b.Include) && sameSet(a.Exclude, b.Exclude)
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
