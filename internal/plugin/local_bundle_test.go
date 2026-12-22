package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLocalInventoryUsesTargetVersion(t *testing.T) {
	for _, target := range []string{"cursor", "antigravity"} {
		t.Run(target, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			s := &Service{}
			root, _, err := s.localRoot(target)
			if err != nil {
				t.Fatal(err)
			}
			manifest := "plugin.json"
			if target == "cursor" {
				manifest = ".cursor-plugin/plugin.json"
			}
			writePluginFile(t, root, "demo/"+manifest, `{"name":"demo","version":"1.0.0"}`)
			writePluginFile(t, root, "demo/package.json", `{"name":"demo","version":"2.0.0","pi":{"extensions":["./index.ts"]}}`)
			installed, _, err := s.localInventory(target)
			if err != nil || len(installed) != 1 || installed[0].Version != "1.0.0" {
				t.Fatalf("lost native target version: %+v %v", installed, err)
			}
		})
	}
}

// A config root reached through a linked ancestor (macOS /var, a linked home or
// CLAUDE_CONFIG_DIR) is the user's choice; links inside the root are refused.
func TestNoSymlinkTrustsOnlyTheRootAndAbove(t *testing.T) {
	base := t.TempDir()
	volume := filepath.Join(base, "volume")
	outside := filepath.Join(base, "outside")
	for _, dir := range []string{filepath.Join(volume, "agent", "real"), outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(target, name string) {
		t.Helper()
		if err := os.Symlink(target, name); err != nil {
			t.Fatal(err)
		}
	}
	linked := filepath.Join(base, "linked")
	link(volume, linked)
	root := filepath.Join(linked, "agent")
	link(filepath.Join(outside, "settings.json"), filepath.Join(root, "settings.json"))
	link(outside, filepath.Join(root, "plugins"))
	linkedRoot := filepath.Join(base, "linked-agent")
	link(filepath.Join(volume, "agent"), linkedRoot)

	for _, tc := range []struct {
		name, root, path string
		ok               bool
	}{
		{"linked ancestor", root, filepath.Join(root, "real", "config.json"), true},
		{"linked root", linkedRoot, filepath.Join(linkedRoot, "real", "config.json"), true},
		{"missing path", root, filepath.Join(root, "new", "config.json"), true},
		{"linked config file", root, filepath.Join(root, "settings.json"), false},
		{"linked folder inside root", root, filepath.Join(root, "plugins", "demo"), false},
		{"outside root", root, filepath.Join(base, "volume", "other.json"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := noSymlink(tc.root, tc.path); (err == nil) != tc.ok {
				t.Fatalf("noSymlink(%s, %s) = %v", tc.root, tc.path, err)
			}
		})
	}
}

// installLocalCopy installs the fixture as the Agent's managed local plugin folder.
func installLocalCopy(t *testing.T, target string) (*Service, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml")}
	if err := s.applyLocal(Change{Target: target, Action: "install"}, Binding{ID: "demo"}, fixture(t)); err != nil {
		t.Fatal(err)
	}
	root, _, err := s.localRoot(target)
	if err != nil {
		t.Fatal(err)
	}
	return s, filepath.Join(root, "demo")
}

// Cursor and Antigravity run a plugin's hooks from its local folder, so Python leaves bytecode there.
func TestLocalCopyWithPythonBytecodeCanBeRemoved(t *testing.T) {
	s, dest := installLocalCopy(t, "cursor")
	writeBytecode(t, dest)
	if err := s.applyLocal(Change{Target: "cursor", Action: "remove"}, Binding{ID: "demo"}, ""); err != nil {
		t.Fatalf("bytecode Python wrote at run time was read as a local edit: %v", err)
	}
}

func TestLocalCopyWithAnEditedFileIsRefused(t *testing.T) {
	s, dest := installLocalCopy(t, "cursor")
	editLater(t, filepath.Join(dest, "skills", "demo", "SKILL.md"))
	err := s.applyLocal(Change{Target: "cursor", Action: "remove"}, Binding{ID: "demo"}, "")
	if err == nil || !strings.Contains(err.Error(), dest) || !strings.Contains(err.Error(), "skills/demo/SKILL.md") {
		t.Fatalf("refusal does not say what changed: %v", err)
	}
}

// A folder of the same name the Agent installed itself is refused with where it is and why.
func TestLocalCopyNotOwnedSaysWhereAndWhy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml")}
	root, _, err := s.localRoot("cursor")
	if err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, filepath.Join(root, "demo"), "main.js", "the Agent's own")
	err = s.applyLocal(Change{Target: "cursor", Action: "install"}, Binding{ID: "demo"}, fixture(t))
	if err == nil || !strings.Contains(err.Error(), filepath.Join(root, "demo")) || !strings.Contains(err.Error(), "no ownership record") {
		t.Fatalf("refusal does not say where or why: %v", err)
	}
}

// A file the folder digest cannot read is reported as itself, not as an edit.
func TestLocalCopyWithASpecialFileSaysSo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX FIFO")
	}
	s, dest := installLocalCopy(t, "cursor")
	if err := exec.Command("mkfifo", filepath.Join(dest, "pipe")).Run(); err != nil {
		t.Fatal(err)
	}
	err := s.applyLocal(Change{Target: "cursor", Action: "remove"}, Binding{ID: "demo"}, "")
	if err == nil || !strings.Contains(err.Error(), "unsupported special file") {
		t.Fatalf("special file reported as: %v", err)
	}
}
