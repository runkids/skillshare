package hooks

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"strings"
)

// filesToken stands for an entry's script folder in a command, with an optional file
// under it. Quotes the user put around the whole path are replaced by the ones the
// expanded path needs.
var filesToken = regexp.MustCompile(`"\{files\}(/[A-Za-z0-9_][A-Za-z0-9_.-]*)?"|'\{files\}(/[A-Za-z0-9_][A-Za-z0-9_.-]*)?'|\{files\}(/[A-Za-z0-9_][A-Za-z0-9_.-]*)?`)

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

func (r scriptRef) plain(file string) string {
	if r.project != "" {
		return "./" + r.dir + file
	}
	return filepath.ToSlash(r.dir) + file
}

func (r scriptRef) powershell(file string) string {
	return "'" + strings.ReplaceAll(r.plain(file), "'", "''") + "'"
}

func replaceFilesToken(text string, path func(file string) string) string {
	return filesToken.ReplaceAllStringFunc(text, func(match string) string {
		return path(strings.TrimPrefix(strings.Trim(match, `"'`), "{files}"))
	})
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
				out[key] = replaceFilesToken(text, ref.shell)
			case key == "powershell":
				out[key] = replaceFilesToken(text, ref.powershell)
			case key == "commandWindows" || key == "command_windows":
				win := ref
				win.windows = true
				out[key] = replaceFilesToken(text, win.shell)
			case key == "exec":
				out[key] = replaceFilesToken(text, ref.plain)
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
			out[i] = replaceFilesToken(text, ref.plain)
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
