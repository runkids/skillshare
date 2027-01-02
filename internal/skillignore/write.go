package skillignore

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/utils"
)

// fileText restores the original signature. An edit can make a literal U+FEFF
// the first byte sequence in an unsigned file: leave a blank line before it
// so reading the file again does not mistake it for a signature.
func fileText(bom, content string) string {
	if bom == "" && utils.TrimBOM(content) != content {
		return "\n" + content
	}
	return bom + content
}

// AddPattern appends a pattern to a .skillignore file.
// Creates the file (and parent dirs) if it doesn't exist.
// Returns true if the pattern was added, false if it already existed.
func AddPattern(filePath, pattern string) (bool, error) {
	added, err := AddPatterns(filePath, []string{pattern})
	return added[pattern], err
}

// AddPatterns is AddPattern for several patterns with a single write. It
// returns the patterns it added.
func AddPatterns(filePath string, patterns []string) (map[string]bool, error) {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return nil, err
	}

	existing, _ := os.ReadFile(filePath)
	bom, content := utils.SplitBOM(string(existing))
	present := make(map[string]bool)
	for _, line := range strings.Split(content, "\n") {
		present[strings.TrimRight(line, " \t\r")] = true
	}

	added := make(map[string]bool)
	var b strings.Builder
	b.WriteString(content)
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		b.WriteString("\n")
	}
	for _, pattern := range patterns {
		if present[pattern] || added[pattern] {
			continue
		}
		added[pattern] = true
		b.WriteString(pattern + "\n")
	}
	if len(added) == 0 {
		return nil, nil
	}
	if err := os.WriteFile(filePath, []byte(fileText(bom, b.String())), 0644); err != nil {
		return nil, err
	}
	return added, nil
}

// RemovePattern removes all lines matching the exact pattern from a .skillignore file.
// Returns true if the pattern was found and removed, false if not found.
func RemovePattern(filePath, pattern string) (bool, error) {
	removed, err := RemovePatterns(filePath, []string{pattern})
	return removed[pattern], err
}

// RemovePatterns is RemovePattern for several patterns with a single write. It
// returns the patterns it found and removed.
func RemovePatterns(filePath string, patterns []string) (map[string]bool, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	remove := make(map[string]bool, len(patterns))
	for _, pattern := range patterns {
		remove[pattern] = true
	}
	removed := make(map[string]bool)
	var kept []string
	bom, content := utils.SplitBOM(string(data))
	for _, line := range strings.Split(content, "\n") {
		if trimmed := strings.TrimRight(line, " \t\r"); remove[trimmed] {
			removed[trimmed] = true
			continue
		}
		kept = append(kept, line)
	}
	if len(removed) == 0 {
		return nil, nil
	}

	result := strings.Join(kept, "\n")
	for strings.HasSuffix(result, "\n\n") {
		result = strings.TrimSuffix(result, "\n")
	}
	if err := os.WriteFile(filePath, []byte(fileText(bom, result)), 0644); err != nil {
		return nil, err
	}
	return removed, nil
}

// RenamePatterns rewrites every line that is exactly a key of renames, its
// anchored "/" form, or a "!" negation of either, to its value and reports
// whether any changed. A path renamed to a top-level name gets a leading "/",
// since a line without "/" would match that name at any depth. Lines keep
// their place: with negations the last matching rule wins, so a removed and
// re-added line would change what the file means.
func RenamePatterns(content string, renames map[string]string) (string, bool) {
	bom, content := utils.SplitBOM(content)
	lines := strings.Split(content, "\n")
	changed := false
	for i, line := range lines {
		pattern := strings.TrimRight(line, " \t\r")
		negation := strings.HasPrefix(pattern, "!")
		pattern = strings.TrimPrefix(pattern, "!")
		if to, ok := renames[strings.TrimPrefix(pattern, "/")]; ok {
			bare := strings.Contains(pattern, "/") && !strings.Contains(to, "/")
			if bare || strings.HasPrefix(pattern, "/") {
				to = "/" + to
			}
			if negation {
				to = "!" + to
			}
			lines[i], changed = to, true
		}
	}
	return fileText(bom, strings.Join(lines, "\n")), changed
}

// HasPattern returns true if the exact pattern exists in a .skillignore file.
func HasPattern(filePath, pattern string) bool {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}

	for _, line := range FileLines(string(data)) {
		if strings.TrimRight(line, " \t\r") == pattern {
			return true
		}
	}
	return false
}
