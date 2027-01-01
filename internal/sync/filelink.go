package sync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/projectdir"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// FileLinkFallbackWarning is reported when a mode that links single files
// syncs copies instead.
const FileLinkFallbackWarning = "file links need Windows Developer Mode; copying instead"

// canCreateFileLink reports whether this system can create symlinks to files.
// Windows junctions only work for directories, so without Developer Mode file
// link modes fall back to copy. A variable so tests can simulate that.
var canCreateFileLink = platformCanCreateFileLink

// CanCreateFileLink reports whether this system can create symlinks to files
// (false on Windows without Developer Mode). The probe runs once.
func CanCreateFileLink() bool { return canCreateFileLink() }

// SetFileLinksForTest overrides whether file links can be created and returns
// a func that restores the probe. Only for tests in other packages.
func SetFileLinksForTest(ok bool) (restore func()) {
	prev := canCreateFileLink
	canCreateFileLink = func() bool { return ok }
	return func() { canCreateFileLink = prev }
}

// EffectiveAgentMode returns the mode agents actually sync with. Merge links
// each agent file, so it copies when file links are unavailable; symlink mode
// links the whole directory and is unaffected.
func EffectiveAgentMode(mode string) string {
	m := EffectiveMode(mode)
	if m == "merge" && !canCreateFileLink() {
		return "copy"
	}
	return m
}

// ExtraTargetMode returns the mode an extras target actually syncs with.
// Merge links each file, and symlink mode of a single-file extra links that
// file, so both copy when file links are unavailable. Symlink mode of a
// directory extra links the directory and is unaffected.
func ExtraTargetMode(mode string, singleFile bool) string {
	m := EffectiveMode(mode)
	if !canCreateFileLink() && (m == "merge" || (singleFile && m == "symlink")) {
		return "copy"
	}
	return m
}

// copyTracker records files copied in place of file links in the target's
// manifest, so later syncs can tell them from the user's own files. A tracked
// file that still matches its recorded hash belongs to skillshare and may be
// updated, relinked, or pruned; an edited one is left alone.
type copyTracker struct {
	dir     string
	m       *Manifest
	changed bool

	sourceFiles map[string][]string // files of other extras' source folders, for heldByOther
}

func loadCopyTracker(dir string) *copyTracker {
	m, err := ReadManifest(dir)
	if err != nil {
		m = &Manifest{Managed: make(map[string]string), Mtimes: make(map[string]int64)}
	}
	return &copyTracker{dir: dir, m: m}
}

// tracks reports whether rel is recorded as a copy, edited since or not.
func (t *copyTracker) tracks(rel string) bool {
	_, ok := t.m.Managed[filepath.ToSlash(rel)]
	return ok
}

func differOnlyInCase(a, b string) bool { return a != b && strings.EqualFold(a, b) }

// oneFile reports whether names a and b in dir differ only in case and the disk
// takes both for one file.
func oneFile(dir, a, b string) bool {
	if !differOnlyInCase(a, b) {
		return false
	}
	infoA, errA := os.Lstat(filepath.Join(dir, a))
	infoB, errB := os.Lstat(filepath.Join(dir, b))
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// caseVariants returns a func that finds the name in names that differs from rel
// only in case and that the disk takes for the same file in dir, or "".
func caseVariants(dir string, names map[string]bool) func(rel string) string {
	folded := make(map[string][]string, len(names))
	for name := range names {
		folded[strings.ToLower(name)] = append(folded[strings.ToLower(name)], name)
	}
	return func(rel string) string {
		for _, name := range folded[strings.ToLower(rel)] {
			if oneFile(dir, rel, name) {
				return name
			}
		}
		return ""
	}
}

// AgentNameOf returns the name of the agent that the file name in targetDir is
// for. The two differ after a rename that only changes case, on a disk that takes
// both names for one file.
func AgentNameOf(targetDir, name string, agents []resource.DiscoveredResource) string {
	for _, a := range agents {
		if a.FlatName == name {
			return name
		}
	}
	for _, a := range agents {
		if oneFile(targetDir, name, a.FlatName) {
			return a.FlatName
		}
	}
	return name
}

// followCaseRenames gives the copy of an agent whose name only changed case its
// new name, in the record and, unless readOnly, on the disk. Where the disk takes
// both names for one file, the copy would otherwise look like the user's under
// the new name and like a leftover under the old.
func (t *copyTracker) followCaseRenames(agents []resource.DiscoveredResource, outputExt string, readOnly bool) {
	expected := make(map[string]bool, len(agents))
	for _, a := range agents {
		expected[ApplyOutputExt(a.FlatName, outputExt)] = true
	}
	t.followNames(expected, "", readOnly)
}

// followNames is followCaseRenames for the names in expected, which the extra at
// sourceDir delivers, or agents when sourceDir is "". What others made stays.
func (t *copyTracker) followNames(expected map[string]bool, sourceDir string, readOnly bool) {
	variant := caseVariants(t.dir, expected)
	for _, key := range slices.Collect(maps.Keys(t.m.Managed)) {
		rel := filepath.FromSlash(key)
		if expected[rel] || !t.mayBeFrom(key, sourceDir) {
			continue
		}
		name := variant(rel)
		newKey := filepath.ToSlash(name)
		if _, taken := t.m.Managed[newKey]; name == "" || taken {
			continue
		}
		if !readOnly {
			if err := os.Rename(filepath.Join(t.dir, rel), filepath.Join(t.dir, name)); err != nil {
				continue // the sync reports a folder it cannot write to
			}
		}
		for _, m := range []map[string]string{t.m.Managed, t.m.Sources, t.m.SourceDirs, t.m.Origins} {
			if v, ok := m[key]; ok {
				m[newKey] = v
			}
		}
		t.forget(rel)
	}
}

// movedFrom maps the unedited copies whose recorded source folder is gone, but was
// where sourceDir is now, seen from the target folder, to that recorded folder:
// the project moved, or the target folder was copied from one that is gone too.
func (t *copyTracker) movedFrom(sourceDir string) map[string]string {
	moved := make(map[string]string)
	root := utils.ResolveExisting(t.dir)
	for dir, rel := range t.m.RelativeDirs {
		if sameExtraSource(dir, sourceDir) || !sameExtraSource(filepath.Join(root, filepath.FromSlash(rel)), sourceDir) {
			continue
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			continue
		}
		for key, d := range t.m.SourceDirs {
			if name := filepath.FromSlash(key); d == dir && t.owns(name) {
				moved[name] = dir
			}
		}
	}
	return moved
}

// recordRelative remembers how the target folder reaches the extra's source folder.
func (t *copyTracker) recordRelative(sourceDir string) {
	rel, err := filepath.Rel(utils.ResolveExisting(t.dir), utils.ResolveExisting(sourceDir))
	if err != nil {
		return
	}
	rel = filepath.ToSlash(rel)
	checked := make(map[string]bool)
	for _, dir := range t.m.SourceDirs {
		if checked[dir] || t.m.RelativeDirs[dir] == rel {
			continue
		}
		checked[dir] = true
		if !sameExtraSource(dir, sourceDir) {
			continue
		}
		if t.m.RelativeDirs == nil {
			t.m.RelativeDirs = make(map[string]string)
		}
		t.m.RelativeDirs[dir] = rel
		t.changed = true
	}
}

// sameExtraSource reports whether the recorded folder dir is the source folder of
// the extra at sourceDir, also from before the project folder was renamed from
// .skillshare to skillshare.
func sameExtraSource(dir, sourceDir string) bool {
	if dir == sourceDir || sourceDir != "" && utils.SameDir(dir, sourceDir) {
		return true
	}
	old := projectdir.BeforeMove(sourceDir)
	return old != "" && utils.PathsEqual(utils.ResolveExisting(dir), utils.ResolveExisting(old))
}

// mayBeFrom reports whether the extra at sourceDir, or agents when it is "", can
// have made the copy key. Older versions did not record who made it.
func (t *copyTracker) mayBeFrom(key, sourceDir string) bool {
	if dir := t.m.SourceDirs[key]; dir != "" {
		return sameExtraSource(dir, sourceDir)
	}
	return sourceDir == "" || t.m.Origins[key] == ""
}

// finish saves what an agent sync recorded, also when the sync failed: a copy
// already made but not recorded would pass for the user's own from then on.
func (t *copyTracker) finish(agents []resource.DiscoveredResource, dryRun bool, result **AgentSyncResult, err *error) {
	if dryRun {
		return
	}
	t.recordOrigins(agents, "")
	if saveErr := t.save(); saveErr != nil {
		*result = nil
		*err = errors.Join(*err, fmt.Errorf("failed to update agent manifest: %w", saveErr))
	}
}

// owns reports whether rel is a tracked copy the user has not edited. A link is
// not a copy, even to a file with the same content.
func (t *copyTracker) owns(rel string) bool {
	path := filepath.Join(t.dir, rel)
	sum, ok := t.m.Managed[filepath.ToSlash(rel)]
	if !ok || utils.IsSymlinkOrJunction(path) {
		return false
	}
	h, err := utils.FileHash(path)
	return err == nil && h == sum
}

// record tracks rel as copied. sourceDir is the source folder of the extra
// that converted or copied it, or "" for an agent.
func (t *copyTracker) record(rel, sourceDir string) {
	key := filepath.ToSlash(rel)
	if t.m.SourceDirs[key] != sourceDir {
		delete(t.m.Sources, key)
		t.recordSourceDir(key, sourceDir)
	}
	if h, err := utils.FileHash(filepath.Join(t.dir, rel)); err == nil && t.m.Managed[key] != h {
		t.m.Managed[key] = h
		delete(t.m.Sources, key)
		t.changed = true
	}
}

// recordSource remembers which source content rel was converted from, so
// status can tell a stale extension output from a current one without
// running the extension.
func (t *copyTracker) recordSource(rel, srcPath string) {
	key := filepath.ToSlash(rel)
	h, err := utils.FileHash(srcPath)
	if err != nil || t.m.Sources[key] == h {
		return
	}
	if t.m.Sources == nil {
		t.m.Sources = make(map[string]string)
	}
	t.m.Sources[key] = h
	t.changed = true
}

// recordSourceDir remembers which extra's source folder an output came from, so
// a merge extra sharing the folder can tell it from its own.
func (t *copyTracker) recordSourceDir(key, sourceDir string) {
	t.changed = true
	if sourceDir == "" {
		delete(t.m.SourceDirs, key)
		return
	}
	delete(t.m.Origins, key)
	if t.m.SourceDirs == nil {
		t.m.SourceDirs = make(map[string]string)
	}
	t.m.SourceDirs[key] = sourceDir
}

// convertedMatches requires both the output and its source to match
// their recorded fingerprints. Plain copies have no source fingerprint.
func (t *copyTracker) convertedMatches(rel, srcPath string) bool {
	sum, ok := t.m.Sources[filepath.ToSlash(rel)]
	if !ok || !t.owns(rel) {
		return false
	}
	h, err := utils.FileHash(srcPath)
	return err == nil && h == sum
}

// ConvertedFileMatches returns a func that tells whether the converted file rel
// in targetDir and its source are both unchanged since sync. When they are not,
// recorded says that sync wrote or found the output before, so only --force
// writes it; otherwise a sync may find it current. The manifest is read once, here.
func ConvertedFileMatches(targetDir string) func(rel, srcPath string) (current, recorded bool) {
	copies := loadCopyTracker(targetDir)
	return func(rel, srcPath string) (current, recorded bool) {
		_, recorded = copies.m.Sources[filepath.ToSlash(rel)]
		return copies.convertedMatches(rel, srcPath), recorded
	}
}

// ReplacesExtraCopy returns a func that tells whether sync replaces the regular
// file rel in target, whose path is resolved and which gets files of sourceDir,
// without --force. Merge mode records the copies it makes where file links are
// unavailable, and a conversion replaces those too; in copy mode a file that
// differs may be the user's own. The manifest is read once, here.
func ReplacesExtraCopy(target config.ExtraTargetConfig, sourceDir string, files []string) func(rel string) bool {
	if target.Extension != "" {
		copies := loadCopyTracker(target.Path)
		return func(rel string) bool { return copies.freeLinkCopy(rel, sourceDir) }
	}
	if EffectiveMode(target.EffectiveMode()) != "merge" {
		return func(string) bool { return false }
	}
	copies := loadCopyTracker(target.Path)
	copies.followNames(extraOutputs(files, target.Flatten, ""), sourceDir, true)
	return copies.owns
}

func (t *copyTracker) forget(rel string) {
	key := filepath.ToSlash(rel)
	if _, ok := t.m.Managed[key]; ok {
		delete(t.m.Managed, key)
		t.changed = true
	}
	if _, ok := t.m.Sources[key]; ok {
		delete(t.m.Sources, key)
		t.changed = true
	}
	if _, ok := t.m.SourceDirs[key]; ok {
		delete(t.m.SourceDirs, key)
		t.changed = true
	}
	if _, ok := t.m.Origins[key]; ok {
		delete(t.m.Origins, key)
		t.changed = true
	}
}

// recordOrigins remembers where in the source each agent's copy came from. The
// flat name does not tell: a__b.md is the agent a__b or b of the folder a.
func (t *copyTracker) recordOrigins(agents []resource.DiscoveredResource, outputExt string) {
	origins := make(map[string]string)
	for _, a := range agents {
		if name := ApplyOutputExt(a.FlatName, outputExt); t.m.Managed[name] != "" && t.m.SourceDirs[name] == "" {
			origins[name] = filepath.ToSlash(a.RelPath) // of two with one name, the last is the copy
		}
	}
	for name, origin := range origins {
		if t.m.Origins[name] == origin {
			continue
		}
		if t.m.Origins == nil {
			t.m.Origins = make(map[string]string)
		}
		t.m.Origins[name] = origin
		t.changed = true
	}
}

// keepOtherExtraOutputs protects what other extras put in a shared target.
// Agents pass an empty sourceDir because they own no extra outputs.
func (t *copyTracker) keepOtherExtraOutputs(expected map[string]bool, sourceDir string) {
	own := map[string]bool{sourceDir: true}
	for key, dir := range t.m.SourceDirs {
		same, known := own[dir]
		if !known {
			// A project opened through a link spells its source another way.
			same = sourceDir != "" && sameExtraSource(dir, sourceDir)
			own[dir] = same
		}
		if !same {
			expected[filepath.FromSlash(key)] = true
		}
	}
}

// heldByOther reports whether rel is an agent's copy, was converted by another
// extra, or was copied from another extra's source that still has it. Such a copy stays with
// its maker, as a link would, when this extra has the same content for it.
func (t *copyTracker) heldByOther(rel, sourceDir string) bool {
	key := filepath.ToSlash(rel)
	if t.m.Origins[key] != "" {
		return true
	}
	dir := t.m.SourceDirs[key]
	if dir == "" || sameExtraSource(dir, sourceDir) {
		return false
	}
	if _, converted := t.m.Sources[key]; converted {
		return true
	}
	return t.inSource(rel, dir, true)
}

// freeLinkCopy reports whether rel is an unedited copy made in place of an
// extra's link, and no other extra still delivers it. The extra at sourceDir may
// replace it with a converted file, as it would replace the link.
func (t *copyTracker) freeLinkCopy(rel, sourceDir string) bool {
	key := filepath.ToSlash(rel)
	_, converted := t.m.Sources[key]
	dir := t.m.SourceDirs[key]
	if converted || dir == "" || !t.owns(rel) {
		return false
	}
	if sameExtraSource(dir, sourceDir) {
		return true
	}
	// The source may be on a drive that is not connected, and this the only copy.
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	if folder, _ := keptFolderAt(filepath.Join(dir, rel)); folder != "" {
		return false
	}
	return !t.inSource(rel, dir, false) // also when its maker has not synced a change of it yet
}

// inSource reports whether the source folder dir still has a file that rel can be
// a copy of; with same, one in a subfolder must have the same content.
func (t *copyTracker) inSource(rel, dir string, same bool) bool {
	if info, err := os.Stat(filepath.Join(dir, rel)); err == nil && !info.IsDir() {
		return true
	}
	if filepath.Base(rel) != rel {
		return false
	}
	// With flatten, the file is in a subfolder of its source.
	files, known := t.sourceFiles[dir]
	if !known {
		files, _ = DiscoverExtraFiles(dir)
		if t.sourceFiles == nil {
			t.sourceFiles = make(map[string][]string)
		}
		t.sourceFiles[dir] = files
	}
	return slices.ContainsFunc(files, func(file string) bool {
		return filepath.Base(file) == rel && (!same || contentEqual(filepath.Join(dir, file), filepath.Join(t.dir, rel)))
	})
}

// linkCopiesFrom returns the copies made in place of links into sourceDir. One
// whose folder is now a link is left out: the file it leads to is not a copy.
func (t *copyTracker) linkCopiesFrom(sourceDir string) map[string]bool {
	copies := make(map[string]bool)
	root := utils.ResolveExisting(t.dir)
	for key, dir := range t.m.SourceDirs {
		if _, converted := t.m.Sources[key]; converted || !sameExtraSource(dir, sourceDir) {
			continue
		}
		rel := filepath.FromSlash(key)
		if parent := filepath.Dir(rel); utils.PathsEqual(utils.ResolveExisting(filepath.Join(t.dir, parent)), filepath.Join(root, parent)) {
			copies[rel] = true
		}
	}
	return copies
}

// pruneLinkCopies removes the copies made in place of links into sourcePath.
// Edited ones stay and are the user's from then on.
func pruneLinkCopies(targetPath, sourcePath string) (int, error) {
	copies := loadCopyTracker(targetPath)
	ours := copies.linkCopiesFrom(sourcePath)
	if len(ours) == 0 {
		return 0, nil
	}
	ours = withoutLinkedSources(ours, sourcePath, targetPath)
	keep := make(map[string]bool)
	for key := range copies.m.Managed {
		if rel := filepath.FromSlash(key); !ours[rel] {
			keep[rel] = true
		}
	}
	removed, err := copies.pruneOrphans(keep, nil, false)
	for _, rel := range removed {
		cleanEmptyParents(filepath.Dir(filepath.Join(targetPath, rel)), targetPath)
	}
	return len(removed), errors.Join(err, copies.save())
}

// pruneOrphans removes tracked copies whose name is not in expected, keeping
// edited ones, and forgets them. A copy that empty keeps stays tracked, so it is
// still skillshare's when its source is back. It returns the removed names.
func (t *copyTracker) pruneOrphans(expected map[string]bool, empty *EmptySources, dryRun bool) ([]string, error) {
	var removed []string
	var errs []error
	for key := range t.m.Managed {
		rel := filepath.FromSlash(key)
		if expected[rel] {
			continue
		}
		if t.owns(rel) {
			if empty.Keeps(rel) {
				continue
			}
			if !dryRun {
				if err := os.Remove(filepath.Join(t.dir, rel)); err != nil {
					errs = append(errs, fmt.Errorf("failed to remove orphaned copy %s: %w", rel, err))
					continue
				}
			}
			removed = append(removed, rel)
		}
		if !dryRun {
			t.forget(rel)
		}
	}
	return removed, errors.Join(errs...)
}

func (t *copyTracker) save() error {
	if !t.changed {
		return nil
	}
	if len(t.m.Managed) == 0 {
		return RemoveManifest(t.dir)
	}
	used := make(map[string]bool)
	for _, dir := range t.m.SourceDirs {
		used[dir] = true
	}
	maps.DeleteFunc(t.m.RelativeDirs, func(dir, _ string) bool { return !used[dir] })
	return WriteManifest(t.dir, t.m)
}

// AgentCopyActions returns a func that tells what an agent sync in mode does to
// agent's file in targetDir when that file is not a link: "" leaves it, as it
// already holds the source's content; "update" rewrites it; "relink" replaces a
// copy made while file links were unavailable with a link; "skip" keeps it as a
// local file unless sync is forced. The manifest is read once, here, so ask one
// func about all agents of a target.
func AgentCopyActions(mode, targetDir string, agents []resource.DiscoveredResource) func(agent resource.DiscoveredResource) string {
	mode = EffectiveMode(mode)
	var copies *copyTracker
	if mode == "merge" || mode == "copy" {
		copies = loadCopyTracker(targetDir)
		copies.followCaseRenames(agents, "", true)
	}
	return func(agent resource.DiscoveredResource) string {
		same := func() bool { return contentEqual(agent.AbsPath, filepath.Join(targetDir, agent.FlatName)) }
		switch {
		case mode == "copy": // takes over a file that already matches
			if !copies.tracks(agent.FlatName) && !same() {
				return "skip"
			}
		case mode != "merge" || !copies.owns(agent.FlatName):
			return "skip"
		case canCreateFileLink():
			return "relink"
		}
		if same() {
			return ""
		}
		return "update"
	}
}
