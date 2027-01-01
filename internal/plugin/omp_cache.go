package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Native install recursively removes its runtime destination before linking the
// cache. Require an absent destination, including undeclared/transitive packages.
func ompEmptyRuntime(path string) error {
	if err := ompSafePath(path); err != nil {
		return err
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return fmt.Errorf("OMP runtime destination is not verified empty: %s", path)
	}
	return nil
}

// Preview may count only the exact link a verified earlier removal will free.
// Apply still requires an empty destination after executing that removal.
func ompPreviewRuntime(path string, cleanup *ompRemoval) error {
	if cleanup != nil && cleanup.linkPresent && cleanup.link == path {
		if err := ompSafePath(filepath.Dir(path)); err != nil {
			return err
		}
		if target, err := os.Readlink(path); err == nil && target == cleanup.target {
			return nil
		}
	}
	return ompEmptyRuntime(path)
}

func (s *Service) prepareOMPInstall(ctx context.Context, h Host, c *Change, cleanup *ompRemoval) {
	needsDependencies := false
	check := func() error {
		ref := c.Binding.Commit
		if ref == "" {
			ref = c.Binding.SourceRef
		}
		root, source, releaseSource, err := acquireRef(ctx, c.Binding.Source, ref)
		if err != nil {
			return err
		}
		defer releaseSource()
		d, err := discoverRoot(root, source, c.Binding.Entry)
		if err != nil {
			return err
		}
		if d.digestFor(c.Binding.Plugin) != c.Binding.Digest {
			return fmt.Errorf("OMP source changed; preview again")
		}
		for _, candidate := range d.Candidates {
			if candidate.Name != c.Binding.Plugin {
				continue
			}
			module, pkg, err := ompRemovalPackage(filepath.Join(root, candidate.pathFor("omp")), candidate.Name)
			if err != nil {
				return err
			}
			runtimeRoot := filepath.Dir(filepath.Dir(h.ompCacheRoot))
			if s.ProjectRoot != "" {
				runtimeRoot = filepath.Join(s.ProjectRoot, ".omp", "plugins")
			}
			c.ompRuntimePath = filepath.Join(runtimeRoot, "node_modules", filepath.FromSlash(module))
			if needsDependencies, err = ompNeedsDependencies(pkg); err != nil {
				return err
			}
			return ompPreviewRuntime(c.ompRuntimePath, cleanup)
		}
		return fmt.Errorf("OMP source no longer provides the reviewed plugin")
	}
	if err := check(); err != nil {
		c.Action, c.Message, c.MessageKey = "blocked", err.Error(), "plugins.error.ompRuntimeSafety"
		return
	}
	if !needsDependencies {
		return
	}
	if _, err := s.runBun(ctx, "", "--version"); err != nil {
		c.Action, c.Message, c.MessageKey, c.MessageArgs = "blocked", "This plugin needs its npm dependencies installed, and bun was not found or did not run on the machine running Skillshare; install bun there, then preview again.", "plugins.error.ompBunMissing", nil
		return
	}
	if c.MessageKey == "plugins.note.ompFreshCache" {
		c.Message, c.MessageKey = "Installs into a new cache identity without changing retained cache used by other projects, then installs its npm dependencies there with bun, without running install scripts. OMP loads the plugin's extensions at its next startup.", "plugins.note.ompFreshCacheDependencies"
		return
	}
	c.Message, c.MessageKey, c.MessageArgs = "Installs the reviewed snapshot, then its npm dependencies with bun in OMP's cache, without running install scripts. OMP loads the plugin's extensions at its next startup.", "plugins.note.ompDependencies", nil
}

// prepareOMPRepair marks an installed plugin whose cache folder lacks npm dependencies its
// package.json lists: one installed by an earlier Skillshare, or one whose bun install
// stopped partway. Applying the change installs them in that folder. Anything it cannot
// read leaves the change as it is, and a missing bun only says so: neither may block the
// rest of a sync.
func (s *Service) prepareOMPRepair(ctx context.Context, h Host, c *Change) {
	cache, err := ompInstalledCache(h, c.ID)
	if err != nil {
		return
	}
	if info, err := os.Lstat(cache); err != nil || !info.IsDir() {
		return
	}
	pkg, err := ompRemovalJSON(filepath.Join(cache, "package.json"))
	if err != nil || !ompDependenciesMissing(cache, pkg) {
		return
	}
	c.Guidance = true
	if _, err := s.runBun(ctx, "", "--version"); err != nil {
		c.Message, c.MessageKey, c.MessageArgs = "OMP's cache has none of this plugin's npm dependencies, so OMP cannot load its extensions; install bun on the machine running Skillshare, then sync again.", "plugins.note.ompDependenciesNeedBun", nil
		return
	}
	c.ompDependencies = cache
	c.Message, c.MessageKey, c.MessageArgs = "OMP's cache has none of this plugin's npm dependencies; installs them there with bun, without running install scripts. OMP loads the plugin's extensions at its next startup.", "plugins.note.ompDependenciesMissing", nil
}

// ompDependenciesMissing reports whether bun has yet to install the dependencies pkg lists:
// node_modules is absent, or a required one is not in it. bun puts direct dependencies at
// the top of node_modules; an optional one may be skipped on this platform.
func ompDependenciesMissing(cache string, pkg *ompRemovalFile) bool {
	if needs, err := ompNeedsDependencies(pkg); err != nil || !needs {
		return false
	}
	modules := filepath.Join(cache, "node_modules")
	if _, err := os.Lstat(modules); os.IsNotExist(err) {
		return true
	}
	deps, _ := ompRemovalObject(pkg, "dependencies")
	for name := range deps {
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\\x00") {
			return false
		}
		if _, err := os.Lstat(filepath.Join(modules, filepath.FromSlash(name), "package.json")); os.IsNotExist(err) {
			return true
		}
	}
	return false
}

// bunInstall installs a plugin's npm dependencies in its OMP cache folder. Install scripts
// stay off: the reviewed snapshot does not cover what they would run.
func (s *Service) bunInstall(ctx context.Context, cache string) error {
	if err := s.checkApplyIntent(); err != nil {
		return err
	}
	_, err := s.runBun(ctx, cache, "install", "--production", "--omit=peer", "--ignore-scripts")
	return err
}

// repairOMPDependencies installs the npm dependencies prepareOMPRepair found missing. The
// plugin was installed before, so a failure leaves it as it was.
func (s *Service) repairOMPDependencies(ctx context.Context, cache string) error {
	if err := s.bunInstall(ctx, cache); err != nil {
		return agentError{key: "plugins.error.ompDependenciesRepair", args: map[string]string{"path": cache},
			message: "bun could not install the plugin's npm dependencies in " + cache + "; the plugin is unchanged. Run `bun install --production --omit=peer --ignore-scripts` in that folder to see why, then sync again."}
	}
	return nil
}

// ompInstalledCache is the cache folder OMP's inventory names for an installed plugin.
func ompInstalledCache(h Host, id string) (string, error) {
	i := slices.IndexFunc(h.Installed, func(i Installed) bool { return i.ID == id })
	if i < 0 {
		return "", fmt.Errorf("native plugin was not found")
	}
	version := h.Installed[i].Version
	if version != "" && (filepath.Base(version) != version || strings.ContainsAny(version, "\\/\r\n\x00")) {
		return "", fmt.Errorf("unsafe OMP cache version")
	}
	return ompCachePath(h.ompCacheRoot, id, version), nil
}

// ompNeedsDependencies reports whether a plugin's package.json lists packages OMP leaves out:
// omp plugin install copies the plugin without installing them. Dev and peer dependencies
// are not needed at runtime, and OMP supplies the Pi runtime a peer would name.
func ompNeedsDependencies(pkg *ompRemovalFile) (bool, error) {
	deps, err := ompRemovalObject(pkg, "dependencies")
	if err != nil {
		return false, err
	}
	optional, err := ompRemovalObject(pkg, "optionalDependencies")
	if err != nil {
		return false, err
	}
	return len(deps)+len(optional) > 0, nil
}

// runBun runs bun in dir, or where the Agent CLIs run when dir is "".
func (s *Service) runBun(ctx context.Context, dir string, args ...string) ([]byte, error) {
	run := s.Run
	if run == nil {
		run = runCommand
	}
	if dir == "" {
		dir = s.ProjectRoot
	}
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = home
	}
	return run(ctx, dir, nil, "bun", args...)
}

// installOMPDependencies installs the npm dependencies of a plugin omp has installed, in the
// cache folder its inventory names. Install scripts stay off: the reviewed snapshot does not
// cover what they would run. A plugin left without its dependencies would fail at OMP's next
// start, so a failure undoes this scope's registration and keeps the cache, the way removal
// does; the next sync installs it again into a fresh cache.
func (s *Service) installOMPDependencies(ctx context.Context, h Host, target string, b Binding) error {
	cache, err := ompInstalledCache(h, b.ID)
	if err != nil {
		return err
	}
	// A missing folder would read as a plugin without dependencies.
	if info, err := os.Lstat(cache); err != nil || !info.IsDir() {
		return fmt.Errorf("OMP cache folder of the installed plugin was not found: %s", cache)
	}
	pkg, err := ompRemovalJSON(filepath.Join(cache, "package.json"))
	if err != nil {
		return err
	}
	needs, err := ompNeedsDependencies(pkg)
	if err != nil || !needs {
		return err
	}
	if err := s.bunInstall(ctx, cache); err == nil {
		return nil
	}
	undo := Change{Name: b.Plugin, Target: target, ID: b.ID, Action: "remove", Binding: b}
	s.prepareOMPRemoval(h, &undo)
	if undo.ompRemoval == nil || s.applyOMPRemoval(undo.ompRemoval) != nil {
		return agentError{key: "plugins.error.ompDependenciesKept", args: map[string]string{"path": cache},
			message: "bun could not install the plugin's npm dependencies in " + cache + ", and Skillshare could not undo the install; remove the plugin, then run `bun install --production --omit=peer --ignore-scripts` in that folder to see why."}
	}
	return agentError{key: "plugins.error.ompDependencies", args: map[string]string{"path": cache},
		message: "bun could not install the plugin's npm dependencies in " + cache + ", so Skillshare removed it from this scope again; the cache is retained. Run `bun install --production --omit=peer --ignore-scripts` in that folder to see why, then sync again."}
}

// Reinstalls use a new marketplace/cache identity instead of replacing the
// retained cache an invisible project can still use. Preview chooses the same
// first free identity until native state changes and invalidates its revision.
// A refresh never keeps its identity: OMP installs from the catalog cached when
// the marketplace was added, which still names the old version.
func ompFreshCache(h Host, c *Change) error {
	if err := ompSafePath(h.ompCacheRoot); err != nil {
		return err
	}
	if v := c.Binding.Version; v != "" && (filepath.Base(v) != v || strings.ContainsAny(v, "\\/\r\n\x00")) {
		return fmt.Errorf("unsafe OMP cache version")
	}
	original := c.ID
	name, _, ok := strings.Cut(original, "@")
	if !ok || !validOMPName(name) {
		return fmt.Errorf("invalid OMP plugin identity")
	}
	first := 0
	if c.ompRefresh {
		first = 1
	}
	for attempt := first; attempt < 100; attempt++ {
		candidate := original
		if attempt > 0 {
			candidate = name + "@skillshare-" + hash([]byte(fmt.Sprintf("%s\x00reinstall\x00%d", original, attempt)))[:16]
		}
		info, err := os.Lstat(ompCachePath(h.ompCacheRoot, candidate, c.Binding.Version))
		if os.IsNotExist(err) {
			if attempt > 0 {
				market := marketOf(candidate)
				if _, registered := h.Marketplaces[market]; registered {
					continue
				}
				c.ID, c.Binding.ID = candidate, candidate
				c.Message, c.MessageKey = "Installs into a new cache identity; retained cache used by other projects is not changed.", "plugins.note.ompFreshCache"
			}
			return nil
		}
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("unreadable or linked OMP cache destination")
		}
	}
	return fmt.Errorf("no free OMP cache identity")
}
