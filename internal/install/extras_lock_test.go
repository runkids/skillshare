package install

import (
	"os"
	"path/filepath"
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

func TestExtrasLockSHA256Pin(t *testing.T) {
	sha := strings.Repeat("a", 64)
	lock := &ExtrasLock{}
	lock.Set("rules", "owner/repo", sha)
	if got := lock.PinFor("rules", "owner/repo"); got != sha {
		t.Fatalf("pin = %q", got)
	}
	if !IsCommitSHA(sha) {
		t.Fatal("SHA-256 commit not recognized")
	}
}
