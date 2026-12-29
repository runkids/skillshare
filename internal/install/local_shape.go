package install

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/sourcewalk"
)

// Layouts an install records in MetadataEntry.Layout.
const (
	// LayoutSkillFile: only SKILL.md was copied. The dashboard installs the
	// root of a directory that also holds child skills this way.
	LayoutSkillFile = "skill-file"
	// LayoutDirectory: the whole source directory was copied, as
	// `install <path>` does.
	LayoutDirectory = "directory"
	// LayoutOwnFiles: the directory was copied without the skills nested in
	// it, which install on their own, as when one skill is picked from a folder.
	LayoutOwnFiles = "own-files"
)

// IsLocalSource reports whether e was installed from a folder on this machine,
// or from one skill or agent inside it.
func (e *MetadataEntry) IsLocalSource() bool {
	return e != nil && (e.Type == "local" || e.Type == "local-subdir")
}

// RecordedLocalPath returns the absolute path of a recorded local source. A
// relative one resolves against baseDir, not the current directory: project
// mode records sources as typed, relative to the project root. It returns false
// for any other source, or a relative one when baseDir is empty.
func RecordedLocalPath(raw, baseDir string) (string, bool) {
	source, err := ParseSource(raw)
	if err != nil || source.Type != SourceTypeLocalPath {
		return "", false
	}
	if filepath.IsAbs(raw) || strings.HasPrefix(raw, "~") {
		return source.Path, true
	}
	if baseDir == "" {
		return "", false
	}
	return filepath.Join(baseDir, raw), true
}

// CopiesSkillFileOnly reports whether a local install copies only SKILL.md
// from its source. source holds the current hashes of the source directory.
//
// The recorded layout decides. Entries written before the layout was recorded
// fall back to the recorded files: exactly SKILL.md, from a source that holds
// child skills. Anything else copied the whole directory, and updating it as
// SKILL.md alone would delete files.
func CopiesSkillFileOnly(entry *MetadataEntry, source map[string]string) bool {
	if entry.Layout != "" {
		return entry.Layout == LayoutSkillFile
	}
	if entry.leavesOutNestedSkills() {
		return false // a child skill, never the collection's root
	}
	if _, ok := entry.FileHashes["SKILL.md"]; !ok || len(entry.FileHashes) != 1 {
		return false
	}
	for rel := range source {
		if strings.HasSuffix(rel, "/SKILL.md") {
			return true
		}
	}
	return false
}

// discoveredLayout returns the layout a discovery install of skill
// records for local paths and Git sources.
func discoveredLayout(discovery *DiscoveryResult, skill SkillInfo) string {
	if discovery.Source == nil || (discovery.Source.Type != SourceTypeLocalPath && !discovery.Source.IsGit()) {
		return ""
	}
	excludes := descendantSkillPaths(discovery, skill)
	switch {
	case excludes == nil:
		return LayoutDirectory
	case skill.Path == "." && !discovery.Source.HasSubdir():
		return LayoutSkillFile
	}
	return LayoutOwnFiles
}

// leavesOutNestedSkills reports whether e is a local install that copied its
// source without the skills nested in it. Before LayoutOwnFiles existed, such
// a pick recorded no layout.
func (e *MetadataEntry) leavesOutNestedSkills() bool {
	return e != nil && (e.Layout == LayoutOwnFiles || e.Layout == "" && e.Type == "local-subdir")
}

// LocalInstallFiles narrows source, the current hashes of the directory e was
// installed from, to the files an update of e copies.
func (e *MetadataEntry) LocalInstallFiles(source map[string]string) map[string]string {
	if CopiesSkillFileOnly(e, source) {
		if hash, ok := source["SKILL.md"]; ok {
			return map[string]string{"SKILL.md": hash}
		}
		return map[string]string{}
	}
	if !e.leavesOutNestedSkills() {
		return source
	}
	hasSkill := func(dir string) bool {
		_, ok := source[path.Join(dir, "SKILL.md")]
		return ok
	}
	files := maps.Clone(source)
	for rel := range source {
		dir, ok := strings.CutSuffix(rel, "/SKILL.md")
		if ok && !skillDependencyPath(dir, hasSkill) && !recordsFilesUnder(e.FileHashes, dir) {
			maps.DeleteFunc(files, func(f, _ string) bool { return strings.HasPrefix(f, dir+"/") })
		}
	}
	return files
}

// installsSkill reports whether copying dir whole installs a skill: dir is one,
// or holds some where sync finds them. Without this check a mistyped path copies
// private files into the source, and the next push uploads them.
//
// Tool folders such as .claude do not count: sync skips them, and a private
// folder can hold copies synced to its tools. That includes .agents/skills,
// which the search falls back to.
// Links that leave dir do count, because the copy includes what they lead to.
func installsSkill(dir string) bool {
	if skillFileExists(dir) {
		return true
	}
	anywhere := filepath.VolumeName(dir) + string(filepath.Separator)
	return slices.ContainsFunc(discoverSkillsIn(dir, anywhere, true), func(s SkillInfo) bool {
		return !strings.HasPrefix(s.Path, ".agents/skills/")
	})
}

// isSkillFileOnlyLocalInstall reports whether the local skill at destPath
// was installed as its SKILL.md alone, so an update keeps that shape.
func isSkillFileOnlyLocalInstall(source *Source, destPath, sourceDir string) bool {
	if source.Type != SourceTypeLocalPath {
		return false
	}
	entry := recordedEntry(destPath, sourceDir)
	if entry == nil {
		return false
	}
	if entry.Layout != "" {
		return entry.Layout == LayoutSkillFile
	}
	if len(entry.FileHashes) == 0 {
		return false
	}
	hashes, err := ComputeFileHashes(sourcewalk.Canonical(source.Path))
	if err != nil {
		return false
	}
	return CopiesSkillFileOnly(entry, hashes)
}
