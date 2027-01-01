package sync

import (
	"cmp"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// TargetSkills returns the skills a target actually loads, for analyze and
// context-cost reports.
//
// A symlink-mode target exposes the whole source folder, so every discovered
// skill counts, .skillignore'd ones included (pass a discovery that keeps them,
// such as DiscoverSourceSkillsForAnalyze). Any other mode gets the enabled
// skills its filters and naming policy accept, except one that a local entry
// blocks and no earlier name still delivers. It adds the target folder's local
// skills (Local), edited copies included, which the tool loads just the same.
func TargetSkills(name string, target config.TargetConfig, defaultMode, sourcePath string, discovered []DiscoveredSkill, ignorePatterns ...string) ([]DiscoveredSkill, error) {
	sc := target.SkillsConfig()
	if !sc.IsEnabled() {
		// Nothing is synced, but the tool still loads whatever the folder holds.
		return folderSkills(sc.Path, sourcePath, discovered, ignorePatterns), nil
	}
	mode := cmp.Or(sc.Mode, defaultMode, "merge")
	if mode == "symlink" {
		return discovered, nil
	}

	resolved, err := ResolveTargetSkillsForTarget(name, sc, discovered)
	if err != nil {
		return nil, err
	}
	var held map[string]string
	var owned targetOwnership
	var local []DiscoveredSkill
	if sc.Path != "" && sourcePath != "" && utils.ResolveSymlink(sc.Path) != utils.ResolveSymlink(sourcePath) {
		// With an unreadable manifest nothing says whose an entry is.
		if manifest, err := ReadManifest(sc.Path); err == nil {
			held = RenamedFrom(resolved.LegacyNames(mode, sc.Path, manifest))
			owned = targetOwnership{
				targetPath: sc.Path, sourcePath: sourcePath, manifest: manifest,
				kept: keptCopies(sc.Path, mode, resolved.Skills, manifest, ignorePatterns),
			}
			local = localTargetSkills(owned)
		}
	}
	skills := make([]DiscoveredSkill, 0, len(resolved.Skills)+len(local))
	for _, entry := range resolved.Skills {
		// A blocked rename can leave the skill delivered under its old name.
		if owned.manifest != nil && owned.isLocal(cmp.Or(held[entry.TargetName], entry.TargetName)) {
			continue
		}
		skill := entry.Skill
		if mode == "copy" && entry.CopyName() != "" && held[entry.TargetName] == "" {
			// Reparse the delivered file because other YAML fields can alias name.
			if content, err := deliveredSkillContent(entry); err == nil {
				cost, _ := calcContextFromContent([]byte(content))
				skill.Description, skill.ManualOnly = cost.Description, cost.ManualOnly
				skill.DescChars, skill.DescTokens = cost.DescChars, cost.DescTokens
				skill.BodyChars, skill.BodyTokens = cost.BodyChars, cost.BodyTokens
			}
		}
		skills = append(skills, skill)
	}
	return append(skills, local...), nil
}

// TargetEntryNames maps each skill's source folder to the name of its folder in
// the target, for a target whose naming is not flat. A skill missing from the map
// keeps its FlatName.
func TargetEntryNames(name string, target config.TargetConfig, discovered []DiscoveredSkill) map[string]string {
	sc := target.SkillsConfig()
	if config.EffectiveTargetNaming(sc.TargetNaming) == "flat" {
		return nil
	}
	resolved, err := ResolveTargetSkillsForTarget(name, sc, discovered)
	if err != nil {
		return nil
	}
	names := make(map[string]string, len(resolved.Skills))
	for _, s := range resolved.Skills {
		names[s.Skill.SourcePath] = s.TargetName
	}
	return names
}

// TargetEntryName is the name of a skill's folder in a target, given the target's
// TargetEntryNames.
func TargetEntryName(names map[string]string, s DiscoveredSkill) string {
	return cmp.Or(s.entryName, names[s.SourcePath], s.FlatName)
}

// SkillLabel is the name to show for a skill a target loads. Claude Code syncs
// claude.ai skills into synced/<id>/<name>, and the id differs per account, so
// on a Claude target, a second account included, those read "<name> (claude.ai)".
// Every other skill keeps its FlatName, which stays the identity in JSON.
func SkillLabel(targetName string, target config.TargetConfig, s DiscoveredSkill) string {
	agent := targetName
	if target.Agent != "" {
		agent = target.Agent
	}
	parts := strings.Split(s.RelPath, "/")
	if s.Local && agent == "claude" && len(parts) == 3 && parts[0] == "synced" {
		return parts[2] + " (claude.ai)"
	}
	return s.FlatName
}

// targetOwnership tells the entries skillshare delivered to a target folder
// from the ones it leaves to the user or another tool.
type targetOwnership struct {
	targetPath, sourcePath string
	manifest               *Manifest
	kept                   map[string]bool // recorded copies sync keeps because the user edited them
}

// isLocal reports whether the top-level entry name is not skillshare's. A real
// folder replacing a merge link, or a foreign link replacing a copy, is local
// even while the old record remains.
func (o targetOwnership) isLocal(name string) bool {
	path := filepath.Join(o.targetPath, name)
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if utils.IsLinkMode(path, info.Mode()) {
		return !o.manifest.OwnsLink(name, path, o.sourcePath)
	}
	return !info.IsDir() || !recordedCopy(o.manifest, name) || o.kept[name]
}

func recordedCopy(manifest *Manifest, name string) bool {
	record, ok := manifest.Managed[name]
	return ok && record != manifestSymlink
}

// keptCopies names the recorded copies that sync keeps as the user's: edited
// ones, also of a skill the target no longer takes. The tool loads those files,
// not the source.
func keptCopies(targetPath, mode string, skills []ResolvedTargetSkill, manifest *Manifest, ignorePatterns []string) map[string]bool {
	delivered := make(map[string]ResolvedTargetSkill, len(skills))
	for _, skill := range skills {
		delivered[skill.TargetName] = skill
	}
	kept := map[string]bool{}
	for name := range manifest.Managed {
		path := filepath.Join(targetPath, name)
		// A link that replaced the copy is no copy.
		if !recordedCopy(manifest, name) || utils.IsSymlinkOrJunction(path) {
			continue
		}
		skill, ok := delivered[name]
		switch {
		case !ok:
			kept[name] = manifest.KeepOrphanCopy(name, path)
		case mode == "merge":
			kept[name] = !manifest.OwnsCopy(name, path, ignorePatterns)
		default:
			// Hashing every copy on each run is slow, and one with the SKILL.md
			// that sync delivers measures the same.
			if deliversSkillFile(skill, path) {
				continue
			}
			kept[name] = manifest.KeepCopy(name, path, ignorePatterns)
			if !kept[name] {
				src := skill.Skill.SourcePath
				_, valid, err := CopyDiffStamp(src, ignorePatterns)
				if err == nil {
					_, kept[name] = manifest.CopyModeChanges(src, targetPath, name, ignorePatterns, valid)
				}
			}
		}
	}
	return kept
}

// deliversSkillFile reports whether the copy at path has the SKILL.md that sync
// would write for skill now, with the name prefixed naming gives it.
func deliversSkillFile(skill ResolvedTargetSkill, path string) bool {
	want, err := deliveredSkillContent(skill)
	if err != nil {
		return false
	}
	got, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
	return err == nil && string(got) == want
}

func deliveredSkillContent(skill ResolvedTargetSkill) (string, error) {
	source, err := os.ReadFile(filepath.Join(skill.Skill.SourcePath, "SKILL.md"))
	if err != nil {
		return "", err
	}
	if name := skill.CopyName(); name != "" {
		return utils.WithFrontmatterValue(string(source), "name", name)
	}
	return string(source), nil
}

func localTargetOptions(owned targetOwnership) discoverOptions {
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(owned.targetPath, nil)}
	root := utils.ResolveSymlink(owned.targetPath)
	hidden := hiddenTargetDir(owned.manifest)
	// Only top-level entries have ownership records. Skip managed trees
	// before discovery reads and lints the same skills for every target.
	prune := func(path string) bool {
		return hidden(path) || (filepath.Dir(path) == root && !owned.isLocal(filepath.Base(path)))
	}
	return discoverOptions{walk: walk, collectContext: true, pruneDir: prune}
}

func localTargetSkills(owned targetOwnership) []DiscoveredSkill {
	found, _, _, err := discoverSourceSkillsInternal(owned.targetPath, localTargetOptions(owned))
	if err != nil {
		return nil
	}
	local := found[:0]
	for _, s := range found {
		// Skills nested in a copy came along with it and have entries of their own.
		if top, _, nested := strings.Cut(s.RelPath, "/"); nested && owned.kept[top] {
			continue
		}
		s.Local = true
		s.Targets = nil // the tool already reads the folder regardless of routing
		local = append(local, s)
	}
	return local
}

// folderSkills lists every skill a target folder holds with skills off: links
// into the source that another target sharing the folder keeps, copies left
// from copy mode, and local skills, edited copies included. None of it is
// synced for this target, but the tool loads it all.
func folderSkills(targetPath, sourcePath string, discovered []DiscoveredSkill, ignorePatterns []string) []DiscoveredSkill {
	if targetPath == "" || sourcePath == "" {
		return nil
	}
	info, err := os.Stat(targetPath)
	if err != nil || !info.IsDir() {
		return nil
	}
	absSource, err := filepath.Abs(sourcePath)
	if err != nil {
		return nil
	}
	// The whole folder links to the source (symlink mode kept by another target).
	if utils.ResolveSymlink(targetPath) == utils.ResolveSymlink(absSource) {
		return discovered
	}
	m, err := ReadManifest(targetPath)
	if err != nil {
		m = &Manifest{} // nothing says whose an entry is
	}
	byPath := sourceSkillPaths(absSource, discovered)
	fromSource := map[string]bool{} // links that are not local, by name
	linked := map[string]bool{}     // source skills with a link, by RelPath
	var skills []DiscoveredSkill
	entries, _ := os.ReadDir(targetPath)
	for _, e := range entries {
		path := filepath.Join(targetPath, e.Name())
		if !utils.IsLinkMode(path, e.Type()) {
			continue
		}
		dest, err := utils.ResolveLinkTarget(path)
		if err != nil {
			continue
		}
		skill, ok := byPath[skillPathKey(dest)]
		if !ok {
			skill, ok = byPath[skillPathKey(sourcewalk.Canonical(dest))]
		}
		fromSource[e.Name()] = ok || m.OwnsLink(e.Name(), path, absSource)
		if !ok {
			continue
		}
		linked[skill.RelPath] = true
		skill.entryName = e.Name()
		skills = append(skills, skill)
	}
	// The rest: copies, local skills and links to skills outside the source.
	root := utils.ResolveSymlink(targetPath)
	hidden := hiddenTargetDir(m)
	found, _, _, err := discoverSourceSkillsInternal(targetPath, discoverOptions{
		walk:           sourcewalk.Options{Follow: sourcewalk.NewFollow(targetPath, nil)},
		collectContext: true,
		pruneDir: func(path string) bool {
			return hidden(path) || (filepath.Dir(path) == root && fromSource[filepath.Base(path)])
		},
	})
	if err != nil {
		return skills
	}
	for _, s := range found {
		top, inner, nested := strings.Cut(s.RelPath, "/")
		path := filepath.Join(targetPath, top)
		if !recordedCopy(m, top) || utils.IsSymlinkOrJunction(path) {
			s.Local = true
		} else {
			made := ResolvedTargetSkill{TargetName: top, Naming: m.Naming[top]}
			origin := m.Origins[top]
			if nested { // came along with the copy, under its own name
				made, origin = ResolvedTargetSkill{}, origin+"/"+inner
			}
			// As for a target with skills on, a copy with the SKILL.md that sync
			// delivers is not hashed. Beside a link to the same skill it is, or
			// the two could not be told apart.
			var known bool
			made.Skill, known = byPath[skillPathKey(filepath.Join(absSource, origin))]
			delivered := known && !linked[origin] && deliversSkillFile(made, s.SourcePath)
			s.Local = !delivered && m.KeepCopy(top, path, ignorePatterns)
		}
		s.Targets = nil
		skills = append(skills, s)
	}
	return skills
}

// Relative links use the physical source root. Keep the logical tail so
// two aliases of the same checkout remain distinct.
func sourceSkillPaths(root string, skills []DiscoveredSkill) map[string]DiscoveredSkill {
	realRoot := sourcewalk.Canonical(root)
	paths := make(map[string]DiscoveredSkill, len(skills))
	for _, s := range skills {
		paths[skillPathKey(filepath.Join(root, s.RelPath))] = s
		paths[skillPathKey(filepath.Join(realRoot, s.RelPath))] = s
	}
	return paths
}

func skillPathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

// hiddenTargetDir prunes the hidden folders of a target folder: agents skip them
// when they load skills, and other tools keep things there that are not loaded,
// such as the old copies Claude Code sets aside in .trash. Kept are the entries
// skillshare manages (a source .system/x synced as .system__x) and the .system
// folder of built-in skills Codex installs in ~/.codex/skills, which Codex loads
// as a skills root of its own.
func hiddenTargetDir(m *Manifest) func(path string) bool {
	return func(path string) bool {
		name := filepath.Base(path)
		if name == ".system" {
			if _, err := os.Stat(filepath.Join(path, codexSystemSkillsMarker)); err == nil {
				return false
			}
		}
		return m.SkipsHidden(name)
	}
}

// codexSystemSkillsMarker is the file Codex writes into the .system folder it
// installs its built-in skills in.
const codexSystemSkillsMarker = ".codex-system-skills.marker"
