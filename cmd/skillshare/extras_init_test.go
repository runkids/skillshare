package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateExtrasInit(t *testing.T) {
	target := func(mode string, flatten bool, as string) []extrasInitTarget {
		return []extrasInitTarget{{path: "/tmp/t", mode: mode, flatten: flatten, as: as}}
	}
	cases := []struct {
		name string
		opts extrasInitOptions
		want string // "" = valid
	}{
		{"single file with as", extrasInitOptions{name: "p", file: "system.md", targets: target("", false, "APPEND.md")}, ""},
		{"single file import", extrasInitOptions{name: "p", file: "system.md", targets: target("import", false, "")}, ""},
		{"as without file", extrasInitOptions{name: "p", targets: target("", false, "APPEND.md")}, "--as requires --file"},
		{"import without file", extrasInitOptions{name: "p", targets: target("import", false, "")}, "import mode requires a single-file extra"},
		{"flatten with file", extrasInitOptions{name: "p", file: "system.md", targets: target("", true, "")}, "flatten cannot be used with a single-file extra"},
		{"file is a path", extrasInitOptions{name: "p", file: "a/system.md", targets: target("", false, "")}, "must be a plain filename"},
		{"as is a path", extrasInitOptions{name: "p", file: "system.md", targets: target("", false, "../x.md")}, "must be a plain filename"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateExtrasInit(tc.opts)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// The folder named by extras init must be the resolved source folder:
// relative to the base when inside it (the default layouts keep their
// short spelling), home-folded otherwise.
func TestExtrasSourceDisplayPath(t *testing.T) {
	join := func(parts ...string) string { return filepath.Join(parts...) }
	cases := []struct {
		name      string
		sourceDir string
		base      string
		want      string
	}{
		{"project default", join("/proj", ".skillshare", "extras", "rules"), "/proj", ".skillshare/extras/rules/"},
		{"project visible", join("/proj", "skillshare", "extras", "rules"), "/proj", "skillshare/extras/rules/"},
		{"project custom source", join("/proj", "team-rules"), "/proj", "team-rules/"},
		{"project sources extras", join("/proj", "docs", "extras", "rules"), "/proj", "docs/extras/rules/"},
		{"global default", join("/home/u/.config/skillshare", "extras", "rules"), join("/home/u/.config/skillshare"), "extras/rules/"},
		{"outside base", "/elsewhere/rules", "/proj", "/elsewhere/rules/"},
		{"source is the base", "/proj", "/proj", "./"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extrasSourceDisplayPath(tc.sourceDir, tc.base); got != tc.want {
				t.Errorf("extrasSourceDisplayPath(%q, %q) = %q, want %q", tc.sourceDir, tc.base, got, tc.want)
			}
		})
	}
	if cachedHome != "" {
		sourceDir := join(cachedHome, "company", "rules")
		want := "~/company/rules/"
		if got := extrasSourceDisplayPath(sourceDir, join(cachedHome, ".config", "skillshare")); got != want {
			t.Errorf("home source outside base = %q, want %q", got, want)
		}
	}
}
