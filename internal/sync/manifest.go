package sync

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"skillshare/internal/utils"
)

// errGitDir stops hasGitDir's walk at the first .git folder.
var errGitDir = errors.New("git folder found")

// ManifestFile is the filename for the sync manifest.
const ManifestFile = utils.SyncManifestFile

// manifestSymlink is the Managed value merge mode records for a link it made.
const manifestSymlink = "symlink"

// Manifest tracks which skills are managed by skillshare in a target directory.
// Used by both merge mode (values: "symlink") and copy mode (values: SHA-256 checksum).
type Manifest struct {
	Managed map[string]string `json:"managed"`           // flatName → "symlink" (merge) or SHA-256 checksum (copy)
	Mtimes  map[string]int64  `json:"mtimes,omitempty"`  // flatName → DirStampWithIgnore of the source dir (its newest mtime in older manifests), copy mode only
	Sources map[string]string `json:"sources,omitempty"` // output name → SHA-256 of the source it was converted from, extension outputs only
	// SourceDirs maps an extension output, or a copy that stands in for an
	// extra's link, to the source folder of the extra that made it, so an extra
	// or agents sharing the target folder leave it alone. Absolute in memory; the
	// file holds the ones in relativeDirs relative to the target folder, so a
	// project that moves still knows its own.
	SourceDirs   map[string]string `json:"source_dirs,omitempty"`
	relativeDirs map[string]bool
	Naming       map[string]string `json:"naming,omitempty"` // entry name → target_naming that produced it, copy mode only
	// Origins maps an entry name to the source path (RelPath) of the skill or
	// agent it was copied from. A name passes between skills when a
	// shared name appears or goes, so an unchanged stamp alone is not enough.
	Origins map[string]string `json:"origins,omitempty"`
	// Rewritten stores the delivered checksum when prefixed naming rewrites SKILL.md.
	Rewritten map[string]string `json:"rewritten,omitempty"`
	// Executables lists executable source files at the last recorded copy stamp.
	// A missing key means an older manifest, not a known empty set.
	Executables map[string][]string `json:"executables,omitempty"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// ReadManifest reads the manifest from a target directory.
// Returns an empty manifest if the file does not exist.
func ReadManifest(targetPath string) (*Manifest, error) {
	p := filepath.Join(targetPath, ManifestFile)
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Manifest{Managed: make(map[string]string), Mtimes: make(map[string]int64), Naming: make(map[string]string), Origins: make(map[string]string)}, nil
		}
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		// Corrupt manifest — treat as empty so next sync rebuilds it.
		return &Manifest{Managed: make(map[string]string), Mtimes: make(map[string]int64), Naming: make(map[string]string), Origins: make(map[string]string)}, nil
	}
	if m.Managed == nil {
		m.Managed = make(map[string]string)
	}
	if m.Mtimes == nil {
		m.Mtimes = make(map[string]int64)
	}
	if m.Naming == nil {
		m.Naming = make(map[string]string)
	}
	if m.Origins == nil {
		m.Origins = make(map[string]string)
	}
	for key, dir := range m.SourceDirs {
		if strings.HasPrefix(dir, "../") {
			dir = filepath.Join(utils.ResolveExisting(targetPath), filepath.FromSlash(dir))
			m.SourceDirs[key] = dir
			m.storeRelative(dir)
		}
	}
	return &m, nil
}

// storeRelative makes the file hold the source folder dir relative to the target.
func (m *Manifest) storeRelative(dir string) {
	if m.relativeDirs == nil {
		m.relativeDirs = make(map[string]bool)
	}
	m.relativeDirs[dir] = true
}

// storedSourceDirs is SourceDirs as the file in targetPath holds it.
func (m *Manifest) storedSourceDirs(targetPath string) map[string]string {
	if len(m.relativeDirs) == 0 {
		return m.SourceDirs
	}
	stored := maps.Clone(m.SourceDirs)
	base := utils.ResolveExisting(targetPath)
	for key, dir := range stored {
		if !m.relativeDirs[dir] {
			continue
		}
		if rel, err := filepath.Rel(base, utils.ResolveExisting(dir)); err == nil {
			stored[key] = filepath.ToSlash(rel)
		}
	}
	return stored
}

// Remove forgets every record of the entry name.
func (m *Manifest) Remove(name string) {
	delete(m.Managed, name)
	delete(m.Mtimes, name)
	delete(m.Executables, name)
	delete(m.Naming, name)
	delete(m.Origins, name)
	delete(m.Rewritten, name)
}

// ForgetReplacedCopy forgets a live external link in memory, even if recorded
// in merge mode. Broken links and links into the source remain prunable.
func (m *Manifest) ForgetReplacedCopy(name, path, sourcePath string) bool {
	if !utils.IsSymlinkOrJunction(path) || OrphanLink(path, sourcePath, true, false).RemoveReason != "" {
		return false
	}
	m.Remove(name)
	return true
}

// CopyUnchanged reports whether the copy at name was made from the skill at
// origin when that had this DirStampWithIgnore, so it needs no checksum.
// A copy recorded before origins were kept counts as the skill's own.
func (m *Manifest) CopyUnchanged(name, origin string, stamp int64) bool {
	if m == nil {
		return false
	}
	recorded := m.Origins[name]
	return m.Mtimes[name] > 0 && m.Mtimes[name] == stamp && (recorded == "" || recorded == origin)
}

// CopyToLinkReason is the diff reason for a copy-mode copy that merge sync replaces with a link.
const CopyToLinkReason = "copy mode copy (sync replaces with link)"

// OwnsCopy reports whether dir is still the copy that copy mode made for name:
// the manifest records a checksum (not a merge-mode link) and the folder still
// hashes to it, so nothing the user edited is lost when it is replaced. A
// repository in it is the user's too: the hash and copy mode both leave .git out.
// ignorePatterns are the effective patterns the copy was made under.
func (m *Manifest) OwnsCopy(name, dir string, ignorePatterns []string) bool {
	return m.copyUnedited(name, dir, ignorePatterns) && !hasGitDir(dir)
}

// EditedCopyReason explains why a managed copy cannot be refreshed safely.
const EditedCopyReason = "edited copy or unverifiable contents (sync --force to replace)"

// KeepCopy checks an existing directory against what was delivered. A source
// stamp can only prove that the source has not changed.
func (m *Manifest) KeepCopy(name, dir string, ignorePatterns []string) bool {
	if !m.Records(name) || m.Managed[name] == manifestSymlink || utils.IsSymlinkOrJunction(dir) {
		return false
	}
	recorded := m.Managed[name]
	if sum := m.Rewritten[name]; sum != "" {
		recorded = sum
	}
	return !matchesCopy(dir, nil, ignorePatterns, recorded) && !m.onlyRenamed(name, dir, ignorePatterns) || hasGitDir(dir)
}

// onlyRenamed reports whether the copy at dir differs from the source it was
// made from only by the name: that prefixed naming wrote. Releases up to
// v0.38.10 did not record Rewritten, and the source may have changed since, so
// the original name: is put back and the folder checked against the source's
// checksum. Writing the name again must then give this very SKILL.md, or what
// the user added to the name: line would be lost with it. Prefixed naming only
// ever puts "<repo>-" in front of the original name.
func (m *Manifest) onlyRenamed(name, dir string, ignorePatterns []string) bool {
	if m.Naming[name] != "prefixed" || m.Rewritten[name] != "" {
		return false
	}
	data, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return false
	}
	for i, r := range name {
		if r != '-' {
			continue
		}
		for _, quote := range []string{"", `"`, "'"} {
			original, err := utils.WithFrontmatterValue(string(data), "name", quote+name[i+1:]+quote)
			if err != nil {
				continue
			}
			delivered, err := utils.WithFrontmatterValue(original, "name", name)
			if err == nil && delivered == string(data) && matchesCopy(dir, []byte(original), ignorePatterns, m.Managed[name]) {
				return true
			}
		}
	}
	return false
}

// recordRenamed records what onlyRenamed proves while the entry still has the
// name: it was given, as that proof is gone once the folder is renamed.
func (m *Manifest) recordRenamed(name, dir string, ignorePatterns []string) {
	if !m.onlyRenamed(name, dir, ignorePatterns) {
		return
	}
	if sum, err := DirChecksumWithIgnore(dir, copyHashPatterns(ignorePatterns)); err == nil {
		if m.Rewritten == nil {
			m.Rewritten = make(map[string]string)
		}
		m.Rewritten[name] = sum
	}
}

// CopyRenameReason reports both the rename and any local edits kept after it.
func (m *Manifest) CopyRenameReason(old, targetPath string, ignorePatterns []string) string {
	reason := RenameReason(old)
	if m.KeepCopy(old, filepath.Join(targetPath, old), ignorePatterns) {
		reason += ", " + EditedCopyReason
	}
	return reason
}

// copyUnedited is OwnsCopy for the files sync copied, whatever .git holds.
func (m *Manifest) copyUnedited(name, dir string, ignorePatterns []string) bool {
	if m == nil {
		return false
	}
	recorded, ok := m.Managed[name]
	if !ok || recorded == manifestSymlink {
		return false
	}
	return matchesCopy(dir, nil, ignorePatterns, recorded)
}

// matchesCopy reports whether dir hashes to recorded, with skillFile in place
// of its SKILL.md unless that is nil.
func matchesCopy(dir string, skillFile []byte, ignorePatterns []string, recorded string) bool {
	sum, err := dirChecksum(dir, skillFile, copyHashPatterns(ignorePatterns))
	if err == nil && sum != recorded {
		// A former ! rule may have included files the current patterns skip.
		sum, err = dirChecksum(dir, skillFile, nil)
	}
	return err == nil && sum == recorded
}

// hasGitDir reports whether dir holds a .git folder at any depth. A folder
// that cannot be read counts, as what it holds is unknown.
func hasGitDir(dir string) bool {
	err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return errGitDir
		}
		return nil
	})
	return err != nil
}

// copyHashPatterns keeps the default patterns and the rules that re-include
// files. Hashing a copy under them counts every file sync copied, and still
// counts a file the user added to the copy that ignore: names.
func copyHashPatterns(ignorePatterns []string) []string {
	out := DefaultFileIgnorePatterns()
	for _, p := range ignorePatterns {
		if strings.HasPrefix(p, "!") {
			out = append(out, p)
		}
	}
	return out
}

// ForeignLinkReason is the diff reason for a same-name link that sync keeps
// because skillshare did not create it.
const ForeignLinkReason = "link from another tool (sync --force to replace)"

// Records reports whether the manifest has an entry for name, as a link or as
// a copy. A manifest that could not be read records nothing.
func (m *Manifest) Records(name string) bool {
	if m == nil {
		return false
	}
	_, ok := m.Managed[name]
	return ok
}

// OwnsLink reports whether the link at path under name is skillshare's to
// re-point or remove: the manifest records a link there, or it points into the
// source. A link that another tool or the user made under the same name is
// neither, also where the manifest records a copy the link has since replaced.
func (m *Manifest) OwnsLink(name, path, sourcePath string) bool {
	if m != nil && m.Managed[name] == manifestSymlink {
		return true
	}
	absSource, err := filepath.Abs(sourcePath)
	return err == nil && linksIntoSource(path, absSource)
}

// OrphanLinkVerdict is what prune does with a link in a target that no skill
// in the source maps to. At most one field is set; none means the link is kept
// without comment, as the user's own.
type OrphanLinkVerdict struct {
	// RemoveReason says why prune removes the link.
	RemoveReason string
	// KeptWarning is what sync prints after the entry name when it keeps the
	// link and says so.
	KeptWarning string
}

// OrphanLink decides what prune does with the orphan link at path. inManifest
// says whether the manifest records the entry. Prune and the dashboard diff
// both call this, so they cannot disagree.
func OrphanLink(path, sourcePath string, inManifest, force bool) OrphanLinkVerdict {
	dest, err := utils.ResolveLinkTarget(path)
	if err != nil {
		return OrphanLinkVerdict{KeptWarning: "unable to resolve link target, kept"}
	}
	_, statErr := os.Stat(dest)
	broken := statErr != nil && !errors.Is(statErr, os.ErrPermission)
	absSource, absErr := filepath.Abs(sourcePath)

	switch {
	case absErr == nil && linksIntoSource(path, absSource):
		if broken {
			return OrphanLinkVerdict{RemoveReason: "broken symlink to source"}
		}
		if inManifest || force {
			return OrphanLinkVerdict{RemoveReason: "orphan symlink to source"}
		}
		// A live link into the source that skillshare never created is the
		// user's own wiring.
		return OrphanLinkVerdict{}
	case broken:
		// The destination is gone, for example after the source moved. Remove
		// the link only if skillshare made it: a broken link another tool or the
		// user made is theirs to clean up.
		if inManifest || force {
			return OrphanLinkVerdict{RemoveReason: "broken external symlink"}
		}
		return OrphanLinkVerdict{KeptWarning: fmt.Sprintf("broken link to %s that skillshare did not create, kept (delete it yourself, or sync with --force)", dest)}
	case inManifest:
		// skillshare synced this name, and something else put a link there since.
		return OrphanLinkVerdict{KeptWarning: fmt.Sprintf("symlink to external location (%s), kept", dest)}
	default:
		// A live link another tool or the user made is theirs, like their folders.
		return OrphanLinkVerdict{}
	}
}

// SkipsHidden reports whether a target scan should skip name. Hidden entries
// are skipped unless the manifest records them as managed (e.g. a source skill
// under ".system/" synced as ".system__example").
func (m *Manifest) SkipsHidden(name string) bool {
	if !utils.IsHidden(name) {
		return false
	}
	if m == nil {
		return true
	}
	_, managed := m.Managed[name]
	return !managed
}

// WriteManifest writes the manifest to a target directory.
func WriteManifest(targetPath string, m *Manifest) error {
	stored := *m
	stored.SourceDirs = m.storedSourceDirs(targetPath)
	// A timestamp-only change dirties targets checked into Git. Missing and
	// corrupt manifests have no timestamp and must still be written.
	if prev, err := ReadManifest(targetPath); err == nil && !prev.UpdatedAt.IsZero() &&
		maps.Equal(prev.Managed, m.Managed) && maps.Equal(prev.Mtimes, m.Mtimes) &&
		maps.Equal(prev.Sources, m.Sources) && maps.Equal(prev.storedSourceDirs(targetPath), stored.SourceDirs) &&
		maps.Equal(prev.Naming, m.Naming) && maps.Equal(prev.Origins, m.Origins) &&
		maps.EqualFunc(prev.Executables, m.Executables, slices.Equal[[]string]) &&
		maps.Equal(prev.Rewritten, m.Rewritten) {
		m.UpdatedAt = prev.UpdatedAt
		return nil
	}
	m.UpdatedAt = time.Now()
	stored.UpdatedAt = m.UpdatedAt
	data, err := json.MarshalIndent(&stored, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(targetPath, ManifestFile)
	if utils.IsSymlinkOrJunction(path) {
		return os.WriteFile(path, data, 0644) // through the user's link
	}
	// Replaced in one step: a manifest cut short by a full disk would lose the
	// record of every managed skill.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".skillshare-manifest-*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Chmod(0644), tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// RemoveManifest deletes the manifest file from a target directory.
// It is a no-op if the file does not exist.
func RemoveManifest(targetPath string) error {
	err := os.Remove(filepath.Join(targetPath, ManifestFile))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
