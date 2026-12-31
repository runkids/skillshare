package memory

import "sort"

// Graph is what a picture of the notes is drawn from.
type Graph struct {
	// Links holds the listed notes that each note's text links to, sorted.
	Links map[string][]string `json:"links"`
	// Retired lists the notes that nobody needs to be led to: archived, replaced,
	// or deprecated where the folder declares the format. A search leaves out the
	// same ones, so a note whose replacement cannot answer yet is not among them.
	Retired []string `json:"retired"`
}

// ReadGraph reads what links to what. A link to a file that is not listed is left
// out, so no other path is ever named. The change log names every note it
// recorded and leads nobody anywhere: it has no links.
func ReadGraph(root string) (Graph, error) {
	// An index that cannot be read is reported beside the list of notes.
	lib, _ := openLibrary(root)
	listed, found := map[string]bool{}, map[string]map[string]bool{}
	catalog, err := scanCatalog(root, lib, func(note Note) {
		if note.Sensitive {
			return
		}
		listed[note.Path] = true
		if note.Invalid == "" && lib.skips(note) != SkipLog {
			found[note.Path] = indexLinks(note).notes
		}
	}, nil)
	if err != nil {
		return Graph{}, err
	}
	graph := Graph{Links: map[string][]string{}, Retired: []string{}}
	for from, notes := range found {
		for to := range notes {
			if listed[to] && to != from {
				graph.Links[from] = append(graph.Links[from], to)
			}
		}
		sort.Strings(graph.Links[from])
	}
	for rel := range listed {
		if catalog.archived[rel] || catalog.targets[rel] != "" || catalog.skipped[rel] == SkipDeprecated {
			graph.Retired = append(graph.Retired, rel)
		}
	}
	sort.Strings(graph.Retired)
	return graph, nil
}
