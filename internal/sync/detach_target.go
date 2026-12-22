package sync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// DetachOptions controls target removal independently of target configuration.
type DetachOptions struct {
	Source string
	DryRun bool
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

// PrepareAgentDetach copies what the managed agent links in path lead to, so a
// copy that fails changes nothing. Call Discard when done, applied or not.
func PrepareAgentDetach(path string, opts DetachOptions) (*AgentDetach, error) {
	preview := opts
	preview.DryRun = true
	report, err := detachTarget(path, preview, true)
	if err != nil {
		return nil, err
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

func ownsAgentLink(root, target, name, dest string) bool {
	if !strings.EqualFold(filepath.Ext(name), ".md") {
		return false
	}
	// Preserve the immediate filename even when the agent is itself a link.
	d := filepath.Join(evalOrClean(filepath.Dir(dest)), filepath.Base(dest))
	if rel, err := filepath.Rel(root, d); err == nil && filepath.IsLocal(rel) && resource.AgentFlatName(rel) == name {
		return true
	}
	link, err := os.Readlink(filepath.Join(target, name))
	return err == nil && !filepath.IsAbs(link) && linkResolvesToSource(d, filepath.Join(root, utils.FlatNameToPath(name)))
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
	if os.IsNotExist(err) {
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
		// Only agents get a copy back; AgentDetach makes it.
		if agents {
			if _, err := os.Stat(opts.Source); err == nil {
				report.CopiedBack = append(report.CopiedBack, path)
			} else if !os.IsNotExist(err) {
				return report, err
			}
		}
	} else if root == TargetRootExternalLink || (root == TargetRootPlain && info.IsDir()) {
		if !agents {
			manifestPath := filepath.Join(path, ManifestFile)
			if opts.DryRun {
				_, err = os.Lstat(manifestPath)
			} else {
				err = removeTargetPath(manifestPath)
			}
			if err == nil {
				report.Removed = append(report.Removed, manifestPath)
			} else if !os.IsNotExist(err) {
				return report, fmt.Errorf("failed to remove target manifest: %w", err)
			}
		}
		source, err := filepath.Abs(opts.Source)
		if err != nil {
			return report, err
		}
		prefix := source + string(filepath.Separator)
		owns := func(_, dest string) bool { return utils.PathHasPrefix(dest, prefix) }
		if agents {
			root := evalOrClean(source)
			owns = func(name, dest string) bool { return ownsAgentLink(root, path, name, dest) }
		}
		if err := unlinkMergeSymlinks(path, opts, owns, &report); err != nil {
			return report, fmt.Errorf("failed to clean target symlinks: %w", err)
		}
	} else {
		report.Retained = append(report.Retained, path)
	}
	return report, nil
}

// unlinkMergeSymlinks removes symlinks in targetPath that point under the
// source directory and copies the skill contents back as real files.
func unlinkMergeSymlinks(targetPath string, opts DetachOptions, owns func(name, dest string) bool, report *DetachReport) error {
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		// Skills handle the manifest separately. Agents leave it untouched.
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

		if !owns(entry.Name(), absLink) {
			report.Retained = append(report.Retained, skillPath)
			continue
		}

		// Remove symlink and copy the skill back if source still exists
		if !opts.DryRun {
			if err := removeTargetPath(skillPath); err != nil {
				return fmt.Errorf("remove %s: %w", skillPath, err)
			}
		}
		report.Removed = append(report.Removed, skillPath)
		if _, statErr := os.Stat(absLink); statErr == nil {
			if !opts.DryRun {
				if err := copySkillDir(absLink, skillPath); err != nil {
					return fmt.Errorf("restore %s from %s: %w", skillPath, absLink, err)
				}
			}
			report.CopiedBack = append(report.CopiedBack, skillPath)
		}
	}
	return nil
}

// copySkillDir copies a directory tree from src to dst.
func copySkillDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return fmt.Errorf("failed to compute relative path from %s to %s: %w", src, path, err)
		}
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		dstFile, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}
