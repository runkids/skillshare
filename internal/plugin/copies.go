package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"skillshare/internal/trash"
)

// Why a plugin copy stays. The dashboard translates these.
const (
	CopyInUse      = "in-use"     // this configuration's plugin state names it
	CopyReferenced = "referenced" // a tool's own settings file names it (Detail: the file)
	CopyOMP        = "omp"        // OMP still lists or caches it; PruneOMP removes it there first
	CopyInstalled  = "installed"  // a tool lists the plugin as installed (Detail: the tool)
	CopyUnreadable = "unreadable" // a file or tool that may use it could not be read (Detail: which)
	CopyUnfinished = "unfinished" // an interrupted update left another version beside it
	CopyChanged    = "changed"    // not as Skillshare wrote it, so it may hold the user's edits
)

// CopyEntry is one plugin copy (snapshot) in this configuration's state folder.
type CopyEntry struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Plugin string `json:"plugin,omitempty"`
	Source string `json:"source,omitempty"`
	Bytes  int64  `json:"bytes"`
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Target is the OMP target whose store keeps the copy (CopyOMP), the one to prune.
	Target string `json:"target,omitempty"`
	Error  string `json:"error,omitempty"`
}

// CopiesPrune is what `plugin prune` moves, or would move, to the trash.
type CopiesPrune struct {
	DryRun  bool        `json:"dryRun"`
	Removed []CopyEntry `json:"removed"`
	Kept    []CopyEntry `json:"kept"`
	Bytes   int64       `json:"bytes"`
}

// Moved counts the copies that went to the trash.
func (p *CopiesPrune) Moved() int {
	moved := 0
	for _, e := range p.Removed {
		if e.Error == "" && !p.DryRun {
			moved++
		}
	}
	return moved
}

// CopiesDir is the folder that holds this configuration's plugin copies.
func (s *Service) CopiesDir() string { return s.managedRoot() }

// copyName is a snapshot folder's name: skillshare-<digest>, or skillshare-<plugin>-<digest>.
// The .previous and .failed folders of an unfinished update do not match.
var copyName = regexp.MustCompile(`^skillshare-(?:[a-zA-Z0-9_-]+-)?[0-9a-f]{16}$`)

// PruneCopies moves this configuration's plugin copies that nothing uses to trashBase, where
// they can be restored until the trash is cleaned up. Updates and reinstalls leave them behind.
// A copy goes only when Skillshare wrote it, nobody edited it, and neither this
// configuration's state nor any tool's own settings refer to it; whatever cannot be read
// keeps it. With only, no other copy is moved, so that a run stays within its preview.
func (s *Service) PruneCopies(ctx context.Context, trashBase string, dryRun bool, only []string) (*CopiesPrune, error) {
	managed := s.managedRoot()
	result := &CopiesPrune{DryRun: dryRun, Removed: []CopyEntry{}, Kept: []CopyEntry{}}
	if err := noSymlink(s.StateDir, managed); err != nil {
		return nil, fmt.Errorf("%w; nothing was removed", err)
	}
	if _, err := os.Lstat(managed); os.IsNotExist(err) {
		return result, nil
	}
	if !dryRun {
		unlock, err := s.Lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	entries, err := s.pluginCopies(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w; nothing was removed", err)
	}
	var failed error
	for _, e := range entries {
		if e.Reason != "" {
			result.Kept = append(result.Kept, e)
			continue
		}
		if only != nil && !slices.Contains(only, e.Name) {
			continue
		}
		if !dryRun {
			if _, err := trash.MoveToTrash(e.Path, trash.PluginCopyName(filepath.Base(managed), e.Name), trashBase); err != nil {
				e.Error, failed = err.Error(), fmt.Errorf("some plugin copies could not be moved to the trash")
			}
		}
		if e.Error == "" {
			result.Bytes += e.Bytes
		}
		result.Removed = append(result.Removed, e)
	}
	return result, failed
}

// pluginCopies lists this configuration's plugin copies, each with the first reason to keep it.
func (s *Service) pluginCopies(ctx context.Context) ([]CopyEntry, error) {
	managed := s.managedRoot()
	list, err := os.ReadDir(managed)
	if err != nil {
		return nil, err
	}
	d, err := s.load()
	if err != nil {
		return nil, err
	}
	inUse := map[string]bool{}
	for _, targets := range d.state.Bindings {
		for target, local := range targets {
			for _, r := range []*receipt{local.Applied, local.Pending, local.Legacy} {
				if r != nil {
					inUse[filepath.Base(s.snapshotPath(r.Binding, target))] = true
				}
			}
		}
	}
	registries, unreadable := s.copyRegistries()
	hosts := map[string]Host{}
	entries := []CopyEntry{}
	for _, item := range list {
		if !copyName.MatchString(item.Name()) || plainDir(filepath.Join(managed, item.Name())) != nil {
			continue
		}
		e := CopyEntry{Name: item.Name(), Path: filepath.Join(managed, item.Name())}
		owner, ownerErr := os.ReadFile(filepath.Join(e.Path, ".skillshare-owner"))
		e.Source, e.Plugin, _ = strings.Cut(string(owner), "\n")
		e.Bytes = treeBytes(e.Path)
		switch {
		// The state also names copies inside IDs, such as the path of a Pi package.
		case inUse[e.Name] || strings.Contains(string(d.stateRaw), e.Name):
			e.Reason = CopyInUse
		case copyUnfinished(e.Path):
			e.Reason = CopyUnfinished
		case ownerErr != nil:
			e.Reason = CopyChanged
		default:
			e.Reason, e.Detail, e.Target = copyReference(registries, e.Name)
			if e.Reason == "" && unreadable != "" {
				e.Reason, e.Detail = CopyUnreadable, unreadable
			}
			if e.Reason == "" {
				e.Reason, e.Detail = s.copyInstalled(ctx, e, hosts)
			}
			if e.Reason == "" && !copyUnchanged(e.Path) {
				e.Reason = CopyChanged
			}
		}
		entries = append(entries, e)
	}
	return entries, nil
}

// copyRegistry is the text of a file or folder listing in which a tool names the
// marketplaces and paths it loads plugins from.
// target is the OMP target that manages it, for tool omp.
type copyRegistry struct{ tool, path, text, target string }

func copyReference(registries []copyRegistry, name string) (reason, detail, target string) {
	for _, r := range registries {
		if strings.Contains(r.text, name) {
			if r.tool == "omp" {
				return CopyOMP, r.path, r.target
			}
			return CopyReferenced, r.path, ""
		}
	}
	return "", "", ""
}

// copyRegistries reads the settings of every tool that loads a plugin from its copy or lists
// the copy as a marketplace. It reads the files rather than asking the tools, so a tool that is
// not on PATH still counts, and looks in every config folder in the home folder besides the
// configured accounts, since one may have been in use when a copy was made. It also reads the
// settings of this project, or for a global configuration those of the projects it lists, the
// ones in Pi's trust.json and the ones whose Pi settings Skillshare changed: a project's Pi override names the global package's copy.
// unreadable names the first file that exists but cannot be read: it may refer to any copy.
func (s *Service) copyRegistries() (registries []copyRegistry, unreadable string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, "home folder"
	}
	fail := func(path string) {
		if unreadable == "" {
			unreadable = path
		}
	}
	read := func(tool, dir string, names ...string) {
		if dir == "" {
			return
		}
		for _, name := range names {
			path := filepath.Join(dir, filepath.FromSlash(name))
			raw, err := os.ReadFile(path)
			if err == nil {
				registries = append(registries, copyRegistry{tool: tool, path: path, text: string(raw)})
			} else if !trulyMissing(path, err) {
				fail(path)
			}
		}
	}
	// Each tool's folders: what its variables name, its defaults and its accounts.
	dirs := map[string][]string{
		"claude":   {os.Getenv("CLAUDE_CONFIG_DIR")},
		"codex":    {os.Getenv("CODEX_HOME")},
		"pi":       {os.Getenv("PI_CODING_AGENT_DIR")},
		"opencode": {os.Getenv("OPENCODE_CONFIG_DIR"), filepath.Join(home, ".config", "opencode"), filepath.Join(home, ".opencode")},
		"omp":      {},
	}
	for _, name := range PiForkEnv {
		dirs["pi"] = append(dirs["pi"], os.Getenv(name))
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		dirs["opencode"] = append(dirs["opencode"], filepath.Join(xdg, "opencode"))
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		dirs["omp"] = append(dirs["omp"], filepath.Join(xdg, "omp"))
	}
	if dir := os.Getenv("PI_CONFIG_DIR"); dir != "" {
		dirs["omp"] = append(dirs["omp"], filepath.Join(home, dir))
	}
	for _, a := range s.Accounts {
		dirs[a.Agent] = append(dirs[a.Agent], a.Dir)
	}
	list, err := os.ReadDir(home)
	if err != nil {
		fail(home)
	}
	for _, item := range list {
		path := filepath.Join(home, item.Name())
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			continue
		}
		for prefix, tool := range map[string]string{".claude": "claude", ".codex": "codex", ".omp": "omp"} {
			if strings.HasPrefix(item.Name(), prefix) {
				dirs[tool] = append(dirs[tool], path)
			}
		}
		if strings.HasPrefix(item.Name(), ".pi") {
			dirs["pi"] = append(dirs["pi"], filepath.Join(path, "agent"))
		}
	}
	unique := func(tool string) []string {
		slices.Sort(dirs[tool])
		return slices.Compact(dirs[tool])
	}
	for _, dir := range unique("claude") {
		read("claude", dir, "settings.json", "settings.local.json", "plugins/known_marketplaces.json", "plugins/installed_plugins.json")
	}
	for _, dir := range unique("codex") {
		read("codex", dir, "config.toml")
	}
	for _, dir := range unique("pi") {
		read("pi", dir, "settings.json")
	}
	for _, dir := range unique("opencode") {
		read("opencode", dir, "opencode.json", "opencode.jsonc", "config.json")
	}
	if path := os.Getenv("OPENCODE_CONFIG"); path != "" {
		read("opencode", filepath.Dir(path), filepath.Base(path))
	}
	registries = append(registries, copyRegistry{tool: "opencode", path: "OPENCODE_CONFIG_CONTENT", text: os.Getenv("OPENCODE_CONFIG_CONTENT")})
	for _, root := range unique("omp") {
		roots := []string{root}
		profiles, err := os.ReadDir(filepath.Join(root, "profiles"))
		if err != nil && !trulyMissing(filepath.Join(root, "profiles"), err) {
			fail(filepath.Join(root, "profiles"))
		}
		for _, p := range profiles {
			roots = append(roots, filepath.Join(root, "profiles", p.Name()))
		}
		for _, dir := range roots {
			first := len(registries)
			read("omp", dir, "marketplaces.json", "plugins/marketplaces.json", "plugins/installed_plugins.json")
			// PruneOMP finds a cache folder of an unregistered marketplace through its copy.
			cache := filepath.Join(dir, "plugins", "cache", "plugins")
			folders, err := os.ReadDir(cache)
			if err != nil && !trulyMissing(cache, err) {
				fail(cache)
			}
			names := []string{}
			for _, f := range folders {
				names = append(names, f.Name())
			}
			registries = append(registries, copyRegistry{tool: "omp", path: cache, text: strings.Join(names, "\n")})
			target := s.ompStoreTarget(home, dir)
			for i := first; i < len(registries); i++ {
				registries[i].target = target
			}
		}
	}
	projects := slices.Clone(s.ProjectRoots)
	for _, dir := range unique("pi") {
		// Pi notes here which projects it was told to trust, though not those it trusts through a
		// parent folder or by default.
		path := filepath.Join(dir, "trust.json")
		raw, err := os.ReadFile(path)
		var decisions map[string]*bool
		if err == nil && json.Unmarshal(trimBOM(raw), &decisions) == nil {
			projects = slices.AppendSeq(projects, maps.Keys(decisions))
		} else if err == nil || !trulyMissing(path, err) {
			fail(path)
		}
	}
	noted, err := os.ReadDir(s.piProjectsDir())
	if err != nil && !trulyMissing(s.piProjectsDir(), err) {
		fail(s.piProjectsDir())
	}
	for _, item := range noted {
		path := filepath.Join(s.piProjectsDir(), item.Name())
		root, err := os.ReadFile(path)
		if err != nil || !filepath.IsAbs(string(root)) {
			fail(path)
			continue
		}
		projects = append(projects, string(root))
	}
	if s.ProjectRoot != "" {
		projects = []string{s.ProjectRoot}
	}
	for _, root := range projects {
		read("claude", filepath.Join(root, ".claude"), "settings.json", "settings.local.json")
		read("codex", filepath.Join(root, ".codex"), "config.toml")
		read("pi", filepath.Join(root, ".pi"), "settings.json")
		read("opencode", root, "opencode.json", "opencode.jsonc", ".opencode/opencode.json", ".opencode/opencode.jsonc")
		read("omp", filepath.Join(root, ".omp"), "marketplaces.json", "plugins/marketplaces.json", "plugins/installed_plugins.json")
	}
	return registries, unreadable
}

// piProjectsDir holds a file per project whose Pi settings Skillshare changed, with the
// project's folder in it. A global configuration need not list such a project, and Pi need not
// name it, while its override names a copy of the global configuration.
func (s *Service) piProjectsDir() string { return filepath.Join(s.managedRoot(), "pi-projects") }

func (s *Service) notePiProject() error {
	if s.GlobalConfigPath == "" {
		return nil
	}
	global := *s
	global.ConfigPath = s.GlobalConfigPath
	root, err := filepath.Abs(s.ProjectRoot)
	if err != nil {
		return err
	}
	path := filepath.Join(global.piProjectsDir(), hash([]byte(root))[:16])
	if err := noSymlink(s.StateDir, path); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(root), 0600)
}

// trulyMissing tells a file that is not there from one behind a link whose target is away,
// such as settings kept on a drive that is not mounted.
func trulyMissing(path string, err error) bool {
	if !errors.Is(err, os.ErrNotExist) {
		return false
	}
	for {
		_, err := os.Lstat(path)
		if err == nil {
			_, err = os.Stat(path)
			return err == nil
		}
		parent := filepath.Dir(path)
		if !errors.Is(err, os.ErrNotExist) || parent == path {
			return false
		}
		path = parent
	}
}

// copyInstalled asks the tools whose settings Skillshare does not read (Copilot, Grok, Muse,
// the Antigravity CLI) whether the plugin is installed. Their copies are named after the
// source, plugin and target, which tells whose copy this is.
func (s *Service) copyInstalled(ctx context.Context, e CopyEntry, hosts map[string]Host) (reason, detail string) {
	for _, target := range s.targets() {
		if !commandTarget(s.agentOf(target)) || filepath.Base(s.snapshotPath(Binding{Source: e.Source, Plugin: e.Plugin}, target)) != e.Name {
			continue
		}
		h, ok := hosts[target]
		if !ok {
			h = s.host(ctx, target)
			hosts[target] = h
		}
		if h.Error != "" {
			return CopyUnreadable, target
		}
		for _, i := range h.Installed {
			if i.Name == e.Plugin || logicalName(i.ID) == e.Plugin || strings.Contains(i.path, e.Name) {
				return CopyInstalled, target
			}
		}
	}
	return "", ""
}

// CopyPlugin is the plugin the copy at path holds, "" when its owner file is gone.
func CopyPlugin(path string) string {
	owner, _ := os.ReadFile(filepath.Join(path, ".skillshare-owner"))
	_, name, _ := strings.Cut(string(owner), "\n")
	return name
}

func copyUnfinished(path string) bool {
	for _, suffix := range []string{".previous", ".failed"} {
		if _, err := os.Lstat(path + suffix); err == nil {
			return true
		}
	}
	return false
}

// copyUnchanged reports whether a copy holds what materialize wrote and nothing else.
func copyUnchanged(root string) bool {
	list, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	for _, item := range list {
		if !slices.Contains([]string{".skillshare-owner", ".skillshare-digest", partialMarker, ".claude-plugin", ".agents", "content"}, item.Name()) {
			return false
		}
	}
	digest, err := os.ReadFile(filepath.Join(root, ".skillshare-digest"))
	if err != nil {
		return false
	}
	unchanged, err := folderUnchanged(filepath.Join(root, "content"), string(digest), isPycache)
	return err == nil && unchanged
}
