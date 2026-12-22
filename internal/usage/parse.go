package usage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// claudeLoad opens the note Claude Code adds to the conversation each time a skill
// loads, whether Claude called it or the user typed its name.
const claudeLoad = "Base directory for this skill: "

type claudeLine struct {
	Type            string    `json:"type"`
	IsMeta          bool      `json:"isMeta"`
	UUID            string    `json:"uuid"`
	Timestamp       time.Time `json:"timestamp"`
	SourceToolUseID string    `json:"sourceToolUseID"`
	Message         struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

func parseClaude(lines *lineReader, _ string) []Event {
	var events []Event
	marker := []byte(claudeLoad)
	for {
		line, ok := lines.next()
		if !ok {
			return events
		}
		if !bytes.Contains(line, marker) {
			continue
		}
		var l claudeLine
		if json.Unmarshal(line, &l) != nil || l.Type != "user" || !l.IsMeta || l.Timestamp.IsZero() {
			continue
		}
		var parts []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(l.Message.Content, &parts) != nil || len(parts) == 0 || parts[0].Type != "text" {
			continue
		}
		dir, found := strings.CutPrefix(parts[0].Text, claudeLoad)
		if !found {
			continue
		}
		dir, _, _ = strings.Cut(dir, "\n")
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		// The note follows a Skill tool call when Claude loaded the skill, and
		// stands alone when the user typed its name.
		who := ByUser
		if l.SourceToolUseID != "" {
			who = ByAgent
		}
		events = append(events, Event{Dir: filepath.Clean(dir), At: l.Timestamp, Who: who, ID: l.UUID})
	}
}

// Codex, Pi and Oh My Pi have no skill tool: the agent reads SKILL.md with its
// ordinary file tools, so a load is a tool call that names a SKILL.md path.
var skillFile = func() *regexp.Regexp {
	chars := `\p{L}\p{N}_~.@+/${},#%-`
	if runtime.GOOS == "windows" {
		chars += `\\:`
	}
	return regexp.MustCompile(`([` + chars + `]+)[/\\]SKILL\.md\b`)
}()

// quotedSkillFile is a path a command line quotes, which may hold spaces.
var quotedSkillFile = regexp.MustCompile(`["']([^"'\n]+)[/\\]SKILL\.md["']`)

// callDir is the folder a tool call written as code says it runs in.
var callDir = regexp.MustCompile(`\b(?:workdir|cwd)["']?\s*:\s*["']([^"'\n]+)["']`)

var skillFileName = []byte("SKILL.md")

// loads collects the skill folders named in a tool call, once per folder per log,
// at the time of the last read: an agent often reads one SKILL.md in several pieces.
type loads struct {
	home, cwd string
	seen      map[string]int // folder to its place in events
	events    []Event
}

// add records the skill folders named in the texts of one tool call. cwd is the
// folder the call runs in, when it names one other than the session's.
func (l *loads) add(texts []string, cwd string, at time.Time) {
	if at.IsZero() {
		return
	}
	switch {
	case cwd == "":
		cwd = l.cwd
	case !filepath.IsAbs(cwd) && l.cwd != "":
		cwd = filepath.Join(l.cwd, cwd)
	}
	for _, text := range texts {
		for _, dir := range skillDirsIn(text) {
			for _, home := range []string{"$HOME/", "${HOME}/"} {
				if rest, ok := strings.CutPrefix(dir, home); ok {
					dir = "~/" + rest
				}
			}
			switch {
			case strings.ContainsAny(dir, "${}"):
				// Some other variable: the folder cannot be known.
				continue
			case dir == "~" || strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`):
				if l.home == "" {
					continue
				}
				dir = filepath.Join(l.home, dir[1:])
			case !filepath.IsAbs(dir):
				if cwd == "" {
					continue
				}
				dir = filepath.Join(cwd, dir)
			}
			l.record(dir, at)
		}
	}
}

// record counts one read of the skill in dir, at most once per log.
func (l *loads) record(dir string, at time.Time) {
	dir = filepath.Clean(dir)
	if i, again := l.seen[dir]; again {
		if at.After(l.events[i].At) {
			l.events[i].At = at
		}
		return
	}
	l.seen[dir] = len(l.events)
	l.events = append(l.events, Event{Dir: dir, At: at})
}

// skillDirsIn finds the folders whose SKILL.md a text names. A text with spaces is
// one path, as a file tool's argument is, only when that file exists; a command
// line starting with a program's full path looks the same. A quoted path may hold
// spaces too. Anything else is read as a command line.
func skillDirsIn(text string) []string {
	if file := strings.TrimSpace(text); strings.ContainsAny(file, " \t") && filepath.IsAbs(file) &&
		filepath.Base(file) == "SKILL.md" && !strings.ContainsAny(file, "\n\"'") {
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			return []string{filepath.Dir(file)}
		}
	}
	var dirs []string
	// A quoted full path is taken whole and out of the text, so its pieces are not
	// read again as paths of their own.
	var rest strings.Builder
	end := 0
	for _, m := range quotedSkillFile.FindAllStringSubmatchIndex(text, -1) {
		dir := text[m[2]:m[3]]
		if !filepath.IsAbs(dir) && !strings.HasPrefix(dir, "~") {
			continue
		}
		// Code that adds a path to a variable, root+"/.agents/skills/x", names a
		// folder under one the log does not hold: almost always the project the
		// call runs in, so the path is read as relative to it.
		if strings.HasSuffix(strings.TrimRight(text[:m[0]], " "), "+") {
			dir = "." + dir
		}
		dirs = append(dirs, dir)
		rest.WriteString(text[end:m[0]])
		end = m[1]
	}
	rest.WriteString(text[end:])
	text = rest.String()
	for _, m := range skillFile.FindAllStringSubmatchIndex(text, -1) {
		dir, before := text[m[2]:m[3]], text[:m[0]]
		if strings.HasPrefix(dir, "/") {
			// A path that follows a quoted variable or a command's output is only
			// the end of one: "$HOME"/.agents/skills/x is not /.agents/skills/x.
			switch {
			case strings.HasSuffix(before, `"$HOME"`), strings.HasSuffix(before, `"${HOME}"`):
				dir = "~" + dir
			case endsExpansion(before):
				continue
			}
		}
		dirs = append(dirs, dir)
	}
	return dirs
}

// endsExpansion reports whether the text ends with something a shell joins to the
// path after it: a command's output, or a closing quote.
func endsExpansion(before string) bool {
	if before == "" {
		return false
	}
	switch before[len(before)-1] {
	case ')', '`':
		return true
	case '"', '\'':
		// An opening quote follows a space or stands first; a closing one does not.
		return len(before) > 1 && !strings.ContainsRune(" \t\n(=,[", rune(before[len(before)-2]))
	}
	return false
}

// callCwd is the folder a tool call names for itself, or "".
func callCwd(args any, texts []string) string {
	if m, ok := args.(map[string]any); ok {
		for _, key := range []string{"workdir", "cwd"} {
			if dir, _ := m[key].(string); dir != "" {
				return dir
			}
		}
	}
	for _, text := range texts {
		if m := callDir.FindStringSubmatch(text); m != nil {
			return m[1]
		}
	}
	return ""
}

// decoded is a tool call's arguments, which arrive as JSON inside a string.
func decoded(v any) any {
	if s, ok := v.(string); ok {
		var inner any
		if t := strings.TrimSpace(s); strings.HasPrefix(t, "{") && json.Unmarshal([]byte(t), &inner) == nil {
			return inner
		}
	}
	return v
}

// strs gathers every string inside a decoded JSON value, decoding strings that
// hold JSON themselves, as a tool call's arguments do.
func strs(v any, out *[]string) {
	switch x := v.(type) {
	case string:
		if s := strings.TrimSpace(x); strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
			var inner any
			if json.Unmarshal([]byte(s), &inner) == nil {
				strs(inner, out)
				return
			}
		}
		*out = append(*out, x)
	case []any:
		for _, item := range x {
			strs(item, out)
		}
	case map[string]any:
		for _, item := range x {
			strs(item, out)
		}
	}
}

type codexLine struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Payload   struct {
		Type      string `json:"type"`
		Name      string `json:"name"`
		Cwd       string `json:"cwd"`
		Input     any    `json:"input"`
		Arguments any    `json:"arguments"`
		Action    any    `json:"action"`
	} `json:"payload"`
}

// codexSkips reports a line whose own type can hold neither a tool call nor the session's
// folder. Codex writes that type ahead of the payload, so it is read without decoding the
// JSON: a "compacted" line repeats the conversation so far and can be tens of megabytes.
// A line that opens any other way is left to the decoder.
func codexSkips(start []byte) bool {
	head, _, _ := bytes.Cut(start[:min(len(start), 256)], []byte(`"payload"`))
	_, rest, _ := bytes.Cut(head, []byte(`"type":"`))
	kind, _, closed := bytes.Cut(rest, []byte(`"`))
	if !closed {
		return false
	}
	switch string(kind) {
	case "session_meta", "turn_context", "response_item":
		return false
	}
	return true
}

func parseCodex(lines *lineReader, home string) []Event {
	l := &loads{home: home, seen: map[string]int{}}
	lines.skip = codexSkips
	cwdKey := []byte(`"cwd"`)
	for {
		line, ok := lines.next()
		if !ok {
			return l.events
		}
		if !bytes.Contains(line, skillFileName) && !bytes.Contains(line, cwdKey) {
			continue
		}
		var c codexLine
		if json.Unmarshal(line, &c) != nil {
			continue
		}
		switch c.Type {
		case "session_meta", "turn_context":
			if c.Payload.Cwd != "" {
				l.cwd = c.Payload.Cwd
			}
		case "response_item":
			switch c.Payload.Type {
			case "custom_tool_call", "function_call", "local_shell_call":
			default:
				continue
			}
			// A patch names the files it writes, not the skills it loads.
			if c.Payload.Name == "apply_patch" {
				continue
			}
			for _, args := range []any{c.Payload.Input, c.Payload.Arguments, c.Payload.Action} {
				var texts []string
				strs(args, &texts)
				l.add(texts, callCwd(decoded(args), texts), c.Timestamp)
			}
		}
	}
}

type piLine struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Cwd       string    `json:"cwd"`
	Message   struct {
		Role     string `json:"role"`
		ToolName string `json:"toolName"`
		IsError  bool   `json:"isError"`
		Details  struct {
			ResolvedPath string `json:"resolvedPath"`
		} `json:"details"`
		Content []struct {
			Type      string `json:"type"`
			Name      string `json:"name"`
			Arguments any    `json:"arguments"`
		} `json:"content"`
	} `json:"message"`
}

// piReaders are the Pi tools that read files; the others name paths they write.
var piReaders = map[string]bool{"read": true, "bash": true, "codemode": true}

func parsePi(lines *lineReader, home string) []Event {
	return parsePiLog(lines, home, false)
}

// parseOmp reads Oh My Pi's logs, which keep Pi's format. Oh My Pi also reads a skill
// by URL, skill://<name>, which names no folder; the read's result records the file
// the URL resolved to.
func parseOmp(lines *lineReader, home string) []Event {
	return parsePiLog(lines, home, true)
}

// skillURL starts the path of an Oh My Pi read that names a skill, not a file.
const skillURL = "skill://"

func parsePiLog(lines *lineReader, home string, resolved bool) []Event {
	l := &loads{home: home, seen: map[string]int{}}
	sessionKey := []byte(`"type":"session"`)
	for {
		line, ok := lines.next()
		if !ok {
			return l.events
		}
		if !bytes.Contains(line, skillFileName) && !bytes.Contains(line, sessionKey) {
			continue
		}
		var p piLine
		if json.Unmarshal(line, &p) != nil {
			continue
		}
		if p.Type == "session" {
			l.cwd = p.Cwd
			continue
		}
		if p.Type != "message" {
			continue
		}
		if m := p.Message; resolved && m.Role == "toolResult" {
			if file := m.Details.ResolvedPath; m.ToolName == "read" && !m.IsError && filepath.IsAbs(file) && filepath.Base(file) == "SKILL.md" && !p.Timestamp.IsZero() {
				l.record(filepath.Dir(file), p.Timestamp)
			}
			continue
		}
		if p.Message.Role != "assistant" {
			continue
		}
		for _, part := range p.Message.Content {
			if part.Type != "toolCall" || !piReaders[part.Name] {
				continue
			}
			var texts []string
			strs(part.Arguments, &texts)
			texts = slices.DeleteFunc(texts, func(t string) bool { return strings.HasPrefix(strings.TrimSpace(t), skillURL) })
			l.add(texts, callCwd(decoded(part.Arguments), texts), p.Timestamp)
		}
	}
}
