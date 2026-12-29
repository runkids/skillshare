package audit

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// files uses case-insensitive path.Match globs: basename globs match at any depth; globs with
// slashes are rooted at the skill directory. Recursive ** and escapes are not
// supported, so their meaning cannot silently differ across platforms.
func validateRuleFiles(files []string) error {
	for _, glob := range files {
		if glob == "" || strings.ContainsAny(glob, `\:`) || strings.Contains(glob, "**") || strings.HasPrefix(glob, "/") {
			return fmt.Errorf("invalid files glob %q: use relative slash-separated path.Match globs without ** or escapes", glob)
		}
		for _, part := range strings.Split(glob, "/") {
			if part == "" || part == "." || part == ".." {
				return fmt.Errorf("invalid files glob %q: empty, dot and parent segments are not allowed", glob)
			}
		}
		if _, err := path.Match(glob, ""); err != nil {
			return fmt.Errorf("invalid files glob %q: %w", glob, err)
		}
	}
	return nil
}

// rulesForFile returns the rules that apply to filename. In a source file a
// lowercase role-label word is a parameter, field or docstring entry
// (root: Path = Path("."), root: Repository root ...), which no value pattern
// can tell from prose, so the built-in prompt-injection-1 matches only
// uppercase labels there; a custom regex under that ID is used as written.
// The extension decides that, never a shebang: a text file must not be able to
// switch the check off. text is the file's content; in a JavaScript or
// TypeScript file the built-in dynamic-code-exec-0 reads it for RegExp constants.
// The built-in packed-code-exec-0 applies only to lines that also have data
// unpacked close by. Its findings are accepted for that content alone: the
// packed data can change while the line that runs it stays the same.
func rulesForFile(rules []rule, filename, text string) []rule {
	name := strings.ToLower(filepath.ToSlash(filename))
	sourceFile := metadataCodeFile(filename)
	filtered := make([]rule, 0, len(rules))
	for _, r := range rules {
		r.upperLabelOnly = sourceFile && r.upperLabelInSource
		if r.regexReceivers && jsSourceFile(filename) {
			r.fileExclude = regexReceiverExclude(text)
		}
		if r.packedCode {
			r.lines = packedCodeLines(r.Regex, filename, text)
			if len(r.lines) == 0 {
				continue
			}
			r.acceptanceContext = paddingTextDigest(text)
		}
		if len(r.Files) == 0 {
			filtered = append(filtered, r)
			continue
		}
		for _, glob := range r.Files {
			candidate := name
			if !strings.Contains(glob, "/") {
				candidate = path.Base(name)
			}
			if ok, _ := path.Match(strings.ToLower(glob), candidate); ok {
				filtered = append(filtered, r)
				break
			}
		}
	}
	return filtered
}

// Preserve an explicit [] when toggles or severity edits rewrite YAML.
type fileGlobs []string

func (f fileGlobs) IsZero() bool { return f == nil }
