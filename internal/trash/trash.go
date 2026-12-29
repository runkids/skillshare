package trash

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"skillshare/internal/config"
	"skillshare/internal/projectdir"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

const defaultMaxAge = 7 * 24 * time.Hour // 7 days

const trashTimeLayout = "2006-01-02_15-04-05"

const reservedAgentTrashDir = "agents"

// ReplacedByInitDir is the skills trash subfolder, one folder per tool, for
// target folders that init replaced with links. They came from a tool, not the
// source, so restore refuses them: the trash copy is for copying back by hand.
const ReplacedByInitDir = "replaced-by-init"

// pluginCopy matches the skills trash name of a plugin copy that `plugin prune` moved out of
// the state folder: plugin-copies/<configuration>/<copy>. Restore puts it back there.
var pluginCopy = regexp.MustCompile(`^plugin-copies/([0-9a-f]{16}/skillshare-[a-zA-Z0-9_-]+)$`)

// PluginCopyName is the trash name of a configuration's plugin copy.
func PluginCopyName(configuration, copy string) string {
	return path.Join("plugin-copies", configuration, copy)
}

// IsPluginCopy tells a trashed plugin copy from a skill: it does not come from the source.
func IsPluginCopy(name string) bool { return pluginCopy.MatchString(name) }

// PluginCopiesDir is where plugin copies live, one folder per configuration.
func PluginCopiesDir() string { return filepath.Join(config.StateDir(), "plugins") }

// validateTrashName rejects names that could cause path traversal when joined
// with a base directory.  Allowed: plain names ("skill"), nested names
// ("org/team-skill").  Rejected: empty, absolute, ".", "..", any segment
// containing NUL, or any segment equal to "..".
func validateTrashName(name string) error {
	if name == "" {
		return fmt.Errorf("trash name must not be empty")
	}
	if strings.ContainsRune(name, 0) {
		return fmt.Errorf("trash name must not contain NUL")
	}
	// filepath.IsAbs is platform-dependent: on Windows "/absolute/path" carries
	// no volume, so it reads as relative there.  A leading separator is never a
	// valid trash name on any platform, so reject it explicitly.
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") {
		return fmt.Errorf("trash name must not be absolute: %s", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" {
			continue
		}
		if part == "." || part == ".." {
			return fmt.Errorf("trash name must not contain path traversal segment %q in %q", part, name)
		}
	}
	// Trash names use logical slash-separated paths.  Backslash is rejected
	// even on Unix to unconditionally block Windows-style traversal syntax.
	if strings.Contains(name, `\`) {
		return fmt.Errorf("trash name must not contain backslash: %s", name)
	}
	return nil
}

// groupSuffix ends the trash folder of a group whose own name reads like a
// trash entry ("release_2026-10-15_08-30-00"), so List walks into it instead of
// taking the date in its name for the day it was trashed. Entries trashed
// before the suffix existed keep their group's literal name, so it has to be
// one that no group had.
const groupSuffix = ".skillshare-group"

// looksTrashed reports whether a group's name, without any suffixes, reads
// like a trash entry.
func looksTrashed(group string) bool {
	for strings.HasSuffix(group, groupSuffix) {
		group = strings.TrimSuffix(group, groupSuffix)
	}
	entry, _ := parseTrashName(group)
	return entry != ""
}

// entryPath returns where the item called name is kept in trashBase.
func entryPath(trashBase, name, timestamp string) string {
	dir, base := path.Split(name)
	groups := strings.Split(dir, "/")
	for i, group := range groups {
		// A name that already ends in the suffix gets another one, so that
		// groupName always finds the name that went in.
		if looksTrashed(group) {
			groups[i] = group + groupSuffix
		}
	}
	return filepath.Join(trashBase, filepath.FromSlash(strings.Join(groups, "/")), base+"_"+timestamp)
}

// groupName is the group a trash folder made by entryPath stands for.
func groupName(folder string) string {
	if looksTrashed(folder) {
		return strings.TrimSuffix(folder, groupSuffix)
	}
	return folder
}

// trashLogicalName builds a slash-separated logical name for a trash entry.
// It normalizes OS path separators to '/' so that List() returns names
// compatible with validateTrashName() (which rejects backslashes).
func trashLogicalName(parentRel, name string) string {
	if parentRel == "." {
		return name
	}

	// filepath.ToSlash converts the current OS path separator to slash.
	// Do not translate literal backslashes on Unix; they are filename
	// characters, not path separators, and should remain invalid input.
	groups := strings.Split(filepath.ToSlash(parentRel), "/")
	for i, group := range groups {
		groups[i] = groupName(group)
	}
	return path.Join(path.Join(groups...), name)
}

// ensureUnderBase asserts that candidate resolves to a path under base.
// Both are resolved to absolute paths before comparison.
// candidate == base is allowed (used by RestoreAgent where targetDir may
// equal destDir).
func ensureUnderBase(base, candidate string) error {
	return ensureUnderBaseRel(base, candidate, true)
}

// ensureStrictlyUnderBase is like ensureUnderBase but rejects candidate == base.
// Used by destructive sinks (e.g. Cleanup) that must never target the base
// directory itself.
func ensureStrictlyUnderBase(base, candidate string) error {
	return ensureUnderBaseRel(base, candidate, false)
}

func ensureUnderBaseRel(base, candidate string, allowEqual bool) error {
	baseAbs, err := filepath.Abs(base)
	if err != nil {
		return fmt.Errorf("resolve base %q: %w", base, err)
	}

	candidateAbs, err := filepath.Abs(candidate)
	if err != nil {
		return fmt.Errorf("resolve candidate %q: %w", candidate, err)
	}

	baseAbs = filepath.Clean(baseAbs)
	candidateAbs = filepath.Clean(candidateAbs)

	rel, err := filepath.Rel(baseAbs, candidateAbs)
	if err != nil {
		return fmt.Errorf("path %q escapes base %q: %w", candidate, base, err)
	}

	if rel == "." {
		if allowEqual {
			return nil
		}
		return fmt.Errorf("path %q equals base %q — refusing to operate on base", candidate, base)
	}

	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("path %q escapes base %q", candidate, base)
	}

	return nil
}

// TrashDir returns the global trash directory path.
func TrashDir() string {
	return filepath.Join(config.DataDir(), "trash")
}

// ProjectTrashDir returns the project-level trash directory path.
func ProjectTrashDir(root string) string {
	return filepath.Join(projectdir.Resolve(root), "trash")
}

// AgentTrashDir returns the global trash directory for agents.
func AgentTrashDir() string {
	return filepath.Join(config.DataDir(), "trash", "agents")
}

// ProjectAgentTrashDir returns the project-level trash directory for agents.
func ProjectAgentTrashDir(root string) string {
	return filepath.Join(projectdir.Resolve(root), "trash", "agents")
}

// latestTimestamp returns the newest timestamp among name's trash entries, or ""
// if it has none. It reads only the folder that holds them: FindByName sizes
// everything in the trash, too slow to repeat for each item of a bulk removal.
func latestTimestamp(trashBase, name string) string {
	entries, _ := os.ReadDir(filepath.Dir(entryPath(trashBase, name, "")))
	latest := ""
	for _, entry := range entries {
		if base, ts := parseTrashName(entry.Name()); base == path.Base(name) && ts > latest {
			latest = ts
		}
	}
	return latest
}

func nextTrashPath(name, trashBase string) (string, error) {
	if err := validateTrashName(name); err != nil {
		return "", fmt.Errorf("invalid trash name: %w", err)
	}

	// Compare the names' wall-clock seconds without a zone. Adding a second to a
	// local time can repeat an earlier name when daylight saving time ends.
	timestamp := time.Now().Format(trashTimeLayout)
	if latest := latestTimestamp(trashBase, name); latest >= timestamp {
		last, err := time.Parse(trashTimeLayout, latest)
		if err != nil {
			return "", fmt.Errorf("invalid trash timestamp: %w", err)
		}
		timestamp = last.Add(time.Second).Format(trashTimeLayout)
	}
	trashPath := entryPath(trashBase, name, timestamp)
	if err := ensureUnderBase(trashBase, trashPath); err != nil {
		return "", fmt.Errorf("trash path unsafe: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(trashPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create trash directory: %w", err)
	}
	return trashPath, nil
}

// MoveAgentToTrash moves an agent file (and its metadata) to the trash directory.
func MoveAgentToTrash(agentFile, metaFile, name, trashBase string) (string, error) {
	trashDir, err := nextTrashPath(name, trashBase)
	if err != nil {
		return "", err
	}
	if err := os.Mkdir(trashDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create agent trash dir: %w", err)
	}

	// Move agent .md file
	destFile := filepath.Join(trashDir, filepath.Base(agentFile))
	if err := os.Rename(agentFile, destFile); err != nil {
		// Fallback: copy then delete
		data, readErr := os.ReadFile(agentFile)
		if readErr != nil {
			return "", fmt.Errorf("failed to read agent for trash: %w", readErr)
		}
		if writeErr := os.WriteFile(destFile, data, 0644); writeErr != nil {
			return "", fmt.Errorf("failed to write agent to trash: %w", writeErr)
		}
		os.Remove(agentFile)
	}

	// Move metadata if exists
	if metaFile != "" {
		if _, err := os.Stat(metaFile); err == nil {
			destMeta := filepath.Join(trashDir, filepath.Base(metaFile))
			if err := os.Rename(metaFile, destMeta); err != nil {
				data, _ := os.ReadFile(metaFile)
				os.WriteFile(destMeta, data, 0644)
				os.Remove(metaFile)
			}
		}
	}

	return trashDir, nil
}

// TrashEntry holds information about a trashed item.
type TrashEntry struct {
	Name       string    // Original skill name
	Timestamp  string    // Timestamp portion of dir name
	Path       string    // Full path to trashed directory
	Date       time.Time // Parsed or stat-based date
	Size       int64     // Total size in bytes
	Kind       string    // "skill" or "agent" — set by caller
	LinkTarget string    // Non-empty for a trashed link; never inventory its target
}

// MoveToTrash moves a skill directory or link entry to the trash.
// Links keep their target intact; relative link text becomes absolute so it
// still points to the same location after moving to trash and restoring.
func MoveToTrash(srcPath, name, trashBase string) (string, error) {
	return moveToTrash(srcPath, name, trashBase, os.Rename)
}

func moveToTrash(srcPath, name, trashBase string, rename func(string, string) error) (string, error) {
	trashPath, err := nextTrashPath(name, trashBase)
	if err != nil {
		return "", err
	}

	if utils.IsSymlinkOrJunction(srcPath) {
		if err := moveLink(srcPath, trashPath, rename); err != nil {
			return "", fmt.Errorf("failed to move link to trash: %w", err)
		}
		return trashPath, nil
	}

	// Try atomic rename first (same device)
	if err := rename(srcPath, trashPath); err == nil {
		return trashPath, nil
	}

	// Fallback: copy then delete (cross-device)
	if err := copyDir(srcPath, trashPath); err != nil {
		return "", fmt.Errorf("failed to move to trash: %w", err)
	}

	if err := os.RemoveAll(srcPath); err != nil {
		return trashPath, fmt.Errorf("copied to trash but failed to remove original: %w", err)
	}

	return trashPath, nil
}

// CopyToTrash is MoveToTrash for a directory that stays where it is, because
// the caller is about to overwrite files in it.
func CopyToTrash(srcPath, name, trashBase string) (string, error) {
	trashPath, err := nextTrashPath(name, trashBase)
	if err != nil {
		return "", err
	}
	if err := copyDir(srcPath, trashPath); err != nil {
		return "", fmt.Errorf("failed to copy to trash: %w", err)
	}
	return trashPath, nil
}

// List returns all trashed items sorted by date (newest first).
// Walks recursively to find nested entries (e.g., "org/_team-skills_<ts>").
func List(trashBase string) []TrashEntry {
	var items []TrashEntry
	base := filepath.Clean(trashBase)

	filepath.WalkDir(trashBase, func(path string, d fs.DirEntry, err error) error {
		if shouldSkipReservedAgentTrashSubtree(base, path, d) {
			return fs.SkipDir
		}
		if err != nil || path == base {
			return nil
		}
		isLink := utils.IsLinkMode(path, d.Type())
		if !d.IsDir() && !isLink {
			return nil
		}

		name, ts := parseTrashName(d.Name())
		if name == "" {
			return nil // intermediate directory — keep walking
		}

		// Compute full nested name from relative path
		parentRel, _ := filepath.Rel(trashBase, filepath.Dir(path))
		fullName := trashLogicalName(parentRel, name)

		date, parseErr := time.ParseInLocation(trashTimeLayout, ts, time.Local) // names hold local time
		if parseErr != nil {
			if info, serr := d.Info(); serr == nil {
				date = info.ModTime()
			}
		}

		linkTarget := ""
		if isLink {
			linkTarget, _ = utils.ResolveLinkTarget(path)
		}
		items = append(items, TrashEntry{
			LinkTarget: linkTarget,
			Name:       fullName,
			Timestamp:  ts,
			Path:       path,
			Date:       date,
			Size:       dirSize(path),
		})

		if d.IsDir() {
			return fs.SkipDir // don't descend into trashed content
		}
		return nil // SkipDir on a link would skip its remaining siblings
	})

	sort.Slice(items, func(i, j int) bool {
		return items[i].Date.After(items[j].Date)
	})

	return items
}

// shouldSkipReservedAgentTrashSubtree prevents the skills trash root from
// recursively listing agent trash entries under the reserved "trash/agents" path.
// Agent trash is listed separately from AgentTrashDir()/ProjectAgentTrashDir().
func shouldSkipReservedAgentTrashSubtree(base, path string, d fs.DirEntry) bool {
	if d == nil || !d.IsDir() {
		return false
	}
	if filepath.Base(base) != "trash" {
		return false
	}
	return filepath.Clean(path) == filepath.Join(base, reservedAgentTrashDir)
}

// Cleanup removes trashed items older than maxAge.
// Returns the number of items removed.
func Cleanup(trashBase string, maxAge time.Duration) (int, error) {
	if maxAge == 0 {
		maxAge = defaultMaxAge
	}

	items := List(trashBase)
	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for _, item := range items {
		if item.Date.Before(cutoff) {
			if err := ensureStrictlyUnderBase(trashBase, item.Path); err != nil {
				return removed, fmt.Errorf("skip unsafe item %s: %w", item.Name, err)
			}
			if err := Delete(item.Path); err != nil {
				return removed, fmt.Errorf("failed to clean up %s: %w", item.Name, err)
			}
			cleanEmptyParents(item.Path, trashBase)
			removed++
		}
	}

	return removed, nil
}

// MetadataFile returns where the metadata uninstall saved for the trash entry
// at entryPath is kept. It sits beside the entry, which may be a link.
func MetadataFile(entryPath string) string {
	return entryPath + ".metadata.json"
}

// Delete permanently removes a trash entry and its saved metadata.
func Delete(entryPath string) error {
	if err := os.RemoveAll(entryPath); err != nil {
		return err
	}
	if err := os.Remove(MetadataFile(entryPath)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// cleanEmptyParents removes empty parent directories between path and stopAt.
func cleanEmptyParents(path, stopAt string) {
	stopAt = filepath.Clean(stopAt)
	dir := filepath.Dir(filepath.Clean(path))
	for dir != stopAt && dir != "." && dir != "/" {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			break
		}
		os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}

// TotalSize returns the total size of all trashed items in bytes.
func TotalSize(trashBase string) int64 {
	items := List(trashBase)
	var total int64
	for _, item := range items {
		total += item.Size
	}
	return total
}

// FindByName returns the most recent trashed item matching the given skill name.
// Returns nil if not found.
// A name in another Unicode form matches when no entry has the exact one: unlink
// takes either form and trashes the link under the form on disk.
func FindByName(trashBase, name string) *TrashEntry {
	return FindVersion(trashBase, name, "")
}

// FindVersion selects a listed version. An omitted timestamp selects the latest.
func FindVersion(trashBase, name, timestamp string) *TrashEntry {
	items := List(trashBase)
	for i := range items {
		if items[i].Name == name && (timestamp == "" || items[i].Timestamp == timestamp) {
			return &items[i] // List is sorted newest-first
		}
	}
	for i := range items {
		if timestamp == "" && norm.NFC.String(items[i].Name) == norm.NFC.String(name) {
			return &items[i]
		}
	}
	return nil
}

// Restore moves a trashed skill or link entry back to the destination directory.
// Returns an error if the destination already exists, including a broken link.
// A plugin copy goes back to the state folder instead of destDir.
func Restore(entry *TrashEntry, destDir string, follow ...*sourcewalk.Follow) error {
	return restore(entry, destDir, os.Rename, follow...)
}

func restore(entry *TrashEntry, destDir string, rename func(string, string) error, follow ...*sourcewalk.Follow) error {
	if err := validateTrashName(entry.Name); err != nil {
		return fmt.Errorf("invalid trash entry name: %w", err)
	}
	if strings.HasPrefix(entry.Name, ReplacedByInitDir+"/") {
		return fmt.Errorf("%s is a tool's folder that init replaced with a link, and the source already holds the same skill; copy it back by hand from %s if you need it", entry.Name, entry.Path)
	}

	entryName, perm := entry.Name, os.FileMode(0755)
	copied := pluginCopy.FindStringSubmatch(entry.Name)
	if copied != nil {
		// The state folder is private, unlike the source.
		entryName, perm, destDir, follow = copied[1], 0700, PluginCopiesDir(), nil
		if err := os.MkdirAll(destDir, perm); err != nil {
			return fmt.Errorf("failed to create destination directory: %w", err)
		}
	}
	destPath := filepath.Join(destDir, entryName)

	if err := ensureUnderBase(destDir, destPath); err != nil {
		return fmt.Errorf("restore path unsafe: %w", err)
	}

	src, err := sourcefs.Create(destDir, follow...)
	if err != nil {
		return fmt.Errorf("failed to open destination directory: %w", err)
	}
	defer src.Close()
	name := filepath.FromSlash(entryName)
	if err := src.CheckParent(name); err != nil {
		return fmt.Errorf("restore path unsafe: %w", err)
	}
	// Check before creating parents so a refused restore keeps its trash copy.
	if err := src.MkdirAll(filepath.Dir(name), perm); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	if _, err := src.Lstat(name); err == nil {
		if copied != nil {
			return fmt.Errorf("the plugin copy is already in place: %s", destPath)
		}
		return fmt.Errorf("'%s' already exists in %s; move it out of the folder first, then restore", entry.Name, destDir)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("cannot access destination: %w", err)
	}

	if utils.IsSymlinkOrJunction(entry.Path) {
		if err := moveLink(entry.Path, destPath, rename); err != nil {
			return fmt.Errorf("failed to restore link: %w", err)
		}
		return nil
	}

	// Try atomic rename first
	if err := src.MoveIn(entry.Path, name); err == nil {
		return nil
	} else if !sourcefs.IsCrossDevice(err) {
		return fmt.Errorf("failed to restore: %w", err)
	}

	// Fallback: copy then delete. A plugin copy keeps its links, since files in their place
	// would read as edits of it.
	copyTo := func() error { return src.CopyIn(entry.Path, name) }
	if copied != nil {
		copyTo = func() error {
			err := copyDir(entry.Path, destPath)
			if err != nil && !os.IsExist(err) {
				// Half a copy would stop the next try. The whole one is still in the trash.
				return errors.Join(err, os.RemoveAll(destPath))
			}
			if err == nil {
				err = os.Chmod(destPath, perm)
			}
			return err
		}
	}
	if err := copyTo(); err != nil {
		return fmt.Errorf("failed to restore: %w", err)
	}

	if err := os.RemoveAll(entry.Path); err != nil {
		return fmt.Errorf("restored but failed to remove trash entry: %w", err)
	}

	return nil
}

// moveLink moves only the link entry, never copying or removing target contents.
// Recreate relative links before removing the source so relocation preserves
// their meaning without leaving a broken link when creation fails.
func moveLink(src, dst string, rename func(string, string) error) error {
	text, readErr := os.Readlink(src)
	var target string
	if readErr == nil {
		target = text
		if filepath.IsAbs(text) {
			if err := rename(src, dst); err == nil {
				return nil
			}
		} else {
			parent, err := filepath.Abs(filepath.Dir(src))
			if err != nil {
				return err
			}
			// Cleaning the link text would change traversal through alias/../target.
			target = parent + string(filepath.Separator) + text
		}
	} else {
		var err error
		target, err = utils.ResolveLinkTarget(src)
		if err != nil {
			return err
		}
	}
	if err := recreateLink(src, target, dst); err != nil {
		return err
	}
	if err := os.Remove(src); err != nil {
		// Roll back the newly created entry; neither removal follows the link.
		os.Remove(dst)
		return err
	}
	return nil
}

// recreateLink creates at dst a link to target of the same kind as the one at
// src. A junction stays a junction: a symlink would need Developer Mode or
// elevation on Windows, which the junction was chosen to avoid.
func recreateLink(src, target, dst string) error {
	if utils.IsJunction(src) {
		return utils.CreateJunction(dst, target)
	}
	return os.Symlink(target, dst)
}

// RestoreAgent restores agent files from a trashed directory back to the agent source.
// Unlike Restore (which moves the whole directory), this copies individual files
// from the trashed directory to destDir (since agents are file-based, not directory-based).
func RestoreAgent(entry *TrashEntry, destDir string) error {
	if err := validateTrashName(entry.Name); err != nil {
		return fmt.Errorf("invalid trash entry name: %w", err)
	}

	// Reconstruct subdirectory for nested agents (e.g., "demo/my-agent" → destDir/demo/)
	targetDir := destDir
	if subDir := filepath.Dir(entry.Name); subDir != "." {
		targetDir = filepath.Join(destDir, subDir)
	}

	if err := ensureUnderBase(destDir, targetDir); err != nil {
		return fmt.Errorf("restore path unsafe: %w", err)
	}

	// Read files from the trashed directory
	entries, err := os.ReadDir(entry.Path)
	if err != nil {
		return fmt.Errorf("failed to read trashed agent: %w", err)
	}
	// A skill from a source folder named "agents" lands among the trashed agents.
	// Only files are restored below, so its subfolders would be lost.
	for _, e := range entries {
		if e.IsDir() || e.Name() == "SKILL.md" {
			return fmt.Errorf("'%s' is a skill, not an agent; copy it back by hand from %s", entry.Name, entry.Path)
		}
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create agent destination: %w", err)
	}

	for _, e := range entries {
		srcPath := filepath.Join(entry.Path, e.Name())
		destPath := filepath.Join(targetDir, e.Name())

		if _, statErr := os.Stat(destPath); statErr == nil {
			return fmt.Errorf("'%s' already exists in %s", e.Name(), targetDir)
		}

		// Try rename, fallback to copy
		if renameErr := os.Rename(srcPath, destPath); renameErr != nil {
			data, readErr := os.ReadFile(srcPath)
			if readErr != nil {
				return fmt.Errorf("failed to read %s: %w", e.Name(), readErr)
			}
			if writeErr := os.WriteFile(destPath, data, 0644); writeErr != nil {
				return fmt.Errorf("failed to write %s: %w", e.Name(), writeErr)
			}
		}
	}

	// Remove the trashed directory
	if removeErr := os.RemoveAll(entry.Path); removeErr != nil {
		return fmt.Errorf("restored but failed to remove trash entry: %w", removeErr)
	}

	return nil
}

// parseTrashName splits "skillname_YYYY-MM-DD_HH-MM-SS" into name and timestamp.
func parseTrashName(dirName string) (string, string) {
	// Timestamp format: YYYY-MM-DD_HH-MM-SS (19 chars)
	const tsLen = 19 // "2006-01-02_15-04-05"
	// Need at least "x_" + timestamp
	if len(dirName) < tsLen+2 {
		return "", ""
	}

	// The timestamp is always the last 19 characters, preceded by "_"
	sep := len(dirName) - tsLen - 1
	if dirName[sep] != '_' {
		return "", ""
	}

	name := dirName[:sep]
	ts := dirName[sep+1:]

	// Validate timestamp format
	if _, err := time.Parse(trashTimeLayout, ts); err != nil {
		return "", ""
	}

	return name, ts
}

// dirSize calculates total size of a directory.
func dirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

// copyDir copies a directory recursively.
func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	if err := os.Mkdir(dst, 0755); err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		info, err := os.Lstat(srcPath)
		if err != nil {
			continue
		}

		// Preserve link text without copying the target. Junctions may need
		// ResolveLinkTarget, as in moveLink, and are recreated as junctions.
		if utils.IsLinkMode(srcPath, info.Mode()) {
			target, err := os.Readlink(srcPath)
			if err != nil {
				target, err = utils.ResolveLinkTarget(srcPath)
			}
			if err != nil {
				return err
			}
			if err := recreateLink(srcPath, target, dstPath); err != nil {
				return err
			}
			continue
		}

		if info.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else if info.Mode().IsRegular() {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// copyFile copies a single file.
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	srcInfo, err := srcFile.Stat()
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
