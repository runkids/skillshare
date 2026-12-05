package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/skillignore"
	"skillshare/internal/utils"
)

// IsSymlinkToSource compares a managed link with its source after resolving aliases.
func IsSymlinkToSource(targetPath, sourcePath string) bool {
	link, err := utils.ResolveLinkTarget(targetPath)
	if err != nil {
		return false
	}
	source, err := filepath.Abs(sourcePath)
	if err != nil {
		return false
	}
	if utils.PathsEqual(link, source) {
		return true
	}
	return utils.PathsEqual(utils.ResolveSymlink(link), utils.ResolveSymlink(source))
}

// PerSkillTargets excludes targets that link the complete source tree.
func PerSkillTargets(targets map[string]config.TargetConfig, defaultMode string) map[string]config.TargetConfig {
	out := make(map[string]config.TargetConfig, len(targets))
	for name, target := range targets {
		mode := target.SkillsConfig().Mode
		if mode == "" {
			mode = defaultMode
		}
		if mode != "symlink" {
			out[name] = target
		}
	}
	return out
}

// CopiedFiles lists files included by copy mode.
func CopiedFiles(dir string, ignorePatterns []string) (map[string]os.FileInfo, error) {
	files := map[string]os.FileInfo{}
	err := walkCopiedFiles(dir, "", map[string]bool{}, compileFileIgnore(ignorePatterns), func(rel, path string) error {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		files[rel] = info
		return nil
	})
	return files, err
}

func CheckStatusCopy(targetPath, sourcePath string) (TargetStatus, int, int) {
	info, err := os.Lstat(targetPath)
	if os.IsNotExist(err) {
		return StatusNotExist, 0, 0
	}
	if err != nil {
		return StatusUnknown, 0, 0
	}
	if utils.IsSymlinkOrJunction(targetPath) {
		if IsSymlinkToSource(targetPath, sourcePath) {
			return StatusLinked, 0, 0
		}
		return StatusUnknown, 0, 0
	}
	if !info.IsDir() {
		return StatusUnknown, 0, 0
	}
	m, err := ReadManifest(targetPath)
	if err != nil {
		return StatusUnknown, 0, 0
	}
	managed := 0
	for name := range m.Managed {
		if i, e := os.Stat(filepath.Join(targetPath, name)); e == nil && i.IsDir() {
			managed++
		}
	}
	local := 0
	entries, _ := os.ReadDir(targetPath)
	for _, e := range entries {
		if e.Name() == ManifestFile || m.Records(e.Name()) {
			continue
		}
		local++
	}
	return StatusCopied, managed, local
}

func walkCopiedFiles(root, relPrefix string, active map[string]bool, ignore *skillignore.Matcher, visit func(string, string) error) error {
	resolved, err := resolveLinkRoot(root)
	if err != nil {
		return fmt.Errorf("resolve copy root: %w", err)
	}
	if active[resolved] {
		return fmt.Errorf("symlink directory cycle: %s", root)
	}
	active[resolved] = true
	defer delete(active, resolved)
	return filepath.Walk(resolved, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(resolved, path)
		if err != nil {
			return err
		}
		rel = strings.ReplaceAll(rel, "\\", "/")
		if rel == "." {
			rel = ""
		}
		full := rel
		if relPrefix != "" {
			if full == "" {
				full = relPrefix
			} else {
				full = relPrefix + "/" + rel
			}
		}
		if info.IsDir() {
			if info.Name() == ".git" {
				return filepath.SkipDir
			}
			if full != "" && ignore.CanSkipDir(full) {
				return filepath.SkipDir
			}
			return nil
		}
		if isFileIgnored(ignore, full, false) {
			return nil
		}
		if utils.IsLinkMode(path, info.Mode()) {
			if target, e := os.Stat(path); e == nil && target.IsDir() {
				d, e := filepath.EvalSymlinks(path)
				if e != nil {
					return e
				}
				return walkCopiedFiles(d, full, active, ignore, visit)
			}
		}
		return visit(full, path)
	})
}

// ForeignLinkReason is the diff reason for a same-name link that sync keeps.
const ForeignLinkReason = "link from another tool (sync --force to replace)"

type OrphanLinkVerdict struct {
	RemoveReason string
	KeptWarning  string
}

func OrphanLink(path, sourcePath string, inManifest, force bool) OrphanLinkVerdict {
	dest, err := utils.ResolveLinkTarget(path)
	if err != nil {
		return OrphanLinkVerdict{KeptWarning: "unable to resolve link target, kept"}
	}
	_, statErr := os.Stat(dest)
	broken := statErr != nil
	absSource, absErr := filepath.Abs(sourcePath)
	switch {
	case absErr == nil && linksIntoSource(path, absSource):
		if broken {
			return OrphanLinkVerdict{RemoveReason: "broken symlink to source"}
		}
		if inManifest || force {
			return OrphanLinkVerdict{RemoveReason: "orphan symlink to source"}
		}
	case broken:
		if inManifest || force {
			return OrphanLinkVerdict{RemoveReason: "broken external symlink"}
		}
		return OrphanLinkVerdict{KeptWarning: fmt.Sprintf("broken link to %s that skillshare did not create, kept (delete it yourself, or sync with --force)", dest)}
	case force:
		return OrphanLinkVerdict{RemoveReason: "external symlink (force)"}
	default:
		return OrphanLinkVerdict{KeptWarning: fmt.Sprintf("symlink to external location (%s), kept", dest)}
	}
	return OrphanLinkVerdict{}
}

type SharedName struct {
	Target   string   `json:"target"`
	Name     string   `json:"name"`
	Paths    []string `json:"paths"`
	SameName bool     `json:"same_name"`
}

func (s SharedName) Warning() string {
	paths := strings.Join(s.Paths[:len(s.Paths)-1], ", ") + " and " + s.Paths[len(s.Paths)-1]
	if s.SameName {
		return fmt.Sprintf("%s: %s share the name %s; all but a top-level one sync under their full path names, and a tool that loads skills by name may load only one", s.Target, paths, s.Name)
	}
	return fmt.Sprintf("%s: %s would both sync as %s; all but a top-level one sync under their full path names instead", s.Target, paths, s.Name)
}
func SharedNames(skills []DiscoveredSkill, targets map[string]config.TargetConfig, defaultMode string) []SharedName {
	_, perTarget := CheckNameCollisionsForTargets(skills, PerSkillTargets(targets, defaultMode))
	out := make([]SharedName, 0)
	sourceOf := make(map[string]string, len(skills))
	for _, s := range skills {
		sourceOf[s.RelPath] = s.SourcePath
	}
	for _, tc := range perTarget {
		for _, c := range tc.Collisions {
			names := make(map[string]bool, len(c.Paths))
			for _, p := range c.Paths {
				name, _ := utils.ParseSkillName(sourceOf[p])
				names[name] = true
			}
			out = append(out, SharedName{Target: tc.TargetName, Name: c.Name, Paths: c.Paths, SameName: len(names) == 1})
		}
	}
	return out
}
func SharedNameWarnings(skills []DiscoveredSkill, targets map[string]config.TargetConfig, defaultMode string) []string {
	var out []string
	for _, s := range SharedNames(skills, targets, defaultMode) {
		out = append(out, s.Warning())
	}
	return out
}

// DirMaxMtime is the unfiltered mtime fast-path used by copy and diff callers.
func DirMaxMtime(dir string) (int64, error) { return DirMaxMtimeWithIgnore(dir, nil) }
