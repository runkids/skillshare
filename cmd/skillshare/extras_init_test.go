package main

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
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

func TestExtrasGooseTargetModes(t *testing.T) {
	root := writeProjectTargetConfig(t, nil)
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	if err := cmdExtrasInit([]string{"-p", "team", "--file", ".goosehints", "--target", "first"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdExtrasAddTarget([]string{"-p", "team", "--add-target", "second"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdExtrasInit([]string{"-p", "personal", "--file", "AGENTS.md", "--target", "third", "--as", ".goosehints"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdExtrasAddTarget([]string{"-p", "personal", "--add-target", "goose", "--as", ".goosehints"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Extras) != 2 || len(cfg.Extras[0].Targets) != 2 || len(cfg.Extras[1].Targets) != 2 {
		t.Fatalf("want two targets per extra, got %+v", cfg.Extras)
	}
	for _, extra := range cfg.Extras {
		for _, target := range extra.Targets {
			if target.Mode != "copy" {
				t.Errorf("%s mode = %q, want copy", target.Path, target.Mode)
			}
		}
	}
}

func TestExtrasInitPromptPickedMerge(t *testing.T) {
	a := extrasInitAnswers{singleFile: true, file: "AGENTS.md", targets: []extrasInitTarget{
		{path: "/tmp/t", as: ".goosehints", mode: "merge"},
	}}
	if got := a.options().extra().Targets[0].Mode; got != "merge" {
		t.Fatalf("picked merge for .goosehints, saved %q", got)
	}
}

func TestExtrasInitPromptModeDefaults(t *testing.T) {
	for _, tc := range []struct{ file, as, def, saved string }{
		{".goosehints", "", "copy", "merge"},
		{"AGENTS.md", ".goosehints", "copy", "merge"},
		{".goosehints", "AGENTS.md", "merge", ""},
		{"", "", "merge", ""},
	} {
		target := extrasInitTarget{path: "/tmp/t", as: tc.as, mode: "merge"}
		a := extrasInitAnswers{singleFile: tc.file != "", file: tc.file, targets: []extrasInitTarget{target}}
		options, selected := a.modeOptions(target)
		for _, option := range options {
			want := option.Name == tc.def
			if (option.Value == selected) != want || strings.Contains(option.Label, "default") != want {
				t.Errorf("%+v: unexpected option %+v with selection %q", tc, option, selected)
			}
		}
		if got := a.options().extra().Targets[0].Mode; got != tc.saved {
			t.Errorf("%+v: saved %q", tc, got)
		}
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
		sibling := join(cachedHome+"-team", "rules")
		if got, want := extrasSourceDisplayPath(sibling, cachedHome), filepath.ToSlash(sibling)+"/"; got != want {
			t.Errorf("home prefix sibling = %q, want %q", got, want)
		}
		sourceDir := join(cachedHome, "company", "rules")
		want := "~/company/rules/"
		if got := extrasSourceDisplayPath(sourceDir, join(cachedHome, ".config", "skillshare")); got != want {
			t.Errorf("home source outside base = %q, want %q", got, want)
		}
	}
}
