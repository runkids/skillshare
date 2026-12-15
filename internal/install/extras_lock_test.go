package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExtrasLock(t *testing.T) {
	dir := t.TempDir()
	lock, err := LoadExtrasLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 40)
	lock.Set("rules", "owner/repo", sha)
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	lock, err = LoadExtrasLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := lock.PinFor("rules", "owner/repo"); got != sha {
		t.Fatalf("pin = %q", got)
	}
	if got := lock.PinFor("rules", "other/repo"); got != "" {
		t.Fatalf("stale pin = %q", got)
	}
	for _, n := range []int{40, 41, 63, 64} {
		value := strings.Repeat("a", n)
		lock.Set("rules", "owner/repo", value)
		got := lock.PinFor("rules", "owner/repo")
		if (got != "") != (n == 40 || n == 64) {
			t.Fatalf("length %d: %q", n, got)
		}
	}
	lock.Drop("rules")
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ExtrasLockFileName)); !os.IsNotExist(err) {
		t.Fatalf("lock still present: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ExtrasLockFileName), []byte(`{"version":2,"extras":{}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadExtrasLock(dir); err == nil {
		t.Fatal("future lock accepted")
	}
}

func TestExtraModeBaseline(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "script.sh")
	if err := os.WriteFile(file, []byte("script"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := computeFileHashes(dir, "extra")
	if err != nil {
		t.Fatal(err)
	}
	entry := &MetadataEntry{Kind: "extra", RepoURL: "fixture", FileHashes: hashes}
	if entry.LocallyModified(dir) {
		t.Fatal("fresh baseline marked modified")
	}
	if err := os.Chmod(file, 0755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && !entry.LocallyModified(dir) {
		t.Fatal("mode edit not protected")
	}
	old, err := ComputeFileHashes(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry.FileHashes = old
	if !entry.LocallyModified(dir) {
		t.Fatal("legacy baseline should require force")
	}
}
