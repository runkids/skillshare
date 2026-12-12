package sync

import (
	"os"
	"path/filepath"
	"runtime"
	"skillshare/internal/config"
	"strings"
	"testing"
)

func TestSharedCopyRejectsOutsideSymlink(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source")
	os.Mkdir(src, 0755)
	os.WriteFile(filepath.Join(d, "private"), []byte("secret"), 0644)
	link := filepath.Join(src, "link")
	os.Symlink(filepath.Join(d, "private"), link)
	_, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: filepath.Join(d, "dest"), Root: d}})
	if err == nil || !strings.Contains(err.Error(), link) {
		t.Fatalf("outside link accepted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(d, "dest")); !os.IsNotExist(err) {
		t.Fatalf("destination written: %v", err)
	}
}

func TestSharedCopiesPreflight(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source")
	dst := filepath.Join(d, "destination")
	if err := os.Mkdir(src, 0755); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"one": "data", ".metadata.json": "secret"} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Apply(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(dst, "one")); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(dst, ".metadata.json")); !os.IsNotExist(err) {
		t.Fatal("metadata copied")
	}
	if err = os.WriteFile(filepath.Join(dst, "one"), []byte("different"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}}); err == nil {
		t.Fatal("collision accepted")
	}
}

func TestSharedCopiesCases(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		d := t.TempDir()
		src := filepath.Join(d, "src")
		dst := filepath.Join(d, "dst")
		os.Mkdir(src, 0755)
		p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
		if err != nil {
			t.Fatal(err)
		}
		if err = p.Apply(); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(dst); err != nil || !info.IsDir() {
			t.Fatalf("empty directory: %v", err)
		}
	})
	t.Run("link and metadata", func(t *testing.T) {
		d := t.TempDir()
		src := filepath.Join(d, "src")
		dst := filepath.Join(d, "dst")
		os.Mkdir(src, 0755)
		os.Mkdir(filepath.Join(src, ".git"), 0755)
		os.WriteFile(filepath.Join(src, ".git", "hidden"), []byte("x"), 0644)
		os.WriteFile(filepath.Join(src, "actual"), []byte("linked"), 0644)
		if err := os.Symlink(filepath.Join(src, "actual"), filepath.Join(src, "link")); err != nil {
			t.Skip(err)
		}
		p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
		if err != nil {
			t.Fatal(err)
		}
		if err = p.Apply(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dst, "link"))
		if err != nil || string(data) != "linked" {
			t.Fatalf("link: %q %v", data, err)
		}
		if _, err = os.Stat(filepath.Join(dst, ".git")); !os.IsNotExist(err) {
			t.Fatal("copied .git")
		}
	})
	t.Run("late file", func(t *testing.T) {
		d := t.TempDir()
		src := filepath.Join(d, "src")
		dst := filepath.Join(d, "dst")
		os.Mkdir(src, 0755)
		os.Mkdir(dst, 0755)
		os.WriteFile(filepath.Join(src, "one"), []byte("original"), 0644)
		p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dst, "one"), []byte("late"), 0644)
		if err = p.Apply(); err == nil {
			t.Fatal("late file accepted")
		}
		b, _ := os.ReadFile(filepath.Join(dst, "one"))
		if string(b) != "late" {
			t.Fatal("late file overwritten")
		}
	})
	t.Run("link ancestor", func(t *testing.T) {
		d := t.TempDir()
		src := filepath.Join(d, "src")
		os.Mkdir(src, 0755)
		os.WriteFile(filepath.Join(src, "one"), []byte("x"), 0644)
		os.Mkdir(filepath.Join(d, "other"), 0755)
		if err := os.Symlink(filepath.Join(d, "other"), filepath.Join(d, "link")); err != nil {
			t.Skip(err)
		}
		if _, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: filepath.Join(d, "link"), Root: d}}); err == nil {
			t.Fatal("link accepted")
		}
	})
	t.Run("single file", func(t *testing.T) {
		d := t.TempDir()
		src := filepath.Join(d, "src")
		dst := filepath.Join(d, "dst")
		os.Mkdir(src, 0755)
		os.WriteFile(filepath.Join(src, "one"), []byte("1"), 0644)
		os.WriteFile(filepath.Join(src, "two"), []byte("2"), 0644)
		p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d, File: "one"}})
		if err != nil {
			t.Fatal(err)
		}
		if err = p.Apply(); err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(filepath.Join(dst, "two")); !os.IsNotExist(err) {
			t.Fatal("copied unselected file")
		}
	})
}

func TestSharedCopiesEmptyDestinationConflictPreflight(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "src")
	dst := filepath.Join(d, "dst")
	os.Mkdir(src, 0755)
	os.WriteFile(dst, []byte("keep"), 0644)
	if _, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}}); err == nil {
		t.Fatal("file at empty directory destination accepted")
	}
}

func TestSharedCopiesExecutableMismatchAndReuse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not support Unix executable bits")
	}
	d := t.TempDir()
	src := filepath.Join(d, "src")
	dst := filepath.Join(d, "dst")
	os.Mkdir(src, 0755)
	os.Mkdir(dst, 0755)
	os.WriteFile(filepath.Join(src, "one"), []byte("same"), 0755)
	os.WriteFile(filepath.Join(dst, "one"), []byte("same"), 0644)
	if _, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}}); err == nil || !strings.Contains(err.Error(), src) || !strings.Contains(err.Error(), dst) {
		t.Fatalf("executable collision: %v", err)
	}
	os.Chmod(filepath.Join(dst, "one"), 0755)
	p, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Lines()) != 0 {
		t.Fatalf("identical copy: %v", p.Lines())
	}
	if err = p.Apply(); err != nil {
		t.Fatal(err)
	}
}

func TestSharedCopiesRejectDestinationOnlyFile(t *testing.T) {
	d := t.TempDir()
	src, dst := filepath.Join(d, "src"), filepath.Join(d, "dst")
	for _, dir := range []string{src, filepath.Join(dst, "nested")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dst, "nested", "extra"), []byte("extra"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := PlanSharedCopies([]config.SharedCopy{{From: src, To: dst, Root: d}})
	if err == nil || !strings.Contains(err.Error(), filepath.Join(src, "nested", "extra")) || !strings.Contains(err.Error(), filepath.Join(dst, "nested", "extra")) {
		t.Fatalf("collision: %v", err)
	}
}

func TestSharedCopiesSymlinkedSourceFileRoundTrip(t *testing.T) {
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
	if err := os.Symlink(actual, filepath.Join(local, "one")); err != nil {
		t.Skip(err)
	}
	add, err := PlanSharedCopies([]config.SharedCopy{{From: local, To: shared, Root: d, File: "one"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = add.Apply(); err != nil {
		t.Fatal(err)
	}
	reverse, err := PlanSharedCopies([]config.SharedCopy{{From: shared, To: local, Root: d, File: "one"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = reverse.Apply(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(actual, []byte("different"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = PlanSharedCopies([]config.SharedCopy{{From: shared, To: local, Root: d, File: "one"}}); err == nil {
		t.Fatal("different linked destination accepted")
	}
}
