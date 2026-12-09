package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func TestReviewTempPrefixOrdinarySync(t *testing.T) {
	d := t.TempDir()
	src, dst := filepath.Join(d, "src"), filepath.Join(d, "dst")
	if err := os.Mkdir(src, 0755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{".skillshare-copy-manual.md", ".skillshare-copy-ABCDEFGHIJKLMNOPQRSTUVWXYZ"} {
		if err := os.WriteFile(filepath.Join(src, n), []byte("content"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	result, err := syncExtraDir(src, dst, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil || len(result.Errors) > 0 {
		t.Fatalf("sync: %+v %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(dst, ".skillshare-copy-manual.md")); err != nil {
		t.Errorf("ordinary content missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, ".skillshare-copy-ABCDEFGHIJKLMNOPQRSTUVWXYZ")); !os.IsNotExist(err) {
		t.Errorf("temporary file synced: %v", err)
	}
}

func TestReviewSymlinkedSourceFileRoundTrip(t *testing.T) {
	d := t.TempDir()
	local, shared := filepath.Join(d, "local"), filepath.Join(d, "shared")
	for _, dir := range []string{local, shared} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	actual := filepath.Join(d, "actual")
	if err := os.WriteFile(actual, []byte("same"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(local, "one")
	if err := os.Symlink(actual, link); err != nil {
		t.Fatal(err)
	}
	add, err := PlanSharedCopies([]config.SharedCopy{{From: local, To: shared, Root: d}})
	if err != nil {
		t.Fatal(err)
	}
	if err = add.Apply(); err != nil {
		t.Fatal(err)
	}
	reverse, err := PlanSharedCopies([]config.SharedCopy{{From: shared, To: local, Root: d}})
	if err != nil {
		t.Fatal(err)
	}
	if err = reverse.Apply(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(actual, []byte("different"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = PlanSharedCopies([]config.SharedCopy{{From: shared, To: local, Root: d}}); err == nil {
		t.Fatal("different linked destination accepted")
	}
}
