package mcp

import (
	"os"
	"strings"
	"testing"
)

// A server an unpacked plugin bundle owns stays in the source: removing it here
// would only last until the next plugin update writes it back. The refusal names
// the bundle and the unpack command that drops the server for good, and preview
// and save both report it before anything is written.
func TestMutate_RefusesRemovingAServerAnUnpackedBundleOwns(t *testing.T) {
	s := testService(t)
	before, _ := os.ReadFile(s.ConfigPath)
	s.BundleOwner = func(name string) string {
		if name == "docs" {
			return "demo"
		}
		return ""
	}

	for _, m := range []Mutation{{Name: "docs", Remove: true}, {Name: "docs", Remove: true, Unmanage: true}} {
		for name, run := range map[string]func() error{
			"preview": func() error { _, err := s.PreviewMutation(m); return err },
			"mutate":  func() error { _, err := s.Mutate(m, "", false); return err },
		} {
			err := run()
			if err == nil {
				t.Fatalf("%s: removing an owned server was accepted (%+v)", name, m)
			}
			for _, want := range []string{`MCP server "docs" comes from unpacked plugin bundle "demo"`, "skillshare plugin unpack <source> --name demo --skills <the skills to keep> --mcp <the servers to keep>"} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("%s: error %q does not contain %q", name, err, want)
				}
			}
		}
	}
	if after, _ := os.ReadFile(s.ConfigPath); string(after) != string(before) {
		t.Fatalf("a refused removal changed the config:\n%s", after)
	}
	src, err := LoadSource(s.ConfigPath)
	if err != nil || src.Servers["docs"].URL == "" {
		t.Fatalf("owned server is gone: %+v (%v)", src, err)
	}
}

// A server no bundle owns, or a scope that has no bundle lookup, removes as before.
func TestMutate_RemovesAServerNoBundleOwns(t *testing.T) {
	s := testService(t)
	s.BundleOwner = func(string) string { return "" }
	if _, err := s.Mutate(Mutation{Name: "docs", Remove: true}, "", false); err != nil {
		t.Fatalf("remove: %v", err)
	}
	src, err := LoadSource(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := src.Servers["docs"]; ok {
		t.Fatal("docs is still in the source")
	}
}
