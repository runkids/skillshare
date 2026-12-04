package opencode

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// CLIEnv points hooks and plugin commands at an OpenCode CLI on this machine only, for when
// the CLI is not on PATH, such as an AppImage or a background job's minimal PATH.
const CLIEnv = "SKILLSHARE_OPENCODE_CLI"

// channels are the OpenCode Desktop release channels by product name and app ID, stable
// first, because each channel installs into its own folder.
var channels = []struct{ product, appID string }{
	{"OpenCode", "ai.opencode.desktop"},
	{"OpenCode Beta", "ai.opencode.desktop.beta"},
	{"OpenCode Dev", "ai.opencode.desktop.dev"},
}

// cliFinder looks for the OpenCode CLI. Its fields are the machine, so tests can stand in.
type cliFinder struct {
	goos         string
	root         string // prefixes the absolute install paths, empty on a real machine
	home         string
	localAppData string
	getenv       func(string) string
	lookPath     func(string) (string, error)
}

// FindCLI returns the OpenCode CLI to run in place of the default opencode. Callers keep a
// CLI the user configured, such as an account's cli, and call this only for the default.
func FindCLI() string {
	home, _ := os.UserHomeDir()
	return cliFinder{goos: runtime.GOOS, home: home, localAppData: os.Getenv("LOCALAPPDATA"), getenv: os.Getenv, lookPath: exec.LookPath}.find()
}

// candidates are the CLI copies OpenCode Desktop bundles, which it does not put on PATH.
// The Electron app keeps opencode-cli in its resources folder (extraResources in OpenCode's
// packages/desktop/electron-builder.config.ts). The Tauri app it replaced kept the same
// sidecar beside its own binary. Both install per user on Windows.
func (f cliFinder) candidates() []string {
	var paths []string
	switch f.goos {
	case "darwin":
		dirs := []string{filepath.Join(f.root, "/Applications")}
		if f.home != "" {
			dirs = append(dirs, filepath.Join(f.home, "Applications"))
		}
		for _, dir := range dirs {
			for _, c := range channels {
				contents := filepath.Join(dir, c.product+".app", "Contents")
				paths = append(paths, filepath.Join(contents, "Resources", "opencode-cli"), filepath.Join(contents, "MacOS", "opencode-cli"))
			}
		}
	case "windows":
		if f.localAppData == "" {
			return nil
		}
		programs := filepath.Join(f.localAppData, "Programs")
		for _, c := range channels {
			paths = append(paths, filepath.Join(programs, c.appID, "resources", "opencode-cli.exe"))
		}
		// Earlier Electron builds installed every channel into one folder named after the
		// package, and the Tauri app into a folder named after the product.
		paths = append(paths, filepath.Join(programs, "@opencodedesktop", "resources", "opencode-cli.exe"))
		for _, c := range channels {
			paths = append(paths, filepath.Join(f.localAppData, c.product, "opencode-cli.exe"))
		}
	case "linux":
		// The deb and rpm packages install the Electron app under /opt and the Tauri
		// sidecar into /usr/bin. An AppImage has no fixed path.
		for _, c := range channels {
			paths = append(paths, filepath.Join(f.root, "/opt", c.product, "resources", "opencode-cli"))
		}
		paths = append(paths, filepath.Join(f.root, "/usr/bin/opencode-cli"))
	}
	return paths
}

// find returns the OpenCode CLI to run. It returns "opencode" when nothing is found, so
// the caller still fails as a missing command.
func (f cliFinder) find() string {
	if cli := strings.TrimSpace(f.getenv(CLIEnv)); cli != "" {
		return cli
	}
	if _, err := f.lookPath("opencode"); err == nil {
		return "opencode"
	}
	for _, path := range f.candidates() {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return "opencode"
}
