package plugin

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/filepreview"
)

// maxPreview keeps a stray bundle or binary from being sent to the browser whole.
const maxPreview = filepreview.MaxSize

// snapshotPackage verifies only this package's unresolved source ownership in
// memory. Current local receipts need no native queries; nothing is migrated.
func (s *Service) snapshotPackage(ctx context.Context, name string) (Package, error) {
	d, err := s.load()
	if err != nil {
		return Package{}, err
	}
	pack, ok := d.packages[name]
	if !ok {
		return Package{}, fmt.Errorf("plugin %q is not managed here", name)
	}
	targets := map[string]bool{}
	for target := range pack.Bindings {
		local := d.state.Bindings[name][target]
		candidate := d.legacy[name].Bindings[target]
		if local.Legacy != nil {
			candidate = local.Legacy.Binding
		}
		if local.Applied == nil && candidate.Source != "" {
			targets[target] = true
		}
	}
	if len(targets) == 0 {
		return pack, nil
	}
	hosts := map[string]Host{}
	s.adoptLegacy(d, func(target string) Host {
		if !targets[target] {
			return Host{Error: "outside requested plugin snapshot"}
		}
		if h, ok := hosts[target]; ok {
			return h
		}
		h := s.host(ctx, target)
		hosts[target] = h
		return h
	}, name)
	return d.packages[name], nil
}

// snapshotDir is the reviewed copy of a package's source, "" when there is none: an
// imported plugin has no source, so Skillshare never copied it. Each binding of a
// package can use a different source; the first locally owned snapshot answers.
func (s *Service) snapshotDir(name string) (string, error) {
	pack, err := s.snapshotPackage(context.Background(), name)
	if err != nil {
		return "", err
	}
	for _, target := range slices.Sorted(maps.Keys(pack.Bindings)) {
		b := pack.Bindings[target]
		if b.Source == "" || b.ID == "" || b.Cleanup || b.ContextChanged || !s.ownedSnapshot(b, target) {
			continue
		}
		dir := filepath.Join(s.snapshotPath(b, target), "content")
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", nil
}

// discoverSnapshot reads a remote source from the snapshot of a binding made from it, nil
// when there is none. An edited snapshot is not owned, so it does not answer.
func (s *Service) discoverSnapshot(ctx context.Context, r Request) *Discovery {
	name, source, entry := r.Name, r.Source, r.Entry
	policy := declaration{SourceRef: r.SourceRef, Track: r.Track, TagPrefix: r.TagPrefix}
	if name == "" || !strings.HasPrefix(source, "https://") {
		return nil
	}
	pack, err := s.snapshotPackage(ctx, name)
	if err != nil {
		return nil
	}
	for _, target := range slices.Sorted(maps.Keys(pack.Bindings)) {
		b := pack.Bindings[target]
		if b.Source != source || !policy.samePolicy(b) || b.Digest == "" || b.Cleanup || b.ContextChanged || !s.ownedSnapshot(b, target) {
			continue
		}
		found, err := discoverRoot(filepath.Join(s.snapshotPath(b, target), "content"), b.Source, entry)
		if err != nil {
			continue
		}
		// ownedSnapshot matched the content to b.Digest; the walk's own digest also counts any
		// bytecode the plugin's scripts left there.
		found.Track, found.TagPrefix, found.ReleaseTag = b.Track, b.TagPrefix, b.ReleaseTag
		found.Digest, found.SourceRef, found.Commit = b.Digest, b.SourceRef, b.Commit
		return found
	}
	return nil
}

// Files lists the snapshot, slash separated and sorted. Nothing is read from the network.
func (s *Service) Files(name string) ([]string, error) {
	dir, err := s.snapshotDir(name)
	if err != nil || dir == "" {
		return []string{}, err
	}
	return filepreview.List(dir)
}

// ReadFile reads one file of the snapshot, never one outside it.
func (s *Service) ReadFile(name, rel string) ([]byte, error) {
	dir, err := s.snapshotDir(name)
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, fs.ErrNotExist
	}
	return filepreview.Read(dir, rel)
}
