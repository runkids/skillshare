package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"skillshare/internal/install"
	"skillshare/internal/utils"
)

var namePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

// museID is the plugin id Muse accepts.
var museID = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,79}$`)
var githubPattern = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)

// Codex accepts only ASCII letters, digits, `_`, and `-` in marketplace names.
var marketUnsafe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// acquire checks out remote sources in an ephemeral directory, without running
// repository code or registering anything with an Agent. Callers must clean up.
func acquire(ctx context.Context, source string) (string, string, func(), error) {
	return acquireRef(ctx, source, "")
}

func acquireRef(ctx context.Context, source, ref string) (string, string, func(), error) {
	cleanup := func() {}
	if strings.HasPrefix(ref, "-") || strings.ContainsAny(ref, "\x00\r\n ") {
		return "", "", cleanup, fmt.Errorf("invalid source ref")
	}
	if strings.HasPrefix(source, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", "", cleanup, err
		}
		source = filepath.Join(home, source[2:])
	}
	if info, err := os.Stat(source); err == nil && info.IsDir() {
		if ref != "" {
			return "", "", cleanup, fmt.Errorf("source ref requires a remote Git source")
		}
		p, err := filepath.Abs(source)
		if err != nil {
			return "", "", cleanup, err
		}
		// Read from the real location: a linked parent (macOS /var -> /private/var) is not plugin content.
		root, err := filepath.EvalSymlinks(p)
		return root, p, cleanup, err
	}
	if isNpmSource(source) {
		return acquireNpm(ctx, source, ref)
	}
	var normalized, subdir, branch string
	if link, kind := githubPluginLink(source); link != nil {
		web, err := resolveGitHubPluginLink(link, kind)
		if err != nil {
			return "", "", cleanup, err
		}
		source, normalized, subdir = web.CloneURL, link.String(), web.Subdir
		if ref == "" {
			if web.Branch != "" && !install.IsCommitSHA(web.Branch) {
				branch = web.Branch
			} else {
				ref = web.Branch
			}
		}
	}
	source, err := remoteURL(source)
	if err != nil {
		return "", "", cleanup, err
	}
	if normalized == "" {
		normalized = source
	}
	root, err := os.MkdirTemp("", "skillshare-plugin-")
	if err != nil {
		return "", "", cleanup, err
	}
	cleanup = func() { _ = os.RemoveAll(root) }
	clone, err := filepath.EvalSymlinks(root)
	if err != nil {
		cleanup()
		return "", "", func() {}, err
	}
	args := []string{"-c", "core.hooksPath=/dev/null", "clone", "--depth", "1"}
	if branch != "" {
		args = append(args, "--branch", branch)
	}
	if subdir != "" {
		args = append(args, "--filter=blob:none", "--no-checkout")
	}
	if _, err = runCommand(ctx, "", nil, "git", append(args, "--", source, root)...); err != nil {
		cleanup()
		return "", "", func() {}, fmt.Errorf("download plugin source: %w", err)
	}
	checkout := "HEAD"
	if ref != "" {
		if _, err = runCommand(ctx, root, nil, "git", "fetch", "--depth", "1", "--", "origin", ref); err != nil {
			cleanup()
			return "", "", func() {}, fmt.Errorf("resolve source ref %q: %w", ref, err)
		}
		checkout = "FETCH_HEAD"
	}
	if subdir != "" {
		// Read the named tree, never Git metadata or a directory reached through a link.
		object, err := runCommand(ctx, clone, nil, "git", "cat-file", "-t", checkout+":"+subdir)
		if err != nil || strings.TrimSpace(string(object)) != "tree" {
			cleanup()
			return "", "", func() {}, pluginFolderError(subdir)
		}
		if _, err := runCommand(ctx, clone, nil, "git", "-c", "core.hooksPath=/dev/null", "sparse-checkout", "set", "--cone", "--", subdir); err != nil {
			cleanup()
			return "", "", func() {}, fmt.Errorf("select plugin folder: %w", err)
		}
	}
	if ref != "" || subdir != "" {
		if _, err := runCommand(ctx, root, nil, "git", "-c", "core.hooksPath=/dev/null", "checkout", "--detach", checkout); err != nil {
			cleanup()
			return "", "", func() {}, fmt.Errorf("check out plugin source: %w", err)
		}
	}
	if subdir != "" {
		folder := filepath.Join(clone, filepath.FromSlash(subdir))
		if err := noSymlink(clone, folder); err != nil {
			cleanup()
			return "", "", func() {}, pluginFolderError(subdir)
		}
		clone = folder
	}
	return clone, normalized, cleanup, nil
}

// treeDigest includes safe relative links, leaves out unsafe ones and rejects special files.
// The entire package tree is retained, including scripts and referenced assets.
func treeDigest(root string) (string, error) {
	digest, _, err := hashTree(root, nil)
	return digest, err
}

// isPycache names the bytecode folders Python writes beside the scripts an Agent runs from a
// plugin's folder. They are not an edit.
func isPycache(rel string) bool {
	return path.Base(rel) == "__pycache__"
}

// folderUnchanged reports whether dir still has the digest it was written with, leaving out what
// ignore names. Snapshots, and local copies written before isPycache applied, recorded the whole
// folder, so that digest still matches. A source that ships its own __pycache__ is compared
// whole, and bytecode Python rewrites there still reads as an edit. The error is one the folder
// could not be hashed with, such as a special file, so it is reported as itself, not as an edit.
func folderUnchanged(dir, want string, ignore func(string) bool) (bool, error) {
	actual, _, err := hashTree(dir, ignore)
	if err != nil || actual == want {
		return err == nil, err
	}
	if ignore == nil {
		return false, nil
	}
	actual, err = treeDigest(dir)
	return err == nil && actual == want, nil
}

// editedDetail says where a refused folder is and which of its files changed after marker was
// written, so the person who hits it, or reads their report, knows what to look at. A removed
// file, one put back with its old time, or a permission change has nothing newer to name; then
// files ignore names are listed beside that hint, since a source's own __pycache__ rewritten
// there may be the reason.
func editedDetail(dir, marker string, ignore func(string) bool) string {
	info, err := os.Stat(marker)
	if err != nil {
		return dir
	}
	newer := func(ignore func(string) bool) []string {
		var changed []string
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(dir, p)
			rel = filepath.ToSlash(rel)
			if rel != "." && ignore != nil && ignore(rel) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			if fi, err := d.Info(); err == nil && fi.ModTime().After(info.ModTime()) {
				changed = append(changed, rel)
			}
			return nil
		})
		return changed
	}
	list := func(files []string) string {
		if len(files) > 3 {
			return fmt.Sprintf("%s and %d more", strings.Join(files[:3], ", "), len(files)-3)
		}
		return strings.Join(files, ", ")
	}
	if changed := newer(ignore); len(changed) > 0 {
		return dir + ", changed: " + list(changed)
	}
	detail := dir + ", no edited file is newer than the copy: one may have been removed, added with an old time, or had its permissions changed"
	if ignore != nil {
		if runtime := newer(nil); len(runtime) > 0 {
			detail += "; newer files written at run time: " + list(runtime)
		}
	}
	return detail
}

// hashTree is treeDigest plus the links it left out, relative to root. ignore, when set, names
// slash-separated relative paths to leave out; an ignored directory is not descended.
func hashTree(root string, ignore func(string) bool) (string, map[string]bool, error) {
	return hashTreeFiles(root, ignore, nil)
}

// visit sees regular files included in the digest, relative to root.
func hashTreeFiles(root string, ignore func(string) bool, visit func(string)) (string, map[string]bool, error) {
	skipped, err := validateSourceLinks(root, ignore)
	if err != nil {
		return "", nil, err
	}
	h := sha256.New()
	var size int64
	count := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if rel != "." && ignore != nil && ignore(filepath.ToSlash(rel)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if skipped[rel] {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if utils.IsLinkMode(path, info.Mode()) {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%s\x00link\x00%s\x00", filepath.ToSlash(rel), link)
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported special file: %s", rel)
		}
		if visit != nil {
			visit(rel)
		}
		count++
		size += info.Size()
		if count > 20000 || size > 100*1024*1024 {
			return fmt.Errorf("plugin source exceeds 20,000 files or 100 MiB")
		}
		fmt.Fprintf(h, "%s\x00%d\x00%d\x00", filepath.ToSlash(rel), info.Mode().Perm(), info.Size())
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(h, f)
		_ = f.Close()
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), skipped, err
}

func Discover(ctx context.Context, source string) (*Discovery, error) {
	return DiscoverRef(ctx, source, "")
}

func DiscoverRef(ctx context.Context, source, ref string) (*Discovery, error) {
	if isNpmSource(source) {
		return nil, npmDiscoverError(source)
	}
	return DiscoverOptions(ctx, source, ref, "")
}

// remoteURL is the HTTPS address of a remote Git source, which may be written owner/repo.
func remoteURL(source string) (string, error) {
	if githubPattern.MatchString(source) {
		source = "https://github.com/" + source + ".git"
	}
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("use an existing directory, owner/repo, or HTTPS Git URL without credentials")
	}
	return source, nil
}

// remoteHead is the commit a remote Git source's default branch points at, read without downloading it.
func remoteHead(ctx context.Context, source string) (string, error) {
	source, err := remoteURL(source)
	if err != nil {
		return "", err
	}
	out, err := runCommand(ctx, "", nil, "git", "ls-remote", "--", source, "HEAD")
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if commit, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == "HEAD" {
			return commit, nil
		}
	}
	return "", fmt.Errorf("%s names no default branch", source)
}

func DiscoverOptions(ctx context.Context, source, ref, entry string) (*Discovery, error) {
	return discoverSource(ctx, source, ref, entry, false)
}

func discoverSource(ctx context.Context, source, ref, entry string, t3 bool) (*Discovery, error) {
	if t3 && (entry != "" || isNpmSource(source)) {
		return nil, fmt.Errorf("T3 requires a directory or Git source without --entry")
	}
	root, normalized, cleanup, err := acquireRef(ctx, source, ref)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	d, err := inspectRoot(root, t3, normalized, entry)
	if err == nil {
		d.SourceRef = ref
		// An npm release is immutable: its version pins the snapshot as a commit pins a Git one.
		if isNpmSource(normalized) {
			d.Commit = npmPackageVersion(root)
		}
		if strings.HasPrefix(normalized, "https://") {
			if commit, e := runCommand(ctx, root, nil, "git", "rev-parse", "HEAD"); e == nil {
				d.Commit = strings.TrimSpace(string(commit))
			} else {
				return nil, e
			}
		}
	}
	return d, err
}

func discoverRoot(root, source string, explicit ...string) (*Discovery, error) {
	return inspectRoot(root, false, source, explicit...)
}

func inspectRoot(root string, t3 bool, source string, explicit ...string) (*Discovery, error) {
	var indexes map[string]bool
	var visit func(string)
	if t3 {
		indexes = make(map[string]bool)
		visit = func(rel string) {
			if filepath.Base(rel) == "index.html" {
				indexes[rel] = true
			}
		}
	}
	digest, skipped, err := hashTreeFiles(root, nil, visit)
	if err != nil {
		return nil, err
	}
	result := &Discovery{TargetDefinitions: TargetDefinitions(), Source: source, Digest: digest, Candidates: []Candidate{}}
	if len(skipped) > 0 {
		links := slices.Sorted(maps.Keys(skipped))
		if len(links) > 3 {
			links = append(links[:3], "...")
		}
		result.Warnings = append(result.Warnings, fmt.Sprintf("Skipped %d broken or unsafe links; they are left out of the install: %s", len(skipped), strings.Join(links, ", ")))
	}
	if t3 {
		result.t3Indexes = indexes
		name := filepath.Base(t3SourceIdentity(source))
		if !namePattern.MatchString(name) {
			return nil, fmt.Errorf("invalid T3 frontend folder name %q", name)
		}
		c := Candidate{Name: name, Path: ".", TargetInfo: map[string]TargetPackage{"t3": {Components: []string{"custom frontend"}}}}
		c.collectTargets()
		result.Candidates = append(result.Candidates, c)
		return result, nil
	}
	if link, kind := githubPluginLink(source); kind == "blob" {
		if len(explicit) > 0 && explicit[0] != "" {
			return nil, errHerdrModLink
		}
		for _, c := range herdrCandidates(root, "") {
			if c.Name == herdrModName(link) && noSymlink(root, filepath.Join(root, c.Path)) == nil {
				c.HerdrPanel = supportsHerdrPanel(source, c.Name)
				result.Candidates = append(result.Candidates, c)
				return result, nil
			}
		}
		return nil, errHerdrModLink
	}
	repo := sync.OnceValue(func() string { return marketplaceRepo(root, source) })
	seenAt := map[string]int{}
	codexListed := map[string]bool{}
	var ompCatalog map[string]Candidate
	var antigravityCatalog map[string]Candidate
	// Read all native catalogs; the same package may be advertised more than once.
	for _, path := range []string{".agents/plugins/marketplace.json", ".omp-plugin/marketplace.json", ".antigravity-plugin/marketplace.json", ".claude-plugin/marketplace.json", ".cursor-plugin/marketplace.json", ".github/plugin/marketplace.json", ".plugin/marketplace.json", "marketplace.json"} {
		data, err := os.ReadFile(filepath.Join(root, path))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if path == ".omp-plugin/marketplace.json" {
			ompCatalog = map[string]Candidate{}
		}
		if path == ".antigravity-plugin/marketplace.json" {
			antigravityCatalog = map[string]Candidate{}
		}
		var catalog struct {
			Name    string                       `json:"name"`
			Plugins []map[string]json.RawMessage `json:"plugins"`
		}
		if err := json.Unmarshal(data, &catalog); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s: invalid marketplace: %v", path, err))
			continue
		}
		if !namePattern.MatchString(catalog.Name) {
			result.Warnings = append(result.Warnings, path+": marketplace requires a valid name")
			continue
		}
		seen := map[string]bool{}
		for _, fields := range catalog.Plugins {
			var name string
			_ = json.Unmarshal(fields["name"], &name)
			if !namePattern.MatchString(name) || seen[name] {
				result.Warnings = append(result.Warnings, fmt.Sprintf("%s: invalid or duplicate plugin name: %s", path, name))
				continue
			}
			seen[name] = true
			var rel string
			var folder *GitSubdir
			if json.Unmarshal(fields["source"], &rel) != nil {
				var src struct {
					Source string `json:"source"`
					Path   string `json:"path"`
					URL    string `json:"url"`
					Ref    string `json:"ref"`
					SHA    string `json:"sha"`
				}
				if err := json.Unmarshal(fields["source"], &src); err == nil && src.Source == "git-subdir" && path == ".claude-plugin/marketplace.json" && src.SHA == "" {
					if declared := gitSubdirRepo(src.URL); declared != "" {
						folder = &GitSubdir{Repo: declared, Path: strings.TrimPrefix(src.Path, "./"), Ref: src.Ref}
					}
				} else if src.Source == "local" {
					rel = src.Path
				} else if src.Source == "url" && (src.URL == "." || strings.HasPrefix(src.URL, "./")) {
					rel = src.URL
				}
			}
			// One broken entry marks its own row; the rest of the marketplace stays installable.
			c := Candidate{Name: name, Marketplace: catalog.Name, Targets: []string{}, Components: []string{}, TargetInfo: map[string]TargetPackage{}}
			clean := filepath.Clean(rel)
			switch {
			case folder != nil && !validPluginSubdir(folder.Path):
				c.block("plugins.problem.pathEscapes", "Plugin path escapes the marketplace: "+folder.Path, map[string]string{"path": folder.Path})
			case folder != nil && strings.EqualFold(folder.Repo, repo()) && !claudeCatalogComponents(fields):
				folder.Repo = repo()
				c.Path = folder.Path
				c.TargetInfo["claude"] = TargetPackage{GitSubdir: folder, Marketplace: catalog.Name, Components: []string{}}
			case rel == "":
				c.block("plugins.problem.externalSource", "This entry uses an external source. Add its Git repository directly, or install with the native client and import it.", nil)
				if folder != nil {
					c.TargetInfo["claude"] = TargetPackage{GitSubdir: folder, Problem: c.Problem, ProblemKey: c.ProblemKey}
				}
			case filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)):
				c.block("plugins.problem.pathEscapes", "Plugin path escapes the marketplace: "+rel, map[string]string{"path": rel})
			default:
				dir := filepath.Join(root, clean)
				found, err := inspect(dir, explicit...)
				ompPackage := false
				if info, ok := found.TargetInfo["omp"]; path == ".omp-plugin/marketplace.json" && ok && info.Manifest == "package.json" && (info.Problem == "" || info.ProblemKey == "plugins.problem.ompName") {
					// A marketplace names an OMP package independently of its optional npm name.
					ompPackage, err = true, nil
					info.Problem, info.ProblemKey, info.ProblemArgs = "", "", nil
					if !validOMPName(name) {
						info.block("plugins.problem.ompName", "OMP plugin names use only ASCII letters, digits, hyphens and dots, up to 64 characters", nil)
					}
					found.TargetInfo["omp"] = info
					found.collectTargets()
				}
				if _, claudeManifest := found.TargetInfo["claude"]; path == ".claude-plugin/marketplace.json" && !claudeManifest {
					// Claude makes plugin.json optional, even alongside another Agent's package manifest.
					claude := claudeCatalogCandidate(dir, name, fields)
					if err != nil {
						maps.Copy(claude.TargetInfo, found.TargetInfo)
						claude.collectTargets()
						found, err = claude, nil
					} else {
						maps.Copy(found.TargetInfo, claude.TargetInfo)
						found.collectTargets()
					}
				}
				switch {
				case err != nil:
					found.block("plugins.problem.noManifest", name+": "+err.Error(), nil)
				case found.Name != name:
					// Claude installs under the catalog's name; Codex refuses the mismatch.
					// pi installs by path and skillshare keys its binding by the catalog name,
					// so the npm name never reaches it.
					// ponytail: other Agents are unverified, so they are blocked too; unblock one once its CLI is checked.
					args := map[string]string{"name": name, "manifest": found.Name}
					for target, info := range found.TargetInfo {
						if target != "claude" && target != "pi" && !(target == "omp" && ompPackage) && info.Problem == "" {
							info.block("plugins.problem.catalogNameDiffers", "Catalog and manifest names differ for "+name, args)
							found.TargetInfo[target] = info
						}
					}
					found.collectTargets()
					if len(found.Targets) == 0 {
						found.block("plugins.problem.catalogNameDiffers", "Catalog and manifest names differ for "+name, args)
					}
				}
				c = found
				c.Name, c.Path, c.Marketplace = name, filepath.ToSlash(clean), catalog.Name
				for target, info := range c.TargetInfo {
					info.Marketplace = catalog.Name
					if target == "omp" {
						var version string
						if json.Unmarshal(fields["version"], &version) == nil && version != "" {
							info.Version = version
						}
					}
					c.TargetInfo[target] = info
				}
				if path == ".claude-plugin/marketplace.json" {
					c.catalogEntry = claudeEntryFields(fields)
				}
			}
			if path == ".omp-plugin/marketplace.json" {
				native := c
				native.TargetInfo = maps.Clone(c.TargetInfo)
				ompCatalog[c.Name] = native
			}
			if path == ".antigravity-plugin/marketplace.json" {
				native := c
				native.TargetInfo = maps.Clone(c.TargetInfo)
				antigravityCatalog[c.Name] = native
			}
			if i, ok := seenAt[c.Name]; ok {
				// An external entry has no path; a catalog that points inside the source wins over it.
				// The same folder may be readable by one catalog only (Claude allows no plugin.json).
				switch previous := result.Candidates[i].Path; {
				case c.Path == "" || (c.Path == previous && c.Problem != ""):
				case previous == "":
					result.Candidates[i] = c
				case result.Candidates[i].Problem != "":
					// Codex reads only its own catalog, so a folder it rejected there is not replaced.
					if codexListed[c.Name] {
						delete(c.TargetInfo, "codex")
						c.collectTargets()
					}
					result.Candidates[i] = c
				case c.Problem == "":
					mergeCatalogPath(&result.Candidates[i], c, catalogOwner[path])
				}
				continue
			}
			seenAt[c.Name] = len(result.Candidates)
			codexListed[c.Name] = path == ".agents/plugins/marketplace.json"
			result.Candidates = append(result.Candidates, c)
		}
	}
	if len(result.Candidates) == 0 {
		c, err := inspect(root, explicit...)
		if err != nil {
			entry := ""
			if len(explicit) > 0 {
				entry = explicit[0]
			}
			result.Candidates = herdrCandidates(root, entry)
			if len(result.Candidates) == 0 {
				return nil, err
			}
		} else {
			c.Path = "."
			result.Candidates = append(result.Candidates, c)
		}
	}
	for i := range result.Candidates {
		c := &result.Candidates[i]
		c.HerdrPanel = slices.Contains(c.Targets, "herdr-app") && c.TargetInfo["herdr-app"].Entry == "" && supportsHerdrPanel(source, c.Name)
		// OMP reads its own marketplace exclusively when present, even if an entry is broken.
		if ompCatalog != nil {
			native, ok := ompCatalog[c.Name]
			info, supported := native.TargetInfo["omp"]
			delete(c.TargetInfo, "omp")
			if ok {
				if native.Problem != "" {
					info.block(native.ProblemKey, native.Problem, native.ProblemArgs)
				} else if !supported {
					info.block("plugins.problem.noManifest", native.Name+": no OMP-compatible manifest found", nil)
				}
				info.Path = native.Path
				c.TargetInfo["omp"] = info
			}
		}
		// Antigravity reads its own marketplace exclusively when present, even if an entry is broken.
		if antigravityCatalog != nil {
			native, ok := antigravityCatalog[c.Name]
			info, supported := native.TargetInfo["antigravity"]
			delete(c.TargetInfo, "antigravity")
			delete(c.TargetInfo, "antigravity-cli")
			if ok {
				if native.Problem != "" {
					info.block(native.ProblemKey, native.Problem, native.ProblemArgs)
				} else if !supported {
					info.block("plugins.problem.noManifest", native.Name+": no Antigravity-compatible manifest found", nil)
				}
				info.Path = native.Path
				c.TargetInfo["antigravity"] = info
				c.TargetInfo["antigravity-cli"] = info
			}
		}
		c.collectTargets()
	}
	return result, nil
}

// catalogOwner is the Agent each native catalog is written for.
var catalogOwner = map[string]string{".agents/plugins/marketplace.json": "codex", ".omp-plugin/marketplace.json": "omp", ".antigravity-plugin/marketplace.json": "antigravity", ".claude-plugin/marketplace.json": "claude", ".cursor-plugin/marketplace.json": "cursor", ".github/plugin/marketplace.json": "copilot", ".plugin/marketplace.json": "copilot"}

// mergeCatalogPath folds in the same plugin advertised by another catalog, possibly in another
// folder. An Agent keeps the folder found first, unless its own catalog says otherwise or that
// folder was rejected. Codex reads only its own catalog, so a folder rejected there stays rejected.
func mergeCatalogPath(kept *Candidate, c Candidate, owner string) {
	for target, info := range c.TargetInfo {
		if existing, ok := kept.TargetInfo[target]; info.Problem != "" || (ok && target != owner && (existing.Problem == "" || target == "codex")) {
			continue
		}
		info.Path = c.Path
		kept.TargetInfo[target] = info
	}
	if kept.catalogEntry == nil {
		kept.catalogEntry = c.catalogEntry
	}
	kept.collectTargets()
}

func copyTree(root, dest string) error {
	_, skipped, err := hashTree(root, nil)
	if err != nil {
		return err
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		to := filepath.Join(dest, rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(to, 0755)
		}
		if skipped[rel] {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if utils.IsLinkMode(path, info.Mode()) {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, to)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported file: %s", rel)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, info.Mode().Perm())
	})
}
