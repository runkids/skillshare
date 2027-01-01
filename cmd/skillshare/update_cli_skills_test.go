package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/trash"
)

func TestSetUpCLISkills(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	for name, tc := range map[string]struct {
		answer, tty bool
		want        string
	}{
		"yes":         {answer: true, tty: true, want: "new"},
		"no":          {answer: false, tty: true, want: "old"},
		"no terminal": {answer: true, tty: false, want: "old"},
	} {
		t.Run(name, func(t *testing.T) {
			home, bin, src := t.TempDir(), t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			for _, v := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
				t.Setenv(v, filepath.Join(home, v))
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			script := "#!/bin/sh\nset -e\nfor s in msgvault-search msgvault-feedback; do mkdir -p \"$HOME/.claude/skills/$s\"; printf -- '---\\nname: %s\\ndescription: d\\n---\\nnew\\n' $s > \"$HOME/.claude/skills/$s/SKILL.md\"; done\n"
			if err := os.WriteFile(filepath.Join(bin, "msgvault"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{"msgvault-search", "tools/msgvault-feedback", "roborev-fix"} {
				dir := filepath.Join(src, filepath.FromSlash(rel))
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: x\n---\nold\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			questions := 0
			ask, confirm := canAsk, askConfirm
			canAsk = func() bool { return tc.tty }
			askConfirm = func(string, bool) (bool, error) { questions++; return tc.answer, nil }
			defer func() { canAsk, askConfirm = ask, confirm }()

			uc := &updateContext{sourcePath: src, opts: &updateOptions{all: true}}
			defer func() { uc.commands.Close() }()
			changed, warnings, err := setUpCLISkills(uc, install.LoadMetadataOrNew(src), sourcewalk.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if changed != (tc.want == "new") || tc.tty && questions != 1 || !tc.tty && (questions != 0 || len(warnings) != 1) {
				t.Fatalf("changed %v, %d questions, warnings %q", changed, questions, warnings)
			}
			for _, rel := range []string{"msgvault-search", "tools/msgvault-feedback"} {
				data, _ := os.ReadFile(filepath.Join(src, filepath.FromSlash(rel), "SKILL.md"))
				if !strings.Contains(string(data), tc.want) {
					t.Errorf("%s: %s, want %s", rel, data, tc.want)
				}
				entry := install.LoadMetadataOrNew(src).GetByPath(rel)
				if recorded := entry != nil && entry.IsCommand(); recorded != changed {
					t.Errorf("%s: recorded %v: %+v", rel, recorded, entry)
				}
			}
			if kept := len(trash.List(trash.TrashDir())); changed && kept != 2 || !changed && kept != 0 {
				t.Errorf("%d copies in the trash", kept)
			}
		})
	}
}

func TestSetUpCLISkills_OneFailingCLIDoesNotStopTheOthers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	home, bin, src := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	for _, v := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(v, filepath.Join(home, v))
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for name, script := range map[string]string{
		"msgvault": "exit 2\n",
		"rex":      "mkdir -p \"$HOME/.claude/skills/rex\"; printf -- '---\\nname: rex\\ndescription: d\\n---\\nnew\\n' > \"$HOME/.claude/skills/rex/SKILL.md\"\n",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"msgvault-search", "rex"} {
		if err := os.MkdirAll(filepath.Join(src, name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name, "SKILL.md"), []byte("---\nname: x\n---\nold\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	ask, confirm := canAsk, askConfirm
	canAsk = func() bool { return true }
	askConfirm = func(string, bool) (bool, error) { return true, nil }
	defer func() { canAsk, askConfirm = ask, confirm }()

	reconciled := false
	opts := &updateOptions{names: []string{"msgvault-search", "rex"}}
	uc := &updateContext{sourcePath: src, opts: opts, reconcile: func(...string) error { reconciled = true; return nil }}
	defer func() { uc.commands.Close() }()
	changed, _, err := setUpCLISkills(uc, install.LoadMetadataOrNew(src), sourcewalk.Options{})
	if err != nil || !changed || !reconciled || uc.setUpErr == nil {
		t.Fatalf("changed %v, reconciled %v, err %v, set-up error %v", changed, reconciled, err, uc.setUpErr)
	}
	if len(opts.names) != 1 || opts.names[0] != "rex" {
		t.Fatalf("still to update: %v, want rex", opts.names)
	}
	if entry := install.LoadMetadataOrNew(src).GetByPath("rex"); entry == nil || !entry.IsCommand() {
		t.Fatalf("rex was not set up: %+v", entry)
	}
}

// ./name must not offer to replace a namesake in a folder.
func TestUpdateOptions_SelectsExplicitRoot(t *testing.T) {
	for _, tc := range []struct {
		name, rel string
		want      bool
	}{
		{"./notes", "notes", true},
		{"./notes", "team/notes", false},
		{"./team", "team/notes", true},
		{"./no*", "team/notes", false},
		{"notes", "team/notes", true},
		{"no*", "team/notes", true},
	} {
		if got := (&updateOptions{names: []string{tc.name}}).selects(tc.rel); got != tc.want {
			t.Errorf("%s selects %s = %v, want %v", tc.name, tc.rel, got, tc.want)
		}
	}
}
