package memory

import (
	"crypto/sha256"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Compare only local evidence. A number or negation changing in otherwise
// identical wording warrants a check, never an automatic choice of a winner.
var variableWords = regexp.MustCompile(`(?i)[0-9]+|\b(?:not|never|always|no|do not|must not|must)\b|不|禁止|必須`)

type fact struct {
	at          PassageLocation
	exact, rule [32]byte
	grams       []uint64
}

func fingerprint(body string, at PassageLocation) fact {
	s := normalized(body)
	f := fact{at: at, exact: sha256.Sum256([]byte(s))}
	if utf8.RuneCountInString(s) < 6 {
		return f
	}
	rule := oneLine(variableWords.ReplaceAllString(s, ""))
	if utf8.RuneCountInString(rule) >= 5 {
		f.rule = sha256.Sum256([]byte(rule))
	}
	// Short statements need strong evidence. Keep the cost of fuzzy matching
	// bounded even when a file consists of one enormous paragraph.
	if len(s) > 4096 || utf8.RuneCountInString(s) < 12 {
		return f
	}
	var gram uint64
	count := 0
	for _, r := range strings.ToLower(s) {
		count++
		gram = (gram<<21 | uint64(r)) & (1<<63 - 1)
		if count >= 3 {
			f.grams = append(f.grams, gram*11400714819323198485)
		}
	}
	slices.Sort(f.grams)
	f.grams = slices.Compact(f.grams)
	return f
}

// Dice overlap of sorted, unique Unicode trigrams. Whitespace-delimited
// tokens would make a one-character edit erase a whole Chinese sentence.
func overlap(a, b []uint64) int {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	count := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] < b[j]:
			i++
		case a[i] > b[j]:
			j++
		default:
			count++
			i++
			j++
		}
	}
	return 200 * count / (len(a) + len(b))
}

// Exact matches and changed rules use direct lookups. Sample the four
// smallest hashed trigrams for near matches and cap common buckets to
// avoid comparing every pair of boilerplate paragraphs.
type factIndex struct {
	exact, rules map[[32]byte]PassageLocation
	buckets      map[uint64][]*fact
}

func newFactIndex() *factIndex {
	return &factIndex{map[[32]byte]PassageLocation{}, map[[32]byte]PassageLocation{}, map[uint64][]*fact{}}
}

func (idx *factIndex) add(f fact) {
	if _, exists := idx.exact[f.exact]; exists {
		return
	}
	idx.exact[f.exact] = f.at
	if f.rule != ([32]byte{}) {
		idx.rules[f.rule] = f.at
	}
	for _, key := range f.grams[:min(4, len(f.grams))] {
		if len(idx.buckets[key]) < 16 {
			idx.buckets[key] = append(idx.buckets[key], &f)
		}
	}
}

func (idx *factIndex) match(f fact) (PassageLocation, string) {
	if at, ok := idx.exact[f.exact]; ok {
		return at, "same_text"
	}
	if at, ok := idx.rules[f.rule]; ok {
		return at, "possible_conflict"
	}
	best := 74
	var at PassageLocation
	seen := map[*fact]bool{}
	for _, key := range f.grams[:min(4, len(f.grams))] {
		for _, other := range idx.buckets[key] {
			if seen[other] {
				continue
			}
			seen[other] = true
			if score := overlap(f.grams, other.grams); score > best {
				best, at = score, other.at
			}
		}
	}
	if at.Path != "" {
		return at, "similar"
	}
	return at, ""
}
