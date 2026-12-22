package check

import (
	"context"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

func TestArchiveResolution(t *testing.T) {
	// os.MkdirTemp reads TMPDIR on Unix and TMP or TEMP on Windows.
	tmp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, tmp)
	}
	var requests atomic.Int32
	files := map[string]string{"a/SKILL.md": "# A", "b/SKILL.md": "# B", "gone/SKILL.md": "# Gone", "parent/SKILL.md": "# Parent", "parent/child/SKILL.md": "# Child"}
	payload := testutil.ZIP(t, files)
	url := testutil.ServeHTTPS(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = w.Write(payload)
	}))
	raw := url + "/pack.zip"
	root := t.TempDir()
	for _, name := range []string{"a", "b", "gone", "parent"} {
		source, err := install.ParseSource(raw + "#skill=" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := install.Install(source, filepath.Join(root, name), install.InstallOptions{SourceDir: root}); err != nil {
			t.Fatal(err)
		}
	}
	// The dashboard rewrites SKILL.md when it sets targets and carries the
	// recorded hash, so the rewrite is neither a local change nor an update.
	skillMD := filepath.Join(root, "a", "SKILL.md")
	before, _ := utils.FileHashFormatted(skillMD)
	if err := os.WriteFile(skillMD, []byte("---\nmetadata:\n  targets: [claude]\n---\n# A"), 0644); err != nil {
		t.Fatal(err)
	}
	after, _ := utils.FileHashFormatted(skillMD)
	store := install.LoadMetadataOrNew(root)
	if !store.CarryFileHash("a", "SKILL.md", before, after) || store.Save(root) != nil {
		t.Fatal("carry hash")
	}
	var skills []Skill
	for _, name := range []string{"a", "b", "gone", "parent"} {
		skills = append(skills, Skill{Name: name, Entry: install.LoadMetadataOrNew(root).GetByPath(name), Dir: filepath.Join(root, name)})
	}
	// A source edited in the dashboard has no baseline until updated.
	skills = append(skills, Skill{Name: "no-baseline", Entry: &install.MetadataEntry{Source: raw + "#skill=a", Type: "archive-subdir"}},
		Skill{Name: "no-baseline-typo", Entry: &install.MetadataEntry{Source: raw + "#skill=typo", Type: "archive-subdir"}})
	r := Plan(skills, "")

	same := map[string]string{"a": "up_to_date", "b": "up_to_date", "gone": "up_to_date", "parent": "up_to_date"}
	changed := maps.Clone(files)
	changed["b/SKILL.md"] = "# B v2"
	changed["parent/child/SKILL.md"] = "# Child v2"
	delete(changed, "gone/SKILL.md")
	for _, tc := range []struct {
		name    string
		payload []byte
		want    map[string]string
	}{
		{"unchanged", payload, same},
		{"repacked", testutil.StoredZIP(t, files), same},
		{"one changed, one removed", testutil.ZIP(t, changed), map[string]string{"a": "up_to_date", "b": "update_available", "gone": "error", "parent": "up_to_date"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload = tc.payload
			want := maps.Clone(tc.want)
			want["no-baseline"], want["no-baseline-typo"] = "update_available", "error"
			requests.Store(0)
			results, err := r.Run(context.Background(), Options{})
			if err != nil || requests.Load() != 1 || len(results) != len(want) {
				t.Fatalf("downloaded %d times, %d results: %v", requests.Load(), len(results), err)
			}
			for _, result := range results {
				if result.Local || result.Status != want[result.Name] {
					t.Errorf("got %+v, want remote %s", result, want[result.Name])
				}
				if result.Status == "error" && !strings.Contains(result.Message, "has no SKILL.md") {
					t.Errorf("missing member message: %s", result.Message)
				}
			}
			if left, _ := filepath.Glob(filepath.Join(tmp, "skillshare-archive-*")); len(left) != 0 {
				t.Fatalf("temporary downloads leaked: %v", left)
			}
		})
	}
}
