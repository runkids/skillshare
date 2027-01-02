package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

const (
	maxSourceFiles = 20000
	maxSourceBytes = 100 * 1024 * 1024
	// maxCatalogBytes bounds a marketplace read from a source too large to digest whole.
	maxCatalogBytes = 1 << 20
	// partialMarker marks a snapshot that holds only one package of its source.
	partialMarker = ".skillshare-partial"
)

var errSourceTooLarge = errors.New("plugin source exceeds 20,000 files or 100 MiB")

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
		count++
		size += info.Size()
		if count > maxSourceFiles || size > maxSourceBytes {
			return errSourceTooLarge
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
	return discoverOptions(ctx, source, ref, entry, false)
}

// DiscoverAdd also checks the already acquired tree for native Pi Roam plugins.
// Ordinary CLI discovery and managed snapshots never route into a terminal handoff.
func (s *Service) DiscoverAdd(ctx context.Context, source, ref string) (*Discovery, error) {
	if s.ProjectRoot != "" || isNpmSource(source) {
		return s.Discover(ctx, source, ref, "")
	}
	d, err := discoverOptions(ctx, source, ref, "", true)
	if err != nil {
		return nil, err
	}
	return s.withAccounts(d), nil
}

func discoverOptions(ctx context.Context, source, ref, entry string, detectRoam bool) (*Discovery, error) {
	root, normalized, cleanup, err := acquireRef(ctx, source, ref)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	d, err := discoverRoot(root, normalized, entry)
	if detectRoam {
		key, _ := ErrorKey(err)
		if err == nil || key == "plugins.error.noPluginSource" {
			if arg := roamAddArgument(root, normalized, ref); arg != "" {
				if err != nil {
					d = &Discovery{Source: normalized, Candidates: []Candidate{}}
					err = nil
				}
				d.RoamSource = arg
			}
		}
	}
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
	// A source over the limits can still be a marketplace of small packages: each declared
	// package is then limited, digested and copied on its own.
	digest, skipped, err := hashTree(root, nil)
	tooLarge := err
	scoped := errors.Is(err, errSourceTooLarge)
	if scoped {
		digest, skipped = "", nil
	} else if err != nil {
		return nil, err
	}
	result := &Discovery{TargetDefinitions: TargetDefinitions(), Source: source, Digest: digest, Candidates: []Candidate{}}
	result.warnSkipped(skipped)
	if link, kind := githubPluginLink(source); kind == "blob" {
		if scoped {
			return nil, tooLarge
		}
		if len(explicit) > 0 && explicit[0] != "" {
			return nil, errHerdrModLink
		}
		herdrMods, _ := herdrCandidates(root, "")
		for _, c := range herdrMods {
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
		if scoped {
			if err := boundedCatalog(root, path); err != nil {
				return nil, err
			}
		}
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
			case scoped && !plainDirectory(root, filepath.Join(root, clean)):
				c.Path = filepath.ToSlash(clean)
				c.block("", "Plugin folder is missing or reached through a link: "+rel, nil)
			default:
				dir := filepath.Join(root, clean)
				found, err := inspect(dir, explicit...)
				if errors.Is(err, errSourceTooLarge) {
					c.Path = filepath.ToSlash(clean)
					c.block("", name+": "+err.Error(), nil)
					break
				}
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
		if scoped {
			return nil, tooLarge
		}
		c, err := inspect(root, explicit...)
		if err != nil {
			entry := ""
			if len(explicit) > 0 {
				entry = explicit[0]
			}
			candidates, herdrErr := herdrCandidates(root, entry)
			result.Candidates = candidates
			if len(result.Candidates) == 0 {
				if herdrErr != nil && !errors.Is(err, errSourceTooLarge) {
					return nil, herdrErr
				}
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
	if scoped {
		if err := result.scopePayloads(root); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func plainDirectory(root, dir string) bool {
	return noSymlink(root, dir) == nil && isDirectory(dir)
}

// boundedCatalog refuses a catalog that is linked, special or too large to read.
func boundedCatalog(root, rel string) error {
	file := filepath.Join(root, filepath.FromSlash(rel))
	if err := noSymlink(root, file); err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	info, err := os.Lstat(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > maxCatalogBytes {
		return fmt.Errorf("%s: marketplace must be a regular file of at most 1 MiB", rel)
	}
	return nil
}

// scopePayloads gives each usable candidate the digest of what installing it copies: the
// catalogs, its declared folders and what their links need. The paths keep their place, so
// that digest is also the digest of the copy. It fails when no candidate fits the limits.
func (d *Discovery) scopePayloads(root string) error {
	var digests []string
	var refused error
	skippedLinks := map[string]bool{}
	for i := range d.Candidates {
		c := &d.Candidates[i]
		if c.Problem != "" || c.Path == "" {
			continue
		}
		keep := map[string]bool{}
		for catalog := range catalogOwner {
			keep[catalog] = true
		}
		// The root marketplace.json has no owning Agent.
		keep["marketplace.json"] = true
		keep[c.Path] = true
		for _, info := range c.TargetInfo {
			if info.Path != "" {
				keep[info.Path] = true
			}
		}
		digest, skipped, files, err := hashPayload(root, keep)
		if errors.Is(err, errSourceTooLarge) {
			refused = err
			c.block("", c.Name+": "+err.Error(), nil)
			continue
		}
		if err != nil {
			return err
		}
		c.digest, c.files, c.ignore = digest, files, outside(keep)
		digests = append(digests, c.Name+"\x00"+digest)
		maps.Copy(skippedLinks, skipped)
	}
	if len(digests) == 0 && refused != nil {
		return refused
	}
	d.Digest = hash([]byte(strings.Join(digests, "\x00")))
	d.warnSkipped(skippedLinks)
	return nil
}

// outside ignores every path that is neither in keep, under it, nor a folder leading to it.
func outside(keep map[string]bool) func(string) bool {
	return func(rel string) bool {
		for kept := range keep {
			if kept == "." || rel == kept || strings.HasPrefix(rel, kept+"/") || strings.HasPrefix(kept, rel+"/") {
				return false
			}
		}
		return true
	}
}

// hashPayload is hashTree over keep, first adding to keep whatever a safe link inside it
// needs, so a shared file is limited and copied too rather than left dangling.
func hashPayload(root string, keep map[string]bool) (string, map[string]bool, map[string]int64, error) {
	files := map[string]int64{}
	for added := true; added; {
		added = false
		ignore := outside(keep)
		need := func(path string) {
			rel, err := filepath.Rel(root, path)
			if rel = filepath.ToSlash(rel); err == nil && !keep[rel] && (rel == "." || ignore(rel) || isDirectory(path)) {
				keep[rel], added = true, true
			}
		}
		entries := 0
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			if rel != "." && (entry.Name() == ".git" || ignore(filepath.ToSlash(rel))) {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entries++; entries > maxSourceFiles {
				return errSourceTooLarge
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			files[rel] = 0 // Directories and links count toward the combined entry limit.
			if !utils.IsLinkMode(path, info.Mode()) {
				if info.Mode().IsRegular() {
					files[rel] = info.Size()
				}
				return nil
			}
			var links []string
			// An unsafe or broken link is left out, as hashTree does.
			if target, err := resolveSourcePath(root, path, func(link string) { links = append(links, link) }); err == nil {
				// A link back to an ancestor closes a cycle. The regular
				// link validator skips it, so never expand its subtree here.
				if back, err := filepath.Rel(target, path); err == nil && filepath.IsLocal(back) {
					return nil
				}
				for _, needed := range append(links, target) {
					need(needed)
				}
			}
			return nil
		})
		if err != nil {
			return "", nil, nil, err
		}
	}
	ignore := outside(keep)
	digest, skipped, err := hashTree(root, ignore)
	return digest, skipped, files, err
}

// digestFor is the digest a binding of the named plugin records.
func (d *Discovery) digestFor(name string) string {
	for _, c := range d.Candidates {
		if c.Name == name && c.digest != "" {
			return c.digest
		}
	}
	return d.Digest
}

// selectionWithinLimits applies the limits to the files several selected plugins add up to.
func (d *Discovery) selectionWithinLimits(names []string) error {
	files := map[string]int64{}
	for _, c := range d.Candidates {
		if slices.Contains(names, c.Name) {
			maps.Copy(files, c.files)
		}
	}
	var size int64
	for _, n := range files {
		size += n
	}
	if len(files) > maxSourceFiles || size > maxSourceBytes {
		return errSourceTooLarge
	}
	return nil
}

func (d *Discovery) warnSkipped(skipped map[string]bool) {
	if len(skipped) == 0 {
		return
	}
	links := slices.Sorted(maps.Keys(skipped))
	if len(links) > 3 {
		links = append(links[:3], "...")
	}
	d.Warnings = append(d.Warnings, fmt.Sprintf("Skipped %d broken or unsafe links; they are left out of the install: %s", len(skipped), strings.Join(links, ", ")))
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

// copyTree copies what hashTree digests; ignore is the same as there.
func copyTree(root, dest string, ignore func(string) bool) error {
	_, skipped, err := hashTree(root, ignore)
	if err != nil {
		return err
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
