package opencode

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func notOnPath(string) (string, error) { return "", exec.ErrNotFound }

func noEnv(string) string { return "" }

func writeCLI(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
}

// desktopFinder stands in for a machine where opencode is not on PATH.
func desktopFinder(t *testing.T, goos string) (cliFinder, string, string, string) {
	root, home, local := t.TempDir(), t.TempDir(), t.TempDir()
	return cliFinder{goos: goos, root: root, home: home, localAppData: local, getenv: noEnv, lookPath: notOnPath}, root, home, local
}

// SKILLSHARE_OPENCODE_CLI is set on one machine only, so it wins over everything found.
func TestCLIFinderPrefersEnvironment(t *testing.T) {
	f := cliFinder{goos: "linux", getenv: func(string) string { return "/opt/opencode-cli" }, lookPath: func(string) (string, error) { return "/usr/bin/opencode", nil }}
	if bin := f.find(); bin != "/opt/opencode-cli" {
		t.Fatalf("bin = %q", bin)
	}
}

// An opencode on PATH runs by name, as before, even with OpenCode Desktop installed.
func TestCLIFinderUsesPath(t *testing.T) {
	f, _, _, local := desktopFinder(t, "windows")
	writeCLI(t, filepath.Join(local, "Programs", "ai.opencode.desktop", "resources", "opencode-cli.exe"))
	f.lookPath = func(string) (string, error) { return `C:\bin\opencode.exe`, nil }
	if bin := f.find(); bin != "opencode" {
		t.Fatalf("bin = %q", bin)
	}
}

// With only OpenCode Desktop installed, the CLI it bundles answers for every channel and for
// the layouts earlier releases installed, so an older or newer app on the machine is found.
func TestCLIFinderFindsDesktopLayouts(t *testing.T) {
	for _, tc := range []struct {
		name, goos string
		path       func(root, home, local string) string
	}{
		{"windows stable", "windows", func(_, _, l string) string {
			return filepath.Join(l, "Programs", "ai.opencode.desktop", "resources", "opencode-cli.exe")
		}},
		{"windows beta", "windows", func(_, _, l string) string {
			return filepath.Join(l, "Programs", "ai.opencode.desktop.beta", "resources", "opencode-cli.exe")
		}},
		{"windows shared electron folder", "windows", func(_, _, l string) string {
			return filepath.Join(l, "Programs", "@opencodedesktop", "resources", "opencode-cli.exe")
		}},
		{"windows tauri", "windows", func(_, _, l string) string { return filepath.Join(l, "OpenCode", "opencode-cli.exe") }},
		{"mac user applications", "darwin", func(_, h, _ string) string {
			return filepath.Join(h, "Applications", "OpenCode.app", "Contents", "Resources", "opencode-cli")
		}},
		{"mac dev", "darwin", func(r, _, _ string) string {
			return filepath.Join(r, "Applications", "OpenCode Dev.app", "Contents", "Resources", "opencode-cli")
		}},
		{"mac tauri", "darwin", func(r, _, _ string) string {
			return filepath.Join(r, "Applications", "OpenCode.app", "Contents", "MacOS", "opencode-cli")
		}},
		{"linux package", "linux", func(r, _, _ string) string { return filepath.Join(r, "opt", "OpenCode", "resources", "opencode-cli") }},
		{"linux tauri package", "linux", func(r, _, _ string) string { return filepath.Join(r, "usr", "bin", "opencode-cli") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, root, home, local := desktopFinder(t, tc.goos)
			want := tc.path(root, home, local)
			writeCLI(t, want)
			if bin := f.find(); bin != want {
				t.Fatalf("bin = %q, want %q", bin, want)
			}
		})
	}
}

// With several channels installed, the stable app answers, so the choice does not depend on
// which one was updated last.
func TestCLIFinderPrefersStableChannel(t *testing.T) {
	f, _, _, local := desktopFinder(t, "windows")
	stable := filepath.Join(local, "Programs", "ai.opencode.desktop", "resources", "opencode-cli.exe")
	writeCLI(t, filepath.Join(local, "Programs", "ai.opencode.desktop.beta", "resources", "opencode-cli.exe"))
	writeCLI(t, stable)
	if bin := f.find(); bin != stable {
		t.Fatalf("bin = %q, want %q", bin, stable)
	}
}

// Nothing found keeps the bare name, so detection fails as a missing command as before.
func TestCLIFinderFallsBackToName(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		f, _, _, _ := desktopFinder(t, goos)
		if bin := f.find(); bin != "opencode" {
			t.Fatalf("%s: bin = %q", goos, bin)
		}
	}
}
