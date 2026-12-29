//go:build unix

package config

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// A write that fails part way, as on a full disk, must leave the old config
// whole: an empty or cut one loses the user's targets (#1971).
func TestSave_FailedWriteKeepsOldConfig(t *testing.T) {
	const childEnv = "SKILLSHARE_TEST_CONFIG_FSIZE"
	if kind := os.Getenv(childEnv); kind != "" {
		// The limit is process-wide. Only this isolated subprocess sets it.
		signal.Ignore(syscall.SIGXFSZ)
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1024, Max: 1024}); err != nil {
			t.Fatal(err)
		}
		long := strings.Repeat("x", 4096)
		var err error
		if kind == "project" {
			err = (&ProjectConfig{Ignore: []string{long}}).SaveIn(filepath.Dir(os.Getenv("SKILLSHARE_CONFIG")))
		} else {
			err = (&Config{Source: long}).Save()
		}
		if err == nil {
			t.Fatal("a save past the size limit succeeded")
		}
		return
	}
	for _, kind := range []string{"global", "project"} {
		t.Run(kind, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), ".skillshare")
			path := filepath.Join(dir, "config.yaml")
			const old = "targets:\n  - claude\n"
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(old), 0644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestSave_FailedWriteKeepsOldConfig$")
			cmd.Env = append(os.Environ(), childEnv+"="+kind, "SKILLSHARE_CONFIG="+path)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("subprocess: %v\n%s", err, out)
			}
			if got, _ := os.ReadFile(path); string(got) != old {
				t.Errorf("config = %d bytes %.40q, want the old one", len(got), got)
			}
			if left, _ := filepath.Glob(filepath.Join(dir, ".skillshare-config-*")); len(left) > 0 {
				t.Errorf("temporary files left behind: %v", left)
			}
		})
	}
}

func TestSave_KeepsLinkAndPermissions(t *testing.T) {
	dir := t.TempDir()
	real, link := filepath.Join(dir, "dotfiles", "config.yaml"), filepath.Join(dir, "config.yaml")
	if err := os.MkdirAll(filepath.Dir(real), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(real, []byte("mode: merge\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", link)
	if err := (&Config{Mode: "copy"}).Save(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the config link was replaced: %v %v", info, err)
	}
	info, err := os.Stat(real)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(real); !strings.Contains(string(got), "mode: copy") || info.Mode().Perm() != 0600 {
		t.Errorf("linked config = %q with mode %04o, want the new text and 0600", got, info.Mode().Perm())
	}
}

// A writable config in a folder that takes no new files could always be saved.
func TestWriteFile_ReadOnlyFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores folder permissions")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0755)
	if err := WriteFile(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "new" {
		t.Errorf("config = %q, want new", got)
	}
}

// A config that the user made read-only refuses the save and stays as it is.
func TestWriteFile_ReadOnlyConfig(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("old"), 0444); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("new")); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err = %v, want a permission error", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "old" {
		t.Errorf("config = %q, want old", got)
	}
}
