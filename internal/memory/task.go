package memory

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Preserve literal identifiers (flags, paths, filenames) while allowing tasks
// written as sentences. A long unspaced Han phrase also gets a bounded set of
// two-character search terms, only used when the whole phrase is absent.
type taskQuery struct {
	terms []string
	pairs map[string][]string
}

func parseTask(query string) taskQuery {
	var q taskQuery
	seen := map[string]bool{}
	remaining := 32
	for _, word := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("，。、！？；,!?;", r) }) {
		if seen[word] {
			continue
		}
		seen[word] = true
		q.terms = append(q.terms, word)
		if remaining == 0 || len(word) < 9 || utf8.RuneCountInString(word) < 3 {
			continue
		}
		var prev rune
		for _, r := range word {
			if unicode.Is(unicode.Han, r) {
				if prev != 0 {
					if q.pairs == nil {
						q.pairs = make(map[string][]string)
					}
					q.pairs[word] = append(q.pairs[word], string([]rune{prev, r}))
					remaining--
					if remaining == 0 {
						break
					}
				}
				prev = r
			} else {
				prev = 0
			}
		}
	}
	return q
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
