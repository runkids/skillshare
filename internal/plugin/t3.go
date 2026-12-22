package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	Guidance      string    `json:"guidance"`
}

const t3Guidance = "Tracking a frontend does not build it. Follow the source setup instructions to build it, then select the build in T3 with View → Use Custom Frontend… → Trust and Use."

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
	identity := t3SourceIdentity(b.Source)
	setup := identity
	const github = "https://github.com/"
	if path, ok := strings.CutPrefix(identity, github); ok && b.Commit != "" {
		parts := strings.SplitN(path, "/", 3)
		if len(parts) >= 2 {
			setup = github + parts[0] + "/" + parts[1] + "/tree/" + b.Commit + "#readme"
		}
	}
	f := &T3Frontend{Desktop: d, Compatibility: "unknown", Evidence: "No verified desktop requirement for this source and platform.", Setup: setup, Guidance: t3Guidance}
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
