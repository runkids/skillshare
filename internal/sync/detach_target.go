package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// DetachOptions controls target removal independently of target configuration.
type DetachOptions struct {
	Source string
	DryRun bool
	Force  bool
}

// DetachReport lists target paths removed, restored as copies, and left in place.
// Removed includes links replaced by CopiedBack entries. Retained lists immediate
// target entries left untouched. A dry run predicts these operations; otherwise,
// on error the report contains only work completed before the failure.
type DetachReport struct {
	Removed    []string `json:"removed"`
	CopiedBack []string `json:"copiedBack"`
	Retained   []string `json:"retained"`
}

var removeTargetPath = os.Remove

// CopiesAlsoReadWarning names the targets, other than those leaving, whose
// tools also read folder, where a removed target left copies of synced skills
// that no longer follow the source; "" when none does. projectRoot is "" in
// global mode; a folder inside it is shown relative to it.
func CopiesAlsoReadWarning(targets map[string]config.TargetConfig, folder, projectRoot string, leaving map[string]bool) string {
	folder = filepath.Clean(config.ExpandPath(folder))
	readers := config.SkillsFolderReadBy(targets, folder, projectRoot, leaving)
	if len(readers) == 0 {
		return ""
	}
	shown := utils.FoldHomePath(folder)
	if rel, err := filepath.Rel(projectRoot, folder); projectRoot != "" && err == nil && !strings.HasPrefix(rel, "..") {
		shown = filepath.ToSlash(rel)
	}
	verb, who := "reads", readers[0]
	if len(readers) > 1 {
		verb, who = "read", "those tools"
	}
	return fmt.Sprintf("%s also %s %s, where the skills left behind no longer follow your source; delete them if %s should not load them",
		strings.Join(readers, ", "), verb, shown, who)
}

// ManagedCopies lists the entries in targetPath that its manifest records as
// copy-mode copies. Removing the target keeps them.
func ManagedCopies(targetPath string) []string {
	m, err := ReadManifest(targetPath)
	if err != nil {
		return nil
	}
	var names []string
	for name, value := range m.Managed {
		if value == manifestSymlink {
			continue
		}
		if _, err := os.Lstat(filepath.Join(targetPath, name)); err == nil {
			names = append(names, name)
		}
	}
	return names
}

// AgentDetach turns an agent folder's managed links into independent copies. The
// links stay until Apply, so a removal that fails leaves them as they were.
type AgentDetach struct {
	Report  DetachReport // what Apply does
	staging string       // folder holding the copies; "" when Apply has nothing to do
}

var ErrAgentsUnavailable = errors.New("agents source not available or empty")

// PrepareAgentDetach copies what the managed agent links in path lead to, so a
// copy that fails changes nothing. Call Discard when done, applied or not.
func PrepareAgentDetach(path string, opts DetachOptions) (*AgentDetach, error) {
	preview := opts
	preview.DryRun = true
	report, err := detachTarget(path, preview, true)
	if err != nil {
		return nil, err
	}
	if !opts.Force && len(report.Removed) > 0 && SourceUnavailable(opts.Source) {
		return nil, fmt.Errorf("%w: %s; --force removes the links without copies", ErrAgentsUnavailable, opts.Source)
	}
	d := &AgentDetach{Report: report}
	if opts.DryRun || len(report.Removed) == 0 {
		return d, nil
	}
	// Stage where Apply writes, so an unwritable place fails now: beside a
	// folder link, else inside the folder.
	dir := path
	if report.Removed[0] == path {
		dir = filepath.Dir(path)
	}
	if d.staging, err = os.MkdirTemp(dir, ".agents-*"); err != nil {
		return nil, err
	}
	for _, link := range report.CopiedBack {
		if err := copyDirectorySkipGit(link, filepath.Join(d.staging, filepath.Base(link))); err != nil {
			d.Discard()
			return nil, fmt.Errorf("restore %s: %w", link, err)
		}
	}
	return d, nil
}

// Apply puts each copy in its link's place and reports whether it changed any.
// A link already gone, as when a target sharing the folder applied first, is skipped.
func (d *AgentDetach) Apply() (changed bool, err error) {
	if d.staging == "" {
		return false, nil
	}
	for _, link := range d.Report.Removed {
		if !utils.IsSymlinkOrJunction(link) {
			continue
		}
		if err := removeTargetPath(link); err != nil {
			return changed, fmt.Errorf("remove %s: %w", link, err)
		}
		changed = true
		if !slices.Contains(d.Report.CopiedBack, link) {
			continue
		}
		if err := os.Rename(filepath.Join(d.staging, filepath.Base(link)), link); err != nil {
			return changed, fmt.Errorf("restore %s: %w", link, err)
		}
	}
	return changed, nil
}

// Discard deletes the copies Apply did not use.
func (d *AgentDetach) Discard() {
	if d.staging != "" {
		os.RemoveAll(d.staging)
	}
}

func ownsAgentLink(root, name, dest string) bool {
	if !strings.EqualFold(filepath.Ext(name), ".md") {
		return false
	}
	// Preserve the immediate filename even when the agent is itself a link.
	d := filepath.Join(evalOrClean(filepath.Dir(dest)), filepath.Base(dest))
	rel, err := filepath.Rel(root, d)
	return err == nil && filepath.IsLocal(rel) && resource.AgentFlatName(rel) == name
}

// DetachSkillsTarget removes what sync owns in a skills folder before its target leaves
// the config: the folder symlink, or the manifest and the symlinks into the source.
// Copies and local skills stay.
func DetachSkillsTarget(path string, opts DetachOptions) (DetachReport, error) {
	return detachTarget(path, opts, false)
}

func detachTarget(path string, opts DetachOptions, agents bool) (DetachReport, error) {
	report := DetachReport{}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
		return report, nil
	}
	if err != nil {
		return report, fmt.Errorf("failed to inspect target: %w", err)
	}
	root := ClassifyTargetRoot(path, opts.Source)
	if root == TargetRootSourceLink {
		// Symlink mode: entire directory is a symlink
		if !opts.DryRun {
			if err := removeTargetPath(path); err != nil {
				return report, fmt.Errorf("failed to remove target symlink: %w", err)
			}
		}
		report.Removed = append(report.Removed, path)
		if agents && !SourceUnavailable(opts.Source) {
			report.CopiedBack = append(report.CopiedBack, path)
		}
	} else if root == TargetRootExternalLink || (root == TargetRootPlain && info.IsDir()) {
		// Merge mode: remove individual skill symlinks pointing to source
		if err := unlinkMergeSymlinks(path, opts, &report, agents); err != nil {
			return report, fmt.Errorf("failed to clean target symlinks: %w", err)
		}
	} else {
		report.Retained = append(report.Retained, path)
	}
	return report, nil
}

// HasNonDotEntries reports whether a folder contains entries eligible for copy-back.
func HasNonDotEntries(path string) bool {
	entries, _ := os.ReadDir(path)
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return !strings.HasPrefix(e.Name(), ".") })
}

// ErrSourceUnavailable refuses a removal that could not copy every skill back.
var ErrSourceUnavailable = errors.New("nothing was removed: a source folder is not available, cannot be read or is empty, so its skills cannot be copied back")

// SourceUnavailable reports that the source is missing, cannot be read or has
// nothing in it, as when the drive or network share it is on is not connected:
// its mount point can stay behind as an empty folder. A source whose skills
// were all uninstalled still has the install metadata.
func SourceUnavailable(sourcePath string) bool {
	entries, err := os.ReadDir(sourcePath)
	return err != nil || len(entries) == 0
}

// isUnusedSource reports the empty default source of a project whose config
// lists no skills: a source without skills yet, not a drive that is missing.
func isUnusedSource(sourcePath string) bool {
	sourcePath = filepath.Clean(sourcePath) // a trailing slash hides a link
	root, dir := filepath.Dir(filepath.Dir(sourcePath)), filepath.Dir(sourcePath)
	if dir != filepath.Dir(config.ProjectConfigPath(root)) || utils.PathsEqual(dir, filepath.Dir(config.ConfigPath())) {
		return false // the global folder is named like a project's
	}
	cfg, err := config.LoadProject(root)
	return err == nil && len(cfg.Skills) == 0 && !utils.IsSymlinkOrJunction(sourcePath) && isEmptyFolder(sourcePath)
}

func isEmptyFolder(path string) bool {
	entries, err := os.ReadDir(path)
	return err == nil && len(entries) == 0
}

// UnavailableSources lists the source folders that are not available and that
// targetPath, or a link in it, leads into: the source itself, a folder linked
// into it, as `skillshare link` does, or an empty folder in it. Removing the
// target would delete those links without leaving a copy.
func UnavailableSources(targetPath, sourcePath string) []string {
	report, err := DetachSkillsTarget(targetPath, DetachOptions{Source: sourcePath, DryRun: true})
	if err != nil {
		return nil
	}
	links := slices.DeleteFunc(report.Removed, func(p string) bool {
		return filepath.Base(p) == ManifestFile || slices.Contains(report.CopiedBack, p)
	})
	wholeFolder := ClassifyTargetRoot(targetPath, sourcePath) == TargetRootSourceLink
	if len(links) > 0 && SourceUnavailable(sourcePath) && !(wholeFolder && isUnusedSource(sourcePath)) {
		return []string{sourcePath}
	}
	if wholeFolder {
		return unavailableSourceFolders(sourcePath)
	}
	var found []string
	for _, link := range links {
		folder := linkedSourceFolder(link, sourcePath)
		if folder == "" || !SourceUnavailable(folder) {
			folder, _, _ = NewEmptySources(targetPath, sourcePath, nil).folder(filepath.Base(link))
		}
		if folder != "" && !slices.Contains(found, folder) {
			found = append(found, folder)
		}
	}
	return found
}

// unavailableSourceFolders lists the links directly under the source that lead
// nowhere, and the empty folders there.
func unavailableSourceFolders(sourcePath string) []string {
	entries, _ := os.ReadDir(sourcePath)
	var found []string
	for _, entry := range entries {
		path := filepath.Join(sourcePath, entry.Name())
		if _, err := os.Stat(path); isEmptyFolder(path) || (err != nil && utils.IsSymlinkOrJunction(path)) {
			found = append(found, path)
		}
	}
	return found
}

// linkedSourceFolder returns the link directly under the source that link, a
// target's skill link, leads through; "" when it leads through none.
func linkedSourceFolder(link, sourcePath string) string {
	dest, err := utils.ResolveLinkTarget(link)
	if err != nil {
		return ""
	}
	absSource, err := filepath.Abs(sourcePath)
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(absSource, dest)
	if err != nil || rel == "." {
		return ""
	}
	first, _, _ := strings.Cut(rel, string(filepath.Separator))
	if folder := filepath.Join(sourcePath, first); utils.IsSymlinkOrJunction(folder) {
		return folder
	}
	return ""
}

// RestoreFolderLink replaces a target's source link with an independent copy
// without what is not available, or only removes it when the whole source is
// missing or cannot be read; see UnavailableSources.
func RestoreFolderLink(targetPath, sourcePath string) error {
	if SourceUnavailable(sourcePath) && !isEmptyFolder(sourcePath) {
		return removeTargetPath(targetPath)
	}
	stage, err := os.MkdirTemp(filepath.Dir(targetPath), ".skillshare-detach-*")
	if err != nil {
		return fmt.Errorf("cannot copy skills beside %s: %w", targetPath, err)
	}
	defer os.RemoveAll(stage)
	staged := filepath.Join(stage, "skills")
	var skip []string
	for _, path := range unavailableSourceFolders(sourcePath) {
		skip = append(skip, filepath.Base(path))
	}
	if err := copyDirectoryWithState(sourcePath, staged, map[string]bool{}, &copyDirectoryOpts{Skip: skip}); err != nil {
		return fmt.Errorf("failed to copy skills from %s to %s; the link is unchanged: %w", sourcePath, targetPath, err)
	}
	if err := removeTargetPath(targetPath); err != nil {
		return fmt.Errorf("failed to remove symlink: %w", err)
	}
	return os.Rename(staged, targetPath)
}

// unlinkMergeSymlinks removes symlinks in targetPath that point under the
// source directory and copies back skills whose folders are there and not empty.
func unlinkMergeSymlinks(targetPath string, opts DetachOptions, report *DetachReport, agents bool) error {
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return err
	}

	absSource, err := filepath.Abs(opts.Source)
	if err != nil {
		return err
	}
	absSourcePrefix := absSource + string(filepath.Separator)

	// Stage every copy on the target filesystem before removing any links.
	var stage string
	var links []string
	copies := make(map[string]string)
	for _, entry := range entries {
		// Handle the manifest separately after staging.
		if entry.Name() == ManifestFile {
			continue
		}
		skillPath := filepath.Join(targetPath, entry.Name())

		if !utils.IsSymlinkOrJunction(skillPath) {
			report.Retained = append(report.Retained, skillPath)
			continue
		}

		absLink, err := utils.ResolveLinkTarget(skillPath)
		if err != nil {
			report.Retained = append(report.Retained, skillPath)
			continue
		}

		owned := utils.PathHasPrefix(absLink, absSourcePrefix)
		if agents {
			owned = ownsAgentLink(evalOrClean(absSource), entry.Name(), absLink)
		}
		if !owned {
			report.Retained = append(report.Retained, skillPath)
			continue
		}

		links = append(links, skillPath)
		if _, err := os.Stat(absLink); err != nil {
			if agents && !os.IsNotExist(err) {
				return fmt.Errorf("inspect agent %s: %w", absLink, err)
			}
			continue
		}
		if isEmptyFolder(absLink) {
			continue
		}
		if opts.DryRun {
			copies[skillPath] = ""
			continue
		}
		if stage == "" {
			stage, err = os.MkdirTemp(targetPath, ".skillshare-detach-*")
			if err != nil {
				return err
			}
			defer os.RemoveAll(stage)
		}
		staged := filepath.Join(stage, entry.Name())
		if err := copyDirectory(absLink, staged); err != nil {
			return fmt.Errorf("failed to copy %s to %s; no link was removed: %w", absLink, skillPath, err)
		}
		copies[skillPath] = staged
	}

	if !agents {
		// Remove manifest if present (merge/copy mode); another tool's link
		// stays, and what sync wrote through it goes.
		manifestPath := filepath.Join(targetPath, ManifestFile)
		if opts.DryRun {
			_, err = os.Lstat(manifestPath)
		} else {
			err = removeTargetPath(manifestPath)
		}
		if err == nil {
			report.Removed = append(report.Removed, manifestPath)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove target manifest: %w", err)
		}

	}
	for _, skillPath := range links {
		if !opts.DryRun {
			if err := removeTargetPath(skillPath); err != nil {
				return err // names the link
			}
		}
		report.Removed = append(report.Removed, skillPath)
		if staged, ok := copies[skillPath]; ok {
			if !opts.DryRun {
				if err := os.Rename(staged, skillPath); err != nil {
					return fmt.Errorf("restore %s: %w", skillPath, err)
				}
			}
			report.CopiedBack = append(report.CopiedBack, skillPath)
		}
	}
	return nil
}
