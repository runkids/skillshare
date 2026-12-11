package install

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

// Archive limits match Vercel's skills CLI; the SKILLSHARE_ARCHIVE_*
// variables let a larger pack through.
const (
	archiveDownloadLimit = 10 << 20
	archiveExpandedLimit = 25 << 20
	archiveEntryLimit    = 1000
)

// archiveLimit returns a positive integer from the environment variable name,
// or def.
func archiveLimit(name string, def int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil && n > 0 {
		return n
	}
	return def
}

// ArchiveURLRecordable reports whether an archive URL can be written to
// metadata and config. A query can carry a signature or token, so such a URL
// installs an unmanaged copy that check and update skip, as Vercel's skills
// CLI does. Userinfo is refused when the source is parsed.
func ArchiveURLRecordable(raw string) bool {
	return !strings.Contains(archiveURL(raw), "?")
}

func parseArchiveSource(u *url.URL, source *Source) (*Source, error) {
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, fmt.Errorf("archive sources require HTTPS without userinfo")
	}
	if _, fragment, ok := strings.Cut(source.Raw, "#"); ok {
		values, err := url.ParseQuery(fragment)
		if err != nil || len(values) != 1 || len(values["skill"]) != 1 {
			return nil, fmt.Errorf("archive selector must be #skill=<relative-path>")
		}
		source.Subdir = values.Get("skill")
		if err := archiveRelativePath(source.Subdir); err != nil && source.Subdir != "." {
			return nil, err
		}
	}
	source.Type = SourceTypeArchive
	name := archiveSourceName(u, source.Subdir)
	if err := validateSourceName(name); err != nil {
		return nil, err
	}
	source.Name = ArchiveSkillName(name)
	return source, nil
}

func archiveSourceName(u *url.URL, member string) string {
	if member != "" && member != "." {
		return path.Base(member)
	}
	return strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
}

// ArchiveSkillName makes a default name valid in generated config declarations.
func ArchiveSkillName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)
	name = strings.TrimLeft(name, "-_")
	if len(name) > 64 {
		name = name[:64]
	}
	if name == "" {
		return "archive-skill"
	}
	if validate.SkillName(name) != nil {
		return "skill-" + name
	}
	return name
}

func archiveRelativePath(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
		return fmt.Errorf("unsafe archive path %q", name)
	}
	return checkSubdirSafety(name)
}

func archiveURL(raw string) string {
	base, _, _ := strings.Cut(raw, "#")
	return base
}

func archiveSkillSource(source *Source, member string) string {
	base := archiveURL(source.Raw)
	if member == "" {
		member = "."
	}
	return base + "#skill=" + url.QueryEscape(member)
}

// downloadArchive owns its temporary directory; callers remove it after all
// readers are closed. It never changes installed state or extracts content.
func downloadArchive(raw string, progress ProgressCallback) (file string, err error) {
	source, err := ParseSource(raw)
	if err != nil {
		return "", err
	}
	if source.Type != SourceTypeArchive {
		return "", fmt.Errorf("not an HTTPS ZIP source")
	}
	dir, err := os.MkdirTemp("", "skillshare-archive-*")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dir)
		}
	}()
	file = filepath.Join(dir, "download.zip")
	f, err := os.Create(file)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return fmt.Errorf("archive redirect requires HTTPS")
		}
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		return nil
	}}
	if progress != nil {
		progress("Downloading archive...")
	}
	err = utils.DownloadToFile(client, archiveURL(raw), f, archiveLimit("SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES", archiveDownloadLimit), nil)
	closeErr := f.Close()
	if err != nil {
		// net/http errors include the request URL, whose query may be private.
		message := err.Error()
		if requestErr, ok := err.(*url.Error); ok {
			_, redact := RedactRepoURL(requestErr.URL)
			message = redact.Replace(message)
		}
		_, redact := RedactRepoURL(archiveURL(raw))
		return "", fmt.Errorf("archive download failed: %s", redact.Replace(message))
	}
	if closeErr != nil {
		return "", closeErr
	}
	return file, nil
}

// ArchiveContentHashes downloads raw once and returns, for each entry
// installed from it, the ContentHash its member would be installed with now.
// errs[i] says why the member of entries[i] could not be read.
func ArchiveContentHashes(raw string, entries []*MetadataEntry) (hashes []string, errs []error) {
	hashes, errs = make([]string, len(entries)), make([]error, len(entries))
	file, err := downloadArchive(raw, nil)
	var root string
	if err == nil {
		defer os.RemoveAll(filepath.Dir(file))
		root, err = extractDownloadedArchive(file)
	}
	for i, entry := range entries {
		if err != nil {
			errs[i] = err
		} else {
			hashes[i], errs[i] = memberContentHash(entry.Source, root)
		}
	}
	return hashes, errs
}

// memberContentHash hashes the files an update from raw, a URL with its
// #skill= member, would install from the extracted tree at root. Install,
// check and update all use it, so a whole-archive install, which reads the
// archive's root .skillignore, agrees with an update scoped to the member.
func memberContentHash(raw, root string) (string, error) {
	source, err := ParseSource(raw)
	if err != nil {
		return "", err
	}
	discovery, err := discoverExtractedArchive(source, root)
	if err != nil {
		return "", err
	}
	skill, err := selectArchiveSkill(discovery, source)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "skillshare-archive-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	dest := filepath.Join(dir, "skill")
	if err := copyDiscoveredSkill(discovery, skill, dest); err != nil {
		return "", err
	}
	return contentHash(dest)
}

// contentHash digests the paths, contents and executable bits of the files in
// dir, which extraction and install keep, so the same files give the same
// value however the archive was packed.
func contentHash(dir string) (string, error) {
	hashes, err := ComputeFileHashes(dir)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(hashes)) {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%s\x00%o\x00", name, hashes[name], info.Mode().Perm()&0111)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func extractArchive(file, root string, expandedLimit int64, entryLimit int) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return fmt.Errorf("invalid ZIP: %w", err)
	}
	if len(z.File) > entryLimit {
		return fmt.Errorf("ZIP exceeds %d entries", entryLimit)
	}
	var expanded int64
	for _, f := range z.File {
		// Validate literal names before cleaning: dots are harmless, dot-dot is not.
		name := f.Name
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
			return fmt.Errorf("unsafe archive path %q", name)
		}
		for _, part := range strings.Split(name, "/") {
			if strings.EqualFold(strings.TrimRight(part, ". "), ".git") {
				return fmt.Errorf("ZIP contains Git administrative path %q", name)
			}
			if part != "." {
				if err := checkSubdirSafety(part); err != nil {
					return err
				}
			}
		}
		name = path.Clean(name)
		mode := f.Mode()
		if name == "." && !mode.IsDir() {
			return fmt.Errorf("ZIP root must be a directory")
		}
		if !mode.IsRegular() && !mode.IsDir() {
			return fmt.Errorf("ZIP contains special file %q", f.Name)
		}
		if f.UncompressedSize64 > uint64(expandedLimit-expanded) {
			return fmt.Errorf("ZIP exceeds expanded size limit")
		}
		dest := filepath.Join(root, filepath.FromSlash(name))
		if mode.IsDir() {
			if err := os.MkdirAll(dest, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|mode.Perm()&0111)
		if err != nil {
			_ = r.Close()
			return err
		}
		n, copyErr := io.Copy(w, io.LimitReader(r, expandedLimit-expanded+1))
		readErr, writeErr := r.Close(), w.Close()
		if copyErr != nil {
			return copyErr
		}
		if readErr != nil {
			return readErr
		}
		if writeErr != nil {
			return writeErr
		}
		expanded += n
		if expanded > expandedLimit {
			return fmt.Errorf("ZIP exceeds expanded size limit")
		}
	}
	return nil
}

// DiscoverArchive prepares an owned tree, then uses local discovery's naming,
// ignore and nested-skill rules. ZIP sources expose skills only.
func DiscoverArchive(source *Source, progress ProgressCallback) (*DiscoveryResult, error) {
	file, err := downloadArchive(source.Raw, progress)
	if err != nil {
		return nil, err
	}
	root, err := extractDownloadedArchive(file)
	var discovery *DiscoveryResult
	if err == nil {
		discovery, err = discoverExtractedArchive(source, root)
	}
	if err != nil {
		_ = os.RemoveAll(filepath.Dir(file))
	}
	return discovery, err
}

// extractDownloadedArchive extracts file beside itself and returns the tree.
func extractDownloadedArchive(file string) (string, error) {
	root := filepath.Join(filepath.Dir(file), "repo")
	expanded, entries := archiveLimit("SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES", archiveExpandedLimit), archiveLimit("SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES", archiveEntryLimit)
	return root, extractArchive(file, root, expanded, int(entries))
}

func discoverExtractedArchive(source *Source, root string) (*DiscoveryResult, error) {
	local := &Source{Type: SourceTypeLocalPath, Path: root, Name: source.Name}
	if source.Subdir != "" {
		local.Path = filepath.Join(root, filepath.FromSlash(source.Subdir))
		if _, err := os.Stat(filepath.Join(local.Path, "SKILL.md")); err != nil {
			return nil, fmt.Errorf("archive member %q has no SKILL.md", source.Subdir)
		}
	}
	discovery, err := DiscoverLocal(local)
	if err != nil {
		return nil, err
	}
	discovery.RepoPath, discovery.Source, discovery.Agents = filepath.Dir(root), source, nil
	return discovery, nil
}

// selectArchiveSkill picks the skill a recorded or typed archive source names.
func selectArchiveSkill(discovery *DiscoveryResult, source *Source) (SkillInfo, error) {
	if source.Subdir != "" {
		if skill, ok := matchDiscoveredSkillBySubdir(discovery, "."); ok {
			return skill, nil
		}
	}
	if len(discovery.Skills) != 1 {
		return SkillInfo{}, fmt.Errorf("archive contains %d skills; select one with --skill", len(discovery.Skills))
	}
	return discovery.Skills[0], nil
}

func installArchive(source *Source, destPath string, opts InstallOptions) (*InstallResult, error) {
	discovery, err := DiscoverArchive(source, opts.OnProgress)
	if err != nil {
		return nil, err
	}
	defer CleanupDiscovery(discovery)
	skill, err := selectArchiveSkill(discovery, source)
	if err != nil {
		return nil, err
	}
	return InstallFromDiscovery(discovery, skill, destPath, opts)
}

// archiveUnchanged lets an update whose files match what was installed leave
// the install untouched, however the archive was packed.
func archiveUnchanged(opts InstallOptions, dest, raw string, discovery *DiscoveryResult) bool {
	if !opts.Update || opts.Reinstall {
		return false
	}
	rel, err := filepath.Rel(opts.SourceDir, dest)
	if err != nil {
		return false
	}
	entry := LoadMetadataOrNew(opts.SourceDir).GetByPath(filepath.ToSlash(rel))
	if entry == nil || entry.Source != raw || entry.ContentHash == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(dest, "SKILL.md")); err != nil {
		return false
	}
	hash, err := memberContentHash(raw, discoverySourceRoot(discovery))
	return err == nil && hash == entry.ContentHash
}
