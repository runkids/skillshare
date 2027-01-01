package install

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// An update of a folder install, one that holds skills but is none itself,
// replaces the folder whole.

// NestedInstalls maps each folder that holds a separate install to why it
// cannot be updated, which would replace it whole.
func NestedInstalls(root string, store *MetadataStore, repos []string) map[string]*NestedSkillError {
	installs := make(map[string]*MetadataEntry)
	for _, rel := range repos {
		installs[rel] = &MetadataEntry{Tracked: true}
	}
	for _, key := range store.List() {
		rel := KeyToRelPath(key, store.Get(key))
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && info.IsDir() {
			installs[rel] = store.Get(key)
		}
	}
	nested := make(map[string]*NestedSkillError)
	for _, rel := range slices.Sorted(maps.Keys(installs)) {
		for dir := path.Dir(rel); dir != "." && dir != "/" && nested[dir] == nil; dir = path.Dir(dir) {
			nested[dir] = &NestedSkillError{Parent: dir, Child: rel, Bundle: installs[rel].Bundle, Tracked: installs[rel].Tracked}
		}
	}
	return nested
}

// IsFolderInstall reports whether entry records dir as a folder of skills. The
// fetch that a repository's skills share does not know folders.
func IsFolderInstall(dir string, entry *MetadataEntry) bool {
	return entry != nil && entry.FileHashes["SKILL.md"] == "" && !skillFileExists(dir)
}

// FolderKeptError reports a folder install that an update of everything left as
// it is. That is a skip, not a failure.
type FolderKeptError struct {
	Reason string
	Advice string // what to do about it; may be empty
}

func (e *FolderKeptError) Error() string {
	if e.Advice == "" {
		return e.Reason
	}
	return e.Reason + "; " + e.Advice
}

// checkUpdateAll returns a FolderKeptError when opts is an update of everything
// that should not replace the folder install at destPath with newVersion.
func (opts InstallOptions) checkUpdateAll(destPath, newVersion string, entry *MetadataEntry) error {
	if !opts.UpdateAll {
		return nil
	}
	if entry == nil {
		entry = recordedEntry(destPath, opts.SourceDir)
	}
	if !IsFolderInstall(destPath, entry) {
		return nil
	}
	rel, err := filepath.Rel(opts.SourceDir, destPath)
	if err != nil {
		return err
	}
	if reason, advice := FolderInstallChanged(filepath.ToSlash(rel), destPath, newVersion, entry, opts.SourceFollow, opts.UpdateName, opts.UpdateScopeFlag); reason != "" {
		return &FolderKeptError{Reason: reason, Advice: advice}
	}
	return nil
}

// AddedToFolderError reports something in a folder install that did not come
// from it, which replacing the folder would delete.
type AddedToFolderError struct {
	Folder, Added string // slash paths in the skills source
	unlisted      bool   // an old record lists no files, so Added may be from the install
}

func (e *AddedToFolderError) Error() string {
	return fmt.Sprintf("cannot replace %q: contains %q, %s; move that out of %q first", e.Folder, e.Added, e.reason(), e.Folder)
}

func (e *AddedToFolderError) reason() string {
	if e.unlisted {
		return "which its source does not have and an old install record cannot tell from yours"
	}
	return "which it was not installed with"
}

// CheckFolderAdditions returns an AddedToFolderError when dir, installed as
// rel, holds a skill, a Git repository or a link to a folder that was added
// since. An old record that lists no files is judged by those of newVersion,
// the folder that would replace dir. A skill's own folder is not checked, nor
// one that is gone.
func CheckFolderAdditions(rel, dir, newVersion string, entry *MetadataEntry, follow *sourcewalk.Follow) error {
	if _, err := os.Stat(dir); err != nil || skillFileExists(dir) {
		return nil
	}
	_, err := checkFolderAdditions(rel, dir, newVersion, entry, follow)
	return folderRefusal(rel, err)
}

// folderRefusal names the folder in an error that does not name it yet.
func folderRefusal(rel string, err error) error {
	switch err.(type) {
	case nil, *AddedToFolderError, *NestedSkillError:
		return err
	}
	return fmt.Errorf("cannot replace %q: %w", rel, err)
}

var (
	errSkillFileGone = errors.New("the new version has no SKILL.md; kept the installed skill")
	// Update reads the text as a skill deleted upstream, like subdirMissingError.
	// A local folder without its SKILL.md may only be unmounted, so it is not.
	errSkillFileGoneUpstream = errors.New("the skill's SKILL.md does not exist in repository; kept the installed skill")
)

// CheckUpdate returns the error with which an update from source would refuse
// to replace the install at destPath, for a dry run. It finds what can be told
// without a fetch, in the order the update does. source is nil when the record
// names none that can be read.
func (opts InstallOptions) CheckUpdate(source *Source, destPath string, entry *MetadataEntry) error {
	if _, err := os.Stat(destPath); err == nil && !skillFileExists(destPath) {
		if err := opts.checkReplacement(destPath); err != nil {
			return err
		}
	}
	newVersion := ""
	if source != nil && source.Type == SourceTypeLocalPath {
		newVersion = source.Path
		if err := checkLocalSource(newVersion); err != nil {
			return err
		}
		if skillFileExists(destPath) && !skillFileExists(newVersion) {
			return errSkillFileGone
		}
	}
	if skillFileExists(destPath) {
		return nil
	}
	rel, err := filepath.Rel(opts.SourceDir, destPath)
	if err != nil {
		return err
	}
	if opts.MergeBase != nil {
		return checkMergeAdditions(filepath.ToSlash(rel), destPath, entry)
	}
	return CheckFolderAdditions(filepath.ToSlash(rel), destPath, newVersion, entry, opts.SourceFollow)
}

// checkMergeAdditions is CheckFolderAdditions for a merge, which keeps what was
// added as files, but no Git repository or link.
func checkMergeAdditions(rel, dir string, entry *MetadataEntry) error {
	if skillFileExists(dir) {
		return nil
	}
	return folderRefusal(rel, checkAddedRepoOrLink(rel, dir, entry.FileHashes))
}

// checkFolderAdditions also returns the hashes of the files in dir.
func checkFolderAdditions(rel, dir, newVersion string, entry *MetadataEntry, follow *sourcewalk.Follow) (map[string]string, error) {
	installed, err := ComputeFileHashes(dir, follow)
	if err != nil {
		return nil, fmt.Errorf("it cannot be read: %w; fix that or move it out first", err)
	}
	var recorded map[string]string
	if entry != nil {
		recorded = entry.FileHashes
	}
	unlisted := len(recorded) == 0
	if unlisted {
		if info, err := os.Stat(newVersion); err != nil || !info.IsDir() {
			return installed, nil // the update reports it
		}
		if recorded, err = ComputeFileHashes(newVersion); err != nil {
			return nil, fmt.Errorf("its source cannot be read: %w", err)
		}
	}
	// First, so that a repository is named and not a skill in it.
	if err := checkAddedRepoOrLink(rel, dir, recorded); err != nil {
		return nil, err
	}
	for _, skill := range skillsIn(installed) {
		if _, ok := recorded[path.Join(skill, "SKILL.md")]; !ok {
			return nil, &AddedToFolderError{Folder: rel, Added: path.Join(rel, skill), unlisted: unlisted}
		}
	}
	return installed, nil
}

// FolderInstallChanged says why an update of everything should not replace the
// folder install at dir with what source has now: it would delete something
// added since or a skill the source lost, or bring back a skill that was taken
// out. It returns "" when none of that is so, and otherwise advice on what to do.
// source is empty when it takes a fetch to know what the source has; what depends
// on that is then left out. named spells rel for the update command in the
// advice; nil leaves it as it is.
func FolderInstallChanged(rel, dir, source string, entry *MetadataEntry, follow *sourcewalk.Follow, named func(rel string) string, scopeFlag string) (reason, advice string) {
	installed, err := checkFolderAdditions(rel, dir, source, entry, follow)
	if added, ok := err.(*AddedToFolderError); ok {
		return fmt.Sprintf("it contains %s, %s", added.Added, added.reason()),
			fmt.Sprintf("move that out of %s first to update the folder", rel)
	}
	if err != nil {
		return err.Error(), ""
	}
	force := ""
	if entry.hasRemoteFileHashes() && !maps.Equal(installed, entry.FileHashes) {
		force = " --force" // an update by name keeps local changes without it
	}
	again := func() string {
		name := rel
		if named != nil {
			name = named(rel)
		}
		return fmt.Sprintf("'skillshare update %s%s%s' replaces it with a fresh copy", name, force, scopeFlag)
	}
	if len(entry.FileHashes) == 0 {
		return "its install record does not list its files", again()
	}
	if len(skillsIn(entry.FileHashes)) == 0 {
		// Installed by mistake before install refused such a folder.
		return "it was installed without a skill", fmt.Sprintf("'skillshare uninstall %s%s' removes it", rel, scopeFlag)
	}

	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		return "", "" // the update reports it
	}
	if !holdsSkill(source) {
		return "its source has no skills", ""
	}
	var lost, takenOut []string
	for _, skill := range skillsIn(entry.FileHashes) {
		_, here := installed[path.Join(skill, "SKILL.md")]
		present := skillFileExists(filepath.Join(source, filepath.FromSlash(skill)))
		if here && !present {
			lost = append(lost, path.Join(rel, skill))
		} else if !here && present {
			takenOut = append(takenOut, path.Join(rel, skill))
		}
	}
	back, included := "", ", that skill included"
	if len(takenOut) == 1 {
		back = takenOut[0] + " was taken out of it"
	} else if len(takenOut) > 1 {
		back, included = strings.Join(takenOut, ", ")+" were taken out of it", ", those skills included"
	}
	if len(lost) == 0 {
		if back == "" {
			return "", ""
		}
		return back, again() + included
	}
	reason = "its source no longer has "
	advice = again() + ", without the skills the source no longer has"
	if skillFileExists(source) {
		reason = "its source is now one skill, which leaves out "
		advice = again() + ", without the skills it leaves out"
	}
	reason += strings.Join(lost, ", ")
	if back != "" {
		reason += "; " + back
		advice += " and with what was taken out of it"
	}
	return reason, advice
}

// checkAddedRepoOrLink returns the refusal for what addedRepoOrLink finds. A
// tracked repo gets the advice of a separate install: it cannot be moved.
func checkAddedRepoOrLink(rel, dir string, recorded map[string]string) error {
	added, err := addedRepoOrLink(utils.ResolveSymlink(dir), recorded)
	if err != nil {
		return fmt.Errorf("it cannot be read: %w; fix that or move it out first", err)
	}
	if added == "" {
		return nil
	}
	child := path.Join(rel, added)
	if IsTrackedCheckout(filepath.Join(dir, filepath.FromSlash(added))) {
		return &NestedSkillError{Parent: rel, Child: child, Tracked: true}
	}
	return &AddedToFolderError{Folder: rel, Added: child}
}

// skillsIn returns the folder of each SKILL.md in files, which are keyed by
// slash path as install records are, in order.
func skillsIn(files map[string]string) (skills []string) {
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		if path.Base(rel) == "SKILL.md" {
			skills = append(skills, path.Dir(rel))
		}
	}
	return skills
}

// addedRepoOrLink returns what to move out of dir when a Git repository or a
// link to a folder was added after the install, whose files are in recorded: the
// folder or link itself, or the .git inside a folder the install brought. An
// install copies no .git folder, only the .git file of a worktree or submodule,
// and copies linked folders as real ones.
func addedRepoOrLink(dir string, recorded map[string]string) (added string, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Name() == ".git" && recorded[rel] == "" {
			added = rel
			parent := path.Dir(rel)
			installed := func(file string) bool { return parent == "." || strings.HasPrefix(file, parent+"/") }
			if !slices.ContainsFunc(slices.Collect(maps.Keys(recorded)), installed) {
				added = parent
			}
		} else if !d.IsDir() && !d.Type().IsRegular() {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				added = rel
			}
		}
		if added != "" {
			return filepath.SkipAll
		}
		return nil
	})
	return added, err
}
