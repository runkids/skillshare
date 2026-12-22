package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/utils"
)

// OMPPrune is what `plugin prune` removes, or would remove, from OMP: the marketplaces this
// configuration registered for earlier snapshots, their plugin cache folders and the
// snapshots behind them. Updates install into a fresh identity and keep the old one, because
// OMP's cache is shared by every project (see ompFreshCache); nothing else removes them.
type OMPPrune struct {
	Target  string          `json:"target"`
	DryRun  bool            `json:"dryRun"`
	Removed []OMPPruneEntry `json:"removed"`
	Kept    []OMPPruneEntry `json:"kept"`
	Bytes   int64           `json:"bytes"`
}

// OMPPruneEntry is one marketplace identity with everything stored under it.
type OMPPruneEntry struct {
	Marketplace string   `json:"marketplace"`
	Registered  bool     `json:"registered,omitempty"`
	Caches      []string `json:"caches,omitempty"`
	Snapshot    string   `json:"snapshot,omitempty"`
	Bytes       int64    `json:"bytes"`
	Reason      string   `json:"reason,omitempty"`
	Error       string   `json:"error,omitempty"`
}

// PruneOMP removes this configuration's OMP marketplace identities that nothing uses. Only an
// identity this configuration created is a candidate: a registered marketplace rooted at its
// snapshot, or a cache folder whose snapshot is still here. It stays while this
// configuration's plugin state names it, OMP lists it as installed, or the user registry or
// any project registry Skillshare or OMP knows of refers to or links its cache. An unreadable
// registry or state keeps everything. A project neither knows of, such as one where the
// plugin was installed by hand with an OMP release older than 18.13.0, is not seen.
func (s *Service) PruneOMP(ctx context.Context, target string, dryRun bool) (*OMPPrune, error) {
	if s.agentOf(target) != "omp" {
		return nil, fmt.Errorf("prune only cleans up Oh My Pi; run skillshare plugin prune --target omp")
	}
	if !dryRun {
		unlock, err := s.Lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	h := s.host(ctx, target)
	if h.Error != "" {
		return nil, fmt.Errorf("%s", h.Error)
	}
	if !ompVerified(h.Version) || h.ompCacheRoot == "" || h.Marketplaces == nil {
		return nil, fmt.Errorf("OMP prune requires a verified version (%s), its plugin cache folder and its marketplace list; nothing was removed", ompVerifiedRange)
	}
	cacheRoot := h.ompCacheRoot
	// Deleting through a linked folder would remove files outside OMP's cache or this
	// configuration's snapshots.
	if ompSafePath(cacheRoot) != nil || noSymlink(s.StateDir, s.managedRoot()) != nil {
		return nil, fmt.Errorf("OMP's plugin cache or Skillshare's snapshot folder is linked or unreadable; nothing was removed")
	}
	userRoot := filepath.Dir(filepath.Dir(cacheRoot))
	if !dryRun {
		release, err := ompAcquireLock(filepath.Join(userRoot, "installed_plugins.json"))
		if err != nil {
			return nil, fmt.Errorf("cannot lock OMP's plugin registry: %w", err)
		}
		defer func() { _ = release() }()
	}
	keep, err := s.ompInUse(h, userRoot)
	if err != nil {
		return nil, fmt.Errorf("%w; nothing was removed", err)
	}
	entries, err := s.ompPruneCandidates(h, cacheRoot)
	if err != nil {
		return nil, fmt.Errorf("%w; nothing was removed", err)
	}
	result := &OMPPrune{Target: target, DryRun: dryRun, Removed: []OMPPruneEntry{}, Kept: []OMPPruneEntry{}}
	for _, e := range entries {
		if e.Reason == "" {
			e.Reason = keep[e.Marketplace]
		}
		if e.Reason != "" {
			result.Kept = append(result.Kept, e)
			continue
		}
		result.Removed = append(result.Removed, e)
		result.Bytes += e.Bytes
	}
	if dryRun {
		return result, nil
	}
	failed := false
	for i := range result.Removed {
		if err := s.ompPruneOne(ctx, target, result.Removed[i]); err != nil {
			result.Removed[i].Error, failed = err.Error(), true
			result.Bytes -= result.Removed[i].Bytes
		}
	}
	if failed {
		return result, fmt.Errorf("some OMP marketplaces could not be removed")
	}
	return result, nil
}

// ompPruneOne removes the marketplace first, so OMP never lists one whose snapshot is gone.
// OMP's marketplace removal deletes only its registration and catalog copy (manager.ts
// removeMarketplace, unchanged from v18.6.1 to v19.4.3), never plugin cache.
func (s *Service) ompPruneOne(ctx context.Context, target string, e OMPPruneEntry) error {
	if e.Registered {
		if _, err := s.run(ctx, target, "plugin", "marketplace", "remove", e.Marketplace); err != nil {
			return err
		}
	}
	for _, path := range e.paths() {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

// paths are the folders stored under an identity: its cache folders, then its snapshot.
func (e OMPPruneEntry) paths() []string {
	if e.Snapshot == "" {
		return e.Caches
	}
	return append(slices.Clone(e.Caches), e.Snapshot)
}

// ompPruneCandidates lists this configuration's OMP identities with their cache and snapshot.
// An identity whose files are not plain folders is listed as kept.
func (s *Service) ompPruneCandidates(h Host, cacheRoot string) ([]OMPPruneEntry, error) {
	managed := s.managedRoot()
	found := map[string]*OMPPruneEntry{}
	for name, root := range h.Marketplaces {
		if strings.HasPrefix(name, "skillshare-") && root != "" && filepath.Clean(root) == filepath.Join(managed, name) {
			found[name] = &OMPPruneEntry{Marketplace: name, Registered: true}
		}
	}
	caches := map[string][]string{}
	list, err := os.ReadDir(cacheRoot)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("cannot read OMP's plugin cache: %w", err)
	}
	for _, entry := range list {
		// OMP names a cache folder <marketplace>___<plugin>___<version>; names cannot hold "_".
		market, _, ok := strings.Cut(entry.Name(), "___")
		if ok && strings.HasPrefix(market, "skillshare-") {
			caches[market] = append(caches[market], filepath.Join(cacheRoot, entry.Name()))
		}
	}
	for market := range caches {
		if found[market] == nil && plainDir(filepath.Join(managed, market)) == nil {
			found[market] = &OMPPruneEntry{Marketplace: market}
		}
	}
	entries := []OMPPruneEntry{}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		e := found[name]
		snapshot := filepath.Join(managed, name)
		if err := plainDir(snapshot); err == nil {
			e.Snapshot = snapshot
		} else if !os.IsNotExist(err) {
			e.Reason = "its snapshot is not a plain folder"
		}
		e.Caches = caches[name]
		for _, cache := range e.Caches {
			if plainDir(cache) != nil {
				e.Reason = "a cache entry is not a plain folder"
			}
		}
		if e.Reason == "" {
			for _, path := range e.paths() {
				e.Bytes += treeBytes(path)
			}
		}
		entries = append(entries, *e)
	}
	return entries, nil
}

// ompInUse maps each marketplace something still uses to the first reason found.
func (s *Service) ompInUse(h Host, userRoot string) (map[string]string, error) {
	keep := map[string]string{}
	use := func(market, reason string) {
		if _, seen := keep[market]; !seen && market != "" {
			keep[market] = reason
		}
	}
	d, err := s.load()
	if err != nil {
		return nil, err
	}
	for _, targets := range d.state.Bindings {
		for target, local := range targets {
			for _, r := range []*receipt{local.Applied, local.Pending, local.Legacy} {
				if r == nil {
					continue
				}
				_, market, _ := strings.Cut(r.Binding.ID, "@")
				use(market, "named by this configuration's plugin state")
				use(filepath.Base(s.snapshotPath(r.Binding, target)), "named by this configuration's plugin state")
			}
		}
	}
	for _, i := range h.Installed {
		use(i.Marketplace, "installed in OMP")
	}
	roots, err := s.ompRegistryRoots(userRoot)
	if err != nil {
		return nil, err
	}
	for _, root := range roots {
		if err := ompRootReferences(root, h.ompCacheRoot, use); err != nil {
			return nil, err
		}
	}
	return keep, nil
}

// ompRegistryRoots lists every OMP plugin root that may refer to the shared cache: the user's,
// this project's, each project OMP indexed (18.13.0+ records project installs in
// project_registries.json) and each project any Skillshare configuration installed OMP
// plugins into, from the receipts in every plugin state on this machine.
func (s *Service) ompRegistryRoots(userRoot string) ([]string, error) {
	roots := []string{userRoot}
	if s.ProjectRoot != "" {
		roots = append(roots, filepath.Join(s.ProjectRoot, ".omp", "plugins"))
	}
	index, present, err := ompReferenceJSON(filepath.Join(userRoot, "project_registries.json"))
	if err != nil {
		return nil, fmt.Errorf("cannot read OMP's project index: %w", err)
	}
	if present {
		var registries []string
		if json.Unmarshal(index["registries"], &registries) != nil || registries == nil {
			return nil, fmt.Errorf("cannot read OMP's project index: unrecognized registries list")
		}
		for _, registry := range registries {
			if !filepath.IsAbs(registry) {
				return nil, fmt.Errorf("cannot read OMP's project index: %s is not an absolute path", registry)
			}
			roots = append(roots, filepath.Dir(registry))
		}
	}
	states, err := filepath.Glob(filepath.Join(s.StateDir, "plugins", "*", "state.json"))
	if err != nil {
		return nil, err
	}
	for _, path := range states {
		projects, err := ompStateProjects(path)
		if err != nil {
			return nil, fmt.Errorf("cannot read plugin state %s: %w", path, err)
		}
		for _, project := range projects {
			roots = append(roots, filepath.Join(project, ".omp", "plugins"))
		}
	}
	slices.Sort(roots)
	return slices.Compact(roots), nil
}

// ompStateProjects lists the projects whose OMP receipts a plugin state holds. A receipt's
// store is [agent, root, cli, project] (see storeIdentity).
func ompStateProjects(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var state struct {
		Bindings map[string]map[string]map[string]json.RawMessage `json:"bindings"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, err
	}
	projects := []string{}
	for _, targets := range state.Bindings {
		for _, local := range targets {
			for _, field := range []string{"applied", "pending", "legacy"} {
				var r *receipt
				if raw, ok := local[field]; !ok || json.Unmarshal(raw, &r) != nil || r == nil {
					continue
				}
				var store []any
				if json.Unmarshal([]byte(r.Store), &store) != nil || len(store) != 4 || store[0] != "omp" {
					continue
				}
				if project, _ := store[3].(string); project != "" {
					projects = append(projects, project)
				}
			}
		}
	}
	return projects, nil
}

// ompRootReferences reports each marketplace an OMP plugin root registers or links into the
// cache. A missing root refers to nothing; an unreadable or ambiguous one is an error.
func ompRootReferences(root, cacheRoot string, use func(market, reason string)) error {
	registry := filepath.Join(root, "installed_plugins.json")
	reg, present, err := ompReferenceJSON(registry)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", registry, err)
	}
	// Another registry layout could refer to the cache in a way this does not read.
	plugins := map[string]json.RawMessage{}
	if present && (string(reg["version"]) != "2" || json.Unmarshal(reg["plugins"], &plugins) != nil || plugins == nil) {
		return fmt.Errorf("cannot read %s: unsupported registry version or plugins map", registry)
	}
	for id, raw := range plugins {
		var entries []struct{ InstallPath string }
		if json.Unmarshal(raw, &entries) != nil {
			return fmt.Errorf("cannot read %s: unrecognized entry for %s", registry, id)
		}
		_, market, _ := strings.Cut(id, "@")
		use(market, "registered in "+registry)
		for _, e := range entries {
			use(ompCacheMarket(e.InstallPath, cacheRoot), "registered in "+registry)
		}
	}
	modules := filepath.Join(root, "node_modules")
	dirs := []string{modules}
	for len(dirs) > 0 {
		dir := dirs[0]
		dirs = dirs[1:]
		list, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", dir, err)
		}
		for _, entry := range list {
			path := filepath.Join(dir, entry.Name())
			if dir == modules && strings.HasPrefix(entry.Name(), "@") && entry.IsDir() {
				dirs = append(dirs, path)
				continue
			}
			// A Windows junction reads as irregular, not as a link.
			info, err := entry.Info()
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", path, err)
			}
			if !utils.IsLinkMode(path, info.Mode()) {
				continue
			}
			link, err := os.Readlink(path)
			if err != nil {
				return fmt.Errorf("cannot read %s: %w", path, err)
			}
			if !filepath.IsAbs(link) {
				link = filepath.Join(dir, link)
			}
			use(ompCacheMarket(link, cacheRoot), "linked from "+path)
		}
	}
	return nil
}

// ompReferenceJSON reads an OMP registry only to find references, so it follows links,
// unlike the files removal rewrites. present is false for a missing file; an ambiguous one is
// an error.
func ompReferenceJSON(path string) (body map[string]json.RawMessage, present bool, err error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !json.Valid(raw) || jsonDuplicateKeys(raw) || json.Unmarshal(raw, &body) != nil || body == nil {
		return nil, false, fmt.Errorf("not an unambiguous JSON object")
	}
	return body, true, nil
}

// ompCacheMarket is the marketplace of a path inside OMP's plugin cache, "" for any other path.
func ompCacheMarket(path, cacheRoot string) string {
	rel, err := filepath.Rel(cacheRoot, filepath.Clean(path))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	market, _, ok := strings.Cut(first, "___")
	if !ok {
		return ""
	}
	return market
}

// plainDir is nil for a directory that is not a link.
func plainDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a plain folder", path)
	}
	return nil
}

// treeBytes is the size of the files under root, without following links.
func treeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}
