package memory

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Preserve literal identifiers (flags, paths, filenames) while allowing tasks
// written as sentences. Some scripts write no spaces, or join a particle to the
// word, so a word also gets parts to look for, only used when the whole word is
// absent: pairs of neighbours in a Han phrase, and in runs of the other scripts
// the longest stretch a passage holds.
type taskQuery struct {
	terms []string
	pairs map[string][]string
	runs  map[string][]scriptRun
}

type scriptRun struct {
	letters []rune
	// least is the shortest stretch that still says something.
	least int
}

// A sentence ends a word in any of the languages people write notes in.
// Characters that identifiers use (. : / - _) stay in the word.
const sentenceMarks = ",!?;\"" + "，。、！？；：（）「」『』【】《》〈〉・" + "“”«»…" + "،؛؟" + "।"

// fold makes text comparable: one form for accented letters, and lower case.
func fold(text string) string { return strings.ToLower(norm.NFC.String(text)) }

func parseTask(query string) taskQuery {
	q := taskQuery{terms: []string{}, pairs: map[string][]string{}, runs: map[string][]scriptRun{}}
	seen := map[string]bool{}
	remaining, letters := 32, 96
	for _, word := range strings.FieldsFunc(fold(query), func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(sentenceMarks, r) }) {
		// An apostrophe stays in its word; quotes around one do not.
		if word = strings.Trim(word, "‘’"); word == "" || seen[word] {
			continue
		}
		seen[word] = true
		q.terms = append(q.terms, word)
		if len(word) < 9 || utf8.RuneCountInString(word) < 3 {
			continue
		}
		var prev rune
		for _, r := range word {
			if !unicode.Is(unicode.Han, r) {
				prev = 0
				continue
			}
			if prev != 0 && remaining > 0 {
				q.pairs[word] = append(q.pairs[word], string([]rune{prev, r}))
				remaining--
			}
			prev = r
		}
		for _, run := range scriptRuns(word) {
			run.letters = run.letters[:min(letters, len(run.letters))]
			letters -= len(run.letters)
			q.runs[word] = append(q.runs[word], run)
		}
	}
	return q
}

// scriptRuns cuts a word into its runs of Katakana, Hangul, and scripts written
// without spaces. Hiragana is left out: beside other scripts it is mostly grammar.
func scriptRuns(word string) []scriptRun {
	var runs []scriptRun
	current := 0
	for _, r := range word {
		least := 0
		switch {
		case isKatakana(r):
			least = 3
		case unicode.Is(unicode.Hangul, r):
			least = 2
		case unicode.In(r, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar):
			least = 4
		}
		if least > 0 && least != current {
			runs = append(runs, scriptRun{least: least})
		}
		if current = least; least > 0 {
			last := &runs[len(runs)-1]
			last.letters = append(last.letters, r)
		}
	}
	return runs
}

// The long vowel mark belongs to no script of its own.
func isKatakana(r rune) bool { return unicode.Is(unicode.Katakana, r) || r == 'ー' }

// in returns the longest stretches of the run that text holds, from left to
// right. A mark is never cut from its letter, and one letter says nothing.
func (run scriptRun) in(text string) []string {
	var found []string
	if len(run.letters) < 2 {
		return nil
	}
	letters, least := run.letters, min(run.least, len(run.letters))
	for i := 0; i+least <= len(letters); {
		end := i + least
		if unicode.IsMark(letters[i]) || !strings.Contains(text, string(letters[i:end])) {
			i++
			continue
		}
		for end < len(letters) && strings.Contains(text, string(letters[i:end+1])) {
			end++
		}
		for end < len(letters) && unicode.IsMark(letters[end]) {
			end--
		}
		if end-i < least {
			i++
			continue
		}
		found = append(found, string(letters[i:end]))
		i = end
	}
	return found
}

// find returns where text holds term, best as a word of its own: "go" in
// "go build" before "go" in "google". It returns -1 when text does not hold it.
func find(text, term string) (at int, whole bool) {
	at = -1
	first, size := utf8.DecodeRuneInString(term)
	last, _ := utf8.DecodeLastRuneInString(term)
	for from := 0; ; {
		i := strings.Index(text[from:], term)
		if i < 0 {
			return at, false
		}
		i += from
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+len(term):])
		if !(joins(before) && joins(first)) && !(joins(last) && joins(after)) {
			return i, true
		}
		if at < 0 {
			at = i
		}
		from = i + size
	}
}

// joins reports whether r makes one word with a letter beside it. Scripts that
// write no spaces, or add particles to a word, show no such border.
func joins(r rune) bool {
	return (unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)) && r != 'ー' && !unicode.In(r, unicode.Han, unicode.Hiragana,
		unicode.Katakana, unicode.Hangul, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
}

// A topic is a breadcrumb, not stored metadata. Keep the current heading
// hierarchy only, so sibling sections cannot inherit each other's terms.
type topicTrail [6]string

func (trail *topicTrail) next(section passage) []string {
	if section.Level == 0 {
		return nil
	}
	clear(trail[section.Level-1:])
	trail[section.Level-1] = section.Heading
	return trail[:section.Level-1]
}

func taskTopic(rel string, parents []string, heading string, matched []string) string {
	var parts []string
	if dir := path.Dir(rel); dir != "." {
		parts = append(parts, dir)
	}
	for _, parent := range parents {
		if parent != "" {
			parts = append(parts, parent)
		}
	}
	if heading != "" {
		parts = append(parts, heading)
	}
	if len(parts) == 0 && len(matched) > 0 {
		return matched[0]
	}
	return strings.Join(parts, " / ")
}
