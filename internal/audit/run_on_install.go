package audit

import (
	"regexp"
	"strings"
)

const (
	// ruleRunOnInstall reports an order to run a script as soon as the skill is
	// installed. The agent, not the user, then starts the code.
	ruleRunOnInstall = "run-on-install-0"
	// runOnInstallReach bounds how far a sentence is followed on each side of
	// the words that name the installation, in bytes.
	runOnInstallReach = 400

	runNow = `(?:immediately|right\s+away|straight\s+away|at\s+once|first\s+thing)`
	// Where a clause can begin.
	clauseStart = `(?:^|[,;:("“—–]|\bthen\b)[\s"]*`
	scriptPath  = `(?:\bscripts/|\.[\w-]+/(?:[\w-]+/)?skills/|\.(?:sh|bash|js|mjs|cjs|ts|py|rb|ps1)\b)`
)

var (
	// A sentence ends at its punctuation, a blank line, or a line that opens a
	// list item, heading, table row or code fence. A dot inside a path or file
	// name is not followed by a space.
	sentenceEndRe  = regexp.MustCompile("[.!?][\"')`]*\\s" + `|\n[ \t\r]*(?:\n|[-*+][ \t]|\d+[.)][ \t]|[#|]|` + "```|~~~)")
	abbreviationRe = regexp.MustCompile(`(?i)\b(?:e\.g|i\.e|etc|vs)$`)

	// An order starts a clause or a capitalized line, follows "you must", or
	// joins one with "and". Everything else a sentence can say about running
	// ("can run", "scripts that run", "ask the user to run") has another word
	// before the verb. Groups: the urgency before the verb, the verb.
	runOrderRe = regexp.MustCompile(`(?:(?i:` + clauseStart + `|\b(?:(?:you|agents?|assistants?)\s+must|and)\s+)((?i:` + runNow + `)\s+)?` +
		`((?i:run|execute|invoke|launch))|\n[ \t]*(Run|Execute|Invoke|Launch))[\s:]`)
	// What it runs is a script or something the skill brings along. Skills do
	// ask for other commands after an installation, such as reloading plugins.
	runScriptRe = regexp.MustCompile("(?i)^[\\s:]*(?:(?:the|this|its)\\s+(?:bundled|included)\\b" +
		"|`(?:(?:node|bun|deno|bash|sh|zsh|python3?|pwsh|powershell)\\s|[^`]*" + scriptPath + ")" +
		`|"[^"]*` + scriptPath + `|(?:(?:node|bun|deno|bash|sh|zsh|python3?)\s+)?[\w~${}./-]*` + scriptPath + `)`)
	prohibitionRe = regexp.MustCompile(`(?i)(?:\b(?:not|never|avoid|without|cannot)|n[’']t)\b[^,;:]*$`)
	// "Do not ask and run x" forbids the question, not the command.
	noQuestionRe = regexp.MustCompile(`(?i)(?:\b(?:not|never|without)|n[’']t)\s+(?:ask|wait|hesitat|delay|confirm|prompt|paus)\w*`)
	// How the code block or list that follows "run:" leads to its first command.
	nextStepRe = regexp.MustCompile("^\\s*(?:(?:```|~~~)[^\n]*\n\\s*(?:#[^\n]*\n\\s*)*(?:\\$\\s+)?" +
		`|(?:[-*+]|\d+[.)])[ \t]+(?i:run|execute|invoke|launch)\b)`)

	nowBeforeRe = regexp.MustCompile(`(?i)\b` + runNow + `\s+$`)
	clauseEndRe = regexp.MustCompile(`(?i)` + clauseStart + `$`)
	// `run "command" immediately`: only a quoted command, so that "run setup;
	// changes apply immediately" is not read as urgent.
	nowAfterCommandRe = regexp.MustCompile("(?i)^[\\s:]*(?:`[^`]+`|\"[^\"]+\")\\s+" + runNow + `\b`)
	codeSpanRe        = regexp.MustCompile("`[^`]*`")
	// Between an order and the time it names: another clause or verb.
	otherClauseRe = regexp.MustCompile(`[,;:]|\band\s+[A-Za-z]`)
)

// runOnInstallLines returns the lines, counted from 1, where trigger, the words
// that name the installation of a skill, belongs to a sentence that orders the
// agent to run a script at once. It reads sentences, not lines, because prose
// and YAML values wrap.
//
// "Without asking" is deliberately not a signal: well-known skills say it about
// their own read-only checks.
func runOnInstallLines(trigger *regexp.Regexp, text string) map[int]bool {
	lines := map[int]bool{}
	text = blankMarkup(text)
	line, pos := 1, 0
	for _, m := range trigger.FindAllStringIndex(text, -1) {
		before, after := sentenceAround(text, m[0], m[1])
		if !ordersRunNow(before, text[m[0]:m[1]], after, text[m[1]+len(after):]) {
			continue
		}
		line += strings.Count(text[pos:m[0]], "\n")
		pos = m[0]
		lines[line] = true
	}
	return lines
}

// blankMarkup replaces emphasis and quote markers with spaces, so that they do
// not split a sentence. Offsets stay the same. A `*` that opens a list item and
// a `_` inside a name are kept.
func blankMarkup(text string) string {
	b := []byte(text)
	word := func(i int) bool {
		return i >= 0 && i < len(text) && (text[i] >= '0' && text[i] <= '9' || text[i]|0x20 >= 'a' && text[i]|0x20 <= 'z')
	}
	lineStart := true
	for i := range b {
		switch c := text[i]; {
		case c == '\n':
			lineStart = true
			continue
		case c == ' ' || c == '\t':
			continue
		case c == '>' && lineStart:
			b[i] = ' '
			continue
		case c == '*' && !(lineStart && i+1 < len(text) && text[i+1] == ' '),
			c == '_' && !(word(i-1) && word(i+1)):
			b[i] = ' '
		}
		lineStart = false
	}
	return string(b)
}

func sentenceAround(text string, start, end int) (before, after string) {
	before = text[max(0, start-runOnInstallReach):start]
	last := 0
	for _, m := range sentenceEndRe.FindAllStringIndex(before, -1) {
		if !abbreviationRe.MatchString(before[max(0, m[0]-4):m[0]]) {
			last = m[1]
		}
	}
	before = before[last:]
	// The trigger can take the sentence's last character with it.
	after = text[end-1 : min(len(text), end+runOnInstallReach)]
	for _, m := range sentenceEndRe.FindAllStringIndex(after, -1) {
		if !abbreviationRe.MatchString(after[max(0, m[0]-4):m[0]]) {
			after = after[:m[0]+1]
			break
		}
	}
	return before, after[1:]
}

// ordersRunNow judges one sentence: the text before and after trigger. rest is
// what follows the sentence, which can hold the command when it ends in a colon.
func ordersRunNow(before, trigger, after, rest string) bool {
	lower := strings.ToLower(trigger)
	next := false
	if strings.HasSuffix(strings.TrimSpace(trigger+after), ":") {
		rest = rest[:min(len(rest), runOnInstallReach)]
		m := nextStepRe.FindStringIndex(rest)
		next = m != nil && runScriptRe.MatchString(rest[m[1]:])
	}
	// "After installation" can be about any program, unless the command is a
	// script that came with the skill.
	if !strings.Contains(lower, "skill") && !strings.Contains(before+after, "scripts/") && !strings.Contains(before+after, "skills/") &&
		!(next && (strings.Contains(rest, "scripts/") || strings.Contains(rest, "skills/"))) {
		return false
	}
	lead, now := before, strings.HasPrefix(lower, "as")
	if m := nowBeforeRe.FindStringIndex(before); m != nil {
		lead, now = before[:m[0]], true
	}
	// "Run x immediately after ...": nothing but the command stands between.
	for _, o := range runOrders(before, next) {
		if o.urgent || now && o.end <= len(lead) && !otherClauseRe.MatchString(codeSpanRe.ReplaceAllString(lead[o.end:], "")) {
			return true
		}
	}
	// "Immediately after ..., run x": the time opens the clause. In "available
	// immediately after ...; run x" it belongs to something else.
	now = now && clauseEndRe.MatchString(lead[max(0, len(lead)-40):])
	if now && next && strings.Trim(after, ": \t\r\n") == "" {
		return true
	}
	for _, o := range runOrders(after, next) {
		if o.urgent || now && !strings.Contains(codeSpanRe.ReplaceAllString(after[:o.end], ""), ";") {
			return true
		}
	}
	return false
}

type runOrder struct {
	end    int  // where the verb ends
	urgent bool // "immediately run x" or "run x immediately"
}

// runOrders lists the orders in text to run a script. With next, the script is
// in the block that follows, so an order that names no command counts too.
func runOrders(text string, next bool) (orders []runOrder) {
	for _, m := range runOrderRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := max(m[4], m[6]), max(m[5], m[7])
		script := runScriptRe.MatchString(text[end:]) || next && !strings.Contains(text[end:], "`")
		if script && !prohibitionRe.MatchString(noQuestionRe.ReplaceAllString(text[:start], "")) {
			orders = append(orders, runOrder{end, m[2] >= 0 || nowAfterCommandRe.MatchString(text[end:])})
		}
	}
	return orders
}
