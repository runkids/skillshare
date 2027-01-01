package memory

import (
	"slices"
	"strings"
)

// A link can be followed either way. Only actual Markdown links contribute
// edges. Never open a destination: resolve it against the scoped catalog.
type linkGraph map[string][]edge
type edge struct{ path, relation string }

func (g linkGraph) connect(from string, links map[string]bool) {
	for to := range links {
		if !linkable(to) || to == from {
			continue
		}
		g[from] = append(g[from], edge{to, "link"})
		g[to] = append(g[to], edge{from, "backlink"})
	}
}

// Expand only the original hits. Direct matches keep their rank and priority.
// For a brief, do not let one hub fill the entire context.
func (g linkGraph) expand(hits []Hit, idx *searchIndex, c noteCatalog, o searchOptions) []Hit {
	limit := o.limit
	if o.brief {
		limit = len(hits) + DefaultRecallLimit
	}
	if len(hits) >= limit || len(g) == 0 {
		return hits
	}
	seen := map[string]bool{}
	for _, hit := range hits {
		seen[hit.Path] = true
	}
	eligible := func(rel string) bool {
		return linkable(rel) && !c.archived[rel] && c.skipped[rel] == "" && c.targets[rel] == "" && c.issues[rel] == "" && idx.current.docs[rel] != nil
	}
	for _, seed := range hits {
		if !eligible(seed.Path) {
			continue
		}
		edges := g[seed.Path]
		slices.SortFunc(edges, func(a, b edge) int {
			if a.relation != b.relation {
				if a.relation == "link" {
					return -1
				}
				return 1
			}
			return strings.Compare(a.path, b.path)
		})
		for _, e := range edges {
			rel := e.path
			if target := c.targets[rel]; target != "" && e.relation == "link" {
				rel = target
			}
			if seen[rel] || !eligible(rel) {
				continue
			}
			h, ok := idx.lead(rel, c, o)
			if !ok {
				continue
			}
			seen[rel] = true
			if rel != e.path {
				h.Replaces = e.path
			}
			h.RelatedTo, h.Relation = seed.Path, e.relation
			h.Matched = []string{}
			hits = append(hits, h)
			if len(hits) >= limit {
				return hits
			}
		}
	}
	return hits
}
