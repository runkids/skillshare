package hooks

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"skillshare/internal/textdiff"
)

// word is one shell word of a command: its text without quotes, and where it ends in
// the command as written.
type word struct {
	text string
	end  int
}

// shellWords splits a command at unquoted spaces and operators. simple reports that it
// is one plain command, so its words are what runs.
func shellWords(command string) (words []word, simple bool) {
	simple = true
	var text strings.Builder
	var quote byte
	in := false
	flush := func(end int) {
		if in {
			words = append(words, word{text.String(), end})
			text.Reset()
			in = false
		}
	}
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
			if quote == '"' && (c == '`' || c == '$' && i+1 < len(command) && command[i+1] == '(') {
				simple = false
			}
			text.WriteByte(c)
		case c == '\'' || c == '"':
			quote, in = c, true
		case c == ' ' || c == '\t' || c == '\n':
			if c == '\n' {
				simple = false
			}
			flush(i)
		case strings.IndexByte(";|&<>()`{}[]*?", c) >= 0:
			simple = false
			flush(i)
		default:
			text.WriteByte(c)
			in = true
		}
	}
	flush(len(command))
	return words, simple
}

var (
	assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	// runners start another program or script, which is the one to name.
	runners = map[string]bool{"sh": true, "bash": true, "zsh": true, "fish": true, "dash": true, "ksh": true, "env": true, "exec": true, "command": true, "sudo": true, "nohup": true, "time": true, "node": true, "deno": true, "bun": true, "tsx": true, "python": true, "python3": true, "ruby": true, "perl": true, "php": true, "npx": true, "bunx": true, "uvx": true, "uv": true, "pnpm": true, "yarn": true, "npm": true, "run": true, "dlx": true, "pwsh": true, "powershell": true, "cmd": true}
	// keywords stand around the commands that run.
	keywords = map[string]bool{"if": true, "then": true, "elif": true, "else": true, "while": true, "until": true, "do": true, "fi": true, "done": true, "esac": true, "!": true}
	// tests and the heads and builtins of a script, where a command starts, name no program.
	// The same words inside an argument are left alone.
	tests    = regexp.MustCompile(`\[\[?\s.*?\s\]\]?`)
	builtins = regexp.MustCompile(`(^|[;&|({\n]\s*|\b(?:if|then|elif|else|while|until|do|!)\s+)(?:for\s+\w+\s+in\s[^;\n]*|case\s.*?\sin\s[^)]*\)|(?:test|exit|read|:)(?:\s[^;&|\n]*|[;&|\n]|$))`)
	// homePrefixes are the ways a command names the home folder. Scripts that run under
	// "set -u" give it an empty default.
	homePrefixes = []string{"~/", "$HOME/", "${HOME}/", "${HOME-}/", "${HOME:-}/"}
	// urlPath may be a credential itself, as in a webhook, and codeWord may be a token.
	urlPath  = regexp.MustCompile(`(?i)(https?://[^/\s"'*]*/)[^\s"';|&)]+`)
	codeWord = regexp.MustCompile(`[A-Za-z0-9_-]{8,}`)
	// signsIn finds a program that is given logins as plain words, which nothing tells apart
	// from its other arguments.
	signsIn  = regexp.MustCompile("(?:^|[\\s;&|(/\"'`])(?:curl|wget|https?|xh|docker|podman|gh|glab|aws|az|gcloud|vault|mysql|mysqladmin|mysqldump|psql|redis-cli|mongosh|sshpass|login)(?:\\.exe)?(?:[\\s\"']|$)")
	argument = regexp.MustCompile("[^\\s\"'`;|&()<>]+")
	// plainArgument is what a rule may keep of such a command: shell words, option names,
	// variables, and the host of a URL.
	plainArgument = regexp.MustCompile(`^(?:if|then|else|elif|fi|do|done|while|for|in|true|false|exit|cd|set|login|!|\[\[?|\]\]?|\d|--?|-[A-Za-z]|--[A-Za-z][A-Za-z-]*|\$\w+|\$\{\w+\}|/dev/null|https?://[\w.-]+(?::\d+)?/?)$`)
	argumentStart = regexp.MustCompile(`^(?:https?://[\w.-]+(?::\d+)?[/?#]|--[A-Za-z][A-Za-z-]*=|[A-Za-z_]\w*=|-)`)
	bareHost      = regexp.MustCompile(`^[\w-]+(?:\.[\w-]+)+(?::\d+)?/`)
	subcommand    = regexp.MustCompile(`^[a-z][a-z-]*$`)
	// services take a subcommand or two before their arguments.
	services = map[string]bool{"docker": true, "podman": true, "gh": true, "glab": true, "aws": true, "az": true, "gcloud": true, "vault": true}
	// common programs run hooks of many tools and of the user, so their name says nothing
	// about who wrote one.
	common = map[string]bool{"awk": true, "cargo": true, "cat": true, "cp": true, "curl": true, "date": true, "docker": true, "echo": true, "gh": true, "git": true, "go": true, "grep": true, "jq": true, "just": true, "make": true, "mv": true, "notify-send": true, "open": true, "osascript": true, "printf": true, "rm": true, "say": true, "sed": true, "task": true, "test": true, "touch": true, "wget": true, "afplay": true}
	// verbs are among them, but a tool may well call its own script that.
	verbs = map[string]bool{"run": true, "exec": true, "command": true, "time": true, "task": true, "test": true, "open": true, "date": true, "dlx": true}
	// systemDirs hold programs every machine has; a path below them names nobody.
	systemDirs = []string{"/bin/", "/sbin/", "/usr/bin/", "/usr/sbin/", "/dev/", "/tmp/", "/etc/", "/proc/"}
	// sharedDirs are home folders many programs write to, so the next part names one.
	sharedDirs = map[string]bool{".config": true, ".local": true, ".cache": true}
)

// sharedProgram reports a program many hooks run, wherever it is installed and whatever its
// version: naming it, or the folder of its version manager, would match them all.
func sharedProgram(text string) bool {
	name := strings.TrimSuffix(path.Base(slashed(text)), ".exe")
	plain := strings.TrimRight(name, "0123456789.")
	return !verbs[name] && (runners[name] || common[name] || runners[plain] || common[plain])
}

func slashed(text string) string { return strings.ReplaceAll(text, `\`, "/") }

// isPath reports a word that names a file by an absolute or home path.
func isPath(text string) bool {
	text = slashed(text)
	return strings.HasPrefix(text, "/") || slices.ContainsFunc(homePrefixes, func(p string) bool { return strings.HasPrefix(text, p) }) ||
		len(text) > 2 && text[1] == ':' && text[2] == '/'
}

// withoutArguments writes * for every argument that could be a credential.
func withoutArguments(command string) string {
	subcommands, option := 0, false
	return argument.ReplaceAllStringFunc(command, func(text string) string {
		name := text
		value := option // the word an option takes
		option = strings.HasPrefix(text, "-")
		for _, dir := range systemDirs[:4] {
			name = strings.TrimPrefix(name, dir)
		}
		switch {
		case services[name]:
			subcommands = 2
			return text
		case text == "login":
			subcommands = 0
			return text
		case subcommands > 0 && subcommand.MatchString(text):
			subcommands--
			return text
		}
		subcommands = 0
		if common[name] || runners[name] || signsIn.FindString(name) == name || plainArgument.MatchString(text) {
			return text
		}
		if host := bareHost.FindString(text); host != "" && !value {
			return host + "*"
		}
		return argumentStart.FindString(text) + "*"
	})
}

// programOf names the program behind a command and a rule matching the command. It
// skips shells and interpreters: "node *" would name every Node script.
func programOf(command string) (string, External) {
	words, simple := shellWords(command)
	exact := External{Command: command}
	// The rule is saved in the config and the log, where a credential must not go.
	if scrubbed := textdiff.Scrub(command); strings.Contains(scrubbed, textdiff.Mask) {
		exact.Command = strings.ReplaceAll(scrubbed, textdiff.Mask, "*")
		if !wildcard(exact.Command, command) {
			// Hiding a part of a URL may write the rest of it differently. Keep the ends both
			// have, which hold no credential.
			head, tail := 0, 0
			for head < min(len(scrubbed), len(command)) && scrubbed[head] == command[head] {
				head++
			}
			for tail < min(len(scrubbed), len(command))-head && scrubbed[len(scrubbed)-1-tail] == command[len(command)-1-tail] {
				tail++
			}
			exact.Command = command[:head] + "*" + command[len(command)-tail:]
		}
	}
	exact.Command = urlPath.ReplaceAllString(exact.Command, "$1*")
	exact.Command = codeWord.ReplaceAllStringFunc(exact.Command, func(text string) string {
		if strings.ContainsAny(text, "0123456789") && strings.ContainsFunc(text, unicode.IsLetter) {
			return "*"
		}
		return text
	})
	if signsIn.MatchString(command) {
		exact.Command = withoutArguments(command)
	}
	fits := func(name, pattern string) (string, External) {
		if strings.Trim(pattern, "*") != "" && wildcard(pattern, command) {
			return name, External{Command: pattern}
		}
		return name, exact
	}
	for i, w := range words {
		if i > 0 && words[i-1].text == "cd" || isPath(w.text) && sharedProgram(w.text) {
			continue
		}
		if !isPath(w.text) || slices.ContainsFunc(systemDirs, func(dir string) bool { return strings.HasPrefix(slashed(w.text), dir) }) {
			if simple && i == 0 && !runners[path.Base(slashed(w.text))] && !assignment.MatchString(w.text) {
				break
			}
			continue
		}
		parts := strings.Split(slashed(w.text), "/")
		for j, part := range parts[:len(parts)-1] {
			switch {
			case strings.HasSuffix(part, ".app"):
				return fits(strings.TrimSuffix(part, ".app"), "*"+part+"*")
			case sharedDirs[part] && j+2 < len(parts)-1 && part != ".local":
				return fits(parts[j+1], "*"+part+"/"+parts[j+1]+"/*")
			case strings.HasPrefix(part, ".") && len(part) > 1 && !sharedDirs[part] && !agentDirs[part]:
				return fits(part[1:], "*/"+part+"/*")
			}
		}
		name := parts[len(parts)-1]
		return fits(name, "*/"+name+afterWord(command, w.end))
	}
	named := words
	if !simple {
		named, _ = shellWords(builtins.ReplaceAllString(tests.ReplaceAllString(command, " "), "$1 "))
	}
	for i, w := range named {
		name := path.Base(slashed(w.text))
		if w.text == "cd" || keywords[w.text] || i > 0 && named[i-1].text == "cd" {
			continue
		}
		if assignment.MatchString(w.text) || runners[name] || !common[name] && sharedProgram(w.text) || strings.HasPrefix(w.text, "-") {
			if w.text == "-c" || w.text == "-e" || w.text == "-lc" || w.text == "-Command" {
				break // inline code, which no name describes
			}
			continue
		}
		if !simple || common[name] {
			return name, exact
		}
		start := w.end - len(w.text)
		if start < 0 || command[start:w.end] != w.text {
			return name, exact
		}
		prefix := ""
		if start > 0 {
			prefix = "* "
		}
		return fits(name, prefix+w.text+afterWord(command, w.end))
	}
	if len(words) == 0 {
		return command, exact
	}
	return path.Base(slashed(words[0].text)), exact
}

// afterWord continues a pattern after a word: any arguments, or nothing when the
// command ends there.
func afterWord(command string, end int) string {
	tail := command[end:]
	quote := ""
	if end > 0 && (command[end-1] == '\'' || command[end-1] == '"') {
		quote = command[end-1 : end]
	}
	if strings.TrimSpace(tail) == "" {
		return quote + tail
	}
	return quote + tail[:1] + "*"
}

// agentDirs are the Agents' own config folders: a script kept there is named by its file.
var agentDirs = map[string]bool{".claude": true, ".codex": true, ".gemini": true, ".qwen": true, ".copilot": true, ".github": true, ".cursor": true, ".factory": true, ".agents": true, ".muse": true, ".pi": true, ".omp": true, ".amp": true, ".opencode": true}

// commandFiles lists the files a handler's commands name by an absolute, home or
// project path.
func commandFiles(commands []string, home, project string) []HookFile {
	var out []HookFile
	for _, command := range commands {
		words, simple := shellWords(command)
		runs := true // still at the word that is executed
		for _, w := range words {
			resolved, ok := resolvePath(w.text, home, project)
			executed := simple && runs
			if runs && !assignment.MatchString(w.text) && !runners[path.Base(slashed(w.text))] && !strings.HasPrefix(w.text, "-") {
				runs = false
			}
			if !ok || slices.ContainsFunc(systemDirs[:4], func(dir string) bool { return strings.HasPrefix(slashed(resolved), dir) }) {
				continue
			}
			info, err := os.Stat(resolved)
			file := HookFile{Path: resolved, Missing: executed && !runs && os.IsNotExist(err) && onThisMachine(resolved)}
			if err != nil && !file.Missing || err == nil && !info.Mode().IsRegular() {
				continue
			}
			// A command may also name data, even a key; only what it runs is shown.
			script := scriptExts[strings.ToLower(filepath.Ext(resolved))] || err == nil && info.Mode().Perm()&0111 != 0
			if !script && !(executed && !runs) {
				continue
			}
			if !slices.ContainsFunc(out, func(f HookFile) bool { return f.Path == file.Path }) {
				out = append(out, file)
			}
		}
	}
	return out
}

var scriptExts = map[string]bool{".sh": true, ".bash": true, ".zsh": true, ".fish": true, ".js": true, ".mjs": true, ".cjs": true, ".ts": true, ".mts": true, ".py": true, ".rb": true, ".pl": true, ".php": true, ".lua": true, ".ps1": true, ".cmd": true, ".bat": true}

func resolvePath(text, home, project string) (string, bool) {
	for _, prefix := range homePrefixes {
		if rest, ok := strings.CutPrefix(text, prefix); ok && home != "" {
			return filepath.Join(home, rest), true
		}
	}
	for _, prefix := range []string{"$CLAUDE_PROJECT_DIR/", "${CLAUDE_PROJECT_DIR}/"} {
		if rest, ok := strings.CutPrefix(text, prefix); ok {
			return filepath.Join(project, rest), project != ""
		}
	}
	if strings.ContainsAny(text, "$%") || !filepath.IsAbs(text) {
		return "", false
	}
	return filepath.Clean(text), true
}

// onThisMachine reports that a path's first folder exists. A config written on a Mac
// names /Users, which a container does not have, and nothing there is missing.
func onThisMachine(p string) bool {
	volume := filepath.VolumeName(p)
	first, _, _ := strings.Cut(strings.TrimLeft(filepath.ToSlash(p[len(volume):]), "/"), "/")
	return exists(filepath.Join(volume+string(filepath.Separator), first))
}

// nameFilePrograms names who wrote the files code Agents load. Files share a name when
// a command's program has it too, or several files start with it.
func nameFilePrograms(rows []NativeHook) {
	first := func(name string) string {
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		head, _, _ := strings.Cut(strings.ReplaceAll(stem, "_", "-"), "-")
		return head
	}
	known, starts := map[string]string{}, map[string]map[string]bool{}
	for _, r := range rows {
		switch {
		case r.Entry != "":
		case r.Event != "" && r.Program != "":
			known[strings.ToLower(r.Program)] = r.Program
		case r.Event == "":
			head := strings.ToLower(first(r.Source))
			if starts[head] == nil {
				starts[head] = map[string]bool{}
			}
			starts[head][r.Source] = true
		}
	}
	for i := range rows {
		if rows[i].Entry != "" || rows[i].Event != "" {
			continue
		}
		head := first(rows[i].Source)
		key := strings.ToLower(head)
		switch {
		case known[key] != "":
			rows[i].Program = known[key]
		case len(starts[key]) > 1:
			rows[i].Program = head
		default:
			rows[i].Program = rows[i].Source
		}
	}
}
