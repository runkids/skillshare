package sync

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/skillpkg"
	"skillshare/internal/utils"
)

// ResolvedTargetSkill represents a discovered skill together with the target
// entry name that should be used for a specific target.
type ResolvedTargetSkill struct {
	Skill      DiscoveredSkill
	TargetName string
	SkillName  string
	// Naming is the target naming that produced TargetName: the target's own,
	// or flat for a skill that shares its name with another.
	Naming string
	// NameNotFolder is set under prefixed naming when SkillName differs from
	// the source folder.
	NameNotFolder bool
}

// CopyName is the name: a sync writes into a copy of the skill at its entry
// name: under prefixed naming the entry name, so it matches its folder, and ""
// when the copy keeps the source's name:.
func (r ResolvedTargetSkill) CopyName() string {
	if r.Naming == "prefixed" && r.TargetName != r.SkillName {
		return r.TargetName
	}
	return ""
}

// TargetSkillResolution contains the resolved target-visible skills for one
// target after include/exclude filters, target filters, standard validation,
// and collision handling are applied.
type TargetSkillResolution struct {
	Skills            []ResolvedTargetSkill
	heldSkills        []DiscoveredSkill
	Warnings          []string
	SelectionWarnings []string // Ambiguity diagnostics, separate from naming validation
	Collisions        []NameCollision
	UnmatchedIncludes []UnmatchedInclude
	SkippedCount      int // Physical candidates rejected by selection or validation
	// NamingSkippedCount is the subset rejected by naming validation.
	NamingSkippedCount int
	// SharedNameSkippedCount is the subset whose name and full path name
	// another skill both takes.
	SharedNameSkippedCount int
}

// UnmatchedIncludeWarnings renders one diagnostic per include pattern that
// selects no skill, pointing at the source-path filter that would have.
func (r *TargetSkillResolution) UnmatchedIncludeWarnings() []string {
	if len(r.UnmatchedIncludes) == 0 {
		return nil
	}

	warnings := make([]string, 0, len(r.UnmatchedIncludes))
	for _, unmatched := range r.UnmatchedIncludes {
		warnings = append(warnings, unmatched.Warning())
	}
	return warnings
}

// Warning describes the pattern for the CLI.
func (u UnmatchedInclude) Warning() string {
	message := fmt.Sprintf("include filter %q matches no skill in the source, so it adds nothing to this target", u.Pattern)
	if len(u.Suggestions) > 0 {
		quoted := make([]string, 0, len(u.Suggestions))
		for _, name := range u.Suggestions {
			quoted = append(quoted, fmt.Sprintf("%q", name))
		}
		message += fmt.Sprintf(" (filters use the source path name; did you mean %s?)", strings.Join(quoted, ", "))
	}
	return message
}

// ResolveTargetSkillsForTarget applies a target's filters and target_naming
// policy to discovered skills and returns the effective target-visible skills.
func ResolveTargetSkillsForTarget(targetName string, sc config.ResourceTargetConfig, allSkills []DiscoveredSkill) (*TargetSkillResolution, error) {
	selection, err := selectTargetSkills(allSkills, targetName, sc)
	if err != nil {
		return nil, fmt.Errorf("failed to apply filters for target %s: %w", targetName, err)
	}
	filtered, warnings := selection.Skills, selection.Warnings

	naming := config.EffectiveTargetNaming(sc.TargetNaming)
	result := &TargetSkillResolution{
		SelectionWarnings: warnings,
		SkippedCount:      len(warnings),
		UnmatchedIncludes: FindUnmatchedIncludes(sc.Include, allSkills),
	}

	for _, skill := range allSkills {
		if !skill.Disabled && holdTarget(skill.Targets) {
			result.heldSkills = append(result.heldSkills, skill)
		}
	}
	if naming == "flat" {
		result.Skills = make([]ResolvedTargetSkill, 0, len(filtered))
		for _, skill := range filtered {
			result.Skills = append(result.Skills, ResolvedTargetSkill{
				Skill:      skill,
				TargetName: skill.FlatName,
				Naming:     naming,
			})
		}
		return result, nil
	}

	namingResult := resolveNaming(targetName, naming, filtered)
	result.Skills = namingResult.Skills
	result.Collisions = namingResult.Collisions
	result.Warnings = append(result.Warnings, namingResult.Warnings...)
	result.NamingSkippedCount = namingResult.NamingSkippedCount
	result.SharedNameSkippedCount = namingResult.SharedNameSkippedCount
	result.SkippedCount += len(filtered) - len(result.Skills)
	return result, nil
}

// namingOutcome is what the target naming policy did to a target's selected
// skills: the skills it keeps (under their target-visible names), the ones it
// skips with the warning that says why, and the name collisions it saw.
type namingOutcome struct {
	Skills                 []ResolvedTargetSkill
	Skipped                map[string]string // RelPath → warning, for the skills naming left out
	Warnings               []string
	Collisions             []NameCollision
	NamingSkippedCount     int
	SharedNameSkippedCount int
}

// resolveNaming applies a target's target_naming policy to the skills its
// selection kept. Standard naming keeps a skill under its SKILL.md name, which
// must pass the Agent Skills naming rules; prefixed naming puts the tracked
// repository's name in front. Skills that share a name move to their flat name,
// and one whose flat name is another's too is skipped.
func resolveNaming(targetName, naming string, filtered []DiscoveredSkill) namingOutcome {
	out := namingOutcome{}
	skip := func(relPath, warning string) {
		out.Warnings = append(out.Warnings, warning)
		if out.Skipped == nil {
			out.Skipped = make(map[string]string)
		}
		out.Skipped[relPath] = warning
	}

	candidates := make([]ResolvedTargetSkill, 0, len(filtered))
	collisionMap := make(map[string][]string)

	for _, skill := range filtered {
		skillName, nameErr := utils.ParseSkillName(skill.SourcePath)
		if nameErr != nil {
			skip(skill.RelPath, fmt.Sprintf("Target '%s': skipped %s because SKILL.md name could not be read: %v", targetName, skill.RelPath, nameErr))
			continue
		}

		// A tracked root uses a checkout folder (_repo) that cannot be a
		// skill name. Prefixed copies also allow a different source folder.
		prefixed := naming == "prefixed"
		folder := filepath.Base(filepath.Clean(skill.SourcePath))
		nameNotFolder := prefixed && skillName != folder
		if nameNotFolder || skill.IsTrackedRoot() {
			folder = skillName
		}
		if reason := skillpkg.ValidateName(skillName, folder); reason != "" {
			skip(skill.RelPath, fmt.Sprintf("Target '%s': skipped %s because %s", targetName, skill.RelPath, reason))
			continue
		}

		entryName := skillName
		if prefixed {
			entryName = PrefixedTargetName(skill, skillName)
			if reason := skillpkg.ValidateName(entryName, entryName); reason != "" {
				skip(skill.RelPath, fmt.Sprintf("Target '%s': skipped %s because its prefixed name is invalid: %s", targetName, skill.RelPath, reason))
				continue
			}
		}

		candidates = append(candidates, ResolvedTargetSkill{
			Skill:         skill,
			TargetName:    entryName,
			SkillName:     skillName,
			NameNotFolder: nameNotFolder,
			Naming:        naming,
		})
		collisionMap[entryName] = append(collisionMap[entryName], skill.RelPath)
	}

	for name, paths := range collisionMap {
		if len(paths) <= 1 {
			continue
		}
		slices.Sort(paths)
		out.Collisions = append(out.Collisions, NameCollision{
			Name:  name,
			Paths: paths,
		})
	}

	if len(out.Collisions) > 0 {
		slices.SortFunc(out.Collisions, func(a, b NameCollision) int {
			return strings.Compare(a.Name, b.Name)
		})
	}

	// Skills that share a name move to their flat name, which comes from their
	// source path, so the rule does not depend on which arrived first. A
	// top-level skill whose flat name already matches keeps it.
	moved := make([]bool, len(candidates))
	uses := make(map[string]int, len(candidates))
	for i := range candidates {
		c := &candidates[i]
		if len(collisionMap[c.TargetName]) > 1 && c.Skill.FlatName != c.TargetName {
			c.TargetName, c.Naming, c.NameNotFolder = c.Skill.FlatName, "flat", false
			moved[i] = true
		}
		uses[c.TargetName]++
	}
	// A flat name can still equal another skill's name. Both would write one
	// entry, so a moved skill that clashes is skipped, as every collision was.
	out.Skills = make([]ResolvedTargetSkill, 0, len(candidates))
	for i, c := range candidates {
		if moved[i] && uses[c.TargetName] > 1 {
			skip(c.Skill.RelPath, fmt.Sprintf("Target '%s': skipped %s because its name and its full path name %s are both taken", targetName, c.Skill.RelPath, c.TargetName))
			out.SharedNameSkippedCount++
			continue
		}
		out.Skills = append(out.Skills, c)
	}

	out.NamingSkippedCount = len(out.Warnings) - out.SharedNameSkippedCount
	return out
}

// ValidTargetNames returns the target-visible names that are valid for the
// current target after naming resolution.
func (r *TargetSkillResolution) ValidTargetNames() map[string]bool {
	names := make(map[string]bool, len(r.Skills))
	for _, skill := range r.Skills {
		names[skill.TargetName] = true
	}
	return names
}

// NamesToKeep also protects existing entries whose targeting could not be
// resolved. They are not candidates for new links or updates.
func (r *TargetSkillResolution) NamesToKeep(mode, targetPath string, manifest *Manifest) map[string]bool {
	names := r.ValidTargetNames()
	if len(r.heldSkills) == 0 {
		return names
	}
	held := make(map[string]bool, len(r.heldSkills))
	for _, skill := range r.heldSkills {
		held[skill.RelPath] = true
		for _, c := range folderNameCandidates(skill) {
			if names[c.name] || c.name == "" {
				continue
			}
			entry := filepath.Join(targetPath, c.name)
			if info, err := os.Lstat(entry); err == nil && isManagedTargetEntry(mode, entry, info, ResolvedTargetSkill{Skill: skill}, manifest, c) {
				names[c.name] = true
			}
		}
	}
	// A previous copy can still exist after switching to merge. Its recorded
	// origin also survives a broken header that no longer yields its name.
	if manifest != nil {
		for name, origin := range manifest.Origins {
			if held[origin] {
				names[name] = true
			}
		}
	}
	return names
}

// LegacyNames returns the entries in targetPath that a skill still holds under
// the name another target naming gave it, keyed by that name. Sync renames such
// an entry unless the new name is taken, so prune and diff must not treat it
// as an orphan.
func (r *TargetSkillResolution) LegacyNames(mode, targetPath string, manifest *Manifest) map[string]ResolvedTargetSkill {
	legacy := make(map[string]ResolvedTargetSkill)
	if r == nil {
		return legacy
	}
	taken := r.ValidTargetNames()
	for _, skill := range r.Skills {
		// Two skills that now share a name can both claim its copy; sync
		// renames it for the first.
		if old, err := findLegacyTargetEntry(mode, targetPath, skill, taken, manifest); err == nil && old.name != "" {
			if _, claimed := legacy[old.name]; !claimed {
				legacy[old.name] = skill
			}
		}
	}
	return legacy
}

// maxListed caps how many names a summary line spells out.
const maxListed = 5

// printResolutionSummary reports skipped skills and prefixed skills named
// apart from their folder. It names only the first few of each, so
// a source with thousands of invalid names does not flood the output.
func printResolutionSummary(r *TargetSkillResolution) {
	warnings := append(append([]string{}, r.Warnings...), r.SelectionWarnings...)
	if n := len(warnings); n > 0 {
		printListed(fmt.Sprintf("%d skill(s) skipped (selection or naming)", n), warnings)
	}
	var renamed []string
	for _, s := range r.Skills {
		if s.NameNotFolder {
			renamed = append(renamed, s.Skill.RelPath+" → "+s.TargetName)
		}
	}
	if n := len(renamed); n > 0 {
		printListed(fmt.Sprintf("%d skill(s) use their SKILL.md name instead of their folder name:", n), renamed)
	}
}

// printListed prints header and up to maxListed of lines beneath it.
func printListed(header string, lines []string) {
	fmt.Fprintf(DiagOutput, "  %s\n", header)
	for _, line := range lines[:min(len(lines), maxListed)] {
		fmt.Fprintf(DiagOutput, "    %s\n", line)
	}
	if n := len(lines) - maxListed; n > 0 {
		fmt.Fprintf(DiagOutput, "    ... and %d more\n", n)
	}
}

// keptLocalWarning tells which target entries sync left alone because a folder
// the user made, or a link skillshare did not create, already holds the name
// of a source skill. Like the skipped
// list, it names only the first few.
func keptLocalWarning(names []string) string {
	return "kept local: " + ListNames(names) + " (sync --force replaces them)"
}

// ListNames joins names for a one-line summary, spelling out only the first
// few so a long list does not flood the output.
func ListNames(names []string) string {
	listed := strings.Join(names[:min(len(names), maxListed)], ", ")
	if n := len(names) - maxListed; n > 0 {
		listed += fmt.Sprintf(" ... and %d more", n)
	}
	return listed
}

// RenamedFrom inverts LegacyNames: for each target name sync will move a
// legacy entry into, the entry's current name.
func RenamedFrom(legacy map[string]ResolvedTargetSkill) map[string]string {
	renamed := make(map[string]string, len(legacy))
	for old, skill := range legacy {
		renamed[skill.TargetName] = old
	}
	return renamed
}

// KeptLegacyReason is the diff reason for a local folder that holds a skill's
// new name. Sync leaves the folder alone and keeps the skill under old.
func KeptLegacyReason(old string) string {
	return "local folder; the skill stays at " + old
}

// NamingChangedReason is the diff reason for a managed copy made under another
// target naming, which sync copies again so its name: follows the current naming.
const NamingChangedReason = "target naming changed"

// RenameReason is the diff reason for an entry sync renames after a target
// naming change.
func RenameReason(old string) string {
	return "renamed from " + old + " (target naming changed)"
}

// namedTarget is the entry name a skill gets under one target naming.
type namedTarget struct{ naming, name string }

// IsTrackedRoot reports whether the skill lives at the root of a tracked checkout.
func (s DiscoveredSkill) IsTrackedRoot() bool {
	return s.IsInRepo && s.RelPath == s.RepoRelPath && install.IsTrackedCheckout(s.SourcePath)
}

// targetNameCandidates returns the entry name a skill gets under each target
// naming, in the order a manifest without naming records is checked.
func targetNameCandidates(skill DiscoveredSkill) []namedTarget {
	return append(pathNameCandidates(skill), ResolvedTargetSkill{Skill: skill}.skillFileCandidates(true)...)
}

// folderNameCandidates includes the standard link name even when target
// restrictions cannot be resolved. Only tracked roots need a SKILL.md read.
func folderNameCandidates(skill DiscoveredSkill) []namedTarget {
	return append(pathNameCandidates(skill), ResolvedTargetSkill{Skill: skill}.skillFileCandidates(false)...)
}

func pathNameCandidates(skill DiscoveredSkill) []namedTarget {
	base := filepath.Base(filepath.Clean(skill.SourcePath))
	return []namedTarget{
		{"flat", skill.FlatName},
		{"standard", base},
		{"prefixed", PrefixedTargetName(skill, base)},
	}
}

// skillFileCandidates covers names that differ from the source folder.
func (r ResolvedTargetSkill) skillFileCandidates(prefixed bool) []namedTarget {
	standard := r.Skill.IsTrackedRoot()
	if !standard && !prefixed {
		return nil
	}
	name := r.SkillName
	if name == "" {
		// Flat naming and unresolved variants have no validated name yet.
		var err error
		name, err = utils.ParseSkillName(r.Skill.SourcePath)
		if err != nil || skillpkg.ValidateName(name, name) != "" {
			return nil
		}
	}
	var candidates []namedTarget
	// Older releases prefixed copies from any top-level _ folder. Only a
	// recorded prefixed copy can claim this alias during migration.
	if prefixed && !r.Skill.IsInRepo && utils.IsTrackedRepoDir(r.Skill.RelPath) {
		old := r.Skill
		old.IsInRepo = true
		old.RepoRelPath, _, _ = strings.Cut(old.RelPath, "/")
		if prior := PrefixedTargetName(old, name); prior != name {
			candidates = append(candidates, namedTarget{"prefixed", prior})
		}
	}
	if name == filepath.Base(filepath.Clean(r.Skill.SourcePath)) {
		return candidates
	}
	if standard {
		candidates = append(candidates, namedTarget{"standard", name})
	}
	if prefixed {
		candidates = append(candidates, namedTarget{"prefixed", PrefixedTargetName(r.Skill, name)})
	}
	return candidates
}

// PrefixedTargetName returns "<repo>-<name>" for a skill inside a tracked repo,
// where <repo> is the repo folder without its leading "_", reduced to the
// characters a skill name allows. Other skills, and names that already start
// with the repo, keep their name.
func PrefixedTargetName(skill DiscoveredSkill, skillName string) string {
	if !skill.IsInRepo {
		return skillName
	}
	repo := normalizeSpecName(strings.TrimPrefix(path.Base(filepath.ToSlash(skill.RepoRelPath)), "_"))
	if repo == "" || skillName == repo || strings.HasPrefix(skillName, repo+"-") {
		return skillName
	}
	return repo + "-" + skillName
}

// normalizeSpecName applies NFKC and lowercases s, as skillpkg.ValidateName reads a
// name, turns every character other than a letter or number (in any script) into
// "-", collapses repeated hyphens and trims them from both ends.
func normalizeSpecName(s string) string {
	mapped := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return '-'
	}, strings.ToLower(norm.NFKC.String(s)))
	parts := strings.FieldsFunc(mapped, func(r rune) bool { return r == '-' })
	return strings.Join(parts, "-")
}
