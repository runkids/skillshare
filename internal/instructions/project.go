package instructions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// How a target reaches the project's AGENTS.md.
const (
	ReachDirect   = "direct"   // it reads AGENTS.md itself
	ReachFallback = "fallback" // it reads AGENTS.md because its own file is absent
	ReachImport   = "import"   // its own file has an @AGENTS.md line
	ReachLink     = "link"     // its own file is a symlink to AGENTS.md
	ReachShadowed = "shadowed" // another of its files exists and hides AGENTS.md
	ReachMissing  = "missing"  // it reads only its own file, which is absent
)

// Shims that make a target read the project's AGENTS.md.
const (
	ShimImport = "import" // add an @AGENTS.md line to the target's own file
	ShimLink   = "link"   // create the target's own file as a symlink to AGENTS.md
)

// Reach reports whether a target reads the project's AGENTS.md.
type Reach struct {
	Target string `json:"target"`
	File   string `json:"file"` // the target's file How is about, relative to the project
	How    string `json:"how"`
	Reads  bool   `json:"reads"`
	Shim   string `json:"shim,omitempty"`
}

// ProjectReach reports how a target reaches <root>/AGENTS.md. it is the
// target's project-mode instructions (paths relative to root).
func ProjectReach(root, name string, it config.InstructionsTarget) Reach {
	r := Reach{Target: name, File: filepath.ToSlash(it.Path)}
	agents := filepath.Join(root, AgentsFile)
	direct := it.AdditionalPath != ""
	files := it.Overrides
	if filepath.Base(it.Path) == AgentsFile && filepath.Dir(it.Path) == "." {
		direct = true
	} else {
		files = append([]string{it.Path}, files...)
	}
	// Any file the target loads can lead it to AGENTS.md.
	for _, file := range files {
		if how := leadsTo(filepath.Join(root, file), agents, it.Import); how != "" {
			r.File, r.How, r.Reads = filepath.ToSlash(file), how, true
			return r
		}
	}
	_, err := os.Lstat(filepath.Join(root, it.Path))
	hides := overriding(root, it)
	switch {
	case !direct && !os.IsNotExist(err):
		r.How = ReachShadowed
		if err == nil && it.Import {
			r.Shim = ShimImport
		}
	case hides != "":
		r.File, r.How = filepath.ToSlash(hides), ReachShadowed
		if it.Import {
			r.Shim = ShimImport
		}
	case direct:
		r.How, r.Reads = ReachDirect, true
	case filepath.Base(it.Fallback) == AgentsFile:
		r.How, r.Reads = ReachFallback, true
	default:
		r.How, r.Shim = ReachMissing, ShimLink
		if it.Import {
			r.Shim = ShimImport
		}
	}
	return r
}

// leadsTo reports how the file at path makes its reader read agents: ReachLink,
// ReachImport, or "" when it does not.
func leadsTo(path, agents string, imports bool) string {
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		return ""
	case utils.IsLinkMode(path, info.Mode()) && pointsTo(path, agents):
		return ReachLink
	case imports && importsAgents(path, agents):
		return ReachImport
	}
	return ""
}

// ProjectSources lists the files to inspect for memory guidance, preferred
// destination first. A link replaces only the file that supplies it.
func ProjectSources(root string, it config.InstructionsTarget, reach Reach) []string {
	agents := filepath.Join(root, AgentsFile)
	var paths []string
	if reach.Reads {
		paths = append(paths, agents)
	}
	add := func(file string) {
		path := filepath.Join(root, file)
		if path != agents && (!reach.Reads || !pointsTo(path, agents)) {
			paths = append(paths, path)
		}
	}
	add(it.Path)
	for _, file := range it.Overrides {
		if fileExists(filepath.Join(root, file)) {
			add(file)
		}
	}
	return paths
}

// HasProjectOverride reports whether a resolved target would ignore AGENTS.md after rename.
func HasProjectOverride(it config.InstructionsTarget) bool {
	return overriding("", it) != ""
}

// overriding returns the first file besides the target's own one that stops it
// reading AGENTS.md, or "". root is empty when it is resolved (absolute paths).
func overriding(root string, it config.InstructionsTarget) string {
	for _, file := range it.Overrides {
		if fileExists(filepath.Join(root, file)) {
			return file
		}
	}
	return ""
}

func pointsTo(link, target string) bool {
	dest, err := os.Readlink(link)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(link), dest)
	}
	return samePath(dest, target)
}

// importsAgents reports whether the file at path has an @ line that resolves,
// relative to the file's directory, to agents.
func importsAgents(path, agents string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	lines := strings.Split(string(data), "\n")
	for _, n := range ImportLines(string(data)) {
		ref := strings.TrimPrefix(strings.TrimSpace(lines[n-1]), "@")
		ref = strings.ReplaceAll(ref, `\ `, " ")
		if !filepath.IsAbs(ref) {
			ref = filepath.Join(filepath.Dir(path), ref)
		}
		if samePath(ref, agents) {
			return true
		}
	}
	return false
}

// ApplyShim makes a target read <root>/AGENTS.md: import adds an @AGENTS.md
// line at the top of its own file (backed up first), link creates its own
// file as a relative symlink.
func ApplyShim(root string, it config.InstructionsTarget, shim string) error {
	own := filepath.Join(root, it.Path)
	agents := filepath.Join(root, AgentsFile)
	rel, err := filepath.Rel(filepath.Dir(own), agents)
	if err != nil {
		return err
	}
	switch shim {
	case ShimImport:
		if !it.Import {
			return fmt.Errorf("%s does not follow @ imports", filepath.Base(own))
		}
		data, err := os.ReadFile(own)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil {
			if importsAgents(own, agents) {
				return nil
			}
			if err := syncpkg.BackupFile(own, syncpkg.BackupReasonShim); err != nil {
				return err
			}
		}
		content := "@" + filepath.ToSlash(rel) + "\n"
		if len(data) > 0 {
			content += "\n" + string(data)
		}
		return WriteFile(own, content)
	case ShimLink:
		if _, err := os.Lstat(own); err == nil {
			return fmt.Errorf("%s already exists", own)
		}
		if err := os.MkdirAll(filepath.Dir(own), 0755); err != nil {
			return err
		}
		return os.Symlink(rel, own)
	default:
		return fmt.Errorf("unknown shim %q: must be import or link", shim)
	}
}
