package sourcefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFileNewRefusesExisting(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "src")
	dst := filepath.Join(d, "dst")
	if err := os.WriteFile(src, []byte("source"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	r, err := Open(d)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.CopyFileNew(src, "dst"); err == nil {
		t.Fatal("existing destination accepted")
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != "keep" {
		t.Fatalf("destination changed: %q %v", data, err)
	}
	if err := r.CopyFileNew(src, "new"); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(d, "new"))
	if err != nil || string(data) != "source" {
		t.Fatalf("copy: %q %v", data, err)
	}
}
