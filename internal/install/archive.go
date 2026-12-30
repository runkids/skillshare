package install

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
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
// or def. Values cap at 1 TiB, which lifts the limit without overflowing the
// sums that enforce it.
func archiveLimit(name string, def int64) int64 {
	if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil && n > 0 {
		return min(n, 1<<40)
	}
	return def
}

// ArchiveURLRecordable reports whether an archive URL can be written to
// metadata and config. A query can carry a signature or token, so such a URL
// installs an unmanaged copy that check and update skip, as Vercel's skills
// CLI does. Userinfo is refused when the source is parsed.
func ArchiveURLRecordable(raw string) bool {
	return strings.HasPrefix(raw, commandPrefix) || !strings.Contains(archiveURL(raw), "?")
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
	base := path.Base(u.Path)
	return base[:len(base)-len(archiveExtension(base))]
}

// archiveExtension returns the archive suffix path ends with, in its own case,
// or "".
func archiveExtension(p string) string {
	lower := strings.ToLower(p)
	for _, ext := range []string{".zip", ".tar.gz", ".tgz", ".tar"} {
		if strings.HasSuffix(lower, ext) {
			return p[len(p)-len(ext):]
		}
	}
	return ""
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
	if command, ok := SourceCommand(raw); ok {
		return commandPrefix + command
	}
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
		return "", fmt.Errorf("not an HTTPS archive source")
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
	file = filepath.Join(dir, "download")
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
	if err := copyDiscoveredSkill(discovery, skill, dest, dest); err != nil {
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

// extractArchive extracts a ZIP, tar or gzip-compressed tar, told apart by
// their first bytes, into root. Each entry goes through one set of checks.
func extractArchive(file, root string, expandedLimit int64, entryLimit int) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 262)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	x := &archiveExtractor{root: root, expandedLimit: expandedLimit, entryLimit: entryLimit}
	switch {
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		gz, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("invalid gzip: %w", err)
		}
		defer gz.Close()
		// Headers, padding and PAX records inflate too; bound the whole stream.
		budget := expandedLimit + int64(entryLimit+1)*4096 + 1<<20
		stream := &boundedReader{r: gz, left: budget}
		if err := x.tar(stream); err != nil {
			return err
		}
		// tar stops at its end marker; read on so gzip checks its checksum.
		if _, err := io.Copy(io.Discard, stream); err != nil {
			return fmt.Errorf("invalid gzip: %w", err)
		}
		return nil
	case len(head) == 262 && string(head[257:262]) == "ustar":
		return x.tar(f)
	}
	// Self-extracting ZIPs put a stub before the archive, so anything else is
	// read as a ZIP.
	info, err := f.Stat()
	if err != nil {
		return err
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return fmt.Errorf("not a ZIP, tar or gzip-compressed tar archive: %w", err)
	}
	for _, f := range z.File {
		if err := x.add(f.Name, f.Mode(), f.UncompressedSize64, f.Open); err != nil {
			return err
		}
	}
	return nil
}

func (x *archiveExtractor) tar(r io.Reader) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("invalid tar: %w", err)
		}
		mode := os.FileMode(h.Mode).Perm()
		switch h.Typeflag {
		case tar.TypeXGlobalHeader:
			continue // git archive's commit comment, not a file
		case tar.TypeDir:
			mode |= os.ModeDir
		case tar.TypeReg:
		default:
			mode |= os.ModeIrregular
		}
		open := func() (io.ReadCloser, error) { return io.NopCloser(tr), nil }
		if err := x.add(h.Name, mode, uint64(max(h.Size, 0)), open); err != nil {
			return err
		}
	}
}

type archiveExtractor struct {
	root          string
	expandedLimit int64
	entryLimit    int
	entries       int
	expanded      int64
}

// add checks one entry and writes it under root.
func (x *archiveExtractor) add(name string, mode os.FileMode, size uint64, open func() (io.ReadCloser, error)) error {
	if x.entries++; x.entries > x.entryLimit {
		return fmt.Errorf("archive exceeds %d entries", x.entryLimit)
	}
	// Validate literal names before cleaning: dots are harmless, dot-dot is not.
	literal := name
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
		return fmt.Errorf("unsafe archive path %q", name)
	}
	for _, part := range strings.Split(name, "/") {
		if strings.EqualFold(strings.TrimRight(part, ". "), ".git") {
			return fmt.Errorf("archive contains Git administrative path %q", name)
		}
		if part != "." {
			if err := checkSubdirSafety(part); err != nil {
				return err
			}
		}
	}
	name = path.Clean(name)
	if name == "." && !mode.IsDir() {
		return fmt.Errorf("archive root must be a directory")
	}
	if !mode.IsRegular() && !mode.IsDir() {
		return fmt.Errorf("archive contains special file %q", literal)
	}
	if size > uint64(x.expandedLimit-x.expanded) {
		return fmt.Errorf("archive exceeds expanded size limit")
	}
	dest := filepath.Join(x.root, filepath.FromSlash(name))
	if mode.IsDir() {
		return os.MkdirAll(dest, 0755)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	r, err := open()
	if err != nil {
		return err
	}
	w, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|mode.Perm()&0111)
	if err != nil {
		_ = r.Close()
		return err
	}
	n, copyErr := io.Copy(w, io.LimitReader(r, x.expandedLimit-x.expanded+1))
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
	x.expanded += n
	if x.expanded > x.expandedLimit {
		return fmt.Errorf("archive exceeds expanded size limit")
	}
	return nil
}

// boundedReader fails once more than left bytes have been read.
type boundedReader struct {
	r    io.Reader
	left int64
}

func (b *boundedReader) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if b.left -= int64(n); b.left < 0 {
		return n, fmt.Errorf("archive exceeds expanded size limit")
	}
	return n, err
}

// DiscoverPackage lists the skills of an archive or a command.
func DiscoverPackage(source *Source, runner *CommandRunner, progress ProgressCallback) (*DiscoveryResult, error) {
	if source.Type == SourceTypeCommand {
		return DiscoverCommand(source, runner, progress)
	}
	return DiscoverArchive(source, progress)
}

// DiscoverArchive prepares an owned tree, then uses local discovery's naming,
// ignore and nested-skill rules. Archive sources expose skills only.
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
			if source.Type == SourceTypeCommand {
				return nil, fmt.Errorf("the command no longer provides the skill %q", source.Subdir)
			}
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
		what := "archive"
		if source.Type == SourceTypeCommand {
			what = "command output"
		}
		return SkillInfo{}, fmt.Errorf("%s contains %d skills; select one with --skill", what, len(discovery.Skills))
	}
	return discovery.Skills[0], nil
}

func installPackage(source *Source, destPath string, opts InstallOptions) (*InstallResult, error) {
	if command, ok := SourceCommand(source.Raw); ok && opts.DryRun {
		return &InstallResult{SkillName: filepath.Base(destPath), SkillPath: destPath, Source: source.Raw, Action: "would run " + command}, nil
	}
	discovery, err := DiscoverPackage(source, opts.Commands, opts.OnProgress)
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
