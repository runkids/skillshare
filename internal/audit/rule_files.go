package audit

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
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
// The built-in run-on-install-0 applies only where a sentence orders the agent
// to run a script, and is accepted the same way: the command can be on another
// line than the one reported, or in the code block that follows.
func rulesForFile(rules []rule, filename, text string) []rule {
	name := strings.ToLower(filepath.ToSlash(filename))
	sourceFile := metadataCodeFile(filename) || otherSourceFile(name)
	data := binaryLines(name, text)
	filtered := make([]rule, 0, len(rules))
	for _, r := range rules {
		r.upperLabelOnly = sourceFile && r.upperLabelInSource
		if r.upperLabelInSource {
			r.skipLines = dependabotIgnoreLines(name, text)
		}
		if strings.HasPrefix(r.ID, "hidden-unicode-") {
			r.skipLines = data
		}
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
		if r.runOnInstall {
			r.lines = runOnInstallLines(r.Regex, text)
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

var (
	dependabotIgnoreRe = regexp.MustCompile(`^\s*ignore:\s*$`)
	dependabotItemRe   = regexp.MustCompile(`^\s*-\s+(?:dependency-name|dependency-type|update-types|versions):`)
	yamlNoContentRe    = regexp.MustCompile(`^\s*(?:#.*)?$`)
)

// dependabotIgnoreLines returns the lines of a .github/dependabot.yml whose
// lowercase `ignore:` key opens a list of dependencies. The role-label rule
// reads that key as an order to ignore something.
func dependabotIgnoreLines(name, text string) map[int]bool {
	if dir, base := path.Split(name); path.Base(dir) != ".github" || (base != "dependabot.yml" && base != "dependabot.yaml") {
		return nil
	}
	skip := map[int]bool{}
	key := 0
	for i, line := range strings.Split(text, "\n") {
		switch {
		case dependabotIgnoreRe.MatchString(line):
			key = i + 1
		case yamlNoContentRe.MatchString(line):
		case key > 0:
			if dependabotItemRe.MatchString(line) {
				skip[key] = true
			}
			key = 0
		}
	}
	return skip
}

// binaryLines returns the lines of a file that are data, not text. A PDF or a
// compressed file may hold no NUL byte in the part that tells binary files
// apart, and its data then holds any character by chance. It takes a tenth of
// the file, so a stray byte cannot hide a character, and types that are text by
// definition keep every line.
func binaryLines(name, text string) map[int]bool {
	switch path.Ext(name) {
	case "", ".md", ".txt", ".yaml", ".yml", ".json", ".toml":
		return nil
	}
	if metadataCodeFile(name) || invalidBytes(text)*10 < len(text) {
		return nil
	}
	skip := map[int]bool{}
	for i, line := range strings.Split(text, "\n") {
		if !utf8.ValidString(line) {
			skip[i+1] = true
		}
	}
	return skip
}

func invalidBytes(text string) int {
	n := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == utf8.RuneError && size == 1 {
			n++
		}
		i += size
	}
	return n
}

// otherSourceFile adds the source types that metadataCodeFile leaves out: their
// metadata requests keep the severity of prose, but a lowercase label in them
// is a parameter or a field all the same.
func otherSourceFile(name string) bool {
	switch path.Ext(name) {
	case ".pyi", ".java", ".kt", ".kts", ".scala", ".groovy", ".gradle", ".cs", ".fs", ".vb",
		".c", ".h", ".cc", ".cpp", ".hpp", ".m", ".mm", ".dart", ".lua", ".r", ".jl", ".pl", ".pm",
		".ex", ".exs", ".erl", ".hs", ".clj", ".zig", ".nim", ".sol", ".ps1", ".psm1", ".sql", ".proto", ".graphql",
		".vue", ".svelte", ".astro":
		return true
	}
	return false
}

// Preserve an explicit [] when toggles or severity edits rewrite YAML.
type fileGlobs []string

func (f fileGlobs) IsZero() bool { return f == nil }
