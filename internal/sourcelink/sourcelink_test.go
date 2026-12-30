package sourcelink

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"

	"skillshare/internal/trash"
	"skillshare/internal/utils"
)

func fixture(t *testing.T) (source, checkout string) {
	t.Helper()
	source = filepath.Join(t.TempDir(), "skills")
	checkout = filepath.Join(t.TempDir(), "dev-skills")
	for _, dir := range []string{source, filepath.Join(checkout, "foo")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return source, checkout
}

func TestCreateLinksDefaultName(t *testing.T) {
	source, checkout := fixture(t)
	res, err := Create(source, nil, checkout, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != filepath.Join(source, "_dev-skills") || (res.Kind != "symlink" && (runtime.GOOS != "windows" || res.Kind != "junction")) || res.Warning == "" {
		t.Fatalf("got %+v", res)
	}
	if !utils.IsSymlinkOrJunction(res.Path) {
		t.Fatal("created entry is not a link")
	}
	if target, err := utils.ResolveLinkTarget(res.Path); err != nil || target != checkout {
		t.Fatalf("link target %q, %v; want %s", target, err, checkout)
	}
}

func TestCreateCheckoutHasNoWarning(t *testing.T) {
	source, checkout := fixture(t)
	if err := os.Mkdir(filepath.Join(checkout, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := Create(source, nil, checkout, "_dev")
	if err != nil || res.Warning != "" {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestCreateRefuses(t *testing.T) {
	source, checkout := fixture(t)
	if err := os.Mkdir(filepath.Join(source, "_taken"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, target, link, want string
		targets                  []string
	}{
		{name: "existing name", target: checkout, link: "_taken", want: "already exists"},
		{name: "nested name", target: checkout, link: "a/b", want: "not a first-level name"},
		{name: "source", target: source, link: "_self", want: "target is the source or a parent of it"},
		{name: "sync target", target: checkout, link: "_dev", targets: []string{checkout}, want: "target overlaps sync target"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Create(source, tc.targets, tc.target, tc.link)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Create = %v, want %q", err, tc.want)
			}
			if tc.link != "_taken" {
				if _, err := os.Lstat(filepath.Join(source, tc.link)); !os.IsNotExist(err) {
					t.Fatalf("refused link was created: %v", err)
				}
			}
		})
	}
}

func TestRemoveMovesOnlyTheLink(t *testing.T) {
	source, checkout := fixture(t)
	// Relative link text, as a user's `ln -s` may leave it.
	rel, err := filepath.Rel(source, checkout)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, filepath.Join(source, "_dev")); err != nil {
		t.Fatal(err)
	}
	trashDir := t.TempDir()
	_, trashPath, err := Remove(source, trashDir, "_dev/")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(source, "_dev")); !os.IsNotExist(err) {
		t.Fatalf("link still present: %v", err)
	}
	if _, err := os.Stat(filepath.Join(checkout, "foo")); err != nil {
		t.Fatalf("target touched: %v", err)
	}
	if entry := trash.FindByName(trashDir, "_dev"); entry == nil || entry.LinkTarget == "" || entry.Path != trashPath {
		t.Fatalf("trash entry %+v, want the link", entry)
	}
}

func TestRemoveResolvesOptionalUnderscorePrefix(t *testing.T) {
	t.Run("unprefixed name matches _-prefixed link", func(t *testing.T) {
		source, checkout := fixture(t)
		if _, err := Create(source, nil, checkout, "_dev"); err != nil {
			t.Fatal(err)
		}
		trashDir := t.TempDir()
		stored, trashPath, err := Remove(source, trashDir, "dev/")
		if err != nil {
			t.Fatal(err)
		}
		if stored != "_dev" {
			t.Fatalf("stored = %q, want %q", stored, "_dev")
		}
		if _, err := os.Lstat(filepath.Join(source, "_dev")); !os.IsNotExist(err) {
			t.Fatalf("link still present: %v", err)
		}
		if _, err := os.Stat(filepath.Join(checkout, "foo")); err != nil {
			t.Fatalf("target touched: %v", err)
		}
		if entry := trash.FindByName(trashDir, "_dev"); entry == nil || entry.Path != trashPath {
			t.Fatalf("trash entry %+v, want _dev", entry)
		}
	})

	t.Run("exact non-link entry takes precedence over _-prefixed link", func(t *testing.T) {
		source, checkout := fixture(t)
		if _, err := Create(source, nil, checkout, "_dev"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(source, "dev"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "dev"); path != "" || err == nil || !strings.Contains(err.Error(), "is not a link") {
			t.Fatalf("Remove = %q, %v; want is not a link", path, err)
		}
		if _, err := os.Lstat(filepath.Join(source, "_dev")); err != nil {
			t.Fatalf("_dev link should stay untouched: %v", err)
		}
	})

	t.Run("unprefixed name does not match _-prefixed regular directory", func(t *testing.T) {
		source, _ := fixture(t)
		if err := os.Mkdir(filepath.Join(source, "_dev"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "dev"); path != "" || err == nil || !strings.Contains(err.Error(), "dev not found in source") {
			t.Fatalf("Remove = %q, %v; want dev not found in source", path, err)
		}
	})

	t.Run("already prefixed name does not fall back to double underscore", func(t *testing.T) {
		source, checkout := fixture(t)
		if _, err := Create(source, nil, checkout, "__dev"); err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "_dev"); path != "" || err == nil || !strings.Contains(err.Error(), "_dev not found in source") {
			t.Fatalf("Remove = %q, %v; want _dev not found in source", path, err)
		}
		if _, err := os.Lstat(filepath.Join(source, "__dev")); err != nil {
			t.Fatalf("__dev link should stay untouched: %v", err)
		}
	})

	t.Run("wrong case does not match _-prefixed link", func(t *testing.T) {
		source, checkout := fixture(t)
		if _, err := Create(source, nil, checkout, "_dev"); err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "DEV"); path != "" || err == nil || !strings.Contains(err.Error(), "DEV not found in source") {
			t.Fatalf("Remove = %q, %v; want DEV not found in source", path, err)
		}
	})

	t.Run("unicode normalization applies to _-prefixed fallback", func(t *testing.T) {
		const composed, decomposed = "caf\u00e9", "_cafe\u0301"
		source, checkout := fixture(t)
		if _, err := Create(source, nil, checkout, decomposed); err != nil {
			t.Fatal(err)
		}
		stored, _, err := Remove(source, t.TempDir(), composed)
		if err != nil {
			t.Fatal(err)
		}
		if stored != decomposed {
			t.Fatalf("stored = %q, want %q", stored, decomposed)
		}
	})
}

func TestRemoveRefusesInvalidTarget(t *testing.T) {
	t.Run("wrong case", func(t *testing.T) {
		source, checkout := fixture(t)
		link := filepath.Join(source, "box")
		if err := os.Symlink(checkout, link); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(filepath.Join(source, "BOX")); os.IsNotExist(err) {
			t.Skip("case-sensitive filesystem")
		} else if err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "BOX"); path != "" || err == nil || !strings.Contains(err.Error(), "not found in source") {
			t.Fatalf("Remove = %q, %v", path, err)
		}
		if _, err := os.Lstat(link); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("directory", func(t *testing.T) {
		source, _ := fixture(t)
		if err := os.Mkdir(filepath.Join(source, "local"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, path, err := Remove(source, t.TempDir(), "local"); path != "" || err == nil || !strings.Contains(err.Error(), "is not a link") {
			t.Fatalf("Remove = %v", err)
		}
		if _, err := os.Stat(filepath.Join(source, "local")); err != nil {
			t.Fatal(err)
		}
	})
}

// The wrong-case refusal above needs a case-insensitive filesystem; this checks
// the same rule on any.
func TestFindEntry(t *testing.T) {
	const composed, decomposed = "caf\u00e9", "cafe\u0301"
	for _, tc := range []struct {
		name        string
		stored      []string
		asked, want string
	}{
		{"exact", []string{"box"}, "box", "box"},
		{"wrong case", []string{"box"}, "BOX", ""},
		{"other Unicode form", []string{decomposed}, composed, decomposed},
		{"other Unicode form, wrong case", []string{decomposed}, "CAF\u00c9", ""},
		{"both Unicode forms", []string{decomposed, composed}, decomposed, decomposed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Built in memory: macOS cannot hold both forms in one folder.
			folder := fstest.MapFS{}
			for _, name := range tc.stored {
				folder[name] = &fstest.MapFile{Mode: os.ModeDir | 0o755}
			}
			entries, err := folder.ReadDir(".")
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if entry := findEntry(entries, tc.asked); entry != nil {
				got = entry.Name()
			}
			if got != tc.want {
				t.Fatalf("findEntry(%q) = %q, want %q", tc.asked, got, tc.want)
			}
		})
	}
}

func TestCreateMissingSource(t *testing.T) {
	source := filepath.Join(t.TempDir(), "skills")
	checkout := t.TempDir()
	for _, tc := range []struct {
		link, want string
		targets    []string
	}{
		{link: "library", targets: []string{checkout}, want: "target overlaps sync target"},
		{link: "a/b", want: "not a first-level name"},
	} {
		_, err := Create(source, tc.targets, checkout, tc.link)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("Create = %v, want %q", err, tc.want)
		}
		if _, err := os.Stat(source); !os.IsNotExist(err) {
			t.Fatalf("expected source to stay absent after refusing %q, got %v", tc.link, err)
		}
	}

	if _, err := Create(source, nil, checkout, "library"); err != nil {
		t.Fatal(err)
	}
	if !utils.IsSymlinkOrJunction(filepath.Join(source, "library")) {
		t.Fatal("missing library link")
	}
}
