package hooks

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// filesToken stands for an entry's script folder in a command, with an optional file
// under it.
var filesToken = regexp.MustCompile(`\{files\}(/[A-Za-z0-9_][A-Za-z0-9_.-]*)?`)

// shellCode ends the text before a quoted string that a shell reads as code. Other
// programs have a -c too, such as "wc -c", and take the string as it is.
var shellCode = regexp.MustCompile(`(?:^|[\s;&|(/` + "`" + `])(?:(?:ba|da|z|k)?sh(?:\.exe)?(?:\s+(?:-o\s+\w+|-\S+))*\s+-[A-Za-z]*c|(?:su|script|flock)\s[^;&|]*-[A-Za-z]*c|eval)\s+$`)

// heredoc is the word after "<<" that ends the lines below it.
var heredoc = regexp.MustCompile(`^<<-?\s*(?:'([A-Za-z_]\w*)'|"([A-Za-z_]\w*)"|\\?([A-Za-z_]\w*))`)

// shellInput ends the text before the "<<" of a shell that runs the lines below.
var shellInput = regexp.MustCompile("(?:^|[\\s;&|(/`])(?:ba|da|z|k)?sh(?:\\s+-\\S+)*\\s*$")

// commandStart ends the text before a word that is a command of its own.
var commandStart = regexp.MustCompile("(?:^|[;&|({\n`]|\\s(?:then|do|else))\\s*$")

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

// shellIn is shell for a path that follows before in its command. Inside quotes it needs
// none of its own, except in code for another shell, which reads the path again.
func (r scriptRef) shellIn(before, file string) string {
	open := openShell(before)
	if len(open) == 0 {
		return r.shell(file)
	}
	quoted := ""
	switch in := open[len(open)-1]; in.kind {
	case '\'', '"':
		inner := before[in.start+1:]
		switch {
		case !shellCode.MatchString(before[:in.start]):
			switch {
			case in.kind == '\'' || strings.HasPrefix(r.project, "$"): // Gemini's root holds its own escapes
				quoted = string(in.kind) + r.shell(file) + string(in.kind)
			case r.project != "":
				quoted = strings.ReplaceAll(r.shell(file), `"`, "")
			case r.windows:
				return filepath.ToSlash(r.dir) + file
			default:
				quoted = doubleQuoted.Replace(r.dir + file)
			}
		case in.kind == '\'':
			return strings.ReplaceAll(r.shellIn(inner, file), "'", `'\''`)
		default:
			quoted = doubleQuoted.Replace(r.shellIn(unescaped.Replace(inner), file))
		}
	case '$':
		if shellCode.MatchString(before[:in.start]) {
			quoted = ansiQuoted.Replace(r.shell(file))
		} else {
			quoted = "'" + r.shell(file) + "$'"
		}
	default:
		quoted = r.shell(file)
	}
	// Between backticks and in a plain heredoc the shell takes one level of backslashes off first.
	ticks, lines := false, false
	for _, in := range open {
		switch in.kind {
		case '`':
			ticks = true
		case '<':
			// A project's root is a variable, which only another shell can still read later.
			head := before[:in.start]
			lines = !in.literal && (r.project == "" || shellInput.MatchString(head[:strings.LastIndex(head, "<<")]))
		case '(':
			lines = false // "$(…)" is read as it stands
		}
	}
	if ticks || lines {
		return backquoted.Replace(quoted)
	}
	return quoted
}

var (
	doubleQuoted = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")
	unescaped    = strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, `$`, "\\`", "`")
	ansiQuoted   = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	backquoted   = strings.NewReplacer(`\`, `\\`, `$`, `\$`, "`", "\\`")
)

// shellPart is a part of a command that is still open: a quote, "$(" or another
// parenthesis, a backtick, the lines of a heredoc, or a "case" up to its "esac".
type shellPart struct {
	kind  byte // one of ' " ( ` < c or $ for bash's $'…'
	start int
	end   string // the line that ends a heredoc
	// literal is a heredoc whose word is quoted, so the shell changes nothing in it.
	literal bool
}

// openShell lists the parts text leaves open, the innermost last. A quote inside "$(…)"
// is one of its own, whatever stands around it.
func openShell(text string) []shellPart {
	var open []shellPart
	last := func(kind byte) int {
		return slices.IndexFunc(open, func(in shellPart) bool { return in.kind == kind })
	}
	arithmetic := func() bool { // between "((" and "))", where "<<" shifts
		for i := 1; i < len(open); i++ {
			if open[i].kind == '(' && open[i-1].kind == '(' && open[i].start == open[i-1].start+1 {
				return true
			}
		}
		return false
	}
	var pending shellPart // a heredoc that starts on the next line
	for i := 0; i < len(text); i++ {
		if at := last('<'); at >= 0 && text[i-1] == '\n' {
			line, _, _ := strings.Cut(text[i:], "\n")
			if strings.TrimLeft(line, "\t") == open[at].end {
				open = open[:at]
				i += len(line)
				continue
			}
		}
		var in byte
		if len(open) > 0 {
			in = open[len(open)-1].kind
		}
		c := text[i]
		switch {
		case in == '\'':
			if c == '\'' {
				open = open[:len(open)-1]
			}
		case c == '\\':
			i++
		case in == '$':
			if c == '\'' {
				open = open[:len(open)-1]
			}
		case c == '"' && in == '"', c == ')' && in == '(':
			open = open[:len(open)-1]
		case c == '`' && last('`') >= 0:
			open = open[:last('`')]
		case c == '$' && strings.HasPrefix(text[i:], "$("):
			i++
			open = append(open, shellPart{kind: '(', start: i})
		case c == '"' || c == '`':
			open = append(open, shellPart{kind: c, start: i})
		case in == '"':
		case strings.HasPrefix(text[i:], "case ") && commandStart.MatchString(text[:i]):
			open = append(open, shellPart{kind: 'c', start: i}) // its patterns end in a ")" that closes nothing
			i += 3
		case in == 'c' && strings.HasPrefix(text[i:], "esac") && strings.IndexByte(" \t\n;", text[i-1]) >= 0:
			open = open[:len(open)-1]
			i += 3
		case strings.HasPrefix(text[i:], "$'"):
			open = append(open, shellPart{kind: '$', start: i})
			i++
		case c == '\'' || c == '(':
			open = append(open, shellPart{kind: c, start: i})
		case c == '#' && (i == 0 || strings.ContainsRune(" \t\n;&|(", rune(text[i-1]))):
			if end := strings.IndexByte(text[i:], '\n'); end >= 0 {
				i += end - 1
			} else {
				i = len(text)
			}
		case strings.HasPrefix(text[i:], "<<<"):
			i += 2
		case c == '<' && pending.end == "" && !arithmetic():
			if m := heredoc.FindStringSubmatch(text[i:]); m != nil {
				pending = shellPart{kind: '<', end: m[1] + m[2] + m[3], literal: m[3] == "" || strings.Contains(m[0], `\`)}
				i += len(m[0]) - 1
			}
		case c == '\n' && pending.end != "":
			pending.start = i
			open = append(open, pending)
			pending = shellPart{}
		}
	}
	return open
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
	// A quote that never closes was read wrongly, so nothing about the quotes is certain.
	known := !slices.ContainsFunc(openShell(text), func(in shellPart) bool { return strings.IndexByte(`"'$`, in.kind) >= 0 })
	var out strings.Builder
	last := 0
	for _, m := range filesToken.FindAllStringIndex(text, -1) {
		from, to := m[0], m[1]
		file := strings.TrimPrefix(text[from:to], "{files}")
		before := ""
		if known {
			before = text[:from]
			if open := openShell(before); len(open) > 0 && to < len(text) {
				in := open[len(open)-1]
				if in.start == from-1 && in.kind == text[to] && in.kind != '`' && !shellCode.MatchString(text[:in.start]) {
					from, to = from-1, to+1
					before = text[:from]
				}
			}
		}
		out.WriteString(text[last:from] + path(before, file))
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
