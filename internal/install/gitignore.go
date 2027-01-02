package install

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	gitignoreMarkerStart = "# BEGIN SKILLSHARE MANAGED - DO NOT EDIT"
	gitignoreMarkerEnd   = "# END SKILLSHARE MANAGED"
)

// UpdateGitIgnore adds an entry to the .gitignore file in the given directory.
// If the entry already exists, it does nothing.
// Creates the .gitignore file if it doesn't exist.
func UpdateGitIgnore(dir, entry string) error {
	gitignorePath := filepath.Join(dir, ".gitignore")

	// Normalize to forward slashes (Windows paths use backslashes)
	entry = strings.ReplaceAll(entry, "\\", "/")

	// Ensure entry ends with / for directory
	if !strings.HasSuffix(entry, "/") {
		entry = entry + "/"
	}

	lines, err := readGitignoreLines(gitignorePath)
	if err != nil {
		return err
	}

	lines, startIdx, endIdx := ensureMarkerBlock(lines)
	if containsGitignoreEntry(lines[startIdx+1:endIdx], entry) {
		return nil
	}

	updated := make([]string, 0, len(lines)+1)
	updated = append(updated, lines[:endIdx]...)
	updated = append(updated, entry)
	updated = append(updated, lines[endIdx:]...)

	return writeGitignoreLines(gitignorePath, updated)
}

// UpdateGitIgnoreBatch adds multiple directory entries to the .gitignore file in one read/write pass.
// Each entry gets a trailing "/" appended (directory mode).
func UpdateGitIgnoreBatch(dir string, entries []string) error {
	normalized := make([]string, 0, len(entries))
	for _, entry := range entries {
		entry = strings.ReplaceAll(entry, "\\", "/")
		if !strings.HasSuffix(entry, "/") {
			entry += "/"
		}
		normalized = append(normalized, GitignorePathPattern(entry))
	}
	return addGitIgnoreEntries(dir, normalized)
}

// UpdateGitIgnoreFiles adds file entries (not directories) to .gitignore without appending
// a trailing slash. Use this instead of UpdateGitIgnoreBatch when ignoring specific files
// like "config.yaml" rather than directories.
func UpdateGitIgnoreFiles(dir string, entries []string) error {
	normalized := make([]string, 0, len(entries))
	for _, entry := range entries {
		normalized = append(normalized, GitignorePathPattern(strings.ReplaceAll(entry, "\\", "/")))
	}
	return addGitIgnoreEntries(dir, normalized)
}

var gitignoreLiteralReplacer = strings.NewReplacer(
	`\`, `\\`,
	`*`, `\*`,
	`?`, `\?`,
	`[`, `\[`,
	`]`, `\]`,
	` `, `\ `,
)

// GitignorePathPattern escapes glob characters in a slash-separated path,
// preserving the leading and trailing slashes used by managed directory rules.
func GitignorePathPattern(rel string) string {
	if !strings.ContainsAny(rel, "*?[") {
		return rel
	}
	return gitignoreLiteralReplacer.Replace(rel)
}

// GitignoreLiteralPattern returns an anchored .gitignore pattern without a
// trailing slash for the relative path rel. Unlike a directory-only rule
// ending in "/", it matches both symlinks and directories at that exact path,
// and escapes gitignore metacharacters so literal names are ignored reliably.
func GitignoreLiteralPattern(rel string) string {
	rel = strings.ReplaceAll(rel, `\`, `/`)
	rel = strings.TrimPrefix(strings.TrimSuffix(rel, "/"), "/")
	if rel == "" {
		return ""
	}
	return "/" + gitignoreLiteralReplacer.Replace(rel)
}

// UpdateGitIgnoreLink adds an anchored literal entry without a trailing slash
// to the managed .gitignore block in dir, so Git ignores a symlink (or
// directory) at that path. If a managed directory-only entry (".../") already
// exists for the same path, it is upgraded in place because a trailing slash
// does not ignore symlinks in Git.
func UpdateGitIgnoreLink(dir, entry string) error {
	if strings.ContainsAny(entry, "\r\n") {
		return fmt.Errorf("a path containing a line break cannot be ignored")
	}
	pattern := GitignoreLiteralPattern(entry)
	if pattern == "" {
		return nil
	}
	gitignorePath := filepath.Join(dir, ".gitignore")

	lines, err := readGitignoreLines(gitignorePath)
	if err != nil {
		return err
	}

	lines, startIdx, endIdx := ensureMarkerBlock(lines)
	key := gitignoreKey(pattern)
	needsEscape := strings.ContainsAny(key, `*?[]\`) || strings.HasSuffix(key, " ")

	replaced := false
	for i := startIdx + 1; i < endIdx; i++ {
		if gitignoreKey(lines[i]) != key {
			continue
		}
		trimmed := trimUnescapedSpace(lines[i])
		if trimmed == pattern {
			return nil
		}
		if !strings.HasSuffix(trimmed, "/") && !needsEscape && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "!") {
			// Keep an existing non-directory rule (e.g. unanchored "skills/_team")
			// so older versions do not flip it back and forth.
			return nil
		}
		lines[i] = pattern
		replaced = true
	}
	if replaced {
		return writeGitignoreLines(gitignorePath, lines)
	}

	updated := make([]string, 0, len(lines)+1)
	updated = append(updated, lines[:endIdx]...)
	updated = append(updated, pattern)
	updated = append(updated, lines[endIdx:]...)

	return writeGitignoreLines(gitignorePath, updated)
}

// addGitIgnoreEntries is the shared implementation for adding entries to .gitignore.
// Entries must be pre-normalized (slashes, trailing slash policy already applied).
func addGitIgnoreEntries(dir string, entries []string) error {
	gitignorePath := filepath.Join(dir, ".gitignore")

	lines, err := readGitignoreLines(gitignorePath)
	if err != nil {
		return err
	}

	lines, startIdx, endIdx := ensureMarkerBlock(lines)
	managed := lines[startIdx+1 : endIdx]

	existing := make(map[string]int, len(managed))
	for i, line := range managed {
		existing[gitignoreKey(line)] = i
	}

	var newEntries []string
	repaired := false
	for _, entry := range entries {
		if i, ok := existing[gitignoreKey(entry)]; ok {
			// Older installs wrote literal paths as globs. Keep link rules intact.
			if raw := managed[i]; raw != entry && GitignorePathPattern(raw) == entry {
				managed[i] = entry
				repaired = true
			}
			continue
		}
		newEntries = append(newEntries, entry)
	}

	if !repaired && len(newEntries) == 0 {
		return nil
	}

	updated := make([]string, 0, len(lines)+len(newEntries))
	updated = append(updated, lines[:endIdx]...)
	updated = append(updated, newEntries...)
	updated = append(updated, lines[endIdx:]...)

	return writeGitignoreLines(gitignorePath, updated)
}

// RemoveFromGitIgnore removes an entry from the .gitignore file.
// Returns true if the entry was found and removed.
func RemoveFromGitIgnore(dir, entry string) (bool, error) {
	gitignorePath := filepath.Join(dir, ".gitignore")

	// Normalize to forward slashes (Windows paths use backslashes)
	entry = strings.ReplaceAll(entry, "\\", "/")

	// Ensure entry ends with / for directory
	if !strings.HasSuffix(entry, "/") {
		entry = entry + "/"
	}

	lines, err := readGitignoreLines(gitignorePath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	startIdx, endIdx := findMarkerBlock(lines)
	if startIdx == -1 || endIdx == -1 || startIdx >= endIdx {
		return false, nil
	}

	found := false
	for i := startIdx + 1; i < endIdx; i++ {
		if gitignoreKey(lines[i]) == gitignoreKey(entry) {
			found = true
			continue
		}
	}

	if !found {
		return false, nil
	}

	updated := make([]string, 0, len(lines))
	updated = append(updated, lines[:startIdx+1]...)
	for i := startIdx + 1; i < endIdx; i++ {
		if gitignoreKey(lines[i]) == gitignoreKey(entry) {
			continue
		}
		updated = append(updated, lines[i])
	}
	updated = append(updated, lines[endIdx:]...)

	if err := writeGitignoreLines(gitignorePath, updated); err != nil {
		return false, err
	}

	return true, nil
}

// RemoveFromGitIgnoreBatch removes multiple entries from .gitignore in one read/write pass.
// Returns the number of entries actually removed.
func RemoveFromGitIgnoreBatch(dir string, entries []string) (int, error) {
	gitignorePath := filepath.Join(dir, ".gitignore")

	lines, err := readGitignoreLines(gitignorePath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	startIdx, endIdx := findMarkerBlock(lines)
	if startIdx == -1 || endIdx == -1 || startIdx >= endIdx {
		return 0, nil
	}

	removeSet := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		removeSet[gitignoreKey(strings.ReplaceAll(entry, "\\", "/"))] = struct{}{}
	}

	removed := 0
	updated := make([]string, 0, len(lines))
	updated = append(updated, lines[:startIdx+1]...)
	for i := startIdx + 1; i < endIdx; i++ {
		if _, ok := removeSet[gitignoreKey(lines[i])]; ok {
			removed++
			continue
		}
		updated = append(updated, lines[i])
	}
	updated = append(updated, lines[endIdx:]...)

	if removed == 0 {
		return 0, nil
	}

	if err := writeGitignoreLines(gitignorePath, updated); err != nil {
		return 0, err
	}
	return removed, nil
}

// MoveGitIgnoreEntries renames managed .gitignore entries, a map of old to new
// path: what moved away is not ignored any more, and what was ignored stays so.
func MoveGitIgnoreEntries(dir string, moved map[string]string) error {
	var renamed []string
	for _, from := range slices.Sorted(maps.Keys(moved)) {
		removed, err := RemoveFromGitIgnore(dir, from)
		if err != nil {
			return err
		}
		if removed {
			renamed = append(renamed, moved[from])
		}
	}
	return UpdateGitIgnoreBatch(dir, renamed)
}

// ManagedGitIgnoreEntries lists the paths in the managed block of dir's
// .gitignore, without leading or trailing slashes.
func ManagedGitIgnoreEntries(dir string) ([]string, error) {
	lines, err := readGitignoreLines(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return nil, err
	}
	start, end := findMarkerBlock(lines)
	if start == -1 || end == -1 {
		return nil, nil
	}
	var entries []string
	for _, line := range lines[start+1 : end] {
		if key := gitignoreKey(line); key != "" {
			entries = append(entries, key)
		}
	}
	return entries, nil
}

// GitignoreContains checks if an entry exists in .gitignore (with or without trailing slash).
func GitignoreContains(path, entry string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if gitignoreKey(scanner.Text()) == gitignoreKey(entry) {
			return true, nil
		}
	}

	return false, scanner.Err()
}

func readGitignoreLines(path string) ([]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read .gitignore: %w", err)
	}

	normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return lines, nil
}

func writeGitignoreLines(path string, lines []string) error {
	content := strings.Join(lines, "\n")
	if content != "" {
		content += "\n"
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write .gitignore: %w", err)
	}
	return nil
}

func findMarkerBlock(lines []string) (int, int) {
	startIdx := -1
	endIdx := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == gitignoreMarkerStart {
			startIdx = i
			break
		}
	}
	if startIdx == -1 {
		return -1, -1
	}
	for i := startIdx + 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == gitignoreMarkerEnd {
			endIdx = i
			break
		}
	}
	return startIdx, endIdx
}

func ensureMarkerBlock(lines []string) ([]string, int, int) {
	startIdx, endIdx := findMarkerBlock(lines)
	if startIdx != -1 && endIdx != -1 && startIdx < endIdx {
		return lines, startIdx, endIdx
	}

	if len(lines) > 0 {
		lines = append(lines, "")
	}
	startIdx = len(lines)
	lines = append(lines, gitignoreMarkerStart, gitignoreMarkerEnd)
	endIdx = startIdx + 1
	return lines, startIdx, endIdx
}

func containsGitignoreEntry(lines []string, entry string) bool {
	for _, line := range lines {
		if gitignoreKey(line) == gitignoreKey(entry) {
			return true
		}
	}
	return false
}

// gitignoreKey is the path an entry names, so one path has one entry: a
// leading slash only anchors it (older versions wrote "logs/", newer ones
// "/logs/"), a trailing slash only marks a directory, and backslash escapes
// (such as "\ " or "\*") refer to their literal characters.
func gitignoreKey(entry string) string {
	s := unescapeGitignore(trimUnescapedSpace(entry))
	return strings.TrimSuffix(strings.TrimPrefix(s, "/"), "/")
}

// trimUnescapedSpace trims ASCII whitespace from s while preserving trailing
// spaces escaped by a preceding backslash (as in gitignore's "\ ").
func trimUnescapedSpace(s string) string {
	s = strings.TrimLeft(s, " \t\r\n")
	for len(s) > 0 {
		last := s[len(s)-1]
		if last != ' ' && last != '\t' && last != '\r' && last != '\n' {
			break
		}
		bs := 0
		for i := len(s) - 2; i >= 0 && s[i] == '\\'; i-- {
			bs++
		}
		if bs%2 == 1 {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

func unescapeGitignore(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// MergeManagedGitignore combines tracked paths and lets Git merge the user's
// rules. Missing or ambiguous markers on either side require manual review.
func MergeManagedGitignore(base, ours, theirs []byte) ([]byte, bool) {
	type block struct {
		lines      []string
		start, end int
	}
	var blocks [3]block
	for i, data := range [][]byte{base, ours, theirs} {
		text := string(data)
		if strings.ContainsRune(text, 0) {
			return nil, false
		}
		lines := strings.Split(text, "\n")
		start, end := findMarkerBlock(lines)
		if i == 0 && !strings.Contains(text, gitignoreMarkerStart) && !strings.Contains(text, gitignoreMarkerEnd) {
			// Both machines appended their first block. Give Git the same
			// insertion point so a one-sided user edit can merge cleanly.
			for len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			lines, start, end = ensureMarkerBlock(lines)
			lines = append(lines, "")
			text = strings.Join(lines, "\n")
		}
		if start < 0 || end < 0 || strings.Count(text, gitignoreMarkerStart) != 1 || strings.Count(text, gitignoreMarkerEnd) != 1 {
			return nil, false
		}
		blocks[i] = block{lines, start, end}
	}

	// Retain additions from either machine, but don't resurrect a path
	// removed from the common ancestor by an uninstall.
	var entries []string
	var present [3]map[string]bool
	for i, b := range blocks {
		present[i] = make(map[string]bool)
		for _, line := range b.lines[b.start+1 : b.end] {
			key := strings.TrimSuffix(line, "\r")
			if i != 0 && !present[1][key] && !present[2][key] {
				entries = append(entries, key)
			}
			present[i][key] = true
		}
	}
	var merged []string
	for _, line := range entries {
		if !present[0][line] || (present[1][line] && present[2][line]) {
			merged = append(merged, line)
		}
	}

	// Give Git identical blocks so only changes outside them can conflict.
	var versions [3][]byte
	for i, b := range blocks {
		lines := append([]string{}, b.lines[:b.start+1]...)
		for _, line := range merged {
			if strings.HasSuffix(b.lines[b.start], "\r") {
				line += "\r"
			}
			lines = append(lines, line)
		}
		lines = append(lines, b.lines[b.end:]...)
		versions[i] = []byte(strings.Join(lines, "\n"))
	}
	data, conflict, err := mergeFile(versions[0], versions[1], versions[2])
	return data, err == nil && !conflict
}
