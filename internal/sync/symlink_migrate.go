package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/skillignore"
	"skillshare/internal/utils"
)

// migrationFile is a file or folder of a target and its place in the source.
type migrationFile struct {
	path string
	rel  string // slash path under the target, for messages
	dst  string
	mode os.FileMode
}

// migrationPlan lists what moves into the source before a target folder is
// replaced with a link to it.
type migrationPlan struct {
	dirs  []migrationFile
	files []migrationFile
	kept  []string // files the source already has
}

// planMigration compares the target with the source and writes nothing. It
// leaves out the entries skillshare made and nobody edited: the source has
// them, and a nested skill would return under its flat name. It fails, naming
// the files, when the replacement would lose one. force keeps the source's
// version of a file that differs, as --force does in the other modes.
func planMigration(targetPath, sourcePath string, ignorePatterns []string, force bool) (*migrationPlan, error) {
	manifest, err := ReadManifest(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read target: %w", err)
	}

	plan := &migrationPlan{}
	var differ, orphans, links []string
	forceHelps := true
	planned := map[string]string{} // place in the source → file that goes there
	junk := skillignore.Compile([]string{".DS_Store", "__pycache__/"})

	for _, entry := range entries {
		name := entry.Name()
		root := filepath.Join(targetPath, name)
		if name == ManifestFile {
			continue
		}
		onlyGit := false // of an unedited copy, only the user's repository moves
		if utils.IsSymlinkOrJunction(root) {
			if manifest.OwnsLink(name, root, sourcePath) {
				continue
			}
		} else if entry.IsDir() && manifest.copyUnedited(name, root, ignorePatterns) {
			if !hasGitDir(root) {
				continue
			}
			onlyGit = true
		}

		dstRoot := filepath.Join(sourcePath, migrationOrigin(manifest, sourcePath, name))
		// The skill of an edited copy was moved or uninstalled since. Migrating
		// the copy would bring that skill back at its old place.
		if recorded := manifest.Managed[name]; entry.IsDir() && recorded != "" && recorded != manifestSymlink {
			if _, err := os.Stat(filepath.Join(dstRoot, "SKILL.md")); err != nil {
				if !force {
					orphans = append(orphans, name)
				}
				continue
			}
		}
		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			sub, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if onlyGit && !slices.Contains(strings.Split(filepath.ToSlash(sub), "/"), ".git") {
				return nil
			}
			// Git's file monitor keeps a socket in .git. It has no content to lose.
			if info.Mode()&os.ModeSocket != 0 {
				return nil
			}
			file := migrationFile{path: path, rel: filepath.ToSlash(filepath.Join(name, sub)), dst: filepath.Join(dstRoot, sub), mode: info.Mode()}
			existing, statErr := os.Stat(file.dst)

			if info.IsDir() {
				// Two repositories cannot be merged file by file.
				if statErr == nil && (!existing.IsDir() || info.Name() == ".git") {
					if !force {
						differ = append(differ, file.rel)
					}
					return filepath.SkipDir
				}
				plan.dirs = append(plan.dirs, file)
				return nil
			}

			// A link to a folder, or a broken one, has no content to copy.
			resolved, err := os.Stat(path)
			isLink := err != nil || !resolved.Mode().IsRegular()
			other := planned[file.dst]
			if statErr == nil {
				other = file.dst
			}
			if other != "" {
				switch {
				case force || junk.Match(file.rel, false):
				case isLink:
					links = append(links, file.rel)
				case !contentEqual(path, other) && !(sub == "SKILL.md" && isPrefixedCopy(manifest, name, path, other, ignorePatterns)):
					differ = append(differ, file.rel)
				}
				plan.kept = append(plan.kept, file.rel)
				return nil
			}
			if isLink { // the source has nothing to keep in its place
				links = append(links, file.rel)
				forceHelps = false
				return nil
			}
			planned[file.dst] = path
			plan.files = append(plan.files, file)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("failed to read target: %w", err)
		}
	}

	var problems []string
	if len(differ) > 0 {
		problems = append(problems, fmt.Sprintf("local files differ from the source: %s (copy your edits into the source, or run sync --force to discard them)", ListNames(differ)))
	}
	if len(orphans) > 0 {
		problems = append(problems, fmt.Sprintf("edited copies of skills that were moved or uninstalled: %s (copy your edits into the source and remove these folders, or run sync --force to discard them)", ListNames(orphans)))
	}
	if len(links) > 0 {
		problems = append(problems, fmt.Sprintf("links to other folders cannot move into the source: %s (remove them from the target first)", ListNames(links)))
	}
	if len(problems) > 0 {
		err := errors.New(strings.Join(problems, "; "))
		if forceHelps {
			err = fmt.Errorf("%w: %w", ErrLocalEdits, err)
		}
		return nil, err
	}
	return plan, nil
}

// isPrefixedCopy reports whether the SKILL.md at path differs from the source's
// only by the name: that prefixed naming wrote into the copy. It is false once
// the source skill changed: the copy's other files are then not known to be the
// user's, and moving them could bring back one the source deleted.
func isPrefixedCopy(manifest *Manifest, name, path, sourceFile string, ignorePatterns []string) bool {
	if manifest.Naming[name] != "prefixed" {
		return false
	}
	if sum, err := DirChecksumWithIgnore(filepath.Dir(sourceFile), ignorePatterns); err != nil || sum != manifest.Managed[name] {
		return false
	}
	source, err := os.ReadFile(sourceFile)
	if err != nil {
		return false
	}
	want, err := utils.WithFrontmatterValue(string(source), "name", name)
	if err != nil {
		return false
	}
	got, err := os.ReadFile(path)
	return err == nil && string(got) == want
}

// migrationOrigin is the source path of the skill a target entry stands for.
// An edited copy of a nested skill, or a folder the user put in the place of
// its link, belongs to that skill, not to a new one under the flat name.
func migrationOrigin(manifest *Manifest, sourcePath, name string) string {
	if origin := filepath.FromSlash(manifest.Origins[name]); origin != "" && filepath.IsLocal(origin) {
		return origin
	}
	// Merge mode and older versions record no origin.
	if _, err := os.Stat(filepath.Join(sourcePath, name)); err == nil {
		return name
	}
	nested := filepath.FromSlash(utils.FlatNameToPath(name))
	if !filepath.IsLocal(nested) {
		return name
	}
	if _, err := os.Stat(filepath.Join(sourcePath, nested, "SKILL.md")); err != nil {
		return name
	}
	return nested
}
