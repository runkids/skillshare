package plugin

import (
	"context"
	"slices"
	"strings"
)

// codexCatalogMarket is the marketplace Codex lists from its remote catalog. Listing it, or every
// marketplace at once, downloads the whole catalog (over 250 MB) when the cached copy is more than
// three hours old, and a download that CommandTimeout stops saves nothing for the next try (#2087).
const codexCatalogMarket = "openai-curated-remote"

func marketOf(id string) string {
	_, market, _ := strings.Cut(id, "@")
	return market
}

// skipsCatalog reports whether boundHost can answer for ids without Codex's remote catalog.
func (s *Service) skipsCatalog(target string, ids []string) bool {
	return s.agentOf(target) == "codex" && !slices.ContainsFunc(ids, func(id string) bool { return marketOf(id) == codexCatalogMarket })
}

// boundHost is host for an operation that only looks up plugins by ID. ids are the ones it knows
// before it reads. For Codex, Installed leaves out the plugins of the remote catalog unless ids
// names one, so use host to show or search everything that is installed.
func (s *Service) boundHost(ctx context.Context, target string, ids ...string) Host {
	if !s.skipsCatalog(target, ids) {
		return s.host(ctx, target)
	}
	return s.hostListing(ctx, target, func(markets marketLookup) ([]Installed, error) {
		installed, err := s.codexInstalled(ctx, target, markets)
		if err != nil {
			// A Codex that does not answer would only hold the full list up as long again.
			if key, _ := ErrorKey(err); key == "plugins.error.timeout" {
				return nil, err
			}
			if installed, err = s.installed(ctx, target); err != nil {
				return nil, err
			}
			installed = slices.DeleteFunc(installed, func(i Installed) bool { return marketOf(i.ID) == codexCatalogMarket })
		}
		// A plan's revision covers this list, so both ways of reading it must agree.
		slices.SortFunc(installed, func(a, b Installed) int { return strings.Compare(a.ID, b.ID) })
		return installed, nil
	})
}

// codexInstalled lists the marketplaces registered with Codex one at a time. Together they are
// everything Codex's full list has except the remote catalog.
func (s *Service) codexInstalled(ctx context.Context, target string, markets marketLookup) ([]Installed, error) {
	registered, err := markets()
	if err != nil {
		return nil, err
	}
	installed := []Installed{}
	for market := range registered {
		data, err := s.run(ctx, target, "plugin", "list", "--marketplace", market, "--json")
		if err != nil {
			return nil, err
		}
		items, err := parseInventory("codex", data, s.ProjectRoot)
		if err != nil {
			return nil, err
		}
		installed = append(installed, items...)
	}
	return installed, nil
}

// boundIDs lists every native ID d can look up on target: the bindings, the declared native IDs,
// and what this machine's receipts and legacy hints recorded. names limits it to those packages.
func (d *document) boundIDs(target string, names ...string) []string {
	var ids []string
	other := func(name string) bool { return len(names) != 0 && !slices.Contains(names, name) }
	add := func(id string) {
		if id != "" {
			ids = append(ids, id)
		}
	}
	for name, p := range d.packages {
		if other(name) {
			continue
		}
		add(p.Bindings[target].ID)
	}
	for name, p := range d.intent {
		if other(name) {
			continue
		}
		add(p.Bindings[target].Native)
	}
	for name, p := range d.legacy {
		if other(name) {
			continue
		}
		add(p.Bindings[target].ID)
	}
	for name, targets := range d.state.Bindings {
		if other(name) {
			continue
		}
		local := targets[target]
		for _, r := range []*receipt{local.Applied, local.Pending, local.Legacy} {
			if r != nil {
				add(r.Binding.ID)
			}
		}
	}
	return ids
}
