package sync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// DetachAgentsTarget restores managed agent links as independent copies.
func DetachAgentsTarget(path string, opts DetachOptions) (DetachReport, error) {
	return detachTarget(path, opts, true)
}

func ownsAgentLink(root, name, dest string) bool {
	if !strings.EqualFold(filepath.Ext(name), ".md") {
		return false
	}
	// Preserve the immediate filename even when the agent is itself a link.
	d := filepath.Join(evalOrClean(filepath.Dir(dest)), filepath.Base(dest))
	if rel, err := filepath.Rel(root, d); err == nil && filepath.IsLocal(rel) && resource.AgentFlatName(rel) == name {
		return true
	}
	return linkResolvesToSource(d, filepath.Join(root, utils.FlatNameToPath(name)))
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
		restore := false
		var staged string
		if agents {
			_, err := os.Stat(opts.Source)
			if err != nil && !os.IsNotExist(err) {
				return report, err
			}
			restore = err == nil
			if restore && !opts.DryRun {
				// Finish copying before disturbing the live folder link.
				tmp, err := os.MkdirTemp(filepath.Dir(path), ".agents-*")
				if err != nil {
					return report, err
				}
				defer os.RemoveAll(tmp)
				staged = filepath.Join(tmp, "agents")
				if err := copyDirectory(opts.Source, staged); err != nil {
					return report, fmt.Errorf("restore agents from %s: %w", opts.Source, err)
				}
			}
		}
		if !opts.DryRun {
			if err := removeTargetPath(path); err != nil {
				return report, fmt.Errorf("failed to remove target symlink: %w", err)
			}
		}
		report.Removed = append(report.Removed, path)
		if restore {
			if !opts.DryRun {
				if err := os.Rename(staged, path); err != nil {
					return report, err
				}
			}
			report.CopiedBack = append(report.CopiedBack, path)
		}
	} else if root == TargetRootExternalLink || (root == TargetRootPlain && info.IsDir()) {
		// Remove manifest if present (merge/copy mode); another tool's link
		// stays, and what sync wrote through it goes.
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
		source, err := filepath.Abs(opts.Source)
		if err != nil {
			return report, err
		}
		prefix := source + string(filepath.Separator)
		owns := func(_, dest string) bool { return utils.PathHasPrefix(dest, prefix) }
		if agents {
			root := evalOrClean(source)
			owns = func(name, dest string) bool { return ownsAgentLink(root, name, dest) }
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
		// The manifest is already accounted for, but remains present in previews.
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
