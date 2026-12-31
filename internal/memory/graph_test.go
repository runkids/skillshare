package memory

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadGraph_LinksOnlyListedNotes(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "memory")
	files := map[string]string{
		"memory/index.md":    "---\nokf_version: \"0.3\"\n---\n# Index\n\n- [A](topics/a.md)\n- [Gone](topics/gone.md)\n- [Outside](../secret.md)\n- [Web](https://example.com/a.md)\n",
		"memory/topics/a.md": "# A\n\nSee [B](b.md), [itself](a.md) and [B again](./b.md#part).\n",
		"memory/topics/b.md": "# B\n",
		"memory/log.md":      "# Log\n\n- [A](topics/a.md)\n",
		"secret.md":          "# Secret\n",
	}
	writeGraphFiles(t, base, files)
	graph, err := ReadGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"index.md":    {"topics/a.md"},
		"topics/a.md": {"topics/b.md"},
	}
	if !reflect.DeepEqual(graph.Links, want) {
		t.Fatalf("links = %v, want %v", graph.Links, want)
	}
}

func writeGraphFiles(t *testing.T, base string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(base, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadGraph_RetiresWhatSearchesLeaveOut(t *testing.T) {
	const old = "---\nstatus: deprecated\n"
	for name, tc := range map[string]struct {
		index string
		want  []string
	}{
		"declared": {"---\nokf_version: \"0.3\"\n---\n# Index\n", []string{"archived.md", "chain.md", "plain.md", "replaced.md"}},
		"plain":    {"# Index\n", []string{"archived.md", "chain.md", "replaced.md", "to-draft.md"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeGraphFiles(t, root, map[string]string{
				"index.md":    tc.index,
				"new.md":      "# New\n",
				"draft.md":    "---\nstatus: draft\n---\n# Draft\n",
				"plain.md":    old + "---\n# Plain\n",
				"archived.md": old + "x-skillshare-archived-at: 2026-01-01\n---\n# Archived\n",
				"replaced.md": old + "superseded_by: ./new.md\n---\n# Replaced\n",
				"chain.md":    old + "superseded_by: ./replaced.md\n---\n# Chain\n",
				// Nothing can answer in their place, so searches keep showing them.
				"to-gone.md":  old + "superseded_by: ./gone.md\n---\n# To gone\n",
				"to-draft.md": old + "superseded_by: ./draft.md\n---\n# To draft\n",
			})
			graph, err := ReadGraph(root)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(graph.Retired, tc.want) {
				t.Fatalf("retired = %v, want %v", graph.Retired, tc.want)
			}
		})
	}
}
