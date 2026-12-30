package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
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

// Each rule names example facts with %s; the examples depend on the scope so a
// project decision has one destination when an agent reads both blocks.
const (
	passiveRule = "Update these notes only when the user requests it. When you notice something worth keeping, such as %s, say so in one line so the user can ask you to save it."
	activeRule  = "Save facts that later sessions will need here, not in this tool's own memory: %s. Keep tool-specific memory for things only this tool needs. Skip one-off task details, guesses, and anything the repository already records. If you are unsure, propose the note to the user and save it only if they agree."
	// saveRule applies to both modes: a passive agent follows it once asked to save.
	saveRule        = "Before saving, look for an existing note to update instead of adding a duplicate. A fact of one or two sentences is a bullet under `## Notes` in `INDEX.md`. A longer one gets its own kebab-case `.md` file, starting with `# Title` and linked from `INDEX.md`. A lesson from a failure goes under a new heading in `LEARNED.md`. Give the date, reason and source. Distinguish explicit requests, observed results and assumptions. Cite a safe link, command result or session reference when useful. Omit private paths and transcripts. Never invent a date or source. Never record secrets. Report in one line what you saved, its scope and the file path, and only after the write succeeded."
	reviewRule      = "If corrections repeat or notes conflict, suggest a memory review once. Start one only when asked, and get approval before changing the reviewed notes."
	globalExamples  = "a stated user preference, a decision that applies across your projects with its reason, or a pitfall you confirmed in a tool you use"
	projectExamples = "a decision about this project with its reason, a convention it follows, or a pitfall you confirmed in it"
)

func toolGuidance(scope string) string {
	flag := "-g"
	if scope == ScopeProject {
		flag = "-p"
	}
	return fmt.Sprintf("Use the task’s specific terms and topic to find relevant passages with `skillshare extras memory recall \"keywords\" %s`. If the CLI is unavailable, disallowed, fails or reads another folder, search the Markdown here directly. Skip notes starting with `> Archived:` even if linked. When a note starts with `> Superseded by [...]`, follow the link and use that note instead.", flag)
}

// handoffRule is the same in both scopes: the flag depends on the work, not on
// which block the agent read. The CLI help holds the remaining steps.
const handoffRule = "When the user asks about a handoff, use `skillshare extras memory handoff` to list or save and `skillshare extras memory resume <id>` to read, claim or complete, with `-p` for work in this project or `-g` for work outside a single project. The global list includes projects. Read a project's handoff with `-p` from that project's folder. Use `--help` for details. Show the preview before saving, and save, claim, complete or delete only with the user's approval."

// Instructions returns the managed guidance block of the given mode for the
// memory folder at root. projectRoot is empty in global mode; in project mode
// a folder inside the project is named relative to its root, so the text
// works in any checkout.
func Instructions(root, projectRoot, mode string) string {
	scope, heading, dir := ScopeGlobal, "Shared memory", filepath.ToSlash(root)
	where := "Shared notes directory: `" + dir + "`"
	shared := "This folder is shared by every coding tool you use. A project with its own project memory keeps that project's notes there."
	examples := globalExamples
	if projectRoot != "" {
		scope, heading = ScopeProject, "Project memory"
		where = "Project notes directory: `" + dir + "`"
		shared = "This folder is shared by every coding tool working in this project. Keep notes about this project here; notes about you, your tools, or other projects do not belong here."
		examples = projectExamples
		if rel, err := filepath.Rel(projectRoot, root); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
			where = "Project notes directory: `" + filepath.ToSlash(rel) + "` (relative to the project root)"
		}
	}
	rule := fmt.Sprintf(passiveRule, examples)
	if mode == ModeActive {
		rule = fmt.Sprintf(activeRule, examples)
	} else {
		mode = ModePassive
	}
	body := strings.Join([]string{
		"## " + heading,
		where,
		shared + " Read `INDEX.md` at the start of each task. Open only the notes relevant to the task. Notes record what was true when they were written, so verify anything that may have changed.",
		toolGuidance(scope), rule, saveRule, handoffRule, reviewRule,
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
