package hooks

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/install"
)

// The review lists changed files with install.ComputeFileHashes, so a file that
// list leaves out must not make a review pending either.
func TestTrackedDigestSkipsUnlistedFiles(t *testing.T) {
	root := t.TempDir()
	write := func(name string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() (string, map[string]string) {
		t.Helper()
		digest, err := TrackedDigest(root)
		if err != nil {
			t.Fatal(err)
		}
		files, err := install.ComputeFileHashes(root)
		if err != nil {
			t.Fatal(err)
		}
		return digest, files
	}
	write("hooks/check.js")
	digest, files := read()
	for _, name := range []string{"hooks/.DS_Store", install.MetaFileName, install.MetadataFileName, "lib/.git/HEAD"} {
		write(name)
		got, listed := read()
		if !maps.Equal(listed, files) {
			t.Fatalf("%s is listed as a change", name)
		}
		if got != digest {
			t.Errorf("%s changed the digest", name)
			digest = got
		}
	}
	write("hooks/new.js")
	if got, _ := read(); got == digest {
		t.Error("new script missed")
	}
}
