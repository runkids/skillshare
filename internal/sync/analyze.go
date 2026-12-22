package sync

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

// TargetSkills returns the skills a target actually loads, for analyze and
// context-cost reports.
//
// A symlink-mode target exposes the whole source folder, so every discovered
// skill counts, .skillignore'd ones included (pass a discovery that keeps them,
// such as DiscoverSourceSkillsForAnalyze). Any other mode gets the enabled
// skills its include/exclude and `targets:` filters let through, plus the
// skills that already live in the target folder without coming from the
// source (Local), which the tool loads just the same.
func TargetSkills(name string, target config.TargetConfig, defaultMode, sourcePath string, discovered []DiscoveredSkill) ([]DiscoveredSkill, error) {
	sc := target.SkillsConfig()
	if !sc.IsEnabled() {
		// Nothing is synced, but the tool still loads whatever the folder holds.
		return folderSkills(sc.Path, sourcePath, discovered), nil
	}
	mode := sc.Mode
	if mode == "" {
		mode = defaultMode
	}
	if mode == "symlink" {
		return discovered, nil
	}

	skills, err := SelectTargetSkills(discovered, name, sc)
	if err != nil {
		return nil, err
	}
	if mode == "copy" && config.EffectiveTargetNaming(sc.TargetNaming) == "prefixed" {
		resolved, err := ResolveTargetSkillsForTarget(name, sc, discovered)
		if err != nil {
			return nil, err
		}
		// Pending and blocked renames still have the legacy copy on disk.
		var legacy map[string]string
		if manifest, err := ReadManifest(sc.Path); err == nil {
			legacy = RenamedFrom(resolved.LegacyNames(mode, sc.Path, manifest))
		}
		copies := make(map[string]string)
		for _, entry := range resolved.Skills {
			if n := entry.CopyName(); n != "" && legacy[n] == "" {
				copies[entry.Skill.SourcePath] = n
			}
		}
		for i, skill := range skills {
			if n := copies[skill.SourcePath]; n != "" {
				skills[i] = renamedCopyContext(skill, n)
			}
		}
	}
	return append(skills, localTargetSkills(sc.Path, sourcePath)...), nil
}

// Reparse the rewrite because other fields can alias the name in YAML.
func renamedCopyContext(skill DiscoveredSkill, name string) DiscoveredSkill {
	content, err := os.ReadFile(filepath.Join(skill.SourcePath, "SKILL.md"))
	if err != nil {
		return skill
	}
	rewritten, err := utils.WithFrontmatterValue(string(content), "name", name)
	if err != nil {
		return skill
	}
	cost, _ := calcContextFromContent([]byte(rewritten))
	skill.DescChars, skill.DescTokens = cost.DescChars, cost.DescTokens
	return skill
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
	if name, ok := names[s.SourcePath]; ok {
		return name
	}
	return s.FlatName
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

// localTargetSkills finds skills that sit in targetPath as real folders but are
// not managed by skillshare: merge mode links source skills, so a real folder
// is local; copy mode records its copies in the manifest, so anything missing
// from it is local. Errors mean "nothing to report" — the target folder may
// not exist yet.
func localTargetSkills(targetPath, sourcePath string) []DiscoveredSkill {
	if targetPath == "" || sourcePath == "" {
		return nil
	}
	info, err := os.Stat(targetPath)
	if err != nil || !info.IsDir() || utils.ResolveSymlink(targetPath) == utils.ResolveSymlink(sourcePath) {
		return nil
	}
	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return nil
	}
	// filepath.Walk does not follow symlinks, so merge-mode links never yield a SKILL.md.
	found, _, _, err := discoverSourceSkillsInternal(targetPath, discoverOptions{collectContext: true, pruneDir: hiddenTargetDir(manifest)})
	if err != nil {
		return nil
	}
	var local []DiscoveredSkill
	for _, s := range found {
		top, _, _ := strings.Cut(s.RelPath, "/")
		if _, managed := manifest.Managed[s.RelPath]; managed {
			continue
		}
		if _, managed := manifest.Managed[top]; managed {
			continue
		}
		s.Local = true
		s.Targets = nil // a folder the tool already reads is loaded whatever its path implies
		local = append(local, s)
	}
	return local
}

// folderSkills lists every skill a target folder holds with skills off: links
// into the source that another target sharing the folder keeps, copies left
// from copy mode, and local skills. None of it is synced for this target, but
// the tool loads it all.
func folderSkills(targetPath, sourcePath string, discovered []DiscoveredSkill) []DiscoveredSkill {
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
	byFlat := make(map[string]DiscoveredSkill, len(discovered))
	for _, s := range discovered {
		byFlat[s.FlatName] = s
	}
	var skills []DiscoveredSkill
	entries, _ := os.ReadDir(targetPath)
	for _, e := range entries {
		path := filepath.Join(targetPath, e.Name())
		if e.Type()&os.ModeSymlink == 0 || !linksIntoSource(path, absSource) {
			continue
		}
		if s, ok := byFlat[e.Name()]; ok {
			skills = append(skills, s)
		}
	}
	// Real folders: copies and local skills alike (filepath.Walk skips the links above).
	managedSet := map[string]string{}
	m, err := ReadManifest(targetPath)
	if err == nil {
		managedSet = m.Managed
	}
	found, _, _, err := discoverSourceSkillsInternal(targetPath, discoverOptions{collectContext: true, pruneDir: hiddenTargetDir(m)})
	if err != nil {
		return skills
	}
	for _, s := range found {
		top, _, _ := strings.Cut(s.RelPath, "/")
		_, managed := managedSet[top]
		s.Local = !managed
		s.Targets = nil
		skills = append(skills, s)
	}
	return skills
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
