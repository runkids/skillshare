package uninstall

import (
	"os"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/sourcelink"
	"skillshare/internal/trash"
)

func TestUnlink_MetadataAndReload(t *testing.T) {
	for _, mode := range []string{"valid metadata", "invalid metadata"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			if _, err := sourcelink.Create(f.source, nil, t.TempDir(), "_team"); err != nil {
				t.Fatal(err)
			}
			f.opts.Store.Set("_team", &install.MetadataEntry{Source: "normalized"})
			if err := f.opts.Store.Save(f.source); err != nil {
				t.Fatal(err)
			}
			if mode == "invalid metadata" {
				if err := os.WriteFile(install.MetadataPath(f.source), []byte("invalid"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			result, err := Unlink(f.source, f.opts.TrashDir, "_team/")
			if err != nil || (result.MetadataErr != nil) != (mode == "invalid metadata") || result.ReloadErr != nil {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			switch mode {
			case "valid metadata":
				if result.Store == nil || result.Store.Has("_team") {
					t.Fatalf("fresh store not returned: %+v", result)
				}
			case "invalid metadata":
				if result.Store != nil {
					t.Fatal("failed load returned a store")
				}
			}
		})
	}
}

// Records are kept under the name on disk, which may spell an accent in
// another Unicode form than the name given.
func TestUnlink_ForgetsRecordsUnderTheStoredName(t *testing.T) {
	const composed, decomposed = "_caf\u00e9", "_cafe\u0301"
	f := newFixture(t)
	if _, err := sourcelink.Create(f.source, nil, t.TempDir(), decomposed); err != nil {
		t.Fatal(err)
	}
	f.opts.Store.Set(decomposed, &install.MetadataEntry{Source: "vendor", Tracked: true})
	if err := f.opts.Store.Save(f.source); err != nil {
		t.Fatal(err)
	}
	result, err := Unlink(f.source, f.opts.TrashDir, composed)
	if err != nil || result.Name != decomposed || result.Store.Has(decomposed) {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if trash.FindByName(f.opts.TrashDir, composed) == nil {
		t.Fatal("the name as typed does not find the trashed link")
	}
}

func TestUnlink_OptionalUnderscoreForgetsStoredMetadata(t *testing.T) {
	f := newFixture(t)
	if _, err := sourcelink.Create(f.source, nil, t.TempDir(), "_dev"); err != nil {
		t.Fatal(err)
	}
	f.opts.Store.Set("_dev", &install.MetadataEntry{Source: "local", Tracked: true})
	if err := f.opts.Store.Save(f.source); err != nil {
		t.Fatal(err)
	}
	result, err := Unlink(f.source, f.opts.TrashDir, "dev")
	if err != nil || result.MetadataErr != nil || result.ReloadErr != nil {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if result.Name != "_dev" {
		t.Fatalf("result.Name = %q, want %q", result.Name, "_dev")
	}
	if result.Store == nil || result.Store.Has("_dev") {
		t.Fatalf("metadata under _dev was not forgotten: %+v", result.Store)
	}
	if trash.FindByName(f.opts.TrashDir, "_dev") == nil {
		t.Fatal("_dev link not found in trash")
	}
}
