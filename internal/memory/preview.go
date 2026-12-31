package memory

import (
	"crypto/sha256"

	"golang.org/x/text/unicode/norm"
)

// PreviewWrite checks the same proposed file as Write. Only newly introduced
// passages are compared, so a small edit does not flag every untouched line.
func PreviewWrite(root, rel, content, version string) (Suggestions, error) {
	_, current, err := prepareWrite(root, rel, content, version)
	if err != nil {
		return Suggestions{}, err
	}
	s := Suggestions{Action: "create", Items: []Suggestion{}}
	if version != "" {
		if current.Content == content {
			s.Action = "unchanged"
			return s, nil
		}
		s.Action = "update"
	}
	draft := Note{Path: rel, Content: content}
	draft.readContent()
	if conflictedIndex(root, rel) != nil {
		return s, nil
	}
	changes := compareDraft(current, draft)
	if len(changes.added.exact) == 0 {
		return s, nil
	}
	return s.compare(root, "", changes.added, &changes)
}

type draftChanges struct {
	path     string
	retained map[int]bool
	added    *factIndex
}

func normalized(value string) string { return norm.NFC.String(oneLine(value)) }

// Match paragraphs at their original line first. Otherwise inserting a copy
// before the original would point both sides at the unchanged paragraph.
// Only new paragraphs need a trigram index.
func compareDraft(current, draft Note) draftChanges {
	change := draftChanges{draft.Path, map[int]bool{}, newFactIndex()}
	old := map[int][32]byte{}
	var order []int
	facts(current, func(value string, at PassageLocation) {
		order = append(order, at.Start)
		old[at.Start] = sha256.Sum256([]byte(normalized(value)))
	})
	type candidate struct {
		value string
		at    PassageLocation
		key   [32]byte
	}
	var pending []candidate
	facts(draft, func(value string, at PassageLocation) {
		key := sha256.Sum256([]byte(normalized(value)))
		if old[at.Start] == key {
			change.retained[at.Start] = true
			delete(old, at.Start)
		} else {
			pending = append(pending, candidate{value, at, key})
		}
	})
	// Match moved passages by content, consuming each old occurrence once.
	moved := map[[32]byte][]int{}
	for _, line := range order {
		if key, ok := old[line]; ok {
			moved[key] = append(moved[key], line)
		}
	}
	for _, p := range pending {
		if lines := moved[p.key]; len(lines) > 0 {
			change.retained[lines[0]] = true
			moved[p.key] = lines[1:]
		} else {
			change.added.add(fingerprint(p.value, p.at))
		}
	}
	return change
}
