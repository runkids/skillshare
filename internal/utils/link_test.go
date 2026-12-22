package utils

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestIsLinkMode(t *testing.T) {
	prev := isJunction
	t.Cleanup(func() { isJunction = prev })
	isJunction = func(path string) bool { return path == "junction" }

	cases := []struct {
		path string
		mode fs.FileMode
		want bool
	}{
		{"link", fs.ModeSymlink, true},
		{"junction", fs.ModeIrregular, true}, // Go 1.23+ on Windows
		{"placeholder", fs.ModeIrregular, false},
		{"junction", 0, false}, // a regular file is never probed
		{"dir", fs.ModeDir, false},
	}
	for _, c := range cases {
		if got := IsLinkMode(c.path, c.mode); got != c.want {
			t.Errorf("IsLinkMode(%q, %v) = %v, want %v", c.path, c.mode, got, c.want)
		}
	}
}

func TestResolveRelativeLink(t *testing.T) {
	root := ResolveSymlink(t.TempDir())
	for _, dir := range []string{"source", "plain", "sibling", "storage/nested/target"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for alias, physical := range map[string]string{"same-depth": "sibling", "deeper": "storage/nested/target", "root": "."} {
		if err := os.Symlink(filepath.Join(root, filepath.FromSlash(physical)), filepath.Join(root, alias)); err != nil {
			t.Skipf("directory symlinks unavailable: %v", err)
		}
	}

	cases := []struct {
		name, link, dest, want string
	}{
		{"real parent", "plain/a", "../source/a", "source/a"},
		{"alias at the same depth", "same-depth/a", "../source/a", "source/a"},
		{"alias to a deeper folder", "deeper/a", "../../../source/a", "source/a"},
		// Both readings agree, so the caller's own spelling of the path is kept.
		{"parent below an alias", "root/plain/a", "../source/a", "root/source/a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ResolveRelativeLink(filepath.Join(root, filepath.FromSlash(c.link)), filepath.FromSlash(c.dest))
			if want := filepath.Join(root, filepath.FromSlash(c.want)); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
