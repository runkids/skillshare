package audit

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"skillshare/internal/sourcewalk"
)

// skillRoots records the directories under a scan root that discovery treats
// as skills, so a tracked repository's skills in hidden directories (such as
// .agents/skills/<name> or .curated/<name>) get the same text scan they get
// when audited one by one. Target copies outside every skill stay header-only.
type skillRoots struct {
	agentsSkills string // slash path of a .agents/skills anchor, or ""
	dirs         map[string]bool
	rootIsSkill  bool            // the scan root holds a SKILL.md
	large        map[string]bool // outermost hidden folders too large to read
}

func newSkillRoots(scanRoot string) *skillRoots {
	r := &skillRoots{dirs: map[string]bool{}, large: map[string]bool{}, rootIsSkill: holdsSkillFile(scanRoot)}
	if dir, ok := sourcewalk.AgentsSkillsDir(scanRoot, sourcewalk.TargetDotDirs); ok {
		if rel, err := filepath.Rel(scanRoot, dir); err == nil {
			r.agentsSkills = filepath.ToSlash(rel)
		}
	}
	return r
}

// holdsSkillFile reports whether dir is a skill. Like discovery, any SKILL.md
// entry that is not a directory counts.
func holdsSkillFile(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, "SKILL.md"))
	return err == nil && !info.IsDir()
}

// visit records dir (slash relPath below the scan root) when it holds a
// SKILL.md outside target dot dirs.
func (r *skillRoots) visit(dir, relPath string) {
	if relPath == "." {
		return
	}
	if !holdsSkillFile(dir) {
		return
	}
	// Below the .agents/skills anchor only nested target dot dirs disqualify.
	rest := relPath
	if r.agentsSkills != "" && relPath == r.agentsSkills {
		rest = ""
	} else if r.agentsSkills != "" {
		rest = strings.TrimPrefix(relPath, r.agentsSkills+"/")
	}
	for _, part := range strings.Split(rest, "/") {
		if sourcewalk.TargetDotDirs[part] {
			return
		}
	}
	r.dirs[relPath] = true
}

// owner returns the deepest recorded skill containing relPath, or "" when
// the scan root itself holds it.
func (r *skillRoots) owner(relPath string) string {
	for dir := path.Dir(relPath); dir != "."; dir = path.Dir(dir) {
		if r.dirs[dir] {
			return dir
		}
	}
	return ""
}

// within returns relPath relative to the deepest recorded skill containing it.
func (r *skillRoots) within(relPath string) string {
	if dir := r.owner(relPath); dir != "" {
		return strings.TrimPrefix(relPath, dir+"/")
	}
	return relPath
}

// outermostHidden reports whether dir is the first hidden folder below the
// skill that holds it.
func (r *skillRoots) outermostHidden(dir string) bool {
	if !strings.HasPrefix(path.Base(dir), ".") || dir == "." || r.dirs[dir] {
		return false
	}
	return r.inSkill(dir) && !hiddenParent(r.within(dir))
}

func (r *skillRoots) inSkill(relPath string) bool {
	return r.rootIsSkill || r.owner(relPath) != ""
}

// scansHidden reports whether a file below a hidden folder gets the text scan.
func (r *skillRoots) scansHidden(relPath string) bool {
	if !r.inSkill(relPath) {
		return false
	}
	owner := r.owner(relPath)
	for dir := path.Dir(relPath); dir != "." && dir != owner; dir = path.Dir(dir) {
		if r.large[dir] {
			return false
		}
	}
	return true
}

// hiddenSize counts what the text scan would read below a hidden folder. A
// skill inside it is left out: it is scanned on its own.
func (r *skillRoots) hiddenSize(dir, relPath string) (files int, bytes int64) {
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel := relPath
		if below, relErr := filepath.Rel(dir, p); relErr == nil && below != "." {
			rel += "/" + filepath.ToSlash(below)
		}
		if d.IsDir() {
			if p == dir {
				return nil
			}
			if d.Name() == ".git" || d.Name() == ".skillshare" || relDepth(filepath.FromSlash(rel)) > maxScanDepth {
				return filepath.SkipDir
			}
			if r.visit(p, rel); r.dirs[rel] {
				return filepath.SkipDir
			}
			return nil
		}
		// Stat, not Info: the scan reads what a link points to, whatever its size.
		link := d.Type()&fs.ModeSymlink != 0
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && (link || info.Size() <= maxScanFileSize) && relDepth(filepath.FromSlash(rel)) <= maxScanDepth {
			files++
			bytes += info.Size()
		}
		return nil
	})
	return files, bytes
}

const ruleLargeHiddenFolder = "hidden-folder-not-scanned"

func largeHiddenFinding(dir string, files int, bytes int64) Finding {
	size := fmt.Sprintf("%d files, %.1f MB", files, float64(bytes)/1_000_000)
	return Finding{
		Severity: SeverityMedium, Pattern: ruleLargeHiddenFolder, RuleID: ruleLargeHiddenFolder,
		Message: "hidden folder is too large for the text scan (" + size + "); only file headers were checked, so review it if it came with the skill",
		File:    dir, Snippet: size, acceptanceContext: size,
		Analyzer: AnalyzerStructure, Category: CategoryStructure, Confidence: 1,
	}
}
