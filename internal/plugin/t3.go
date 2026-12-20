package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Desktop settings are a saved choice, not evidence of what is running.
// Never include a server URL (which may carry credentials) or key in output.
type T3Desktop struct {
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Version   string `json:"version,omitempty"`
	Saved     string `json:"saved"`
	Directory string `json:"directory,omitempty"`
}

type T3Frontend struct {
	Desktop       T3Desktop `json:"desktop"`
	Compatibility string    `json:"compatibility"`
	Evidence      string    `json:"evidence"`
	Setup         string    `json:"setup"`
	Snapshot      string    `json:"snapshot,omitempty"`
	Build         string    `json:"build,omitempty"`
	Guidance      string    `json:"guidance"`
}

const t3Guidance = "Updating managed source does not rebuild a separately selected frontend. Follow the source setup instructions to build it, then select the build in T3 with View → Use Custom Frontend… → Trust and Use. A selected managed build may reload when replaced."

func (s *Service) t3Desktop(ctx context.Context) T3Desktop {
	if s.readT3 != nil {
		return s.readT3(ctx)
	}
	d := T3Desktop{OS: runtime.GOOS, Arch: runtime.GOARCH, Saved: "unknown"}
	home, err := os.UserHomeDir()
	if err != nil {
		return d
	}
	base := strings.TrimSpace(os.Getenv("T3CODE_HOME"))
	if base == "" {
		base = filepath.Join(home, ".t3")
	}
	if filepath.IsAbs(base) {
		d.readSettings(filepath.Join(base, "userdata", "desktop-settings.json"))
	}
	if d.OS == "darwin" {
		d.Version = t3Version(ctx, []string{"/Applications", filepath.Join(home, "Applications")}, func(ctx context.Context, path string) (string, error) {
			data, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", path).Output()
			return strings.TrimSpace(string(data)), err
		})
	}
	return d
}

func t3Version(ctx context.Context, roots []string, read func(context.Context, string) (string, error)) string {
	var plist string
	for _, root := range roots {
		for _, name := range []string{"T3 Code (Beta).app", "T3 Code.app", "T3 Code (Nightly).app"} {
			path := filepath.Join(root, name)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				continue
			} else if err != nil || plist != "" {
				return ""
			}
			plist = filepath.Join(path, "Contents", "Info.plist")
		}
	}
	if plist == "" || !isRegularFile(plist) {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	v, err := read(ctx, plist)
	if err != nil || !namePattern.MatchString(v) {
		return ""
	}
	return v
}

func (d *T3Desktop) readSettings(path string) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return
	}
	raw, err := os.ReadFile(path)
	var settings *struct {
		CustomFrontend *struct{ Directory, Server, PublicKey string }
	}
	if err != nil || json.Unmarshal(raw, &settings) != nil || settings == nil {
		return
	}
	f := settings.CustomFrontend
	switch {
	case f == nil:
		d.Saved = "bundled"
	case f.Server != "" && f.PublicKey != "" && f.Directory == "":
		d.Saved = "server"
	case filepath.IsAbs(f.Directory) && f.Server == "":
		d.Directory = f.Directory
		d.Saved = "directory"
		if file, err := os.Stat(filepath.Join(f.Directory, "index.html")); os.IsNotExist(err) || err == nil && !file.Mode().IsRegular() {
			d.Saved = "missing"
		} else if err != nil {
			d.Saved = "unknown"
		}
	}
}

// Roam v0.11.0 updates/macos.py compares the full version. A moved tag,
// fork or local checkout must never inherit that release's evidence.
const roamCommit = "4a27d45be63227a2018a170060236c62eb99969a"
const roamSource = "https://github.com/harpreetchima/roam-chat-context"

// A GitHub tree link with just a ref selects the repository root. Keep
// longer paths distinct: a subdirectory cannot claim the root's evidence.
func t3SourceIdentity(source string) string {
	if link, kind := githubPluginLink(source); kind == "tree" {
		parts := strings.Split(strings.TrimPrefix(link.Path, "/"), "/")
		if len(parts) == 4 {
			source = "https://github.com/" + parts[0] + "/" + parts[1]
		}
	}
	return strings.TrimSuffix(strings.TrimRight(source, "/"), ".git")
}

func (s *Service) t3Frontend(b Binding, d T3Desktop) *T3Frontend {
	return s.t3FrontendWithOwnership(b, d, b.ID != "" && namePattern.MatchString(b.Plugin) && b.Digest != "" && s.ownedSnapshot(b, "t3"))
}

func (s *Service) t3FrontendWithOwnership(b Binding, d T3Desktop, owned bool) *T3Frontend {
	identity := t3SourceIdentity(b.Source)
	setup := identity
	if strings.HasPrefix(setup, "https://github.com/") && b.Commit != "" && strings.Count(setup, "/") == 4 {
		setup += "/tree/" + b.Commit + "#readme"
	}
	f := &T3Frontend{Desktop: d, Compatibility: "unknown", Evidence: "No verified desktop requirement for this source and platform.", Setup: setup, Guidance: t3Guidance}
	if b.ID != "" && namePattern.MatchString(b.Plugin) {
		f.Snapshot = filepath.Join(s.snapshotPath(b, "t3"), "content")
		if owned {
			for _, dir := range []string{f.Snapshot, filepath.Join(f.Snapshot, "dist")} {
				index := filepath.Join(dir, "index.html")
				if noSymlink(f.Snapshot, index) == nil && isRegularFile(index) {
					f.Build = dir
					break
				}
			}
		}
	}
	if identity == roamSource && b.Commit == roamCommit && d.OS == "darwin" && d.Arch == "arm64" {
		f.Evidence = "Roam Chat Context v0.11.0 requires T3 0.1.16 on macOS arm64. The installer still checks the app and helper."
		switch d.Version {
		case "":
		case "0.1.16":
			f.Compatibility = "version-matched"
		default:
			f.Compatibility = "incompatible"
		}
	}
	return f
}

func (s *Service) DiscoverT3(ctx context.Context, source, ref string) (*Discovery, error) {
	if s.ProjectRoot != "" {
		return nil, fmt.Errorf("T3 frontends require global mode")
	}
	d, err := discoverSource(ctx, source, ref, "", true)
	if err != nil {
		return nil, err
	}
	d.Frontend = s.t3Frontend(Binding{Source: d.Source, Commit: d.Commit}, s.t3Desktop(ctx))
	return d, nil
}

// T3 watches the selected directory. A build elsewhere in the new tree
// cannot replace the index that the saved selection actually loads.
func (d T3Desktop) checkReplacement(snapshot string, indexes map[string]bool) error {
	if d.Saved != "directory" {
		return nil
	}
	content := filepath.Join(snapshot, "content")
	rel, err := filepath.Rel(content, d.Directory)
	if err != nil || !filepath.IsLocal(rel) {
		// macOS may spell the same state directory under /var and /private/var.
		content, err = filepath.EvalSymlinks(content)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		selected, err := filepath.EvalSymlinks(d.Directory)
		if err != nil {
			return err
		}
		rel, err = filepath.Rel(content, selected)
		if err != nil || !filepath.IsLocal(rel) {
			return nil
		}
	}
	index := filepath.Join(rel, "index.html")
	if !indexes[index] {
		return fmt.Errorf("this change would remove %s from the selected T3 frontend. Choose View → Restore Bundled Frontend in T3 before continuing", index)
	}
	return nil
}

// Both receipts must be regular files under the managed directory, even when
// an interrupted removal has already removed the content.
func (s *Service) validateT3Receipts(path string) error {
	if err := noSymlink(s.StateDir, path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("invalid T3 snapshot at %s", path)
	}
	for _, name := range []string{".skillshare-owner", ".skillshare-digest"} {
		p := filepath.Join(path, name)
		if err := noSymlink(path, p); err != nil {
			return err
		}
		if !isRegularFile(p) {
			return fmt.Errorf("invalid T3 snapshot at %s", p)
		}
	}
	return nil
}

// The snapshot is the entire installation. Both ownership records are
// published with the staged copy, before any previous version is discarded.
func (s *Service) validateT3Layout(path string) error {
	if err := s.validateT3Receipts(path); err != nil {
		return err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(entries) != 3 {
		return fmt.Errorf("unexpected files in T3 snapshot at %s", path)
	}
	content := filepath.Join(path, "content")
	if err := noSymlink(path, content); err != nil {
		return err
	}
	if !isDirectory(content) {
		return fmt.Errorf("invalid T3 snapshot at %s", content)
	}
	return nil
}

// An edited build only prevents replacing or removing that frontend.
// Inventory reads the ownership records without hashing every source.
func (s *Service) t3SnapshotDigest(path string) (string, error) {
	if err := s.validateT3Layout(path); err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	recorded, err := os.ReadFile(filepath.Join(path, ".skillshare-digest"))
	if err != nil {
		return "", err
	}
	digest, skipped, err := hashTree(filepath.Join(path, "content"), nil)
	if err != nil {
		return "", err
	}
	if string(recorded) != digest || len(skipped) > 0 {
		return "", fmt.Errorf("edited or unsafe T3 snapshot at %s", path)
	}
	return digest, nil
}

func (s *Service) validateT3Snapshot(path string) error {
	_, err := s.t3SnapshotDigest(path)
	return err
}

// Match snapshotPath's installation names only. An interrupted replacement
// can leave a .previous sibling that must stay available for recovery.
var t3SnapshotName = regexp.MustCompile(`^skillshare-[0-9a-f]{16}$`)

func (s *Service) t3Inventory() ([]Installed, string, error) {
	root := filepath.Join(s.managedRoot(), "t3")
	result := []Installed{}
	if err := noSymlink(s.StateDir, root); err != nil {
		return nil, "", err
	}
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return nil, "", err
	}
	var fingerprint strings.Builder
	for _, e := range entries {
		if !t3SnapshotName.MatchString(e.Name()) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if err := s.validateT3Receipts(dir); err != nil {
			return nil, "", err
		}
		owner, err := os.ReadFile(filepath.Join(dir, ".skillshare-owner"))
		if err != nil {
			return nil, "", err
		}
		digest, err := os.ReadFile(filepath.Join(dir, ".skillshare-digest"))
		if err != nil {
			return nil, "", err
		}
		source, name, ok := strings.Cut(string(owner), "\n")
		if !ok || !namePattern.MatchString(name) || s.snapshotPath(Binding{Source: source, Plugin: name}, "t3") != dir {
			return nil, "", fmt.Errorf("invalid T3 ownership at %s", dir)
		}
		fingerprint.Write(owner)
		fingerprint.Write(digest)
		result = append(result, Installed{ID: name, Name: name, Installed: true, Scope: "user"})
	}
	return result, hash([]byte(fingerprint.String())), nil
}
