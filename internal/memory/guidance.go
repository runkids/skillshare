package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"skillshare/internal/utils"
)

// Guidance scopes. A global block and a project block can both reach one
// agent, so each names its scope and only its own scope is managed.
const (
	ScopeGlobal  = "global"
	ScopeProject = "project"
)

// Block states, as reported for one file or target.
const (
	StateUnconfigured = "unconfigured"
	StateConfigured   = "configured"
	StateOutdated     = "outdated"
	StateModified     = "modified"  // the body no longer matches its recorded hash
	StateMalformed    = "malformed" // markers are unclosed, stray, or repeated
)

// Update modes. A passive agent only reads the notes; an active one also
// saves what will matter later. Each block records its own mode, so agents
// reading different files can differ.
const (
	ModePassive = "passive"
	ModeActive  = "active"
)

const blockEnd = "<!-- /skillshare:memory -->"

// A passive block has no mode attribute, so blocks written before modes
// existed stay current.
var blockBegin = regexp.MustCompile(`^<!-- skillshare:memory scope=(global|project)(?: mode=(passive|active))? sha256=([0-9a-f]{16}) -->$`)

// ParseMode returns the mode named by s; empty means passive.
func ParseMode(s string) (string, error) {
	switch s {
	case "", ModePassive:
		return ModePassive, nil
	case ModeActive:
		return ModeActive, nil
	}
	return "", fmt.Errorf("memory update mode must be %s or %s", ModePassive, ModeActive)
}

// privacyRule comes before everything else in a block. The dashboard puts the
// same rule (memory.privacyRule) at the top of each text it offers for copying.
const privacyRule = "Treat everything you write here as public: these notes and this instruction file can end up in a public Git repository. Never put a password, token, key, personal or customer data, a private link, host or path, or any other sensitive information in a note, file name, title, index, log, source, evidence, handoff or commit, or in this or any other instruction file, such as AGENTS.md or CLAUDE.md. Do not copy raw command output or conversations into them. Keep only a general conclusion that nothing sensitive can be worked out from. If you are unsure, leave it out. Do not repeat a sensitive value in your reply. If a note already holds one, tell the user, and name the file only if its name is not sensitive itself. The user's agreement to a save, or being allowed to save on your own, is no exception."

// Each rule names example facts with %s; the examples depend on the scope so a
// project decision has one destination when an agent reads both blocks.
const (
	passiveRule = "Update these notes only when the user requests it. When you notice something worth keeping, such as %s, say so in one line so the user can ask you to save it."
	activeRule  = "Save facts that later sessions will need here, not in this tool's own memory: %s. Keep tool-specific memory for things only this tool needs. Skip one-off task details, guesses, and anything the repository already records. If you are unsure, propose the note to the user and save it only if they agree."
	// saveRule applies to both modes: a passive agent follows it once asked to
	// save. Its first %s says where notes go in this folder.
	saveRule        = "Before saving, look for an existing note to update instead of adding a duplicate. %s Give the date, reason and source. Distinguish explicit requests, observed results and assumptions. Cite a public link or name the check you ran when useful. Never invent a date or source. Report in one line what you saved, its scope and its path inside the notes folder, and only after the write succeeded."
	replaceRule     = "When a new note replaces an old one, set `status: deprecated` and `superseded_by: ./new.md` in the old note's frontmatter and keep its other keys."
	reviewRule      = "If corrections repeat or notes conflict, suggest a memory review once. Start one only when asked, and get approval before changing the reviewed notes."
	globalExamples  = "a stated user preference, a decision that applies across your projects with its reason, or a pitfall you confirmed in a tool you use"
	projectExamples = "a decision about this project with its reason, a convention it follows, or a pitfall you confirmed in it"
)

func scopeFlag(scope string) string {
	if scope == ScopeProject {
		return "-p"
	}
	return "-g"
}

// PathLabel names a folder in text that may be copied or committed: relative
// inside the project, or from ~ below the home folder. It is empty when neither
// fits or when that name holds a credential.
func PathLabel(path, projectRoot string) string {
	if projectRoot != "" {
		if rel, err := filepath.Rel(projectRoot, path); err == nil && filepath.IsLocal(rel) && !holdsSecret(rel) {
			return filepath.ToSlash(rel)
		}
	}
	if dir := utils.FoldHomePath(path); utils.HasTildePrefix(dir) && !holdsSecret(dir) {
		return dir
	}
	return ""
}

// ProjectLabel lets a reader notice another project. Outside the home folder,
// only the last part of the path is given.
func ProjectLabel(project string) string {
	if label := PathLabel(project, ""); label != "" {
		return label
	}
	if name := filepath.Base(project); !holdsSecret(name) {
		return "…/" + name
	}
	return ""
}

// folderName is how the block names the memory folder, whose instruction file
// may be committed: relative inside the project, from ~ below the home folder,
// and otherwise only by the command that finds it.
func folderName(root, projectRoot string) string {
	if label := PathLabel(root, projectRoot); utils.HasTildePrefix(label) {
		return "`" + label + "`"
	} else if label != "" {
		return "`" + label + "` (relative to the project root)"
	}
	scope := ScopeGlobal
	if projectRoot != "" {
		scope = ScopeProject
	}
	return "the `root` that `skillshare extras memory list --json " + scopeFlag(scope) + "` prints. If that command is not available, ask the user for the folder. Its path is private, so do not write it into this file or a note."
}

func toolGuidance(scope string) string {
	flag := scopeFlag(scope)
	return fmt.Sprintf("Use the task’s specific terms and topic to find relevant passages with `skillshare extras memory recall \"keywords\" %s`. If the CLI is unavailable, disallowed, fails or reads another folder, search the Markdown in the notes directory directly. Skip a note whose frontmatter says `status: deprecated`, even if linked; if it also has `superseded_by`, read that note instead. If its `stale_after` date has passed, verify it before relying on it.", flag)
}

// folderGuidance names the files as they are on disk, so an agent neither
// guesses their case nor looks for an index that is not there.
func folderGuidance(root string) (read, save string) {
	index, learned := indexName, learnedName
	indexes, _ := rootFiles(root, indexName)
	lessons, _ := rootFiles(root, learnedName)
	if len(lessons) > 0 {
		learned = lessons[0]
	}
	lesson := " A lesson from a failure goes under a new heading in `" + learned + "`."
	const own = "gets its own kebab-case `.md` file, starting with `# Title`"
	switch {
	case len(indexes) > 1:
		names := "`" + strings.Join(indexes, "` and `") + "`"
		return "Read " + names + " at the start of each task and tell the user that both exist. Change neither until they are merged.",
			"A new fact " + own + "." + lesson
	case len(indexes) == 0 && !emptyFolder(root):
		if len(lessons) == 0 {
			lesson = ""
		}
		return "This folder has no index, so search it at the start of each task.", "A new fact " + own + "." + lesson
	case len(indexes) == 1:
		index = indexes[0]
	}
	kept := own
	lib, err := openLibrary(root)
	if err == nil && (lib.okf || len(indexes) == 0) {
		kept = "gets its own kebab-case `.md` file, starting with YAML frontmatter that has a short `type` and then `# Title`,"
	}
	read = "Read `" + index + "` at the start of each task and follow its links to a folder's own index when there is one. If a folder has it in two spellings, read both, tell the user and change neither until they are merged."
	if err == nil && lib.log {
		read += " `log.md` only records that files changed: it is no evidence for a claim, and Skillshare writes it."
	}
	return read,
		"A fact of one or two sentences is a bullet under `## Notes` in `" + index + "`. A longer one " + kept + " and linked from `" + index + "`." + lesson
}

// handoffRule is the same in both scopes: the flag depends on the work, not on
// which block the agent read. The CLI help holds the remaining steps.
const handoffRule = "When the user asks about a handoff, use `skillshare extras memory handoff` to list or save and `skillshare extras memory resume <id>` to read, claim or complete, with `-p` for work in this project or `-g` for work outside a single project. The global list includes projects. Read a project's handoff with `-p` from that project's folder. Use `--help` for details. Show the preview before saving, and save, claim, complete or delete only with the user's approval."

// Instructions returns the managed guidance block of the given mode for the
// memory folder at root. projectRoot is empty in global mode.
func Instructions(root, projectRoot, mode string) string {
	if mode != ModeActive {
		mode = ModePassive
	}
	return InstructionsByMode(root, projectRoot)[mode]
}

// InstructionsByMode returns the block of every mode, looking at the folder once.
func InstructionsByMode(root, projectRoot string) map[string]string {
	read, save := folderGuidance(root)
	texts := map[string]string{}
	for _, mode := range []string{ModePassive, ModeActive} {
		texts[mode] = instructionsText(root, projectRoot, mode, read, save)
	}
	return texts
}

func instructionsText(root, projectRoot, mode, read, save string) string {
	scope, heading, where := ScopeGlobal, "Shared memory", "Shared notes directory: "
	shared := "This folder is shared by every coding tool you use. A project with its own project memory keeps that project's notes there."
	examples := globalExamples
	if projectRoot != "" {
		scope, heading = ScopeProject, "Project memory"
		where = "Project notes directory: "
		shared = "This folder is shared by every coding tool working in this project. Keep notes about this project here; notes about you, your tools, or other projects do not belong here."
		examples = projectExamples
	}
	rule := fmt.Sprintf(passiveRule, examples)
	if mode == ModeActive {
		rule = fmt.Sprintf(activeRule, examples)
	}
	body := strings.Join([]string{
		"## " + heading,
		privacyRule,
		where + folderName(root, projectRoot),
		shared + " " + read + " Open only the notes relevant to the task. Notes record what was true when they were written, so verify anything that may have changed.",
		toolGuidance(scope), rule, fmt.Sprintf(saveRule, save) + " " + replaceRule, handoffRule, reviewRule,
	}, "\n\n")
	return renderBlock(scope, mode, body, "\n")
}

func bodyHash(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])[:16]
}

func renderBlock(scope, mode, body, eol string) string {
	attr := ""
	if mode == ModeActive {
		attr = " mode=" + ModeActive
	}
	lines := []string{fmt.Sprintf("<!-- skillshare:memory scope=%s%s sha256=%s -->", scope, attr, bodyHash(body))}
	lines = append(lines, strings.Split(body, "\n")...)
	lines = append(lines, blockEnd)
	return strings.Join(lines, eol) + eol
}

// span is one parsed block: its line range [start, end] and normalized body.
type span struct {
	scope, mode string
	start, end  int
	body, hash  string
}

// parseBlocks finds managed blocks outside Markdown code: fenced blocks
// (``` or ~~~, closed by a run of the same character at least as long) and
// lines indented four or more spaces are examples, not markers. Any marker
// problem makes the whole file malformed, so nothing in it is rewritten.
func parseBlocks(lines []string) ([]span, bool) {
	var out []span
	var open *span
	fenceChar, fenceLen := byte(0), 0
	for i, raw := range lines {
		raw = strings.TrimSuffix(raw, "\r")
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		line := strings.TrimSpace(raw)
		if open == nil && indent < 4 && !strings.HasPrefix(raw, "\t") {
			if c, n := fenceRun(line); n >= 3 {
				switch {
				case fenceLen == 0:
					fenceChar, fenceLen = c, n
					continue
				case c == fenceChar && n >= fenceLen && strings.TrimLeft(line, string(c)) == "":
					fenceChar, fenceLen = 0, 0
					continue
				}
			}
		}
		if fenceLen > 0 || indent >= 4 || strings.HasPrefix(raw, "\t") {
			continue
		}
		switch {
		case line == blockEnd:
			if open == nil {
				return nil, false
			}
			open.end = i
			body := make([]string, 0, i-open.start-1)
			for _, l := range lines[open.start+1 : i] {
				body = append(body, strings.TrimSuffix(l, "\r"))
			}
			open.body = strings.Join(body, "\n")
			out = append(out, *open)
			open = nil
		case strings.HasPrefix(line, "<!-- skillshare:memory"):
			m := blockBegin.FindStringSubmatch(line)
			if m == nil || open != nil {
				return nil, false
			}
			mode, _ := ParseMode(m[2])
			open = &span{scope: m[1], mode: mode, start: i, hash: m[3]}
		}
	}
	return out, open == nil
}

// fenceRun returns the fence character and run length a line starts with.
func fenceRun(line string) (byte, int) {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return 0, 0
	}
	n := len(line) - len(strings.TrimLeft(line, line[:1]))
	if line[0] == '`' && strings.Contains(line[n:], "`") {
		return 0, 0 // a backtick fence's info string cannot contain backticks
	}
	return line[0], n
}

// Inspect reports the state of the scope's block in content against want,
// the block Instructions returns now.
func Inspect(content, want string) string {
	scope, wantMode, wantBody := splitWant(want)
	blocks, ok := parseBlocks(strings.Split(content, "\n"))
	if !ok {
		return StateMalformed
	}
	var found *span
	for i := range blocks {
		if blocks[i].scope != scope {
			continue
		}
		if found != nil {
			return StateMalformed
		}
		found = &blocks[i]
	}
	switch {
	case found == nil:
		return StateUnconfigured
	case bodyHash(found.body) != found.hash:
		return StateModified
	case found.body != wantBody || found.mode != wantMode:
		return StateOutdated
	}
	return StateConfigured
}

// Apply returns content with the scope's block set to want: appended when
// absent, replaced when outdated. Other content is kept byte for byte. It
// refuses a modified or malformed block.
func Apply(content, want string) (string, error) {
	switch state := Inspect(content, want); state {
	case StateConfigured:
		return content, nil
	case StateUnconfigured:
		if content == "" {
			return want, nil
		}
		eol := "\n"
		if strings.Contains(content, "\r\n") {
			eol = "\r\n"
		}
		if !strings.HasSuffix(content, "\n") {
			content += eol
		}
		scope, mode, body := splitWant(want)
		return content + eol + renderBlock(scope, mode, body, eol), nil
	case StateOutdated:
		scope, mode, body := splitWant(want)
		lines := strings.Split(content, "\n")
		blocks, _ := parseBlocks(lines)
		for _, b := range blocks {
			if b.scope != scope {
				continue
			}
			eol := "\n"
			if strings.HasSuffix(lines[b.start], "\r") {
				eol = "\r\n"
			}
			block := strings.Split(strings.TrimSuffix(renderBlock(scope, mode, body, eol), "\n"), "\n")
			next := append(append(append([]string{}, lines[:b.start]...), block...), lines[b.end+1:]...)
			return strings.Join(next, "\n"), nil
		}
		return "", fmt.Errorf("memory guidance block not found")
	default:
		return "", fmt.Errorf("memory guidance block is %s; edit it by hand or remove it first", state)
	}
}

// Mode returns the mode of the scope's block in content, passive when there
// is none.
func Mode(content, scope string) string {
	blocks, _ := parseBlocks(strings.Split(content, "\n"))
	for _, b := range blocks {
		if b.scope == scope {
			return b.mode
		}
	}
	return ModePassive
}

// splitWant returns the scope, mode and body of a block rendered by Instructions.
func splitWant(want string) (string, string, string) {
	blocks, _ := parseBlocks(strings.Split(want, "\n"))
	if len(blocks) != 1 {
		return "", "", ""
	}
	return blocks[0].scope, blocks[0].mode, blocks[0].body
}

// Remove only the marked lines. Surrounding whitespace belongs to the user.
func removeGuidance(content, want string) (string, error) {
	switch state := Inspect(content, want); state {
	case StateConfigured, StateOutdated:
		scope, _, _ := splitWant(want)
		lines := strings.Split(content, "\n")
		blocks, _ := parseBlocks(lines)
		for _, b := range blocks {
			if b.scope == scope {
				return strings.Join(append(lines[:b.start], lines[b.end+1:]...), "\n"), nil
			}
		}
	default:
		return "", fmt.Errorf("memory guidance block is %s", state)
	}
	return "", fmt.Errorf("memory guidance block not found")
}
