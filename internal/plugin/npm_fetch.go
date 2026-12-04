package plugin

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Oh My Pi installs an npm package the way it installs any reviewed source: Skillshare downloads
// the package's tarball from the public npm registry, verifies it against the integrity the
// registry publishes, and unpacks it as the snapshot it previews and installs. Pi, by contrast,
// downloads npm packages itself (see pi_npm.go).

// Limits for one package tarball, well above what an Agent plugin ships.
const (
	npmTarballMax = 64 << 20
	npmUnpackMax  = 256 << 20
	npmEntriesMax = 20000
)

// npmRelease is the version of a package the registry resolved, and where its tarball is.
type npmRelease struct {
	Version   string
	Tarball   string
	Integrity string
}

// ompNpmSource reports whether an npm source names a package by name alone (npm's latest) or by
// an exact version. A range or tag would move under a reviewed snapshot, so OMP takes neither;
// nor build metadata, which npm drops when it publishes.
func ompNpmSource(source string) bool {
	if !validNpmSource(source) {
		return false
	}
	_, version := npmSpec(source)
	return version == "" || exactNpmVersion.MatchString(version) && !strings.Contains(version, "+")
}

// ompNpmSpecError is why an npm source cannot be installed for OMP, nil when it can.
func ompNpmSpecError(source string) error {
	if ompNpmSource(source) {
		return nil
	}
	return agentError{key: "plugins.error.ompNpmSpec", message: "Oh My Pi installs an npm package by its name, for the latest version, or by an exact version such as npm:<package>@1.2.3; a range or tag can change after you review it."}
}

// npmDiscoverError explains that an npm package is listed when it is added, not discovered on
// its own: Pi downloads it itself, and OMP's copy is listed in the add preview.
func npmDiscoverError(source string) error {
	return fmt.Errorf("npm packages are listed when you add them. Add one with: skillshare plugin add %s --target pi (or --target omp for Oh My Pi)", source)
}

// npmResolve asks the registry which version spec names, the latest when spec is empty.
func npmResolve(ctx context.Context, name, spec string) (npmRelease, error) {
	if spec == "" {
		spec = "latest"
	}
	spec = strings.TrimPrefix(spec, "v")
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// A scoped name keeps its slash encoded, as the registry addresses package documents.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, npmRegistry+"/"+strings.Replace(name, "/", "%2f", 1)+"/"+url.PathEscape(spec), nil)
	if err != nil {
		return npmRelease{}, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return npmRelease{}, fmt.Errorf("ask the npm registry for %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		// A version npm does not have answers 404 too: name it, not the whole package.
		missing := name
		if spec != "latest" {
			missing += "@" + spec
		}
		return npmRelease{}, agentError{key: "plugins.error.npmNotFound", args: map[string]string{"package": missing}, message: fmt.Sprintf("npm package %s@%s was not found on %s", name, spec, npmRegistry)}
	}
	if resp.StatusCode != http.StatusOK {
		return npmRelease{}, fmt.Errorf("ask the npm registry for %s: %s", name, resp.Status)
	}
	var doc struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Dist    struct {
			Tarball   string `json:"tarball"`
			Integrity string `json:"integrity"`
		} `json:"dist"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&doc); err != nil {
		return npmRelease{}, fmt.Errorf("read the npm registry's answer for %s: %w", name, err)
	}
	if doc.Name != name || !exactNpmVersion.MatchString(doc.Version) || spec != "latest" && doc.Version != spec {
		return npmRelease{}, fmt.Errorf("the npm registry answered for another package than %s@%s", name, spec)
	}
	return npmRelease{Version: doc.Version, Tarball: doc.Dist.Tarball, Integrity: doc.Dist.Integrity}, nil
}

// npmTarballURL accepts a tarball only from the registry that resolved it.
func npmTarballURL(tarball string) (string, error) {
	got, err := url.Parse(tarball)
	if err != nil {
		return "", fmt.Errorf("the npm registry named an invalid tarball")
	}
	registry, err := url.Parse(npmRegistry)
	if err != nil || got.Scheme != registry.Scheme || got.Host != registry.Host {
		return "", fmt.Errorf("the npm registry named a tarball on another host")
	}
	return got.String(), nil
}

// acquireNpm downloads an npm package and unpacks it into an ephemeral folder, like acquireRef
// does a Git source. pin is the exact version a reviewed binding recorded; without it the source's
// own version, or npm's latest, is fetched.
func acquireNpm(ctx context.Context, source, pin string) (string, string, func(), error) {
	cleanup := func() {}
	if err := ompNpmSpecError(source); err != nil {
		return "", "", cleanup, err
	}
	name, spec := npmSpec(source)
	if pin != "" {
		if !exactNpmVersion.MatchString(pin) {
			return "", "", cleanup, fmt.Errorf("invalid npm version %q", pin)
		}
		spec = pin
	}
	release, err := npmResolve(ctx, name, spec)
	if err != nil {
		return "", "", cleanup, err
	}
	tarball, err := npmTarballURL(release.Tarball)
	if err != nil {
		return "", "", cleanup, err
	}
	sum, ok := strings.CutPrefix(release.Integrity, "sha512-")
	want, decodeErr := base64.StdEncoding.DecodeString(sum)
	if !ok || decodeErr != nil || len(want) != sha512.Size {
		return "", "", cleanup, fmt.Errorf("the npm registry published no sha512 integrity for %s@%s", name, release.Version)
	}
	dir, err := os.MkdirTemp("", "skillshare-npm-")
	if err != nil {
		return "", "", cleanup, err
	}
	cleanup = func() { _ = os.RemoveAll(dir) }
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		cleanup()
		return "", "", func() {}, err
	}
	archive := filepath.Join(real, "package.tgz")
	if err := npmDownload(ctx, tarball, archive, want); err != nil {
		cleanup()
		return "", "", func() {}, fmt.Errorf("download %s@%s: %w", name, release.Version, err)
	}
	root := filepath.Join(real, "package")
	if err := unpackNpmTarball(archive, root); err != nil {
		cleanup()
		return "", "", func() {}, fmt.Errorf("unpack %s@%s: %w", name, release.Version, err)
	}
	if err := os.Remove(archive); err != nil {
		cleanup()
		return "", "", func() {}, err
	}
	return root, strings.TrimSpace(source), cleanup, nil
}

// npmDownload saves the tarball at dest and verifies its sha512 against want.
func npmDownload(ctx context.Context, tarball, dest string, want []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tarball, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tarball download: %s", resp.Status)
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	h := sha512.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, npmTarballMax+1))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if n > npmTarballMax {
		return fmt.Errorf("tarball is larger than %d MiB", npmTarballMax>>20)
	}
	if string(h.Sum(nil)) != string(want) {
		return agentError{key: "plugins.error.npmIntegrity", message: "tarball does not match the integrity the npm registry published"}
	}
	return nil
}

// unpackNpmTarball unpacks a package tarball into dest the way npm does: the first path
// component (package/) is dropped. Only folders and regular files are written; links and other
// entries are skipped, and a path that would leave dest fails the whole unpack.
func unpackNpmTarball(archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	var total int64
	for entries := 0; ; entries++ {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if entries >= npmEntriesMax {
			return fmt.Errorf("package has more than %d entries", npmEntriesMax)
		}
		// Skipped entries count too: reading past them inflates their data all the same.
		if total += hdr.Size; hdr.Size < 0 || total > npmUnpackMax {
			return fmt.Errorf("package unpacks to more than %d MiB", npmUnpackMax>>20)
		}
		_, rel, _ := strings.Cut(strings.TrimPrefix(hdr.Name, "./"), "/")
		if rel == "" || hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeDir {
			continue
		}
		rel = strings.TrimSuffix(rel, "/")
		if strings.ContainsAny(rel, "\\\x00") || !filepath.IsLocal(filepath.FromSlash(rel)) {
			return fmt.Errorf("package contains an unsafe path %q", hdr.Name)
		}
		path := filepath.Join(dest, filepath.FromSlash(rel))
		if hdr.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		mode := os.FileMode(0644)
		if hdr.Mode&0111 != 0 {
			mode = 0755
		}
		out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, io.LimitReader(tr, hdr.Size))
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// npmPackageName is the package an npm add records: the name asked for, or the npm name.
func npmPackageName(r Request) string {
	if r.Name != "" {
		return r.Name
	}
	return logicalName(r.Source)
}

// ompNpmNoPlugin blocks c: the npm package declares nothing OMP can load.
func ompNpmNoPlugin(c Change) Change {
	c.Action, c.MessageKey = "blocked", "plugins.error.ompNpmNoPlugin"
	c.Message = "This npm package has no extensions Oh My Pi can load: its package.json declares neither omp.extensions nor pi.extensions."
	return c
}

// packagePluginName is the plugin name discovery gives a package.json candidate: its npm name
// without the scope's @, the slash made a dash.
func packagePluginName(name string) string {
	return strings.ReplaceAll(strings.TrimPrefix(name, "@"), "/", "-")
}

// npmPackageVersion is the version an unpacked npm package's package.json names, which npm
// requires to match the release it was published as.
func npmPackageVersion(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return ""
	}
	var m struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(data, &m) != nil || !exactNpmVersion.MatchString(m.Version) {
		return ""
	}
	return m.Version
}
