package hooks

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
)

// filesToken stands for an entry's script folder in a command, with an optional file
// under it.
var filesToken = regexp.MustCompile(`\{files\}(/[A-Za-z0-9_][A-Za-z0-9_.-]*)?`)

// scriptFlag ends the text before a quoted string that another shell reads as code.
var scriptFlag = regexp.MustCompile(`(?:^|\s)-[A-Za-z]*c\s+$`)

// scriptRef writes a path inside an entry's script folder the way one Agent's hook
// commands can use it.
type scriptRef struct {
	// dir is the folder: absolute in the global scope, relative to the project root in
	// a project, whose hooks file may be committed and read on another machine.
	dir string
	// project is the shell word for a file in a project, with %s for its path; "" in the
	// global scope.
	project string
	windows bool
}

// projectScripts is how each Agent's documentation has a project hook name a file in the
// project. Gemini puts the root in already escaped, so it takes no quotes.
var projectScripts = map[string]string{
	"claude":      `"$CLAUDE_PROJECT_DIR/%s"`,
	"codex":       `"$(git rev-parse --show-toplevel)/%s"`,
	"gemini":      `$GEMINI_PROJECT_DIR/%s`,
	"droid":       `"$FACTORY_PROJECT_DIR"/%s`,
	"qwen":        `"$QWEN_PROJECT_DIR/%s"`,
	"copilot":     `./%s`,
	"cursor":      `./%s`,
	"muse":        `./%s`,
	"antigravity": `./%s`,
}

func (s *Service) scriptRef(agent, entry string) (scriptRef, error) {
	dir, err := s.scriptDir(agent, entry)
	if err != nil {
		return scriptRef{}, err
	}
	ref := scriptRef{dir: dir, windows: s.platform() == "windows"}
	if s.ProjectRoot == "" {
		return ref, nil
	}
	from := s.ProjectRoot
	if agent == "antigravity" {
		// Antigravity runs a hook in the folder that holds hooks.json.
		native, err := s.nativePath(agent)
		if err != nil {
			return scriptRef{}, err
		}
		from = filepath.Dir(native)
	}
	rel, err := filepath.Rel(from, dir)
	if err != nil {
		return scriptRef{}, err
	}
	ref.dir, ref.project = filepath.ToSlash(rel), projectScripts[agent]
	if ref.project == "" || agent == "codex" && !exists(filepath.Join(from, ".git")) {
		ref.project = "./%s"
	}
	return ref, nil
}

func (r scriptRef) shell(file string) string {
	switch {
	case r.project != "":
		return fmt.Sprintf(r.project, r.dir+file)
	case r.windows:
		// Double quotes and forward slashes read the same in cmd, PowerShell and sh.
		return `"` + filepath.ToSlash(r.dir) + file + `"`
	}
	return shellQuote(r.dir + file)
}

// shellIn is shell for a path that follows before in its command. Inside quotes it ends
// them around the path, or, in code for another shell, quotes the path for that shell.
func (r scriptRef) shellIn(before, file string) string {
	quote, start := openQuote(before)
	switch {
	case quote == 0:
		return r.shell(file)
	case scriptFlag.MatchString(before[:start]):
		inner := before[start+1:]
		if quote == '\'' {
			return strings.ReplaceAll(r.shellIn(inner, file), "'", `'\''`)
		}
		return doubleQuoted.Replace(r.shellIn(unescaped.Replace(inner), file))
	case quote == '"' && r.windows && r.project == "":
		return filepath.ToSlash(r.dir) + file // cmd has no way to join quoted parts
	}
	return string(quote) + r.shell(file) + string(quote)
}

var (
	doubleQuoted = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")
	unescaped    = strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, `$`, "\\`", "`")
)

// openQuote is the quote text leaves open and where it starts, 0 for none.
func openQuote(text string) (quote byte, start int) {
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\' && quote != '\'':
			i++
		case quote == 0 && (c == '\'' || c == '"'):
			quote, start = c, i
		case c == quote:
			quote = 0
		}
	}
	return quote, start
}

func (r scriptRef) plain(file string) string {
	if r.project != "" {
		return "./" + r.dir + file
	}
	return filepath.ToSlash(r.dir) + file
}

func (r scriptRef) powershell(file string) string {
	return "'" + strings.ReplaceAll(r.plain(file), "'", "''") + "'"
}

// replaceFilesToken puts each path in text for {files}. Quotes the user put around the
// whole path are replaced by the ones the path needs.
func replaceFilesToken(text string, path func(before, file string) string) string {
	var out strings.Builder
	last := 0
	for _, m := range filesToken.FindAllStringIndex(text, -1) {
		from, to := m[0], m[1]
		file := strings.TrimPrefix(text[from:to], "{files}")
		if quote, start := openQuote(text[:from]); quote != 0 && start == from-1 && to < len(text) && text[to] == quote && !scriptFlag.MatchString(text[:start]) {
			from, to = from-1, to+1
		}
		out.WriteString(text[last:from] + path(text[:from], file))
		last = to
	}
	return out.String() + text[last:]
}

// anywhere is a path written the same way wherever it stands in a command.
func anywhere(path func(file string) string) func(before, file string) string {
	return func(_, file string) string { return path(file) }
}

// expandFiles returns events with every {files} in a handler's command replaced by the
// entry's script folder. The given events, which the source also holds, stay as written.
func expandFiles(value any, ref scriptRef) any {
	switch v := value.(type) {
	case []any:
		out := make([]any, len(v))
		for i := range v {
			out[i] = expandFiles(v[i], ref)
		}
		return out
	case map[string]any:
		out := maps.Clone(v)
		for key, field := range v {
			text, isText := field.(string)
			switch {
			case !isText && key == "args":
				if args, ok := field.([]any); ok {
					out[key] = plainArgs(args, ref)
				}
			case !isText:
				out[key] = expandFiles(field, ref)
			case key == "command" || key == "bash":
				out[key] = replaceFilesToken(text, ref.shellIn)
			case key == "powershell":
				out[key] = replaceFilesToken(text, anywhere(ref.powershell))
			case key == "commandWindows" || key == "command_windows":
				win := ref
				win.windows = true
				if win.project != "" {
					win.project = `"./%s"` // cmd runs no $(git …)
				}
				out[key] = replaceFilesToken(text, win.shellIn)
			case key == "exec":
				out[key] = replaceFilesToken(text, anywhere(ref.plain))
			}
		}
		return out
	}
	return value
}

func plainArgs(args []any, ref scriptRef) []any {
	out := make([]any, len(args))
	for i, arg := range args {
		if text, ok := arg.(string); ok {
			out[i] = replaceFilesToken(text, anywhere(ref.plain))
		} else {
			out[i] = arg
		}
	}
	return out
}

// renderedEvents is a command binding's events as they are written to the Agent.
// {files} means the script folder only in a binding that has scripts; elsewhere it is
// the command's own text.
func (s *Service) renderedEvents(agent, entry string, b Binding) (map[string]any, error) {
	if len(b.Files) == 0 || len(b.Events) == 0 {
		return b.Events, nil
	}
	ref, err := s.scriptRef(agent, entry)
	if err != nil {
		return nil, err
	}
	events, ok := expandFiles(b.Events, ref).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("hook %s: events must be a mapping", entry)
	}
	if agent == "copilot" && s.ProjectRoot != "" {
		// Copilot documents "." as the repository root, and no default folder.
		for event, list := range events {
			items, _ := b.Events[event].([]any)
			for i, item := range list.([]any) {
				handler, _ := item.(map[string]any)
				if _, set := handler["cwd"]; handler != nil && !set && elementHash(handler) != elementHash(items[i]) {
					handler["cwd"] = "."
				}
			}
		}
	}
	return events, nil
}
