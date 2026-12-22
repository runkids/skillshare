package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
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

// DetachSkillsTarget removes what sync owns in a skills folder before its target leaves
// the config: the folder symlink, or the manifest and the symlinks into the source.
// Copies and local skills stay.
func DetachSkillsTarget(path string, opts DetachOptions) (DetachReport, error) {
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
	} else if root == TargetRootExternalLink || (root == TargetRootPlain && info.IsDir()) {
		// Merge mode: remove individual skill symlinks pointing to source
		if err := unlinkMergeSymlinks(path, opts, &report); err != nil {
			return report, fmt.Errorf("failed to clean target symlinks: %w", err)
		}
	} else {
		report.Retained = append(report.Retained, path)
	}
	return report, nil
}

// RestoreFolderLink replaces a target's source link with an independent copy.
func RestoreFolderLink(targetPath, sourcePath string) error {
	stage, err := os.MkdirTemp(filepath.Dir(targetPath), ".skillshare-detach-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	staged := filepath.Join(stage, "skills")
	if err := copyDirectory(sourcePath, staged); err != nil {
		return fmt.Errorf("failed to copy skills: %w", err)
	}
	if err := removeTargetPath(targetPath); err != nil {
		return fmt.Errorf("failed to remove symlink: %w", err)
	}
	return os.Rename(staged, targetPath)
}

// unlinkMergeSymlinks removes symlinks in targetPath that point under the
// source directory and copies the skill contents back as real files.
func unlinkMergeSymlinks(targetPath string, opts DetachOptions, report *DetachReport) error {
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

		if !utils.PathHasPrefix(absLink, absSourcePrefix) {
			report.Retained = append(report.Retained, skillPath)
			continue
		}

		links = append(links, skillPath)
		if _, err := os.Stat(absLink); os.IsNotExist(err) {
			// An unavailable linked checkout can hide a whole group of skills.
			rel, relErr := filepath.Rel(absSource, absLink)
			if relErr != nil {
				return relErr
			}
			first, _, _ := strings.Cut(rel, string(filepath.Separator))
			entryPath := filepath.Join(absSource, first)
			if _, err := os.Lstat(entryPath); err == nil {
				if _, err := os.Stat(entryPath); err != nil {
					return fmt.Errorf("inspect %s: %w", entryPath, err)
				}
			}
			continue
		} else if err != nil {
			return fmt.Errorf("inspect %s: %w", absLink, err)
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
			return fmt.Errorf("restore %s from %s: %w", skillPath, absLink, err)
		}
		copies[skillPath] = staged
	}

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

	for _, skillPath := range links {
		if !opts.DryRun {
			if err := removeTargetPath(skillPath); err != nil {
				return fmt.Errorf("remove %s: %w", skillPath, err)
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
