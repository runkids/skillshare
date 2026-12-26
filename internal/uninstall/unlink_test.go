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
	const composed, decomposed = "caf\u00e9", "cafe\u0301"
	f := newFixture(t)
	if _, err := sourcelink.Create(f.source, nil, t.TempDir(), decomposed); err != nil {
		t.Fatal(err)
	}
	f.opts.Store.Set(decomposed+"/notes", &install.MetadataEntry{Source: "vendor"})
	if err := f.opts.Store.Save(f.source); err != nil {
		t.Fatal(err)
	}
	result, err := Unlink(f.source, f.opts.TrashDir, composed)
	if err != nil || result.Name != decomposed || result.Store.Has(decomposed+"/notes") {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if trash.FindByName(f.opts.TrashDir, result.Name) == nil {
		t.Fatal("the reported name does not find the trashed link")
	}
}
